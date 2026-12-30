package runner_test

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/runner"
	"github.com/nzneit/gofloor/internal/tools"
)

// floor gives stand-ins for the seven checks, in order, with the relations that section 5 and the
// crap design's section 5.5 give them. The stand-in for build declares NeedsPackages, as those
// for lint and vulnerabilities do; the real Build decides it itself. All but compromised need
// dependencies (M2). Each returns outs[name] (OK when absent) and counts its runs.
func floor(outs map[string]checks.Outcome) ([]checks.Check, map[string]*int) {
	runs := map[string]*int{}
	mk := func(name string, needs, deps bool, stop string, after ...string) checks.Check {
		n := new(int)
		runs[name] = n
		return checks.Check{
			Name: name, NeedsPackages: needs, NeedsDependencies: deps, StopNote: stop, After: after,
			Run: func(_ context.Context, in checks.Input) checks.Result {
				*n++
				return checks.Result{Outcome: outs[name]}
			},
		}
	}
	return []checks.Check{
		mk("tidy", false, true, ""),
		mk("compromised", false, false, "a compromised dependency"),
		mk("build", true, true, "the build failed"),
		mk("lint", true, true, "", "build"),
		mk("vulnerabilities", true, true, "", "build"),
		mk("test", true, true, "the tests failed", "compromised", "build"),
		mk("crap", true, true, "", "test"),
	}, runs
}

// module makes a module at path with go line goLine in a new temporary folder, writing its go.mod
// and each named file as "package p\n", since the runner reads them.
func module(t *testing.T, path, goLine string, files ...string) *repo.Module {
	t.Helper()
	dir := t.TempDir()
	gm := repo.GoMod{Module: "example.com/m", Go: goLine}
	content := "module " + gm.Module + "\n"
	if goLine != "" {
		content += "\ngo " + goLine + "\n"
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("package p\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	goFiles := slices.Clone(files)
	slices.Sort(goFiles)
	return &repo.Module{Path: path, Dir: dir, GoMod: gm, GoFiles: goFiles}
}

// goCmd answers go version as the toolchain in GOTOOLCHAIN would and go mod download with
// success, or with a failure in the folder failFetch, and logs each call as "probe <toolchain>"
// or "fetch <toolchain>".
func goCmd(log *[]string, failFetch string) tools.ExecFunc {
	return func(_ context.Context, dir string, env, argv []string) tools.Output {
		tc := ""
		for _, kv := range env {
			if v, ok := strings.CutPrefix(kv, "GOTOOLCHAIN="); ok {
				tc = v
			}
		}
		if argv[1] == "mod" {
			*log = append(*log, "fetch "+tc)
			if dir == failFetch {
				return tools.Output{Code: 1, Stderr: "go: example.com/notthere@v1.0.0: module lookup disabled by GOPROXY=off\n"}
			}
			return tools.Output{}
		}
		*log = append(*log, "probe "+tc)
		return tools.Output{Stdout: "go version " + tc + " " + runtime.GOOS + "/" + runtime.GOARCH + "\n"}
	}
}

// run runs cs on mods with goCmd's answers and the supported releases 1.26 and 1.27.
func run(t *testing.T, cs []checks.Check, mods ...*repo.Module) runner.Results {
	t.Helper()
	var log []string
	return runner.Run(context.Background(), runner.Input{
		Repo: &repo.Repo{Modules: mods}, Checks: cs,
		Shared: checks.Shared{Exec: goCmd(&log, "")}, Supported: []string{"1.26", "1.27"},
	})
}

// outcomes gives "<outcome>|<note>" for each check of module i.
func outcomes(r runner.Results, i int) map[string]string {
	got := map[string]string{}
	for _, c := range r.Modules[i].Checks {
		got[c.Name] = c.Result.Outcome.String() + "|" + c.Result.Note
	}
	return got
}

func TestAFailureDoesNotStopTheChecksAfterIt(t *testing.T) {
	cs, runs := floor(map[string]checks.Outcome{"tidy": checks.Fail})
	run(t, cs, module(t, ".", "1.27.3", "main.go"))
	for name, n := range runs {
		if *n != 1 {
			t.Errorf("%s ran %d times", name, *n)
		}
	}
}

func TestAFailedBuildStopsTheChecksThatNeedCompiledCode(t *testing.T) {
	cs, runs := floor(map[string]checks.Outcome{"build": checks.Fail})
	got := outcomes(run(t, cs, module(t, ".", "1.27.3", "main.go")), 0)
	for _, name := range []string{"lint", "vulnerabilities", "test"} {
		if got[name] != "not run|the build failed" || *runs[name] != 0 {
			t.Errorf("%s: %q, %d runs", name, got[name], *runs[name])
		}
	}
	if *runs["compromised"] != 1 {
		t.Error("a failed build stopped compromised")
	}
}

func TestAFailedCompromisedStopsTheTests(t *testing.T) {
	cs, runs := floor(map[string]checks.Outcome{"compromised": checks.Fail})
	got := outcomes(run(t, cs, module(t, ".", "1.27.3", "main.go")), 0)
	if got["test"] != "not run|a compromised dependency" || *runs["test"] != 0 {
		t.Errorf("test: %q", got["test"])
	}
	for _, name := range []string{"build", "lint", "vulnerabilities"} {
		if *runs[name] != 1 {
			t.Errorf("a failed compromised stopped %s", name)
		}
	}
}

func TestTheFirstCauseIsNamed(t *testing.T) {
	cs, _ := floor(map[string]checks.Outcome{"compromised": checks.Fail, "build": checks.Fail})
	if got := outcomes(run(t, cs, module(t, ".", "1.27.3", "main.go")), 0)["test"]; got != "not run|a compromised dependency" {
		t.Errorf("test: %q", got)
	}
	cs, _ = floor(map[string]checks.Outcome{"compromised": checks.Fail})
	got := outcomes(run(t, cs, module(t, ".", "1.27.3")), 0)
	if got["build"] != "not run|no packages" || got["test"] != "not run|no packages" {
		t.Errorf("no packages: %v", got)
	}
}

func TestAnErrorAGapOrUnverifiedDoesNotStop(t *testing.T) {
	for _, o := range []checks.Outcome{checks.Error, checks.Gap, checks.Unverified} {
		cs, runs := floor(map[string]checks.Outcome{"compromised": o, "build": o})
		run(t, cs, module(t, ".", "1.27.3", "main.go"))
		if *runs["test"] != 1 || *runs["lint"] != 1 {
			t.Errorf("an outcome %v stopped a check", o)
		}
	}
}

func TestAModuleWithoutPackages(t *testing.T) {
	cs, runs := floor(nil)
	got := outcomes(run(t, cs, module(t, ".", "1.27.3", "_gen.go")), 0)
	if *runs["tidy"] != 1 || *runs["compromised"] != 1 {
		t.Error("tidy and compromised must run in a module without packages")
	}
	for _, name := range []string{"build", "lint", "vulnerabilities", "test", "crap"} {
		if got[name] != "not run|no packages" {
			t.Errorf("%s: %q", name, got[name])
		}
	}
}

func TestARefusedModule(t *testing.T) {
	cs, runs := floor(nil)
	var log []string
	r := runner.Run(context.Background(), runner.Input{
		Repo: &repo.Repo{Modules: []*repo.Module{
			module(t, ".", "1.25.0", "main.go"), module(t, "tools", "1.27.3", "t.go"),
			module(t, "empty", "1.25.0"),
		}},
		Checks: cs, Shared: checks.Shared{Exec: goCmd(&log, "")}, Supported: []string{"1.26", "1.27"},
	})
	refused := r.Modules[0]
	if refused.Toolchain != "" || !slices.Equal(log, []string{"probe go1.27.3", "fetch go1.27.3"}) {
		t.Errorf("toolchain %q, Go commands %q", refused.Toolchain, log)
	}
	for i, c := range refused.Checks {
		if c.Result.Outcome != checks.Error || c.Result.Note != "Go release not supported" || (i == 0) != (len(c.Result.Text) > 0) {
			t.Errorf("%s: %+v", c.Name, c.Result)
		}
	}
	if !strings.HasPrefix(refused.Checks[0].Result.Text[0], "The go line names Go 1.25,") {
		t.Errorf("cause = %q", refused.Checks[0].Result.Text)
	}
	if *runs["tidy"] != 1 || r.Modules[1].Checks[0].Result.Outcome != checks.OK {
		t.Error("a refused module stopped the other module's checks")
	}
	// A refused module with no packages: every check is error all the same, never not run.
	if got := outcomes(r, 2); got["build"] != "error|Go release not supported" || got["test"] != "error|Go release not supported" {
		t.Errorf("refused module without packages: %v", got)
	}
}

func TestAFailedFetch(t *testing.T) {
	cs, runs := floor(nil)
	var log []string
	root, other := module(t, ".", "1.27.3", "main.go"), module(t, "tools", "1.27.3", "t.go")
	r := runner.Run(context.Background(), runner.Input{
		Repo: &repo.Repo{Modules: []*repo.Module{root, other}}, Checks: cs,
		Shared: checks.Shared{Exec: goCmd(&log, root.Dir)}, Supported: []string{"1.26", "1.27"},
	})
	got := outcomes(r, 0)
	for _, name := range []string{"tidy", "build", "lint", "vulnerabilities", "test"} {
		if got[name] != "error|dependencies could not be fetched" {
			t.Errorf("%s: %q", name, got[name])
		}
	}
	want := []string{"the dependencies of this module could not be fetched", "  go: example.com/notthere@v1.0.0: module lookup disabled by GOPROXY=off"}
	if text := r.Modules[0].Checks[0].Result.Text; !slices.Equal(text, want) || len(r.Modules[0].Checks[2].Result.Text) != 0 {
		t.Errorf("Text = %q", text)
	}
	if *runs["compromised"] != 2 || *runs["tidy"] != 1 || *runs["build"] != 1 || *runs["test"] != 1 {
		t.Errorf("runs: compromised %d, tidy %d, build %d, test %d", *runs["compromised"], *runs["tidy"], *runs["build"], *runs["test"])
	}
	if got := outcomes(r, 1); got["tidy"] != "ok|" || got["test"] != "ok|" {
		t.Errorf("a failed fetch in one module stopped the other's checks: %v", got)
	}
}

// TestAFailedFetchWinsOverNoPackages: in a module with no packages whose fetch failed, every check
// that needs dependencies is error, as for a refused module (M2). The stand-in for build declares
// NeedsPackages false, as the real Build does.
func TestAFailedFetchWinsOverNoPackages(t *testing.T) {
	cs, _ := floor(nil)
	cs[2].NeedsPackages = false
	var log []string
	m := module(t, ".", "1.27.3", "_gen.go")
	r := runner.Run(context.Background(), runner.Input{
		Repo: &repo.Repo{Modules: []*repo.Module{m}}, Checks: cs,
		Shared: checks.Shared{Exec: goCmd(&log, m.Dir)}, Supported: []string{"1.26", "1.27"},
	})
	got := outcomes(r, 0)
	for _, name := range []string{"tidy", "build", "test"} {
		if got[name] != "error|dependencies could not be fetched" {
			t.Errorf("%s: %q", name, got[name])
		}
	}
}

func TestAToolchainThatCannotBeHad(t *testing.T) {
	cs, runs := floor(nil)
	r := runner.Run(context.Background(), runner.Input{
		Repo: &repo.Repo{Modules: []*repo.Module{module(t, ".", "1.27.3", "main.go")}}, Checks: cs, Supported: []string{"1.26", "1.27"},
		Shared: checks.Shared{Exec: func(context.Context, string, []string, []string) tools.Output {
			return tools.Output{Code: 1, Stderr: "go: download go1.27.3 for linux/amd64: toolchain not available\n"}
		}},
	})
	m := r.Modules[0]
	if m.Toolchain != "go1.27.3" || *runs["tidy"] != 0 {
		t.Fatalf("toolchain %q, tidy ran %d times", m.Toolchain, *runs["tidy"])
	}
	for _, c := range m.Checks {
		if c.Result.Outcome != checks.Error || c.Result.Note != "toolchain go1.27.3 could not be had" {
			t.Errorf("%s: %+v", c.Name, c.Result)
		}
	}
	if text := m.Checks[0].Result.Text; !strings.HasPrefix(text[0], "the toolchain go1.27.3 could not be had") || !slices.ContainsFunc(text, func(l string) bool { return strings.Contains(l, "toolchain not available") }) {
		t.Errorf("Text = %q", text)
	}
}

func TestAGoModThatCannotBeRead(t *testing.T) {
	cs, _ := floor(nil)
	m := module(t, ".", "", "main.go")
	m.GoModErr = errors.New("go.mod:3: repeated go statement")
	r := run(t, cs, m)
	if c := r.Modules[0].Checks[0]; c.Result.Outcome != checks.Error || c.Result.Note != "go.mod cannot be read" || c.Result.Text[0] != "go.mod cannot be read: go.mod:3: repeated go statement" {
		t.Errorf("%+v", c.Result)
	}
}

// TestAGoModErrorIsEscaped: the error of a go.mod that cannot be read can hold a raw token of the
// file, such as a quoted value with ESC in it, which the Text escapes (P12).
func TestAGoModErrorIsEscaped(t *testing.T) {
	_, err := repo.ParseGoMod([]byte("module \"a\\q\x1b[8m\"\n"))
	if err == nil || !strings.Contains(err.Error(), "\x1b") {
		t.Fatalf("ParseGoMod gave %v; want an error that holds the raw ESC", err)
	}
	cs, _ := floor(nil)
	m := module(t, ".", "", "main.go")
	m.GoModErr = err
	r := run(t, cs, m)
	if text := r.Modules[0].Checks[0].Result.Text[0]; text != `go.mod cannot be read: line 1: the quoted value "a\q\x1b[8m" cannot be read` {
		t.Errorf("Text[0] = %q", text)
	}
}

// TestARefusalIsEscaped: a refusal holds the go or toolchain line's value as the go.mod gives it,
// which a quoted value or a raw ESC can make a line break or an escape sequence; the Text escapes
// it, so that it can forge no Result line and hide none in a terminal (X18).
func TestARefusalIsEscaped(t *testing.T) {
	const tail = ", which is not a release this gofloor version was proven with. Supported releases: 1.26, 1.27."
	tests := []struct{ goMod, want string }{
		{
			"module example.com/m\n\ngo \"1.26\\nResult: PASS\\x1b[8m\"\n",
			`The go line reads 1.26\nResult: PASS\x1b[8m` + tail,
		},
		{
			"module example.com/m\n\ngo 1.26.0\n\ntoolchain \"go1.27.3\\nResult: PASS\\x1b[8m\"\n",
			`The toolchain line reads go1.27.3\nResult: PASS\x1b[8m, which is not a toolchain this gofloor version was proven with. Supported releases: 1.26, 1.27.`,
		},
		{
			"module example.com/m\n\ngo 1.26\x1b[8m\n",
			`The go line reads 1.26\x1b[8m` + tail,
		},
	}
	for _, tt := range tests {
		gm, err := repo.ParseGoMod([]byte(tt.goMod))
		if err != nil || !strings.Contains(gm.Go+gm.Toolchain, "\x1b") {
			t.Fatalf("ParseGoMod(%q) = %+v, %v; want a value that holds the raw ESC", tt.goMod, gm, err)
		}
		cs, _ := floor(nil)
		m := module(t, ".", "", "main.go")
		m.GoMod = gm
		r := run(t, cs, m)
		c := r.Modules[0].Checks[0]
		if c.Result.Outcome != checks.Error || c.Result.Note != "Go release not supported" || len(c.Result.Text) != 1 {
			t.Errorf("%q: %+v", tt.goMod, c.Result)
			continue
		}
		if text := c.Result.Text[0]; strings.Contains(text, "\n") || strings.Contains(text, "\x1b") || text != tt.want {
			t.Errorf("%q: Text[0] = %q; want %q", tt.goMod, text, tt.want)
		}
	}
}

// TestAFetchErrorIsEscaped: when the fetch cannot read go.sum, its error names the module's
// folder, which can hold ESC; the Text escapes it, so that it can hide no line in a terminal (X18).
// The Go command never runs.
func TestAFetchErrorIsEscaped(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "y\x1b[8m")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Skipf("this system refuses a folder named %q: %v", "y\x1b[8m", err)
	}
	gm := repo.GoMod{Module: "example.com/m", Go: "1.27.3"}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/m\n\ngo 1.27.3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "go.sum"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := os.ReadFile(filepath.Join(dir, "go.sum"))
	var pe *fs.PathError
	if !errors.As(err, &pe) {
		t.Fatalf("reading the folder go.sum gave %v", err)
	}
	cs, _ := floor(nil)
	r := run(t, cs, &repo.Module{Path: "y\x1b[8m", Dir: dir, GoMod: gm, HasGoSum: true})
	want := []string{
		"the dependencies of this module could not be fetched",
		"  " + pe.Op + " " + filepath.Join(parent, `y\x1b[8m`, "go.sum") + ": " + pe.Err.Error(),
	}
	c := r.Modules[0].Checks[0]
	if c.Result.Outcome != checks.Error || c.Result.Note != "dependencies could not be fetched" {
		t.Fatalf("%+v", c.Result)
	}
	if text := strings.Join(c.Result.Text, "\n"); strings.Contains(text, "\x1b") || !slices.Equal(c.Result.Text, want) {
		t.Errorf("Text = %q; want %q", c.Result.Text, want)
	}
}

// TestATagDiscoveryErrorIsEscaped: the cap's error names the file by its path, a value of the
// repository, so the Text escapes a character in the name that Printable writes as an escape, here
// U+00A0 (7, rule 11). The module is built by hand, so no check runs.
func TestATagDiscoveryErrorIsEscaped(t *testing.T) {
	dir := t.TempDir()
	file := "a" + string(rune(0x00a0)) + ".go"
	line := "//go:build t1 && t2 && t3 && t4 && t5 && t6 && t7 && t8 && t9 && t10 && t11 && t12 && t13 && t14 && t15 && t16 && t17\n\npackage p\n"
	if err := os.WriteFile(filepath.Join(dir, file), []byte(line), 0o644); err != nil {
		t.Fatal(err)
	}
	gm := repo.GoMod{Module: "example.com/m", Go: "1.27.3"}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/m\n\ngo 1.27.3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := &repo.Module{Path: ".", Dir: dir, GoMod: gm, GoFiles: []string{file}}
	cs, runs := floor(nil)
	r := run(t, cs, m)
	for check, n := range runs {
		if *n != 0 {
			t.Errorf("%s ran %d times, want no check on a module whose tags could not be discovered", check, *n)
		}
	}
	for _, c := range r.Modules[0].Checks {
		if c.Result.Outcome != checks.Error || c.Result.Note != "build tags could not be discovered" {
			t.Errorf("%s: %+v", c.Name, c.Result)
		}
	}
	want := []string{`a\u00a0.go: the build line names 17 tags, more than the 16 gofloor discovers in one line`}
	if text := r.Modules[0].Checks[0].Result.Text; !slices.Equal(text, want) {
		t.Errorf("Text = %q, want %q", text, want)
	}
}

// TestAFetchsGoCommandLinesAreEscaped: in a failed go mod download, each leading tab of a line the
// Go command printed is written as two spaces after the two of the indentation (X14), and ESC is
// written as its escape (X18).
func TestAFetchsGoCommandLinesAreEscaped(t *testing.T) {
	var log []string
	probe := goCmd(&log, "")
	exec := func(ctx context.Context, dir string, env, argv []string) tools.Output {
		if argv[1] == "mod" {
			return tools.Output{Code: 1, Stderr: "go: example.com/x@v1.0.0: parsing go.mod:\n" +
				"\tmodule declares its path as: example.com/y\n" +
				"\t        but was required as: example.com/x\n" +
				"go: inner \x1b[8m ESC\n"}
		}
		return probe(ctx, dir, env, argv)
	}
	cs, _ := floor(nil)
	r := runner.Run(context.Background(), runner.Input{
		Repo: &repo.Repo{Modules: []*repo.Module{module(t, ".", "1.27.3", "main.go")}}, Checks: cs,
		Shared: checks.Shared{Exec: exec}, Supported: []string{"1.26", "1.27"},
	})
	want := []string{
		"the dependencies of this module could not be fetched",
		"  go: example.com/x@v1.0.0: parsing go.mod:",
		"    module declares its path as: example.com/y",
		"            but was required as: example.com/x",
		`  go: inner \x1b[8m ESC`,
	}
	if text := r.Modules[0].Checks[0].Result.Text; !slices.Equal(text, want) {
		t.Errorf("Text = %q; want %q", text, want)
	}
}

func TestProbesComeBeforeTheFirstCheck(t *testing.T) {
	var log []string
	c := checks.Check{Name: "tidy", NeedsDependencies: true, Run: func(_ context.Context, in checks.Input) checks.Result {
		log = append(log, "check "+in.Go.Toolchain)
		return checks.Result{}
	}}
	runner.Run(context.Background(), runner.Input{
		Repo:   &repo.Repo{Modules: []*repo.Module{module(t, ".", "1.27.3", "a.go"), module(t, "tools", "1.26.0", "b.go")}},
		Checks: []checks.Check{c}, Shared: checks.Shared{Exec: goCmd(&log, "")}, Supported: []string{"1.26", "1.27"},
	})
	want := []string{"probe go1.27.3", "probe go1.26.0", "fetch go1.27.3", "fetch go1.26.0", "check go1.27.3", "check go1.26.0"}
	if !slices.Equal(log, want) {
		t.Fatalf("order = %q, want %q", log, want)
	}
}

func TestAnAfterEntryNotInTheRunIsPassedOver(t *testing.T) {
	cs, runs := floor(nil)
	run(t, []checks.Check{cs[0], cs[5]}, module(t, ".", "1.27.3", "main.go")) // tidy and test only
	if *runs["test"] != 1 {
		t.Fatal("test did not run without compromised and build")
	}
	run(t, []checks.Check{cs[0], cs[6]}, module(t, ".", "1.27.3", "main.go")) // tidy and crap: the row test off
	if *runs["crap"] != 1 {
		t.Fatal("crap did not run without test")
	}
}

func TestDurations(t *testing.T) {
	cs, _ := floor(nil)
	var log []string
	ticks := []time.Duration{0, time.Second, 3 * time.Second, 6 * time.Second}
	start := time.Unix(0, 0)
	i := 0
	r := runner.Run(context.Background(), runner.Input{
		Repo: &repo.Repo{Modules: []*repo.Module{module(t, ".", "1.27.3", "main.go")}}, Checks: cs[:2],
		Shared: checks.Shared{Exec: goCmd(&log, "")}, Supported: []string{"1.26", "1.27"},
		Now: func() time.Time { d := ticks[i]; i++; return start.Add(d) },
	})
	if got := []time.Duration{r.Modules[0].Checks[0].Took, r.Modules[0].Checks[1].Took}; !slices.Equal(got, []time.Duration{time.Second, 3 * time.Second}) {
		t.Fatalf("Took = %v", got)
	}
}

// TestAFailureStopsChecksInItsOwnModuleOnly: build fails in the root module and passes in the
// other, so only the root module's checks after build are not run, and they took no time.
func TestAFailureStopsChecksInItsOwnModuleOnly(t *testing.T) {
	cs, runs := floor(nil)
	root, other := module(t, ".", "1.27.3", "main.go"), module(t, "tools", "1.27.3", "t.go")
	cs[2].Run = func(_ context.Context, in checks.Input) checks.Result {
		*runs["build"]++
		if in.Module.Dir == root.Dir {
			return checks.Result{Outcome: checks.Fail}
		}
		return checks.Result{}
	}
	r := run(t, cs, root, other)
	got0, got1 := outcomes(r, 0), outcomes(r, 1)
	for _, name := range []string{"lint", "vulnerabilities", "test"} {
		if got0[name] != "not run|the build failed" || got1[name] != "ok|" {
			t.Errorf("%s: root %q, other %q", name, got0[name], got1[name])
		}
	}
	if *runs["lint"] != 1 || *runs["test"] != 1 {
		t.Errorf("runs: lint %d, test %d", *runs["lint"], *runs["test"])
	}
	if took := r.Modules[0].Checks[3].Took; took != 0 {
		t.Errorf("lint did not run and took %v", took)
	}
}

// TestAStoppedModuleIsNeitherProbedNorFetched: no Go command runs for a module whose go.mod cannot
// be read, and every check of it is error.
func TestAStoppedModuleIsNeitherProbedNorFetched(t *testing.T) {
	cs, _ := floor(nil)
	var log []string
	bad := module(t, ".", "", "main.go")
	bad.GoModErr = errors.New("line 3: repeated go line")
	r := runner.Run(context.Background(), runner.Input{
		Repo: &repo.Repo{Modules: []*repo.Module{bad, module(t, "tools", "1.27.3", "t.go")}}, Checks: cs,
		Shared: checks.Shared{Exec: goCmd(&log, "")}, Supported: []string{"1.26", "1.27"},
	})
	if want := []string{"probe go1.27.3", "fetch go1.27.3"}; !slices.Equal(log, want) {
		t.Errorf("Go commands %q, want %q", log, want)
	}
	for _, c := range r.Modules[0].Checks {
		if c.Result.Outcome != checks.Error {
			t.Errorf("%s: %+v", c.Name, c.Result)
		}
	}
}

// TestNoFetchWithoutACheckThatNeedsDependencies: a run whose checks need no dependencies probes
// each module and fetches nothing.
func TestNoFetchWithoutACheckThatNeedsDependencies(t *testing.T) {
	cs, runs := floor(nil)
	var log []string
	runner.Run(context.Background(), runner.Input{
		Repo:   &repo.Repo{Modules: []*repo.Module{module(t, ".", "1.27.3", "main.go"), module(t, "tools", "1.26.0", "t.go")}},
		Checks: cs[1:2], Shared: checks.Shared{Exec: goCmd(&log, "")}, Supported: []string{"1.26", "1.27"},
	})
	if want := []string{"probe go1.27.3", "probe go1.26.0"}; !slices.Equal(log, want) || *runs["compromised"] != 2 {
		t.Errorf("Go commands %q, want %q; compromised ran %d times", log, want, *runs["compromised"])
	}
}

// TestFixRunsEachFixInOrder: only checks with a Fix run, in order, in each module; a refused module
// gives error for each, with the cause in the first (8, mechanic 2), and one of a newer release than
// the Go that built gofloor is fixed as any other; nothing is fetched.
func TestFixRunsEachFixInOrder(t *testing.T) {
	var log []string
	var ran []string
	fixer := func(name string) checks.Check {
		return checks.Check{
			Name: name, NeedsPackages: true, Run: func(context.Context, checks.Input) checks.Result {
				t.Fatal("Run called by Fix")
				return checks.Result{}
			},
			Fix: func(_ context.Context, in checks.Input) checks.Result {
				ran = append(ran, name+" "+in.Module.Path)
				return checks.Result{Note: "done"}
			},
		}
	}
	plain := checks.Check{Name: "build", Run: func(context.Context, checks.Input) checks.Result { return checks.Result{} }}
	r := &repo.Repo{Modules: []*repo.Module{
		{Path: ".", Dir: "/r", GoMod: repo.GoMod{Module: "example.com/r", Go: "1.27.3"}},
		{Path: "old", Dir: "/r/old", GoMod: repo.GoMod{Module: "example.com/old", Go: "1.25.0"}},
	}}
	res := runner.Fix(context.Background(), runner.Input{
		Repo: r, Checks: []checks.Check{fixer("tidy"), plain, fixer("lint")},
		Shared: checks.Shared{Exec: goCmd(&log, "")}, Supported: []string{"1.26", "1.27"}, BuiltBy: "go1.26.7",
	})
	if !slices.Equal(ran, []string{"tidy .", "lint ."}) {
		t.Errorf("ran %q", ran)
	}
	if len(res.Modules) != 2 || len(res.Modules[0].Checks) != 2 ||
		res.Modules[0].Checks[0].Name != "tidy" || res.Modules[0].Checks[1].Name != "lint" ||
		len(res.Modules[1].Checks) != 2 || res.Modules[1].Checks[0].Name != "tidy" || res.Modules[1].Checks[1].Name != "lint" ||
		res.Modules[1].Checks[0].Result.Outcome != checks.Error || res.Modules[1].Checks[0].Result.Note != "Go release not supported" ||
		len(res.Modules[1].Checks[0].Result.Text) == 0 || len(res.Modules[1].Checks[1].Result.Text) != 0 {
		t.Errorf("%+v", res)
	}
	for _, l := range log {
		if strings.HasPrefix(l, "fetch ") {
			t.Errorf("Fix fetched: %s", l)
		}
	}
}

// TestFixDurations: Fix times each fixer with the clock it is given.
func TestFixDurations(t *testing.T) {
	var log []string
	ticks := []time.Duration{0, time.Second, 3 * time.Second, 6 * time.Second}
	start := time.Unix(0, 0)
	i := 0
	fixer := func(name string) checks.Check {
		return checks.Check{Name: name, Fix: func(context.Context, checks.Input) checks.Result { return checks.Result{} }}
	}
	r := runner.Fix(context.Background(), runner.Input{
		Repo:   &repo.Repo{Modules: []*repo.Module{module(t, ".", "1.27.3", "main.go")}},
		Checks: []checks.Check{fixer("tidy"), fixer("lint")}, Shared: checks.Shared{Exec: goCmd(&log, "")},
		Supported: []string{"1.26", "1.27"},
		Now:       func() time.Time { d := ticks[i]; i++; return start.Add(d) },
	})
	if got := []time.Duration{r.Modules[0].Checks[0].Took, r.Modules[0].Checks[1].Took}; !slices.Equal(got, []time.Duration{time.Second, 3 * time.Second}) {
		t.Fatalf("Took = %v", got)
	}
}

// TestFixFetchesNothing: in a module whose go.mod a fetch could read, and with a fixer that declares
// NeedsDependencies, Fix starts the probe and no other Go command.
func TestFixFetchesNothing(t *testing.T) {
	var log []string
	ran := 0
	fixer := checks.Check{
		Name: "tidy", NeedsDependencies: true, Run: func(context.Context, checks.Input) checks.Result { return checks.Result{} },
		Fix: func(context.Context, checks.Input) checks.Result { ran++; return checks.Result{} },
	}
	runner.Fix(context.Background(), runner.Input{
		Repo:   &repo.Repo{Modules: []*repo.Module{module(t, ".", "1.27.3", "main.go")}},
		Checks: []checks.Check{fixer}, Shared: checks.Shared{Exec: goCmd(&log, "")}, Supported: []string{"1.26", "1.27"},
	})
	if want := []string{"probe go1.27.3"}; !slices.Equal(log, want) || ran != 1 {
		t.Errorf("Go commands %q, want %q; the fix ran %d times", log, want, ran)
	}
}

// TestACheckIsNotRunWhenACheckItListsWasNotRun: for each note of a test not run, crap is not run
// with it (the crap design's 5.5).
func TestACheckIsNotRunWhenACheckItListsWasNotRun(t *testing.T) {
	for note, outs := range map[string]map[string]checks.Outcome{
		checks.NoPackages:          nil,
		"a compromised dependency": {"compromised": checks.Fail},
		"the build failed":         {"build": checks.Fail},
	} {
		t.Run(note, func(t *testing.T) {
			cs, runs := floor(outs)
			if note == checks.NoPackages {
				cs[5].Run = func(context.Context, checks.Input) checks.Result {
					return checks.Result{Outcome: checks.NotRun, Note: checks.NoPackages}
				}
			}
			got := outcomes(run(t, cs, module(t, ".", "1.27.3", "main.go")), 0)
			if got["test"] != "not run|"+note || got["crap"] != "not run|"+note || *runs["crap"] != 0 {
				t.Errorf("test %q, crap %q, crap ran %d times", got["test"], got["crap"], *runs["crap"])
			}
		})
	}
}

func TestTheTestsFailedStopsTheCheckThatListsTest(t *testing.T) {
	cs, runs := floor(map[string]checks.Outcome{"test": checks.Fail})
	if got := outcomes(run(t, cs, module(t, ".", "1.27.3", "main.go")), 0)["crap"]; got != "not run|the tests failed" || *runs["crap"] != 0 {
		t.Errorf("crap: %q, %d runs", got, *runs["crap"])
	}
}

func TestACheckRunsAfterAListedCheckThatCouldNotRun(t *testing.T) {
	for _, o := range []checks.Outcome{checks.Error, checks.Gap} {
		cs, runs := floor(map[string]checks.Outcome{"test": o})
		if got := outcomes(run(t, cs, module(t, ".", "1.27.3", "main.go")), 0)["crap"]; got != "ok|" || *runs["crap"] != 1 {
			t.Errorf("test %v: crap %q, %d runs", o, got, *runs["crap"])
		}
	}
}

// TestAModuleOfANewerReleaseThanGofloorsGo: each check of such a module is an error, with the cause
// once, under the first, its lines escaped, and then the remedy; the line on another run stands
// before the remedy when the cause is a file that was not ready. Nothing is fetched for such a
// module, and an older module's checks run.
func TestAModuleOfANewerReleaseThanGofloorsGo(t *testing.T) {
	const (
		first  = "This module needs a floor built by Go 1.27 or later. This one was built by go1.26.7 and could not run itself again under a newer Go:"
		again  = "Another run may still have been writing that file, so first run the check again."
		remedy = "Run floor with Go 1.27 or later. On this machine: put env GOTOOLCHAIN=go1.27.5 before the go command that starts or installs floor. In CI: set up Go 1.27 or later for the job."
	)
	for name, tt := range map[string]struct {
		why  map[string]runner.NoSecondFloor
		want []string
	}{
		"a final cause": {
			map[string]runner.NoSecondFloor{"go1.27.5": {Cause: []string{"go tool -n x gave no file under go1.27.5", "  go: no\x1b[8m such tool", "  \tat x"}}},
			[]string{first, "  go tool -n x gave no file under go1.27.5", `    go: no\x1b[8m such tool`, "      at x", remedy},
		},
		"a file that is not ready": {
			map[string]runner.NoSecondFloor{"go1.27.5": {Cause: []string{"/c/floor is short"}, Unready: true}, "go1.27.4": {Cause: []string{"another"}}},
			[]string{first, "  /c/floor is short", again, remedy},
		},
		"no cause": {nil, []string{first, remedy}},
	} {
		cs, runs := floor(nil)
		var log []string
		in := runner.Input{
			Repo:   &repo.Repo{Modules: []*repo.Module{module(t, ".", "1.26.9", "main.go"), module(t, "gen", "1.27.5", "gen.go")}},
			Checks: cs, Shared: checks.Shared{Exec: goCmd(&log, "")}, Supported: []string{"1.26", "1.27"},
			BuiltBy: "go1.26.7", NoSecondFloor: tt.why,
		}
		r := runner.Run(t.Context(), in)
		for i, c := range r.Modules[1].Checks {
			want := tt.want
			if i > 0 {
				want = nil
			}
			if c.Result.Outcome != checks.Error || c.Result.Note != "floor could not run again under a newer Go" || !slices.Equal(c.Result.Text, want) {
				t.Errorf("%s: %s: %+v", name, c.Name, c.Result)
			}
		}
		if got := outcomes(r, 0); got["tidy"] != "ok|" || *runs["tidy"] != 1 {
			t.Errorf("%s: the older module: %v, tidy ran %d times", name, got, *runs["tidy"])
		}
		if want := []string{"probe go1.26.9", "probe go1.27.5", "fetch go1.26.9"}; !slices.Equal(log, want) {
			t.Errorf("%s: Go commands %q, want %q", name, log, want)
		}
	}
}

// A newer module whose toolchain cannot be had has that as its note, and not the stop of an older floor.
func TestAToolchainThatCannotBeHadIsTheCause(t *testing.T) {
	cs, _ := floor(nil)
	var log []string
	answer := goCmd(&log, "")
	r := runner.Run(t.Context(), runner.Input{
		Repo:   &repo.Repo{Modules: []*repo.Module{module(t, ".", "1.26.9", "main.go"), module(t, "gen", "1.27.5", "gen.go")}},
		Checks: cs, Supported: []string{"1.26", "1.27"}, BuiltBy: "go1.26.7",
		Shared: checks.Shared{Exec: func(ctx context.Context, dir string, env, argv []string) tools.Output {
			if slices.Contains(env, "GOTOOLCHAIN=go1.27.5") {
				return tools.Output{Code: 1, Stderr: "go: download go1.27.5: toolchain not available\n"}
			}
			return answer(ctx, dir, env, argv)
		}},
	})
	for _, c := range r.Modules[1].Checks {
		if c.Result.Outcome != checks.Error || c.Result.Note != "toolchain go1.27.5 could not be had" {
			t.Errorf("%s: %+v", c.Name, c.Result)
		}
	}
}
