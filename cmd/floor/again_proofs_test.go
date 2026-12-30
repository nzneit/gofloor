package main

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/tools"
)

// olderToolchain is the 1.26 toolchain of the proofs' matrix, as genericMethodsToolchain is its 1.27
// one. TestTheProofsRunTheToolchainsTheTestsName holds both to the matrix.
const olderToolchain = "go1.26.11"

// boxGo is a file with a method that has type parameters, which the parser of Go 1.26 refuses.
const boxGo = "// Package box holds a method with type parameters.\npackage box\n\n// Box holds a number.\ntype Box struct{ n int }\n\n// Map gives f of the number, as a T.\nfunc (b Box) Map[T any](f func(int) T) T { return f(b.n) }\n"

// mixedModules writes a repository of two releases and returns its folder. The root module names
// olderToolchain, and pin ends its go.mod. The nested module gen names genericMethodsToolchain and
// holds, in an exempt folder, a method with type parameters, which the older Go's parser refuses.
func mixedModules(t *testing.T, pin string) string {
	t.Helper()
	return floortest.WriteModule(t, map[string]string{
		"go.mod":          "module example.com/mixed\n\ngo 1.26.0\n\ntoolchain " + olderToolchain + "\n" + pin,
		"mixed.go":        "// Package mixed is the root module.\npackage mixed\n",
		"floor.json":      `{"crap": {"exempt": ["gen/hand"], "reason": "Run by hand."}}` + "\n",
		"gen/go.mod":      "module example.com/mixed/gen\n\ngo 1.27.0\n\ntoolchain " + genericMethodsToolchain + "\n",
		"gen/gen.go":      "// Package gen is the nested module.\npackage gen\n",
		"gen/hand/box.go": boxGo,
	})
}

// treePin gives the end of a go.mod that pins this tree's floor by a replace.
func treePin(t *testing.T) string {
	t.Helper()
	return "\ntool github.com/nzneit/gofloor/cmd/floor\n\nrequire github.com/nzneit/gofloor v0.0.0 // indirect\n\n" +
		"replace github.com/nzneit/gofloor => " + filepath.ToSlash(floortest.ModuleRoot(t)) + "\n"
}

// wantTheNewerReader runs go tool floor check build in dir, a repository of mixedModules, and fails
// t unless the run passes and was read by genericMethodsToolchain, whose parser alone finds the
// method that the listing counts.
func wantTheNewerReader(t *testing.T, dir string, env []string) {
	t.Helper()
	code, out := runGo(t, dir, env, "tool", "floor", "check", "build")
	head, _, _ := strings.Cut(out, "\n")
	if code != 0 || !strings.HasSuffix(head, " · profile standard · "+olderToolchain+" · target linux/amd64 · read by "+genericMethodsToolchain) ||
		!strings.Contains(out, "\n  crap: 1 function in gen/hand is exempt\n") || !strings.HasPrefix(lastLine(out), "Result: PASS") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestGoToolFloorRunsAgain runs go tool floor as an adopter does, in a job of the older Go: the
// root module pins this tree's floor, and its nested module gen names the newer toolchain and holds,
// in an exempt folder, a method with type parameters, which the older Go's parser refuses. The floor
// that the older Go built has the newer one build it again, and that one reads the method, counts
// it, and does the run.
func TestGoToolFloorRunsAgain(t *testing.T) {
	t.Parallel()
	env := floortest.Env(t, floortest.ToolchainsOnPath(t, olderToolchain, genericMethodsToolchain), "GOTOOLCHAIN="+olderToolchain)
	wantTheNewerReader(t, mixedModules(t, treePin(t)), env)
}

// mixedRun gives the invocation of floor with args, built by builtBy, in a repository whose root
// module is of the running Go and whose nested module gen is of Go 1.28. The ledger given supports
// that release and no machine needs to have it: its probe is a fake, and so is every other Go command
// under it, which does nothing. answer gives what go tool -n prints under a toolchain, and asked
// lists the toolchains it ran under.
func mixedRun(t *testing.T, builtBy string, answer func(toolchain string) tools.Output, args ...string) (inv invocation, out *strings.Builder, asked *[]string) {
	t.Helper()
	dir := floortest.WriteModule(t, map[string]string{
		"go.mod": "module example.com/mixed\n\n" + floortest.GoLines(t, "1.26.0"), "mixed.go": "// Package mixed is the root module.\npackage mixed\n",
		"gen/go.mod": "module example.com/mixed/gen\n\ngo 1.28.0\n", "gen/gen.go": "// Package gen is the nested module.\npackage gen\n",
	})
	l := ledger.Embedded()
	l.SupportedGoReleases = append(l.SupportedGoReleases, "1.28")
	out, asked = new(strings.Builder), new([]string)
	inv = testInvocationWithoutTools(t, floortest.ToolsDir(t), dir, l, floortest.Env(t), out, args...)
	inv.builtBy, inv.self = builtBy, ownRecord(t)
	inv.exec = func(ctx context.Context, dir string, env, argv []string) tools.Output {
		switch toolchain := envValue(env, "GOTOOLCHAIN"); {
		case slices.Contains(argv, "-n"):
			*asked = append(*asked, toolchain)
			return answer(toolchain)
		case toolchain != "go1.28.0":
			return tools.RealExec(ctx, dir, env, argv)
		case argv[1] == "version":
			return tools.Output{Stdout: "go version go1.28.0 " + runtime.GOOS + "/" + runtime.GOARCH + "\n"}
		}
		return tools.Output{}
	}
	return inv, out, asked
}

// envValue gives the value of the last entry of env that names name.
func envValue(env []string, name string) string {
	value := ""
	for _, kv := range env {
		if v, ok := strings.CutPrefix(kv, name+"="); ok {
			value = v
		}
	}
	return value
}

// TestCheckGivesTheRunToTheSecondFloor: when the newest toolchain gives no floor, the next one does.
// The first floor asks in the folder it was started in, a subfolder here, with its own GOFLAGS, starts
// the file with its own arguments, writes nothing, and gives that floor's exit code.
func TestCheckGivesTheRunToTheSecondFloor(t *testing.T) {
	t.Parallel()
	exe, running := ownFile(t), runtime.Version()
	inv, out, asked := mixedRun(t, "go1.25.0", func(toolchain string) tools.Output {
		if toolchain == running {
			return tools.Output{Stdout: exe + "\n"}
		}
		return tools.Output{Stderr: "go: download go1.28.0: toolchain not available\n", Code: 1}
	}, "check", "tidy", "build")
	inv.env = append(inv.env, "GOFLAGS=-modfile=tools.mod")
	if inv.dir = filepath.Join(inv.dir, "sub"); os.Mkdir(inv.dir, 0o755) != nil {
		t.Fatal("the subfolder could not be made")
	}
	answer := inv.exec
	inv.exec = func(ctx context.Context, dir string, env, argv []string) tools.Output {
		if dir != inv.dir || envValue(env, "GOFLAGS") != "-modfile=tools.mod" {
			t.Errorf("%q ran in %s with GOFLAGS=%s", argv, dir, envValue(env, "GOFLAGS"))
		}
		return answer(ctx, dir, env, argv)
	}
	var started []string
	inv.start = func(file string, args, _ []string) (int, error) {
		started = append([]string{file}, args...)
		return 3, nil
	}
	code := run(t.Context(), inv)
	if code != 3 || out.Len() != 0 || !slices.Equal(*asked, []string{"go1.28.0", running}) || !slices.Equal(started, []string{exe, "check", "tidy", "build"}) {
		t.Fatalf("code %d, asked under %q, started %q, output:\n%s", code, *asked, started, out)
	}
}

// TestNoSecondFloorStopsTheNewerModule: with no second floor to start, each check of the nested
// module of the newer release is an error, with the cause and the remedy once, and the root module's
// checks run.
func TestNoSecondFloorStopsTheNewerModule(t *testing.T) {
	t.Parallel()
	running, asks := runtime.Version(), "    go tool -n "+ownRecord(t).Path+" gave no file under go1.28.0\n"
	for _, tt := range []struct {
		name   string
		answer tools.Output
		cause  string
		tries  int
	}{
		{"no pin", tools.Output{Stderr: "go: no such tool \"x\"\n", Code: 2}, asks + "      go: no such tool \"x\"\n", 1},
		{"no path", tools.Output{Stdout: "DO NOT USE - x\n"}, asks + "      DO NOT USE - x\n  Another run may still have been writing that file, so first run the check again.\n", 20},
	} {
		inv, out, asked := mixedRun(t, running, func(string) tools.Output { return tt.answer }, "check", "tidy", "build")
		inv.sleep = func(time.Duration) {}
		code := run(t.Context(), inv)
		root, gen, _ := strings.Cut(out.String(), "\n\ngen · go1.28.0\n")
		const stopped = "error   0.0 s   floor could not run again under a newer Go\n"
		want := "tidy              " + stopped + "build             " + stopped + "\ntidy · gen\n" +
			"  This module needs a floor built by Go 1.28 or later. This one was built by " + running + " and could not run itself again under a newer Go:\n" + tt.cause +
			"  Run floor with Go 1.28 or later. On this machine: put env GOTOOLCHAIN=go1.28.0 before the go command that starts or installs floor. In CI: set up Go 1.28 or later for the job.\n\n"
		if code != 2 || len(*asked) != tt.tries || !strings.HasPrefix(gen, want) || lastLine(gen) != "Result: ERROR (tidy, build)" ||
			!strings.Contains(root, " · target linux/amd64 · read by "+running+"\n\n.\ntidy              ok ") || !strings.Contains(root, "\nbuild             ok ") {
			t.Errorf("%s: code %d, %d tries, output:\n%s", tt.name, code, len(*asked), out)
		}
	}
}

// TestEachNewerModulePrintsItsOwnCause: when two toolchains give no floor, each for a cause of its
// own, each module prints the cause met under its own toolchain.
func TestEachNewerModulePrintsItsOwnCause(t *testing.T) {
	t.Parallel()
	running, asks := runtime.Version(), "    go tool -n "+ownRecord(t).Path+" gave no file under "
	inv, out, asked := mixedRun(t, "go1.25.0", func(toolchain string) tools.Output {
		return tools.Output{Stderr: "go: the cause of " + toolchain + "\n", Code: 1}
	}, "check", "tidy")
	code := run(t.Context(), inv)
	root, gen, _ := strings.Cut(out.String(), "\ntidy · gen\n")
	if code != 2 || !slices.Equal(*asked, []string{"go1.28.0", running}) ||
		!strings.Contains(root, "\ntidy · .\n") || !strings.Contains(root, asks+running+"\n      go: the cause of "+running+"\n") || strings.Contains(root, "the cause of go1.28.0") ||
		!strings.Contains(gen, asks+"go1.28.0\n      go: the cause of go1.28.0\n") || strings.Contains(gen, "the cause of "+running) {
		t.Fatalf("code %d, asked under %q, output:\n%s", code, *asked, out)
	}
}

// TestNoSecondFloorIsAskedFor: a floor of the newest release reads a repository of mixed releases
// itself and says so in its first line, also when the run stops before its checks; settings that are
// refused stop the run before a floor that an older Go built asks for another; and fix of such a
// floor asks for none, does not stop for it, and names no reader.
func TestNoSecondFloorIsAskedFor(t *testing.T) {
	t.Parallel()
	const mixed = " · target linux/amd64 · read by go1.28.3"
	for _, tt := range []struct {
		name, builtBy string
		args          []string
		floorJSON     string
		silencer      string // of one more row of the ledger, for lint
		code          int
		head, last    string // the end of the first line, the beginning of the last
	}{
		{"the newest release", "go1.28.3", []string{"check", "tidy"}, "", "", 0, mixed, "Result: PASS"},
		{"a stop before the checks", "go1.28.3", []string{"check", "tidy"}, "", "^//(x", 2, mixed, "Result: ERROR (suppressions could not be counted: "},
		{"refused settings", "go1.25.0", []string{"check", "tidy"}, `{"profile": "lenient"}`, "", 2, " · target linux/amd64", "Result: ERROR (floor.json: "},
		{"fix", "go1.25.0", []string{"fix"}, "", "", 2, " · target linux/amd64", "Result: ERROR (lint)"}, // lint has no tool here
	} {
		inv, out, asked := mixedRun(t, tt.builtBy, func(string) tools.Output { return tools.Output{Code: 1} }, tt.args...)
		if tt.floorJSON != "" {
			if err := os.WriteFile(filepath.Join(inv.dir, "floor.json"), []byte(tt.floorJSON), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if tt.silencer != "" {
			inv.ledger.Rows = append(inv.ledger.Rows, ledger.Row{Rule: "badsilencer", Check: "lint", Tool: "golangci-lint", Silencers: []string{tt.silencer}})
		}
		code := run(t.Context(), inv)
		head, _, _ := strings.Cut(out.String(), "\n")
		if code != tt.code || len(*asked) != 0 || !strings.HasSuffix(head, tt.head) || !strings.HasPrefix(lastLine(out.String()), tt.last) {
			t.Errorf("%s: code %d, asked under %q, output:\n%s", tt.name, code, *asked, out)
		}
	}
}

// newerGo makes the toolchain under test one of the newer release, for a fixture that needs it:
// the running Go when it is of that release, else genericMethodsToolchain, first on the PATH of the
// entries it returns. It sets a variable of this process, so its caller is not parallel.
func newerGo(t *testing.T) []string {
	t.Helper()
	if repo.OlderRelease(runtime.Version(), genericMethodsToolchain) {
		t.Setenv("FLOOR_TEST_TOOLCHAIN", genericMethodsToolchain)
	}
	return floortest.ToolchainOnPath(t)
}

// TestAModuleOfTheNewerRelease is the module of issue 14, of Go 1.27 with a method that has type
// parameters, in the test's own process: where a Go of that release built the tests, crap reads the
// method and passes; where an older one did, the module stops, with the cause, and is never passed
// over.
func TestAModuleOfTheNewerRelease(t *testing.T) {
	env := floortest.Env(t, newerGo(t)...)
	dir := floortest.Fixture(t, "crap-generic-method")
	var w strings.Builder
	inv := testInvocationWithoutTools(t, floortest.CacheFolder(t, floortest.Records(t, "fixed"), testNow), dir, ledger.Embedded(), env, &w, "check", "crap")
	inv.builtBy = runtime.Version()
	code := run(t.Context(), inv)
	out, line := w.String(), lineOf(w.String(), "crap")
	if first, _, _ := strings.Cut(out, "\n"); !strings.HasSuffix(first, " · target linux/amd64") {
		t.Errorf("one release, first line %q", first)
	}
	if repo.OlderRelease(runtime.Version(), genericMethodsToolchain) {
		if code != 2 || !lineReads(line, "crap", "error", "floor could not run again under a newer Go") ||
			!strings.Contains(out, " This one was built by "+runtime.Version()+" and could not run itself again under a newer Go:\n    this floor does not know its own package\n  Run floor with Go 1.27 or later.") {
			t.Fatalf("code %d, output:\n%s", code, out)
		}
		return
	}
	if code != 0 || !lineReads(line, "crap", "ok", "1 function judged") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestLintIsNotSilentOnTheNewerRelease is the other half of issue 14, in the test's own process: a
// suppression that also covers the next line, in a test file that the older parser refuses. Where a
// Go of the newer release built the tests, lint reports it; where an older one did, the module stops
// with nothing passed over, and golangci-lint is not built.
func TestLintIsNotSilentOnTheNewerRelease(t *testing.T) {
	newerGo(t)
	dir := floortest.WriteModule(t, map[string]string{
		"go.mod": "module example.com/box\n\n" + floortest.GoLines(t, "1.27.0"),
		"box.go": "// Package box is tested.\npackage box\n",
		"box_test.go": `package box

import "testing"

type rec struct {
	aa int //nolint:unused // kept for the trial
	bb int // the next line
	c  int
}

func (r rec) as[T any](f func(int) T) T { return f(r.c) }

func TestAs(t *testing.T) {
	if got := (rec{c: 2}).as(func(n int) int { return n }); got != 2 {
		t.Fatal(got)
	}
}
`,
	})
	older := repo.OlderRelease(runtime.Version(), genericMethodsToolchain)
	// A run that does not stop finds what it needs to build golangci-lint.
	toolsDir := floortest.ToolsDir(t)
	if !older {
		toolsDir = builtTools(t)
	}
	var w strings.Builder
	inv := testInvocationWithoutTools(t, floortest.CacheFolder(t, floortest.Records(t, "fixed"), testNow), dir, ledger.Embedded(), floortest.Env(t, floortest.ToolProxy(t)...), &w, "check", "lint")
	inv.toolsDir, inv.builtBy = toolsDir, runtime.Version()
	code := run(t.Context(), inv)
	out, line := w.String(), lineOf(w.String(), "lint")
	if older {
		built, err := os.ReadDir(toolsDir)
		if code != 2 || !lineReads(line, "lint", "error", "floor could not run again under a newer Go") || err != nil || len(built) != 0 {
			t.Fatalf("code %d, tools %v, %v, output:\n%s", code, built, err, out)
		}
		return
	}
	if code != 1 || !lineReads(line, "lint", "FAIL", "1 finding") || !strings.Contains(out, "suppression `//nolint:unused // kept for the trial` also covers line 7, ") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestFixNeedsNoSecondFloor: fix of a floor that an older Go built formats a module of the running
// Go's release with the real golangci-lint, and asks for no other floor. Where that release is 1.27,
// the file holds a method with type parameters.
func TestFixNeedsNoSecondFloor(t *testing.T) {
	t.Parallel()
	goLine, file := "1.26.0", "// Package box holds a function.\npackage box\n\n// Two is 2.\nfunc Two() int { return 2 }\n"
	if !repo.OlderRelease(runtime.Version(), genericMethodsToolchain) {
		goLine, file = "1.27.0", boxGo
	}
	dir := floortest.WriteModule(t, map[string]string{
		"go.mod": "module example.com/box\n\n" + floortest.GoLines(t, goLine), "box.go": strings.Replace(file, "{ return ", "{ return   ", 1),
	})
	var w strings.Builder
	inv := testInvocation(t, floortest.CacheFolder(t, floortest.Records(t, "fixed"), testNow), dir, ledger.Embedded(), floortest.Env(t), &w, "fix")
	inv.builtBy, inv.self = "go1.25.0", ownRecord(t)
	inv.exec = func(ctx context.Context, dir string, env, argv []string) tools.Output {
		if slices.Contains(argv, "-n") {
			t.Errorf("fix asked for another floor: %q", argv)
			return tools.Output{Code: 1}
		}
		return tools.RealExec(ctx, dir, env, argv)
	}
	code := run(t.Context(), inv)
	if got, err := os.ReadFile(filepath.Join(dir, "box.go")); err != nil || code != 0 || string(got) != file || !strings.Contains(w.String(), "   formatted 1 file\n") {
		t.Fatalf("code %d, %v, the file:\n%s\noutput:\n%s", code, err, got, w.String())
	}
}

// TestFixHandsOverWhatFloorsGoCannotRead: on every job, a Go 1.26 one too, fix hands a file with a
// method that has type parameters to golangci-lint, whose run is a fake here, as the Go command's
// are: a second real golangci-lint, built by the newer Go, would cost a job of the older one minutes.
func TestFixHandsOverWhatFloorsGoCannotRead(t *testing.T) {
	t.Parallel()
	const toolchain = "go1.27.0"
	dir := floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/box\n\ngo 1.27.0\n", "box.go": boxGo})
	var w strings.Builder
	inv := testInvocationWithoutTools(t, floortest.ToolsDir(t), dir, ledger.Embedded(), floortest.Env(t), &w, "fix")
	inv.toolsDir, inv.builtBy, inv.self = floortest.ToolsDir(t), olderToolchain, ownRecord(t)
	tool, _ := inv.ledger.Tool("golangci-lint")
	folder := tools.Pinned{Dir: inv.toolsDir}.Folder(tools.Go{Toolchain: toolchain}, tool)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "golangci-lint"+floortest.ExeSuffix()), []byte("a fake\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	var formatted []string
	root := t.TempDir()
	inv.exec = func(_ context.Context, _ string, _, argv []string) tools.Output {
		switch {
		case argv[0] != "go":
			formatted = append(formatted, argv[len(argv)-1])
		case argv[1] == "version":
			return tools.Output{Stdout: "go version " + toolchain + " " + runtime.GOOS + "/" + runtime.GOARCH + "\n"}
		case argv[1] == "env":
			return tools.Output{Stdout: root + "\n"}
		case argv[1] == "tool":
			t.Errorf("fix asked for another floor: %q", argv)
			return tools.Output{Code: 1}
		}
		return tools.Output{}
	}
	if code := run(t.Context(), inv); code != 0 || !slices.Equal(formatted, []string{"." + string(filepath.Separator) + "box.go"}) || lastLine(w.String()) != "Result: DONE" {
		t.Fatalf("code %d, formatted %q, output:\n%s", code, formatted, w.String())
	}
}
