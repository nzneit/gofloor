# Task 6: the copy, its hold, and the ledger's record of the program

Read `README.md` first. Spec: section 6.1, the bullets "Its source is data of gofloor's module",
"Versioned with gofloor" and "Held under the floor, by a test (D11)"; section 6.4, the last bullet;
section 9, "Sections 9.1 and 9.2"; D3 and D11; section 14, "How the program is held under the floor
(D11)"; trials 15, 20, 21 and 22, and the judge's T10. Choices V1, V2, V3, V19, V23, V26, and SPEC point
1. The program of tasks 3 to 5 is whole when this task starts; from its commit, a task that changes a
file under `deadexport/` runs the copy's command after the gate's form 1 and before its form 2
(Global Constraints, "Writes").

### Task 6: The copy, its hold, and the ledger's record of the program

Spec: as above; the 0.1 design's section 9.2 (`docs/ledger.md` held equal to the ledger).

**Files:**
- Create: `internal/programs/programs.go` (the package comment, the embed of `testdata/deadexport`,
  `DeadExport`)
- Create: `internal/programs/testdata/deadexport/` (the copy, as `TestTheCopyIsTheNestedModule
  -update` writes it: every file of `deadexport/`, `go.mod` and `go.sum` named `go.mod.txt` and
  `go.sum.txt`)
- Test: `internal/programs/programs_test.go`
- Modify: `internal/ledger/ledger.go` (`Program`; `Ledger.Programs`; `Without` clones it; the
  package comment names the programs)
- Modify: `internal/ledger/ledger.json` (`programs`, after `tools`)
- Modify: `internal/ledger/document.go` (the section `## Programs`)
- Test: `internal/ledger/ledger_test.go` (`TestTheProgramIsRecorded`; `Without` leaves `Programs`
  apart)
- Test: `internal/ledger/document_test.go` (the section, and its place after `## Tools`)
- Modify: `docs/ledger.md` (written by `go test ./internal/ledger -run TestTheDocumentMatchesTheLedger
  -update`)
- Modify: `cmd/floor/pin_test.go` (`TestTheModuleCanBePinned`: the zip holds the copy's `go.mod.txt`
  and `main.go`)

**Interfaces:**
- Consumes: `tools.Embedded`, `tools.Pinned.BuildEmbedded`, `tools.Go.RunTool` (task 1);
  `repo.ParseGoMod`, `repo.ToolchainOf`; `floortest.ModuleRoot`, `floortest.Toolchain`,
  `floortest.Env`, `floortest.ToolProxy`, `floortest.ToolsDir`, `floortest.WriteModule`; the nested
  module `deadexport/` (tasks 3 to 5).
- Produces: `module internal/programs`
  The source of the programs gofloor builds from its own module rather than
  pins, as data: one today, the analysis program of the check deadexport, a
  copy of the nested module deadexport/ that a test holds equal to it (D11).
  The Go command builds nothing under testdata, so gofloor's module stays on
  the standard library (6.1).
- Produces: `func DeadExport() tools.Embedded`
  The analysis program as tools builds it: Name "deadexport", Toolchain the
  go line of its go.mod.txt as a toolchain ("go1.26.0"), Source the copy's
  files. Panics when that go line does not read, which a test rules out.
- Produces: `type Program struct { Name, Module, Version, Toolchain string }`
  A program gofloor builds from its own source, not a pinned tool (the
  deadexport design, 6.1): its name, the module of the library it is built on
  and the version its go.mod requires, and its go line as a toolchain such as
  "go1.26.0". JSON names: name, module, version, toolchain.
- Produces: `type Ledger struct { SupportedGoReleases []string; Tools []Tool; Programs []Program; Rows []Row }`
  As today, with Programs, JSON programs, after Tools: the programs this
  version builds from its own source, which the table of tools does not list.
- Produces: `func (l *Ledger) Without(rule string) *Ledger`
  As today; the copy's Programs is a new slice too.
- Produces: `func (l *Ledger) Document() []byte`
  As today, with a section "## Programs" after "## Tools": one line for each
  program, as "Fixed texts" gives it (V19).

**Error surface** (the planner's audit of `DeadExport`):

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| the copy's `go.mod.txt` has no go line that reads | crash | only a mistake in gofloor makes it, as `ledger.Embedded` panics on a ledger that does not parse | `TestDeadExportIsTheCopy` |

Handlers callers must write: 0.

**Delivers.** Task 6 delivers the copy that an adopter's gofloor builds, the tests of D11 (b), and the ledger's
record of the program. `TestTheCopyIsTheNestedModule` compares the set of the copy's files and their
bytes with the nested module's, after the two renames, and names each file that differs and the
copy's command; with `-update` it removes the copy and writes it again. `TestTheCopyBuildsVetsAndPassesItsTests`,
under the toolchain under test and `floortest.ToolProxy` (Run, T1), builds `DeadExport()` with
`BuildEmbedded` into `floortest.ToolsDir`, runs the file with `RunTool` on a written module of trial
13's shape and reads `Farewell` from its document, then writes the copy with its module files
renamed into a temporary folder and runs `go vet ./...` and `go test ./...` there, each exit 0.
`TestDeadExportIsTheCopy` holds `DeadExport()`'s name, its toolchain `go1.26.0` and its root files.
`TestTheLedgerRecordsTheProgram` holds the ledger's record equal to the x/tools version and the go
line of `go.mod.txt`. `TestTheProgramIsCheckedUnderTheRootsToolchain` holds `go.mod.txt`'s
`toolchain` line equal to gofloor's `go.mod`'s (V1). `TestTheProofsFetchTheProgramsModules` is V23's
guard. The ledger's tests hold the record `deadexport`, `golang.org/x/tools`, `v0.53.0`, `go1.26.0`,
`Without`'s new slice, and the document's section; `pin_test.go` holds the module zip's contents
(trial 21).

- [ ] **Step 1: Write the failing tests**

`internal/programs/programs_test.go`, `package programs`, holds
`var update = flag.Bool("update", false, "write testdata/deadexport from the nested module deadexport/")`
and two helpers:

```go
// moduleFiles gives each regular file below dir by slash path, with its content; with renamed, a
// go.mod and a go.sum at dir's root are given as go.mod.txt and go.sum.txt (V2).
func moduleFiles(t *testing.T, dir string, renamed bool) map[string]string
// requirements gives the version of each module that the go.mod text at path requires, as
// go mod edit -json <path made absolute> prints them, run in t.TempDir() under
// floortest.Env(t, "GOTOOLCHAIN=local"); it reads a file of any name (run on 2026-12-11).
func requirements(t *testing.T, path string) map[string]string
```

- `TestTheCopyIsTheNestedModule`: `want := moduleFiles(t, <root>/deadexport, true)`. With `*update`
  it removes `testdata/deadexport`, writes each file of `want` there (folders 0o755, files 0o644)
  and returns. Else a name is in `differ` when `want` or `moduleFiles(t, <the copy>, false)` lacks
  it or their contents differ, and, `differ` sorted, `t.Fatalf("testdata/deadexport differs from
  deadexport/ in %s; write it with:\n  go test ./internal/programs -run TestTheCopyIsTheNestedModule -update", strings.Join(differ, ", "))`.
- `TestTheCopyBuildsVetsAndPassesItsTests`, with `env := floortest.Env(t, floortest.ToolProxy(t)...)`,
  `tc := floortest.Toolchain(t)` and `d := floortest.ToolsDir(t)`: `file, err :=
  tools.Pinned{Dir: d}.BuildEmbedded(t.Context(), tools.Go{Dir: d, Toolchain: tc, Env: env}, DeadExport())`;
  then `tools.Go{Dir: mod, Toolchain: tc, Env: env}.RunTool(t.Context(), file, "-tags=",
  "-root=example.com/deadexport", "./...")` (V26)
  on trial 13's module, which `floortest.WriteModule` writes: `go.mod` is
  `"module example.com/deadexport\n\n" + floortest.GoLines(t, "1.26.0")`; `main.go` prints
  `greet.Greeting("floor")`; `internal/greet/greet.go` declares `Greeting`, its name at 5:6, and
  `Farewell`, its name at 11:6 after a doc comment of two lines, each returning a line made from
  `name`; `internal/greet/greet_test.go`'s `TestGreeting` fails unless `Greeting("floor")` is
  `hello, floor`. It fails unless both errors are nil, `out.Code` is 0, and `out.Stdout` decodes into
  `struct{ Findings []struct{ Name string; Line, Col int } }` with exactly one finding,
  `{Farewell 11 6}`. Last, `os.CopyFS(work, DeadExport().Source)` into `work := t.TempDir()`,
  `go.mod.txt` and `go.sum.txt` renamed `go.mod` and `go.sum`, and `tools.Go{Dir: work, Toolchain:
  tc, Env: env}.Plain(t.Context(), args...)` must exit 0 for `vet ./...` and for `test ./...`, else
  `t.Errorf` with `out.Printed()`.
- `TestDeadExportIsTheCopy`: `e := DeadExport()` has `Name` `deadexport` and `Toolchain`
  `go1.26.0`; the files `fs.WalkDir(e.Source, ".")` gives, sorted, equal
  `slices.Sorted(maps.Keys(moduleFiles(t, <the copy>, false)))`, so that the embed left none out
  (V2), and hold `go.mod.txt`, `go.sum.txt` and `main.go`.
- `TestTheLedgerRecordsTheProgram`: `ledger.Embedded().Programs` equals `[]ledger.Program{{Name:
  "deadexport", Module: "golang.org/x/tools", Version: requirements(t, <go.mod.txt>)["golang.org/x/tools"], Toolchain: DeadExport().Toolchain}}`.
- `TestTheProgramIsCheckedUnderTheRootsToolchain`: by `repo.ParseGoMod`, the root's `go.mod` has a
  `Toolchain`, `go.mod.txt` has the same, and its `Go` is `1.26.0` (V1).
- `TestTheProofsFetchTheProgramsModules`: `cache` is what `go env GOMODCACHE` prints under
  `floortest.Env(t, "GOTOOLCHAIN=local")`; `fetched := requirements(t, <cache>/cache/download/golang.org/x/vuln/@v/<the
  ledger's govulncheck Version>.mod)`; `program := requirements(t, <go.mod.txt>)` has three entries,
  and for each `m` of `golang.org/x/tools`, `golang.org/x/mod` and `golang.org/x/sync`, unless
  `program[m] != "" && program[m] == fetched[m]`:
  `t.Errorf("go.mod.txt requires %s %q and govulncheck %s requires %q: the step \"Fetch the pinned tools' modules\" of .github/workflows/proofs.yml no longer brings the program's modules (SPEC point 1)", ...)`.

`internal/ledger`: `TestTheProgramIsRecorded` holds `Embedded().Programs` equal to
`[]Program{{Name: "deadexport", Module: "golang.org/x/tools", Version: "v0.53.0", Toolchain: "go1.26.0"}}`;
`TestRowAndWithout`, after its check of `Tools`, sets `off.Programs[0].Version = "changed"` and fails
unless `l.Programs[0].Version` is still `v0.53.0`; `TestTheDocumentListsThePrograms` (V19) fails
unless `Embedded().Document()` contains
`"with go1.26.0\n\n## Programs\n\n- deadexport, gofloor's own program, built from its embedded source on golang.org/x/tools v0.53.0 with go1.26.0\n\n## tidy\n"`.

`cmd/floor/pin_test.go`, `TestTheModuleCanBePinned`, after its loop over `names`: `t.Errorf` unless
`names` holds `prefix+"internal/programs/testdata/deadexport/go.mod.txt"` and the copy's `main.go`
(trial 21). The nested module is left out by `moduleZip`'s rule for a folder that holds a `go.mod`,
the Go command's own rule, so no assertion is written for it.

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/programs ./internal/ledger`, then `go test ./cmd/floor -run
TestTheModuleCanBePinned`. Expected (not run): the two packages do not build, `undefined:
DeadExport` and `undefined: Program`; `TestTheModuleCanBePinned` fails on the copy's `go.mod.txt`.

- [ ] **Step 3: Write `internal/programs/programs.go`, then the copy**

The package comment of the Interfaces block's `module internal/programs`; `//go:embed
testdata/deadexport`, with no `all:` prefix (V2), on an `embed.FS`; `func DeadExport() tools.Embedded`
with its interface comment: `fs.Sub` of the folder, its `go.mod.txt`, `repo.ParseGoMod`, then
`repo.ToolchainOf` of `Go`; an error or a false `ok` panics with
`programs: testdata/deadexport/go.mod.txt has no go line that reads: <cause>`. The embed needs a
file to compile, so copy `deadexport/main.go` into `internal/programs/testdata/deadexport/`, then run
the copy's command ("Fixed texts"), which removes the folder and writes it whole.

- [ ] **Step 4: The record in `internal/ledger`**

`ledger.go`: `type Program` with its interface comment and JSON names; `Ledger.Programs`, JSON
`programs`, after `Tools`, with the struct's comment gaining the Interfaces block's sentence;
`Without` sets `Programs: slices.Clone(l.Programs)` and its comment names Programs among the new
values; the package comment names "the programs it builds from its own source" after the tools it
pins. `ledger.json`: after `tools`, `"programs"`, a list of one object in the file's form:
`"name": "deadexport"`, `"module": "golang.org/x/tools"`, `"version": "v0.53.0"`,
`"toolchain": "go1.26.0"`. `document.go`: after the tools part, a part headed `## Programs`, built
as `## Tools` is, also when it has no line, one line for each program: `"- " + escape(p.Name) + ",
gofloor's own program, built from its embedded source on " + escape(p.Module) + " " +
escape(p.Version) + " with " + escape(p.Toolchain)`; `Document`'s comment names the programs. Run
`go test ./internal/ledger -run TestTheDocumentMatchesTheLedger -update`; `git diff docs/ledger.md`
adds, after the tools, `## Programs`, an empty line, the program's line and an empty line.

- [ ] **Step 5: Run the tests to see them pass**

Run: `go test ./internal/programs ./internal/ledger`, `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test
./internal/programs` and `go test ./cmd/floor -run TestTheModuleCanBePinned`. Expected (not run):
`ok` for each, under both toolchains (T1, T2).

- [ ] **Step 6: Run the gate**

The gate's form 1, then the copy's command, then forms 2 to 4 (Global Constraints). Form 1's
`git status --short` lists the copy among the task's files; form 4 reads its Go files, which
gofumpt formatted in `deadexport/`.

- [ ] **Step 7: Commit**

Message: `Embed a copy of the analysis program, held equal to the nested module, and record it in the ledger`,
then the error-surface table above (README, "Commits"). Add `internal/programs`, `docs/ledger.md`,
`cmd/floor/pin_test.go` and, in `internal/ledger/`, `ledger.go`, `ledger.json`, `document.go`,
`ledger_test.go` and `document_test.go`.

## Alternatives considered

In `README.md`, under the same heading: `internal/programs` and `internal/ledger`.
