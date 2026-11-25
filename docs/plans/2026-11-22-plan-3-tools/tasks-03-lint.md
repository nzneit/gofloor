# Tasks 9 to 11: the lint configuration, the check `lint`, and its first rows

Read `README.md` first. Spec: 4.4; 5, rules 2, 3, 8 to 10; 7, rules 1, 4 to 6 and 11; 8, mechanic
3; 9.1 to 9.3; 9.5; 14, point 7. Trials: H2 whole; H3, sections 2, 3 and 7; H7a, sections 0 and
1.1; H7b, "gofumpt" and "nolintlint". Rulings G6, G7, G9, G11 to G15, G18, G19, G21, G52.

### Task 9: The lint configuration

**Files:**
- Create: `internal/checks/lintconfig.go` (`LintConfig`, `writeLintConfig`)
- Test: `internal/checks/lintconfig_test.go` (package `checks`)

**Interfaces:**
- Consumes: Task 1's `ledger.Row.Formatter`, `Row.Settings`.
- Produces: `func LintConfig(l *ledger.Ledger) []byte`
  The golangci-lint configuration that l's lint rows give, as JSON (8,
  mechanic 3; G12): those rules alone, every finding shown, one JSON document
  on standard output with absolute paths, and generated files left out by
  linters and formatters alike. Equal rows give equal bytes.
- Produces: `func writeLintConfig(cacheDir string, config []byte) (string, error)`
  Writes config into gofloor's cache folder cacheDir and gives the file's
  path. The same bytes give the same path, and no reader sees a partial file.
  A cacheDir that is not absolute is an error, and nothing is written.

The configuration's content, key by key, in this order (G12; each key's reason in H2, items 1, 3,
5 and 10, and H3, section 6):

| Key | Value |
| --- | --- |
| `version` | `"2"` |
| `run` | `relative-path-mode` `"wd"`, `tests` `true`, `allow-parallel-runners` `true` |
| `output` | `formats` `{"json": {"path": "stdout"}}`, `show-stats` `false`, `path-mode` `"abs"` |
| `linters` | `default` `"none"`; `enable`: the `Rule` of each row whose `Check` is `lint` and that is not a formatter, in row order; `settings`: each such row's `Settings` under its `Rule`, left out when no row has settings; `exclusions` `{"generated": "strict"}` |
| `formatters` | `enable`: the formatter rows' rules, in row order, left out when there is none (tried, H8, point 1: a configuration with no `formatters.enable` passes `config verify` and runs no formatter); `exclusions` `{"generated": "strict"}` |
| `issues` | `max-issues-per-linter` `0`, `max-same-issues` `0`, `uniq-by-line` `false` |

`LintConfig` encodes Go structs whose fields are in that order, with `encoding/json`, compact; the
settings are a `map[string]json.RawMessage`, which the encoder writes in name order.
`writeLintConfig`'s rules: a `cacheDir` that is not absolute is an error, and nothing is written
(J34). The folder `<cacheDir>/lint` is made with mode 0700. The file is
`<cacheDir>/lint/config-<hex of the SHA-256 of config>.json`; its temporary file is made by
`os.CreateTemp(<folder>, "config-*.tmp")`, renamed to the file, and removed when the rename fails. A
rename that fails while the file exists is no error: the file holds the same bytes. The error says
what could not be written. Temporary files that a killed run left are not removed (J13).

- [ ] **Step 1: Write the failing tests** in `internal/checks/lintconfig_test.go`

```go
// standIn is a ledger with lint rows of every kind, and rows of other checks around them.
func standIn() *ledger.Ledger {
	return &ledger.Ledger{Rows: []ledger.Row{
		{Rule: "tidy", Check: "tidy", Tool: "go"},
		{Rule: "errcheck", Check: "lint", Tool: "golangci-lint", Settings: json.RawMessage(`{"exclude-functions":["fmt.Fprint(os.Stdout)"]}`)},
		{Rule: "gofumpt", Check: "lint", Tool: "golangci-lint", Formatter: true},
		{Rule: "exhaustive", Check: "lint", Tool: "golangci-lint", Settings: json.RawMessage(`{"default-signifies-exhaustive":true}`)},
		{Rule: "goimports", Check: "lint", Tool: "golangci-lint", Formatter: true},
		{Rule: "nolintlint", Check: "lint", Tool: "golangci-lint"},
		{Rule: "test", Check: "test", Tool: "go"},
	}}
}

// decoded gives JSON text decoded into plain Go values, for a comparison that ignores layout.
func decoded(t *testing.T, text []byte) any {
	t.Helper()
	var v any
	if err := json.Unmarshal(text, &v); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, text)
	}
	return v
}

func TestTheLintConfiguration(t *testing.T) {
	want := `{"version":"2",
	  "run":{"relative-path-mode":"wd","tests":true,"allow-parallel-runners":true},
	  "output":{"formats":{"json":{"path":"stdout"}},"show-stats":false,"path-mode":"abs"},
	  "linters":{"default":"none","enable":["errcheck","exhaustive","nolintlint"],
	    "settings":{"errcheck":{"exclude-functions":["fmt.Fprint(os.Stdout)"]},"exhaustive":{"default-signifies-exhaustive":true}},
	    "exclusions":{"generated":"strict"}},
	  "formatters":{"enable":["gofumpt","goimports"],"exclusions":{"generated":"strict"}},
	  "issues":{"max-issues-per-linter":0,"max-same-issues":0,"uniq-by-line":false}}`
	if got := LintConfig(standIn()); !reflect.DeepEqual(decoded(t, got), decoded(t, []byte(want))) {
		t.Fatalf("LintConfig =\n%s\nwant\n%s", got, want)
	}
	if !bytes.Equal(LintConfig(standIn()), LintConfig(standIn())) || bytes.Equal(LintConfig(standIn()), LintConfig(standIn().Without("gofumpt"))) {
		t.Error("the bytes do not follow the rows alone")
	}
}

func TestWriteLintConfig(t *testing.T) {
	cache := t.TempDir()
	config := LintConfig(standIn())
	sum := sha256.Sum256(config)
	want := filepath.Join(cache, "lint", "config-"+hex.EncodeToString(sum[:])+".json")
	for range 2 {
		path, err := writeLintConfig(cache, config)
		if err != nil || path != want {
			t.Fatalf("path %s, err %v; want %s", path, err, want)
		}
	}
	if b, err := os.ReadFile(want); err != nil || !bytes.Equal(b, config) {
		t.Fatalf("the file holds %q, %v", b, err)
	}
	other, err := writeLintConfig(cache, LintConfig(standIn().Without("errcheck")))
	if err != nil || other == want {
		t.Fatalf("another configuration: %s, %v", other, err)
	}
	if entries, _ := os.ReadDir(filepath.Join(cache, "lint")); len(entries) != 2 {
		t.Errorf("the folder holds %v, want the two configurations alone", entries)
	}
	if fi, err := os.Stat(filepath.Join(cache, "lint")); runtime.GOOS != "windows" && (err != nil || fi.Mode().Perm() != 0o700) {
		t.Errorf("the folder's mode: %v, %v", fi.Mode(), err)
	}
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := writeLintConfig(file, config); err == nil {
		t.Error("a cache folder that is a file gave no error")
	}
	if _, err := writeLintConfig("", config); err == nil {
		t.Error("an empty cache folder gave no error")
	}
	if _, err := os.Stat("lint"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("writeLintConfig wrote the folder lint in the working folder: %v", err)
	}
}
```

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/checks/`
Expected: FAIL: `undefined: LintConfig`.

- [ ] **Step 3: Implement**, with the interface comments from the Interfaces block and the table
  above

- [ ] **Step 4: Run the whole suite in its three forms**

Expected: `ok` for every package in each form; `gofmt -l cmd internal` prints nothing; `go vet ./...`
is clean.

- [ ] **Step 5: Commit**

Message file: `Assemble golangci-lint's configuration from the lint rows, named by its content`, a
blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| The folder or the file cannot be written | aggregate | lint could not run, with that error (Task 10) | `TestWriteLintConfig` |
| A cacheDir that is not absolute | aggregate | the same: an error, and nothing is written (J34) | `TestWriteLintConfig` |
| The rename fails while the file exists | mask | the file holds the same bytes, being named by them (G12) | none: not provoked in a way that holds on the three systems |

Handlers callers must write: 0
```

```
git add internal/checks/lintconfig.go internal/checks/lintconfig_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 10: The check `lint`

**Files:**
- Create: `internal/checks/lint.go` (`Lint`, `suppressionMessage`)
- Modify: `internal/checks/check.go` (`Shared`)
- Create: `internal/checks/testdata/golangci/*.json` (the recorded documents below)
- Test: `internal/checks/lint_test.go` (package `checks_test`; `suppressionMessage` through
  `lint_internal_test.go`, package `checks`)

**Interfaces:**
- Consumes: Tasks 4, 7 and 9; Task 2's `TagPlan.Compiles`; plan 1's `couldNotRun`, `indented`,
  `Printable`, `GoCommandText`, `plural`, `abs`.
- Produces: `type Shared struct { Env []string; Exec tools.ExecFunc; Host repo.Platform; Dir string; Policy settings.Policy; OSV *osv.Loader; FloorJSON bool; Ledger *ledger.Ledger; Tools tools.Pinned; CacheDir string }`
  What every check of one run shares, as plan 2 has it, and: the ledger in use
  (the lint rules and the tools), the pinned tools, and gofloor's cache folder,
  empty when there is none (Tools.Err says why). The runner passes it on unread.
- Produces: `var Lint = Check{Name: "lint", NeedsPackages: true, NeedsDependencies: true, After: []string{"build"}, Run: lint}`
  The check that the module passes the lint rows, once for each tag set (5;
  G11): golangci-lint's findings, the suppressions that break the one form or
  match nothing, and the count of generated files that are not linted. Writes
  only gofloor's cache folder.
- Produces: `func suppressionMessage(f suppress.Finding) string`
  The message of a suppression finding, as "Fixed texts" gives it for each
  Fault, with the comment's text and the name escaped where they are built.

`Shared`'s comment becomes the Produces comment above. `lint` (not registered in `All` until Task
11) does, in order:

1. `tool, ok := in.Ledger.Tool("golangci-lint")`; without it, `error` with the note
   `golangci-lint could not be had` and the text `this ledger pins no golangci-lint`.
2. With `in.Tools.Err` set, `error` with the note `golangci-lint could not be had` and the text
   `golangci-lint could not be had: gofloor has no cache folder: <cause>`, through `Printable`;
   nothing is written (G6).
3. `writeLintConfig(in.CacheDir, LintConfig(in.Ledger))`; an error is `error`, note
   `golangci-lint could not run`, text `the lint configuration could not be written: <error>`
   through `Printable`.
4. `suppress.Scan(in.Module, in.Ledger)`; an error is `error`, note
   `the suppressions could not be read`, text `<error>` through `Printable`.
5. For each tag set `s` of `in.Tags.Sets`, in order: `in.Tools.Run(ctx, in.Go, tool, "run",
   "--config", <path>, ["--build-tags", strings.Join(s, ",")], "./...")`, the tags only for a set that
   is not empty (G11). A `Run` error ends the check at once: `error`, note
   `golangci-lint could not be had`, `Text` the error's lines through `GoCommandText`.
6. One run is read (G13): exit code 0 with a document whose `Issues` is empty is no finding; exit
   code 1 with a document whose `Issues` is not empty is findings; anything else is a run that could
   not run: another exit code, `-1`, an exit code that disagrees with the document, or standard
   output that is not exactly one JSON object with a list `Issues`. An issue's fields read are
   `FromLinter`, `Text`, `Pos.Filename`, `Pos.Line`, `Pos.Column`, `ExpectNoLint` and
   `ExpectedNoLintLinter`; the others are ignored. An issue whose `FromLinter` is not the rule of a
   lint row of `in.Ledger` (`typecheck` above all) makes the run one that could not run (H2, item 2).
7. A finding is `Finding{File: abs(in.Module.Dir, Pos.Filename), Line, Col, Message: Text}` (G14).
   An issue of `nolintlint` with `ExpectNoLint` true is a candidate "matches nothing", keyed by its
   file's slash path from the module's folder, line, column and `ExpectedNoLintLinter`; it is a
   finding only when every set that `in.Tags.Compiles` gives for that file (every set, when the file
   is absent) ran and reported that key (G19; H3, section 7). Any other issue is a finding.
8. The scan's findings are findings of the rule `nolintlint`, each with `suppressionMessage`.
9. A finding that several sets show is kept once, by rule, file, line, column and message (5, rule
   3). Groups follow the order of the ledger's rows; findings in a group are sorted by file, line,
   column, message.
10. The outcome (G15): `FAIL` when there is a finding, with each run that could not run shown in
    `Text` beside the groups; else `error` when a run could not run; else `ok`.

The texts are under "Fixed texts", "lint": the note, a run that could not run with its last line
naming the tool's folder (G7), and the messages of `suppressionMessage`.

The recorded documents, each a JSON object on one line followed by a newline, copied from the trial
reports; `Report` is cut to an empty `Linters` list, which `lint` does not read:

`internal/checks/testdata/golangci/none.json`:

```
{"Issues":[],"Report":{"Linters":[]}}
```

`internal/checks/testdata/golangci/errcheck.json` (H7a, 1.1):

```
{"Issues":[{"FromLinter":"errcheck","Text":"Error return value of `os.WriteFile` is not checked","Severity":"","SourceLines":["\tos.WriteFile(path, data, 0o600)"],"Pos":{"Filename":"errcheck.go","Offset":111,"Line":7,"Column":14},"ExpectNoLint":false,"ExpectedNoLintLinter":""}],"Report":{"Linters":[]}}
```

`internal/checks/testdata/golangci/formatters.json` (H7a, 1.1; H7b, "gofumpt" and "goimports"):

```
{"Issues":[{"FromLinter":"errcheck","Text":"Error return value of `os.WriteFile` is not checked","Severity":"","SourceLines":["\tos.WriteFile(path, data, 0o600)"],"Pos":{"Filename":"errcheck.go","Offset":111,"Line":7,"Column":14},"ExpectNoLint":false,"ExpectedNoLintLinter":""},{"FromLinter":"gofumpt","Text":"File is not properly formatted","Severity":"","SourceLines":["\treturn os.WriteFile(path, data, 0644)"],"Pos":{"Filename":"write.go","Offset":101,"Line":7,"Column":1},"SuggestedFixes":[{"Message":"","TextEdits":[{"Pos":101,"End":139,"NewText":"CXJldHVybiBvcy5Xcml0ZUZpbGUocGF0aCwgZGF0YSwgMG82NDQp"}]}],"ExpectNoLint":false,"ExpectedNoLintLinter":""},{"FromLinter":"goimports","Text":"File is not properly formatted","Severity":"","SourceLines":["\t\"example.com/goimports/internal/util\""],"Pos":{"Filename":"shout.go","Offset":24,"Line":4,"Column":1},"SuggestedFixes":[{"Message":"","TextEdits":[{"Pos":24,"End":62,"NewText":"CXV0aWxzICJleGFtcGxlLmNvbS9nb2ltcG9ydHMvaW50ZXJuYWwvdXRpbCI="}]}],"ExpectNoLint":false,"ExpectedNoLintLinter":""}],"Report":{"Linters":[]}}
```

`internal/checks/testdata/golangci/typecheck.json` (H2, section 2):

```
{"Issues":[{"FromLinter":"typecheck","Text":": # example.com/tc\n./main.go:6:14: cannot use \"text\" (untyped string constant) as int value in variable declaration","Severity":"","SourceLines":["package main"],"Pos":{"Filename":"main.go","Offset":0,"Line":1,"Column":0},"ExpectNoLint":false,"ExpectedNoLintLinter":""}],"Report":{"Linters":[]}}
```

`internal/checks/testdata/golangci/govet.json` (made up from `errcheck.json`, with `FromLinter`
`govet`, a linter that is not a row):

```
{"Issues":[{"FromLinter":"govet","Text":"Error return value of `os.WriteFile` is not checked","Severity":"","SourceLines":["\tos.WriteFile(path, data, 0o600)"],"Pos":{"Filename":"errcheck.go","Offset":111,"Line":7,"Column":14},"ExpectNoLint":false,"ExpectedNoLintLinter":""}],"Report":{"Linters":[]}}
```

`internal/checks/testdata/golangci/tags-none.json` and `tags-x.json` (H3, section 7, the runs
without a tag and with `--build-tags x`):

```
{"Issues":[{"FromLinter":"nolintlint","Text":"directive `//nolint:errcheck // reason` is unused for linter \"errcheck\"","Severity":"","SourceLines":["\tact() //nolint:errcheck // reason"],"Pos":{"Filename":"a.go","Offset":33,"Line":4,"Column":8},"SuggestedFixes":[{"Message":"","TextEdits":[{"Pos":33,"End":60,"NewText":null}]}],"ExpectNoLint":true,"ExpectedNoLintLinter":"errcheck"},{"FromLinter":"nolintlint","Text":"directive `//nolint:errcheck // reason` is unused for linter \"errcheck\"","Severity":"","SourceLines":["\tDoB() //nolint:errcheck // reason"],"Pos":{"Filename":"c.go","Offset":34,"Line":4,"Column":8},"SuggestedFixes":[{"Message":"","TextEdits":[{"Pos":34,"End":61,"NewText":null}]}],"ExpectNoLint":true,"ExpectedNoLintLinter":"errcheck"}],"Report":{"Linters":[]}}
```

```
{"Issues":[{"FromLinter":"nolintlint","Text":"directive `//nolint:errcheck // reason` is unused for linter \"errcheck\"","Severity":"","SourceLines":["\tact2() //nolint:errcheck // reason"],"Pos":{"Filename":"b.go","Offset":35,"Line":4,"Column":9},"SuggestedFixes":[{"Message":"","TextEdits":[{"Pos":35,"End":62,"NewText":null}]}],"ExpectNoLint":true,"ExpectedNoLintLinter":"errcheck"},{"FromLinter":"nolintlint","Text":"directive `//nolint:errcheck // reason` is unused for linter \"errcheck\"","Severity":"","SourceLines":["\tDoB() //nolint:errcheck // reason"],"Pos":{"Filename":"c.go","Offset":34,"Line":4,"Column":8},"SuggestedFixes":[{"Message":"","TextEdits":[{"Pos":34,"End":61,"NewText":null}]}],"ExpectNoLint":true,"ExpectedNoLintLinter":"errcheck"},{"FromLinter":"nolintlint","Text":"directive `//nolint:errcheck // reason` is unused for linter \"errcheck\"","Severity":"","SourceLines":["\tDo() //nolint:errcheck // reason"],"Pos":{"Filename":"xonly.go","Offset":107,"Line":10,"Column":7},"SuggestedFixes":[{"Message":"","TextEdits":[{"Pos":107,"End":134,"NewText":null}]}],"ExpectNoLint":true,"ExpectedNoLintLinter":"errcheck"}],"Report":{"Linters":[]}}
```

- [ ] **Step 1: Write the failing tests** in `internal/checks/lint_test.go`

```go
// lintRows is a ledger with the lint rows of the recorded documents, in the order of 9.5.
func lintRows() *ledger.Ledger {
	l := &ledger.Ledger{Tools: []ledger.Tool{{Name: "golangci-lint", Module: "github.com/golangci/golangci-lint/v2", Package: "github.com/golangci/golangci-lint/v2/cmd/golangci-lint", Version: "v2.15.0", Toolchain: "go1.26.0"}}}
	for _, r := range []string{"errcheck", "gofumpt", "goimports", "nolintlint"} {
		l.Rows = append(l.Rows, ledger.Row{Rule: r, Check: "lint", Tool: "golangci-lint", Formatter: r == "gofumpt" || r == "goimports"})
	}
	return l
}

// recorded gives testdata/golangci/<name>.json.
func recorded(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "golangci", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// lintCase is one run of Lint on a module of files with the tag plan tags, golangci-lint answering
// reply(args after "run"). It returns the result and the argument lists golangci-lint got.
func lintCase(t *testing.T, l *ledger.Ledger, files map[string]string, tags repo.TagPlan, reply func(args []string) tools.Output) (checks.Result, [][]string, string) {
	t.Helper()
	files["go.mod"] = "module example.com/m\n\ngo 1.26.0\n"
	r, err := repo.Load(floortest.WriteModule(t, files))
	if err != nil {
		t.Fatal(err)
	}
	var runs [][]string
	g := tools.Go{Dir: r.Modules[0].Dir, Toolchain: "go1.27.3", Exec: func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		if argv[0] == "go" {
			return tools.Output{Stdout: t.TempDir() + "\n"}
		}
		runs = append(runs, argv[1:])
		return reply(argv[1:])
	}}
	p := tools.Pinned{Dir: t.TempDir()}
	tool, _ := l.Tool("golangci-lint")
	folder := p.Folder(g, tool)
	placeFile(t, filepath.Join(folder, tool.Name+exeSuffix()))
	res := checks.Lint.Run(context.Background(), checks.Input{
		Shared: checks.Shared{Ledger: l, Tools: p, CacheDir: t.TempDir()}, Module: r.Modules[0], Go: g, Tags: tags})
	return res, runs, folder
}

// oneSet is the tag plan of a module whose files all compile with no tags.
var oneSet = repo.TagPlan{Sets: [][]string{{}}}

func TestLintRunsOncePerTagSet(t *testing.T) {
	_, runs, _ := lintCase(t, lintRows(), map[string]string{"a.go": "package p\n"}, repo.TagPlan{Sets: [][]string{{}, {"e2e"}, {"a", "b"}}},
		func([]string) tools.Output { return tools.Output{Stdout: recorded(t, "none")} })
	if len(runs) != 3 {
		t.Fatalf("runs %q", runs)
	}
	config := runs[0][2]
	want := [][]string{{"run", "--config", config, "./..."}, {"run", "--config", config, "--build-tags", "e2e", "./..."},
		{"run", "--config", config, "--build-tags", "a,b", "./..."}}
	if !reflect.DeepEqual(runs, want) || !strings.HasPrefix(filepath.Base(config), "config-") {
		t.Errorf("runs %q, want %q", runs, want)
	}
}

func TestLintNoFinding(t *testing.T) {
	res, _, _ := lintCase(t, lintRows(), map[string]string{"a.go": "package p\n"}, oneSet, func([]string) tools.Output { return tools.Output{Stdout: recorded(t, "none")} })
	if res.Outcome != checks.OK || res.Note != "" || len(res.Groups) != 0 || len(res.Text) != 0 {
		t.Fatalf("%+v", res)
	}
}

// TestLintAFinding: a relative file name is joined to the module's folder (G14).
func TestLintAFinding(t *testing.T) {
	res, _, _ := lintCase(t, lintRows(), map[string]string{"errcheck.go": "package p\n"}, oneSet,
		func([]string) tools.Output { return tools.Output{Code: 1, Stdout: recorded(t, "errcheck")} })
	want := checks.Result{Outcome: checks.Fail, Note: "1 finding", Groups: []checks.Group{{Rule: "errcheck", Count: 1,
		Findings: []checks.Finding{{Line: 7, Col: 14, Message: "Error return value of `os.WriteFile` is not checked"}}}}}
	if len(res.Groups) == 1 && len(res.Groups[0].Findings) == 1 {
		want.Groups[0].Findings[0].File = res.Groups[0].Findings[0].File
	}
	if !reflect.DeepEqual(res, want) || filepath.Base(res.Groups[0].Findings[0].File) != "errcheck.go" || !filepath.IsAbs(res.Groups[0].Findings[0].File) {
		t.Fatalf("%+v", res)
	}
}

// TestTheFixableCount: m counts the findings of formatter rows (G15, G40).
func TestTheFixableCount(t *testing.T) {
	res, _, _ := lintCase(t, lintRows(), map[string]string{"a.go": "package p\n"}, oneSet,
		func([]string) tools.Output { return tools.Output{Code: 1, Stdout: recorded(t, "formatters")} })
	var rules []string
	for _, g := range res.Groups {
		rules = append(rules, g.Rule)
	}
	if res.Note != "3 findings, 2 fixable with: go tool floor fix" || !slices.Equal(rules, []string{"errcheck", "gofumpt", "goimports"}) {
		t.Fatalf("note %q, groups %q", res.Note, rules)
	}
}

func TestAFindingOfTwoTagSetsIsKeptOnce(t *testing.T) {
	res, _, _ := lintCase(t, lintRows(), map[string]string{"a.go": "package p\n"}, repo.TagPlan{Sets: [][]string{{}, {"x"}}},
		func([]string) tools.Output { return tools.Output{Code: 1, Stdout: recorded(t, "errcheck")} })
	if res.Note != "1 finding" || res.Groups[0].Count != 1 {
		t.Fatalf("%+v", res)
	}
}

// TestLintRunsThatCouldNotRun: anything but exit 0 with no issue or exit 1 with issues is a run
// that could not run, shown with how it ended, what it printed and the tool's folder (5, rule 10;
// G7; G13).
func TestLintRunsThatCouldNotRun(t *testing.T) {
	tests := []struct {
		name  string
		out   tools.Output
		first string
	}{
		{"exit 3", tools.Output{Code: 3, Stderr: "Error: can't load config: unsupported version of the configuration: \"\"\n"}, "golangci-lint run exited with 3:"},
		{"exit 1 and no document", tools.Output{Code: 1, Stderr: "build cache is disabled by GOLANGCI_LINT_CACHE=off, but required as of Go 1.12\n"}, "golangci-lint run printed what gofloor cannot read:"},
		{"exit 0 with issues", tools.Output{Code: 0, Stdout: "@@RECORDED errcheck@@"}, "golangci-lint run printed what gofloor cannot read:"},
		{"exit 1 with no issue", tools.Output{Code: 1, Stdout: "@@RECORDED none@@"}, "golangci-lint run printed what gofloor cannot read:"},
		{"two documents", tools.Output{Code: 0, Stdout: "@@RECORDED none@@@@RECORDED none@@"}, "golangci-lint run printed what gofloor cannot read:"},
		{"statistics after the document", tools.Output{Code: 0, Stdout: "@@RECORDED none@@0 issues.\n"}, "golangci-lint run printed what gofloor cannot read:"},
		{"killed", tools.Output{Code: -1, Err: errors.New("signal: killed")}, "golangci-lint run could not start or was stopped: signal: killed"},
	}
	for _, tt := range tests {
		out := tt.out
		out.Stdout = strings.NewReplacer("@@RECORDED errcheck@@", recorded(t, "errcheck"), "@@RECORDED none@@", recorded(t, "none")).Replace(out.Stdout)
		res, _, folder := lintCase(t, lintRows(), map[string]string{"a.go": "package p\n"}, oneSet, func([]string) tools.Output { return out })
		last := "The tool is in " + checks.Printable(folder) + "; removing that folder makes the next run build it again."
		if res.Outcome != checks.Error || res.Note != "golangci-lint could not run" || len(res.Text) < 2 || res.Text[0] != tt.first || res.Text[len(res.Text)-1] != last {
			t.Errorf("%s: %+v", tt.name, res)
		}
	}
}

// TestAnIssueThatIsNotARuleOfThisFloor: a type error, or a linter that is not a row, makes the run
// one that could not run, with the issue's text shown (G13; H2, item 2).
func TestAnIssueThatIsNotARuleOfThisFloor(t *testing.T) {
	for name, wantLine := range map[string]string{"typecheck": "  typecheck: : # example.com/tc", "govet": "  govet: Error return value of `os.WriteFile` is not checked"} {
		res, _, _ := lintCase(t, lintRows(), map[string]string{"a.go": "package p\n"}, oneSet, func([]string) tools.Output { return tools.Output{Code: 1, Stdout: recorded(t, name)} })
		if res.Outcome != checks.Error || res.Text[0] != "golangci-lint run reported what is not a finding of a rule of this floor:" || res.Text[1] != wantLine {
			t.Errorf("%s: %+v", name, res)
		}
	}
}

func TestAFailureWinsOverARunThatCouldNotRun(t *testing.T) {
	res, _, _ := lintCase(t, lintRows(), map[string]string{"a.go": "package p\n"}, repo.TagPlan{Sets: [][]string{{}, {"x"}}}, func(args []string) tools.Output {
		if slices.Contains(args, "--build-tags") {
			return tools.Output{Code: 3, Stderr: "boom\n"}
		}
		return tools.Output{Code: 1, Stdout: recorded(t, "errcheck")}
	})
	if res.Outcome != checks.Fail || res.Note != "1 finding" || len(res.Text) == 0 || res.Text[0] != "golangci-lint run --build-tags x exited with 3:" {
		t.Fatalf("%+v", res)
	}
}

// TestASuppressionThatMatchesNothing is H3, section 7: a report is a finding only when every set
// that compiles the file reports it (G19).
func TestASuppressionThatMatchesNothing(t *testing.T) {
	tags := repo.TagPlan{Sets: [][]string{{}, {"x"}}, Compiles: map[string][]int{"a.go": {0, 1}, "b.go": {0, 1}, "c.go": {0, 1}, "xonly.go": {1}}}
	res, _, _ := lintCase(t, lintRows(), map[string]string{"a.go": "package p\n", "b.go": "package p\n", "c.go": "package p\n", "xonly.go": "//go:build x\n\npackage p\n"}, tags,
		func(args []string) tools.Output {
			if slices.Contains(args, "--build-tags") {
				return tools.Output{Code: 1, Stdout: recorded(t, "tags-x")}
			}
			return tools.Output{Code: 1, Stdout: recorded(t, "tags-none")}
		})
	if res.Outcome != checks.Fail || len(res.Groups) != 1 || res.Groups[0].Rule != "nolintlint" || res.Groups[0].Count != 2 {
		t.Fatalf("%+v", res)
	}
	got := []string{filepath.Base(res.Groups[0].Findings[0].File), filepath.Base(res.Groups[0].Findings[1].File)}
	if !slices.Equal(got, []string{"c.go", "xonly.go"}) || res.Groups[0].Findings[1].Line != 10 || res.Groups[0].Findings[1].Col != 7 {
		t.Errorf("findings %+v", res.Groups[0].Findings)
	}
}

// TestTheScansFindingsAndTheGeneratedCount: a suppression with no reason is gofloor's own finding of
// nolintlint, and generated files are counted on the line (G18, G20, G21).
func TestTheScansFindingsAndTheGeneratedCount(t *testing.T) {
	files := map[string]string{
		"x.go":   "package p\n\nimport \"os\"\n\nfunc F() {\n\tos.Remove(\"x\") //nolint:errcheck\n}\n",
		"gen.go": "// Code generated by x. DO NOT EDIT.\n\npackage p\n",
	}
	none := func([]string) tools.Output { return tools.Output{Stdout: recorded(t, "none")} }
	res, _, _ := lintCase(t, lintRows(), maps.Clone(files), oneSet, none)
	want := "suppression `//nolint:errcheck` gives no reason; the one form is //nolint:<rule> // <reason>, at the end of the line it is for"
	if res.Outcome != checks.Fail || res.Note != "1 finding; 1 generated file not linted" || res.Groups[0].Rule != "nolintlint" ||
		res.Groups[0].Findings[0].Message != want || res.Groups[0].Findings[0].Line != 6 || res.Groups[0].Findings[0].Col != 17 {
		t.Fatalf("%+v", res)
	}
	res, _, _ = lintCase(t, lintRows().Without("nolintlint"), maps.Clone(files), oneSet, none)
	if res.Outcome != checks.OK || res.Note != "1 generated file not linted" {
		t.Fatalf("without nolintlint: %+v", res)
	}
}

// TestLintWithNoCacheFolder is G6: error, with the cause, and nothing run or written.
func TestLintWithNoCacheFolder(t *testing.T) {
	ran := false
	res := checks.Lint.Run(context.Background(), checks.Input{
		Shared: checks.Shared{Ledger: lintRows(), Tools: tools.Pinned{Err: errors.New("neither $XDG_CACHE_HOME nor $HOME are defined")}},
		Module: &repo.Module{Path: ".", Dir: t.TempDir()}, Tags: oneSet,
		Go: tools.Go{Toolchain: "go1.27.3", Exec: func(context.Context, string, []string, []string) tools.Output { ran = true; return tools.Output{} }}})
	if res.Outcome != checks.Error || res.Note != "golangci-lint could not be had" || ran ||
		!slices.Equal(res.Text, []string{"golangci-lint could not be had: gofloor has no cache folder: neither $XDG_CACHE_HOME nor $HOME are defined"}) {
		t.Fatalf("%+v, ran %v", res, ran)
	}
}
```

`placeFile` and `exeSuffix` are helpers of `lint_test.go`: an empty file made with its folders, and
`.exe` on Windows. In `internal/checks/lint_internal_test.go`:

```go
func TestSuppressionMessages(t *testing.T) {
	tail := "; the one form is //nolint:<rule> // <reason>, at the end of the line it is for"
	tests := []struct {
		f    suppress.Finding
		want string
	}{
		{suppress.Finding{Fault: suppress.Slashes, Text: "///nolint"}, "suppression `///nolint` has more than two slashes" + tail},
		{suppress.Finding{Fault: suppress.Space, Text: "// nolint:errcheck // r"}, "suppression `// nolint:errcheck // r` has a space after //" + tail},
		{suppress.Finding{Fault: suppress.Every, Text: "//nolint"}, "suppression `//nolint` suppresses every rule" + tail},
		{suppress.Finding{Fault: suppress.Names, Text: "//nolint:ERRCHECK // r"}, "suppression `//nolint:ERRCHECK // r` does not name its rules in lower case, joined by commas alone" + tail},
		{suppress.Finding{Fault: suppress.NamesNolintlint, Text: "//nolint:nolintlint // r"}, "suppression `//nolint:nolintlint // r` names nolintlint, which would hide every report about it" + tail},
		{suppress.Finding{Fault: suppress.NotARule, Text: "//nolint:gosec // r", Name: "gosec"}, "suppression `//nolint:gosec // r` names gosec, which is not a lint rule of this floor" + tail},
		{suppress.Finding{Fault: suppress.NoReason, Text: "//nolint:errcheck"}, "suppression `//nolint:errcheck` gives no reason" + tail},
		{suppress.Finding{Fault: suppress.OwnLine, Text: "//nolint:errcheck // r"}, "suppression `//nolint:errcheck // r` stands on a line of its own, so it covers the whole statement or declaration below it" + tail},
		{suppress.Finding{Fault: suppress.NextLine, Text: "//nolint:unused // r", Line: 4}, "suppression `//nolint:unused // r` also covers line 5, where code or a comment starts in the column where this line's comment begins; leave an empty line after this line"},
		{suppress.Finding{Fault: suppress.Silencer, Text: "// nozero", Name: "makezero"}, "comment `// nozero` silences makezero outside //nolint; delete it, or suppress with //nolint:makezero // <reason> at the end of the line it is for"},
		{suppress.Finding{Fault: suppress.LineDirective, Text: "//line x.go:1"}, "comment `//line x.go:1` moves or hides the findings after it; delete it"},
		{suppress.Finding{Fault: suppress.GeneratedLine, Text: "// Code generated by x. DO NOT EDIT."}, "line `// Code generated by x. DO NOT EDIT.` makes staticcheck and unused skip this file; a generated file has it in a comment before the package clause, and no other file has it"},
		{suppress.Finding{Fault: suppress.NotARule, Text: "//nolint:a\x1b // r", Name: "a\x1b"}, "suppression `//nolint:a\\x1b // r` names a\\x1b, which is not a lint rule of this floor" + tail},
	}
	for _, tt := range tests {
		if got := suppressionMessage(tt.f); got != tt.want {
			t.Errorf("suppressionMessage(%+v) =\n%q\nwant\n%q", tt.f, got, tt.want)
		}
	}
}
```

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/checks/`
Expected: FAIL: `undefined: checks.Lint`.

- [ ] **Step 3: Implement**, with the interface comments from the Interfaces block, the rules above
  and the texts of "Fixed texts"

The text of a run that could not run is `couldNotRun`'s, with the command written as
`golangci-lint run` and, for a set with tags, ` --build-tags <a,b>`; the configuration's path, a path
of the machine, is not in it. The issues of rule 6 that are not rules of this floor are listed after
the line `golangci-lint run[ --build-tags <a,b>] reported what is not a finding of a rule of this floor:`,
each as `  <FromLinter>: <first line of Text>` and its later lines with four spaces before each.

- [ ] **Step 4: Run the whole suite in its three forms**

Expected: as in Task 9.

- [ ] **Step 5: Commit**

Message file: `Add the check lint: one golangci-lint run per tag set, and the suppressions gofloor judges`,
a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| The ledger pins no golangci-lint | aggregate | error, as a tool that could not be had | - |
| No cache folder | aggregate | error with the cause, nothing written (G6) | `TestLintWithNoCacheFolder` |
| The configuration cannot be written; the scan cannot read a file | aggregate | error, as a check that could not run | - |
| The tool cannot be had (Pinned.Run's error) | aggregate | error with the tool's build output (G7) | `TestLintRunsThatCouldNotRun` |
| A run that could not run: an exit code, a document that disagrees, typecheck or a linter that is not a row | aggregate | error, or shown beside findings under FAIL (5, rule 10; G13, G15) | `TestLintRunsThatCouldNotRun`, `TestAnIssueThatIsNotARuleOfThisFloor`, `TestAFailureWinsOverARunThatCouldNotRun` |
| A "matches nothing" report that some compiling set did not give | define-out | not a finding (14, point 6; G19) | `TestASuppressionThatMatchesNothing` |

Handlers callers must write: 0
```

```
git add internal/checks/lint.go internal/checks/check.go internal/checks/lint_test.go internal/checks/lint_internal_test.go internal/checks/testdata/golangci
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 11: `lint` in the command, and the rows `errcheck`, `gofumpt` and `nolintlint`

**Files:**
- Modify: `internal/checks/registry.go` (`All`), `registry_test.go`
- Modify: `cmd/floor/main.go` (`toolsDir`), `run.go` (`invocation.toolsDir`, `Shared`'s new fields)
- Create: `cmd/floor/main_test.go` (`TestMain`, `builtTools`), `cmd/floor/lint_test.go`
- Modify: `cmd/floor/run_test.go` (`testInvocation`, `runFloorIn`, the tests whose lists of checks
  change), `proofs_test.go` (`TestProofOneAlone`, `TestRefusals`, `TestAToolchainThatCannotBeHad`,
  `TestNestedModules`), `compromised_test.go` (`TestAGoLineBelow117WithTheSetting`,
  `TestTheWayOutOfTheSpec`)
- Modify: `internal/ledger/ledger.json`, `ledger_test.go`
- Create: `testdata/fixtures/errcheck/`, `gofumpt/`, `nolintlint/`, `nolintlint-unused/`

**Interfaces:**
- Consumes: Tasks 5, 8, 10.
- Produces: `func All() []Check`
  Every check this version has, in the order of section 5: tidy, compromised,
  build, lint and test; Task 16 inserts vulnerabilities before test.
- Produces: `type invocation struct { args []string; dir string; env []string; stdout io.Writer; ledger *ledger.Ledger; version string; exec tools.ExecFunc; cacheDir string; cacheDirErr error; archive string; now func() time.Time; toolsDir string }`
  As plan 2 has it, and toolsDir: the folder of the pinned tools, a field of
  its own beside cacheDir so that a test's cache folder and the tools that the
  whole test process shares are apart (G8); empty when cacheDirErr is set.

`main` gives `toolsDir: filepath.Join(cacheDir, "tools")` when `cacheDirErr` is nil. `run` fills
`Shared.Ledger` with `inv.ledger`, `Shared.Tools` with `tools.Pinned{Dir: inv.toolsDir, Err:
inv.cacheDirErr}` and `Shared.CacheDir` with `inv.cacheDir`. `cmd/floor/main_test.go` defines
`builtTools` as Task 5 does, and `TestMain` there returns `os.Exit(floortest.RunTests(m))`.

In the tests, every run that reaches the checks gets its invocation from one helper of
`cmd/floor/run_test.go`, so that a seam this plan or a later one adds cannot be missed by a
hand-made invocation:

```go
// testInvocation gives the invocation of a test run with every seam filled as the suite
// needs it: the cache folder given, an archive address that refuses, the fixed clock and the
// built tools. A test that needs another value changes that field of the result.
func testInvocation(t *testing.T, cache, dir string, l *ledger.Ledger, env []string, out io.Writer, args ...string) invocation
```

It gives `version: "v0.0.0-test"`, `cacheDir: cache`, `archive: floortest.RefusingAddress(t)`,
`now` returning `testNow` and `toolsDir: builtTools(t)`. `runFloorIn` runs
`run(context.Background(), testInvocation(t, cache, dir, l, env, &out, args...))`.
`TestTheWayOutOfTheSpec` (in `compromised_test.go`) builds its invocation with it, from
`fresh(t, members)`, `full(t, "CI=true")` and the argument `check`, and sets its own `archive`.
`TestAToolThatCannotBeBuilt` and `TestNoUserCacheFolderStopsLint` below build theirs with it and
change the fields they test. Plan 2's `TestNoUserCacheFolder` and `TestTheSourceOfTheArchive` keep
their own invocations: the first runs `check compromised` alone, and the second runs nothing.

The rows, inserted in `ledger.json` between `build` and `test`, in the order of 9.5 for these three
(`errcheck`, `gofumpt`, ..., `nolintlint`); every field is in "The rows" of the README, which is
the one table of row texts:

```json
{
      "rule": "errcheck",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "an error result is dropped",
      "reason": "a dropped error hides a failed write or close.",
      "fix": "handle the error, or suppress with //nolint:errcheck // <reason>",
      "settings": {
        "exclude-functions": [
          "fmt.Fprint(os.Stdout)",
          "fmt.Fprintf(os.Stdout)",
          "fmt.Fprintln(os.Stdout)"
        ]
      },
      "fixture": "testdata/fixtures/errcheck",
      "expect": [
        "errcheck.go:7:14  Error return value of `os.WriteFile` is not checked"
      ]
    },
{
      "rule": "gofumpt",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "a file is not formatted the way gofumpt formats it",
      "reason": "one format keeps diffs small and reviews about content.",
      "fix": "go tool floor fix",
      "formatter": true,
      "fixture": "testdata/fixtures/gofumpt",
      "expect": [
        "write.go:7:1  File is not properly formatted"
      ]
    },
{
      "rule": "nolintlint",
      "check": "lint",
      "tool": "golangci-lint",
      "defect_class": "a suppression is not in the one form or suppresses nothing, or a comment silences a rule outside //nolint",
      "reason": "a bypass that is not in the one form is easy to miss in review, and a stale one hides the next real finding on its line.",
      "fix": "write //nolint:<rule> // <reason> at the end of the line it is for, naming only rules of this floor, or delete the comment",
      "fixture": "testdata/fixtures/nolintlint",
      "expect": [
        "main.go:10:12  suppression `//nolint:errcheck` gives no reason; the one form is //nolint:<rule> // <reason>, at the end of the line it is for"
      ]
    }
```

The fixtures, byte for byte from the trials (G52). `errcheck` is H7a's, `gofumpt` H7b's,
`nolintlint` is H7b's candidate a (`nolintcand/a_noreason`, G21), and `nolintlint-unused` is H7b's
fixture `nolintlint` (candidate b), the proof of "matches nothing" by proof 1 alone; the files that
`go build` left in the trial folders are not copied:

`testdata/fixtures/errcheck/errcheck.go`:

```go
package errcheck

import "os"

// Save writes data to path.
func Save(path string, data []byte) {
	os.WriteFile(path, data, 0o600)
}
```

`testdata/fixtures/errcheck/go.mod`:

```
module example.com/errcheck

go 1.26.0
```

`testdata/fixtures/gofumpt/go.mod`:

```
module example.com/gofumpt

go 1.26.0
```

`testdata/fixtures/gofumpt/write.go`:

```go
package write

import "os"

// File writes data to path.
func File(path string, data []byte) error {
	return os.WriteFile(path, data, 0644)
}
```

`testdata/fixtures/nolintlint/go.mod`:

```
module example.com/nolint_noreason

go 1.26.0
```

`testdata/fixtures/nolintlint/main.go`:

```go
package main

import "os"

func main() {
	f, err := os.Create("out.txt")
	if err != nil {
		return
	}
	f.Close() //nolint:errcheck
}
```

`testdata/fixtures/nolintlint-unused/go.mod`:

```
module example.com/nolintlint

go 1.26.0
```

`testdata/fixtures/nolintlint-unused/main.go`:

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	f, err := os.Create("out.txt")
	if err != nil {
		return
	}
	fmt.Println("created") //nolint:errcheck // printing to the console cannot fail here
	if err := f.Close(); err != nil {
		os.Exit(1)
	}
}
```

Tried (H8, point 3): every existing fixture, in every module and tag set, under the 32 rule sets
with the assembled configuration and under both toolchains, gives no issue, `compromised` with its
dependency resolved too; `build-compile` gives only its `typecheck` issue, and `lint` does not run
after a failed build (G52). If a fixture other than a row's own shows a finding of these rows all
the same, change that fixture by the smallest edit that keeps every assertion about it, write the
change down as a Y item under "Changes made while the plan was executed" in the README and in the
commit body, and go on; when the edit would change a row's own expected text, stop and report to
the controller.

- [ ] **Step 1: Write the failing tests**

`internal/checks/registry_test.go`: `TestRegistry`'s `All` is `tidy, compromised, build, lint, test`;
the cases with `checks.Enabled(l)` and no names, `test`, and `test, tidy` keep their lists with
`lint` in place where it is selected (`nil` gives `tidy, compromised, build, lint, test`); the case
`[]string{"lint"}` now gives `build, lint`; the unknown name of that table becomes `nosuchcheck`
(`unknown check "nosuchcheck"`). `TestRegistry`'s `Enabled` without `build` is
`tidy, compromised, lint, test`: the lint rows stay when `build` is switched off.

`cmd/floor/proofs_test.go`: `TestNestedModules`' `empty` block wants
`\nbuild             not run  0.0 s   no packages\nlint              not run  0.0 s   no packages\ntest              not run  0.0 s   no packages\n`.
`cmd/floor/compromised_test.go`: `TestAGoLineBelow117WithTheSetting`'s last line is
`Result: ERROR (tidy, compromised, build, lint, test)`.

`internal/ledger/ledger_test.go`: `TestEmbeddedParses`' rules are
`tidy, compromised, build, errcheck, gofumpt, nolintlint, test`.

`cmd/floor/run_test.go`: `TestCommandLinesGofloorDoesNotAccept`'s `valid` is
`"Valid checks: tidy, compromised, build, lint, test\n"`. `TestCheckOnTheCleanModule` also wants
`"\nlint              ok"`.

`cmd/floor/proofs_test.go`: in `TestRefusals` and `TestAToolchainThatCannotBeHad` the last line is
`Result: ERROR (tidy, compromised, build, lint, test)`, and `TestRefusals`' loop over names takes
`lint` too. `TestProofOneAlone` gains the case:

```go
		{"nolintlint-unused", "nolintlint", []string{"main.go:13:25  directive `//nolint:errcheck // printing to the console cannot fail here` is unused for linter \"errcheck\""}},
```

`cmd/floor/lint_test.go`:

```go
// golangciOf is the ledger's golangci-lint.
func golangciOf(t *testing.T) ledger.Tool {
	t.Helper()
	tool, ok := ledger.Embedded().Tool("golangci-lint")
	if !ok {
		t.Fatal("the ledger pins no golangci-lint")
	}
	return tool
}

// TestTheAssembledConfigurationIsValid: run ignores a key it does not know, so config verify checks
// the configuration of the ledger in use (H2, item 2; G12).
func TestTheAssembledConfigurationIsValid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, checks.LintConfig(ledger.Embedded()), 0o644); err != nil {
		t.Fatal(err)
	}
	g := tools.Go{Dir: floortest.Fixture(t, "clean"), Toolchain: floortest.Toolchain(t), Env: floortest.Env(t)}
	out, err := tools.Pinned{Dir: builtTools(t)}.Run(context.Background(), g, golangciOf(t), "config", "verify", "--config", path)
	if err != nil || out.Code != 0 || out.Stdout != "" || out.Stderr != "" {
		t.Fatalf("config verify: %+v, %v", out, err)
	}
}

// TestAnAdoptersGolangciFileChangesNothing is Review Focus 3: with gofloor's own configuration no
// file of the module is read (H2, item 6).
func TestAnAdoptersGolangciFileChangesNothing(t *testing.T) {
	dir := floortest.Fixture(t, "errcheck")
	if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), []byte("version: \"2\"\nlinters:\n  default: none\n  enable:\n    - govet\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check")
	if code != 1 || !strings.Contains(out, "\n    errcheck.go:7:14  Error return value of `os.WriteFile` is not checked\n") || strings.Contains(out, "govet") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestNoUserCacheFolderStopsLint is G6 at the command: lint is error with the cause, exit code 2.
func TestNoUserCacheFolderStopsLint(t *testing.T) {
	var out strings.Builder
	inv := testInvocation(t, "", floortest.Fixture(t, "clean"), ledger.Embedded(), floortest.Env(t), &out, "check", "lint")
	inv.cacheDirErr, inv.toolsDir = errors.New("neither $XDG_CACHE_HOME nor $HOME are defined"), ""
	code := run(context.Background(), inv)
	got := out.String()
	if code != 2 || !strings.Contains(got, "\nlint              error   0.0 s   golangci-lint could not be had\n") ||
		!strings.Contains(got, "\n  golangci-lint could not be had: gofloor has no cache folder: neither $XDG_CACHE_HOME nor $HOME are defined\n") ||
		lastLine(got) != "Result: ERROR (lint)" {
		t.Fatalf("code %d, output:\n%s", code, got)
	}
}

// TestAToolThatCannotBeBuilt is G7: with no tool built and the module proxy off, lint is error with
// the Go command's output (T1c).
func TestAToolThatCannotBeBuilt(t *testing.T) {
	var out strings.Builder
	inv := testInvocation(t, floortest.CacheFolder(t, floortest.Records(t, "fixed"), testNow), floortest.Fixture(t, "clean"), ledger.Embedded(),
		floortest.Env(t), &out, "check", "lint")
	inv.toolsDir = t.TempDir()
	code := run(context.Background(), inv)
	got := out.String()
	if code != 2 || !strings.Contains(got, "golangci-lint could not be had") || !strings.Contains(got, "could not be built with "+floortest.Toolchain(t)) ||
		!strings.Contains(got, "module lookup disabled by GOPROXY=off") {
		t.Fatalf("code %d, output:\n%s", code, got)
	}
}

// TestTheFetchHintNamesThePins: floortest's second copy of the pins agrees with the ledger.
func TestTheFetchHintNamesThePins(t *testing.T) {
	for _, tool := range ledger.Embedded().Tools {
		if !strings.Contains(floortest.FetchHint, "go run "+tool.Package+"@"+tool.Version+" ") {
			t.Errorf("FetchHint does not name %s@%s", tool.Package, tool.Version)
		}
	}
}
```

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/checks/ ./internal/ledger/ ./cmd/floor/`
Expected: FAIL: `All` lacks `lint`, and `TestRowProofs` has no row `errcheck`.

- [ ] **Step 3: Implement**, with the interface comments from the Interfaces block

`All` returns `Tidy, Compromised, Build, Lint, Test`, and its comment says that Task 16 inserts
`vulnerabilities`. `run.go`'s comment of `invocation` names `toolsDir` among the seams (K5, G8).

- [ ] **Step 4: Run the whole suite in its three forms**

Expected: as in Task 9. `TestRowProofs` runs the three new rows, two whole runs each. Write down the
suite's wall time under go1.27.3 in the commit body.

- [ ] **Step 5: Commit**

Message file: `Run lint in every check, with the rows errcheck, gofumpt and nolintlint`, a blank line,
then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| No user cache folder: lint error | aggregate | lint's handler for a tool that could not be had (G6) | `TestNoUserCacheFolderStopsLint` |
| A tool that cannot be built in a run | aggregate | the same handler (G7) | `TestAToolThatCannotBeBuilt` |

Handlers callers must write: 0
```

```
git add internal/checks/registry.go internal/checks/registry_test.go internal/ledger/ledger.json internal/ledger/ledger_test.go cmd/floor testdata/fixtures/errcheck testdata/fixtures/gofumpt testdata/fixtures/nolintlint testdata/fixtures/nolintlint-unused
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```
