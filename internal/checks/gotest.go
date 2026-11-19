package checks

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/nzneit/gofloor/internal/repo"
)

// Test runs the module's tests on the host with the race detector and the seed
// of 5, rule 11, without discovered tags (rules 4, 6). A race detector the host
// lacks, or packages that do not build here, are a named gap (5.1, M3),
// whatever the outcome. After: compromised and build.
var Test = Check{Name: "test", NeedsPackages: true, NeedsDependencies: true,
	After: []string{"compromised", "build"}, Run: test}

// testCommand names the test run in the results of a run that could not run.
const testCommand = "go test -json ./..."

// test decides the race detector and the packages the host reaches before any
// command (5.1, M3), then runs go test -json on the host and reads its stream.
func test(ctx context.Context, in Input) Result {
	cc := in.Go.CCWorks(ctx)
	noRace := "" // why the race detector cannot run; empty when it runs
	switch {
	case !repo.RaceSupported(in.Host):
		noRace = "this platform has none"
	case repo.RaceNeedsCgo(in.Host) && !cc:
		noRace = "no working C compiler"
	}
	hp := repo.PlanHost(in.Module, in.Go.Toolchain, in.Host, cc)
	if hp.Packages == 0 && len(hp.Left) == 0 {
		return Result{Outcome: NotRun, Note: "no packages"}
	}
	// The run never goes without the seed: an order that changes with each run
	// could turn a failure into a pass (5, rule 11).
	seed, err := repo.Seed(in.Module)
	if err != nil {
		return Result{Outcome: Error, Note: testCommand + " could not run",
			Text: []string{"the shuffle seed could not be computed: " + err.Error()}}
	}
	note := fmt.Sprintf("host %s, seed %d", in.Host, seed)
	if hp.Packages == 0 {
		n := len(hp.Left)
		return Result{Outcome: Gap, Note: note + "; " + notBuiltHere(n), Gap: hostGap(in.Host, n)}
	}

	race := ""
	args := []string{"test", "-json"}
	if noRace == "" {
		race = "-race "
		args = append(args, "-race")
	}
	args = append(args, fmt.Sprintf("-shuffle=%d", seed), "./...")
	out := in.Go.OnHost(ctx, cc, args...)

	raceGap := ""
	if noRace != "" {
		raceGap = "the race detector cannot run (" + noRace + "), so the tests ran without it"
	}
	events, bad := decodeEvents(out.Stdout)
	if bad != "" {
		return Result{Outcome: Error, Note: testCommand + " could not run", Gap: raceGap,
			Text: []string{"go test printed a line that is not a test event:", "  " + bad}}
	}
	onTarget := in.Host == repo.Target
	f := readFailures(events, onTarget)

	notBuilt := len(hp.Left)
	if !onTarget {
		notBuilt += f.builds
	}
	var gaps []string
	if raceGap != "" {
		gaps = append(gaps, raceGap)
	}
	if notBuilt != 0 {
		gaps = append(gaps, hostGap(in.Host, notBuilt))
	}
	gap := strings.Join(gaps, "; ")

	if out.Code != 0 && (out.Code != 1 || f.tests+f.packages+f.builds == 0) {
		r := couldNotRun(testCommand, out)
		r.Gap = gap
		return r
	}

	failedPackages := f.packages
	if onTarget {
		failedPackages += f.builds
	}
	if f.tests != 0 {
		note += fmt.Sprintf("; %d %s failed", f.tests, plural(f.tests, "test", "tests"))
	}
	if failedPackages != 0 {
		note += fmt.Sprintf("; %d %s failed", failedPackages, plural(failedPackages, "package", "packages"))
	}
	if noRace != "" {
		note += "; without the race detector: " + noRace
	}
	if notBuilt != 0 {
		note += "; " + notBuiltHere(notBuilt)
	}
	if len(in.Tags.TestTags) != 0 {
		note += "; tests behind tags " + strings.Join(in.Tags.TestTags, ", ") + " compiled, not run"
	}

	if count := f.tests + failedPackages; count != 0 {
		cd := ""
		if rel := relative(in.Dir, in.Module.Dir); rel != "." {
			cd = "cd " + rel + " && "
		}
		pkgs := make([]string, len(f.group))
		for i, p := range f.group {
			pkgs[i] = packageArg(in.Module.GoMod.Module, p)
		}
		cgo := 0
		if cc {
			cgo = 1
		}
		lines := append(f.lines, fmt.Sprintf("Seed: %d", seed),
			fmt.Sprintf("Reproduce: %senv GOTOOLCHAIN=%s CGO_ENABLED=%d go test %s-shuffle=%d %s",
				cd, in.Go.Toolchain, cgo, race, seed, strings.Join(pkgs, " ")))
		return Result{Outcome: Fail, Note: note, Gap: gap, Groups: []Group{{Rule: "test", Count: count, Lines: lines}}}
	}
	if gap != "" {
		return Result{Outcome: Gap, Note: note, Gap: gap}
	}
	return Result{Outcome: OK, Note: note}
}

// testEvent is the part of one go test -json event that test reads; real
// events also carry Time, Elapsed and, from go1.27, OutputType.
type testEvent struct {
	Action, Package, Test, Output, ImportPath, FailedBuild string
}

// decodeEvents decodes each non-empty line of stdout as a test event. bad is
// the first line that does not decode, or empty when every line does.
func decodeEvents(stdout string) (events []testEvent, bad string) {
	for line := range strings.Lines(stdout) {
		line = strings.TrimSuffix(line, "\n")
		if line == "" {
			continue
		}
		var e testEvent
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			return nil, line
		}
		events = append(events, e)
	}
	return events, ""
}

// failures is what a test stream says failed: tests, the leaf failed tests;
// packages, the failed packages with no failed test and no failed build;
// builds, the packages whose fail event names a failed build. group holds the
// packages of the FAIL group in the order each first appears, and lines their
// output.
type failures struct {
	tests, packages, builds int
	group                   []string
	lines                   []string
}

// readFailures reads events. A package whose build failed enters the group
// only on the target (withBuilds), with the output of each failed build once,
// under the first package that names it.
func readFailures(events []testEvent, withBuilds bool) failures {
	var order []string
	seen := map[string]bool{}
	failedTests := map[string]map[string]bool{} // by package
	failedBuild := map[string]string{}          // by failed package; "" when its build did not fail
	for _, e := range events {
		if e.Package != "" && !seen[e.Package] {
			seen[e.Package] = true
			order = append(order, e.Package)
		}
		if e.Action != "fail" || e.Package == "" {
			continue
		}
		if e.Test == "" {
			failedBuild[e.Package] = e.FailedBuild
			continue
		}
		if failedTests[e.Package] == nil {
			failedTests[e.Package] = map[string]bool{}
		}
		failedTests[e.Package][e.Test] = true
	}

	var f failures
	printed := map[string]bool{} // the failed builds whose output is in lines
	for _, p := range order {
		tests := failedTests[p]
		build, failed := failedBuild[p]
		switch {
		case build != "":
			f.builds++
			if !withBuilds {
				continue
			}
			f.group = append(f.group, p)
			if !printed[build] {
				printed[build] = true
				for _, e := range events {
					if e.Action == "build-output" && e.ImportPath == build {
						f.lines = append(f.lines, outputLines(e.Output)...)
					}
				}
			}
		case len(tests) != 0:
			f.tests += leaves(tests)
			f.group = append(f.group, p)
			for _, e := range events {
				if e.Action == "output" && e.Package == p && tests[e.Test] {
					f.lines = append(f.lines, outputLines(e.Output)...)
				}
			}
		case failed:
			f.packages++
			f.group = append(f.group, p)
			for _, e := range events {
				if e.Action == "output" && e.Package == p && e.Test == "" {
					f.lines = append(f.lines, outputLines(e.Output)...)
				}
			}
		}
	}
	return f
}

// leaves counts the names of tests that no other name of tests extends with /.
func leaves(tests map[string]bool) int {
	n := 0
	for name := range tests {
		leaf := true
		for other := range tests {
			if strings.HasPrefix(other, name+"/") {
				leaf = false
				break
			}
		}
		if leaf {
			n++
		}
	}
	return n
}

// outputLines splits an event's output into lines, its final newline dropped.
func outputLines(output string) []string {
	return strings.Split(strings.TrimSuffix(output, "\n"), "\n")
}

// hostGap is the host gap of 5.1 for n packages whose tests did not run (M3).
func hostGap(host repo.Platform, n int) string {
	return fmt.Sprintf("the code does not build for this host (%s), so the tests of %d %s did not run",
		host, n, plural(n, "package", "packages"))
}

// notBuiltHere is the note's part for n packages that do not build on the host.
func notBuiltHere(n int) string {
	if n == 1 {
		return "1 package does not build here"
	}
	return fmt.Sprintf("%d packages do not build here", n)
}

// relative returns the folder dir relative to base, or dir as it is when it
// cannot be made relative (one path absolute and the other not, or another
// volume on Windows).
func relative(base, dir string) string {
	rel, err := filepath.Rel(base, dir)
	if err != nil {
		return dir
	}
	return rel
}

// packageArg writes the package path p for a command run in the folder of the
// module whose path is module: "." for the module's own package, "./<path>"
// for one inside it, and p as it is otherwise (C13).
func packageArg(module, p string) string {
	if p == module {
		return "."
	}
	if rest, ok := strings.CutPrefix(p, module+"/"); ok {
		return "./" + rest
	}
	return p
}
