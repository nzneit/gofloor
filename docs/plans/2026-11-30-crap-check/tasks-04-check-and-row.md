# Tasks 17 to 19: the check, the row, and the command's wiring

Read `README.md` first. Spec: sections 5.1 to 5.6, 6.1, 6.3, 6.4, 7.1, 7.2 and 7.4 (the check
`crap`, `checks`, `ledger`, `cmd/floor`); section 8 (gofloor passes its own `check`); section 14
(`internal/crap` A, `internal/suppress` A, `internal/settings` A, `internal/report` A). Choices
V3 to V9, V14, V16, V19, V22, V23, V29.

Task 17 builds the check with no row; task 18 turns the row on, and from its commit the own floor
of the gate is `check build lint crap`; task 19 wires the command after it.

### Task 17: The check `crap`

Spec: section 6.1 (the command, the seed, the environment, the profile's folder, no run when no
file compiles on the host with cgo off and no tags, what is read from the run and how it is
judged, a failed build on and off the target, a failed test is no failure); section 6.2, the last
paragraph (the check's composition); sections 5.1 (the note), 5.2 (the failed-run block), 5.3
(the unused suppression under the check, only with the row `nolintlint` on; reported when no run
started; not when `not run` or `error`), 5.5 (`fix` repairs nothing), 5.6 (the table of
outcomes, the gap's lines and entry); section 6.3; section 6.4, `checks` (`Test`'s `StopNote`).

**Files:**
- Create: `internal/checks/crap.go`
- Create: `internal/checks/testdata/crap/` (a module, and streams and profiles of its measuring run
  recorded under go1.26.0 and go1.27.4)
- Modify: `internal/checks/gotest.go` (`Test`'s `StopNote`; `reproduceLine`'s last parameter)
- Test: `internal/checks/crap_test.go`

**Interfaces:**
- Consumes: `crap.Judge`, `crap.Input`, `crap.Verdict`, `crap.Finding`, `crap.Counts`,
  `crap.Place` (task 15); `suppress.Places` (task 10); `TagPlan.Untagged` (task 8);
  `settings.Policy.CrapExempt` (task 11);
  `repo.PlanHost`, `repo.Seed`, `repo.Target`; `tools.Go.OnHost`; and, of package `checks`,
  `judgeRun`, `testRun`, `failures`, `byPackage`, `packageArg` and `relative` (`gotest.go`),
  `couldNotRun` and `indented` (`check.go`), `plural` (`build.go`) and `Printable`
  (`printable.go`).
- Produces: `var Crap = Check{Name: "crap", NeedsPackages: true, NeedsDependencies: true, After: []string{"test"}, Run: crapCheck}`
  The check that no function is refused by the CRAP formula at 30 or higher,
  judged on one test run of its own without the race detector and cgo
  (sections 4 to 6). A failed or not run test stops it; it repairs nothing;
  it writes one folder in the system's temporary folder, removed after (6.3).
- Produces: `var Test = Check{Name: "test", NeedsPackages: true, NeedsDependencies: true, After: []string{"compromised", "build"}, StopNote: "the tests failed", Run: test}`
  As today, and its FAIL stops crap with the note "the tests failed", which no
  check of 0.1 prints (6.4); what test does and prints does not change.
- Produces: `const measuringCommand = "go test -json (the measuring run)"`
  The measuring run's name in the result of a run that could not run (V5).
- Produces: `func crapCheck(ctx context.Context, in Input) Result`
  Starts the measuring run of 6.1, unless no file of the module compiles on
  the host with cgo off and no tags, judges the coverage it wrote, and gives
  the result by the table of 5.6: the groups crap and nolintlint, the gap, the
  note, and the failed tests' lines (V5 to V9).
- Produces: `func reproduceLine(in Input, cgo, race bool, seed int64, rest []string) string`
  As today, with rest the words after the seed's flag: test's packages, or
  crap's -coverpkg=./..., -cover and its packages (V4).

Before starting: read `gotest.go` as task 2 left it and `runTestIn` in `gotest_test.go`;
`judgeRun` and `readFailures` do not change (section 8). Every test compares the whole `Result`,
so a result holds nil, never an empty value, where it has no group, text or gap.

- [ ] **Step 1: Write the module of the recordings and the failing tests**

The module `internal/checks/testdata/crap/module/`, gofmt-clean (gofloor searches no `testdata`):
`go.mod` is `module example.com/crapcheck`, an empty line, `go 1.26.0`; `a/a.go` and `b/b.go` are
the texts `fiveFile("a", "Pick")` and `fiveFile("b", "Step")` give; `c/c.go` is the lines
`// Package c holds a function of one branch, whose test can end its test binary.`, `package c`,
an empty one, `// One returns 1.` and `func One() int { return 1 }`. Its tests stand in
`a/a_test.go` (`package a`), `b/b_test.go` (`package b`) and `c/c_test.go` (`package c`), each
importing `os` and `testing`: `TestA` fails with `t.Fatalf("Pick(10) = %d, want 6", got)` unless
`Pick(10)` is 6, then with
`t.Fatal("TestA fails, as CRAPCHECK_FAIL_A asks")` when `CRAPCHECK_FAIL_A` is not empty; `TestB`
holds one subtest, `t.Run("sub", ...)`, that does the same with `Step` and `CRAPCHECK_FAIL_B`;
`TestC` fails unless `One()` is 1, then calls `os.Exit(3)` when `CRAPCHECK_EXIT_C` is not empty.

The helpers, in `internal/checks/crap_test.go`, beside the package's `input`, `goMod`, `seedOf`,
`testCall` and `envValue`:

- `var crapReleases = []string{"go1.26.0", "go1.27.4"}`; `var darwin = repo.Platform{OS: "darwin", Arch: "arm64"}`,
  a host label (the commands still run on this host);
- `const vLines = "\n// V holds a suppression at a line with no function.\nvar V = 1 //nolint:crap // r\n"`:
  after `fiveFile`'s text, the suppression stands at line 22, column 11;
- `func fiveFile(pkg, name string) string`: the lines "// Package <pkg> holds one function of
  five branches.", "package <pkg>", "", "// <name> steps n down once for each limit it passes.",
  "func <name>(n int) int {", then for i of 1 to 4 "\tif n > <i> {", "\t\tn--" and "\t}", then
  "\treturn n" and "}": name at line 5 column 6, 5 branches, 9 statements;
- `func crapInput(t *testing.T, dir string, host repo.Platform) checks.Input`: `input` on dir and
  `floortest.Env(t)`, `Host` host, `Ledger` `ledger.Embedded()`;
  `func crapModule(t *testing.T, host repo.Platform) checks.Input`:
  `crapInput` on a copy (`os.CopyFS`) of `testdata/crap/module`, its `go.mod` `goMod(t, "example.com/crapcheck")`;
- `func cgoOnly(t *testing.T, extra string) checks.Input`: `crapInput` on `darwin` on a module
  `example.com/nc` of `x_linux.go`, `fiveFile("x", "Five")` then extra, and `x_darwin.go`,
  `package x\n\nimport "C"\n`;
- `func dangling(t *testing.T, name string) checks.Input`: `crapInput` on the target on a module
  `example.com/d` of `a.go` (`package a`) and a dangling link named name, skipping t only when the
  system refuses the link, as `TestACountThatCannotReadAFileStopsTheRun` does;
- `func replay(t *testing.T, name, release string) func(string) tools.Output`: copies
  `testdata/crap/<name>-<release>.out` to the profile's path, then answers with the `.jsonl`
  beside it, exit code 0 for `pass` and 1 for the others; and
  `func answer(t *testing.T, profile string, out tools.Output) func(string) tools.Output`, which
  writes profile there, then answers with out;
- `func runCrap(t *testing.T, in checks.Input, reply func(profile string) tools.Output) (checks.Result, []testCall)`:
  runs `checks.Crap.Run` with a fake Go command, as `runTestIn` does; the first `go test` command
  gets reply's answer for the path after its `-coverprofile=`; a second, any other command, or
  any `go test` command when reply is nil fails t;
- `func sameResult(t *testing.T, label string, got, want checks.Result)`: fails t, naming label,
  unless `reflect.DeepEqual(got, want)`; and `wantFailed`, first below, then the tests:

```go
// wantFailed is the Fixed texts' failed-run block for in's module run with seed: the first line,
// lines, the Seed line, and the Reproduce line for pkgs, the packages as that line writes them.
func wantFailed(in checks.Input, seed int64, pkgs string, lines ...string) []string {
	return append(append([]string{"Failed in the measuring run (crap judged the coverage that was written):"}, lines...),
		fmt.Sprintf("Seed: %d", seed),
		fmt.Sprintf("Reproduce: env GOTOOLCHAIN=%s CGO_ENABLED=0 go test -shuffle=%d -coverpkg=./... -cover %s", in.Go.Toolchain, seed, pkgs))
}
func TestCrapUsesTheSeedOfTest(t *testing.T) {
	in := crapModule(t, repo.Target)
	r, calls := runCrap(t, in, replay(t, "pass", "go1.27.4"))
	profile, _ := strings.CutPrefix(calls[0].argv[5], "-coverprofile=")
	want := []string{"go", "test", "-json", fmt.Sprintf("-shuffle=%d", seedOf(t, in)), "-coverpkg=./...", "-coverprofile=" + profile, "./..."}
	if !slices.Equal(calls[0].argv, want) || !filepath.IsAbs(profile) || filepath.Base(profile) != "cover.out" {
		t.Errorf("argv = %q; want %q, with an absolute path named cover.out", calls[0].argv, want)
	}
	for name, value := range map[string]string{"CGO_ENABLED": "0", "GOOS": runtime.GOOS, "GOARCH": runtime.GOARCH, "GOAMD64": "v1", "GOARM64": "v8.0"} {
		if got := envValue(calls[0].env, name); got != value {
			t.Errorf("%s=%q in the environment; want %q", name, got, value)
		}
	}
	sameResult(t, "pass", r, checks.Result{Outcome: checks.OK, Note: "3 functions judged"})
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
		sameResult(t, release, r, checks.Result{Outcome: checks.OK, Note: "3 functions judged, 2 tests failed in the measuring run",
			Text: wantFailed(in, seedOf(t, in), "./a ./b", "  ./a  TestA", "  ./b  TestB/sub")})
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
		sameResult(t, release, r, checks.Result{Outcome: checks.Error, Note: "go test -json (the measuring run) could not build a package",
			Text: []string{"go test could not build a package of this module in the measuring run:",
				"  # example.com/crapcheck/broken", "  broken/broken.go:5:179: undefined: missing"}})
	}
}
func TestCrapAFailedBuildOffTheTargetIsAGap(t *testing.T) {
	for _, release := range crapReleases {
		r, _ := runCrap(t, crapModule(t, darwin), replay(t, "buildfail", release))
		sameResult(t, release, r, checks.Result{Outcome: checks.Gap, Note: "3 functions judged, 2 not measured on this host",
			Gap: "2 functions of 5 branches or more were not measured on this host (darwin/arm64)",
			Text: []string{filepath.Join("a", "a.go") + ":5:6  Pick has 5 branches; not measured on this host",
				filepath.Join("b", "b.go") + ":5:6  Step has 5 branches; not measured on this host"}})
	}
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
		{tools.Output{Stdout: "{\"Action\":\"start\",\"Package\":\"example.com/crapcheck/a\"}\nnot a test event\n", Code: 1},
			[]string{"go test printed a line that is not a test event:", "  not a test event"}},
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
	sameResult(t, "no event", r, checks.Result{Outcome: checks.Error, Note: "go test -json (the measuring run) could not run",
		Text: []string{"go test -json (the measuring run) exited with 1:", "  open " + profile + ": permission denied"}})
}
// unmeasuredFive is the gap of cgoOnly's module, whose Five no run measures on darwin/arm64.
var unmeasuredFive = checks.Result{Outcome: checks.Gap, Note: "1 function judged, 1 not measured on this host",
	Gap: "1 function of 5 branches or more was not measured on this host (darwin/arm64)",
	Text: []string{"x_linux.go:5:6  Five has 5 branches; not measured on this host"}}
func TestCrapStartsNoRunWhenNothingCompilesWithCgoOff(t *testing.T) {
	r, _ := runCrap(t, cgoOnly(t, ""), nil) // a nil reply: a go test command fails t
	sameResult(t, "no run", r, unmeasuredFive)
}
func TestCrapReportsAnUnusedSuppressionWhenNoRunStarted(t *testing.T) {
	in := cgoOnly(t, vLines)
	r, _ := runCrap(t, in, nil)
	want := unmeasuredFive
	want.Outcome, want.Note = checks.Fail, "1 finding; 1 function judged, 1 not measured on this host"
	want.Groups = []checks.Group{{Rule: "nolintlint", Count: 1, Findings: []checks.Finding{{File: filepath.Join(in.Module.Dir, "x_linux.go"),
		Line: 22, Col: 11, Message: "directive `//nolint:crap // r` is unused for linter \"crap\""}}}}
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
		{"refused and unmeasured", "mode: set\n" + r0, darwin, checks.Result{Outcome: checks.Fail, Note: "1 finding; 2 functions judged, 1 not measured on this host",
			Groups: []checks.Group{{}}, Gap: "1 function of 5 branches or more was not measured on this host (darwin/arm64)",
			Text: []string{filepath.Join("u", "u.go") + ":5:6  Other has 5 branches; not measured on this host"}}},
		{"neither", "mode: set\n" + r1 + u1, repo.Target, checks.Result{Outcome: checks.OK, Note: "2 functions judged"}},
	} {
		in := crapInput(t, floortest.WriteModule(t, files), tt.host)
		if tt.want.Groups != nil {
			tt.want.Groups = []checks.Group{{Rule: "crap", Count: 1, Findings: []checks.Finding{{File: filepath.Join(in.Module.Dir, "r", "r.go"),
				Line: 5, Col: 6, Message: "Five has 5 branches; tests run 0 of its 9 statements and must run at least 1"}}}}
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
// TestCrapErrorsOfJudgeAndPlaces: each cause comes from the operation, in its own task's words (V27).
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
// TestCrapErrorsBeforeTheRun: V5's two errors. The seed reads a dangling _a.go, which Places, the
// tags and the host's plan do not. os.MkdirTemp's error names a folder whose last digits it
// chooses, so only the text's start is written out.
func TestCrapErrorsBeforeTheRun(t *testing.T) {
	in := dangling(t, "_a.go")
	_, cause := repo.Seed(in.Module)
	r, _ := runCrap(t, in, nil)
	sameResult(t, "seed", r, checks.Result{Outcome: checks.Error, Note: "go test -json (the measuring run) could not run",
		Text: []string{"the shuffle seed could not be computed: " + checks.Printable(cause.Error())}})
	in = crapModule(t, repo.Target)
	missing := filepath.Join(t.TempDir(), "missing")
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} { // os.TempDir's variables on Unix and on Windows
		t.Setenv(name, missing)
	}
	r, _ = runCrap(t, in, nil)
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
```

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/checks -run TestCrap`
Expected: FAIL, the test binary does not build: `undefined: checks.Crap`.

- [ ] **Step 3: Record the streams and profiles of `internal/checks/testdata/crap/`**

Once, on this machine, with `<repo>` the worktree's root and `<scratch>` a folder outside it:
`cp -R <repo>/internal/checks/testdata/crap/module <scratch>/crapcheck`; then, in
`<scratch>/crapcheck`, for each release `<r>` of `go1.26.0` and `go1.27.4` and each row in order:

```
env GOTOOLCHAIN=<r> GOPROXY=off GOWORK=off CGO_ENABLED=0 <variables> go test -json -shuffle=1 -coverpkg=./... -coverprofile=<repo>/internal/checks/testdata/crap/<name>-<r>.out ./... > <repo>/internal/checks/testdata/crap/<name>-<r>.jsonl
```

| `<name>` | `<variables>` |
| --- | --- |
| `pass` | none |
| `tests` | `CRAPCHECK_FAIL_A=1 CRAPCHECK_FAIL_B=1` |
| `exit` | `CRAPCHECK_EXIT_C=1` |
| `testandexit` | `CRAPCHECK_FAIL_A=1 CRAPCHECK_EXIT_C=1` |
| `buildfail` | none, after writing, in the copy only, `<scratch>/crapcheck/broken/broken.go` |

Its lines: `// Package broken does not compile: it calls a function that no file declares.`,
`package broken`, an empty one, `// Broken returns what missing returns.`,
`func Broken() int { return missing() }`. Expected, as this writer's trial of `tests`, `exit` and
`buildfail` gave under both releases: nothing on standard error; each `.out` begins `mode: set`,
and `buildfail`'s holds that line alone; each stream names `a`, `b` and `c` in that order by
`Package`, but `buildfail`'s names `a`, `b`, `broken` and `c`; `buildfail`'s build output is
`# example.com/crapcheck/broken` and `broken/broken.go:5:179: undefined: missing`, the column as
coverage rewrites line 5, its counter named from the import path alone (`cmd/go`'s
`work/exec.go`). Twenty files; remove the copy.

- [ ] **Step 4: Give `Test` its `StopNote`, and `reproduceLine` its last parameter, in `internal/checks/gotest.go`**

`var Test = Check{Name: "test", NeedsPackages: true, NeedsDependencies: true, After: []string{"compromised", "build"}, StopNote: "the tests failed", Run: test}`
and `func reproduceLine(in Input, cgo, race bool, seed int64, rest []string) string`. Keep today's
comment on each, and change only these: add to `Test`'s the sentence "StopNote is what a check that
lists test prints when test fails (6.4)."; in `reproduceLine`'s format line write `<rest>` for
`<pkgs>`, and say that rest is the words after the seed's flag (V4). The body joins `rest`, and
`test`'s call is unchanged.

- [ ] **Step 5: Write `measuringCommand`, `Crap` and `crapCheck` in `internal/checks/crap.go`**

`const measuringCommand = "go test -json (the measuring run)"`,
`var Crap = Check{Name: "crap", NeedsPackages: true, NeedsDependencies: true, After: []string{"test"}, Run: crapCheck}`
and `func crapCheck(ctx context.Context, in Input) Result`, each with its interface comment from
the Interfaces block. Its steps, in this order, which the tests fix; each error before the run
returns at once as `Error` with its note and one line of `Text`, the cause through `Printable`; the
run's own errors are those of `judgeRun` and V5:

1. `suppress.Places(in.Module, "crap")`; note `the suppressions could not be read`.
2. Only when `repo.PlanHost(in.Module, in.Go.Toolchain, in.Host, false, false).Packages` is not 0:
   `repo.Seed`, then V6's folder, made absolute, its deferred `os.RemoveAll` in `crapCheck`
   itself so that `<folder>/cover.out` stays until `Judge` has read it; each error noted
   `measuringCommand + " could not run"` with V5's sentence. Then
   `in.Go.OnHost(ctx, false, "test", "-json", "-shuffle=<seed>", "-coverpkg=./...", "-coverprofile=<profile>", "./...")`
   judged by `judgeRun(measuringCommand, false, false, out, in.Module.GoMod.Module, in.Host == repo.Target)`,
   whose `failed` result is returned as it is. On the target a reading with a `builds` entry
   gives V5's error, its `Text` V5's line and then `indented(run.f.lines)`.
3. `crap.Judge(crap.Input{Module: in.Module, Files: in.Tags.Untagged(), Profile: <"" with no run>, OnTarget: in.Host == repo.Target, Exempt: in.Policy.CrapExempt, Nolint: <the places>})`;
   note `the coverage or the files could not be read`.
4. `crapResult` of step 6, with the reading (the zero `failures` with no run; off the target a
   failed build stays in `builds`, which nothing reads) and the seed.

- [ ] **Step 6: Write the result's parts in `internal/checks/crap.go`**

Unexported, each at most 20 branches (V1), with a comment that says what it gives:

- `func crapResult(in Input, v crap.Verdict, f failures, seed int64) Result`: the group `crap` of
  `v.Findings`, each copied field for field into a `Finding`; then, only when
  `in.Ledger.Row("nolintlint")` finds the row, the group `nolintlint` of `v.Unused`, each place's
  `File`, `Line`, `Col` and the Fixed texts' unused message with `Printable(p.Text)`. `Fail` with
  a group, else `Gap` with `v.Unmeasured`, else `OK`; `Gap` is V8's entry whenever `v.Unmeasured`
  is not empty; `Text` is V8's lines, then `failedRun`; `Note` is `crapNote`, counting both groups.
- `func crapNote(v crap.Verdict, findings, tests, packages int) string`: the Fixed texts' note, in
  its order, with V9's separators and singulars; tests are `f.tests.leaves()`, packages
  `len(f.packages)`, which holds no failed build.
- `func failedRun(in Input, f failures, seed int64) []string`: nil when nothing failed; else the
  Fixed texts' block, V7's lines in the order of `f.group`: for each package `p`,
  `"  " + Printable(packageArg(<module>, p) + "  " + name)` for each name of
  `leafNames(f.tests[p])`, or `"  " + Printable(packageArg(<module>, p))` when `f.packages[p]`
  (two spaces before each, as the Fixed texts' block has them); then `Seed: <seed>` and
  `reproduceLine(in, false, false, seed, append([]string{"-coverpkg=./...", "-cover"}, <those packages>...))`.
- `func unmeasured(in Input, fs []crap.Finding) (lines []string, entry string)`: for each,
  `Printable(fmt.Sprintf("%s:%d:%d  %s", relative(in.Dir, f.File), f.Line, f.Col, f.Message))`,
  and V8's entry with `in.Host`; nil and "" for none.
- `func leafNames(names map[string]bool) []string`: the names no other extends with `/`, sorted.

- [ ] **Step 7: Run the tests to see them pass**

Run: `go test ./internal/checks`, then
`env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./internal/checks`.
Expected: `ok  	github.com/nzneit/gofloor/internal/checks` from both; with `-run TestCrap -v`,
seventeen tests `PASS`.

- [ ] **Step 8: Run the gate**

Global Constraints, "The gate": forms 1 to 4 (`gofmt` reads step 1's module too); form 5 on
`internal/checks/crap.go` and `gotest.go`, printing `readFailures` (29) alone; V1's coverage check
for `crapCheck` and each function of step 6; form 6 in its first form.

- [ ] **Step 9: Commit**

Message file: `Add the check crap, which judges one test run of its own, before its ledger row`, a
blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| `crap.go` the measuring run could not start, was stopped, printed a line that is not an event, could not build a package outside the module, or exited with no failure to explain it | expose | `error`, exit code 2: no coverage to judge (6.1; 5.6) | `TestCrapARunThatCouldNotRunIsAnError`, `TestCrapARunThatExitsWithNoEventIsAnError` |
| `crap.go` on the target, a package of the module did not build in the measuring run | expose | the floor's build passed on the same files, so gofloor misread them (6.1) | `TestCrapAFailedBuildOnTheTargetIsAnError` |
| `crap.go` off the target, a package did not build | aggregate | its units join the gap of 4.5 | `TestCrapAFailedBuildOffTheTargetIsAGap` |
| `crap.go` the seed or the profile's folder cannot be had; `Judge` or `Places` returns an error | expose | `error` with V5's text or section 14's notes | `TestCrapErrorsBeforeTheRun`, `TestCrapErrorsOfJudgeAndPlaces` |
| `crap.go` a test or a package failed in the measuring run | mask | named in the note and the text, never a finding (4.6; 5.2) | `TestCrapNamesTheFailedTests` |
| `crap.go` no file compiles on the host with cgo off and no tags | define-out | no run starts, and `Judge` gets an empty profile (6.1) | `TestCrapStartsNoRunWhenNothingCompilesWithCgoOff` |
| `crap.go` the profile's folder cannot be removed | mask | ignored, as `Fetch` ignores it (V6); no test provokes a failed removal | `TestCrapRemovesTheProfilesFolder` |
| `crap.go` an unused suppression while the row `nolintlint` is off | mask | not reported, as no suppression is judged then (5.3) | `TestCrapReportsNoUnusedSuppressionWithNolintlintOff` |

Handlers callers must write: 0
```

```
git add internal/checks/crap.go internal/checks/crap_test.go internal/checks/gotest.go internal/checks/testdata/crap
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 18: The row, its fixture and seven checks

Spec: section 7.1 (the row, after `test`; a candidate row); section 7.2 (the fixture and the
three proofs; a passing fixture reads `crap ok`; proof 2 of the row `test` needs no change, trial
45); section 5.1 (`crap` is the seventh line); section 5.5 (`check crap` runs `compromised`,
`build` and `test`); section 6.4, `ledger` and the tests that hold six checks; section 7.4,
`checks`, `ledger`, `cmd/floor`; section 8 (gofloor passes its own `check`). Choices V3, V16,
V19, V22, V23.

**Files:**
- Create: `testdata/fixtures/crap/go.mod`, `testdata/fixtures/crap/branchy/branchy.go`,
  `testdata/fixtures/crap/branchy/branchy_test.go`
- Modify: `internal/checks/registry.go`, `internal/ledger/ledger.json`, `internal/ledger/ledger.go`
  (the comments of `RepoEvidence` and `ReadSample`), `internal/ledger/document.go`,
  `docs/ledger.md` (written again by its test with `-update`)
- Test: `internal/checks/registry_test.go`, `internal/ledger/ledger_test.go`,
  `internal/ledger/document_test.go`, `cmd/floor/proofs_test.go`, `cmd/floor/run_test.go`,
  `cmd/floor/init_test.go`, `cmd/floor/pin_test.go`, `cmd/floor/live_test.go`,
  `cmd/floor/compromised_test.go`

**Interfaces:**
- Consumes: `checks.Crap` (task 17); the runner's rule (task 9); the name `crap` in `suppress`
  (task 10); the object `crap` (task 11).
- Produces: `func All() []Check`
  tidy, compromised, build, lint, vulnerabilities, test and crap: the order
  of section 5, crap after test (6.4).
- Produces: `type RepoEvidence struct { Name string; Commit string; Toolchain string; Findings *Measurement; Time *Measurement; Read *ReadSample }`
  Unchanged in its fields; Findings and Read are set for a lint row, Time for
  a row of another check, and all three for the row crap (7.1); a cell that
  does not apply is nil.
- Produces: `func (l *Ledger) Document() []byte`
  As today, but a check's table has the findings columns when one of its rows
  holds findings, the read-sample columns when one holds a read sample, and
  the time columns when one holds a time, in that order (V16).
- Produces: `func lineOf(out, check string) string`
  The summary line of check in out, the output of a run of one module, without
  its newline; empty when out has none.

Before starting: `Crap` and its row enter together, since `TestEveryCheckHasItsRow` refuses a
check of `All` with no row (V3). `crap` is `not run` where `test` failed, and no fixture of the
existing rows has a function of more than 3 branches (gocyclo `-top 5` on `testdata/fixtures`,
run again by this writer), so every other test of `cmd/floor` passes as it is. The off-target
branch of `TestTheReproduceLineCannotForgeTheResultLine` cannot run here: leave it and name it in
the task's report (README, "Not tried").

- [ ] **Step 1: Write the failing tests**

`TestRegistry`: `All`, and the table's row with no names, give the seven names in order;
`Enabled(l.Without("build"))` gives them without `"build"`. In the snippet below, the `if` is one
more check of that kind, `Enabled(l.Without("crap"))` without `"crap"`, and goes after it; the two
rows after it go in the table:

```go
	if got := names(checks.Enabled(l.Without("crap"))); !slices.Equal(got, []string{"tidy", "compromised", "build", "lint", "vulnerabilities", "test"}) {
		t.Fatalf("Enabled without crap = %v", got)
	}
		{checks.Enabled(l), []string{"crap"}, []string{"compromised", "build", "test", "crap"}, ""},
		{checks.Enabled(l.Without("crap")), []string{"crap"}, nil, `check "crap" is switched off in this ledger`},
```

`ledger_test.go`: `TestEmbeddedParses`' list ends `"vulnerabilities", "test", "crap",`;
`TestEveryRowNamesAKnownTool`'s `fixed` gains `"crap": "gofloor"`; `TestEveryRowHasEvidence`'s test
of a repository's cells becomes a `switch r.Check`, today's two branches its `case "lint":` and
`default:`, with between them:

```go
			case "crap":
				if re.Findings == nil || re.Read == nil || re.Time == nil || !measured(re.Findings) || !measuredRead(re.Read) || !measured(re.Time) {
					t.Errorf("row %q: the row crap's cells are %+v", r.Rule, re)
				}
```

`internal/ledger/document_test.go`:

```go
// TestTheDocumentColumnsFollowTheCells: a table has the findings, read-sample and time columns of
// the cells its rows hold, in that order; a row's cell of a column it lacks is "-" (V16).
func TestTheDocumentColumnsFollowTheCells(t *testing.T) {
	n := func(v int) *int { return &v }
	at := func(repos ...RepoEvidence) *Evidence { return &Evidence{Date: "2026-11-30", Repos: repos} }
	doc := string((&Ledger{Rows: []Row{
		{Rule: "l", Check: "lint", Tool: "golangci-lint", DefectClass: "c", Reason: "r.", Fix: "f",
			Evidence: at(RepoEvidence{Name: "rollproof", Findings: &Measurement{Number: n(1)}, Read: &ReadSample{Read: n(1), WouldFix: n(1)}})},
		{Rule: "o", Check: "test", Tool: "go", DefectClass: "c", Reason: "r.", Evidence: at(RepoEvidence{Name: "rollproof", Time: &Measurement{Number: n(5)}})},
		{Rule: "c", Check: "crap", Tool: "gofloor", DefectClass: "c", Reason: "r.", Fix: "f", Evidence: at(
			RepoEvidence{Name: "rollproof", Findings: &Measurement{Number: n(3)}, Read: &ReadSample{Read: n(3), WouldFix: n(2)}, Time: &Measurement{Number: n(900)}},
			RepoEvidence{Name: "github/gh-actions-lock", Findings: &Measurement{NotMeasured: "not measured: x"}, Read: &ReadSample{NotMeasured: "not measured: x"}, Time: &Measurement{Number: n(80)}})},
	}}).Document())
	sep := func(cols int) string { return "|" + strings.Repeat(" --- |", cols) + "\n" }
	const head, findings, read, time = "| Rule | Tool | Defect class | Why | Fix | ", "Findings on rollproof | Findings on github/gh-actions-lock | ",
		"Read sample on rollproof | Read sample on github/gh-actions-lock | ", "Time on rollproof (ms) | Time on github/gh-actions-lock (ms) | "
	for _, want := range []string{
		"## lint\n\n" + head + findings + read + "Date |\n" + sep(10) + "| l | golangci-lint | c | r. | f | 1 | - | 1/1 | - | 2026-11-30 |\n",
		"## test\n\n" + head + time + "Date |\n" + sep(8) + "| o | go | c | r. | - | 5 | - | 2026-11-30 |\n",
		"## crap\n\n" + head + findings + read + time + "Date |\n" + sep(12) +
			"| c | gofloor | c | r. | f | 3 | not measured: x | 3/2 | not measured: x | 900 | 80 | 2026-11-30 |\n",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("the document lacks\n%s\nin:\n%s", want, doc)
		}
	}
}
```

`cmd/floor/proofs_test.go`, `TestRowProofs`: proof 2 gains, after its loop over the other rows:

```go
			if line := lineOf(out, row.Check); line != "" && !l.Without(row.Rule).HasCheck(row.Check) {
				t.Errorf("proof 2, with the row switched off: the summary holds %q, a line of a check with no row; output:\n%s", line, out)
			}
```

`cmd/floor/compromised_test.go`, `TestTheCompromisedFixtureFailsCompromisedAlone` gains:

```go
	if o, note := outcome(t, out, "crap"); o != "not run" || note != "a compromised dependency" {
		t.Errorf("crap: %s, %q; want not run, %q", o, note, "a compromised dependency")
	}
```

`TestCheckOnTheCleanModule` (`cmd/floor/run_test.go`) adds `"\ncrap              ok"` to its list
(proof 3). The rest gain `crap` in the same words:

| Test (file) | Today | After |
| --- | --- | --- |
| `TestCommandLinesGofloorDoesNotAccept` (`run_test.go`), `TestInitTakesNoArgument` (`init_test.go`), `TestTheModuleCanBePinned` (`pin_test.go`) | `Valid checks: tidy, compromised, build, lint, vulnerabilities, test\n` | `Valid checks: tidy, compromised, build, lint, vulnerabilities, test, crap\n` |
| `TestALineOfManyTagsIsAnError`, `TestRefusals`, `TestAToolchainThatCannotBeHad` (`proofs_test.go`), `TestAGoLineBelow117WithTheSetting` (`compromised_test.go`) | `Result: ERROR (tidy, compromised, build, lint, vulnerabilities, test)` | `Result: ERROR (tidy, compromised, build, lint, vulnerabilities, test, crap)` |
| `TestALineOfManyTagsIsAnError`, `TestRefusals`: the names of the error lines | `"tidy", "compromised", "build", "lint", "vulnerabilities", "test"` | the same, then `"crap"` |
| `TestLiveTheTyposquatIsReported` (`live_test.go`, tag `live`): the absent lines | `"tidy", "build", "lint", "vulnerabilities", "test"` | the same, then `"crap"` |

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/checks ./internal/ledger`, then `go vet ./cmd/floor`.
Expected: `TestRegistry` fails with `All = [tidy compromised build lint vulnerabilities test]`,
`TestEmbeddedParses` with `rules = [...]`, `TestTheDocumentColumnsFollowTheCells` with
`the document lacks`; `go vet` stops with `undefined: lineOf`.

- [ ] **Step 3: Write the fixture `testdata/fixtures/crap/`**

`go.mod` is `module example.com/crap`, an empty line, `go 1.26.0`. `branchy/branchy.go` is the text
below, an empty line, `// Tested steps n down once for each limit it passes; its test runs it.`
and `Tested`, the lines of `Untested` with its name changed:

```go
// Package branchy holds two functions of six branches: a test runs one of them.
package branchy

// Untested steps n down once for each limit it passes; no test runs it.
func Untested(n int) int {
	if n > 1 {
		n--
	}
	if n > 2 {
		n--
	}
	if n > 3 {
		n--
	}
	if n > 4 {
		n--
	}
	if n > 5 {
		n--
	}
	return n
}
```

`branchy/branchy_test.go` is `package branchy`, an empty line, `import "testing"`, an empty line,
and `TestTested`, whose one statement is
`if got := Tested(10); got != 5 { t.Fatalf("Tested(10) = %d, want 5", got) }`, gofmt-formatted.

- [ ] **Step 4: Add the row `crap` to `internal/ledger/ledger.json`**

After the row `test`, in the file's form, with `<day>` the day of this task's commit, `YYYY-MM-DD`:

```json
    {
      "rule": "crap",
      "check": "crap",
      "tool": "gofloor",
      "defect_class": "a function has many branches and tests run too few of its statements, or it has 30 branches or more",
      "reason": "branchy code that tests do not run, or that is too large to test whole, breaks unseen at the next change.",
      "fix": "add tests that run more of the function's statements, or split it; from 30 branches only a split clears it",
      "fixture": "testdata/fixtures/crap",
      "expect": [
        "crap (1): ",
        "branchy.go:5:6  Untested has 6 branches; tests run 0 of its 11 statements and must run at least 2"
      ],
      "evidence": {
        "date": "<day>",
        "repos": [
          {
            "name": "rollproof",
            "commit": "f4fdd61",
            "toolchain": "toolchain go1.27.3",
            "findings": {"not_measured": "not measured: the evidence of this row is not taken yet"},
            "read_sample": {"not_measured": "not measured: the evidence of this row is not taken yet"},
            "time": {"not_measured": "not measured: the evidence of this row is not taken yet"}
          },
          {
            "name": "github/gh-actions-lock",
            "commit": "90ae563599cf303ff91eb5b46277ff04f5d2b4fc",
            "toolchain": "toolchain go1.27.3",
            "findings": {"not_measured": "not measured: the evidence of this row is not taken yet"},
            "read_sample": {"not_measured": "not measured: the evidence of this row is not taken yet"},
            "time": {"not_measured": "not measured: the evidence of this row is not taken yet"}
          }
        ]
      }
    }
```

- [ ] **Step 5: Seven checks, the comments of the evidence, and `lineOf`**

`func All() []Check` returns `[]Check{Tidy, Compromised, Build, Lint, Vulnerabilities, Test, Crap}`,
with its interface comment from the Interfaces block. `RepoEvidence`'s comment keeps its first
clause (`Name as U18 says, the commit measured, the toolchain line written beside it;`) and goes
on with the Interfaces block's text from `Findings and Read are set`; `ReadSample`'s reads
"ReadSample is how many of a row's first ten findings were read, and how many of them the row's
fix would repair or, for the row crap, name a function where tests or a split are the right
answer (7.1; V22); or the sentence (9.2)." `func lineOf(out, check string) string`, beside
`ranAndPassed` in `cmd/floor/proofs_test.go`, with its interface comment from the Interfaces
block: the first line of out that begins with `fmt.Sprintf("%-18s", check)`.

- [ ] **Step 6: The columns from the cells, in `internal/ledger/document.go`**

`func (l *Ledger) Document() []byte`, its comment gaining the Interfaces block's sentence; no check
is named: `type cells struct{ findings, read, time bool }`, the kinds a check's rows hold;
`func cellsOf(rows []Row) cells`; `func table(rows []Row) []string`;
`func columns(c cells) []string`, the five texts, two columns for each kind present, named as
today, and `Date`; `func rowCells(r Row, c cells) []string`, `-` where the row holds none. Run
`go test ./internal/ledger -run TestTheDocumentMatchesTheLedger -update`; `git diff docs/ledger.md`
adds lines only: the section `## crap`, its table of twelve columns, at the end.

- [ ] **Step 7: Run the tests to see them pass**

Run: `go test ./internal/checks ./internal/ledger ./cmd/floor`, then
`go vet -tags live ./cmd/floor`.
Expected: `ok` for the three packages (`TestRowProofs/crap` among them); `go vet` prints nothing.

- [ ] **Step 8: Run the gate**

Global Constraints, "The gate": forms 1 to 4; form 5 on `registry.go`, `ledger.go` and
`document.go`, which prints nothing; no coverage check, since `crap` judges from here; form 6 in
its second form, run for the first time, whose `crap` line reads `ok`; give its wall time in the
report (README, "Not tried"). A function of gofloor's that `crap` refuses is a finding of the task
that wrote or split it: add here, in its package, a test that runs enough of it (step 9 adds its
file too), run the gate again, and name both in the report; never suppress or exempt (section
8). If no test can clear it (30 branches or more, or statements no test can run), stop and tell
the maintainer.

- [ ] **Step 9: Commit**

Message file: `Add the ledger row crap with its fixture, so that gofloor runs seven checks`, a
blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| `ledger.json` the row `crap`: a refused function fails `check` with exit code 1 | expose | the adopter adds tests or splits the function (7.1) | `TestRowProofs/crap` |
| `document.go` the columns of a table, chosen by the check's name | represent | the cells a check's rows hold decide them, and no check is named | `TestTheDocumentColumnsFollowTheCells` |

Handlers callers must write: 0
```

```
git add testdata/fixtures/crap internal/checks/registry.go internal/checks/registry_test.go internal/ledger/ledger.json internal/ledger/ledger.go internal/ledger/document.go internal/ledger/ledger_test.go internal/ledger/document_test.go docs/ledger.md cmd/floor/proofs_test.go cmd/floor/run_test.go cmd/floor/init_test.go cmd/floor/pin_test.go cmd/floor/live_test.go cmd/floor/compromised_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

The commit takes these files and each test file step 8 added.

### Task 19: The entry check, the count and the listing in the command

Spec: section 5.4 (the check of the entries on every run of `check` and of `fix`, before the
checks, also with the row off; the count before the checks, from the files alone, over all
modules; a file that cannot be read stops the run with exit code 2; the listing whatever checks
are named; no listing with the row off); section 6.2, the last sentence; section 6.4, `cmd/floor`;
section 6.3 (where gofloor writes); section 7.4, `cmd/floor`. Choices V13, V14, V17.

**Files:**
- Modify: `cmd/floor/run.go`, `cmd/floor/main.go` (the package comment's list of writes)
- Test: `cmd/floor/run_test.go`

**Interfaces:**
- Consumes: `settings.CheckExempt`, `Policy.CrapExempt`, `Policy.Reasons` (task 11);
  `report.Exemption`, `report.Input.Exempt` (task 12); `crap.Exempt` (task 16); `run`, `runCheck`,
  `nestedFloorJSON` (task 7); `ledger.Ledger.HasCheck`.
- Produces: `func run(ctx context.Context, inv invocation) int`
  As task 7 left it, and, once a nested floor.json is refused, for check and
  fix alike and whatever the ledger holds: each entry of crap.exempt checked
  against the Go files the search found; a refused entry stops the run with
  exit code 2 and its message (5.4; V15).
- Produces: `func runCheck(ctx context.Context, inv invocation, header report.Header, r *repo.Repo, policy settings.Policy, selected []checks.Check) int`
  As task 7 left it, and while the ledger holds the row crap: the exempt units
  counted before the suppressions (V14), a file that cannot be read stopping
  the run with exit code 2, and the listing passed to report.
- Produces: `func foundFiles(r *repo.Repo) []string`
  The slash path, from the root module's folder, of every Go file the Go
  command may build in every module of r (BuildFiles), for CheckExempt.
- Produces: `func exemptListing(r *repo.Repo, policy settings.Policy) ([]report.Exemption, error)`
  One entry for each folder of policy.CrapExempt, in order, with crap.Exempt's
  counts summed over every module of r and the reason of the object crap; nil
  with no folder. The error is crap.Exempt's.

Before starting: `fix` runs the entry check alone, `check` the count and the listing too (V14);
`report` escapes the folder and the reason (task 12), so `exemptListing` passes them as they are.

- [ ] **Step 1: Write the failing tests**

In `cmd/floor/run_test.go`, which gains the import `github.com/nzneit/gofloor/internal/crap`, for
`crap.Exempt` below:

```go
// exemptReason is the reason in exemptModule's floor.json; toolsFiles is a folder tools of two functions.
const exemptReason = "Programs run by hand."
var toolsFiles = map[string]string{"tools/gen.go": "// Package tools holds programs run by hand.\npackage tools\n\n// A is one step.\nfunc A() {}\n\n// B is another.\nfunc B() {}\n"}
// exemptModule writes the module example.com/r of r.go and files (slash path to content), with a
// floor.json whose object crap exempts entries, a JSON list's items, for exemptReason.
func exemptModule(t *testing.T, entries string, files map[string]string) string {
	t.Helper()
	all := map[string]string{
		"go.mod": "module example.com/r\n\n" + floortest.GoLines(t, "1.26.0"), "r.go": "// Package r is the root package.\npackage r\n",
		"floor.json": `{"crap": {"exempt": [` + entries + `], "reason": "` + exemptReason + `"}}`,
	}
	maps.Copy(all, files)
	return floortest.WriteModule(t, all)
}
// refusedEntry: with the ledger l, an entry with no Go file below it stops check and fix after the
// header, before any check, with exit code 2 and V15's message.
func refusedEntry(t *testing.T, l *ledger.Ledger) {
	t.Helper()
	want := "floor v0.0.0-test · profile standard · " + floortest.Toolchain(t) + " · target linux/amd64\n\n" +
		"Result: ERROR (floor.json: crap.exempt entry \"proofs\" names no folder that holds a Go file that is not a test file)\n"
	for _, command := range []string{"check", "fix"} {
		if code, out := runFloor(t, exemptModule(t, `"proofs"`, nil), l, floortest.Env(t), command); code != 2 || out != want {
			t.Errorf("%s: code %d, output\n%s\nwant\n%s", command, code, out, want)
		}
	}
}
func TestTheEntryCheckOnCheckAndFix(t *testing.T)   { refusedEntry(t, ledger.Embedded()) }
func TestTheEntryCheckWithTheRowOff(t *testing.T) { refusedEntry(t, ledger.Embedded().Without("crap")) }
func TestTheListingOnEveryRun(t *testing.T) {
	code, out := runFloor(t, exemptModule(t, `"tools"`, toolsFiles), ledger.Embedded(), floortest.Env(t), "check", "tidy")
	want := "\n\nNot verified, allowed by floor.json\n  crap: 2 functions in tools are exempt\n    Reason: " + exemptReason + "\n" +
		"    Left unchecked: whether tests run the branches of those functions.\n\nSuppressions in this repo: 0\nResult: PASS\n"
	if code != 0 || !strings.HasSuffix(out, want) {
		t.Fatalf("code %d, output:\n%s\nwant it to end %q", code, out, want)
	}
}
func TestTheExemptCountOverSeveralModules(t *testing.T) {
	code, out := runFloor(t, exemptModule(t, `"tools"`, map[string]string{
		"tools/a.go":       "// Package tools holds one step.\npackage tools\n\n// A is one step.\nfunc A() {}\n",
		"tools/sub/go.mod": "module example.com/r/tools/sub\n\n" + floortest.GoLines(t, "1.26.0"),
		"tools/sub/s.go":   "// Package sub holds two steps.\npackage sub\n\n// S is one step.\nfunc S() {}\n\n// T is another.\nfunc T() {}\n",
	}), ledger.Embedded(), floortest.Env(t), "check", "tidy")
	if code != 0 || !strings.Contains(out, "\n  crap: 3 functions in tools are exempt\n") || strings.Count(out, " are exempt\n") != 1 {
		t.Fatalf("code %d; want 0 and one entry of 3 functions, output:\n%s", code, out)
	}
}
func TestAnExemptCountThatCannotReadAFileStopsTheRun(t *testing.T) {
	dir := exemptModule(t, `"tools"`, toolsFiles)
	if err := os.Symlink("missing.go", filepath.Join(dir, "tools", "b.go")); err != nil {
		t.Skipf("this system refuses a symbolic link: %v", err)
	}
	r, err := repo.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	_, cause := crap.Exempt(r.Modules[0], []string{"tools"})
	// The count of suppressions reads the link too; its cause here would mean the other order (V14).
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check")
	if want := "\n\nResult: ERROR (exempt functions could not be counted: " + checks.Printable(cause.Error()) + ")\n"; code != 2 || !strings.HasSuffix(out, want) {
		t.Fatalf("code %d, output:\n%s\nwant it to end %q", code, out, want)
	}
}
func TestNoListingWithTheRowOff(t *testing.T) {
	code, out := runFloor(t, exemptModule(t, `"tools"`, toolsFiles), ledger.Embedded().Without("crap"), floortest.Env(t), "check", "tidy")
	if code != 0 || strings.Contains(out, "Not verified, allowed by floor.json") || lastLine(out) != "Result: PASS" {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}
```

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./cmd/floor -run 'TestTheEntryCheck|TestTheListingOnEveryRun|TestTheExemptCountOverSeveralModules|TestAnExemptCountThatCannotReadAFileStopsTheRun|TestNoListingWithTheRowOff'`
Expected: FAIL: the entry checks run the floor; no `Not verified, allowed by floor.json` prints;
the unreadable file ends `Result: ERROR (suppressions could not be counted: ...)`.
`TestNoListingWithTheRowOff` passes already, since nothing lists yet.

- [ ] **Step 3: Write `foundFiles` and `exemptListing` in `cmd/floor/run.go`**

`func foundFiles(r *repo.Repo) []string` and
`func exemptListing(r *repo.Repo, policy settings.Policy) ([]report.Exemption, error)`, each with
its interface comment from the Interfaces block. `foundFiles`: `path.Join(m.Path, p)` for each
module `m` and each `p` of `m.BuildFiles()`, in order. `exemptListing`: nil, nil with no folder;
else `crap.Exempt(m, policy.CrapExempt)` for each module, summed by folder, and for each folder in
order `report.Exemption{Folder: folder, Functions: <the sum>, Reason: policy.Reasons["crap"]}`.

- [ ] **Step 4: Add the entry check to `run`, and the count and the listing to `runCheck`**

`func run(ctx context.Context, inv invocation) int` and
`func runCheck(ctx context.Context, inv invocation, header report.Header, r *repo.Repo, policy settings.Policy, selected []checks.Check) int`,
each with its interface comment from the Interfaces block. In `run`, after `nestedFloorJSON`'s
stop, `settings.CheckExempt(policy, foundFiles(r))`, whose error stops the run with
`report.WriteError(inv.stdout, header, checks.Printable(err.Error()))`. In `runCheck`, before the
count of suppressions and when `inv.ledger.HasCheck("crap")`, `exemptListing(r, policy)`, whose
error stops the run with the cause
`"exempt functions could not be counted: "+checks.Printable(err.Error())`; its entries go to
`report.Write` as `Exempt`. `main.go`'s package comment and `run`'s comment gain, after "a
temporary folder for each module's fetch, removed after it;", the clause "a temporary folder for
each measuring run of crap, holding its profile, removed when the check returns;" (section 6.3).

- [ ] **Step 5: Run the tests to see them pass**

Run: the command of step 2, then `go test ./cmd/floor`.
Expected: `ok  	github.com/nzneit/gofloor/cmd/floor` from both.

- [ ] **Step 6: Run the gate**

Global Constraints, "The gate": forms 1 to 4; form 5 on `cmd/floor/run.go` and `main.go`, which
prints nothing; form 6 in its second form, whose `crap` line reads `ok` with `foundFiles` and
`exemptListing` judged (gofloor's `floor.json` has no object `crap`, so it lists nothing); a
refusal of `crap` is handled as task 18's step 8 says.

- [ ] **Step 7: Commit**

Message file:
`Check the entries of crap.exempt on every run, and list the exempt functions on check`, a blank
line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| `run.go` an entry of `crap.exempt` that `settings.CheckExempt` refuses | expose | the owner removes or corrects the entry; exit code 2 on `check` and on `fix` (5.4) | `TestTheEntryCheckOnCheckAndFix` |
| `run.go` a file below an exempt folder that `crap.Exempt` cannot read | expose | a count that left a file out would be wrong; exit code 2 before the checks (5.4; V14) | `TestAnExemptCountThatCannotReadAFileStopsTheRun` |
| `run.go` the ledger has no row `crap` | define-out | the listing lists the exemptions of a row the ledger holds, so it counts and lists nothing (5.4) | `TestNoListingWithTheRowOff` |

Handlers callers must write: 0
```

```
git add cmd/floor/run.go cmd/floor/main.go cmd/floor/run_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```
