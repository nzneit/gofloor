# Tasks 18 and 19: the command `fix`

Read `README.md` first. Spec: 4.2, the bullet of `fix`; 4.4; 5, rule 9; 7, rules 2 and 11; 8, the
table's `checks` row and "Where gofloor writes"; 10, the four commands. Trial H4 whole. Rulings
G40 to G42; decisions W24 and W25.

### Task 18: `Check.Fix`, the runner's pass, the output of `fix`, and `tidy`'s fix

**Files:**
- Modify: `internal/checks/check.go` (`Check.Fix`), `internal/checks/tidy.go` (`tidyFix`),
  `tidy_test.go`
- Modify: `internal/runner/runner.go` (`Fix`), `runner_test.go`
- Modify: `internal/report/report.go` (`WriteFix`, `WriteUsage`), `report_test.go`
- Modify: `cmd/floor/run.go` (the command `fix`), `run_test.go`; create `cmd/floor/fix_test.go`

**Interfaces:**
- Consumes: plan 1's `runner.Input`, `runner.Results`, the runner's preparation of a module,
  `report.writeParts`, `skipped`, `summaryLine`, `headerLine`.
- Produces: `type Check struct { Name string; NeedsPackages, NeedsDependencies bool; After []string; StopNote string; Run func(ctx context.Context, in Input) Result; Fix func(ctx context.Context, in Input) Result }`
  As plan 1 has it, and Fix: what the command fix runs for this check, nil
  when the check repairs nothing (C14). It returns OK, with a note of what it
  changed, or Error, with the cause in Text; it writes in the module's folder.
- Produces: `func Fix(ctx context.Context, in Input) Results`
  (`internal/runner`) Runs the Fix of each check of in.Checks that has one,
  module by module, in order, once each module's toolchain is chosen and probed
  as Run does them; a module refused, unprobed or whose go.mod cannot be read
  gets error for each such check, the cause in the first. A check's Fix runs in
  a module with no packages too: neither fix loads a package. It fetches nothing.
- Produces: `func WriteFix(w io.Writer, in Input) int`
  (`internal/report`) Writes the output of fix (W25): the header, a line for
  each check and module as the summary has them, each check's Text under its
  section, the skipped folders, and the Result line. Returns 0 when every fix
  ran, else 2.
- Produces: `func WriteUsage(w io.Writer, usage bool, valid []string, cause string) int`
  As plan 1 has it; the usage is now two lines, one for check and one for fix.

`tidy`'s `Fix` is `tidyFix`. First it takes `os.Lstat` of `go.mod`, and of `go.sum` when it exists;
when one is not a regular file, `go mod tidy` is not run and the result is `OK` with the note
`<name> left as it is (not a regular file)`, naming the first of the two (H9, item 1: `go mod tidy`
writes through a `go.mod` that is a symbolic link to a file outside the module; J33). Else it reads
`go.mod` and `go.sum` of `in.Module.Dir` (an absent `go.sum` is empty), runs
`in.Go.Plain(ctx, "mod", "tidy")`, and on exit code 0 compares the two files with what they held;
any other exit code is `couldNotRun("go mod tidy", out)`. A successful run's standard error, which
may hold `go:` lines (H4, section 8), is not shown (J15). The notes are under "Fixed texts", "fix".

`run` accepts `fix` with no argument; `fix` and any word after it is
`report.WriteUsage(w, true, valid, fmt.Sprintf("fix takes no argument: %q", word))`. `fix` takes
every step `check` takes before its checks, in the same order and with the same stops (the root
module, the settings, a `floor.json` in a nested module), but the count of suppressions, which is
`check`'s (G22). Then `runner.Fix(ctx, runner.Input{Repo: r, Checks: checks.Enabled(l), Shared: <as
for check>, Supported: l.SupportedGoReleases})` and `report.WriteFix(w, report.Input{Header: header,
Run: results, Skipped: r.Skipped, Dir: inv.dir, Ledger: l})`.

- [ ] **Step 1: Write the failing tests**

`internal/checks/tidy_test.go`:

```go
func TestTidyFix(t *testing.T) {
	tests := []struct {
		name          string
		writeMod      bool
		writeSum      bool
		code          int
		outcome       checks.Outcome
		note, textTop string
	}{
		{"nothing to change", false, false, 0, checks.OK, "nothing to change", ""},
		{"go.mod", true, false, 0, checks.OK, "changed go.mod", ""},
		{"go.sum", false, true, 0, checks.OK, "changed go.sum", ""},
		{"both", true, true, 0, checks.OK, "changed go.mod and go.sum", ""},
		{"a failure", false, false, 1, checks.Error, "go mod tidy could not run", "go mod tidy exited with 1:"},
	}
	for _, tt := range tests {
		dir := floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/m\n\ngo 1.26.0\n"})
		var argv []string
		g := tools.Go{Dir: dir, Toolchain: "go1.27.3", Exec: func(_ context.Context, _ string, _ []string, a []string) tools.Output {
			argv = a
			if tt.writeMod {
				_ = os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/m\n\ngo 1.26.0\n\nrequire example.com/x v1.0.0\n"), 0o644)
			}
			if tt.writeSum {
				_ = os.WriteFile(filepath.Join(dir, "go.sum"), []byte("example.com/x v1.0.0/go.mod h1:x=\n"), 0o644)
			}
			return tools.Output{Code: tt.code, Stderr: "go: downloading example.com/x v1.0.0\n"}
		}}
		res := checks.Tidy.Fix(context.Background(), checks.Input{Module: &repo.Module{Path: ".", Dir: dir}, Go: g})
		if !slices.Equal(argv, []string{"go", "mod", "tidy"}) || res.Outcome != tt.outcome || res.Note != tt.note ||
			(tt.textTop == "") != (len(res.Text) == 0) || (tt.textTop != "" && res.Text[0] != tt.textTop) {
			t.Errorf("%s: ran %q, %+v", tt.name, argv, res)
		}
	}
	// A go.mod that is a symbolic link is left as it is: go mod tidy would write through it (H9,
	// item 1).
	dir := floortest.WriteModule(t, map[string]string{"real.mod": "module example.com/m\n\ngo 1.26.0\n"})
	if err := os.Symlink("real.mod", filepath.Join(dir, "go.mod")); err != nil {
		t.Skipf("this system refuses a symbolic link: %v", err)
	}
	g := tools.Go{Dir: dir, Toolchain: "go1.27.3", Exec: func(context.Context, string, []string, []string) tools.Output {
		t.Fatal("go mod tidy ran on a go.mod that is a symbolic link")
		return tools.Output{}
	}}
	res := checks.Tidy.Fix(context.Background(), checks.Input{Module: &repo.Module{Path: ".", Dir: dir}, Go: g})
	if res.Outcome != checks.OK || res.Note != "go.mod left as it is (not a regular file)" || len(res.Text) != 0 {
		t.Fatalf("a go.mod that is a symbolic link: %+v", res)
	}
}
```

`internal/runner/runner_test.go`, with the fakes it has (`goCmd`):

```go
// TestFixRunsEachFixInOrder: only checks with a Fix run, in order, in each module; a refused module
// gives error for each, with the cause in the first; nothing is fetched (G41).
func TestFixRunsEachFixInOrder(t *testing.T) {
	var log []string
	var ran []string
	fixer := func(name string) checks.Check {
		return checks.Check{Name: name, NeedsPackages: true, Run: func(context.Context, checks.Input) checks.Result { t.Fatal("Run called by Fix"); return checks.Result{} },
			Fix: func(_ context.Context, in checks.Input) checks.Result { ran = append(ran, name+" "+in.Module.Path); return checks.Result{Note: "done"} }}
	}
	plain := checks.Check{Name: "build", Run: func(context.Context, checks.Input) checks.Result { return checks.Result{} }}
	r := &repo.Repo{Modules: []*repo.Module{
		{Path: ".", Dir: "/r", GoMod: repo.GoMod{Module: "example.com/r", Go: "1.27.3"}},
		{Path: "old", Dir: "/r/old", GoMod: repo.GoMod{Module: "example.com/old", Go: "1.25.0"}},
	}}
	res := runner.Fix(context.Background(), runner.Input{Repo: r, Checks: []checks.Check{fixer("tidy"), plain, fixer("lint")},
		Shared: checks.Shared{Exec: goCmd(&log, "")}, Supported: []string{"1.26", "1.27"}})
	if !slices.Equal(ran, []string{"tidy .", "lint ."}) {
		t.Errorf("ran %q", ran)
	}
	if len(res.Modules) != 2 || len(res.Modules[0].Checks) != 2 || res.Modules[0].Checks[1].Name != "lint" ||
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
```

`goCmd` is plan 1's fake of `runner_test.go`, which answers the probe for the toolchain it is given;
it logs `fetch <toolchain>` for every `go mod` call and `probe <toolchain>` for every other, so a
line that begins `fetch ` is a fetch. The module `.` has no Go file, so it has no packages
(`DiscoverTags` gives no set), and its fixers declare `NeedsPackages`: both fixes still run there
(J37; 4.2 and 5, rule 7).

`internal/report/report_test.go`:

```go
func TestWriteFix(t *testing.T) {
	s := time.Second / 10
	run := one([]string{"tidy", "lint"}, []checks.Result{{Note: "changed go.mod"},
		{Note: "formatted 1 file", Text: []string{"golangci-lint fmt left these warnings:", "  level=warning msg=\"(gofumpt) formatting file b.go: 6:3: expected '}', found 'EOF'\""}}},
		[]time.Duration{4 * s, 6 * s})
	var b strings.Builder
	code := WriteFix(&b, Input{Header: Header{"v0.1.0", "standard", "go1.27.3"}, Run: run, Ledger: ledger.Embedded()})
	want := "floor v0.1.0 · profile standard · go1.27.3 · target linux/amd64\n\n" +
		"tidy              ok      0.4 s   changed go.mod\n" +
		"lint              ok      0.6 s   formatted 1 file\n\n" +
		"lint\n  golangci-lint fmt left these warnings:\n    level=warning msg=\"(gofumpt) formatting file b.go: 6:3: expected '}', found 'EOF'\"\n\n" +
		"Result: DONE\n"
	if code != 0 || b.String() != want {
		t.Fatalf("code %d, output:\n%s\nwant:\n%s", code, b.String(), want)
	}
	run = one([]string{"tidy", "lint"}, []checks.Result{{Outcome: checks.Error, Note: "go mod tidy could not run", Text: []string{"go mod tidy exited with 1:"}}, {Note: "nothing to format"}},
		[]time.Duration{0, 0})
	b.Reset()
	if code := WriteFix(&b, Input{Run: run, Ledger: ledger.Embedded()}); code != 2 || !strings.HasSuffix(b.String(), "\n\nResult: ERROR (tidy)\n") {
		t.Fatalf("code %d, output:\n%s", code, b.String())
	}
}
```

`TestWriteErrorAndUsage` and `TestStopsAndUsageAreEscaped` expect the usage
`"Usage: go tool floor check [check ...]\n       go tool floor fix\n"`; the first case's cause there is
any unknown command, `unknown command "fx"`.

`cmd/floor/run_test.go`: in `TestCommandLinesGofloorDoesNotAccept`, `usage` is the two lines, the
case `{"fix"}` becomes `{[]string{"fx"}, usage + valid + "Result: ERROR (unknown command \"fx\")\n"}`,
and a case `{[]string{"fix", "now"}, usage + valid + "Result: ERROR (fix takes no argument: \"now\")\n"}`
is added. `TestAnArgumentCannotForgeTheResultLine` gains `{"fix", "x\nResult: PASS"}`.

`cmd/floor/fix_test.go`:

```go
// TestFixTidiesAModule: fix drops the requirement the fixture's code does not need, with no network
// (H4, section 8, case C2), and check tidy then passes.
func TestFixTidiesAModule(t *testing.T) {
	dir := floortest.Fixture(t, "tidy")
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "fix")
	if code != 0 || !strings.Contains(out, "\ntidy              ok ") || !strings.Contains(out, "   changed go.mod") || lastLine(out) != "Result: DONE" {
		t.Fatalf("fix: code %d, output:\n%s", code, out)
	}
	if code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "tidy"); code != 0 {
		t.Fatalf("check tidy after fix: code %d, output:\n%s", code, out)
	}
}

// TestFixInARefusedModule: a module gofloor refuses gets error, exit code 2 (4.2; G41).
func TestFixInARefusedModule(t *testing.T) {
	dir := floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/r\n\ngo 1.25.0\n", "main.go": "package main\n\nfunc main() {}\n"})
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "fix")
	if code != 2 || !strings.Contains(out, "\ntidy              error   0.0 s   Go release not supported\n") || !strings.HasPrefix(lastLine(out), "Result: ERROR (tidy") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}
```

Until Task 19, `lint` has no `Fix`, so `fix` runs `tidy`'s alone.

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/checks/ ./internal/runner/ ./internal/report/ ./cmd/floor/`
Expected: FAIL: `checks.Tidy.Fix undefined`, `undefined: runner.Fix`.

- [ ] **Step 3: Implement**, with the interface comments from the Interfaces block and the texts of
  "Fixed texts", "fix"

`runner.Fix` and `Run` share the preparation of each module (toolchain choice, refusal, probe) in
one unexported function; `Run` alone fetches. `runner.Fix` does not apply `NeedsPackages`: a check's
Fix runs in a module with no packages too, since neither fix loads a package (J37). `Tidy` gains
`Fix: tidyFix`. `WriteFix` reuses `summary`, `section`, `skipped` and `writeParts`, so every line is
escaped as `check`'s are (7, rule 11). The `Result:` line names each check with an `error` once, in
check order.

- [ ] **Step 4: Run the whole suite in its three forms**

Expected: `ok` for every package in each form; `gofmt -l cmd internal` prints nothing; `go vet ./...`
is clean.

- [ ] **Step 5: Commit**

Message file: `Add the command fix, which runs each check's own repair; tidy's is go mod tidy`, a
blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| An argument after fix | aggregate | the usage and exit code 2, as any command line gofloor does not accept (G41) | `TestCommandLinesGofloorDoesNotAccept` |
| go mod tidy exits other than 0 | aggregate | error with what it printed; exit code 2 (4.2) | `TestTidyFix` |
| A module refused or unprobed | aggregate | error for each fix, as for check | `TestFixRunsEachFixInOrder`, `TestFixInARefusedModule` |
| go.mod or go.sum cannot be read for the comparison | aggregate | error with the system's error, through Printable | - |
| go.mod or go.sum is not a regular file | define-out | go mod tidy is not run; OK with a note that names the file (H9, item 1; J33) | `TestTidyFix` |
| An absent go.sum | define-out | it is empty for the comparison, so a go.sum that tidy writes is a change | `TestTidyFix` |

Handlers callers must write: 0
```

```
git add internal/checks/check.go internal/checks/tidy.go internal/checks/tidy_test.go internal/runner internal/report cmd/floor
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 19: `lint`'s fix: formatting

**Files:**
- Create: `internal/checks/lintfix.go` (`lintFix`), `lintfix_test.go` (package `checks_test`)
- Modify: `internal/checks/lint.go` (`Lint.Fix`)
- Modify: `cmd/floor/fix_test.go`

**Interfaces:**
- Consumes: Tasks 9, 10, 18; Task 7's `suppress.Scan` (`Generated`); Task 2's
  `Module.BuildFiles`.
- Produces: `var Lint = Check{Name: "lint", NeedsPackages: true, NeedsDependencies: true, After: []string{"build"}, Run: lint, Fix: lintFix}`
  Task 10's Lint, and Fix: golangci-lint fmt on the module's own files, named
  one by one: formatting only, no lint rule's own fix (G40, W24). A file that
  is generated or not a regular file is left as it is, and counted.

`lintFix` does, in order:

1. The tool, `in.Tools.Err`, the configuration and the scan, as `lint` does, with the same texts.
2. The files are `in.Module.BuildFiles()` without `Generated` and without each file whose
   `os.Lstat` mode is not regular (a symbolic link, which `fmt` writes through; H4, section 7). The
   files left out are counted. Each file is read before.
3. The files go to `in.Tools.Run(ctx, in.Go, tool, "fmt", "--config", <path>, <files>...)`, each
   written `.` + the host's separator + its path with the host's separators, so that a name that
   begins with `-` is not a flag; in as many calls as keep the total length of each call's file
   arguments, with one byte for each separator between them, at or under 30000 bytes (J14). With no
   file, no call.
4. Exit code 0 is done; its standard error (a file with a syntax error is a warning there; H4,
   section 1) goes to `Text` after the line `golangci-lint fmt left these warnings:`, each line with
   two spaces before it, through `GoCommandText`. Any other exit code is `error`:
   `couldNotRun("golangci-lint fmt", out)`, the line that names the tool's folder after it (G7), and
   the remaining calls are not made.
5. Each file is read after; the note counts those whose bytes changed (H4, section 1: `fmt` keeps a
   file's mode and writes CRLF as LF).

- [ ] **Step 1: Write the failing tests**

`internal/checks/lintfix_test.go`, with Task 10's `lintRows`, `placeFile` and `exeSuffix`:

```go
// fixCase runs Lint.Fix on a module of files, golangci-lint answering every call with reply after
// change(args) has edited the files as fmt would; it returns the result and the argument lists.
func fixCase(t *testing.T, files map[string]string, change func(dir string, args []string), reply tools.Output) (checks.Result, [][]string, string)

func TestFixFormatsTheModulesOwnFiles(t *testing.T) {
	files := map[string]string{
		"a.go":       "package p\nvar x=1\n",
		"sub/b.go":   "package p\n",
		"gen.go":     "// Code generated by x. DO NOT EDIT.\n\npackage p\n",
		"_old/o.go":  "package p\n",
		"-x.go":      "package p\n",
	}
	res, calls, _ := fixCase(t, files, func(dir string, args []string) {
		_ = os.WriteFile(filepath.Join(dir, "a.go"), []byte("package p\n\nvar x = 1\n"), 0o644)
	}, tools.Output{})
	sep := string(filepath.Separator)
	if len(calls) != 1 || !slices.Equal(calls[0][:2], []string{"fmt", "--config"}) ||
		!slices.Equal(calls[0][3:], []string{"." + sep + "-x.go", "." + sep + "a.go", "." + sep + filepath.Join("sub", "b.go")}) {
		t.Fatalf("calls %q", calls)
	}
	if res.Outcome != checks.OK || res.Note != "formatted 1 file; 1 file left as it is (generated, or not a regular file)" || len(res.Text) != 0 {
		t.Fatalf("%+v", res)
	}
}

func TestFixSplitsALongCommandLine(t *testing.T) {
	files := map[string]string{}
	long := strings.Repeat("n", 200)
	for i := range 400 {
		files[fmt.Sprintf("%s%03d.go", long, i)] = "package p\n"
	}
	_, calls, _ := fixCase(t, files, func(string, []string) {}, tools.Output{})
	total := 0
	for _, c := range calls {
		size := len(c[3:]) - 1
		for _, f := range c[3:] {
			size += len(f)
		}
		if size > 30000 {
			t.Errorf("a call of %d bytes of files", size)
		}
		total += len(c) - 3
	}
	if len(calls) < 3 || total != 400 {
		t.Fatalf("%d calls, %d files", len(calls), total)
	}
}

func TestFixShowsTheWarningsAndStopsOnAFailure(t *testing.T) {
	warn := "level=warning msg=\"(gofumpt) formatting file b.go: 6:3: expected '}', found 'EOF'\"\n"
	res, _, _ := fixCase(t, map[string]string{"b.go": "package p\nfunc F() {\n"}, func(string, []string) {}, tools.Output{Stderr: warn})
	if res.Outcome != checks.OK || res.Note != "nothing to format" ||
		!slices.Equal(res.Text, []string{"golangci-lint fmt left these warnings:", "  " + strings.TrimSuffix(warn, "\n")}) {
		t.Fatalf("%+v", res)
	}
	res, _, folder := fixCase(t, map[string]string{"ro.go": "package p\n"}, func(string, []string) {},
		tools.Output{Code: 3, Stderr: "Error: failed to process files: open ro.go: permission denied\n"})
	last := "The tool is in " + checks.Printable(folder) + "; removing that folder makes the next run build it again."
	if res.Outcome != checks.Error || res.Note != "golangci-lint fmt could not run" || res.Text[0] != "golangci-lint fmt exited with 3:" || res.Text[len(res.Text)-1] != last {
		t.Fatalf("%+v", res)
	}
}
```

`cmd/floor/fix_test.go`:

```go
// TestFixFormatsAModule: fix writes the gofumpt fixture's mode as 0o644, and check lint then passes.
func TestFixFormatsAModule(t *testing.T) {
	dir := floortest.Fixture(t, "gofumpt")
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "fix")
	if code != 0 || !strings.Contains(out, "\nlint              ok ") || !strings.Contains(out, "   formatted 1 file\n") || lastLine(out) != "Result: DONE" {
		t.Fatalf("fix: code %d, output:\n%s", code, out)
	}
	b, err := os.ReadFile(filepath.Join(dir, "write.go"))
	if err != nil || !strings.Contains(string(b), "0o644") {
		t.Fatalf("write.go after fix: %s, %v", b, err)
	}
	if code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "lint"); code != 0 {
		t.Fatalf("check lint after fix: code %d, output:\n%s", code, out)
	}
}

// TestFixLeavesASymbolicLink is Review Focus 5: fmt writes through a link (H4, section 7), so a link
// among the module's .go files is not handed to it, and the file it names stays as it was.
func TestFixLeavesASymbolicLink(t *testing.T) {
	dir := floortest.Fixture(t, "gofumpt")
	victim := filepath.Join(t.TempDir(), "victim.go")
	body := "package write\nvar   v = 1\n"
	if err := os.WriteFile(victim, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(victim, filepath.Join(dir, "link.go")); err != nil {
		t.Skipf("this system refuses a symbolic link: %v", err)
	}
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "fix")
	b, err := os.ReadFile(victim)
	if code != 0 || err != nil || string(b) != body || !strings.Contains(out, "   formatted 1 file; 1 file left as it is (generated, or not a regular file)\n") {
		t.Fatalf("code %d, the file the link names: %q, %v; output:\n%s", code, b, err, out)
	}
}
```

The tool's side of `TestFixFormatsAModule` was tried under both toolchains (H8, point 8):
`golangci-lint fmt --config <the assembled configuration> ./write.go` in the `gofumpt` fixture
exits with 0 and prints nothing, `0644` becomes `0o644`, the file's mode 644 stays, and `lint` is
then clean.

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/checks/ ./cmd/floor/`
Expected: FAIL: `checks.Lint.Fix` is nil.

- [ ] **Step 3: Implement**, with the interface comment from the Interfaces block and the rules
  above

- [ ] **Step 4: Run the whole suite in its three forms**

Expected: as in Task 18.

- [ ] **Step 5: Commit**

Message file: `Format the module's own files in fix, and apply no lint rule's own fix`, a blank line,
then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| A generated file, a symbolic link | define-out | not handed to fmt, and counted in the note (G41; H4, section 7) | `TestFixFormatsTheModulesOwnFiles`, `TestFixLeavesASymbolicLink` |
| fmt exits 0 with warnings | expose | shown as what it left; the run is done (G41) | `TestFixShowsTheWarningsAndStopsOnAFailure` |
| fmt exits other than 0 | aggregate | error, the tool's folder named, exit code 2 (G7, G41) | `TestFixShowsTheWarningsAndStopsOnAFailure` |
| A command line too long for one call | define-out | several calls of at most 30000 bytes of files (J14) | `TestFixSplitsALongCommandLine` |
| A file that cannot be read before or after | aggregate | error with the system's error, through Printable | - |

Handlers callers must write: 0
```

```
git add internal/checks/lintfix.go internal/checks/lintfix_test.go internal/checks/lint.go cmd/floor/fix_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```
