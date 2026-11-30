package checks

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/tools"
)

// Test runs the module's tests on the host with the race detector and the seed of
// 5, rule 11, without discovered tags (rules 4, 6), then, without the race
// detector and cgo, each package with a test file that compiles without them
// and a file that compiles without them and that run leaves out (rule 13). A
// failure in either run fails; what the host lacks is a named gap (5.1),
// whatever the outcome. After: compromised and build. StopNote is what a check
// that lists test prints when test fails (the crap design's 6.4).
var Test = Check{
	Name: "test", NeedsPackages: true, NeedsDependencies: true,
	After: []string{"compromised", "build"}, StopNote: "the tests failed", Run: test,
}

// testCommand names the first test run in the results of a run that could not
// run.
const testCommand = "go test -json ./..."

// secondCommand names the second test run, and the one plain run when there is
// no first run, in the results of a run that could not run (R1, point 10).
const secondCommand = "go test -json (without the race detector and cgo)"

// test decides the race detector and the packages the host reaches before any
// command (5.1, M3), then runs go test -json on the host: first with the race
// detector and cgo where the host has them, then without both for the folders
// of HostPlan.Plain. It judges each run alone and merges the two readings.
func test(ctx context.Context, in Input) Result {
	cc, noRace := raceDetector(ctx, in)
	hp := repo.PlanHost(in.Module, in.Go.Toolchain, in.Host, cc, noRace == "")
	if hp.Packages == 0 && len(hp.Left) == 0 && len(hp.Plain) == 0 {
		return Result{Outcome: NotRun, Note: NoPackages}
	}
	// The run never goes without the seed: an order that changes with each run
	// could turn a failure into a pass (5, rule 11).
	seed, err := repo.Seed(in.Module)
	if err != nil {
		return seedError(hp, err)
	}
	p := testPlan{in: in, hp: hp, cc: cc, noRace: noRace, seed: seed}
	if hp.Packages == 0 && len(hp.Plain) == 0 {
		return p.withoutRuns()
	}

	runs := p.startRuns(ctx)
	// The first run could not run, so the second is not started (R1, point 6); or,
	// with no first run, the one plain run could not run.
	if len(runs) == 1 && runs[0].failed != nil {
		r := *runs[0].failed
		r.Gap, _ = p.gaps(runs)
		return r
	}
	gap, notBuilt := p.gaps(runs)

	all, second := p.readings(runs)
	onTarget := in.Host == repo.Target
	note := testNoteParts{host: in.Host, seed: seed, leftFiles: hp.LeftFiles, raceOrCgoFiles: hp.RaceOrCgoFiles}
	note.failedTests = all.tests.leaves()
	// On the target a package whose build failed is a failed package, and one
	// that failed with no named test in one run and failed to build in the other
	// counts once (R1, point 7).
	failedPackages := maps.Clone(all.packages)
	if onTarget {
		maps.Copy(failedPackages, all.builds)
	}
	note.failedPackages = len(failedPackages)
	note.noRace = noRace
	if second == nil {
		note.plainTested = len(hp.Plain)
	}
	note.notBuilt = notBuilt
	note.skipped = all.skippedTests()
	note.testTags = in.Tags.TestTags

	if count := note.failedTests + note.failedPackages; count != 0 {
		return Result{Outcome: Fail, Note: testNote(note), Gap: gap, Groups: []Group{{Rule: "test", Count: count, Lines: p.failedLines(runs, second)}}}
	}
	if second != nil {
		r := *second
		r.Gap = gap
		return r
	}
	if gap != "" {
		return Result{Outcome: Gap, Note: testNote(note), Gap: gap}
	}
	return Result{Outcome: OK, Note: testNote(note)}
}

// raceDetector gives cc, which reports whether the host has a working C
// compiler (Go.CCWorks), and noRace, which is why the race detector cannot run
// on in.Host, "this platform has none" or "no working C compiler", and empty
// when it runs (0.1 design, 5, rule 6).
func raceDetector(ctx context.Context, in Input) (cc bool, noRace string) {
	cc = in.Go.CCWorks(ctx)
	switch {
	case !repo.RaceSupported(in.Host):
		noRace = "this platform has none"
	case repo.RaceNeedsCgo(in.Host) && !cc:
		noRace = "no working C compiler"
	}
	return cc, noRace
}

// testPlan is one run of test once its plan is made: the input, the host plan,
// whether the host has a working C compiler, why the race detector cannot run
// (empty when it runs), and the seed of 0.1 design 5, rule 11.
type testPlan struct {
	in     Input
	hp     repo.HostPlan
	cc     bool
	noRace string
	seed   int64
}

// seedError gives the error result of a seed that cannot be computed: noted for
// the plain run when there is no first run and the plain run would start, else
// for the first run; its text names the error, escaped (R8, point 4; X18).
func seedError(hp repo.HostPlan, err error) Result {
	// The result names the plain run when there is no first run and the
	// plain run would start, and the first run otherwise (R8, point 4).
	name := testCommand
	if hp.Packages == 0 && len(hp.Plain) != 0 {
		name = secondCommand
	}
	// The error names a file of the repository (X18).
	return Result{
		Outcome: Error, Note: name + " could not run",
		Text: []string{"the shuffle seed could not be computed: " + Printable(err.Error())},
	}
}

// withoutRuns gives the gap of a host on which no test run starts: the host gap
// and the gaps of the test files that no run reaches, with the note, and no
// race gap (R7).
func (p testPlan) withoutRuns() Result {
	note := testNoteParts{host: p.in.Host, seed: p.seed, leftFiles: p.hp.LeftFiles, raceOrCgoFiles: p.hp.RaceOrCgoFiles}
	// No test runs, so the race gap is not named; the gaps of the test files
	// that no run reaches are named beside the host gap (R7). The host gap
	// always has a package to name here: with Left empty too, test returned no
	// packages before it called this.
	note.notBuilt = len(p.hp.Left)
	gap := append([]string{hostGap(p.in.Host, len(p.hp.Left))}, testFileGaps(p.in.Host, p.hp)...)
	return Result{Outcome: Gap, Note: testNote(note), Gap: strings.Join(gap, "; ")}
}

// startRuns starts the first run when the host plan has packages, then the run
// without the race detector and cgo when Plain is not empty and the first run
// did not fail to run (R1, point 6); gives the runs started, in that order.
func (p testPlan) startRuns(ctx context.Context) []testRun {
	onTarget := p.in.Host == repo.Target
	module := p.in.Module.GoMod.Module
	shuffle := fmt.Sprintf("-shuffle=%d", p.seed)
	var runs []testRun // the runs started, in order
	if p.hp.Packages != 0 {
		args := []string{"test", "-json"}
		if p.noRace == "" {
			args = append(args, "-race")
		}
		args = append(args, shuffle, "./...")
		runs = append(runs, judgeRun(testCommand, p.cc, p.noRace == "", p.in.Go.OnHost(ctx, p.cc, args...), module, onTarget))
		if runs[0].failed != nil {
			return runs
		}
	}
	if len(p.hp.Plain) != 0 {
		args := []string{"test", "-json", shuffle}
		if p.hp.Packages == 0 {
			args = append(args, "./...")
		} else {
			for _, dir := range p.hp.Plain {
				args = append(args, folderArg(dir))
			}
		}
		runs = append(runs, judgeRun(secondCommand, false, false, p.in.Go.OnHost(ctx, false, args...), module, onTarget))
	}
	return runs
}

// gaps gives the gap of runs, the runs started: the race gap when the race
// detector cannot run, then, once a stream was read, the host gap and the gaps
// of the test files that no run reaches (Q1). notBuilt is the host gap's
// number; off the target it also counts the packages that failed to build (M3;
// R8, point 7).
func (p testPlan) gaps(runs []testRun) (gap string, notBuilt int) {
	onTarget := p.in.Host == repo.Target
	var named []string
	if p.noRace != "" {
		named = append(named, "the race detector cannot run ("+p.noRace+"), so the tests ran without it")
	}
	read := false
	builds := map[string]bool{}
	for _, r := range runs {
		read = read || r.read
		maps.Copy(builds, r.f.builds)
	}
	notBuilt = len(p.hp.Left)
	// Off the target, test runs only after build has passed for the target, so a
	// package that fails to build fails because of the host and counts with the
	// packages that do not build here (M3), once over both runs, also from a run
	// that could not run after its stream was read; on the target it is a
	// failure.
	if !onTarget {
		notBuilt += len(builds)
	}
	if read {
		if notBuilt != 0 {
			named = append(named, hostGap(p.in.Host, notBuilt))
		}
		named = append(named, testFileGaps(p.in.Host, p.hp)...)
	}
	return strings.Join(named, "; "), notBuilt
}

// readings gives the union of the readings of the runs that ran, and the result
// of the run without the race detector and cgo when it could not run, nil
// otherwise.
func (p testPlan) readings(runs []testRun) (all failures, second *Result) {
	// A run that could not run gives the note no counts (N6).
	var ran []failures
	// second is the result of the run without the race detector and cgo, the
	// second or the one plain run, when it could not run; nil otherwise. Only
	// that run can be one that could not run here.
	for _, r := range runs {
		if r.failed != nil {
			second = r.failed
			continue
		}
		ran = append(ran, r.f)
	}
	return union(ran...), second
}

// failedLines gives the lines of the FAIL group: for each run that ran with
// failures its lines, its Seed line and its Reproduce line; then, when the
// plain run could not run, the line naming it and its text (R1, point 6; R8,
// point 6).
func (p testPlan) failedLines(runs []testRun, second *Result) []string {
	onTarget := p.in.Host == repo.Target
	module := p.in.Module.GoMod.Module
	var lines []string
	for _, r := range runs {
		if r.failed != nil || r.f.count(onTarget) == 0 {
			continue
		}
		pkgs := make([]string, len(r.f.group))
		for i, pkg := range r.f.group {
			pkgs[i] = packageArg(module, pkg)
		}
		lines = append(lines, r.f.lines...)
		lines = append(lines, fmt.Sprintf("Seed: %d", p.seed), reproduceLine(p.in, r.cgo, r.race, p.seed, pkgs))
	}
	// Beside the findings of the first run, a second run that could not run
	// still shows how it ended and what it printed, as build shows a tag set
	// that could not run (R1, point 6; R8, point 6).
	if second != nil {
		lines = append(lines, secondCommand+" could not run:")
		lines = append(lines, second.Text...)
	}
	return lines
}

// testRun is one go test command of test and what test read of it.
type testRun struct {
	cgo, race bool     // the run's settings, for its Reproduce line
	f         failures // the reading of its stream; empty when the stream was not read
	read      bool     // whether its stream was read (Q1)
	failed    *Result  // the result of a run that could not run; nil when it ran
}

// judgeRun judges the output out of the go test command name, run with cgo and
// race as given, for the module whose path is module, as test judges every run
// (R1, point 5). A run that could not start or was stopped, printed a line that
// is not a test event, or could not build a package outside the module (M7)
// could not run, and its stream is not read; one that exited with a code that
// no failure in its stream explains could not run after its stream was read.
// The result of a run that could not run names the command and has no gap.
func judgeRun(name string, cgo, race bool, out tools.Output, module string, onTarget bool) testRun {
	run := testRun{cgo: cgo, race: race}
	// A run that could not start or was stopped is judged before its stream,
	// which can end in the middle of a line.
	if out.Code == -1 {
		r := couldNotRun(name, out)
		run.failed = &r
		return run
	}
	events, bad := decodeEvents(out.Stdout)
	if bad != "" {
		run.failed = &Result{
			Outcome: Error, Note: name + " could not run",
			Text: []string{"go test printed a line that is not a test event:", "  " + bad},
		}
		return run
	}
	// A toolchain that cannot build a package outside the module, such as
	// runtime/cgo with a C compiler that cannot compile, is not a failure of the
	// code (M7), on any host and whatever else failed.
	if path, lines, ok := foreignBuild(events, module); ok {
		text := append([]string{"go test could not build " + path + ", which is not part of this module:"}, indented(lines)...)
		run.failed = &Result{Outcome: Error, Note: name + " could not run", Text: text}
		return run
	}
	run.f, run.read = readFailures(events, onTarget), true
	if out.Code != 0 && (out.Code != 1 || run.f.count(true) == 0) {
		r := couldNotRun(name, out)
		run.failed = &r
	}
	return run
}

// folderArg writes the slash path dir of a package folder, "." for the module's
// own, as the Reproduce line writes a package: "." or "./<dir>".
func folderArg(dir string) string {
	if dir == "." {
		return "."
	}
	return "./" + dir
}

// testNoteParts is what the note of test says: the host and the seed, then the
// counts and texts of its parts, each printed only when it is not zero or
// empty.
type testNoteParts struct {
	host           repo.Platform
	seed           int64
	failedTests    int      // the failed tests (R6, part 1)
	failedPackages int      // the failed packages (part 2)
	noRace         string   // why the race detector did not run (part 3)
	plainTested    int      // the packages tested without the race detector and cgo (part 4)
	notBuilt       int      // the packages that do not build here, the host gap's number (part 5)
	leftFiles      int      // the test files that do not build here (part 6)
	raceOrCgoFiles int      // the test files that need the race detector or cgo (part 7)
	skipped        int      // the skipped tests (part 8)
	testTags       []string // the tags whose tests were compiled and not run (part 9)
}

// testNote is the note of a run that go test finished, or of one not started
// because no package runs on the host: "host <host>, seed <seed>", then each
// part of p that applies, each after "; ", in the order of R6: the failed
// tests, the failed packages, why the race detector did not run, the packages
// tested without the race detector and cgo, the packages that do not build
// here, the test files that do not build here, the test files that need the
// race detector or cgo, the skipped tests, and the tags whose tests were
// compiled and not run.
func testNote(p testNoteParts) string {
	note := fmt.Sprintf("host %s, seed %d", p.host, p.seed)
	if n := p.failedTests; n != 0 {
		note += fmt.Sprintf("; %d %s failed", n, plural(n, "test", "tests"))
	}
	if n := p.failedPackages; n != 0 {
		note += fmt.Sprintf("; %d %s failed", n, plural(n, "package", "packages"))
	}
	if p.noRace != "" {
		note += "; without the race detector: " + p.noRace
	}
	if n := p.plainTested; n != 0 {
		note += fmt.Sprintf("; %d %s tested without the race detector and cgo", n, plural(n, "package", "packages"))
	}
	if p.notBuilt != 0 {
		note += "; " + notBuiltHere(p.notBuilt)
	}
	switch n := p.leftFiles; {
	case n == 1:
		note += "; 1 test file does not build here"
	case n > 1:
		note += fmt.Sprintf("; %d test files do not build here", n)
	}
	switch n := p.raceOrCgoFiles; {
	case n == 1:
		note += "; 1 test file needs the race detector or cgo"
	case n > 1:
		note += fmt.Sprintf("; %d test files need the race detector or cgo", n)
	}
	if n := p.skipped; n != 0 {
		note += fmt.Sprintf("; %d %s skipped", n, plural(n, "test", "tests"))
	}
	if len(p.testTags) != 0 {
		note += "; tests behind tags " + strings.Join(p.testTags, ", ") + " compiled, not run"
	}
	return note
}

// reproduceLine is the command that reproduces a failed run of in's module
// from the folder gofloor was run in (C13): "Reproduce: [cd <folder> && ]env
// GOTOOLCHAIN=<toolchain> CGO_ENABLED=<0|1> go test [-race ]-shuffle=<seed>
// <rest>", with CGO_ENABLED=1 when cgo is true and rest the words after the
// seed's flag (V4). The whole line goes through Printable, since a folder's
// name comes from the repository and could forge a Result line or hide one in
// a terminal (X18); report escapes it too but keeps a tab (7, rule 11). For a
// folder or a package with a rune that is not printable, the command does not
// run as printed.
func reproduceLine(in Input, cgo, race bool, seed int64, rest []string) string {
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
	return Printable(fmt.Sprintf("Reproduce: %senv GOTOOLCHAIN=%s CGO_ENABLED=%d go test %s-shuffle=%d %s",
		cd, in.Go.Toolchain, enabled, raceFlag, seed, strings.Join(rest, " ")))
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
		return (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') && !strings.ContainsRune("/._-", c)
	})
	if plain || strings.Contains(dir, "'") {
		return dir
	}
	return "'" + dir + "'"
}

// testEvent is the part of one go test -json event that test reads; real
// events also carry Time, Elapsed and, from go1.27, OutputType.
type testEvent struct {
	Action      string `json:"Action"`
	Package     string `json:"Package"`
	Test        string `json:"Test"`
	Output      string `json:"Output"`
	ImportPath  string `json:"ImportPath"`
	FailedBuild string `json:"FailedBuild"`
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

// addAll puts every test name of o in b.
func (b byPackage) addAll(o byPackage) {
	for pkg, names := range o {
		for name := range names {
			b.add(pkg, name)
		}
	}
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

// count is the number of failures in f: its failed tests, counted as leaves,
// and its failed packages, with its failed builds when withBuilds.
func (f failures) count(withBuilds bool) int {
	n := f.tests.leaves() + len(f.packages)
	if withBuilds {
		n += len(f.builds)
	}
	return n
}

// union is the reading of the streams of fs together: each set the union of
// theirs, so that a test, a package or a build counts once over both runs, by
// package and test name (N5; R1, point 7; R4). Its group and lines are empty:
// each run prints its own.
func union(fs ...failures) failures {
	u := failures{
		tests: byPackage{}, skipped: byPackage{}, reported: byPackage{},
		packages: map[string]bool{}, builds: map[string]bool{},
	}
	for _, f := range fs {
		u.tests.addAll(f.tests)
		u.skipped.addAll(f.skipped)
		u.reported.addAll(f.reported)
		maps.Copy(u.packages, f.packages)
		maps.Copy(u.builds, f.builds)
	}
	return u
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
	f := failures{
		tests: byPackage{}, skipped: byPackage{}, reported: byPackage{},
		packages: map[string]bool{}, builds: map[string]bool{},
	}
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
	// output appends to f's lines the output events of package p that keep says
	// to keep.
	output := func(p string, keep func(e testEvent) bool) {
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
			output(p, func(e testEvent) bool { return tests[e.Test] || running(e) })
		case failed:
			f.packages[p] = true
			f.group = append(f.group, p)
			output(p, func(e testEvent) bool { return e.Test == "" || running(e) })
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
	return len(leafNames(tests))
}

// leafNames gives the names in names that no other of them extends with /,
// sorted: the failed tests that the failed-run block of crap names, and that
// leaves counts.
func leafNames(names map[string]bool) []string {
	var found []string
	for name := range names {
		leaf := true
		for other := range names {
			if strings.HasPrefix(other, name+"/") {
				leaf = false
				break
			}
		}
		if leaf {
			found = append(found, name)
		}
	}
	slices.Sort(found)
	return found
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

// testFileGaps are the gaps of R3 for the test files of hp that no run on host
// reaches, in the order of R6, each when its count is not zero: those that do
// not build for host (part of the host gap), then those that need the race
// detector or cgo.
func testFileGaps(host repo.Platform, hp repo.HostPlan) []string {
	var gaps []string
	switch n := hp.LeftFiles; {
	case n == 1:
		gaps = append(gaps, fmt.Sprintf("1 test file does not build for this host (%s), so its tests did not run", host))
	case n > 1:
		gaps = append(gaps, fmt.Sprintf("%d test files do not build for this host (%s), so their tests did not run", n, host))
	}
	switch n := hp.RaceOrCgoFiles; {
	case n == 1:
		gaps = append(gaps, "1 test file needs the race detector or cgo, which the test run on this host does not have, so its tests did not run")
	case n > 1:
		gaps = append(gaps, fmt.Sprintf("%d test files need the race detector or cgo, which the test run on this host does not have, so their tests did not run", n))
	}
	return gaps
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
