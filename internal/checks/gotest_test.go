package checks_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/tools"
)

// needsRace skips a test that expects the race detector when this host cannot run it; the race
// gap tests below cover such a host.
func needsRace(t *testing.T, in checks.Input) {
	t.Helper()
	h := repo.Host()
	if !repo.RaceSupported(h) || (repo.RaceNeedsCgo(h) && !in.Go.CCWorks(context.Background())) {
		t.Skipf("the race detector cannot run on this host (%s)", h)
	}
}

// seedOf gives repo.Seed of in's module and fails t on an error.
func seedOf(t *testing.T, in checks.Input) int64 {
	t.Helper()
	seed, err := repo.Seed(in.Module)
	if err != nil {
		t.Fatal(err)
	}
	return seed
}

func TestTestPassesOnTheCleanModule(t *testing.T) {
	in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
	needsRace(t, in)
	r := checks.Test.Run(context.Background(), in)
	want := fmt.Sprintf("host %s, seed %d; tests behind tags integration compiled, not run", repo.Host(), seedOf(t, in))
	if r.Outcome != checks.OK || r.Note != want || r.Gap != "" {
		t.Fatalf("Test = %+v; want note %q", r, want)
	}
}

func TestTestCatchesARace(t *testing.T) {
	in := input(t, floortest.Fixture(t, "test-race"), floortest.Env(t))
	needsRace(t, in)
	r := checks.Test.Run(context.Background(), in)
	if r.Outcome != checks.Fail || len(r.Groups) != 1 {
		t.Fatalf("Test = %+v", r)
	}
	lines := r.Groups[0].Lines
	seed := seedOf(t, in)
	cgo := 0 // on macOS the race detector runs without a C compiler, and then with CGO_ENABLED=0
	if in.Go.CCWorks(context.Background()) {
		cgo = 1
	}
	reproduce := fmt.Sprintf("Reproduce: env GOTOOLCHAIN=%s CGO_ENABLED=%d go test -race -shuffle=%d .", in.Go.Toolchain, cgo, seed)
	if r.Groups[0].Rule != "test" || r.Groups[0].Count != 1 ||
		!slices.ContainsFunc(lines, func(l string) bool { return strings.HasPrefix(l, "--- FAIL: TestCounter") }) ||
		!slices.ContainsFunc(lines, func(l string) bool { return strings.Contains(l, "race detected") }) ||
		!slices.Contains(lines, fmt.Sprintf("Seed: %d", seed)) || lines[len(lines)-1] != reproduce {
		t.Fatalf("lines = %q", lines)
	}
}

func TestTestReportsAFailingTest(t *testing.T) {
	in := input(t, floortest.Fixture(t, "test-fail"), floortest.Env(t))
	r := checks.Test.Run(context.Background(), in)
	if r.Outcome != checks.Fail || !strings.Contains(r.Note, "; 1 test failed") ||
		!slices.ContainsFunc(r.Groups[0].Lines, func(l string) bool { return strings.Contains(l, "Add(2, 3) = -1, want 5") }) {
		t.Fatalf("Test = %+v", r)
	}
}

func TestTestShufflesTheOrder(t *testing.T) {
	r := checks.Test.Run(context.Background(), input(t, floortest.Fixture(t, "test-order"), floortest.Env(t)))
	if r.Outcome != checks.Fail || !slices.ContainsFunc(r.Groups[0].Lines, func(l string) bool { return strings.Contains(l, "ran after") }) {
		t.Fatalf("Test = %+v", r)
	}
}

func TestRaceGapWithoutACompiler(t *testing.T) {
	if !repo.RaceNeedsCgo(repo.Host()) {
		t.Skip("on this host the race detector needs no C compiler, so its gap cannot be provoked (9.3)")
	}
	in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t, "CC=floor-no-such-cc"))
	r := checks.Test.Run(context.Background(), in)
	if r.Outcome != checks.Gap || r.Gap != "the race detector cannot run (no working C compiler), so the tests ran without it" ||
		!strings.Contains(r.Note, "; without the race detector: no working C compiler") {
		t.Fatalf("Test = %+v", r)
	}
}

func TestRaceGapOnAPlatformWithoutIt(t *testing.T) {
	in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
	in.Host = repo.Platform{OS: "plan9", Arch: "amd64"} // a label: the tests still run on this host
	r := checks.Test.Run(context.Background(), in)
	if r.Outcome != checks.Gap || r.Gap != "the race detector cannot run (this platform has none), so the tests ran without it" {
		t.Fatalf("Test = %+v", r)
	}
}

// canned runs Test with go test answering with the stream in testdata/events/<name>.jsonl and
// exit code 1, on the given host label.
func canned(t *testing.T, name string, host repo.Platform) checks.Result {
	t.Helper()
	stream, err := os.ReadFile(filepath.Join("testdata", "events", name+".jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
	in.Host = host
	in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		switch {
		case argv[0] == "go" && argv[1] == "env":
			return tools.Output{Stdout: "gcc\n"}
		case argv[0] == "go" && argv[1] == "test":
			if !slices.Equal(argv[1:4], []string{"test", "-json", "-race"}) || !strings.HasPrefix(argv[4], "-shuffle=") || argv[5] != "./..." {
				t.Errorf("go test argv = %q", argv)
			}
			return tools.Output{Stdout: string(stream), Code: 1}
		}
		return tools.Output{} // gcc --version
	}
	return checks.Test.Run(context.Background(), in)
}

// cannedSeed is the seed canned runs with: that of a copy of the clean module.
func cannedSeed(t *testing.T) int64 {
	t.Helper()
	return seedOf(t, input(t, floortest.Fixture(t, "clean"), floortest.Env(t)))
}

func TestTestSubtestFailure(t *testing.T) {
	r := canned(t, "subtest", repo.Target)
	want := []string{"=== RUN   TestA", "=== RUN   TestA/sub", "    st_test.go:8: got 1, want 2", "--- FAIL: TestA/sub (0.00s)", "--- FAIL: TestA (0.00s)"}
	if r.Outcome != checks.Fail || r.Groups[0].Count != 1 || !slices.Equal(r.Groups[0].Lines[:5], want) || !strings.Contains(r.Note, "; 1 test failed") ||
		!strings.HasSuffix(r.Groups[0].Lines[len(r.Groups[0].Lines)-1], " ./st") {
		t.Fatalf("Test = %+v", r)
	}
}

func TestTestPackageFailsWithoutATest(t *testing.T) {
	r := canned(t, "panic", repo.Target)
	if r.Outcome != checks.Fail || !slices.Contains(r.Groups[0].Lines, "panic: boom") || !strings.Contains(r.Note, "; 1 package failed") {
		t.Fatalf("Test = %+v", r)
	}
}

func TestTestHostGap(t *testing.T) {
	for _, name := range []string{"buildfail", "buildfail-go1.26"} {
		r := canned(t, name, repo.Platform{OS: "darwin", Arch: "arm64"})
		if r.Outcome != checks.Gap || r.Gap != "the code does not build for this host (darwin/arm64), so the tests of 1 package did not run" ||
			!strings.Contains(r.Note, "; 1 package does not build here") || len(r.Groups) != 0 {
			t.Fatalf("%s on darwin/arm64: %+v", name, r)
		}
		r = canned(t, name, repo.Target)
		if r.Outcome != checks.Fail || r.Gap != "" || r.Groups[0].Count != 1 || !slices.Contains(r.Groups[0].Lines, "bf/bf.go:3:23: undefined: undefinedName") {
			t.Fatalf("%s on the target: %+v", name, r)
		}
	}
}

func TestTestMixed(t *testing.T) {
	seed := cannedSeed(t)
	r := canned(t, "mixed", repo.Platform{OS: "darwin", Arch: "arm64"})
	note := fmt.Sprintf("host darwin/arm64, seed %d; 1 test failed; 1 package does not build here; tests behind tags integration compiled, not run", seed)
	if r.Outcome != checks.Fail || r.Groups[0].Count != 1 || r.Note != note ||
		r.Gap != "the code does not build for this host (darwin/arm64), so the tests of 1 package did not run" ||
		slices.ContainsFunc(r.Groups[0].Lines, func(l string) bool { return strings.Contains(l, "undefinedName") }) {
		t.Fatalf("on darwin/arm64: %+v; want the note %q", r, note)
	}
	r = canned(t, "mixed", repo.Target)
	note = fmt.Sprintf("host linux/amd64, seed %d; 1 test failed; 1 package failed; tests behind tags integration compiled, not run", seed)
	if r.Outcome != checks.Fail || r.Groups[0].Count != 2 || r.Gap != "" || r.Note != note {
		t.Fatalf("on the target: %+v; want the note %q", r, note)
	}
}

// TestTestShowsTheTestThatWasRunningWhenItsPackageDied reads died.jsonl, cut from a real run in
// which four packages died: by log.Fatal, by a panic on a goroutine a test started, by the
// timeout, and by the timeout after a test that failed with t.Error. A test that was running then
// has a run event and no end, and its output, which holds the cause, is kept.
func TestTestShowsTheTestThatWasRunningWhenItsPackageDied(t *testing.T) {
	seed := cannedSeed(t)
	r := canned(t, "died", repo.Target)
	note := fmt.Sprintf("host linux/amd64, seed %d; 1 test failed; 3 packages failed; tests behind tags integration compiled, not run", seed)
	if r.Outcome != checks.Fail || r.Note != note || len(r.Groups) != 1 || r.Groups[0].Count != 4 {
		t.Fatalf("Test = %+v; want the note %q", r, note)
	}
	lines := r.Groups[0].Lines
	at := func(line string) int { // the index of the first line that is line, or -1
		return slices.Index(lines, line)
	}
	fatal := slices.IndexFunc(lines, func(l string) bool { return strings.HasSuffix(l, " boom from log.Fatal") })
	timeouts := 0
	for _, l := range lines {
		if l == "panic: test timed out after 3s" {
			timeouts++
		}
	}
	failed, hangs := at("    th_test.go:6: got 1, want 2"), at("=== RUN   TestHangs")
	if fatal < 0 || at("panic: boom in a goroutine") < 0 || timeouts != 2 || failed < 0 || hangs < failed ||
		lines[len(lines)-1] != fmt.Sprintf("Reproduce: env GOTOOLCHAIN=%s CGO_ENABLED=1 go test -race -shuffle=%d ./gp ./hg ./lf ./th", floortest.Toolchain(t), seed) {
		t.Fatalf("lines = %q", lines)
	}
}

// TestTestNoteAndGapInFull runs on a host label without a race detector, with a stream that has a
// failed test, a package that failed without one and a package that does not build: every part of
// the note in its order, and both gaps, the race gap first. The stream is mixed.jsonl followed by
// panic.jsonl.
func TestTestNoteAndGapInFull(t *testing.T) {
	var stream []byte
	for _, name := range []string{"mixed", "panic"} {
		data, err := os.ReadFile(filepath.Join("testdata", "events", name+".jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		stream = append(stream, data...)
	}
	in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
	in.Host = repo.Platform{OS: "plan9", Arch: "amd64"}
	in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		switch {
		case argv[0] == "go" && argv[1] == "env":
			return tools.Output{Stdout: "gcc\n"}
		case argv[0] == "go" && argv[1] == "test":
			return tools.Output{Stdout: string(stream), Code: 1}
		}
		return tools.Output{} // gcc --version
	}
	r := checks.Test.Run(context.Background(), in)
	seed := seedOf(t, in)
	note := fmt.Sprintf("host plan9/amd64, seed %d; 1 test failed; 1 package failed; without the race detector: this platform has none; "+
		"1 package does not build here; tests behind tags integration compiled, not run", seed)
	gap := "the race detector cannot run (this platform has none), so the tests ran without it; " +
		"the code does not build for this host (plan9/amd64), so the tests of 1 package did not run"
	reproduce := fmt.Sprintf("Reproduce: env GOTOOLCHAIN=%s CGO_ENABLED=1 go test -shuffle=%d ./ft ./pi", in.Go.Toolchain, seed)
	if r.Outcome != checks.Fail || r.Note != note || r.Gap != gap || r.Groups[0].Count != 2 ||
		r.Groups[0].Lines[len(r.Groups[0].Lines)-1] != reproduce {
		t.Fatalf("Test = %+v\nwant note %q\ngap %q\nlast line %q", r, note, gap, reproduce)
	}
}

// TestTestPrintsAFailedBuildOnce reads sharedbuild.jsonl, cut from a real run in which two
// packages import a third that does not compile: all three name its build, whose output is printed
// once, under the first.
func TestTestPrintsAFailedBuildOnce(t *testing.T) {
	seed := cannedSeed(t)
	r := canned(t, "sharedbuild", repo.Target)
	want := []string{
		"# example.com/clean/bf",
		"bf/bf.go:3:23: undefined: undefinedName",
		fmt.Sprintf("Seed: %d", seed),
		fmt.Sprintf("Reproduce: env GOTOOLCHAIN=%s CGO_ENABLED=1 go test -race -shuffle=%d ./also ./bf ./uses", floortest.Toolchain(t), seed),
	}
	if r.Outcome != checks.Fail || r.Groups[0].Count != 3 || !slices.Equal(r.Groups[0].Lines, want) ||
		r.Note != fmt.Sprintf("host linux/amd64, seed %d; 3 packages failed; tests behind tags integration compiled, not run", seed) {
		t.Fatalf("Test = %+v", r)
	}
}

// cgoBuildText is the Text of the result of cgobuild.jsonl, cut from a real run of go1.27.3 on the
// clean module with CGO_CFLAGS=-nostdinc, in which runtime/cgo could not be built.
var cgoBuildText = []string{
	"go test could not build runtime/cgo, which is not part of this module:",
	"  # runtime/cgo",
	"  cgo-builtin-prolog:1:10: fatal error: stddef.h: No such file or directory",
	"  compilation terminated.",
}

// TestTestAToolchainThatCannotBuild: a failed build of a package outside the module is a run that
// could not run, on every host, never a failure of the code (M7).
func TestTestAToolchainThatCannotBuild(t *testing.T) {
	for _, host := range []repo.Platform{repo.Target, {OS: "darwin", Arch: "arm64"}} {
		r := canned(t, "cgobuild", host)
		if r.Outcome != checks.Error || r.Note != "go test -json ./... could not run" || r.Gap != "" || len(r.Groups) != 0 ||
			!slices.Equal(r.Text, cgoBuildText) {
			t.Errorf("on %s: Test = %+v", host, r)
		}
	}
}

// TestTestWhichFailedBuildIsTheModules: the import path of a failed build is the text before its
// first space; a package of the module, or the module's own, stays a failure of the code; a path
// that only begins with the module's path is not the module's. A failed build outside the module
// makes the run one that could not run whatever else failed, and keeps the race gap.
func TestTestWhichFailedBuildIsTheModules(t *testing.T) {
	failedTest := `{"Action":"run","Package":"example.com/clean/ft","Test":"TestX"}
{"Action":"output","Package":"example.com/clean/ft","Test":"TestX","Output":"--- FAIL: TestX (0.00s)\n"}
{"Action":"fail","Package":"example.com/clean/ft","Test":"TestX"}
{"Action":"fail","Package":"example.com/clean/ft"}
`
	failedBuild := func(failed string) string {
		return `{"ImportPath":"` + failed + `","Action":"build-output","Output":"# ` + failed + `\n"}
{"ImportPath":"` + failed + `","Action":"build-output","Output":"\n"}
{"ImportPath":"` + failed + `","Action":"build-output","Output":"x.go:1:1: broken\n"}
{"ImportPath":"` + failed + `","Action":"build-fail"}
{"Action":"fail","Package":"example.com/clean/uses","FailedBuild":"` + failed + `"}
`
	}
	// foreign is the Text for the failed build failed, whose import path is path.
	foreign := func(path, failed string) []string {
		return []string{"go test could not build " + path + ", which is not part of this module:", "  # " + failed, "", "  x.go:1:1: broken"}
	}
	raceGap := "the race detector cannot run (this platform has none), so the tests ran without it"
	tests := []struct {
		stream  string
		host    repo.Platform
		outcome checks.Outcome
		text    []string
		gap     string
	}{
		{failedBuild("example.com/clean [example.com/clean.test]"), repo.Target, checks.Fail, nil, ""},
		{failedBuild("example.com/clean/bf"), repo.Target, checks.Fail, nil, ""},
		// The root package's external test package and its test binary are the module's own.
		{failedBuild("example.com/clean_test [example.com/clean.test]"), repo.Target, checks.Fail, nil, ""},
		{failedBuild("example.com/clean.test"), repo.Target, checks.Fail, nil, ""},
		{failedBuild("example.com/cleaner"), repo.Target, checks.Error, foreign("example.com/cleaner", "example.com/cleaner"), ""},
		{failedBuild("example.com/clean_testing"), repo.Target, checks.Error, foreign("example.com/clean_testing", "example.com/clean_testing"), ""},
		{failedBuild("example.com/clean.tester"), repo.Target, checks.Error, foreign("example.com/clean.tester", "example.com/clean.tester"), ""},
		{failedBuild("example.org/dep [example.com/clean/uses.test]"), repo.Target, checks.Error, foreign("example.org/dep", "example.org/dep [example.com/clean/uses.test]"), ""},
		{failedTest + failedBuild("runtime/cgo"), repo.Target, checks.Error, foreign("runtime/cgo", "runtime/cgo"), ""},
		{failedTest + failedBuild("runtime/cgo"), repo.Platform{OS: "plan9", Arch: "amd64"}, checks.Error, foreign("runtime/cgo", "runtime/cgo"), raceGap},
	}
	for _, tt := range tests {
		in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
		in.Host = tt.host
		in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
			switch {
			case argv[0] == "go" && argv[1] == "env":
				return tools.Output{Stdout: "gcc\n"}
			case argv[0] == "go" && argv[1] == "test":
				return tools.Output{Stdout: tt.stream, Code: 1}
			}
			return tools.Output{} // gcc --version
		}
		r := checks.Test.Run(context.Background(), in)
		if r.Outcome != tt.outcome || r.Gap != tt.gap || (tt.outcome == checks.Error) != (r.Note == "go test -json ./... could not run") ||
			!slices.Equal(r.Text, tt.text) {
			t.Errorf("on %s with the stream\n%s: Test = %+v\nwant the text %q", tt.host, tt.stream, r, tt.text)
		}
	}
}

// TestTestBeforeTheRun covers the modules in which go test is not started (M3, R7): no package
// compiles for the host and none is left out of it, or every package is left out, and then the gap
// of R3, point 1 beside the host gap.
func TestTestBeforeTheRun(t *testing.T) {
	darwin := repo.Platform{OS: "darwin", Arch: "arm64"}
	toolsOnly := map[string]string{"t.go": "//go:build tools\n\npackage tools\n"}
	needsCgo := "//go:build cgo\n\npackage cg\n"
	tests := []struct {
		files     map[string]string
		host      repo.Platform
		cc        bool
		outcome   checks.Outcome
		note, gap string // <seed> stands for the seed
	}{
		{toolsOnly, repo.Target, true, checks.NotRun, "no packages", ""},
		// plan9 has no race detector: no race gap is named all the same, since no test ran.
		{toolsOnly, repo.Platform{OS: "plan9", Arch: "amd64"}, true, checks.NotRun, "no packages", ""},
		{
			map[string]string{"l_linux.go": "package l\n"},
			darwin, true, checks.Gap, "host darwin/arm64, seed <seed>; 1 package does not build here",
			"the code does not build for this host (darwin/arm64), so the tests of 1 package did not run",
		},
		{
			map[string]string{"l_linux.go": "package l\n", "cg/g_test.go": needsCgo},
			darwin, false, checks.Gap,
			"host darwin/arm64, seed <seed>; 1 package does not build here; 1 test file needs the race detector or cgo",
			"the code does not build for this host (darwin/arm64), so the tests of 1 package did not run; " +
				"1 test file needs the race detector or cgo, which the test run on this host does not have, so its tests did not run",
		},
		// With no package left out the result stays no packages, as plan 1 has it.
		{map[string]string{"cg/g_test.go": needsCgo}, darwin, false, checks.NotRun, "no packages", ""},
	}
	for _, tt := range tests {
		r, seed, calls := runTest(t, "example.com/before", tt.files, tt.host, tt.cc)
		note := strings.ReplaceAll(tt.note, "<seed>", strconv.FormatInt(seed, 10))
		if len(calls) != 0 || r.Outcome != tt.outcome || r.Gap != tt.gap || r.Note != note {
			t.Errorf("%v on %s: %d commands, Test = %+v", tt.files, tt.host, len(calls), r)
		}
	}
}

// TestTestWithoutASeed: when the seed cannot be computed, no go test starts, neither on a host the
// code builds for nor on one with the host gap alone, whose note would carry the seed.
func TestTestWithoutASeed(t *testing.T) {
	for _, host := range []repo.Platform{repo.Target, {OS: "darwin", Arch: "arm64"}} {
		dir := floortest.WriteModule(t, map[string]string{
			"go.mod":     goMod(t, "example.com/noseed"),
			"l_linux.go": "package l\n",
		})
		in := input(t, dir, floortest.Env(t))
		in.Host = host
		in.Module.HasGoSum = true // there is no go.sum, so repo.Seed cannot read it
		_, err := repo.Seed(in.Module)
		if err == nil {
			t.Fatal("repo.Seed gave no error for a go.sum that does not exist")
		}
		started := false
		in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
			if argv[0] == "go" && argv[1] == "test" {
				started = true
			}
			return tools.Output{Stdout: "gcc\n"}
		}
		r := checks.Test.Run(context.Background(), in)
		want := []string{"the shuffle seed could not be computed: " + err.Error()}
		if started || r.Outcome != checks.Error || r.Note != "go test -json ./... could not run" || !slices.Equal(r.Text, want) {
			t.Errorf("on %s: started %v, Test = %+v", host, started, r)
		}
	}
	// With no first run the run that would start is the plain one, named as the second command
	// (R8, point 4).
	dir := floortest.WriteModule(t, func() map[string]string {
		files := maps.Clone(nofirstFiles)
		files["go.mod"] = goMod(t, "example.com/nofirst")
		return files
	}())
	in := input(t, dir, floortest.Env(t))
	in.Host = repo.Target
	in.Module.HasGoSum = true // there is no go.sum, so repo.Seed cannot read it
	_, err := repo.Seed(in.Module)
	if err == nil {
		t.Fatal("repo.Seed gave no error for a go.sum that does not exist")
	}
	started := false
	in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		if argv[0] == "go" && argv[1] == "test" {
			started = true
		}
		return tools.Output{Stdout: "gcc\n"}
	}
	r := checks.Test.Run(context.Background(), in)
	want := []string{"the shuffle seed could not be computed: " + err.Error()}
	if started || r.Outcome != checks.Error || r.Note != second+" could not run" || !slices.Equal(r.Text, want) {
		t.Errorf("with no first run: started %v, Test = %+v", started, r)
	}
}

// TestTestSeedErrorIsEscaped: the seed's error names a Go file of the repository, which can hold a
// line break and ESC; the text writes it escaped, so that it can forge no Result line and hide
// none in a terminal (X18). The file is only named, never made.
func TestTestSeedErrorIsEscaped(t *testing.T) {
	dir := floortest.WriteModule(t, map[string]string{"go.mod": goMod(t, "example.com/noseed"), "l.go": "package l\n"})
	in := input(t, dir, floortest.Env(t))
	in.Host = repo.Target
	in.Module.GoFiles = append(in.Module.GoFiles, "_x\nResult: PASS\x1b[8m.go")
	_, err := repo.Seed(in.Module)
	var pe *fs.PathError
	if !errors.As(err, &pe) {
		t.Fatalf("repo.Seed gave %v; want the error of a file that does not exist", err)
	}
	in.Go.Exec = func(context.Context, string, []string, []string) tools.Output { return tools.Output{Stdout: "gcc\n"} }
	r := checks.Test.Run(context.Background(), in)
	want := "the shuffle seed could not be computed: " + pe.Op + " " + filepath.Join(dir, `_x\nResult: PASS\x1b[8m.go`) + ": " + pe.Err.Error()
	if r.Outcome != checks.Error || len(r.Text) != 1 {
		t.Fatalf("Test = %+v", r)
	}
	if text := r.Text[0]; strings.Contains(text, "\n") || strings.Contains(text, "\x1b") || text != want {
		t.Errorf("Text[0] = %q; want %q", text, want)
	}
}

// TestTestCouldNotRun: an exit code other than 0 or 1, or an exit 1 that no failure in the stream
// explains, is a run that could not run (M7); the race gap is kept, since go test ran.
func TestTestCouldNotRun(t *testing.T) {
	tests := []struct {
		out   tools.Output
		host  repo.Platform
		first string
		gap   string
	}{
		{tools.Output{Code: 1, Stderr: "no packages to test\n"}, repo.Target, "go test -json ./... exited with 1:", ""},
		{tools.Output{Code: 2, Stderr: "go: updates to go.mod needed\n"}, repo.Target, "go test -json ./... exited with 2:", ""},
		{tools.Output{Code: -1, Err: errors.New("signal: killed")}, repo.Target, "go test -json ./... could not start or was stopped: signal: killed", ""},
		// Stopped in the middle of a line: judged before the stream is read.
		{
			tools.Output{Code: -1, Err: errors.New("signal: interrupt"), Stdout: "{\"Action\":\"start\",\"Package\":\"example.com/clean\"}\n{\"Action\":\"out"},
			repo.Target, "go test -json ./... could not start or was stopped: signal: interrupt", "",
		},
		{
			tools.Output{Code: 1},
			repo.Platform{OS: "plan9", Arch: "amd64"},
			"go test -json ./... exited with 1:",
			"the race detector cannot run (this platform has none), so the tests ran without it",
		},
	}
	for _, tt := range tests {
		in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
		in.Host = tt.host
		in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
			if argv[1] == "test" {
				return tt.out
			}
			return tools.Output{Stdout: "gcc\n"}
		}
		r := checks.Test.Run(context.Background(), in)
		if r.Outcome != checks.Error || r.Note != "go test -json ./... could not run" || len(r.Text) == 0 || r.Text[0] != tt.first || r.Gap != tt.gap {
			t.Errorf("Test with %+v on %s = %+v", tt.out, tt.host, r)
		}
	}
}

// TestTestReproduceNamesTheFolderAndThePackages: the Reproduce line goes to the module's folder
// from the folder the command was run in, or to its full path when no relative path leads there,
// in single quotes when it holds a character other than letters, digits, /, ., _ and - unless it
// holds a quote itself; it writes the module's own package as . and a package outside the module
// as it is (C13).
func TestTestReproduceNamesTheFolderAndThePackages(t *testing.T) {
	stream := `{"Action":"output","Package":"example.com/clean","Test":"TestX","Output":"--- FAIL: TestX (0.00s)\n"}
{"Action":"fail","Package":"example.com/clean","Test":"TestX"}
{"Action":"fail","Package":"example.com/clean"}
{"Action":"output","Package":"example.org/other","Output":"FAIL\texample.org/other\t0.001s\n"}
{"Action":"fail","Package":"example.org/other"}
`
	base := t.TempDir()
	module := func(name string) string { // a copy of the clean module in base/name
		dir := filepath.Join(base, name)
		if err := os.CopyFS(dir, os.DirFS(floortest.Fixture(t, "clean"))); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	// quoted writes the temporary folder of this machine as the rule says, for the one row whose
	// path is not chosen here.
	quoted := func(dir string) string {
		if strings.ContainsFunc(dir, func(c rune) bool {
			return !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("/._-", c))
		}) {
			return "'" + dir + "'"
		}
		return dir
	}
	plain := module("plain-dir_1.x")
	tests := []struct{ mod, dir, cd string }{
		{plain, plain, ""},
		{plain, base, "cd plain-dir_1.x && "},
		{plain, ".", "cd " + quoted(plain) + " && "}, // filepath.Rel cannot lead from a relative folder to an absolute one
		{module("my module"), base, "cd 'my module' && "},
		{module("it's"), base, "cd it's && "},
	}
	for _, tt := range tests {
		in := input(t, tt.mod, floortest.Env(t))
		in.Dir = tt.dir
		in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
			switch {
			case argv[0] == "go" && argv[1] == "env":
				return tools.Output{Stdout: "gcc\n"}
			case argv[0] == "go" && argv[1] == "test":
				return tools.Output{Stdout: stream, Code: 1}
			}
			return tools.Output{} // gcc --version
		}
		r := checks.Test.Run(context.Background(), in)
		want := fmt.Sprintf("Reproduce: %senv GOTOOLCHAIN=%s CGO_ENABLED=1 go test -race -shuffle=%d . example.org/other", tt.cd, in.Go.Toolchain, seedOf(t, in))
		if r.Outcome != checks.Fail || r.Groups[0].Count != 2 || r.Groups[0].Lines[len(r.Groups[0].Lines)-1] != want {
			t.Errorf("module %s run in %s: Test = %+v; want the last line %q", tt.mod, tt.dir, r, want)
		}
	}
}

// TestTestReproduceIsEscaped: a folder or a package argument that holds a rune that is not
// printable is written escaped in the Reproduce line, so that it can forge no Result line and hide
// none in a terminal; one with no such rune is written as before (X18).
func TestTestReproduceIsEscaped(t *testing.T) {
	stream := func(other string) string { // a failed test in the module's package and a failed package other
		return `{"Action":"output","Package":"example.com/clean","Test":"TestX","Output":"--- FAIL: TestX (0.00s)\n"}
{"Action":"fail","Package":"example.com/clean","Test":"TestX"}
{"Action":"fail","Package":"example.com/clean"}
{"Action":"output","Package":"` + other + `","Output":"FAIL\n"}
{"Action":"fail","Package":"` + other + `"}
`
	}
	tests := []struct {
		name, folder, other, cd, pkg string
	}{
		{
			"a folder with a line break and ESC", "x\nResult: PASS\x1b[8m", "example.org/other",
			`cd 'x\nResult: PASS\x1b[8m' && `, "example.org/other",
		},
		{"a package with a line break", "plain", `example.org/a\nResult: PASS`, "cd plain && ", `example.org/a\nResult: PASS`},
		{"nothing to escape", "plain", "example.org/other", "cd plain && ", "example.org/other"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// A copy of the clean module in base/folder, made in its row, so that a system that
			// refuses one folder's name skips only that row.
			base := t.TempDir()
			mod := filepath.Join(base, tt.folder)
			if err := os.Mkdir(mod, 0o755); err != nil {
				t.Skipf("this system refuses a folder named %q: %v", tt.folder, err)
			}
			if err := os.CopyFS(mod, os.DirFS(floortest.Fixture(t, "clean"))); err != nil {
				t.Fatal(err)
			}
			in := input(t, mod, floortest.Env(t))
			in.Dir = base
			in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
				switch {
				case argv[0] == "go" && argv[1] == "env":
					return tools.Output{Stdout: "gcc\n"}
				case argv[0] == "go" && argv[1] == "test":
					return tools.Output{Stdout: stream(tt.other), Code: 1}
				}
				return tools.Output{} // gcc --version
			}
			r := checks.Test.Run(context.Background(), in)
			if r.Outcome != checks.Fail || len(r.Groups) != 1 {
				t.Fatalf("Test = %+v", r)
			}
			line := r.Groups[0].Lines[len(r.Groups[0].Lines)-1]
			want := fmt.Sprintf("Reproduce: %senv GOTOOLCHAIN=%s CGO_ENABLED=1 go test -race -shuffle=%d . %s", tt.cd, in.Go.Toolchain, seedOf(t, in), tt.pkg)
			if strings.Contains(line, "\n") || strings.Contains(line, "\x1b") || line != want {
				t.Errorf("the last line is %q; want %q", line, want)
			}
		})
	}
}

// testCall is one go test command that Test started, its arguments and its environment.
type testCall struct{ argv, env []string }

// String prints the command's arguments and the values of CGO_ENABLED, GOAMD64 and GOARM64 in its
// environment, and nothing else of the environment, which holds the folders of this machine.
func (c testCall) String() string {
	return fmt.Sprintf("%q CGO_ENABLED=%s GOAMD64=%s GOARM64=%s", c.argv,
		envValue(c.env, "CGO_ENABLED"), envValue(c.env, "GOAMD64"), envValue(c.env, "GOARM64"))
}

// runTestIn runs Test on in with a fake Go command: go env CC prints gcc, which works when cc is
// true, and each go test command gets the next of answers; one more fails t. It returns the result
// and the go test commands in the order they ran.
func runTestIn(t *testing.T, in checks.Input, cc bool, answers ...tools.Output) (checks.Result, []testCall) {
	t.Helper()
	var calls []testCall
	in.Go.Exec = func(_ context.Context, _ string, env []string, argv []string) tools.Output {
		switch {
		case len(argv) > 1 && argv[1] == "env":
			return tools.Output{Stdout: "gcc\n"}
		case slices.Equal(argv, []string{"gcc", "--version"}):
			if cc {
				return tools.Output{}
			}
			return tools.Output{Code: 1}
		case len(argv) > 1 && argv[0] == "go" && argv[1] == "test":
			calls = append(calls, testCall{slices.Clone(argv), slices.Clone(env)})
			if len(calls) > len(answers) {
				t.Errorf("go test command %d, with %d answers: %q", len(calls), len(answers), argv)
				return tools.Output{Code: -1, Err: errors.New("no answer for this go test command")}
			}
			return answers[len(calls)-1]
		}
		t.Errorf("an unexpected command: %q", argv)
		return tools.Output{Code: -1, Err: errors.New("an unexpected command")}
	}
	r := checks.Test.Run(context.Background(), in)
	return r, calls
}

// runTest is runTestIn on a module written from files (slash path to content) with a go.mod for
// module (goMod), on the host label host; files is not changed. It also returns the module's seed.
func runTest(t *testing.T, module string, files map[string]string, host repo.Platform, cc bool,
	answers ...tools.Output,
) (checks.Result, int64, []testCall) {
	t.Helper()
	files = maps.Clone(files)
	files["go.mod"] = goMod(t, module)
	in := input(t, floortest.WriteModule(t, files), floortest.Env(t))
	in.Host = host
	r, calls := runTestIn(t, in, cc, answers...)
	return r, seedOf(t, in), calls
}

// loFiles is the module example.com/lo from which the lo-*.jsonl streams were recorded. Its root
// package has a race and !race pair, so the run with the race detector leaves norace.go out, and
// plainonly has a test file only without the race detector: both are in the second run. LO_FAIL_BOTH
// and LO_FAIL_PLAIN made a test fail when the streams were recorded.
var loFiles = map[string]string{
	"lo.go":     "// Package lo has tests that run with and without the race detector.\npackage lo\n",
	"race.go":   "//go:build race\n\npackage lo\n\nconst raceEnabled = true\n",
	"norace.go": "//go:build !race\n\npackage lo\n\nconst raceEnabled = false\n",
	"lo_test.go": `package lo

import (
	"os"
	"testing"
)

func TestBoth(t *testing.T) {
	if os.Getenv("LO_FAIL_BOTH") != "" {
		t.Fatal("TestBoth failed")
	}
}

func TestSkipUnderRace(t *testing.T) {
	if raceEnabled {
		t.Skip("skipped under the race detector")
	}
}

func TestSkipAlways(t *testing.T) {
	t.Skip("always skipped")
}
`,
	"plainonly/p.go": "// Package plainonly has tests only without the race detector.\npackage plainonly\n",
	"plainonly/p_test.go": `//go:build !race

package plainonly

import (
	"os"
	"testing"
)

func TestPlainOnly(t *testing.T) {
	if os.Getenv("LO_FAIL_PLAIN") != "" {
		t.Fatal("TestPlainOnly failed")
	}
}
`,
}

// nofirstFiles is the module example.com/nofirst from which nofirst.jsonl was recorded: every file
// says //go:build !race, so a run with the race detector compiles none of them, and sub has no test
// file.
var nofirstFiles = map[string]string{
	"n.go":      "//go:build !race\n\n// Package nofirst builds only without the race detector.\npackage nofirst\n",
	"n_test.go": "//go:build !race\n\npackage nofirst\n\nimport \"testing\"\n\nfunc TestPlain(t *testing.T) {}\n",
	"sub/s.go":  "//go:build !race\n\n// Package sub has no test file.\npackage sub\n",
}

func TestTestCountsSkippedTests(t *testing.T) {
	files := map[string]string{
		"sk.go":      "package sk\n",
		"sk_test.go": "package sk\n",
		"it_test.go": "//go:build integration\n\npackage sk\n",
	}
	ev := func(action, test string) string {
		return fmt.Sprintf(`{"Action":%q,"Package":"example.com/sk","Test":%q}`, action, test) + "\n"
	}
	done := `{"Action":"pass","Package":"example.com/sk"}` + "\n"
	tests := []struct{ stream, part string }{
		{ev("run", "TestS") + ev("skip", "TestS") + done, "; 1 test skipped"},
		{ev("skip", "TestS") + ev("skip", "TestT") + ev("pass", "TestU") + done, "; 2 tests skipped"},
		// A parent and its subtest count once, as failed tests do.
		{ev("skip", "TestP/a") + ev("skip", "TestP") + done, "; 1 test skipped"},
		// A package with no test files is a skip event without a test, as lo-race.jsonl shows.
		{`{"Action":"skip","Package":"example.com/sk/none"}` + "\n" + done, ""},
	}
	for _, tt := range tests {
		r, seed, _ := runTest(t, "example.com/sk", files, repo.Target, true, tools.Output{Stdout: tt.stream})
		note := fmt.Sprintf("host linux/amd64, seed %d%s; tests behind tags integration compiled, not run", seed, tt.part)
		if r.Outcome != checks.OK || r.Note != note {
			t.Errorf("with the stream\n%s: Test = %+v; want the note %q", tt.stream, r, note)
		}
	}
}

// TestTestUnreadableOutput: a line that does not decode, or decodes with no Action, is not a test
// event.
func TestTestUnreadableOutput(t *testing.T) {
	for _, bad := range []string{"not a test event", "{}", "null"} {
		in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
		in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
			if argv[1] == "test" {
				return tools.Output{Stdout: "{\"Action\":\"start\",\"Package\":\"example.com/clean\"}\n" + bad + "\n", Code: 1}
			}
			return tools.Output{Stdout: "gcc\n"}
		}
		r := checks.Test.Run(context.Background(), in)
		if r.Outcome != checks.Error || len(r.Text) < 2 || !slices.Equal(r.Text[:2], []string{"go test printed a line that is not a test event:", "  " + bad}) {
			t.Errorf("with the line %q: Test = %+v", bad, r)
		}
	}
}

// stream returns the files testdata/events/<name>.jsonl, joined in the order given.
func stream(t *testing.T, names ...string) string {
	t.Helper()
	var b strings.Builder
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join("testdata", "events", name+".jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		b.Write(data)
	}
	return b.String()
}

// envValue returns the value of the last entry of env that names name, or "" with none.
func envValue(env []string, name string) string {
	value := ""
	for _, kv := range env {
		if n, v, ok := strings.Cut(kv, "="); ok && n == name {
			value = v
		}
	}
	return value
}

// second is the name of the second command where a run that could not run is named (R1, point 10).
const second = "go test -json (without the race detector and cgo)"

func TestTestBothRunsPass(t *testing.T) {
	r, seed, calls := runTest(t, "example.com/lo", loFiles, repo.Target, true,
		tools.Output{Stdout: stream(t, "lo-race")}, tools.Output{Stdout: stream(t, "lo-plain")})
	note := fmt.Sprintf("host linux/amd64, seed %d; 2 packages tested without the race detector and cgo; 1 test skipped", seed)
	if r.Outcome != checks.OK || r.Note != note || r.Gap != "" || len(calls) != 2 {
		t.Fatalf("Test = %+v after %d commands; want the note %q", r, len(calls), note)
	}
	shuffle := fmt.Sprintf("-shuffle=%d", seed)
	if !slices.Equal(calls[0].argv, []string{"go", "test", "-json", "-race", shuffle, "./..."}) || envValue(calls[0].env, "CGO_ENABLED") != "1" ||
		!slices.Equal(calls[1].argv, []string{"go", "test", "-json", shuffle, ".", "./plainonly"}) || envValue(calls[1].env, "CGO_ENABLED") != "0" {
		t.Errorf("commands = %q", calls)
	}
}

func TestTestOnlyTheSecondRunFails(t *testing.T) {
	r, seed, _ := runTest(t, "example.com/lo", loFiles, repo.Target, true,
		tools.Output{Stdout: stream(t, "lo-race")}, tools.Output{Stdout: stream(t, "lo-plain-fail"), Code: 1})
	want := []string{
		"=== RUN   TestPlainOnly", "    p_test.go:12: TestPlainOnly failed", "--- FAIL: TestPlainOnly (0.00s)",
		fmt.Sprintf("Seed: %d", seed),
		fmt.Sprintf("Reproduce: env GOTOOLCHAIN=%s CGO_ENABLED=0 go test -shuffle=%d ./plainonly", floortest.Toolchain(t), seed),
	}
	note := fmt.Sprintf("host linux/amd64, seed %d; 1 test failed; 2 packages tested without the race detector and cgo; 1 test skipped", seed)
	if r.Outcome != checks.Fail || r.Note != note || r.Gap != "" || len(r.Groups) != 1 || r.Groups[0].Count != 1 || !slices.Equal(r.Groups[0].Lines, want) {
		t.Fatalf("Test = %+v\nwant the note %q\nand the lines %q", r, note, want)
	}
}

// TestTestBothRunsFailOneTest: a test that fails in both runs counts once and prints under both
// runs, first then second, each with its Seed and Reproduce lines (R1, points 7 and 8).
func TestTestBothRunsFailOneTest(t *testing.T) {
	r, seed, _ := runTest(t, "example.com/lo", loFiles, repo.Target, true,
		tools.Output{Stdout: stream(t, "lo-race-both"), Code: 1}, tools.Output{Stdout: stream(t, "lo-plain-both"), Code: 1})
	tc := floortest.Toolchain(t)
	failed := []string{"=== RUN   TestBoth", "    lo_test.go:10: TestBoth failed", "--- FAIL: TestBoth (0.00s)", fmt.Sprintf("Seed: %d", seed)}
	want := slices.Concat(failed, []string{fmt.Sprintf("Reproduce: env GOTOOLCHAIN=%s CGO_ENABLED=1 go test -race -shuffle=%d .", tc, seed)},
		failed, []string{fmt.Sprintf("Reproduce: env GOTOOLCHAIN=%s CGO_ENABLED=0 go test -shuffle=%d .", tc, seed)})
	note := fmt.Sprintf("host linux/amd64, seed %d; 1 test failed; 2 packages tested without the race detector and cgo; 1 test skipped", seed)
	if r.Outcome != checks.Fail || r.Note != note || r.Groups[0].Count != 1 || !slices.Equal(r.Groups[0].Lines, want) {
		t.Fatalf("Test = %+v\nwant the note %q\nand the lines %q", r, note, want)
	}
}

// TestTestFirstRunFailsSecondPasses (Review Focus 5): a test that fails with the race detector and
// passes without it fails the check, with the first run's block alone; a later pass never cancels
// a fail (R1, points 6 and 7).
func TestTestFirstRunFailsSecondPasses(t *testing.T) {
	r, seed, _ := runTest(t, "example.com/lo", loFiles, repo.Target, true,
		tools.Output{Stdout: stream(t, "lo-race-both"), Code: 1}, tools.Output{Stdout: stream(t, "lo-plain")})
	want := []string{
		"=== RUN   TestBoth", "    lo_test.go:10: TestBoth failed", "--- FAIL: TestBoth (0.00s)",
		fmt.Sprintf("Seed: %d", seed),
		fmt.Sprintf("Reproduce: env GOTOOLCHAIN=%s CGO_ENABLED=1 go test -race -shuffle=%d .", floortest.Toolchain(t), seed),
	}
	note := fmt.Sprintf("host linux/amd64, seed %d; 1 test failed; 2 packages tested without the race detector and cgo; 1 test skipped", seed)
	if r.Outcome != checks.Fail || r.Note != note || r.Gap != "" || r.Groups[0].Count != 1 || !slices.Equal(r.Groups[0].Lines, want) {
		t.Fatalf("Test = %+v\nwant the note %q\nand the lines %q", r, note, want)
	}
}

// TestTestSecondRunCouldNotRun: after a first run with no failure, test could not run, named by the
// second command; after one with a failure, test fails and the second run's output follows the
// first run's lines after the line that names it (R1, point 6; R8, point 6). The note and the gaps
// follow Q1 and Q2.
func TestTestSecondRunCouldNotRun(t *testing.T) {
	tests := []struct {
		out   tools.Output
		first string // the first line of what the second run's failure to run shows
	}{
		{tools.Output{Code: 2, Stderr: "go: broken\n"}, second + " exited with 2:"},
		{tools.Output{Code: -1, Err: errors.New("signal: killed")}, second + " could not start or was stopped: signal: killed"},
		{tools.Output{Code: 1, Stdout: "not a test event\n"}, "go test printed a line that is not a test event:"},
		{tools.Output{Code: 1, Stdout: stream(t, "lo-plain")}, second + " exited with 1:"}, // no failure explains the exit
		{tools.Output{Code: 1, Stdout: stream(t, "cgobuild")}, "go test could not build runtime/cgo, which is not part of this module:"},
	}
	for _, tt := range tests {
		r, _, _ := runTest(t, "example.com/lo", loFiles, repo.Target, true, tools.Output{Stdout: stream(t, "lo-race")}, tt.out)
		if r.Outcome != checks.Error || r.Note != second+" could not run" || r.Gap != "" || len(r.Text) == 0 || r.Text[0] != tt.first {
			t.Errorf("after a first run that passed, with %+v: Test = %+v", tt.out, r)
		}
		r, seed, _ := runTest(t, "example.com/lo", loFiles, repo.Target, true, tools.Output{Stdout: stream(t, "lo-race-both"), Code: 1}, tt.out)
		note := fmt.Sprintf("host linux/amd64, seed %d; 1 test failed; 2 tests skipped", seed) // no part 4: not tested (Q2)
		if r.Outcome != checks.Fail || r.Note != note || r.Gap != "" || r.Groups[0].Count != 1 || len(r.Groups[0].Lines) < 7 ||
			!strings.HasPrefix(r.Groups[0].Lines[4], "Reproduce: ") || r.Groups[0].Lines[5] != second+" could not run:" ||
			r.Groups[0].Lines[6] != tt.first {
			t.Errorf("after a first run that failed, with %+v: Test = %+v; want the note %q", tt.out, r, note)
		}
	}
}

func TestTestFirstRunCouldNotRun(t *testing.T) {
	r, _, calls := runTest(t, "example.com/lo", loFiles, repo.Target, true, tools.Output{Code: 2, Stderr: "go: broken\n"})
	if r.Outcome != checks.Error || r.Note != "go test -json ./... could not run" || len(calls) != 1 ||
		!slices.Equal(r.Text, []string{"go test -json ./... exited with 2:", "  go: broken"}) {
		t.Fatalf("Test = %+v after %d commands", r, len(calls))
	}
}

// TestTestFirstRunCouldNotRunNamesTheRaceGapAlone (R8, point 1): a first run whose stream was not
// read names the race gap alone, also when a test file needs the race detector or cgo.
func TestTestFirstRunCouldNotRunNamesTheRaceGapAlone(t *testing.T) {
	files := map[string]string{"gf.go": "package gf\n", "g_test.go": "//go:build cgo\n\npackage gf\n"}
	r, _, calls := runTest(t, "example.com/gf", files, repo.Target, false, tools.Output{Code: -1, Err: errors.New("signal: killed")})
	const gap = "the race detector cannot run (no working C compiler), so the tests ran without it"
	if len(calls) != 1 || r.Outcome != checks.Error || r.Note != "go test -json ./... could not run" || r.Gap != gap {
		t.Errorf("Test = %+v after %d commands; want the gap %q", r, len(calls), gap)
	}
}

// TestTestWithNoFirstRun: when the first run's settings compile no file, the plain form tests every
// folder it compiles, once, with ./... (R1, point 2; Q3, Q4).
func TestTestWithNoFirstRun(t *testing.T) {
	failed := `{"Action":"run","Package":"example.com/nofirst","Test":"TestPlain"}
{"Action":"output","Package":"example.com/nofirst","Test":"TestPlain","Output":"--- FAIL: TestPlain (0.00s)\n"}
{"Action":"fail","Package":"example.com/nofirst","Test":"TestPlain"}
{"Action":"fail","Package":"example.com/nofirst"}
`
	tests := []struct {
		out        tools.Output
		outcome    checks.Outcome
		note, last string // <seed> and <toolchain> stand for theirs; last is the FAIL group's last line
	}{
		{tools.Output{Stdout: stream(t, "nofirst")}, checks.OK, "host linux/amd64, seed <seed>; 2 packages tested without the race detector and cgo", ""},
		{
			tools.Output{Stdout: failed, Code: 1},
			checks.Fail, "host linux/amd64, seed <seed>; 1 test failed; 2 packages tested without the race detector and cgo",
			"Reproduce: env GOTOOLCHAIN=<toolchain> CGO_ENABLED=0 go test -shuffle=<seed> .",
		},
		{tools.Output{Code: 2, Stderr: "go: broken\n"}, checks.Error, second + " could not run", ""},
	}
	for _, tt := range tests {
		r, seed, calls := runTest(t, "example.com/nofirst", nofirstFiles, repo.Target, true, tt.out)
		fill := strings.NewReplacer("<seed>", strconv.FormatInt(seed, 10), "<toolchain>", floortest.Toolchain(t)).Replace
		if len(calls) != 1 || !slices.Equal(calls[0].argv, []string{"go", "test", "-json", fmt.Sprintf("-shuffle=%d", seed), "./..."}) ||
			envValue(calls[0].env, "CGO_ENABLED") != "0" {
			t.Errorf("commands = %q", calls)
		}
		if r.Outcome != tt.outcome || r.Note != fill(tt.note) || r.Gap != "" ||
			(tt.last != "" && r.Groups[0].Lines[len(r.Groups[0].Lines)-1] != fill(tt.last)) {
			t.Errorf("with %+v: Test = %+v", tt.out, r)
		}
	}
}

// TestTestCountsSkippedTestsOverTwoRuns: a test counts as skipped when a run skips it and no run
// passes or fails it (R4).
func TestTestCountsSkippedTestsOverTwoRuns(t *testing.T) {
	ev := func(action, pkg, test string) string {
		return fmt.Sprintf(`{"Action":%q,"Package":%q,"Test":%q}`, action, pkg, test) + "\n"
	}
	const lo = "example.com/lo"
	tests := []struct {
		first, second tools.Output
		outcome       checks.Outcome
		note          string // <seed> stands for the seed
	}{
		// Skipped under the race detector and run without it: not skipped.
		{
			tools.Output{Stdout: ev("skip", lo, "TestS")},
			tools.Output{Stdout: ev("pass", lo, "TestS")},
			checks.OK,
			"host linux/amd64, seed <seed>; 2 packages tested without the race detector and cgo",
		},
		{
			tools.Output{Stdout: ev("skip", lo, "TestS")},
			tools.Output{Stdout: ev("skip", lo, "TestS")},
			checks.OK,
			"host linux/amd64, seed <seed>; 2 packages tested without the race detector and cgo; 1 test skipped",
		},
		// Review Focus 4: failed in one run and skipped in the other: failed, not skipped.
		{
			tools.Output{Stdout: ev("skip", lo, "TestS")},
			tools.Output{Stdout: ev("fail", lo, "TestS") + `{"Action":"fail","Package":"example.com/lo"}` + "\n", Code: 1},
			checks.Fail, "host linux/amd64, seed <seed>; 1 test failed; 2 packages tested without the race detector and cgo",
		},
	}
	for _, tt := range tests {
		r, seed, _ := runTest(t, lo, loFiles, repo.Target, true, tt.first, tt.second)
		if note := strings.ReplaceAll(tt.note, "<seed>", strconv.FormatInt(seed, 10)); r.Outcome != tt.outcome || r.Note != note {
			t.Errorf("runs %q and %q: Test = %+v; want the note %q", tt.first.Stdout, tt.second.Stdout, r, note)
		}
	}
}

// TestTestCountsByPackageAndTestName (Review Focus 1): one test name that fails in two packages, one
// in each run, is two failed tests.
func TestTestCountsByPackageAndTestName(t *testing.T) {
	fail := func(pkg string) string {
		return `{"Action":"run","Package":"` + pkg + `","Test":"TestX"}
{"Action":"output","Package":"` + pkg + `","Test":"TestX","Output":"--- FAIL: TestX (0.00s)\n"}
{"Action":"fail","Package":"` + pkg + `","Test":"TestX"}
{"Action":"fail","Package":"` + pkg + `"}
`
	}
	r, seed, _ := runTest(t, "example.com/lo", loFiles, repo.Target, true,
		tools.Output{Stdout: fail("example.com/lo"), Code: 1}, tools.Output{Stdout: fail("example.com/lo/plainonly"), Code: 1})
	note := fmt.Sprintf("host linux/amd64, seed %d; 2 tests failed; 2 packages tested without the race detector and cgo", seed)
	if r.Outcome != checks.Fail || r.Note != note || r.Groups[0].Count != 2 {
		t.Fatalf("Test = %+v; want the note %q", r, note)
	}
	// One package that fails with no named test in both runs is one failed package (R1, point 7).
	died := `{"Action":"output","Package":"example.com/lo","Output":"panic: boom\n"}
{"Action":"fail","Package":"example.com/lo"}
`
	r, seed, _ = runTest(t, "example.com/lo", loFiles, repo.Target, true, tools.Output{Stdout: died, Code: 1}, tools.Output{Stdout: died, Code: 1})
	note = fmt.Sprintf("host linux/amd64, seed %d; 1 package failed; 2 packages tested without the race detector and cgo", seed)
	if r.Outcome != checks.Fail || r.Note != note || r.Groups[0].Count != 1 {
		t.Fatalf("Test = %+v; want the note %q", r, note)
	}
	// One package whose build fails in both runs is one failed package on the target (R1, point 7).
	broken := `{"ImportPath":"example.com/lo [example.com/lo.test]","Action":"build-output","Output":"lo.go:1:1: broken\n"}
{"ImportPath":"example.com/lo [example.com/lo.test]","Action":"build-fail"}
{"Action":"fail","Package":"example.com/lo","FailedBuild":"example.com/lo [example.com/lo.test]"}
`
	r, seed, _ = runTest(t, "example.com/lo", loFiles, repo.Target, true, tools.Output{Stdout: broken, Code: 1}, tools.Output{Stdout: broken, Code: 1})
	note = fmt.Sprintf("host linux/amd64, seed %d; 1 package failed; 2 packages tested without the race detector and cgo", seed)
	if r.Outcome != checks.Fail || r.Note != note || r.Groups[0].Count != 1 {
		t.Fatalf("Test = %+v; want the note %q", r, note)
	}
	// One package that fails with no named test in one run and fails to build in the other is one
	// failed package on the target (R1, point 7).
	r, seed, _ = runTest(t, "example.com/lo", loFiles, repo.Target, true, tools.Output{Stdout: died, Code: 1}, tools.Output{Stdout: broken, Code: 1})
	note = fmt.Sprintf("host linux/amd64, seed %d; 1 package failed; 2 packages tested without the race detector and cgo", seed)
	if r.Outcome != checks.Fail || r.Note != note || r.Groups[0].Count != 1 {
		t.Fatalf("Test = %+v; want the note %q", r, note)
	}
}

// TestTestSecondReproduceFromAnotherFolder (Review Focus 2): the second Reproduce line goes to the
// module's folder from the folder the command was run in, as the first's does (C13).
func TestTestSecondReproduceFromAnotherFolder(t *testing.T) {
	files := maps.Clone(loFiles)
	files["go.mod"] = goMod(t, "example.com/lo")
	dir := floortest.WriteModule(t, files)
	in := input(t, dir, floortest.Env(t))
	in.Host, in.Dir = repo.Target, filepath.Dir(dir)
	r, _ := runTestIn(t, in, true, tools.Output{Stdout: stream(t, "lo-race")}, tools.Output{Stdout: stream(t, "lo-plain-fail"), Code: 1})
	want := fmt.Sprintf("Reproduce: cd %s && env GOTOOLCHAIN=%s CGO_ENABLED=0 go test -shuffle=%d ./plainonly", filepath.Base(dir), in.Go.Toolchain, seedOf(t, in))
	if r.Outcome != checks.Fail || r.Groups[0].Lines[len(r.Groups[0].Lines)-1] != want {
		t.Fatalf("Test = %+v; want the last line %q", r, want)
	}
}

// TestTestSecondRunWithoutARaceDetector (Review Focus 3): on a platform without a race detector and
// with a C compiler, the first run has cgo on and no -race, and the second has cgo off.
func TestTestSecondRunWithoutARaceDetector(t *testing.T) {
	files := map[string]string{
		"main.go":         "package main\n\nfunc main() {}\n",
		"nocgo/c.go":      "package nocgo\n",
		"nocgo/c_test.go": "//go:build !cgo\n\npackage nocgo\n",
	}
	pass := tools.Output{Stdout: `{"Action":"pass","Package":"example.com/rf"}` + "\n"}
	r, seed, calls := runTest(t, "example.com/rf", files, repo.Platform{OS: "plan9", Arch: "amd64"}, true, pass, pass)
	shuffle := fmt.Sprintf("-shuffle=%d", seed)
	if len(calls) != 2 || !slices.Equal(calls[0].argv, []string{"go", "test", "-json", shuffle, "./..."}) || envValue(calls[0].env, "CGO_ENABLED") != "1" ||
		!slices.Equal(calls[1].argv, []string{"go", "test", "-json", shuffle, "./nocgo"}) || envValue(calls[1].env, "CGO_ENABLED") != "0" {
		t.Errorf("commands = %q", calls)
	}
	note := fmt.Sprintf("host plan9/amd64, seed %d; without the race detector: this platform has none; 1 package tested without the race detector and cgo", seed)
	if r.Outcome != checks.Gap || r.Note != note || r.Gap != "the race detector cannot run (this platform has none), so the tests ran without it" {
		t.Fatalf("Test = %+v; want the note %q", r, note)
	}
}

// TestTestGapsForTestFiles: the gaps of R3 and their note parts, singular and plural; on the target
// no test file is left to the host gap.
func TestTestGapsForTestFiles(t *testing.T) {
	darwin := repo.Platform{OS: "darwin", Arch: "arm64"}
	needsCgo := "//go:build cgo\n\npackage gf\n"
	pass := tools.Output{Stdout: `{"Action":"pass","Package":"example.com/gf"}` + "\n"}
	tests := []struct {
		files     map[string]string
		host      repo.Platform
		cc        bool
		part, gap string
	}{
		{
			map[string]string{"g_test.go": needsCgo},
			darwin, false, "1 test file needs the race detector or cgo",
			"1 test file needs the race detector or cgo, which the test run on this host does not have, so its tests did not run",
		},
		{
			map[string]string{"g_test.go": needsCgo, "h_test.go": needsCgo},
			darwin, false, "2 test files need the race detector or cgo",
			"2 test files need the race detector or cgo, which the test run on this host does not have, so their tests did not run",
		},
		{
			map[string]string{"f_linux_test.go": "package gf\n"},
			darwin, true, "1 test file does not build here",
			"1 test file does not build for this host (darwin/arm64), so its tests did not run",
		},
		{
			map[string]string{"f_linux_test.go": "package gf\n", "g_linux_test.go": "package gf\n"},
			darwin, true, "2 test files do not build here",
			"2 test files do not build for this host (darwin/arm64), so their tests did not run",
		},
		{map[string]string{"f_linux_test.go": "package gf\n"}, repo.Target, true, "", ""},
		// The commonest case of R3, point 1: the target with no C compiler. Part 3 comes before
		// part 7, and the race gap before the gap of R3, point 1.
		{
			map[string]string{"g_test.go": needsCgo},
			repo.Target, false,
			"without the race detector: no working C compiler; 1 test file needs the race detector or cgo",
			"the race detector cannot run (no working C compiler), so the tests ran without it; " +
				"1 test file needs the race detector or cgo, which the test run on this host does not have, so its tests did not run",
		},
	}
	for _, tt := range tests {
		files := maps.Clone(tt.files)
		files["gf.go"] = "package gf\n"
		r, seed, _ := runTest(t, "example.com/gf", files, tt.host, tt.cc, pass)
		note, outcome := fmt.Sprintf("host %s, seed %d", tt.host, seed), checks.OK
		if tt.part != "" {
			note, outcome = note+"; "+tt.part, checks.Gap
		}
		if r.Outcome != outcome || r.Note != note || r.Gap != tt.gap {
			t.Errorf("%v on %s: Test = %+v\nwant the note %q and the gap %q", tt.files, tt.host, r, note, tt.gap)
		}
	}
}

// TestTestSecondRunCouldNotRunKeepsTheGaps (Q1; R8, points 1 and 7): on a host label that is not
// the target, a second run that could not run carries the gaps of the first: the host gap and the
// gap of a test file that only the target compiles. When it could not run after its stream was
// read, a package whose build failed in it counts in the host gap's number, and part 5 of the note
// has that number.
func TestTestSecondRunCouldNotRunKeepsTheGaps(t *testing.T) {
	files := map[string]string{
		"main.go":            "package main\n\nfunc main() {}\n",
		"norace/n.go":        "package norace\n",
		"norace/n_test.go":   "//go:build !race\n\npackage norace\n",
		"lx/l_linux.go":      "package lx\n",
		"fx/f.go":            "package fx\n",
		"fx/f_linux_test.go": "package fx\n",
	}
	pass := tools.Output{Stdout: `{"Action":"pass","Package":"example.com/kg"}` + "\n"}
	failed := tools.Output{Code: 1, Stdout: `{"Action":"run","Package":"example.com/kg","Test":"TestX"}
{"Action":"output","Package":"example.com/kg","Test":"TestX","Output":"--- FAIL: TestX (0.00s)\n"}
{"Action":"fail","Package":"example.com/kg","Test":"TestX"}
{"Action":"fail","Package":"example.com/kg"}
`}
	// A run that prints a failed build of the module's own package and exits 2 could not run.
	noBuild := tools.Output{Code: 2, Stdout: `{"ImportPath":"example.com/kg/norace [example.com/kg/norace.test]","Action":"build-fail"}
{"Action":"fail","Package":"example.com/kg/norace","FailedBuild":"example.com/kg/norace [example.com/kg/norace.test]"}
`}
	const fileGap = "1 test file does not build for this host (darwin/arm64), so its tests did not run"
	onePackage := "the code does not build for this host (darwin/arm64), so the tests of 1 package did not run; " + fileGap
	twoPackages := "the code does not build for this host (darwin/arm64), so the tests of 2 packages did not run; " + fileGap
	tests := []struct {
		run1, run2 tools.Output
		outcome    checks.Outcome
		note, gap  string // <seed> stands for the seed
	}{
		{pass, tools.Output{Code: 2, Stderr: "go: broken\n"}, checks.Error, second + " could not run", onePackage},
		{pass, noBuild, checks.Error, second + " could not run", twoPackages},
		// R8, point 7: part 5 of the note has the host gap's number, though the second run could not run.
		{
			failed, noBuild, checks.Fail,
			"host darwin/arm64, seed <seed>; 1 test failed; 2 packages do not build here; 1 test file does not build here", twoPackages,
		},
	}
	for _, tt := range tests {
		r, seed, calls := runTest(t, "example.com/kg", files, repo.Platform{OS: "darwin", Arch: "arm64"}, true, tt.run1, tt.run2)
		note := strings.ReplaceAll(tt.note, "<seed>", strconv.FormatInt(seed, 10))
		if len(calls) != 2 || r.Outcome != tt.outcome || r.Note != note || r.Gap != tt.gap {
			t.Errorf("runs %+v and %+v: Test = %+v after %d commands; want the note %q and the gap %q",
				tt.run1, tt.run2, r, len(calls), note, tt.gap)
		}
	}
}

// TestTestNoteAndGapsInOrderWithoutARaceDetector: on a platform without a race detector and with a C
// compiler, R6's parts 1 to 6, 8 and 9 and three gaps, each in its order. The first run's stream is
// mixed.jsonl followed by panic.jsonl; the second skips one test.
func TestTestNoteAndGapsInOrderWithoutARaceDetector(t *testing.T) {
	files := map[string]string{
		"main.go":            "package main\n\nfunc main() {}\n",
		"it_test.go":         "//go:build integration\n\npackage main\n",
		"nocgo/c.go":         "package nocgo\n",
		"nocgo/c_test.go":    "//go:build !cgo\n\npackage nocgo\n",
		"lx/l_linux.go":      "package lx\n",
		"fx/f.go":            "package fx\n",
		"fx/f_linux_test.go": "package fx\n",
	}
	skipped := `{"Action":"skip","Package":"example.com/clean/nocgo","Test":"TestS"}
{"Action":"pass","Package":"example.com/clean/nocgo"}
`
	r, seed, _ := runTest(t, "example.com/clean", files, repo.Platform{OS: "plan9", Arch: "amd64"}, true,
		tools.Output{Stdout: stream(t, "mixed", "panic"), Code: 1}, tools.Output{Stdout: skipped})
	note := fmt.Sprintf("host plan9/amd64, seed %d; 1 test failed; 1 package failed; without the race detector: this platform has none; "+
		"1 package tested without the race detector and cgo; 2 packages do not build here; 1 test file does not build here; "+
		"1 test skipped; tests behind tags integration compiled, not run", seed)
	gap := "the race detector cannot run (this platform has none), so the tests ran without it; " +
		"the code does not build for this host (plan9/amd64), so the tests of 2 packages did not run; " +
		"1 test file does not build for this host (plan9/amd64), so its tests did not run"
	reproduce := fmt.Sprintf("Reproduce: env GOTOOLCHAIN=%s CGO_ENABLED=1 go test -shuffle=%d ./ft ./pi", floortest.Toolchain(t), seed)
	if r.Outcome != checks.Fail || r.Note != note || r.Gap != gap || r.Groups[0].Count != 2 || r.Groups[0].Lines[len(r.Groups[0].Lines)-1] != reproduce {
		t.Fatalf("Test = %+v\nwant the note %q\nthe gap %q\nthe last line %q", r, note, gap, reproduce)
	}
}

// TestTestNoteAndGapsInOrderOnMacOSWithoutACompiler: the race detector runs and cgo is off, so R6's
// parts 1 and 4 to 9 and the gaps of the host and of R3, each in its order. The second run fails
// with subtest.jsonl.
func TestTestNoteAndGapsInOrderOnMacOSWithoutACompiler(t *testing.T) {
	files := map[string]string{
		"main.go":            "package main\n\nfunc main() {}\n",
		"it_test.go":         "//go:build integration\n\npackage main\n",
		"norace/n.go":        "package norace\n",
		"norace/n_test.go":   "//go:build !race\n\npackage norace\n",
		"cg/g.go":            "package cg\n",
		"cg/g_test.go":       "//go:build cgo\n\npackage cg\n",
		"lx/l_linux.go":      "package lx\n",
		"fx/f.go":            "package fx\n",
		"fx/f_linux_test.go": "package fx\n",
	}
	skipped := `{"Action":"skip","Package":"example.com/clean","Test":"TestK"}
{"Action":"pass","Package":"example.com/clean"}
`
	darwin := repo.Platform{OS: "darwin", Arch: "arm64"}
	r, seed, calls := runTest(t, "example.com/clean", files, darwin, false,
		tools.Output{Stdout: skipped}, tools.Output{Stdout: stream(t, "subtest"), Code: 1})
	note := fmt.Sprintf("host darwin/arm64, seed %d; 1 test failed; 1 package tested without the race detector and cgo; "+
		"1 package does not build here; 1 test file does not build here; 1 test file needs the race detector or cgo; "+
		"1 test skipped; tests behind tags integration compiled, not run", seed)
	gap := "the code does not build for this host (darwin/arm64), so the tests of 1 package did not run; " +
		"1 test file does not build for this host (darwin/arm64), so its tests did not run; " +
		"1 test file needs the race detector or cgo, which the test run on this host does not have, so its tests did not run"
	reproduce := fmt.Sprintf("Reproduce: env GOTOOLCHAIN=%s CGO_ENABLED=0 go test -shuffle=%d ./st", floortest.Toolchain(t), seed)
	if r.Outcome != checks.Fail || r.Note != note || r.Gap != gap || r.Groups[0].Count != 1 || r.Groups[0].Lines[len(r.Groups[0].Lines)-1] != reproduce {
		t.Fatalf("Test = %+v\nwant the note %q\nthe gap %q\nthe last line %q", r, note, gap, reproduce)
	}
	if len(calls) != 2 || !slices.Contains(calls[0].argv, "-race") || envValue(calls[0].env, "CGO_ENABLED") != "0" ||
		slices.Contains(calls[1].argv, "-race") || calls[1].argv[len(calls[1].argv)-1] != "./norace" {
		t.Errorf("commands = %q", calls)
	}
}
