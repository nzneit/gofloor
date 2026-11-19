package checks_test

import (
	"context"
	"errors"
	"fmt"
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
	r := canned(t, "mixed", repo.Platform{OS: "darwin", Arch: "arm64"})
	if r.Outcome != checks.Fail || r.Groups[0].Count != 1 ||
		r.Gap != "the code does not build for this host (darwin/arm64), so the tests of 1 package did not run" ||
		!strings.Contains(r.Note, "; 1 test failed") || !strings.Contains(r.Note, "; 1 package does not build here") ||
		slices.ContainsFunc(r.Groups[0].Lines, func(l string) bool { return strings.Contains(l, "undefinedName") }) {
		t.Fatalf("on darwin/arm64: %+v", r)
	}
	r = canned(t, "mixed", repo.Target)
	if r.Outcome != checks.Fail || r.Groups[0].Count != 2 || r.Gap != "" {
		t.Fatalf("on the target: %+v", r)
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
		{"l_linux.go", "package l\n", repo.Platform{OS: "darwin", Arch: "arm64"}, checks.Gap, "",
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
		if started || r.Outcome != tt.outcome || r.Gap != tt.gap || (tt.note != "" && r.Note != tt.note) {
			t.Errorf("%s on %s: started %v, Test = %+v", tt.file, tt.host, started, r)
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
		if r.Outcome != checks.Error || r.Note != "go test -json ./... could not run" || r.Text[0] != tt.first || r.Gap != tt.gap {
			t.Errorf("Test with %+v on %s = %+v", tt.out, tt.host, r)
		}
	}
}

// TestTestReproduceNamesTheFolderAndThePackages: the Reproduce line goes to the module's folder
// from the folder the command was run in, or to its full path when no relative path leads there,
// and writes the module's own package as . and a package outside the module as it is (C13).
func TestTestReproduceNamesTheFolderAndThePackages(t *testing.T) {
	stream := `{"Action":"output","Package":"example.com/clean","Test":"TestX","Output":"--- FAIL: TestX (0.00s)\n"}
{"Action":"fail","Package":"example.com/clean","Test":"TestX"}
{"Action":"fail","Package":"example.com/clean"}
{"Action":"output","Package":"example.org/other","Output":"FAIL\texample.org/other\t0.001s\n"}
{"Action":"fail","Package":"example.org/other"}
`
	in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
	in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		switch {
		case argv[0] == "go" && argv[1] == "env":
			return tools.Output{Stdout: "gcc\n"}
		case argv[0] == "go" && argv[1] == "test":
			return tools.Output{Stdout: stream, Code: 1}
		}
		return tools.Output{} // gcc --version
	}
	mod := in.Module.Dir
	for dir, cd := range map[string]string{
		mod:               "",
		filepath.Dir(mod): "cd " + filepath.Base(mod) + " && ",
		".":               "cd " + mod + " && ", // filepath.Rel cannot lead from a relative folder to an absolute one
	} {
		in.Dir = dir
		r := checks.Test.Run(context.Background(), in)
		want := fmt.Sprintf("Reproduce: %senv GOTOOLCHAIN=%s CGO_ENABLED=1 go test -race -shuffle=%d . example.org/other", cd, in.Go.Toolchain, seedOf(t, in))
		if r.Outcome != checks.Fail || r.Groups[0].Count != 2 || r.Groups[0].Lines[len(r.Groups[0].Lines)-1] != want {
			t.Errorf("run in %s: Test = %+v; want the last line %q", dir, r, want)
		}
	}
}

func TestTestUnreadableOutput(t *testing.T) {
	in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
	in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		if argv[1] == "test" {
			return tools.Output{Stdout: "{\"Action\":\"start\",\"Package\":\"example.com/clean\"}\nnot a test event\n", Code: 1}
		}
		return tools.Output{Stdout: "gcc\n"}
	}
	r := checks.Test.Run(context.Background(), in)
	if r.Outcome != checks.Error || !slices.Equal(r.Text[:2], []string{"go test printed a line that is not a test event:", "  not a test event"}) {
		t.Fatalf("Test = %+v", r)
	}
}
