package checks_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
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

// TestTestBeforeTheRun covers the modules in which go test is not started: no package compiles for
// the host and none is left out of it, or every package is left out (M3).
func TestTestBeforeTheRun(t *testing.T) {
	tests := []struct {
		file, content string
		host          repo.Platform
		outcome       checks.Outcome
		note, gap     string
	}{
		{"t.go", "//go:build tools\n\npackage tools\n", repo.Target, checks.NotRun, "no packages", ""},
		// plan9 has no race detector: no race gap is named all the same, since no test ran.
		{"t.go", "//go:build tools\n\npackage tools\n", repo.Platform{OS: "plan9", Arch: "amd64"}, checks.NotRun, "no packages", ""},
		{"l_linux.go", "package l\n", repo.Platform{OS: "darwin", Arch: "arm64"}, checks.Gap, "host darwin/arm64, seed %d; 1 package does not build here",
			"the code does not build for this host (darwin/arm64), so the tests of 1 package did not run"},
	}
	for _, tt := range tests {
		dir := floortest.WriteModule(t, map[string]string{
			"go.mod": goMod(t, "example.com/before"),
			tt.file:  tt.content,
		})
		in := input(t, dir, floortest.Env(t))
		in.Host = tt.host
		started := false
		in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
			if argv[0] == "go" && argv[1] == "test" {
				started = true
			}
			return tools.Output{Stdout: "gcc\n"}
		}
		r := checks.Test.Run(context.Background(), in)
		note := tt.note
		if strings.Contains(note, "%d") {
			note = fmt.Sprintf(note, seedOf(t, in))
		}
		if started || r.Outcome != tt.outcome || r.Gap != tt.gap || r.Note != note {
			t.Errorf("%s on %s: started %v, Test = %+v", tt.file, tt.host, started, r)
		}
	}
}

// excludedRun runs Test on a module written from files, on host, with a C compiler that works and
// go test answering with stream and exit code 0; started says whether go test was started.
func excludedRun(t *testing.T, files map[string]string, host repo.Platform, stream string) (r checks.Result, seed int64, started bool) {
	t.Helper()
	files["go.mod"] = goMod(t, "example.com/ex")
	in := input(t, floortest.WriteModule(t, files), floortest.Env(t))
	in.Host = host
	in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		switch {
		case argv[0] == "go" && argv[1] == "env":
			return tools.Output{Stdout: "gcc\n"}
		case argv[0] == "go" && argv[1] == "test":
			started = true
			return tools.Output{Stdout: stream}
		}
		return tools.Output{} // gcc --version
	}
	return checks.Test.Run(context.Background(), in), seedOf(t, in), started
}

// excludedGap is the gap of packages that the test run's own settings leave out, for 1 package.
const excludedGap = "1 package does not build with the race detector or with cgo, so its tests did not run"

// TestTestExcludedPackagesAreAGap: a package that builds for the target and for this host's
// platform, but not with the race detector or with cgo on, is named, in the gap and in the note.
func TestTestExcludedPackagesAreAGap(t *testing.T) {
	stream := `{"Action":"pass","Package":"example.com/ex"}` + "\n"
	r, seed, _ := excludedRun(t, map[string]string{
		"main.go":        "package main\n\nfunc main() {}\n",
		"norace/n.go":    "//go:build !race\n\npackage norace\n",
		"norace/n2.go":   "//go:build !race\n\npackage norace\n",
		"nocgo/c.go":     "//go:build !cgo\n\npackage nocgo\n",
		"nocgo/c_t.go":   "//go:build !cgo\n\npackage nocgo\n",
		"single/s.go":    "//go:build !race\n\npackage single\n",
		"single/s2.go":   "//go:build !race || !cgo\n\npackage single\n",
		"counted/x.go":   "package counted\n",
		"counted/y.go":   "//go:build !race\n\npackage counted\n",
		"other/o_ios.go": "package other\n",
	}, repo.Target, stream)
	note := fmt.Sprintf("host linux/amd64, seed %d; 3 packages do not build with the race detector or cgo", seed)
	gap := "3 packages do not build with the race detector or with cgo, so their tests did not run"
	if r.Outcome != checks.Gap || r.Note != note || r.Gap != gap || len(r.Groups) != 0 {
		t.Fatalf("Test = %+v\nwant note %q\ngap %q", r, note, gap)
	}
	r, seed, _ = excludedRun(t, map[string]string{
		"main.go":     "package main\n\nfunc main() {}\n",
		"norace/n.go": "//go:build !race\n\npackage norace\n",
	}, repo.Target, stream)
	note = fmt.Sprintf("host linux/amd64, seed %d; 1 package does not build with the race detector or cgo", seed)
	if r.Outcome != checks.Gap || r.Note != note || r.Gap != excludedGap {
		t.Fatalf("Test = %+v\nwant note %q\ngap %q", r, note, excludedGap)
	}
}

// TestTestAllThreeGaps runs on a host label without a race detector, where cgo is on: the race
// gap, the host gap and the gap of the excluded packages, in that order, and the note's parts in
// theirs.
func TestTestAllThreeGaps(t *testing.T) {
	stream := `{"Action":"pass","Package":"example.com/ex"}` + "\n"
	r, seed, _ := excludedRun(t, map[string]string{
		"main.go":       "package main\n\nfunc main() {}\n",
		"it_test.go":    "//go:build integration\n\npackage main\n",
		"lx/l_linux.go": "package lx\n",
		"nocgo/c.go":    "//go:build !cgo\n\npackage nocgo\n",
	}, repo.Platform{OS: "plan9", Arch: "amd64"}, stream)
	note := fmt.Sprintf("host plan9/amd64, seed %d; without the race detector: this platform has none; 1 package does not build here; "+
		"1 package does not build with the race detector or cgo; tests behind tags integration compiled, not run", seed)
	gap := "the race detector cannot run (this platform has none), so the tests ran without it; " +
		"the code does not build for this host (plan9/amd64), so the tests of 1 package did not run; " + excludedGap
	if r.Outcome != checks.Gap || r.Note != note || r.Gap != gap {
		t.Fatalf("Test = %+v\nwant note %q\ngap %q", r, note, gap)
	}
}

// TestTestOnlyExcludedPackages: when every package is excluded, no go test starts, and the result
// is the gap.
func TestTestOnlyExcludedPackages(t *testing.T) {
	r, seed, started := excludedRun(t, map[string]string{"norace/n.go": "//go:build !race\n\npackage norace\n"}, repo.Target, "")
	note := fmt.Sprintf("host linux/amd64, seed %d; 1 package does not build with the race detector or cgo", seed)
	if started || r.Outcome != checks.Gap || r.Note != note || r.Gap != excludedGap {
		t.Fatalf("started %v, Test = %+v\nwant note %q", started, r, note)
	}
	// With a package left out of this host too, both gaps, the host gap first.
	r, seed, started = excludedRun(t, map[string]string{
		"norace/n.go":   "//go:build !race\n\npackage norace\n",
		"lx/l_linux.go": "package lx\n",
	}, repo.Platform{OS: "darwin", Arch: "arm64"}, "")
	note = fmt.Sprintf("host darwin/arm64, seed %d; 1 package does not build here; 1 package does not build with the race detector or cgo", seed)
	gap := "the code does not build for this host (darwin/arm64), so the tests of 1 package did not run; " + excludedGap
	if started || r.Outcome != checks.Gap || r.Note != note || r.Gap != gap {
		t.Fatalf("started %v, Test = %+v\nwant note %q\ngap %q", started, r, note, gap)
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
		{tools.Output{Code: -1, Err: errors.New("signal: interrupt"), Stdout: "{\"Action\":\"start\",\"Package\":\"example.com/clean\"}\n{\"Action\":\"out"},
			repo.Target, "go test -json ./... could not start or was stopped: signal: interrupt", ""},
		{tools.Output{Code: 1}, repo.Platform{OS: "plan9", Arch: "amd64"}, "go test -json ./... exited with 1:",
			"the race detector cannot run (this platform has none), so the tests ran without it"},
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

// testCall is one go test command that Test started, its arguments and its environment.
type testCall struct{ argv, env []string }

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
	return checks.Test.Run(context.Background(), in), calls
}

// runTest is runTestIn on a module written from files (slash path to content) with a go.mod for
// module (goMod), on the host label host; files is not changed. It also returns the module's seed.
func runTest(t *testing.T, module string, files map[string]string, host repo.Platform, cc bool,
	answers ...tools.Output) (checks.Result, int64, []testCall) {
	t.Helper()
	files = maps.Clone(files)
	files["go.mod"] = goMod(t, module)
	in := input(t, floortest.WriteModule(t, files), floortest.Env(t))
	in.Host = host
	r, calls := runTestIn(t, in, cc, answers...)
	return r, seedOf(t, in), calls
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
