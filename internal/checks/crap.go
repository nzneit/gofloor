package checks

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/nzneit/gofloor/internal/crap"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/suppress"
)

// Crap is the check that no function is refused by the CRAP formula at 30 or
// higher, judged on one test run of its own without the race detector and cgo
// (sections 4 to 6). A failed or not run test stops it; it repairs nothing;
// it writes one folder in the system's temporary folder, removed after (6.3).
// Every bare section number in this file is one of the crap design,
// docs/specs/2026-11-29-crap-check-design.md.
var Crap = Check{Name: "crap", NeedsPackages: true, NeedsDependencies: true, After: []string{"test"}, Run: crapCheck}

// measuringCommand is the measuring run's name in the result of a run that
// could not run (V5).
const measuringCommand = "go test -json (the measuring run)"

// crapCheck starts the measuring run of 6.1, unless no file of the module
// compiles on the host with cgo off and no tags, judges the coverage it wrote,
// and gives the result by the table of 5.6: the groups crap and nolintlint,
// the gap, the note, and the failed tests' lines (V5 to V9).
func crapCheck(ctx context.Context, in Input) Result {
	places, err := suppress.Places(in.Module, "crap")
	if err != nil {
		return Result{Outcome: Error, Note: "the suppressions could not be read", Text: []string{Printable(err.Error())}}
	}
	// cannotRun is the error of a measuring run that cannot start, with the
	// cause's sentence and the error, which can name a file of the repository
	// or a folder, escaped (V5).
	cannotRun := func(cause string, err error) Result {
		return Result{Outcome: Error, Note: measuringCommand + " could not run", Text: []string{cause + Printable(err.Error())}}
	}
	onTarget := in.Host == repo.Target
	var f failures // the reading of the run's stream; zero when no run starts
	var seed int64
	profile := "" // the profile's path; empty when no run starts
	if repo.PlanHost(in.Module, in.Go.Toolchain, in.Host, false, false).Packages != 0 {
		if seed, err = repo.Seed(in.Module); err != nil {
			return cannotRun("the shuffle seed could not be computed: ", err)
		}
		dir, err := os.MkdirTemp("", "gofloor-crap-")
		if err != nil {
			return cannotRun("the folder for the profile could not be made: ", err)
		}
		// A folder left behind in the system's temporary folder changes nothing
		// gofloor reports, so a failure to remove it is not one; it is removed
		// here, after Judge has read the profile in it.
		defer func(dir string) { _ = os.RemoveAll(dir) }(dir)
		// A relative TMPDIR gives a relative folder, which the Go command, run in
		// the module's folder, would read from there.
		if dir, err = filepath.Abs(dir); err != nil {
			return cannotRun("the folder for the profile could not be made: ", err)
		}
		profile = filepath.Join(dir, "cover.out")
		out := in.Go.OnHost(ctx, false, "test", "-json", fmt.Sprintf("-shuffle=%d", seed), "-coverpkg=./...", "-coverprofile="+profile, "./...")
		run := judgeRun(measuringCommand, false, false, out, in.Module.GoMod.Module, onTarget)
		if run.failed != nil {
			return *run.failed
		}
		// On the target the floor's build passed on the same files, so a package
		// of the module that did not build means gofloor misread them, or that
		// the Go command refuses under -cover a file it builds without it, as it
		// refuses one that begins with a byte order mark ("invalid BOM in the
		// middle of the file"); either way the check gives an error (6.1).
		if onTarget && len(run.f.builds) != 0 {
			text := append([]string{"go test could not build a package of this module in the measuring run:"}, indented(run.f.lines)...)
			return Result{Outcome: Error, Note: measuringCommand + " could not build a package", Text: text}
		}
		// Off the target such a package was not measured on this host (6.1),
		// whatever count another package's test binary wrote for its blocks:
		// its lines go, so that its units are the gap of 4.5 and not findings.
		if len(run.f.builds) != 0 {
			if profile, err = withoutBuilds(profile, run.f.builds); err != nil {
				return Result{Outcome: Error, Note: "the coverage or the files could not be read", Text: []string{Printable(err.Error())}}
			}
		}
		f = run.f
	}
	v, err := crap.Judge(crap.Input{
		Module: in.Module, Files: in.Tags.Untagged(), Profile: profile, OnTarget: onTarget,
		Exempt: in.Policy.CrapExempt, Nolint: places,
	})
	if err != nil {
		return Result{Outcome: Error, Note: "the coverage or the files could not be read", Text: []string{Printable(err.Error())}}
	}
	return crapResult(in, v, f, seed)
}

// crapResult gives the result of v, the verdict on in's module, with f, the
// reading of the measuring run, and its seed (5.6): the group crap of v's
// findings and, while the ledger holds the row nolintlint, the group
// nolintlint of its unused suppressions (5.3); FAIL with a group, else a gap
// with a unit not measured, else ok; the gap's entry, and as Text the gap's
// lines, then the failed-run block (V8); and the note of 5.1.
func crapResult(in Input, v crap.Verdict, f failures, seed int64) Result {
	var groups []Group
	findings := 0
	if len(v.Findings) != 0 {
		g := Group{Rule: "crap", Count: len(v.Findings)}
		for _, x := range v.Findings {
			g.Findings = append(g.Findings, Finding{File: x.File, Line: x.Line, Col: x.Col, Message: x.Message})
		}
		groups = append(groups, g)
		findings += g.Count
	}
	if _, on := in.Ledger.Row("nolintlint"); on && len(v.Unused) != 0 {
		g := Group{Rule: "nolintlint", Count: len(v.Unused)}
		for _, p := range v.Unused {
			g.Findings = append(g.Findings, Finding{
				File: p.File, Line: p.Line, Col: p.Col,
				Message: "directive `" + Printable(p.Text) + "` is unused for linter \"crap\"",
			})
		}
		groups = append(groups, g)
		findings += g.Count
	}
	lines, gap := unmeasured(in, v.Unmeasured)
	r := Result{
		Outcome: OK, Note: crapNote(v, findings, f.tests.leaves(), len(f.packages)),
		Gap: gap, Groups: groups, Text: append(lines, failedRun(in, f, seed)...),
	}
	switch {
	case len(groups) != 0:
		r.Outcome = Fail
	case len(v.Unmeasured) != 0:
		r.Outcome = Gap
	}
	return r
}

// crapNote gives the note of 5.1: "<n> findings; " when findings is not zero,
// then "<n> functions judged" and, each when it is not zero and after ", ",
// the units exempt, in generated files, in files a line directive touches,
// outside the target's build and not measured on this host, and the tests and
// packages that failed in the measuring run, with "1 finding", "1 function",
// "1 test" and "1 package" for one (V9).
func crapNote(v crap.Verdict, findings, tests, packages int) string {
	note := ""
	if findings != 0 {
		note = fmt.Sprintf("%d %s; ", findings, plural(findings, "finding", "findings"))
	}
	c := v.Counts
	parts := []string{fmt.Sprintf("%d %s judged", c.Judged, plural(c.Judged, "function", "functions"))}
	for _, part := range []struct {
		n     int
		words string
	}{
		{c.Exempt, "exempt"},
		{c.Generated, "in generated files"},
		{c.LineDirective, "in files a line directive touches"},
		{c.OutsideBuild, "outside the target's build"},
		{len(v.Unmeasured), "not measured on this host"},
	} {
		if part.n != 0 {
			parts = append(parts, fmt.Sprintf("%d %s", part.n, part.words))
		}
	}
	failed := ""
	switch {
	case tests != 0 && packages != 0:
		failed = fmt.Sprintf("%d %s and %d %s", tests, plural(tests, "test", "tests"), packages, plural(packages, "package", "packages"))
	case tests != 0:
		failed = fmt.Sprintf("%d %s", tests, plural(tests, "test", "tests"))
	case packages != 0:
		failed = fmt.Sprintf("%d %s", packages, plural(packages, "package", "packages"))
	}
	if failed != "" {
		parts = append(parts, failed+" failed in the measuring run")
	}
	return note + strings.Join(parts, ", ")
}

// failedRun gives the failed-run block of 5.2 for f, the reading of the
// measuring run of in's module, run with seed: nil when no test and no package
// failed; else its first line, then for each package in the order of f.group
// a line for each of its failed tests that no other extends with / (V7), or
// the package alone when it failed with no failed test, each escaped with two
// spaces before it; then the Seed line and the Reproduce line for those
// packages.
func failedRun(in Input, f failures, seed int64) []string {
	if f.count(false) == 0 {
		return nil
	}
	module := in.Module.GoMod.Module
	lines := []string{"Failed in the measuring run (crap judged the coverage that was written):"}
	rest := []string{"-coverpkg=./...", "-cover"}
	for _, p := range f.group {
		pkg := packageArg(module, p)
		rest = append(rest, pkg)
		for _, name := range leafNames(f.tests[p]) {
			lines = append(lines, "  "+Printable(pkg+"  "+name))
		}
		if f.packages[p] {
			lines = append(lines, "  "+Printable(pkg))
		}
	}
	return append(lines, fmt.Sprintf("Seed: %d", seed), reproduceLine(in, false, false, seed, rest))
}

// unmeasured gives the gap's lines for fs, the units not measured on in's
// host, each "<file>:<line>:<col>  <message>" escaped, with the file from the
// folder the command ran in, and the gap's entry naming the host (V8); nil and
// "" for none.
func unmeasured(in Input, fs []crap.Finding) (lines []string, entry string) {
	for _, f := range fs {
		lines = append(lines, Printable(fmt.Sprintf("%s:%d:%d  %s", relative(in.Dir, f.File), f.Line, f.Col, f.Message)))
	}
	switch n := len(fs); {
	case n == 1:
		entry = fmt.Sprintf("1 function of 5 branches or more was not measured on this host (%s)", in.Host)
	case n > 1:
		entry = fmt.Sprintf("%d functions of 5 branches or more were not measured on this host (%s)", n, in.Host)
	}
	return lines, entry
}

// withoutBuilds writes, beside the profile at profile, a copy of it without
// the block lines of the files of the packages in builds, the import paths of
// the packages whose build failed in the measuring run, and gives the copy's
// path. Off the target such a package was not measured on this host, which is
// the gap of 4.5 (6.1), but the test binaries of the other packages still name
// its files, with whatever count each wrote for its blocks, so Judge would
// grade its units on counts that are no measurement of them. A line's file
// name is read up to its last colon, since a file name can hold spaces and
// colons and the span after it holds neither; the line goes when the import
// path before the file's base name is one of builds, as a whole. Any other
// line, the mode line among them, is copied as it is, for Judge to read.
// The error is the system's, from reading the profile or writing the copy.
func withoutBuilds(profile string, builds map[string]bool) (copied string, err error) {
	src, err := os.Open(profile)
	if err != nil {
		return "", err
	}
	defer func() { _ = src.Close() }()
	copied = filepath.Join(filepath.Dir(profile), "measured.out")
	dst, err := os.Create(copied)
	if err != nil {
		return "", err
	}
	// A failure to close the copy is the copy's error, unless one came first.
	defer func() {
		if cerr := dst.Close(); err == nil && cerr != nil {
			copied, err = "", cerr
		}
	}()
	r, w := bufio.NewReader(src), bufio.NewWriter(dst)
	for {
		line, rerr := r.ReadString('\n')
		if i := strings.LastIndex(line, ":"); i < 0 || !builds[path.Dir(line[:i])] {
			if _, werr := w.WriteString(line); werr != nil {
				return "", werr
			}
		}
		if errors.Is(rerr, io.EOF) {
			break
		}
		if rerr != nil {
			return "", rerr
		}
	}
	if ferr := w.Flush(); ferr != nil {
		return "", ferr
	}
	return copied, nil
}
