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
// lacks, packages that do not build here, or packages that the run's own
// settings (the race detector, cgo) leave out are a named gap (5.1, M3),
// whatever the outcome: go test ./... leaves such packages out without a word,
// and the gap keeps that silence from reading as a pass. After: compromised
// and build.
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
	hp := repo.PlanHost(in.Module, in.Go.Toolchain, in.Host, cc, noRace == "")
	if hp.Packages == 0 && len(hp.Left) == 0 && len(hp.Excluded) == 0 {
		return Result{Outcome: NotRun, Note: NoPackages}
	}
	// The run never goes without the seed: an order that changes with each run
	// could turn a failure into a pass (5, rule 11).
	seed, err := repo.Seed(in.Module)
	if err != nil {
		return Result{Outcome: Error, Note: testCommand + " could not run",
			Text: []string{"the shuffle seed could not be computed: " + err.Error()}}
	}
	if hp.Packages == 0 {
		// No test runs, so the race gap is not named.
		note := testNote(in.Host, seed, 0, 0, "", len(hp.Left), len(hp.Excluded), 0, nil)
		var gaps []string
		if n := len(hp.Left); n != 0 {
			gaps = append(gaps, hostGap(in.Host, n))
		}
		if n := len(hp.Excluded); n != 0 {
			gaps = append(gaps, excludedGap(n))
		}
		return Result{Outcome: Gap, Note: note, Gap: strings.Join(gaps, "; ")}
	}

	args := []string{"test", "-json"}
	if noRace == "" {
		args = append(args, "-race")
	}
	args = append(args, fmt.Sprintf("-shuffle=%d", seed), "./...")
	out := in.Go.OnHost(ctx, cc, args...)

	raceGap := ""
	if noRace != "" {
		raceGap = "the race detector cannot run (" + noRace + "), so the tests ran without it"
	}
	// A run that could not start or was stopped is judged before its stream,
	// which can end in the middle of a line.
	if out.Code == -1 {
		r := couldNotRun(testCommand, out)
		r.Gap = raceGap
		return r
	}
	events, bad := decodeEvents(out.Stdout)
	if bad != "" {
		return Result{Outcome: Error, Note: testCommand + " could not run", Gap: raceGap,
			Text: []string{"go test printed a line that is not a test event:", "  " + bad}}
	}
	// A toolchain that cannot build a package outside the module, such as
	// runtime/cgo with a C compiler that cannot compile, is not a failure of the
	// code (M7), on any host and whatever else failed.
	if path, lines, ok := foreignBuild(events, in.Module.GoMod.Module); ok {
		text := append([]string{"go test could not build " + path + ", which is not part of this module:"}, indented(lines)...)
		return Result{Outcome: Error, Note: testCommand + " could not run", Gap: raceGap, Text: text}
	}
	onTarget := in.Host == repo.Target
	f := readFailures(events, onTarget)
	failedTests, builds := f.tests.leaves(), len(f.builds)

	// test runs only after build has passed for the target, so off the target
	// a package that fails to build fails because of the host and counts with
	// the packages that do not build here (M3); on the target it is a failure.
	notBuilt := len(hp.Left)
	if !onTarget {
		notBuilt += builds
	}
	var gaps []string
	if raceGap != "" {
		gaps = append(gaps, raceGap)
	}
	if notBuilt != 0 {
		gaps = append(gaps, hostGap(in.Host, notBuilt))
	}

	if out.Code != 0 && (out.Code != 1 || failedTests+len(f.packages)+builds == 0) {
		r := couldNotRun(testCommand, out)
		r.Gap = strings.Join(gaps, "; ")
		return r
	}
	if n := len(hp.Excluded); n != 0 {
		gaps = append(gaps, excludedGap(n))
	}
	gap := strings.Join(gaps, "; ")

	failedPackages := len(f.packages)
	if onTarget {
		failedPackages += builds
	}
	note := testNote(in.Host, seed, failedTests, failedPackages, noRace, notBuilt, len(hp.Excluded), f.skippedTests(), in.Tags.TestTags)
	if count := failedTests + failedPackages; count != 0 {
		pkgs := make([]string, len(f.group))
		for i, p := range f.group {
			pkgs[i] = packageArg(in.Module.GoMod.Module, p)
		}
		lines := append(f.lines, fmt.Sprintf("Seed: %d", seed), reproduceLine(in, cc, noRace == "", seed, pkgs))
		return Result{Outcome: Fail, Note: note, Gap: gap, Groups: []Group{{Rule: "test", Count: count, Lines: lines}}}
	}
	if gap != "" {
		return Result{Outcome: Gap, Note: note, Gap: gap}
	}
	return Result{Outcome: OK, Note: note}
}

// testNote is the note of a run that go test finished, or of one not started
// because no package runs on the host: "host <host>, seed <seed>", then each
// part that applies, each after "; ": the failed tests, the failed packages,
// why the race detector did not run, the packages that do not build here, the
// packages that the run's settings leave out, the skipped tests, and the tags
// whose tests were compiled and not run.
func testNote(host repo.Platform, seed int64, tests, packages int, noRace string, notBuilt, excluded, skipped int, testTags []string) string {
	note := fmt.Sprintf("host %s, seed %d", host, seed)
	if tests != 0 {
		note += fmt.Sprintf("; %d %s failed", tests, plural(tests, "test", "tests"))
	}
	if packages != 0 {
		note += fmt.Sprintf("; %d %s failed", packages, plural(packages, "package", "packages"))
	}
	if noRace != "" {
		note += "; without the race detector: " + noRace
	}
	if notBuilt != 0 {
		note += "; " + notBuiltHere(notBuilt)
	}
	if excluded != 0 {
		note += fmt.Sprintf("; %d %s with the race detector or cgo", excluded, plural(excluded, "package does not build", "packages do not build"))
	}
	if skipped != 0 {
		note += fmt.Sprintf("; %d %s skipped", skipped, plural(skipped, "test", "tests"))
	}
	if len(testTags) != 0 {
		note += "; tests behind tags " + strings.Join(testTags, ", ") + " compiled, not run"
	}
	return note
}

// reproduceLine is the command that reproduces a failed run of in's module
// from the folder gofloor was run in (C13): "Reproduce: [cd <folder> && ]env
// GOTOOLCHAIN=<toolchain> CGO_ENABLED=<0|1> go test [-race ]-shuffle=<seed>
// <pkgs>", with CGO_ENABLED=1 when cgo is true.
func reproduceLine(in Input, cgo, race bool, seed int64, pkgs []string) string {
	cd := ""
	if rel := relative(in.Dir, in.Module.Dir); rel != "." {
		cd = "cd " + shellWord(rel) + " && "
	}
	enabled := 0
	if cgo {
		enabled = 1
	}
	raceFlag := ""
	if race {
		raceFlag = "-race "
	}
	return fmt.Sprintf("Reproduce: %senv GOTOOLCHAIN=%s CGO_ENABLED=%d go test %s-shuffle=%d %s",
		cd, in.Go.Toolchain, enabled, raceFlag, seed, strings.Join(pkgs, " "))
}

// shellWord writes the folder dir for a command that bash and fish read alike:
// as it is when it holds only ASCII letters, digits, /, ., _ and -, else in
// single quotes, which both shells read alike only when dir holds no single
// quote and no backslash: inside them fish reads \\ as one backslash and \'
// as a quote, and bash reads every backslash as it is. A dir that holds a
// single quote is written as it is; one that holds a backslash is quoted all
// the same.
func shellWord(dir string) string {
	plain := !strings.ContainsFunc(dir, func(c rune) bool {
		return !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("/._-", c))
	})
	if plain || strings.Contains(dir, "'") {
		return dir
	}
	return "'" + dir + "'"
}

// testEvent is the part of one go test -json event that test reads; real
// events also carry Time, Elapsed and, from go1.27, OutputType.
type testEvent struct {
	Action, Package, Test, Output, ImportPath, FailedBuild string
}

// decodeEvents decodes each non-empty line of stdout as a test event. bad is
// the first line that does not decode, or decodes with no Action ("{}",
// "null"), or empty when every line is an event.
func decodeEvents(stdout string) (events []testEvent, bad string) {
	for line := range strings.Lines(stdout) {
		line = strings.TrimSuffix(line, "\n")
		if line == "" {
			continue
		}
		var e testEvent
		if err := json.Unmarshal([]byte(line), &e); err != nil || e.Action == "" {
			return nil, line
		}
		events = append(events, e)
	}
	return events, ""
}

// byPackage holds test names by package path.
type byPackage map[string]map[string]bool

// add puts the test name of the package pkg in b.
func (b byPackage) add(pkg, name string) {
	if b[pkg] == nil {
		b[pkg] = map[string]bool{}
	}
	b[pkg][name] = true
}

// leaves counts, package by package, the names of b that no other name of the
// same package extends with /.
func (b byPackage) leaves() int {
	n := 0
	for _, names := range b {
		n += leaves(names)
	}
	return n
}

// failures is the reading of one test stream, held as sets by package and test
// name so that the readings of two runs merge by union: tests, the failed tests
// of each package with a failed test and no failed build; packages, the failed
// packages with no failed test and no failed build; builds, the packages whose
// fail event names a failed build; skipped, the tests with a skip event;
// reported, the tests with a pass or fail event. group holds the packages of
// the FAIL group in the order each first appears, and lines their output.
type failures struct {
	tests, skipped, reported byPackage
	packages, builds         map[string]bool
	group                    []string
	lines                    []string
}

// skippedTests counts the tests that skipped themselves: a skip event and no
// pass or fail event, by package and test name; of those, a name that another
// extends with / is not counted, as for failed tests (R4).
func (f failures) skippedTests() int {
	only := byPackage{}
	for p, names := range f.skipped {
		for name := range names {
			if !f.reported[p][name] {
				only.add(p, name)
			}
		}
	}
	return only.leaves()
}

// readFailures reads events. A failed package's lines are, in stream order,
// the output of its failed tests, or for a package with none its own output
// outside any test, and in both cases the output of each test that was running
// when the package's binary died: a run event and no pass, fail or skip. A
// test that dies by log.Fatal, os.Exit, a panic on a goroutine the test
// started, or the timeout gets no fail event, and its output holds the cause.
// A package whose build failed enters the group only on the target
// (withBuilds), with the output of each failed build once, under the first
// package that names it. The tests with a skip event and those with a pass or
// fail event are recorded whatever failed.
func readFailures(events []testEvent, withBuilds bool) failures {
	type test struct{ pkg, name string }
	f := failures{tests: byPackage{}, skipped: byPackage{}, reported: byPackage{},
		packages: map[string]bool{}, builds: map[string]bool{}}
	var order []string
	seen := map[string]bool{}
	failedTests := byPackage{}
	failedBuild := map[string]string{} // by failed package; "" when its build did not fail
	started, ended := map[test]bool{}, map[test]bool{}
	for _, e := range events {
		if e.Package != "" && !seen[e.Package] {
			seen[e.Package] = true
			order = append(order, e.Package)
		}
		if e.Package == "" || e.Test == "" {
			if e.Action == "fail" && e.Package != "" {
				failedBuild[e.Package] = e.FailedBuild
			}
			continue
		}
		t := test{e.Package, e.Test}
		switch e.Action {
		case "run":
			started[t] = true
		case "pass":
			ended[t] = true
			f.reported.add(e.Package, e.Test)
		case "skip":
			ended[t] = true
			f.skipped.add(e.Package, e.Test)
		case "fail":
			ended[t] = true
			f.reported.add(e.Package, e.Test)
			failedTests.add(e.Package, e.Test)
		}
	}
	// output appends the output events of package p that keep says to keep.
	output := func(f *failures, p string, keep func(e testEvent) bool) {
		for _, e := range events {
			if e.Action == "output" && e.Package == p && keep(e) {
				f.lines = append(f.lines, outputLines(e.Output)...)
			}
		}
	}
	running := func(e testEvent) bool {
		t := test{e.Package, e.Test}
		return e.Test != "" && started[t] && !ended[t]
	}

	printed := map[string]bool{} // the failed builds whose output is in lines
	for _, p := range order {
		tests := failedTests[p]
		build, failed := failedBuild[p]
		switch {
		case build != "":
			f.builds[p] = true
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
			f.tests[p] = tests
			f.group = append(f.group, p)
			output(&f, p, func(e testEvent) bool { return tests[e.Test] || running(e) })
		case failed:
			f.packages[p] = true
			f.group = append(f.group, p)
			output(&f, p, func(e testEvent) bool { return e.Test == "" || running(e) })
		}
	}
	return f
}

// foreignBuild returns the import path of the first failed build that a fail
// event names and that is not the module's own, with the output lines of that
// build; the import path is FailedBuild's text before its first space, without
// a " [<pkg>.test]" suffix. The module's own are module, a path below it
// (module/...), and the root package's external test package and test binary,
// module_test and module.test. False when there is none.
func foreignBuild(events []testEvent, module string) (path string, lines []string, ok bool) {
	for _, e := range events {
		if e.Action != "fail" || e.FailedBuild == "" {
			continue
		}
		path, _, _ = strings.Cut(e.FailedBuild, " ")
		if path == module || strings.HasPrefix(path, module+"/") || path == module+"_test" || path == module+".test" {
			continue
		}
		for _, b := range events {
			if b.Action == "build-output" && b.ImportPath == e.FailedBuild {
				lines = append(lines, outputLines(b.Output)...)
			}
		}
		return path, lines, true
	}
	return "", nil, false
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

// excludedGap is the gap for n packages that the test run's own settings, the
// race detector or cgo, leave out.
func excludedGap(n int) string {
	if n == 1 {
		return "1 package does not build with the race detector or with cgo, so its tests did not run"
	}
	return fmt.Sprintf("%d packages do not build with the race detector or with cgo, so their tests did not run", n)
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
