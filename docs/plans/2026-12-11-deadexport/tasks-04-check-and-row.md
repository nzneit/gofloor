# Tasks 7 and 8: the check, then the row and the command's wiring

Read `README.md` first. Spec: sections 5.1 to 5.6, 6.2, 6.3 and 6.4 (the check, `checks`, `ledger`,
`suppress`, `runner`, `cmd/floor`); section 4.1 (the internal test); sections 7.1, 7.2, 7.4 and
7.3's bullets on nested modules; section 8 (gofloor passes its own
`check`); section 14, "Where the rule runs" and "How the check learns what other modules import";
the crap design's sections 5.3 and 5.5 (an unused suppression under a check; a check not run after
one it lists). Choices V5 to V7, V9, V10, V12, V13, V16, V18, V20, V22, V24, V26, V27.

Task 7 builds the check with no row; task 8 turns the row on, and from its commit gofloor's own
`go tool floor check` runs `deadexport` on both of gofloor's modules.

### Task 7: The check `deadexport`

Spec: section 6.3, whole (the run's six steps; the scan's list and the root module's path in
`Shared`); section 5.5, the table and its two paragraphs; sections 5.1 (the note), 5.2 (the
message), 5.3 (an unused suppression), 5.4 (what stops it); section 6.2 (the command line, `-root`
in it, and the document it reads).

**Files:**
- Create: `internal/checks/deadexport.go` (`DeadExport`, `deadExport` and its parts, the reading of
  a run)
- Modify: `internal/checks/check.go` (`Shared.Imported`, `Shared.RootModule`, and `Shared`'s comment)
- Create: `internal/checks/testdata/deadexport/` (outputs that the program of tasks 3 to 5 printed,
  recorded once on this machine with `GOPROXY=off`: the documents of a module of two tag sets, and a
  failed load's standard error; the module's folder written in each as `{{dir}}`, which the test
  replaces with its own copy's folder, with `/` turned to the host's separator)
- Test: `internal/checks/deadexport_test.go`

**Interfaces:**
- Consumes: `tools.Pinned.BuildEmbedded`, `tools.Pinned.EmbeddedFolder`, `tools.Go.RunTool` (task 1);
  `repo.TagPlan.InEverySet` (task 2); `programs.DeadExport` (task 6); `suppress.Places`,
  `suppress.Place`; and, of package `checks`, `couldNotRun`, `indented` (`check.go`), `plural`
  (`build.go`), `moduleSlashPath`, `compareFindings`, `Printable`, `GoCommandText`.
- Produces: `var DeadExport = Check{Name: "deadexport", NeedsPackages: true, NeedsDependencies: true, After: []string{"build"}, Run: deadExport}`
  The check that no exported function or method that only its module can
  call is reached by none of the module's programs, tests and exported API (4).
  A failed or not run build stops it; it repairs nothing; it writes only its
  analysis program, built in the tools' folder (6.1, 6.3).
- Produces: `type Shared struct { Env []string; Exec tools.ExecFunc; Host repo.Platform; Dir string; Policy settings.Policy; OSV *osv.Loader; FloorJSON bool; Ledger *ledger.Ledger; Tools tools.Pinned; CacheDir string; VulnDB string; Now func() time.Time; Dates DateLookup; Imported map[string][]string; RootModule string }`
  As today, with Imported: for each module, by its Path, the import paths of
  its own internal packages that another module of the repository imports,
  which deadexport roots as API (4.2, item 4), none for a module with no
  entry; and RootModule: the root module's path, empty when its go.mod cannot
  be read, which deadexport passes as -root (6.2). The command fills both.
- Produces: `func deadExport(ctx context.Context, in Input) Result`
  Builds the analysis program, reads the places of deadexport's suppressions,
  runs the program once for each tag set with in's RootModule as -root and
  its imported packages as -api, keeps each finding that every set compiling
  its file reported, holds the suppressions against them, and gives the
  result of 5.5, the groups deadexport and nolintlint, and the note of 5.1
  (V5 to V7, V12, V13, V26).
- Produces: `type deadExportPlace struct { File string; Line, Col int; Name string }`
  A position in a run's document, JSON file, line, col, and name, which a
  finding has and a judged position has not.
- Produces: `type deadExportDocument struct { Judged []deadExportPlace; Roots int; Findings []deadExportPlace }`
  One run's document (6.2), JSON judged, roots and findings.
- Produces: `func readDeadExportRun(command string, out tools.Output, dir string) (doc deadExportDocument, text []string, outside bool)`
  The document of one run, named command in the text, when it exited 0 with a
  document V16 accepts that names no file outside the module's folder dir,
  and nil text. Else the text says why the run could not run: how it ended,
  that its output is not a document gofloor reads, or each file outside (V9);
  outside is true when a finding's file is outside dir, which makes the
  check error whatever else stands (V9).
- Produces: `func deadExportCommand(set []string) string`
  A run's name in the text: "deadexport", then " -tags=" and the set joined
  by commas when the set is not empty (V6).

**Error surface** (the planner's audit of `deadExport`):

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| the program could not be had | expose | `error`, exit 2, the build's lines shown (5.5; V5) | `TestDeadExportWhenTheProgramCannotBeHad` |
| the suppressions could not be read | expose | `error`, as `lint` and `crap` give it | `TestDeadExportWhenTheSuppressionsCannotBeRead` |
| a run that could not run, beside a kept finding no suppression silences | aggregate | its lines beside the groups, and `FAIL` (5.5; 0.1 design, section 5, rule 10) | `TestARunThatCouldNotRunBesideAFinding` |
| a run that could not run, and no such finding | expose | `error`, even when a suppression silences a kept finding (5.5) | `TestARunThatCouldNotRunAlone` |
| a document that names a judged position outside the module, or cannot be read | aggregate | a run that could not run (V9) | `TestADocumentGofloorCannotRead` |
| a finding whose file is outside the module | expose | `error` whatever else stands, section 5.5's fourth cause (V9) | `TestADocumentGofloorCannotRead` |

Handlers callers must write: 0 (the runner and `report` handle every outcome as today).

**Delivers.** Task 7 delivers the check, tested without its row: each test places a fake program at
`EmbeddedFolder(g, programs.DeadExport())`, as lint's tests place golangci-lint, and a fake `Exec`
answers `go env GOROOT` and each run with a recorded document, and records each run's arguments. The
tests hold: one run for each tag set, with `-tags=<set>`, then `-root=<RootModule>` as `Shared` gives
it, then a module's `Imported` list as `-api`
flags, then `./...`; a finding kept only when every set that compiles its file reported it, through
`InEverySet` (trial 3's form, with the recorded documents); the judged functions counted once over
the sets; the message of "Fixed texts" at the function's position; a suppression at a kept finding's
line silences it, and one at a line with no kept finding, in a file whose compiling sets all ran, is
a finding of `nolintlint` under the check, only while the ledger holds that row; the note's forms of
V7, V12 and V13, the last with and without `Uncompiled`; and each row of the table above, with the
outcome of section 5.5's table and the text of "Fixed texts".

- [ ] **Step 1: Write the module of the recordings and the failing tests**

`internal/checks/testdata/deadexport/module/`, gofmt-clean: `go.mod` is `module example.com/twosets`,
an empty line, `go 1.26.0`; `main.go` is `package main`, the import of
`example.com/twosets/internal/greet` and `func main() { greet.Hello() }`; `main_e2e.go`, the same
behind `//go:build e2e` with `func init() { greet.Tagged() }` for `main`. In `internal/greet/`,
`greet.go` is `package greet` and, each after an empty line, `func Hello() {}`, `func Dead() {}` and
`func Tagged() {}`, names at 3:6, 5:6 and 7:6; `e2e.go` and `plain.go` are `//go:build e2e` and
`//go:build !e2e`, an empty line, `package greet`, an empty line, and `func E2EDead() {}` and
`func PlainDead() {}`, names at 5:6. The prototype reported `Dead`, `Tagged` and `PlainDead` with no
tag, and `E2EDead` and `Dead` with `e2e` (run on 2026-12-11; gofmt silent).

In `internal/checks/deadexport_test.go`, beside the package's `placeFile`, `sameResult`, `goMod`,
`input` and `dangling`:

```go
// dxInput is input, with the embedded ledger and RootModule example.com/twosets, on a copy of
// testdata/deadexport/module whose go.mod is goMod's for example.com/twosets, files written into it,
// and " //nolint:deadexport // r" appended to each line "<slash path>:<line>" of at.
func dxInput(t *testing.T, files map[string]string, at ...string) checks.Input
// dxRun places an empty file deadexport (.exe on Windows) at EmbeddedFolder(in.Go,
// programs.DeadExport()) of a floortest.ToolsDir, as lintCase places golangci-lint, runs DeadExport
// on in, go env GOROOT answered with a folder and each run by reply, and gives the runs' arguments.
func dxRun(t *testing.T, in checks.Input, reply func(args []string) tools.Output) (checks.Result, [][]string)
// dxReply answers -tags= with testdata/deadexport/none.json and -tags=e2e with e2e.json, exit 0, a
// JSON string "{{dir}}<rest>" written as the JSON string of filepath.Join(in.Module.Dir,
// filepath.FromSlash(<rest>)), and roots[i], when given, in place of set i's recorded roots.
func dxReply(t *testing.T, in checks.Input, roots ...int) func(args []string) tools.Output
// failing answers -tags=<set> with out, and any other run as reply does.
func failing(reply func([]string) tools.Output, set string, out tools.Output) func([]string) tools.Output
```

`dxLoad(t, in)` is `load.txt` as standard error, exit 1, `{{dir}}` written as `in.Module.Dir`;
`dxLoadText(t, in)`, that run's `Text`: `deadexport -tags=e2e exited with 1:`, then each line after
two spaces, through `checks.GoCommandText`; `dead(in, file, name)`, the finding of name at 5:6 of
file, a slash path; `unusedAt(in, file, line, col)`, the `nolintlint` finding of a `dxInput`
suppression; `allThree(in)`, the group `deadexport` of `E2EDead`, `Dead` and `PlainDead`. Below, `in`
is `dxInput`'s and `res(r)` is `dxRun(t, in, r)`'s result:

- `TestDeadExportRunsOncePerSet` (6.3; trial 3; V12): with `in.Imported =
  map[string][]string{".": {"example.com/twosets/internal/a", "example.com/twosets/internal/b"},
  "tools": {"example.com/twosets/tools/internal/c"}}`, the runs are `-tags=`, then `-tags=e2e`, each
  followed by `-root=example.com/twosets`, `-api=example.com/twosets/internal/a`,
  `-api=example.com/twosets/internal/b`, `./...`;
  `res(dxReply(t, in))` is `checks.Result{Outcome: checks.Fail, Note: "3 findings; 5 functions judged, 2 internal packages another module imports", Groups: []checks.Group{allThree(in)}}`:
  `e2e` does not report `Tagged`, and the four functions both sets judge count once. With
  `in.RootModule = "example.com/elsewhere"`, each run's second argument is
  `-root=example.com/elsewhere`: the check passes `Shared`'s value and reads no `go.mod` for it (V26).
- `TestTheNoteOfDeadexport` (5.1; V7, V13), `C` being `"; no program, test or API that this floor
  builds calls into this module"` and `F` `"3 findings; 5 functions judged"`: with
  `in.Tags.Uncompiled` 0, 1 and 2, `res(dxReply(t, in, 0, 0))`'s note is `F + C`,
  `F + C + " (1 file not compiled for linux/amd64)"` and `F + C + " (2 files not compiled for linux/amd64)"`;
  with 2, `res(dxReply(t, in, 0, 4))`'s is `F`; `res(failing(dxReply(t, in, 0), "e2e", dxLoad(t,
  in)))`'s is `"1 finding; 4 functions judged"`, without `C`, since `e2e`'s roots are not known.
  With `in.Tags = repo.TagPlan{Sets: [][]string{{}}}`, one path in `in.Imported["."]`, and the
  reply `{"judged":[<greet.go, 3, 6>],"roots":1,"findings":[]}`:
  `checks.Result{Outcome: checks.OK, Note: "1 function judged, 1 internal package another module imports"}`.
- `TestDeadexportSuppressions` (5.3): suppressions at `internal/greet/e2e.go:5`,
  `internal/greet/greet.go:5` and `internal/greet/plain.go:5` give
  `checks.Result{Outcome: checks.OK, Note: "5 functions judged"}`; with `internal/greet/greet.go:3`
  (called), `internal/greet/greet.go:7` (`Tagged`), `main.go:1` (no function) and
  `internal/greet/w_windows.go:1` added, the file `internal/greet/w_windows.go` being
  `package greet\n`, which no set compiles:
  `checks.Result{Outcome: checks.Fail, Note: "4 findings; 5 functions judged", Groups: []checks.Group{{Rule: "nolintlint", Count: 4, Findings: []checks.Finding{unusedAt(in, "internal/greet/greet.go", 3, 17), unusedAt(in, "internal/greet/greet.go", 7, 18), unusedAt(in, "internal/greet/w_windows.go", 1, 15), unusedAt(in, "main.go", 1, 14)}}}}`
  (the column 15 of `w_windows.go`: derived, not run).
- `TestNoUnusedSuppressionInAGeneratedFileOrWithNolintlintOff` (5.3): a suppression at
  `internal/greet/greet.go:3` with `in.Ledger = ledger.Embedded().Without("nolintlint")`, and the file
  `internal/greet/gen.go`, `"// Code generated by hand. DO NOT EDIT.\n\npackage greet //nolint:deadexport // r\n"`,
  each give `checks.Result{Outcome: checks.Fail, Note: "3 findings; 5 functions judged", Groups: []checks.Group{allThree(in)}}`.
- `TestNoUnusedSuppressionWhenTheCheckIsNotRun` (5.3, 5.4): on the module of `dxInput(t, nil,
  "internal/greet/greet.go:3")`, `runner.Run` of `checks.Check{Name: "build", StopNote: "the build
  failed", Run: <gives Fail>}` and `checks.DeadExport`, `Supported` the embedded ledger's,
  `checks.Shared{Ledger: ledger.Embedded(), Exec: e}`, `e` answering any go command with
  `"go version " + in.Go.Toolchain + " " + runtime.GOOS + "/" + runtime.GOARCH + "\n"` and failing `t`
  on another: the second result is `checks.Result{Outcome: checks.NotRun, Note: "the build failed"}`.
- `TestARunThatCouldNotRunBesideAFinding` (5.5): `res(failing(dxReply(t, in), "e2e", dxLoad(t, in)))`
  is `checks.Result{Outcome: checks.Fail, Note: "1 finding; 4 functions judged", Groups: []checks.Group{{Rule: "deadexport", Count: 1, Findings: []checks.Finding{dead(in, "internal/greet/plain.go", "PlainDead")}}}, Text: dxLoadText(t, in)}`,
  since `e2e` compiles `Dead`'s file. `TestASuppressionInAFileOfASetThatCouldNotRunIsNotJudged`
  (5.3): the same with suppressions at `internal/greet/greet.go:3` and `internal/greet/plain.go:3`,
  but the note `"2 findings; 4 functions judged"` and a second group, `{Rule: "nolintlint", Count: 1,
  Findings: []checks.Finding{unusedAt(in, "internal/greet/plain.go", 3, 15)}}`.
  `TestARunThatCouldNotRunAlone` (5.5; 5.3): suppressions at `internal/greet/plain.go:5` and `:3` give
  `checks.Result{Outcome: checks.Error, Note: "the analysis program could not run", Text: dxLoadText(t, in)}`.
- `TestADocumentGofloorCannotRead` (V9, V15, V16): set none answered by each output of the table
  below gives `Fail`, `Groups` exactly `[]checks.Group{{Rule: "deadexport", Count: 1, Findings:
  []checks.Finding{dead(in, "internal/greet/e2e.go", "E2EDead")}}}`, and `Text[0]` as given.
  `noneWith(t, in, f)` is none.json's reply decoded into `dxDoc`, `struct{ Judged []map[string]any;
  Roots any; Findings []map[string]any; Extra any }` (JSON `judged`, `roots,omitempty`, `findings`,
  `extra,omitempty`), changed by `f` and encoded again:

| Output of set none | `Text[0]` |
| --- | --- |
| none.json twice; none.json then `0 findings\n`; nothing; `f` sets `d.Extra = 1`, `d.Roots = nil`, `d.Roots = -1`, `d.Findings[0]["file"] = "internal/greet/greet.go"`, `d.Judged[0]["line"] = 0`, or `d.Findings[0]["name"] = ""` | `deadexport printed what gofloor cannot read:` |
| `f` sets `d.Judged[0]["file"] = filepath.Join(t.TempDir(), "x.go")` | `deadexport reported a file outside the module:`, `Text[1]` that file after two spaces |
| none.json with `Code: 1`; `tools.Output{Code: 2, Stderr: "flag provided but not defined: -x\n"}` | `deadexport exited with 1:`; `deadexport exited with 2:` |
| `tools.Output{Code: -1, Err: errors.New("signal: killed")}` | `deadexport could not start or was stopped: signal: killed` |

  Then a finding outside the module, section 5.5's fourth cause of `error` (V9): set none answered
  by `noneWith` with `f` setting `d.Findings[0]["file"] = filepath.Join(t.TempDir(), "x.go")` gives
  `checks.Result{Outcome: checks.Error, Note: "the analysis program could not run", Text: []string{"deadexport reported a file outside the module:", "  " + checks.Printable(<that file>)}}`,
  no group, though `e2e` keeps `E2EDead` (derived, not run).

- `TestDeadExportWhenTheProgramCannotBeHad` (V5): with `in.Tools = tools.Pinned{Err:
  errors.New("neither $XDG_CACHE_HOME nor $HOME are defined")}` and an `Exec` that fails `t`,
  `checks.DeadExport.Run` gives `checks.Result{Outcome: checks.Error, Note: "the analysis program could not be had", Text: []string{"deadexport could not be had: gofloor has no cache folder: neither $XDG_CACHE_HOME nor $HOME are defined"}}`;
  with `tools.Pinned{Dir: floortest.ToolsDir(t)}`, no file placed, and an `Exec` that answers
  `tools.Output{Code: 1, Stderr: "boom\n"}`, the same note and
  `Text: []string{"deadexport could not be built with " + in.Go.Toolchain, "  boom"}`.
- `TestDeadExportWhenTheSuppressionsCannotBeRead`: with `in := dangling(t, "b.go")` and `_, err :=
  suppress.Places(in.Module, "deadexport")`, `dxRun` starts no run and gives
  `checks.Result{Outcome: checks.Error, Note: "the suppressions could not be read", Text: []string{checks.Printable(err.Error())}}`.

- [ ] **Step 2: Run the tests to see them fail**

Run: `go vet ./internal/checks`. Expected (not run): `undefined: checks.DeadExport`.

- [ ] **Step 3: Record `none.json`, `e2e.json` and `load.txt` in `internal/checks/testdata/deadexport/`**

Once, `<s>` a folder outside the repository: in `deadexport/`, `env GOPROXY=off
GOFLAGS=-mod=readonly go build -o <s>/deadexport .`; copy step 1's module to `<s>/twosets` and run
there, after `env GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOWORK=off
GOFLAGS=-buildvcs=false`, `<s>/deadexport -tags= -root=example.com/twosets ./...` and
`<s>/deadexport -tags=e2e -root=example.com/twosets ./...`,
standard output to `none.json` and `e2e.json`, exit 0; then the `e2e` run again, with
`internal/greet/broken.go` (`package greet`, an empty line, `func Broken() int { return missing() }`)
in the copy, standard error to `load.txt`, exit 1. Write `{{dir}}` for `<s>/twosets` in the three;
remove `<s>`. Expected (not run with the program): step 1's findings, `roots` positive, and the
prototype's `{{dir}}/internal/greet/broken.go:3:28: undefined: missing`.

- [ ] **Step 4: `Shared.Imported` and `Shared.RootModule` in `check.go`, and the check in
`internal/checks/deadexport.go`**

`Shared` gains `Imported map[string][]string` and `RootModule string`, last; `deadexport.go` holds the six names; each with
its comment from the Interfaces block. `deadExport`'s steps, in this order (6.3):

1. `in.Tools.BuildEmbedded(ctx, in.Go, programs.DeadExport())`; an error ends the check: `Error`,
   note `the analysis program could not be had`, `Text` `GoCommandText` of its lines (V5).
2. `suppress.Places(in.Module, "deadexport")`; an error ends it: `Error`, note
   `the suppressions could not be read`, `Text` `[]string{Printable(err.Error())}`.
3. For each set, whatever the others gave, `in.Go.RunTool(ctx, file, "-tags="+strings.Join(set,
   ","), "-root="+in.RootModule, <"-api="+p for each p of in.Imported[in.Module.Path]>..., "./...")`, named
   `deadExportCommand(set)`. A `RunTool` error gives the text `<command> could not start or was
   stopped: <its first line>` and its other lines; else `readDeadExportRun(command, out,
   in.Module.Dir)`. A text, through `GoCommandText`, waits for step 6, and an `outside` true is
   kept for it; else the set ran: keep its judged and reported positions by slash path, line and
   column, and whether `roots` was 0.
4. A reported position is kept when `in.Tags.InEverySet(path, func(i int) bool { return ran[i] &&
   reported[i][at] })`: a finding at the document's place, with "Fixed texts"' message.
5. A place at a kept finding's line in its file silences it. A place with none, when
   `in.Tags.InEverySet(path, func(i int) bool { return ran[i] })` and `in.Ledger.Row("nolintlint")`
   finds the row, is a finding of `nolintlint` at the place, with "Fixed texts"' message.
6. The groups `deadexport`, the kept findings not silenced, and `nolintlint`, each sorted by
   `compareFindings`, nil when empty. A finding outside the module in some run (`outside`):
   `Error`, note `the analysis program could not run`, the runs' texts, no group, whatever else
   stands (V9); else a `deadexport` group: `Fail`, `Text` the runs' texts; else a run's text:
   `Error`, note `the analysis program could not run`, those texts, no group; else a `nolintlint`
   group: `Fail`; else `OK`. `Fail` and `OK` take the note.

`deadExportNote(findings, judged, imported, uncompiled int, noRoot bool) string` writes "Fixed
texts"' note from both groups' findings, the positions the sets that ran judged, each once, the
module's `Imported` list's length, `in.Tags.Uncompiled` (written only with noRoot), and noRoot:
every set ran and printed `roots` 0 (V13). No function reaches 30 branches (AGENTS.md).

`readDeadExportRun`: a `Code` other than 0 gives `couldNotRun(command, out).Text`. Else a
`json.Decoder` with `DisallowUnknownFields` decodes into a local struct of three pointer fields, so
that a missing field is told from a zero, and `dec.Token()` must then give `io.EOF`; that or V16
failing gives `command + " printed what gofloor cannot read:"` and `indented(out.Printed())`. Files
of either list outside `dir` by `moduleSlashPath` give
`command + " reported a file outside the module:"`, then each once, sorted, after two spaces;
`outside` is true when one of them is a finding's (V9).

- [ ] **Step 5: Run the tests to see them pass**

Run: `go test ./internal/checks`, then `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./internal/checks`.
Expected (not run): `ok  	github.com/nzneit/gofloor/internal/checks` from both.

- [ ] **Step 6: Run the gate**

The gate's form 1, then the copy's command if `deadexport/` changed, then forms 2 to 4 (Global
Constraints), with no `deadexport` line yet. Form 2's `crap` judges `deadexport.go`; one it
refuses gets tests or a split.

- [ ] **Step 7: Commit**

Message: `Add the check deadexport, which judges one run of gofloor's analysis program for each tag set, before its ledger row`,
then the error-surface table above (README, "Commits"). Add, in `internal/checks/`, `check.go`,
`deadexport.go`, `deadexport_test.go` and `testdata/deadexport`.

### Task 8: The row, its fixture, eight checks, and the imports in the command

Spec: section 7.1 (the row), 7.2 (its three proofs), 7.4 (the existing fixtures); section 5.3 (the
name in `suppress`; the count of suppressions); section 5.4 (`check deadexport` runs `build` first; a
failed `compromised` does not stop it); section 6.3, the scan's list and the root module's path;
section 4.1, the internal test; section 6.4; section 8, "gofloor". The tests of the scan are section
7.3's bullets on trial 2 and on a nested module in the root's `internal/` folder; Review Focus 6.

**Files:**
- Modify: `internal/ledger/ledger.json` (the row of "Fixed texts", after the rows of `lint`; its
  evidence cells hold V24's sentence until task 10)
- Modify: `internal/ledger/ledger_test.go` (the rules' list; the row names `gofloor`; its cells are
  `crap`'s three)
- Modify: `docs/ledger.md` (written by the document test's `-update`)
- Modify: `internal/checks/registry.go` (`All`)
- Modify: `internal/checks/registry_test.go`
- Modify: `internal/checks/build.go` (`Build`'s comment names `deadexport` among the checks its
  FAIL stops)
- Modify: `internal/suppress/judge.go` (`newJudge`)
- Modify: `internal/suppress/judge_test.go` (`TestTheNameDeadexportWithTheRowOnAndOff`)
- Modify: `cmd/floor/run.go` (`runCheck` fills `Shared.Imported` and `Shared.RootModule`; `run`'s
  comment on what gofloor writes names the program)
- Modify: `cmd/floor/main.go` (the package comment on what gofloor writes names the program)
- Modify: `cmd/floor/main_test.go` (`builtTools` builds the program, V22)
- Modify: `cmd/floor/run_test.go` (the clean module's `deadexport` line; `Valid checks:`; the
  off-target Result line of `TestTheReproduceLineCannotForgeTheResultLine`)
- Modify: `cmd/floor/proofs_test.go`, `cmd/floor/init_test.go`, `cmd/floor/pin_test.go`,
  `cmd/floor/live_test.go` (the eight names)
- Modify: `cmd/floor/compromised_test.go` (the eight names; `deadexport` runs and passes beside a
  failed `compromised`)
- Create: `testdata/fixtures/deadexport/` (section 7.2: A's module, `example.com/deadexport`, with
  `main.go`, `internal/greet/greet.go` and `internal/greet/greet_test.go`, `go 1.26.0`)
- Create: `testdata/fixtures/deadexport-nested/` (trial 2: a root module with a program, an
  internal package its program calls, and an internal package only the nested module `tools/`
  calls)
- Create: `testdata/fixtures/deadexport-internal-nested/` (section 7.3, the exact test of section
  4.1: the nested module `internal/x`, whose package `x` holds a function its test calls and one
  nothing calls, and whose package `shared` holds a function only the root module's program calls)
- Create: `cmd/floor/deadexport_imports_test.go`

**Interfaces:**
- Consumes: `checks.DeadExport`, `checks.Shared.Imported`, `checks.Shared.RootModule` (task 7);
  `repo.InternalImports` (task 2); `floortest.WriteModule`, `floortest.GoLines`, `filePos`
  (`crap_rule_test.go`);
  `programs.DeadExport` (task 6); `tools.Pinned.BuildEmbedded` (task 1); `runFloor`, `lineOf`,
  `lineReads`, `blockOf`, `lastLine`, `ranAndPassed` (cmd/floor's tests).
- Produces: `func All() []Check`
  tidy, compromised, build, lint, deadexport, vulnerabilities, test and crap:
  the order of section 5, deadexport after lint (the deadexport design's D2)
  and crap after test (the crap design's 6.4).
- Produces: `func newJudge(l *ledger.Ledger) (*judge, error)`
  As today, and deadexport is a rule while l holds a row whose check is
  deadexport, as crap is (5.3).
- Produces: `func runCheck(ctx context.Context, inv invocation, header report.Header, r *repo.Repo, policy settings.Policy, selected []checks.Check) int`
  As today, and the Shared its checks get holds repo.InternalImports(r), read
  after the count of suppressions, and the root module's path, the GoMod.Module
  of r.Modules[0] when its go.mod reads (V10, V26).
- Produces: `func builtTools(t *testing.T) string`
  The folder of the pinned tools and of the analysis program, built once for
  the test process under the toolchain under test (V22).

**Error surface** (the planner's audit of `runCheck`'s fill of `RootModule`):

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| the root module's `go.mod` cannot be read, so its path is not known | expose | `RootModule` stays empty; the program refuses `-root=` with exit 2, so each module's `deadexport` is `error`, never `ok` (V26) | `TestDeadexportWithNoRootModulePath` |

Handlers callers must write: 0 (the check reads the exit as a run that could not run, task 7).

**Delivers.** Task 8 delivers the row on, and gofloor's own `check` passes with it (section 8). The tests that
prove it: `TestEveryCheckHasItsRow` and `TestRegistry` with eight names, `deadexport` fifth, after
`lint`, and `check deadexport` selecting `build` and `deadexport`; `TestRowProofs` for the row (proof
1: exit 1, `deadexport (1): `, the reason, the fix and V20's lines; proof 2: `Result: PASS` with no
`deadexport` line) and, with `deadexport` on, proof 2 of every other row, which needs `deadexport`
to read `ok` on every row's fixture (section 7.4); `TestCheckOnTheCleanModule` with
`deadexport        ok` (proof 3); the name `deadexport` a rule with the row on and `NotARule` with
`Without("deadexport")`; the tests that list the checks; `compromised`'s fixture with
`deadexport` read `ok`; and `TestAnInternalPackageThatANestedModuleImportsIsAPI`, on
`deadexport-nested`: the root's `deadexport` line `ok` with the note
`1 function judged, 1 internal package another module imports`, the nested module's `ok`;
`TestANestedModuleInTheRootsInternalFolderIsJudged`, on `deadexport-internal-nested`: the nested
module's line `FAIL` with exactly the function that nothing calls and a note that counts one
internal package another module imports, the root's `ok`, which holds only when the command passes
the root's path as `-root` (section 4.1; T12); and `TestDeadexportWithNoRootModulePath` (Review
Focus 6). A fixture
of another row on which `deadexport` gives a finding or an error is a false finding that section 7.4
says none has: stop and report it.

- [ ] **Step 1: Write the failing tests**

`TestRegistry`: the lists of `All`, of `Enabled` without `build` and without `crap`, and of its
table's row with no names gain `"deadexport"` after `"lint"`; `Enabled(l.Without("deadexport"))`
names the seven others in order; the table gains `{checks.Enabled(l), []string{"deadexport"}, []string{"build", "deadexport"}, ""}` and
``{checks.Enabled(l.Without("deadexport")), []string{"deadexport"}, nil, `check "deadexport" is switched off in this ledger`}``.
`ledger_test.go`: `TestEmbeddedParses`' list gains `"deadexport"` after `"usetesting"`;
`TestEveryRowNamesAKnownTool`'s `fixed`, `"deadexport": "gofloor"`; in `TestEveryRowHasEvidence`
`case "crap":` becomes `case "crap", "deadexport":`. `judge_test.go`: `TestTheNameDeadexportWithTheRowOnAndOff`
is `TestTheNameCrapWithTheRowOnAndOff` with each `crap` written `deadexport`, citing section 5.3.

`cmd/floor`: `TestCheckOnTheCleanModule` adds `"\ndeadexport        ok"` (proof 3);
`TestTheCompromisedFixtureFailsCompromisedAlone` fails unless `ranAndPassed(out, "deadexport")`
(5.4); in `TestNestedModules` the lines of the module `empty` gain
`deadexport        not run  0.0 s   no packages\n` after lint's; `deadexport` follows `lint` in
`Valid checks: ...` (`TestCommandLinesGofloorDoesNotAccept`, `TestInitTakesNoArgument`,
`TestTheModuleCanBePinned`), in `Result: ERROR (tidy, ..., crap)` (`TestALineOfManyTagsIsAnError`,
`TestRefusals`, `TestAToolchainThatCannotBeHad`, `TestAGoLineBelow117WithTheSetting`), and in the
lists of names of `TestALineOfManyTagsIsAnError`, `TestRefusals` and `TestLiveTheTyposquatIsReported`
(tag `live`). In `TestTheReproduceLineCannotForgeTheResultLine`, the want off the target for a
run of every check, `Result: ERROR (build, lint, vulnerabilities)`, becomes `Result: ERROR (build,
lint, deadexport, vulnerabilities)` (derived, not run). `deadexport` cannot load a package whose folder name holds a
line break either, and an `error` of build does not stop it. That branch runs only on the macOS
and Windows jobs, so the gate on Linux does not show it. `TestEveryCheckHasItsRow` and
`TestRowProofs` stay (V18; 7.4). In `cmd/floor/deadexport_imports_test.go`,
`TestAnInternalPackageThatANestedModuleImportsIsAPI` (4.2, item 4; 6.3; V10, V12) calls `t.Parallel()`, then `code, out := runFloor(t, floortest.Fixture(t,
"deadexport-nested"), ledger.Embedded(), floortest.Env(t), "check", "deadexport")`, and fails
unless `code` is 0, `lastLine(out)` is `Result: PASS`,
`lineReads(lineOf(blockOf(out, "."), "deadexport"), "deadexport", "ok", "1 function judged, 1 internal package another module imports")`
and `lineReads(lineOf(blockOf(out, "tools"), "deadexport"), "deadexport", "ok", "0 functions judged")`.
In the same file, each calling `t.Parallel()` first:

- `TestANestedModuleInTheRootsInternalFolderIsJudged` (4.1; 4.2, item 4; 6.3; 7.3; V26, V27):
  `code, out := runFloor(t, floortest.Fixture(t, "deadexport-internal-nested"), ledger.Embedded(),
  floortest.Env(t), "check", "deadexport")`; it fails unless `code` is 1,
  `lineReads(lineOf(blockOf(out, "internal/x"), "deadexport"), "deadexport", "FAIL", "1 finding; 2 functions judged, 1 internal package another module imports")`,
  `lineReads(lineOf(blockOf(out, "."), "deadexport"), "deadexport", "ok", "0 functions judged")`,
  `out` holds `filePos("internal/x/x.go", 8, 6)+"  Dead is dead: no program, test or exported API of this module reaches it"`,
  and `out` holds neither `"Live is dead"` nor `"Used is dead"`. The findings are T12's, with the
  prototype; the notes are derived, not run. With the nested module's own path as `-root`, its
  packages would read as API and its line `ok` (Run, T12).
- `TestDeadexportWithNoRootModulePath` (Review Focus 6; V26): `dir := floortest.WriteModule(t,
  map[string]string{"go.mod": "module example.com/r\n\ngo 1.26.0\n\ngo 1.27.0\n", "main.go":
  "package main\n\nfunc main() {}\n", "n/go.mod": "module example.com/r/n\n\n" +
  floortest.GoLines(t, "1.26.0"), "n/main.go": "package main\n\nfunc main() {}\n"})`, the root's
  `go.mod` refused for its second `go` line; `code, out := runFloor(t, dir, ledger.Embedded(),
  floortest.Env(t), "check", "deadexport")`; it fails unless `code` is 2,
  `lineReads(lineOf(blockOf(out, "n · "+floortest.Toolchain(t)), "deadexport"), "deadexport", "error", "the analysis program could not run")`
  and `out` holds `"deadexport: no root module path (-root)"` (derived, not run). The header names
  no toolchain when the root's `go.mod` cannot be read, so `n`'s block is headed with its own
  toolchain, the toolchain under test that `GoLines` gives it (Run, reader D: `n · go1.27.4`).

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/checks ./internal/ledger ./internal/suppress`, then `go test ./cmd/floor
-run 'TestCheckOnTheCleanModule|TestAnInternalPackage|TestANestedModule|TestDeadexportWithNoRoot'`.
Expected (not run): `All = [tidy
compromised build lint vulnerabilities test crap]`, `rules = [`, `the row on:`; `output lacks`, `code 2`, and `stat .: no such file or directory` from `floortest.Fixture` for
`deadexport-nested` and `deadexport-internal-nested`, which step 3 writes.

- [ ] **Step 3: Write the three fixtures**

`testdata/fixtures/deadexport/`, the spike's `dead-export` as it is (7.2), gofmt-formatted: `go.mod`,
`module example.com/deadexport`, an empty line, `go 1.26.0`; `main.go` imports `fmt`, an empty line,
`example.com/deadexport/internal/greet`, and `main` is `fmt.Println(greet.Greeting("floor"))`;
`internal/greet/greet.go` is `// Package greet builds the lines the program prints.`,
`package greet`, then `// Greeting returns the line the program prints.` over
`func Greeting(name string) string`, returning `"hello, " + name`, its name at 5:6, then
`// Farewell returns the line the program was meant to print on exit. Nothing` and
`// calls it: the call in main was forgotten.` over `func Farewell(name string) string`, returning
`"goodbye, " + name`, its name at 11:6; `internal/greet/greet_test.go`'s `TestGreeting` is
`if got := Greeting("floor"); got != "hello, floor" { t.Errorf("Greeting(%q) = %q, want %q", "floor", got, "hello, floor") }`.

`testdata/fixtures/deadexport-nested/` (trial 2): `go.mod`, `module example.com/deadexportnested`,
`go 1.26.0`; `main.go`'s `main` calls `used.Run()`; `internal/used/used.go` and
`internal/shared/shared.go` each hold a package comment and one function with a doc comment and an
empty body, `Run` and `Help`; `tools/go.mod`, `module example.com/deadexportnested/tools`,
`go 1.26.0`, `require example.com/deadexportnested v0.0.0`, `replace example.com/deadexportnested =>
../`; `tools/main.go`'s `main` calls `shared.Help()`. Both build, vet and pass `go mod tidy -diff`
under go1.27.3 and `GOPROXY=off`, and gofmt is silent (run on 2026-12-11).

`testdata/fixtures/deadexport-internal-nested/` (section 7.3; T12), gofmt-formatted, each file as
given, the parts apart by one empty line:

| File | Text |
| --- | --- |
| `go.mod` | `module example.com/internalnested`; `go 1.26.0`; `require example.com/internalnested/internal/x v0.0.0`; `replace example.com/internalnested/internal/x => ./internal/x` |
| `cmd/app/main.go` | `package main`; `import "example.com/internalnested/internal/x/shared"`; `func main() { shared.Used() }` |
| `internal/x/go.mod` | `module example.com/internalnested/internal/x`; `go 1.26.0` |
| `internal/x/x.go` | `// Package x holds a function its test calls and one that nothing calls.` over `package x`; `// Live is called by the test.` over `func Live() {}`, its name at 5:6; `// Dead is called by nothing.` over `func Dead() {}`, its name at 8:6 |
| `internal/x/x_test.go` | `package x`; `import "testing"`; `func TestLive(t *testing.T) { Live() }` |
| `internal/x/shared/shared.go` | `// Package shared holds the function that only the root module's program calls.` over `package shared`; `// Used is called only by the root module's program.` over `func Used() {}`, its name at 5:6 |

Both modules build, vet, pass `go mod tidy -diff` and their tests under go1.26.7 and go1.27.4, also
with `GOPROXY=off`, and gofmt is silent (Run, T12). The root needs no `go.sum`: its one requirement
is replaced by a folder.

- [ ] **Step 4: The row, eight checks, the name in `suppress`, and the imports in the command**

`ledger.json`, after `usetesting`, the last row of `lint`, in the file's form: "Fixed texts"' row,
its `"C"` written `\"C\"`, `expect` V20's two strings; `evidence`: `date` this task's commit's day;
`rollproof`, `commit` `1f30fae`, `toolchain` `toolchain go1.27.4`; `github/gh-actions-lock`, `commit`
`90ae563599cf303ff91eb5b46277ff04f5d2b4fc` (V24's `90ae563`, in full as the other rows have it),
`toolchain` `go 1.26.7`; each with `findings`, `read_sample` and `time`
`{"not_measured": "not measured: the evidence of this row is not taken yet"}` (V24).

Each with its interface comment: `All` returns `[]Check{Tidy, Compromised, Build, Lint, DeadExport,
Vulnerabilities, Test, Crap}`; `newJudge` sets `j.rules["deadexport"]` when
`l.HasCheck("deadexport")`, beside `crap`; `runCheck` gives `runner.Run` `s := shared(inv, policy,
r.Modules[0])` with `s.Imported = repo.InternalImports(r)`, after the count of suppressions, and
`s.RootModule = r.Modules[0].GoMod.Module` when `r.Modules[0].GoModErr` is nil (V26);
`builtTools` then returns the error of `tools.Pinned{Dir: dir}.BuildEmbedded(context.Background(),
tools.Go{Dir: dir, Toolchain: floortest.Toolchain(t), Env: env}, programs.DeadExport())`. In `run`'s
comment and `main.go`'s package comment, "the pinned tools, built there when a check first needs
them" becomes "the pinned tools and the analysis program of deadexport, each built there when a
check first needs it". Then `go test ./internal/ledger -run TestTheDocumentMatchesTheLedger
-update`: `git diff docs/ledger.md` adds `## deadexport` after `lint`'s table, of twelve columns.

- [ ] **Step 5: Run the tests to see them pass**

Run: `go test ./internal/checks ./internal/ledger ./internal/suppress ./cmd/floor`, then
`go vet -tags live ./cmd/floor`. Expected (not run): `ok` for each, `TestRowProofs/deadexport` among
them (on any other row's fixture a `deadexport` not `ok` is a false finding: stop and report it).

- [ ] **Step 6: Run the gate**

The gate (Global Constraints): form 2's `deadexport` lines of `.` and `deadexport` read `ok`,
and the count stays 2. A finding on gofloor's own code goes by a call or a deletion (section 8); one
in `deadexport/` is followed by the copy's command. The report gives both lines.

- [ ] **Step 7: Commit**

Message: `Add the ledger row deadexport with its fixtures, so that gofloor runs eight checks`, then
a blank line, `## Error surface`, this task's table and its Handlers line. Add `testdata/fixtures/deadexport`, `testdata/fixtures/deadexport-nested`,
`testdata/fixtures/deadexport-internal-nested`,
`docs/ledger.md`, `internal/ledger/ledger.json`, `internal/ledger/ledger_test.go`,
`internal/checks/registry.go`, `internal/checks/registry_test.go`, `internal/checks/build.go`,
`internal/suppress/judge.go`,
`internal/suppress/judge_test.go`, and in `cmd/floor/`, `run.go`, `main.go`, `main_test.go`,
`run_test.go`, `proofs_test.go`, `init_test.go`, `pin_test.go`, `live_test.go`, `compromised_test.go`
and `deadexport_imports_test.go`. Add too each file that step 6 changed to remove a finding, and,
when a file under `deadexport/` changed, it and `internal/programs/testdata/deadexport`.

## Alternatives considered

In `README.md`, under the same heading: `internal/checks`.
