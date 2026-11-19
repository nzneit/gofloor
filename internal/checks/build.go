package checks

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/tools"
)

// Build is the check that every package and every test compiles for the
// target and passes go vet, once per tag set (5, rules 3 to 5); writes nothing
// in the module. Decides NoPackages itself, to keep the count of files not
// compiled. Its FAIL stops lint, vulnerabilities and test: StopNote "the build
// failed".
var Build = Check{Name: "build", NeedsDependencies: true, StopNote: "the build failed", Run: build}

// The lines that read can take as findings (M7). A position line, as the
// compiler and vet print it, is a finding unless its message tells of a
// crashed compiler or the compiler's cut-off. A file line, a file with no
// position, as the Go command reports a malformed build line, is a finding
// when exactly one file of the module has that name, else one failure.
var (
	positionLine = regexp.MustCompile(`^(?:vet: )?(\S+?\.go):(\d+)(?::(\d+))?: (.*)$`)
	fileLine     = regexp.MustCompile(`^(\S+?\.go): (.*)$`)
)

// build runs go build -o <os.DevNull> and then go vet for each tag set of
// in.Tags (C9). A finding, an import cycle, two packages in one folder or a
// malformed build line in a file it cannot name is FAIL; else a command that
// did not exit 0 could not run (M7); else OK.
func build(ctx context.Context, in Input) Result {
	uncompiled := ""
	if n := in.Tags.Uncompiled; n != 0 {
		uncompiled = fmt.Sprintf("; %d %s not compiled for %s", n, plural(n, "file", "files"), repo.Target)
	}
	if len(in.Tags.Sets) == 0 {
		return Result{Outcome: NotRun, Note: NoPackages + uncompiled}
	}

	var names []string
	var r reading
	var failed *Result // the result of the first command that did not exit 0
	run := func(name string, args []string) tools.Output {
		out := in.Go.Analyse(ctx, args...)
		if out.Code == 0 {
			return out
		}
		res := couldNotRun("go "+strings.Join(args, " "), out)
		res.Note = "go " + name + " could not run"
		if failed == nil {
			failed = &res
		}
		if out.Code == 1 {
			r.read(in.Module, out)
		} else {
			// Beside a finding of another tag set, a command that could not
			// run still shows how it ended and what it printed (5, rule 10).
			r.lines = append(r.lines, res.Text...)
		}
		return out
	}
	for _, set := range in.Tags.Sets {
		var tags []string
		if len(set) == 0 {
			names = append(names, "none")
		} else {
			names = append(names, strings.Join(set, ","))
			tags = []string{"-tags", strings.Join(set, ",")}
		}
		buildArgs := append(append([]string{"build", "-o", os.DevNull}, tags...), "./...")
		if run("build", buildArgs).Code == 0 {
			run("vet", append(append([]string{"vet"}, tags...), "./..."))
		}
	}
	tail := "tag sets: " + strings.Join(names, "; ") + uncompiled

	if count := len(r.findings) + r.failures; count != 0 {
		slices.SortFunc(r.findings, func(a, b Finding) int {
			return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Col, b.Col),
				cmp.Compare(a.Message, b.Message))
		})
		return Result{
			Outcome: Fail,
			Note:    fmt.Sprintf("%d %s; %s", count, plural(count, "finding", "findings"), tail),
			Groups:  []Group{{Rule: "build", Count: count, Findings: r.findings, Lines: r.lines}},
		}
	}
	if failed != nil {
		return *failed
	}
	return Result{Outcome: OK, Note: tail}
}

// reading is what build read from the commands that exited 1, across tag sets:
// the findings, each once; the number of distinct failures that are not
// findings (an import cycle, two packages in one folder, a malformed build line
// in a file it cannot name); and the lines for the group: those failures', any
// other line, and how each command that exited neither 0 nor 1 ended.
type reading struct {
	findings []Finding
	failures int
	lines    []string
	seen     map[string]bool // the failures read so far, by their lines joined
}

// read reads what one command printed, both streams, after dropping the lines
// that begin with # or go: downloading (M7), with the files of module mod:
//
//  1. A position line is a finding, its path joined to mod.Dir when it is not
//     absolute; each following line that begins with a tab is added to its
//     message as it is. A position line whose message begins "internal
//     compiler error" or is "too many errors" is not a finding: a crashed
//     compiler and the compiler's cut-off are not defects of the code.
//  2. A line "<name>.go: <message>" is a malformed build line, which the Go
//     command names by the file's base name only. When exactly one file of mod
//     has that base name, it is a finding at line 0 in that file; else the
//     line is one failure, never a guessed path.
//  3. A line "package <path>" followed by lines that begin with a tab, the last
//     ending ": import cycle not allowed" or ": import cycle not allowed in
//     test", is one failure, its tabs written as two spaces.
//  4. A line that begins "found packages " is one failure.
//
// Any other line goes to the group's lines as it is.
func (r *reading) read(mod *repo.Module, out tools.Output) {
	var lines []string
	for _, line := range out.Printed() {
		if !strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "go: downloading") {
			lines = append(lines, line)
		}
	}
	for i := 0; i < len(lines); {
		line := lines[i]
		i++
		if m := positionLine.FindStringSubmatch(line); m != nil {
			if strings.HasPrefix(m[4], "internal compiler error") || m[4] == "too many errors" {
				r.lines = append(r.lines, line)
				continue
			}
			f := Finding{File: abs(mod.Dir, m[1]), Line: atoi(m[2]), Col: atoi(m[3]), Message: m[4]}
			for ; i < len(lines) && strings.HasPrefix(lines[i], "\t"); i++ {
				f.Message += "\n" + lines[i]
			}
			r.add(f)
			continue
		}
		if m := fileLine.FindStringSubmatch(line); m != nil {
			if p, ok := onlyFileNamed(mod.GoFiles, m[1]); ok {
				r.add(Finding{File: filepath.Join(mod.Dir, filepath.FromSlash(p)), Message: m[2]})
			} else {
				r.fail([]string{line})
			}
			continue
		}
		if strings.HasPrefix(line, "package ") {
			end := i
			for end < len(lines) && strings.HasPrefix(lines[end], "\t") {
				end++
			}
			if end > i && (strings.HasSuffix(lines[end-1], ": import cycle not allowed") ||
				strings.HasSuffix(lines[end-1], ": import cycle not allowed in test")) {
				failure := []string{line}
				for _, l := range lines[i:end] {
					failure = append(failure, strings.ReplaceAll(l, "\t", "  "))
				}
				r.fail(failure)
				i = end
				continue
			}
		}
		if strings.HasPrefix(line, "found packages ") {
			r.fail([]string{line})
			continue
		}
		r.lines = append(r.lines, line)
	}
}

// add keeps f unless a finding of the same file, line, column and message is
// kept already.
func (r *reading) add(f Finding) {
	if !slices.Contains(r.findings, f) {
		r.findings = append(r.findings, f)
	}
}

// fail counts the failure whose lines are lines and adds them to the group's
// lines, unless the same failure was read already.
func (r *reading) fail(lines []string) {
	key := strings.Join(lines, "\n")
	if r.seen[key] {
		return
	}
	if r.seen == nil {
		r.seen = map[string]bool{}
	}
	r.seen[key] = true
	r.failures++
	r.lines = append(r.lines, lines...)
}

// onlyFileNamed returns the one slash path of files whose base name is name;
// false when none or several have it.
func onlyFileNamed(files []string, name string) (string, bool) {
	found, n := "", 0
	for _, f := range files {
		if path.Base(f) == name {
			found, n = f, n+1
		}
	}
	return found, n == 1
}

// abs returns p joined to dir, or p cleaned when it is absolute.
func abs(dir, p string) string {
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	return filepath.Join(dir, p)
}

// atoi returns the number s holds, or 0 for the empty string; the patterns
// that give s allow digits only.
func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// plural returns one when n is 1, else many.
func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
