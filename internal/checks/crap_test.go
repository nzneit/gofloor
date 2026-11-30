package checks_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/crap"
	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/suppress"
	"github.com/nzneit/gofloor/internal/tools"
)

// crapReleases are the releases under which the streams and profiles of testdata/crap were
// recorded.
var crapReleases = []string{"go1.26.0", "go1.27.4"}

// darwin is a host label that is not the target; the commands still run on this host.
var darwin = repo.Platform{OS: "darwin", Arch: "arm64"}

// vLines is a suppression at a line with no function: after fiveFile's text, the suppression
// stands at line 22, column 11.
const vLines = "\n// V holds a suppression at a line with no function.\nvar V = 1 //nolint:crap // r\n"

// fiveFile is the text of a file of package pkg that holds one function, name, at line 5 column
// 6, with 5 branches and 9 statements.
func fiveFile(pkg, name string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "// Package %s holds one function of five branches.\npackage %s\n\n", pkg, pkg)
	fmt.Fprintf(&b, "// %s steps n down once for each limit it passes.\nfunc %s(n int) int {\n", name, name)
	for i := 1; i <= 4; i++ {
		fmt.Fprintf(&b, "\tif n > %d {\n\t\tn--\n\t}\n", i)
	}
	b.WriteString("\treturn n\n}\n")
	return b.String()
}

// crapInput is input on dir with floortest.Env, on the host label host, with the embedded ledger.
func crapInput(t *testing.T, dir string, host repo.Platform) checks.Input {
	t.Helper()
	in := input(t, dir, floortest.Env(t))
	in.Host = host
	in.Ledger = ledger.Embedded()
	return in
}

// crapModule is crapInput on host on a copy of testdata/crap/module, the module of the recordings,
// whose go.mod is goMod's for example.com/crapcheck.
func crapModule(t *testing.T, host repo.Platform) checks.Input {
	t.Helper()
	return crapModuleWith(t, host, nil)
}

// crapModuleWith is crapModule with files (slash path to content) written into the copy before it
// is loaded.
func crapModuleWith(t *testing.T, host repo.Platform, files map[string]string) checks.Input {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("testdata", "crap", "module"))); err != nil {
		t.Fatal(err)
	}
	files = maps.Clone(files)
	if files == nil {
		files = map[string]string{}
	}
	files["go.mod"] = goMod(t, "example.com/crapcheck")
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return crapInput(t, dir, host)
}

// testFileD is the package d that the testfile recordings add to the module: fiveFile's Hop, and a
// test file that does not compile, so that only d's test binary fails to build (6.1; trial 31).
var testFileD = map[string]string{
	"d/d.go":      fiveFile("d", "Hop"),
	"d/d_test.go": "package d\n\nimport \"testing\"\n\nfunc TestD(t *testing.T) {\n\tif Hop(10) != missing {\n\t\tt.Fatal(\"Hop(10) is not missing\")\n\t}\n}\n",
}

// cgoOnly is crapInput on darwin on the module example.com/nc, whose x_linux.go is fiveFile's
// Five then extra, and whose x_darwin.go imports "C": no file compiles on darwin with cgo off.
func cgoOnly(t *testing.T, extra string) checks.Input {
	t.Helper()
	return crapInput(t, floortest.WriteModule(t, map[string]string{
		"go.mod":      goMod(t, "example.com/nc"),
		"x_linux.go":  fiveFile("x", "Five") + extra,
		"x_darwin.go": "package x\n\nimport \"C\"\n",
	}), darwin)
}

// dangling is crapInput on the target on the module example.com/d of a.go and a dangling link
// named name; it skips t only when the system refuses the link.
func dangling(t *testing.T, name string) checks.Input {
	t.Helper()
	dir := floortest.WriteModule(t, map[string]string{"go.mod": goMod(t, "example.com/d"), "a.go": "package a\n"})
	if err := os.Symlink("missing.go", filepath.Join(dir, name)); err != nil {
		t.Skipf("this system refuses a symbolic link: %v", err)
	}
	return crapInput(t, dir, repo.Target)
}

// replay gives a reply that copies testdata/crap/<name>-<release>.out to the profile's path, then
// answers with the .jsonl beside it, exit code 0 for pass and 1 for the others.
func replay(t *testing.T, name, release string) func(string) tools.Output {
	t.Helper()
	return func(profile string) tools.Output {
		base := filepath.Join("testdata", "crap", name+"-"+release)
		data, err := os.ReadFile(base + ".out")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(profile, data, 0o644); err != nil {
			t.Fatal(err)
		}
		stream, err := os.ReadFile(base + ".jsonl")
		if err != nil {
			t.Fatal(err)
		}
		code := 1
		if name == "pass" {
			code = 0
		}
		return tools.Output{Stdout: string(stream), Code: code}
	}
}

// answer gives a reply that writes profile at the profile's path, then answers with out.
func answer(t *testing.T, profile string, out tools.Output) func(string) tools.Output {
	t.Helper()
	return func(path string) tools.Output {
		if err := os.WriteFile(path, []byte(profile), 0o644); err != nil {
			t.Fatal(err)
		}
		return out
	}
}

// runCrap runs Crap on in with a fake Go command, as runTestIn does: the first go test command
// gets reply's answer for the path after its -coverprofile=; a second, any other command, or any
// go test command when reply is nil fails t. It returns the result and the go test commands in the
// order they ran.
func runCrap(t *testing.T, in checks.Input, reply func(profile string) tools.Output) (checks.Result, []testCall) {
	t.Helper()
	var calls []testCall
	in.Go.Exec = func(_ context.Context, _ string, env []string, argv []string) tools.Output {
		if len(argv) < 2 || argv[0] != "go" || argv[1] != "test" {
			t.Errorf("an unexpected command: %q", argv)
			return tools.Output{Code: -1, Err: errors.New("an unexpected command")}
		}
		calls = append(calls, testCall{slices.Clone(argv), slices.Clone(env)})
		if len(calls) == 1 && reply != nil {
			for _, arg := range argv {
				if profile, ok := strings.CutPrefix(arg, "-coverprofile="); ok {
					return reply(profile)
				}
			}
		}
		t.Errorf("go test command %d, with a reply %t: %q", len(calls), reply != nil, argv)
		return tools.Output{Code: -1, Err: errors.New("no answer for this go test command")}
	}
	r := checks.Crap.Run(context.Background(), in)
	return r, calls
}

// sameResult fails t, naming label, unless got and want are deeply equal.
func sameResult(t *testing.T, label string, got, want checks.Result) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s: Crap = %#v\nwant %#v", label, got, want)
	}
}

// wantFailed is the Fixed texts' failed-run block for in's module run with seed: the first line,
// lines, the Seed line, and the Reproduce line for pkgs, the packages as that line writes them.
func wantFailed(in checks.Input, seed int64, pkgs string, lines ...string) []string {
	return append(append([]string{"Failed in the measuring run (crap judged the coverage that was written):"}, lines...),
		fmt.Sprintf("Seed: %d", seed),
		fmt.Sprintf("Reproduce: env GOTOOLCHAIN=%s CGO_ENABLED=0 go test -shuffle=%d -coverpkg=./... -cover %s", in.Go.Toolchain, seed, pkgs))
}

func TestCrapUsesTheSeedOfTest(t *testing.T) {
	for _, release := range crapReleases {
		in := crapModule(t, repo.Target)
		r, calls := runCrap(t, in, replay(t, "pass", release))
		profile, _ := strings.CutPrefix(calls[0].argv[5], "-coverprofile=")
		want := []string{"go", "test", "-json", fmt.Sprintf("-shuffle=%d", seedOf(t, in)), "-coverpkg=./...", "-coverprofile=" + profile, "./..."}
		if !slices.Equal(calls[0].argv, want) || !filepath.IsAbs(profile) || filepath.Base(profile) != "cover.out" {
			t.Errorf("%s: argv = %q; want %q, with an absolute path named cover.out", release, calls[0].argv, want)
		}
		for name, value := range map[string]string{"CGO_ENABLED": "0", "GOOS": runtime.GOOS, "GOARCH": runtime.GOARCH, "GOAMD64": "v1", "GOARM64": "v8.0"} {
			if got := envValue(calls[0].env, name); got != value {
				t.Errorf("%s: %s=%q in the environment; want %q", release, name, got, value)
			}
		}
		sameResult(t, "pass-"+release, r, checks.Result{Outcome: checks.OK, Note: "3 functions judged"})
	}
}

// TestCrapMakesTheProfilesFolderAbsolute: with a relative temporary folder, the Go command, which
// runs in the module's folder, still gets the profile's absolute path (V6).
func TestCrapMakesTheProfilesFolderAbsolute(t *testing.T) {
	in := crapModule(t, repo.Target)
	t.Chdir(t.TempDir())
	if err := os.Mkdir("tmp", 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} { // os.TempDir's variables on Unix and on Windows
		t.Setenv(name, "tmp")
	}
	pass := tools.Output{Stdout: `{"Action":"pass","Package":"example.com/crapcheck/a"}` + "\n"}
	_, calls := runCrap(t, in, answer(t, "mode: set\n", pass))
	if len(calls) != 1 {
		t.Fatalf("%d go test commands, want 1", len(calls))
	}
	if profile, _ := strings.CutPrefix(calls[0].argv[5], "-coverprofile="); !filepath.IsAbs(profile) {
		t.Errorf("the profile's path %q is not absolute", profile)
	}
}

func TestCrapRemovesTheProfilesFolder(t *testing.T) {
	for _, tt := range []struct {
		reply func(string) tools.Output
		want  checks.Outcome
	}{{replay(t, "pass", "go1.27.4"), checks.OK}, {func(string) tools.Output { return tools.Output{Code: -1, Err: errors.New("signal: killed")} }, checks.Error}} {
		var folder string
		r, _ := runCrap(t, crapModule(t, repo.Target), func(profile string) tools.Output {
			folder = filepath.Dir(profile)
			if fi, err := os.Stat(folder); err != nil || !fi.IsDir() || !strings.HasPrefix(filepath.Base(folder), "gofloor-crap-") {
				t.Errorf("the profile's folder %s while go test runs: %v", folder, err)
			}
			return tt.reply(profile)
		})
		if _, err := os.Stat(folder); r.Outcome != tt.want || !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("outcome %s, want %s; the folder %s after the check: %v", r.Outcome, tt.want, folder, err)
		}
	}
}

func TestCrapNamesTheFailedTests(t *testing.T) {
	for _, release := range crapReleases {
		in := crapModule(t, repo.Target)
		r, _ := runCrap(t, in, replay(t, "tests", release))
		sameResult(t, release, r, checks.Result{
			Outcome: checks.OK, Note: "3 functions judged, 2 tests failed in the measuring run",
			Text: wantFailed(in, seedOf(t, in), "./a ./b", "  ./a  TestA", "  ./b  TestB/sub"),
		})
	}
}

func TestCrapNamesAPackageThatFailedWithNoFailedTest(t *testing.T) {
	for _, release := range crapReleases {
		for _, tt := range []struct {
			stream, note, pkgs string
			lines              []string
		}{
			{"exit", "3 functions judged, 1 package failed in the measuring run", "./c", []string{"  ./c"}},
			{"testandexit", "3 functions judged, 1 test and 1 package failed in the measuring run", "./a ./c", []string{"  ./a  TestA", "  ./c"}},
		} {
			in := crapModule(t, repo.Target)
			r, _ := runCrap(t, in, replay(t, tt.stream, release))
			sameResult(t, tt.stream+"-"+release, r, checks.Result{Outcome: checks.OK, Note: tt.note, Text: wantFailed(in, seedOf(t, in), tt.pkgs, tt.lines...)})
		}
	}
}

// TestCrapEscapesWhatTheStreamNames: a test name that holds ESC and a package path that holds a line
// break are written escaped in the failed-run block, and the Reproduce line starts with the cd of the
// folder the command ran in, which is one above the module's.
func TestCrapEscapesWhatTheStreamNames(t *testing.T) {
	in := crapModule(t, repo.Target)
	in.Dir = filepath.Dir(in.Module.Dir)
	stream := `{"Action":"run","Package":"example.com/crapcheck/a","Test":"TestA/x\u001b[8m"}
{"Action":"fail","Package":"example.com/crapcheck/a","Test":"TestA/x\u001b[8m"}
{"Action":"fail","Package":"example.com/crapcheck/a"}
{"Action":"fail","Package":"example.com/crapcheck/c\nResult: PASS"}
`
	profile := "mode: set\nexample.com/crapcheck/a/a.go:6.2,18.10 9 1\nexample.com/crapcheck/b/b.go:6.2,18.10 9 1\n"
	r, _ := runCrap(t, in, answer(t, profile, tools.Output{Stdout: stream, Code: 1}))
	want := wantFailed(in, seedOf(t, in), `./a ./c\nResult: PASS`, `  ./a  TestA/x\x1b[8m`, `  ./c\nResult: PASS`)
	want[len(want)-1] = strings.Replace(want[len(want)-1], "Reproduce: ", "Reproduce: cd "+filepath.Base(in.Module.Dir)+" && ", 1)
	sameResult(t, "escaped", r, checks.Result{Outcome: checks.OK, Note: "3 functions judged, 1 test and 1 package failed in the measuring run", Text: want})
}

func TestCrapAFailedBuildOnTheTargetIsAnError(t *testing.T) {
	for _, release := range crapReleases {
		r, _ := runCrap(t, crapModule(t, repo.Target), replay(t, "buildfail", release))
		sameResult(t, release, r, checks.Result{
			Outcome: checks.Error, Note: "go test -json (the measuring run) could not build a package",
			Text: []string{
				"go test could not build a package of this module in the measuring run:",
				"  # example.com/crapcheck/broken", "  broken/broken.go:5:179: undefined: missing",
			},
		})
	}
}

func TestCrapAFailedBuildOffTheTargetIsAGap(t *testing.T) {
	for _, release := range crapReleases {
		r, _ := runCrap(t, crapModule(t, darwin), replay(t, "buildfail", release))
		sameResult(t, release, r, checks.Result{
			Outcome: checks.Gap, Note: "3 functions judged, 2 not measured on this host",
			Gap: "2 functions of 5 branches or more were not measured on this host (darwin/arm64)",
			Text: []string{
				filepath.Join("a", "a.go") + ":5:6  Pick has 5 branches; not measured on this host",
				filepath.Join("b", "b.go") + ":5:6  Step has 5 branches; not measured on this host",
			},
		})
	}
}

// TestCrapATestFileThatDoesNotBuildOffTheTargetIsAGap: off the target a package whose test file
// does not build was not measured, though the other test binaries name its files at 0: its unit of
// 5 branches is in the gap and is no finding, and the other packages are judged from the profile
// (4.5; 6.1; trial 31).
func TestCrapATestFileThatDoesNotBuildOffTheTargetIsAGap(t *testing.T) {
	for _, release := range crapReleases {
		r, _ := runCrap(t, crapModuleWith(t, darwin, testFileD), replay(t, "testfile", release))
		sameResult(t, release, r, checks.Result{
			Outcome: checks.Gap, Note: "4 functions judged, 1 not measured on this host",
			Gap:  "1 function of 5 branches or more was not measured on this host (darwin/arm64)",
			Text: []string{filepath.Join("d", "d.go") + ":5:6  Hop has 5 branches; not measured on this host"},
		})
	}
}

// TestCrapATestFileThatDoesNotBuildOnTheTargetIsAnError: on the target the same package is a
// package of the module that did not build (6.1).
func TestCrapATestFileThatDoesNotBuildOnTheTargetIsAnError(t *testing.T) {
	for _, release := range crapReleases {
		r, _ := runCrap(t, crapModuleWith(t, repo.Target, testFileD), replay(t, "testfile", release))
		sameResult(t, release, r, checks.Result{
			Outcome: checks.Error, Note: "go test -json (the measuring run) could not build a package",
			Text: []string{
				"go test could not build a package of this module in the measuring run:",
				"  # example.com/crapcheck/d [example.com/crapcheck/d.test]", "  d/d_test.go:6:16: undefined: missing",
			},
		})
	}
}

// TestCrapLeavesOutOnlyThePackagesThatDidNotBuild: off the target the lines that go are those of
// the package whose build failed, matched by its whole import path: not those of a package below it
// or of one whose path it begins.
func TestCrapLeavesOutOnlyThePackagesThatDidNotBuild(t *testing.T) {
	in := crapInput(t, floortest.WriteModule(t, map[string]string{
		"go.mod": goMod(t, "example.com/w"), "p/p.go": fiveFile("p", "Five"), "p/q/q.go": fiveFile("q", "Below"), "pq/pq.go": fiveFile("pq", "Beside"),
	}), darwin)
	stream := `{"Action":"fail","Package":"example.com/w/p","FailedBuild":"example.com/w/p [example.com/w/p.test]"}` + "\n"
	profile := "mode: set\nexample.com/w/p/p.go:6.2,18.10 9 0\nexample.com/w/p/q/q.go:6.2,18.10 9 1\nexample.com/w/pq/pq.go:6.2,18.10 9 1\n"
	r, _ := runCrap(t, in, answer(t, profile, tools.Output{Stdout: stream, Code: 1}))
	sameResult(t, "only p", r, checks.Result{
		Outcome: checks.Gap, Note: "3 functions judged, 1 not measured on this host",
		Gap:  "1 function of 5 branches or more was not measured on this host (darwin/arm64)",
		Text: []string{filepath.Join("p", "p.go") + ":5:6  Five has 5 branches; not measured on this host"},
	})
}

// TestCrapErrorsWhenTheProfileCannotBeCopied: off the target, with a package that did not build, a
// profile that cannot be read gives the error of its copy, before Judge reads it.
func TestCrapErrorsWhenTheProfileCannotBeCopied(t *testing.T) {
	var cause error
	stream := `{"Action":"fail","Package":"example.com/crapcheck/a","FailedBuild":"example.com/crapcheck/a [example.com/crapcheck/a.test]"}` + "\n"
	r, _ := runCrap(t, crapModule(t, darwin), func(profile string) tools.Output {
		if err := os.Mkdir(profile, 0o755); err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(profile)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()
		_, cause = f.Read(make([]byte, 1))
		return tools.Output{Stdout: stream, Code: 1}
	})
	if cause == nil {
		t.Fatal("reading a folder gave no error")
	}
	sameResult(t, "copy", r, checks.Result{Outcome: checks.Error, Note: "the coverage or the files could not be read", Text: []string{checks.Printable(cause.Error())}})
}

func TestCrapARunThatCouldNotRunIsAnError(t *testing.T) {
	foreign := `{"ImportPath":"runtime/cgo","Action":"build-output","Output":"# runtime/cgo\n"}
{"ImportPath":"runtime/cgo","Action":"build-output","Output":"gcc: error: cannot compile\n"}
{"Action":"fail","Package":"example.com/crapcheck/a","FailedBuild":"runtime/cgo"}
`
	for _, tt := range []struct {
		out  tools.Output
		text []string
	}{
		{tools.Output{Code: -1, Err: errors.New("signal: killed")}, []string{"go test -json (the measuring run) could not start or was stopped: signal: killed"}},
		{
			tools.Output{Stdout: "{\"Action\":\"start\",\"Package\":\"example.com/crapcheck/a\"}\nnot a test event\n", Code: 1},
			[]string{"go test printed a line that is not a test event:", "  not a test event"},
		},
		{tools.Output{Stdout: foreign, Code: 1}, []string{"go test could not build runtime/cgo, which is not part of this module:", "  # runtime/cgo", "  gcc: error: cannot compile"}},
	} {
		r, _ := runCrap(t, crapModule(t, repo.Target), func(string) tools.Output { return tt.out })
		sameResult(t, tt.text[0], r, checks.Result{Outcome: checks.Error, Note: "go test -json (the measuring run) could not run", Text: tt.text})
	}
}

// TestCrapARunThatExitsWithNoEventIsAnError: the Go command cannot write the profile (trial 39).
func TestCrapARunThatExitsWithNoEventIsAnError(t *testing.T) {
	var profile string
	r, _ := runCrap(t, crapModule(t, repo.Target), func(p string) tools.Output {
		profile = p
		return tools.Output{Code: 1, Stderr: "open " + p + ": permission denied\n"}
	})
	sameResult(t, "no event", r, checks.Result{
		Outcome: checks.Error, Note: "go test -json (the measuring run) could not run",
		Text: []string{"go test -json (the measuring run) exited with 1:", "  open " + profile + ": permission denied"},
	})
}

// unmeasuredFive is the gap of cgoOnly's module, whose Five no run measures on darwin/arm64.
var unmeasuredFive = checks.Result{
	Outcome: checks.Gap, Note: "1 function judged, 1 not measured on this host",
	Gap:  "1 function of 5 branches or more was not measured on this host (darwin/arm64)",
	Text: []string{"x_linux.go:5:6  Five has 5 branches; not measured on this host"},
}

func TestCrapStartsNoRunWhenNothingCompilesWithCgoOff(t *testing.T) {
	r, _ := runCrap(t, cgoOnly(t, ""), nil) // a nil reply: a go test command fails t
	sameResult(t, "no run", r, unmeasuredFive)
}

func TestCrapReportsAnUnusedSuppressionWhenNoRunStarted(t *testing.T) {
	in := cgoOnly(t, vLines)
	r, _ := runCrap(t, in, nil)
	want := unmeasuredFive
	want.Outcome, want.Note = checks.Fail, "1 finding; 1 function judged, 1 not measured on this host"
	want.Groups = []checks.Group{{Rule: "nolintlint", Count: 1, Findings: []checks.Finding{{
		File: filepath.Join(in.Module.Dir, "x_linux.go"),
		Line: 22, Col: 11, Message: "directive `//nolint:crap // r` is unused for linter \"crap\"",
	}}}}
	sameResult(t, "unused", r, want)
}

func TestCrapReportsNoUnusedSuppressionWithNolintlintOff(t *testing.T) {
	in := cgoOnly(t, vLines)
	in.Ledger = ledger.Embedded().Without("nolintlint")
	r, _ := runCrap(t, in, nil)
	sameResult(t, "nolintlint off", r, unmeasuredFive)
}

func TestCrapOutcomes(t *testing.T) {
	files := map[string]string{"go.mod": goMod(t, "example.com/o"), "r/r.go": fiveFile("r", "Five"), "u/u.go": fiveFile("u", "Other")}
	pass := tools.Output{Stdout: `{"Action":"pass","Package":"example.com/o/r"}` + "\n"}
	const r0, r1, u1 = "example.com/o/r/r.go:6.2,18.10 9 0\n", "example.com/o/r/r.go:6.2,18.10 9 1\n", "example.com/o/u/u.go:6.2,18.10 9 1\n"
	for _, tt := range []struct {
		name, profile string
		host          repo.Platform
		want          checks.Result // a Groups set here is replaced by Five's refusal below
	}{
		{"refused", "mode: set\n" + r0 + u1, repo.Target, checks.Result{Outcome: checks.Fail, Note: "1 finding; 2 functions judged", Groups: []checks.Group{{}}}},
		{"refused and unmeasured", "mode: set\n" + r0, darwin, checks.Result{
			Outcome: checks.Fail, Note: "1 finding; 2 functions judged, 1 not measured on this host",
			Groups: []checks.Group{{}}, Gap: "1 function of 5 branches or more was not measured on this host (darwin/arm64)",
			Text: []string{filepath.Join("u", "u.go") + ":5:6  Other has 5 branches; not measured on this host"},
		}},
		{"neither", "mode: set\n" + r1 + u1, repo.Target, checks.Result{Outcome: checks.OK, Note: "2 functions judged"}},
	} {
		in := crapInput(t, floortest.WriteModule(t, files), tt.host)
		if tt.want.Groups != nil {
			tt.want.Groups = []checks.Group{{Rule: "crap", Count: 1, Findings: []checks.Finding{{
				File: filepath.Join(in.Module.Dir, "r", "r.go"),
				Line: 5, Col: 6, Message: "Five has 5 branches; tests run 0 of its 9 statements and must run at least 1",
			}}}}
		}
		r, _ := runCrap(t, in, answer(t, tt.profile, pass))
		sameResult(t, tt.name, r, tt.want)
	}
}

func TestCrapNoteInFull(t *testing.T) {
	in := crapInput(t, floortest.WriteModule(t, map[string]string{
		"go.mod": goMod(t, "example.com/n"), "r/r.go": fiveFile("r", "Five") + vLines, "u/u.go": fiveFile("u", "Other"),
		"ex/e.go":        "package ex\n\n// E is exempt.\nfunc E() {}\n",
		"g/g.go":         "// Code generated by hand. DO NOT EDIT.\n\npackage g\n\n// G is generated.\nfunc G() {}\n",
		"l/l.go":         "package l\n\n//line other.go:1\nfunc L() {}\n",
		"w/w_windows.go": "package w\n\n// W is for Windows.\nfunc W() {}\n",
	}), darwin)
	in.Policy.CrapExempt = []string{"ex"}
	stream := `{"Action":"run","Package":"example.com/n/r","Test":"TestR"}
{"Action":"fail","Package":"example.com/n/r","Test":"TestR"}
{"Action":"fail","Package":"example.com/n/r"}
{"Action":"fail","Package":"example.com/n/u"}
`
	r, _ := runCrap(t, in, answer(t, "mode: set\nexample.com/n/r/r.go:6.2,18.10 9 0\n", tools.Output{Stdout: stream, Code: 1}))
	want := "2 findings; 2 functions judged, 1 exempt, 1 in generated files, 1 in files a line directive touches, " +
		"1 outside the target's build, 1 not measured on this host, 1 test and 1 package failed in the measuring run"
	if r.Outcome != checks.Fail || r.Note != want {
		t.Fatalf("Crap = %+v; want FAIL with the note %q", r, want)
	}
}

// TestCrapErrorsOfJudgeAndPlaces: the check gives the error of Judge and of Places as each words
// it, escaped (V27).
func TestCrapErrorsOfJudgeAndPlaces(t *testing.T) {
	in := crapModule(t, repo.Target)
	var cause error
	r, _ := runCrap(t, in, func(profile string) tools.Output {
		if err := os.WriteFile(profile, []byte("mode: set\nnot a block\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		_, cause = crap.Judge(crap.Input{Module: in.Module, Files: in.Tags.Untagged(), Profile: profile, OnTarget: true})
		return tools.Output{Stdout: `{"Action":"pass","Package":"example.com/crapcheck/a"}` + "\n"}
	})
	sameResult(t, "Judge", r, checks.Result{Outcome: checks.Error, Note: "the coverage or the files could not be read", Text: []string{checks.Printable(cause.Error())}})
	in = dangling(t, "b.go")
	_, cause = suppress.Places(in.Module, "crap")
	r, _ = runCrap(t, in, nil) // no go test command: the suppressions are read first
	sameResult(t, "Places", r, checks.Result{Outcome: checks.Error, Note: "the suppressions could not be read", Text: []string{checks.Printable(cause.Error())}})
}

// TestCrapErrorsBeforeTheRun: V5's error of the seed. The seed reads a dangling _a.go, which Places, the
// tags and the host's plan do not.
func TestCrapErrorsBeforeTheRun(t *testing.T) {
	in := dangling(t, "_a.go")
	_, cause := repo.Seed(in.Module)
	r, _ := runCrap(t, in, nil)
	sameResult(t, "seed", r, checks.Result{
		Outcome: checks.Error, Note: "go test -json (the measuring run) could not run",
		Text: []string{"the shuffle seed could not be computed: " + checks.Printable(cause.Error())},
	})
}

// TestCrapErrorsWhenTheProfileFolderCannotBeMade: V5's error of the profile's folder, which
// os.MkdirTemp cannot make in a missing temporary folder. os.MkdirTemp's error names a folder
// whose last digits it chooses, so only the text's start is written out.
func TestCrapErrorsWhenTheProfileFolderCannotBeMade(t *testing.T) {
	in := crapModule(t, repo.Target)
	missing := filepath.Join(t.TempDir(), "missing")
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} { // os.TempDir's variables on Unix and on Windows
		t.Setenv(name, missing)
	}
	r, _ := runCrap(t, in, nil)
	if r.Outcome != checks.Error || r.Note != "go test -json (the measuring run) could not run" || len(r.Text) != 1 ||
		!strings.HasPrefix(r.Text[0], "the folder for the profile could not be made: ") || r.Groups != nil || r.Gap != "" {
		t.Fatalf("Crap with a missing temporary folder = %+v", r)
	}
}

func TestCrapDeclaration(t *testing.T) {
	if c := checks.Crap; c.Name != "crap" || !c.NeedsPackages || !c.NeedsDependencies || !slices.Equal(c.After, []string{"test"}) ||
		c.StopNote != "" || c.Run == nil || c.Fix != nil {
		t.Errorf("Crap = %+v", c)
	}
	if got := checks.Test.StopNote; got != "the tests failed" {
		t.Errorf("Test.StopNote = %q, want %q", got, "the tests failed")
	}
}
