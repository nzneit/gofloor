# gofloor: the check `deadexport`, Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** An eighth check, `deadexport`, after `lint`, refuses an exported function or method that
only its module can call and that none of its programs, tests or exported API reaches, by gofloor's
own analysis program, embedded, built in the cache folder and held equal to a nested module that
gofloor's floor checks; gofloor passes its own `check` with the row on.

**Architecture:** The program is the nested module `deadexport/` (tasks 3 to 5), on
golang.org/x/tools v0.53.0: one run loads one tag set, roots the analysis at section 4.2's roots,
and prints one JSON document. A copy of it under `internal/programs/testdata/` is embedded and held
equal to it by a test (task 6). `tools` gains a build of an embedded program and the run of a built
tool (task 1); `repo` gains the one test of "every tag set that compiles the file" and the scan of
import blocks (task 2). The check in `internal/checks` (task 7) runs the program once per tag set,
keeps what every compiling set reports, and holds the suppressions. The row, its fixtures, its
evidence and the documents follow (tasks 8 to 11).

**Tech Stack:** Go. gofloor's own module: standard library only. The program's module:
`golang.org/x/tools` v0.53.0 (`go/packages`, `go/ssa`, `go/callgraph/rta`), with
`golang.org/x/mod` v0.43.0 and `golang.org/x/sync` v0.25.0 through it.

**Spec:** `docs/specs/2026-12-09-dead-exports-design.md`, whose decisions D1 to D15 carry the
maintainer's word (2026-12-11; on 2026-12-12 D4 was amended, and "under `internal/`" in D6 was ruled
to mean the internal test of section 4.1), and which the maintainer approved as a whole on
2026-12-12 (`56339b6`). It amends `docs/specs/2026-11-18-gofloor-design.md`, "the 0.1
design"; "the crap design" is `docs/specs/2026-11-29-crap-check-design.md`. A bare section number is
the spec's. The plan cites the spec by section, decision or trial, not by line, and does not repeat
its reasoning. The plan's own decisions are V1 to V29 under "Choices the plan makes"; its trials are
T1 to T13 under "Trials of this plan". An executor reads the spec places a task names before starting
the task. Written on 2026-12-11 from 15:48 to 16:30 EST (read from `date`), on `main` at `8995ba6`;
at 19:00 EST, P1 and a coherence read were folded in. On 2026-12-12 from 22:00 to 22:18 EST, on the
branch `deadexport` at `56339b6`, the spec's corrections of that day (`7ce95cf`) and its approval
were carried in.

## Global Constraints

Every task's requirements include these. They are the crap plan's
(`docs/plans/2026-11-30-crap-check/`) brought to `8995ba6`, where pull request 11 made gofloor's own
floor run by `go tool floor`, with its own `floor.json` (profile `strict`) and workflows.

- **Before task 1 (P1), done.** The gate below failed at `8995ba6`, for a cause outside this plan:
  `vulnerabilities FAIL 6 past grace`, six advisories against the standard library of go1.27.4
  (GO-2026-7037, -7038, -7039, -7049, -7051, -7052), fixed in go1.27.5; the profile `strict` gives no
  grace (Run, T4). Every other line read `ok`. On 2026-12-11 the maintainer chose a commit of its
  own: pull request 13 raises the `toolchain` line of gofloor's `go.mod` to go1.27.5 and changes
  nothing else. On it, `go tool floor check` read `Result: PASS` with `vulnerabilities ok`, on this
  machine and in CI, and the six proofs jobs passed (Run, 2026-12-11). The maintainer merged it: it
  is `769bfcb` on `main`, and the branch `deadexport`, on which every task runs, holds it (Run,
  `git log`, 2026-12-12). A task that finds gofloor's `toolchain` line below go1.27.5 stops there
  (it fails closed).
- **Modules.** gofloor's module `github.com/nzneit/gofloor` stays on the standard library: its
  `go.mod` keeps `go 1.26.0`, its `toolchain` line (go1.27.5, from P1) and `tool
  github.com/nzneit/gofloor/cmd/floor`, and never gets a `require` line. The nested module
  `github.com/nzneit/gofloor/deadexport`, in `deadexport/` (V1), names `go 1.26.0`, the same
  `toolchain` line as gofloor's `go.mod`, `require golang.org/x/tools v0.53.0` and, indirect,
  `golang.org/x/mod v0.43.0` and `golang.org/x/sync v0.25.0`, and nothing else. Code in either
  module uses no standard-library API newer than Go 1.26 (`go vet`'s `stdversion`). The supported
  Go releases stay 1.26 and 1.27.
- **Target** (0.1 design, section 5, rule 5): the analysis is for `GOOS=linux`, `GOARCH=amd64`,
  `GOAMD64=v1`, `CGO_ENABLED=0` on every host. The program runs with what a pinned tool's run gets
  (`tools.Go.RunTool`, task 1); it is built with what a pinned tool's build gets, the host's system
  and cgo off, and `-mod=readonly` (section 6.1; V4).
- **Fixed words.** Check names `tidy`, `compromised`, `build`, `lint`, then, from task 8,
  `deadexport`, then `vulnerabilities`, `test`, `crap`: eight checks. Outcomes `ok`, `FAIL`, `gap`,
  `not run`, `error`, `unverified`. `deadexport` adds no not-run note and no gap. Every text the spec
  fixes is under "Fixed texts" below, once; a task cites it there and copies it exactly.
- **Writes.** gofloor writes what it writes at `8995ba6`, and in its tools' folder
  `deadexport@<hash>/<toolchain>-<os>-<arch>/` with the program's file and, while a build runs, a
  `build-*` folder (V4). The program writes nothing. The copy and `docs/ledger.md` are written only
  by their tests' `-update`, but for the copy's first file, which task 6 puts there by hand so that
  the embed compiles before the copy's command first runs. From task 6, when a task has changed a file under `deadexport/`, run
  the copy's command ("Fixed texts") after the gate's form 1, which may format or tidy files there,
  and before its form 2. Forms 2 and 3 fail while the module and its copy differ.
- **Commands you run.** Never `go env -w`, `go clean -modcache` or `go clean -cache`; never write in
  the module cache by hand; never set `GOOS` or `GOARCH` on `go run` or `go test`; never execute a
  binary built for another system; never `pkill -f`. Name only go1.26.0, go1.27.3, go1.27.4 and
  go1.27.5 (P1's release, on the machine) in `GOTOOLCHAIN`. No command holds `$(...)`.
- **The gate**, from the repository root, before each commit:
  1. `go tool floor fix`: exit 0, and then `git status --short` lists only the task's files and, in a
     checkout that holds it, `?? .superpowers/`, which no task adds.
  2. `go tool floor check`: exit 0, `Result: PASS` and `Suppressions in this repo: 2`. It reaches
     the network: the vulnerability database on every run, the OSV archive once a day, from task 3
     the nested module's modules, and from task 8 the program's first build.
  3. `env GOTOOLCHAIN=go1.26.0 go test ./...`: every package `ok`, as the proofs' 1.26 jobs run it.
  4. `gofmt -l cmd internal` prints nothing, as the proofs workflow checks.

  All four ran at `8995ba6` (T4, T5): form 1 exit 0 in 33 s; form 2 exit 1 in 316 s, P1's line
  alone failing, `test` 152.1 s, `crap` 129.1 s; form 3 exit 0 in 165 s; form 4 printed nothing. On P1's
  commit, form 2 read `Result: PASS` (Run, 2026-12-11). A run that exits 2 or prints no `Result:` line: stop and report, change no code (`AGENTS.md`). A
  failing line the task did not cause, such as a new advisory: stop and report; never suppress,
  never edit `floor.json`. From task 8 a `deadexport` finding on gofloor's own code is the task's to
  remove by a call or a deletion (section 8); a `crap` finding, by tests or a split (`AGENTS.md`).
- **No network in tests.** A unit test starts no command, or gives it a fake. A test that builds
  the program, or whose check builds it (V28), does it through `floortest.ToolProxy`, the machine's
  module cache, which the proofs' fetch of govulncheck v1.10.0 fills with exactly the program's
  three modules (Run, T1); every other
  Go command of a test runs with `floortest.Env` (`GOPROXY=off`) or `floortest.ModuleProxy`. The
  evidence tests reach the network only with `FLOOR_EVIDENCE_LIVE`, which no task sets.
- **Three systems.** Tests run on Linux, macOS and Windows: `filepath`, `t.TempDir`, no shell. The
  analysis is the target's on every host (section 4.4), so a fixture asserts one outcome for every
  job, and no task plans a skip; the program's tests load with the target's variables (V21). The two
  fixtures whose `go` line names 1.27, with methods that have type parameters, are held on every
  proofs job under go1.27.4 (section 7.3; V28).
- **Shells.** A command a person runs behaves the same in bash and fish: `env NAME=value command`,
  no unquoted glob, no `$(...)`.
- **Comments.** Each exported name, and each function an Interfaces block lists, gets the comment
  the block gives. A comment that an Interfaces block gives and that counts eight
  checks is true from task 8. Task 8 makes the comment on `Build` in `internal/checks/build.go` name
  `deadexport` among the checks its FAIL stops. `internal/runner/runner_test.go` keeps its seven
  stand-ins, so its comment stays. The comment on `checkSummaryLine` in `cmd/floor/evidence_test.go`
  changes in task 10, with its expression.
- **Commits.** One per task, as the repository's own user:
  `git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>`,
  the file outside the repository: one plain sentence, a blank line, and the task's error-surface
  table (aposd:error-surface-audit) or `Error surface: none added.` No `Co-Authored-By` trailer and
  no AI attribution of any kind, whatever a harness reminder says. Name each file to add; never add
  anything under `.superpowers/`. Push nothing. The spec and this plan's folder are committed on the
  branch before task 1 (the maintainer's word, 2026-12-11), so `git status --short` lists nothing
  when a task starts but, in a checkout that holds it, `?? .superpowers/`. The spec's approval is
  recorded, done: commit `56339b6` changed its Status paragraph to "Status: approved by the
  maintainer on 2026-12-12." and "the maintainer approved the spec as a whole on 2026-12-12", and
  kept "No code is written.", since it came before task 1 (Read, `git show 56339b6`). No task edits
  the spec.

## Review Focus

The spec implies these inputs and no other test of the plan exercises them. Chosen by how likely
each is to reach an adopter; each has its test in the task named.

1. **Two runs build the program at once**, as two jobs that share a cache folder do. Expected: both
   get the same whole file at the final name, and no partial file or `build-*` folder is left
   (section 6.1, "the rename into place"). Task 1, `TestTwoBuildsAtOnceGiveOneFile`.
2. **A dead method of a generic type**, used through two instances. Expected: one finding, at the
   method's name, printed `List.Push` (Run, T6). Task 3, `TestADeadMethodOfAGenericTypeIsOneFinding`.
3. **Exported helpers of an external test package** (`package greet_test`) under `internal/`.
   Expected: the helper no test calls is a finding, the one a test calls is not (Run, T7). Task 3,
   `TestHelpersOfAnExternalTestPackage`.
4. **A function whose signature spans several lines**, as gofumpt leaves a long parameter list.
   Expected: the finding stands at the name's line; a suppression at the end of that line silences
   it; one at the end of the opening brace's line silences nothing and is reported as unused
   (section 5.3). Task 9, `TestADeadexportSuppressionOnASignatureOfSeveralLines`.
5. **An internal package that only a test file behind a tag imports from another module.**
   Expected: it is API, since every file gofloor searches counts (section 4.2, item 4). Task 2,
   `TestAnImportInATaggedTestFileCounts`.
6. **The root module's path is not known**, as when the root's `go.mod` cannot be read and a
   nested module is checked. Expected: each run of the nested module gets `-root=` with no value,
   the program refuses it with exit 2, and the nested module's `deadexport` reads `error` with the
   note `the analysis program could not run`, never `ok` (section 6.2; V26). Task 8,
   `TestDeadexportWithNoRootModulePath`.

---

## File Structure

| Path | Responsibility | Task |
| --- | --- | --- |
| `internal/tools/embedded.go`, `embedded_test.go`, `testdata/hello/` | `Embedded`, `Pinned.BuildEmbedded`, `Pinned.EmbeddedFolder`; a program on the standard library for the tests | 1 |
| `internal/tools/pinned.go`, `pinned_test.go` | `Go.RunTool`, from which `Pinned.Run` takes its environment; `Pinned`'s comment | 1 |
| `internal/repo/tags.go`, `tags_test.go` | `TagPlan.InEverySet` | 2 |
| `internal/repo/imports.go`, `imports_test.go`, `isinternal_test.go` | `InternalImports`, the scan of import blocks; `isInternal`, the test of section 4.1 (V27) | 2 |
| `internal/checks/lint.go` | `keepUnused` asks `InEverySet` | 2 |
| `deadexport/go.mod`, `go.sum`, `main.go`, `load.go`, `candidates.go`, `roots.go`, and `main_test.go`, `module_test.go`, `candidates_test.go`, `roots_test.go` | the program: command line with `-root`, document, load, what is judged by the test of section 4.1, the roots of programs and tests | 3 |
| `deadexport/api.go`, `api_test.go` | the roots of the exported API and of the packages `-api` names | 4 |
| `deadexport/links.go`, `links_test.go`, `classes_test.go` | the roots the Go code does not show; section 4.5's classes | 5 |
| `internal/programs/programs.go`, `programs_test.go`, `testdata/deadexport/` | the copy, `DeadExport`, and the tests that hold it (D11) | 6 |
| `internal/ledger/ledger.go`, `ledger.json`, `document.go`, `ledger_test.go`, `document_test.go`; `docs/ledger.md` | `Program`, `Ledger.Programs` and the section `## Programs`; the row (8); its evidence (10) | 6, 8, 10 |
| `cmd/floor/pin_test.go` | the module zip holds the copy and not the nested module; eight names | 6, 8 |
| `internal/checks/deadexport.go`, `deadexport_test.go`, `testdata/deadexport/` | the check, and recorded outputs of the program | 7 |
| `internal/checks/check.go` | `Shared.Imported` and `Shared.RootModule` | 7 |
| `internal/checks/registry.go`, `registry_test.go`, `build.go` | `All` gives eight checks, `deadexport` after `lint`; `Build`'s comment names `deadexport` among the checks its FAIL stops | 8 |
| `internal/suppress/judge.go`, `judge_test.go` | the name `deadexport` while the ledger holds its row | 8 |
| `cmd/floor/run.go`, `main.go`, `main_test.go` and the tests that list the checks | the imports and the root module's path reach the check; the comments on what gofloor writes; `builtTools` builds the program | 8 |
| `testdata/fixtures/deadexport/`, `deadexport-nested/`, `deadexport-internal-nested/`, `cmd/floor/deadexport_imports_test.go` | the row's fixture; a nested module's import of the root's internal package; a nested module in the root's `internal/` folder; a root module's path that is not known | 8 |
| `testdata/fixtures/deadexport-*/` (ten), `cmd/floor/deadexport_rule_test.go` | the fixtures of section 7.3 that need gofloor's side, two of them under go1.27.4 (V28) | 9, D16 |
| `cmd/floor/evidence_test.go`, `docs/evidence/template.md` | the row's evidence, and the template's place for it | 10 |
| `README.md`, `docs/specs/2026-11-18-gofloor-design.md` | the places of section 9 | 11 |

The program is cut by what each file hides: `main.go` the command line and the document, `load.go`
the load and the SSA build, `candidates.go` section 4.1, `roots.go` section 4.2's composition and
items 1 and 2, `api.go` items 3 and 4, `links.go` item 5. `programs` imports `tools` and `repo`;
`checks` imports `programs`; `tools`, `repo` and `ledger` import nothing new.

## Alternatives considered

### internal/tools

The spec's section 14 weighs the tool (D3) and sketches C2's call; that part is copied below
unchanged, with its own criteria. The shape of the operations is the plan's, weighed after it.

#### The tool (the spec's section 14, copied unchanged)

Common case: the check has a module and one tag set, and wants the exported functions under
`internal/` or in `main` that nothing in the repository can call.

**A. Pin `cmd/deadcode`**

- a third row of the table of tools: `golang.org/x/tools/cmd/deadcode` v0.53.0, toolchain go1.26.0
- `deadcode -test -json -tags=<set> ./...`; gofloor filters the JSON by section 4.1, and drops what
  section 4.2's items 3 to 5 would reach by a coarse filter of packages

```go
out, err := in.Tools.Run(ctx, in.Go, deadcode, "-test", "-json", "-tags="+set, "./...")
// exit 1 with "deadcode: no main packages" on standard error: a library with no test
```

**B. x/tools in gofloor's own module**

- `require golang.org/x/tools v0.53.0` in gofloor's `go.mod`; a package `internal/deadexport` that
  loads, builds SSA and runs RTA in gofloor's own process

```go
findings, err := deadexport.Judge(in.Module, set, root, api) // in the check; no tool to build
```

**C1. gofloor's own program, a nested module pinned as a tool** (the first draft's pick)

- the nested module `deadexport/`, pinned in the table of tools; the interface of section 6.2

```go
out, err := in.Tools.Run(ctx, in.Go, program, append([]string{"-tags=" + set, "-root=" + root}, apiFlags...)...)
```

**C2. The same program embedded in gofloor and built from the cache folder** (chosen, D3)

- its source is a folder under `testdata` of a gofloor package, with `go.mod.txt` and `go.sum.txt`,
  embedded (trials 20 and 21); gofloor writes it into its cache folder and runs `go build` there
  (trial 22); the interface of section 6.2

```go
file, err := tools.BuildEmbedded(ctx, in.Go, in.Tools.Dir, program) // in the check; then run it as any tool
```

**D. An analysis of gofloor's own on the standard library**

- `go list -json -deps -test`, `go/types` with an importer of its own, and a call graph over the
  syntax trees

| Criterion | A | B | C1 | C2 | D |
|---|---|---|---|---|---|
| Roots of section 4.2 | No: fixed to programs and tests | Yes | Yes | Yes | Yes |
| gofloor's module stays on the standard library (0.1 design, 4.1) | Yes | No | Yes | Yes | Yes |
| The analysis is fixed by gofloor's version | Yes | No: the adopter's graph chooses x/tools (trial 14) | Yes | Yes | Yes |
| Build path | mechanic 1, as is | none | mechanic 1, as is | a new one: write, then `go build` (trials 20 to 22) | none |
| gofloor's own job `floor` runs what an adopter runs | Yes | Yes | Yes once the program's tag exists; before it, `deadexport` is `error`; a build from the working tree instead runs what no adopter runs (section 12) | Yes | Yes |
| A change of the rule | upstream's | one pull request | a tag of the program on its own commit, then a pull request that pins it | one pull request | one pull request |
| Telemetry and a child process | Yes, as govulncheck already (telemetry: trial 19; the child: Read) | No | No | No | No |
| The program's code under gofloor's own floor | - | Yes | Yes | By a test (D11): under (b) the nested module is checked, under (a) a test runs `check` on the copy | Yes |
| The program's dependencies under `compromised` and `vulnerabilities` | No, as golangci-lint's | Yes, as gofloor's own | Yes, in gofloor's own floor | Under D11 (b) yes, in gofloor's own floor; under (a) against fixed data only | - |
| A changed hash of a dependency stops the build | the checksum database alone (the module's own `go.sum` is not read: Run, reader) | the adopter's `go.sum` | the checksum database alone (the module's own `go.sum` is not read: Run, reader) | Yes: the shipped `go.sum` (Run, judge, T10) | - |
| Code to write and keep | a filter | a package | a module | a module kept as data, and a build path | a loader and a call graph |
| Cold build | 26 CPU-s (trial 17) | in gofloor's own build | 14.5 CPU-s (trial 17) | 14.5 CPU-s | none |

Pick: C2.

Losers: A, because it exists only with D4's "programs and tests only", and its fixed roots leave
false findings that only a filter can remove, and the filter removes the true ones too (trial 6). B,
because the adopter's module graph would choose the x/tools that gofloor runs (trial 14). C1,
because gofloor's own job cannot have a pinned version before its tag exists, so every change of the
program needs a tagged commit of its own first, or that job must run what no adopter runs (section
12); it is the runner-up, and the better choice if keeping mechanic 1 unchanged and the program
under gofloor's own floor matter more than one pull request per change. D, because it rebuilds what
x/tools already gives, with the most risk.

#### The operations of `tools` (the plan's)

Common case: the check has a module's Go command and wants the analysis program built for it, then
run once for each tag set with what a pinned tool's run gets.

**A. A build that gives the file, and a run of a built file** (the spec's sketch, on `Pinned`)

- `type Embedded struct { Name, Toolchain string; Source fs.FS }`
- `func (p Pinned) BuildEmbedded(ctx context.Context, g Go, e Embedded) (string, error)`
- `func (p Pinned) EmbeddedFolder(g Go, e Embedded) string`
- `func (g Go) RunTool(ctx context.Context, file string, args ...string) (Output, error)`

```go
file, err := in.Tools.BuildEmbedded(ctx, in.Go, programs.DeadExport()) // in the check, first
if err != nil {
	return Result{Outcome: Error, Note: "the analysis program could not be had", Text: lines(err)}
}

out, err := in.Go.RunTool(ctx, file, args...) // in the check, once for each tag set

_, err := tools.Pinned{Dir: dir}.BuildEmbedded(ctx, g, programs.DeadExport()) // in builtTools
```

**B. One call that builds when it must, then runs**

- `func (p Pinned) RunEmbedded(ctx context.Context, g Go, e Embedded, args ...string) (Output, error)`

```go
out, err := in.Tools.RunEmbedded(ctx, in.Go, programs.DeadExport(), args...) // each set; the first builds
```

**C. The program as a row of the table of tools** (expected to lose)

- `ledger.Tool` gains `Embedded bool`; `Pinned.Run` finds the source of a tool so marked by its name

```go
out, err := in.Tools.Run(ctx, in.Go, tool, args...) // as lint does; tools holds a table of sources
```

Third design: not needed; option A asks the check for one build and one call for each set.

| Criterion | A | B | C |
|---|---|---|---|
| Ease of use for the common caller | One build, then one call per set; which call failed tells "could not be had" from "could not run" | One call per set; both causes in one error | As lint |
| Interface size | 1 type, 3 operations | 1 type, 1 operation, and the folder the tests need | 1 field of `ledger.Tool` |
| Generality | Any embedded program; `RunTool` runs any built tool, and `Run` uses it | Embedded programs only | Every tool; but a JSON ledger cannot hold a source |
| Information hidden | The folder's rules and name, the write, the build and the rename stay in `tools` | The same, and the build's moment | The same; but `tools` maps names to sources, and `ledger` lists what is no pinned module |
| Implementation simplicity | `Build`'s steps with a write and `go build` in place of `go install`; `Run`'s environment moved into `RunTool` | The same, behind one call | `go install` cannot build it, so `Run` gains a second path |
| Efficiency | One hash of the source for each module | A look at the folder for each set | As B |

Pick: A.

Losers: B, because the check would have the program only at its first run, after the
suppressions, where section 6.3 has it first, and a failed build would read as one set's run.
Losers: C, because section 6.1 keeps the program out of the table of tools, and the ledger file
cannot hold its source.

Canary kept: 2: `EmbeddedFolder`'s comment names the folder's layout, which section 6.1 fixes and an
adopter meets in the cache folder; no design without it gives a test the place of a fake program.

### deadexport (the nested module)

The spec's section 14 weighs the program's interface; copied below unchanged. Its parts behind that
interface (`run`, `load`, `analysis` and the roots) are body; task 3 fixes them for tasks 4 and 5.
Canary kept: 4: the comment of `candidates` states section 4.1's conditions, one rule the spec fixes;
a split would spread that rule over operations that no caller wants apart.

#### The program's interface (the spec's section 14, copied unchanged)

Common case: the check runs the program once per tag set and keeps what every compiling set
reports.

**A. deadcode's JSON, filtered by gofloor**

- the program prints every unreachable function of the module in deadcode's schema; gofloor applies
  section 4.1, from the package name, the path and the receiver

**B. The whole rule in the program, one tag set per run** (recommended; section 6.2)

- the program prints only the judged findings, with `judged` and `roots`; gofloor combines the sets
  and holds the suppressions

**C. The program runs every set and combines them**

- the program takes every set, sees which files each set compiled, and prints the kept findings

| Criterion | A | B | C |
|---|---|---|---|
| Where the rule lives | split: the roots in the program, the filter in gofloor | the program | the program |
| Combination of tag sets | gofloor | gofloor, in the function `lint` shares | the program, a second copy of G1's form |
| The suppression's judgement | gofloor | gofloor | gofloor, after the program |
| Data gofloor must read | every unreachable function, with its receiver | the findings | the findings |

Pick: B.

Losers: A, because what is judged would be decided in two places. C, because the form of G1 would
then be written twice, once for `lint` and once in the program.

### internal/programs

The spec's section 14 weighs how the program is held under the floor (D11); copied below unchanged.
Where the copy lives and how it is handed to `tools` is the plan's, weighed after it.

#### How the program is held under the floor (D11) (the spec's section 14, copied unchanged)

Common case: a pull request changes the program, and its code and its dependencies must meet the
floor as every module of gofloor's repository does.

**A. A test writes the embedded copy out and runs `check` on it**, as the harness runs a fixture.

**B. A real nested module, with the embedded copy held equal to it by a test** (chosen, D11), as
`docs/ledger.md` is held equal to the ledger.

| Criterion | A | B |
|---|---|---|
| Copies of the program in the repository | one | two, held equal by a test |
| Its code under `tidy`, `build`, the lint rows, `deadexport`, `test` and `crap` | Yes, in each of the six proof jobs | Yes, in gofloor's own job `floor` |
| x/tools, x/mod and x/sync under `vulnerabilities` and `compromised` | against the harness's fixed data only | against the live sources, daily, in gofloor's own scan |
| Cost per pull request | a whole `check` in each proof job | none beyond gofloor's own `check` |
| Tried | No | No |

Pick: B.

Losers: A, because x/tools would never be scanned against the live sources, and each proof job would
pay a whole `check`.

#### Where the copy lives (the plan's)

Common case: the check, and the suite's `builtTools`, want the program's source in the form `tools`
builds.

**A. A package of its own**

- `internal/programs`, holding `testdata/deadexport/`; `func DeadExport() tools.Embedded`

```go
file, err := in.Tools.BuildEmbedded(ctx, in.Go, programs.DeadExport()) // in the check

_, err := tools.Pinned{Dir: dir}.BuildEmbedded(ctx, g, programs.DeadExport()) // in builtTools
```

**B. In the check's package**

- `internal/checks/testdata/deadexport/`; `var DeadExportProgram tools.Embedded` in `checks`

```go
_, err := tools.Pinned{Dir: dir}.BuildEmbedded(ctx, g, checks.DeadExportProgram) // in builtTools
```

**C. In `tools`** (expected to lose)

- `internal/tools/testdata/deadexport/`; `var DeadExport Embedded` in `tools`

```go
file, err := in.Tools.BuildEmbedded(ctx, in.Go, tools.DeadExport) // in the check
```

Third design: not needed; each option asks one name of the caller.

| Criterion | A | B | C |
|---|---|---|---|
| Ease of use for the common caller | One call | One name | One name |
| Interface size | 1 package, 1 operation | 1 variable | 1 variable |
| Generality | Any later program gofloor builds from its own source | Programs of checks only | Every program, in the part that runs them all |
| Information hidden | The copy, its go line and the tests of D11 in one place | The same, inside the largest package | The same, inside the part that should know no check |
| Implementation simplicity | A small package whose tests are the D11 tests | The D11 tests join tests that run fakes | The D11 tests join the tests of the build path |
| Efficiency | The go line read once per call | Read once | Read once |

Pick: A.

Losers: B, because the copy's write, build, vet and test run would join the check tests, which run
the tools as fakes, and `checks` would hold a second kind of `testdata`. Losers: C, because `tools`
runs programs for every check and would own one check's analysis.

### internal/repo

Common case: `lint` and `deadexport` each hold reports against the tag sets that compile a file, and
the command wants, before the checks, the internal packages that each module's neighbours import.

**A. Two operations of `repo`**

- `func (p TagPlan) InEverySet(file string, holds func(set int) bool) bool`
- `func InternalImports(r *Repo) map[string][]string`

```go
kept := in.Tags.InEverySet(file, func(i int) bool { return ran[i] && reported[i][at] }) // in the check

if tags.InEverySet(key.file, func(i int) bool { return r.read[i] && by[i] }) { // in keepUnused
	r.add("nolintlint", r.first[key])
}

s.Imported = repo.InternalImports(r) // in runCheck
```

**B. The sets of a file, and the scan in the command**

- `func (p TagPlan) SetsOf(file string) []int`; `internalImports(r *repo.Repo) map[string][]string`
  in `cmd/floor/run.go`

```go
kept := !slices.ContainsFunc(in.Tags.SetsOf(file), func(i int) bool { return !ran[i] || !reported[i][at] })

s.Imported = internalImports(r) // in runCheck
```

**C. The scan inside `suppress.Scan`** (expected to lose)

- `suppress.Result.Imports []string`, filled by the scan that counts the suppressions

```go
res, err := suppress.Scan(m, inv.ledger) // already in runCheck, for each module
imported[m.Path] = res.Imports // and the command then matches paths to modules itself
```

Third design: not needed; option A asks each caller for one call.

| Criterion | A | B | C |
|---|---|---|---|
| Ease of use for the common caller | One call each | A test of every set written in each caller | A join of every module's list in the command |
| Interface size | 2 operations | 1 operation, 1 function in `main` | 1 field of `Result` |
| Generality | Any report held against the sets; any reader of the import graph | The same for the sets; the scan for `run` alone | One scan for two purposes |
| Information hidden | "A file absent from Compiles takes every set" and the matching of paths to modules stay in `repo` | The rule of absent files stays; the test of every set leaks | The import graph leaks into `suppress` |
| Implementation simplicity | A loop over a file's sets; one parse of import blocks per file | The same, split | One read per file, and a second job for `suppress` |
| Efficiency | A second read of each file, import blocks only | The same | One read |

Pick: A.

Losers: B, because the test of every set would stay in each caller, where section 6.3 asks for one
function, and the scan in `run.go` could be tested only through whole runs. Losers: C, because
`suppress` would learn the import graph, and the matching of paths to modules would sit in the
command.

Canary kept: 4: the comment of `InternalImports` states section 6.3's conditions on an import, one
rule; the files it skips are its one caveat.

### internal/checks

The spec's section 14 weighs where the rule runs (D2) and how the check learns what other modules
import; both are copied below unchanged. The check's run behind `Check` is body.

#### Where the rule runs (the spec's section 14, copied unchanged)

**A. A rule inside `lint`.** **B. An eighth check after `lint`** (chosen, D2). **C. An eighth check
after `crap`.**

| Criterion | A | B | C |
|---|---|---|---|
| Fits the lint configuration | No: it is golangci-lint's, built from the rows | - | - |
| `check lint` alone | slower by the whole-program runs | unchanged | unchanged |
| Summary lines that move | none | the three after `lint` | none |
| The static checks together | Yes | Yes | No |
| `deadexport`'s "delete it" read before `crap`'s "add tests" (Run, judge, T9) | Yes | Yes | No |

Pick: B.

Losers: A, because the lint configuration is assembled for golangci-lint from the rows (0.1 design,
section 8, mechanic 3) and a whole-program run is not one of its linters. C, because it would put a
static check among the test runs and `crap`'s fix before this check's; it is the choice if no line
should move.

#### How the check learns what other modules import (the spec's section 14, copied unchanged)

**A. A field of `checks.Shared`, filled once by the command** (recommended; section 6.3)

**B. `checks.Shared` holds the repository, and the check reads the other modules' files**

**C. The program is given the other modules' folders and reads them itself**

| Criterion | A | B | C |
|---|---|---|---|
| Reads of the files | once per run, beside the count of suppressions | once per module's check | once per tag set's run |
| What the check knows | a list of import paths | every module | nothing |
| New interface | one field | one field and a reader in the check | a flag of the program |

The root module's path, which the program needs as `-root` (section 6.2), takes the same way as the
list.

Pick: A.

Losers: B, because it reads the same files once per module. C, because it reads them once per tag
set and puts the repository's layout into the program.

### internal/ledger

Common case: the ledger document, and the test that holds the ledger to `go.mod.txt`, want the
x/tools version and the go line the program builds with (section 6.1).

**A. A list of programs beside the tools**

- `type Program struct { Name, Module, Version, Toolchain string }`; `Ledger.Programs []Program`

```json
"programs": [{"name": "deadexport", "module": "golang.org/x/tools", "version": "v0.53.0", "toolchain": "go1.26.0"}]
```

```go
for _, p := range l.Programs { /* one line of the document's section ## Programs */ }
```

**B. Two fields of the row**

- `Row.BuildsWith string`, `Row.GoLine string`, set on the row `deadexport` alone

```json
{"rule": "deadexport", "builds_with": "golang.org/x/tools v0.53.0", "go_line": "go1.26.0"}
```

**C. A row of the table of tools** (expected to lose)

- `Tool{Name: "deadexport", Module: "golang.org/x/tools", Package: "", Version: "v0.53.0", Toolchain: "go1.26.0"}`,
  which `builtTools`' loop over `l.Tools` would try to `go install`

Third design: not needed; option A asks nothing of a row.

| Criterion | A | B | C |
|---|---|---|---|
| Ease of use for the common caller | One loop | A row to find | A tool to skip |
| Interface size | 1 type, 1 field | 2 fields of `Row` | None |
| Generality | Any program gofloor builds from its own source | The row `deadexport` only | Every tool reader must tell it apart |
| Information hidden | A program is not a rule and not a pinned tool | A rule carries a build's facts | A pin that is none |
| Implementation simplicity | `Without` clones one more list; the document one more section | `Without` drops the record with the row | Every reader of `Tools` changes |
| Efficiency | The same | The same | The same |

Pick: A.

Losers: B, because a row holds a rule's fields, and `Without("deadexport")` would drop the record
of a program the module still ships. Losers: C, because section 6.1 keeps the program out of the
table of tools, and every reader of `Tools` builds each entry with `go install`.

Body-only, with no operation's contract changed: `internal/suppress` (the name `deadexport` in
`newJudge`, task 8) and `cmd/floor` (task 8's wiring, which no code outside `main` calls).
`internal/scaffold` does not change (D9); `internal/runner` and `internal/report` do not change
(section 6.4).

Design delta: better, because the floor gains the dead exported code that `unused` cannot see, and
the existing contracts change little: `Pinned.Run` keeps its contract and takes its environment from
`RunTool`, `keepUnused` keeps its behaviour behind `InEverySet`, `Shared` gains two fields, `Ledger`
one list and its document one section, and `All` one check; against that, gofloor gains a second
module to keep, a copy held equal to it by a test, and a build path of its own.

## Fixed texts

Every text the spec fixes, once, with its section, and the plan's own texts with their V number.
`<...>` is a value; everything else is copied exactly. A text built from a value of the repository
goes through `checks.Printable` where it is built (0.1 design, section 7, rule 11).

**The row** (section 7.1), after the rows of `lint` in `internal/ledger/ledger.json`:

| Field | Text |
| --- | --- |
| `rule`, `check` | `deadexport` |
| `tool` | `gofloor` |
| `defect_class` | `an exported function or method that only this module can call is reached by none of its programs, tests or exported API` |
| `reason` | `dead code misleads the reader and can hide a call that was forgotten.` |
| `fix` | `delete it, or call it where it was meant to be called; if only a build this floor does not make calls it, such as a file for another system or architecture, one that imports "C", one behind //go:build ignore or tools, or one behind a second build tag, suppress with //nolint:deadexport // <reason>` |
| `fixture` | `testdata/fixtures/deadexport` |
| `expect` | `deadexport (1): `, then `greet.go:11:6  Farewell is dead: no program, test or exported API of this module reaches it` (V20) |

**A finding** (section 5.2), at the function's name:
`<name> is dead: no program, test or exported API of this module reaches it`, `<name>` as V14 has it.

**An unused suppression** (section 5.3): a finding of the row `nolintlint`, under the check
`deadexport`, at the comment's place, only while the ledger holds that row:
``directive `<the comment>` is unused for linter "deadexport"``.

**The summary line** (section 5.1; V7, V12, V13): after `lint`. Its note: `<n> findings; ` when
there are some, then `<n> functions judged`, then `, <n> internal packages another module imports`
when not zero, then `; no program, test or API that this floor builds calls into this module` in
V13's case, followed by ` (<n> files not compiled for linux/amd64)` when the tag plan counts such
files. Singulars: `1 finding`, `1 function judged`, `1 internal package another module imports`,
`1 file not compiled for linux/amd64`. The spec's example: `1 finding; 2 functions judged`.

**Errors** (section 5.5; V5, V6): the notes `the analysis program could not be had` (the build's
error, its lines as `Text`), `the suppressions could not be read` (`suppress.Places`' error), and
`the analysis program could not run`. A run's lines begin with `couldNotRun`'s first line,
`<command> printed what gofloor cannot read:`, or `<command> reported a file outside the module:`,
with `<command>` the word `deadexport`, then ` -tags=<set>` when the set is not empty.

**The build's errors** (V5), each the first line of `BuildEmbedded`'s error, then what the Go command
printed, indented by two spaces: `deadexport could not be had: gofloor has no cache folder: <err>`;
`deadexport could not be had: the tools' folder "<dir>" is not an absolute path`;
`deadexport could not be had: <path> is not gofloor's own (its owner, its mode or its kind)`;
`deadexport could not be built: no build toolchain for <module's> and <program's>`;
`deadexport could not be built with <toolchain>`; `deadexport could not be put in place`.

**The program** (section 6.2): `deadexport -tags=<the set, comma-separated> -root=<the root module's path> [-api=<import path>]... ./...`
in the module's folder; on standard output section 6.2's document; exit 0 when it printed it, 1 when
the packages did not load or the document could not be written (V15), 2 for arguments it does not
accept, a missing or empty `-root` among them, for which standard error reads
`deadexport: no root module path (-root)` (V15, V26).

**The ledger document** (V19): a section `## Programs` after `## Tools`, one line for each program:
`- deadexport, gofloor's own program, built from its embedded source on golang.org/x/tools v0.53.0 with go1.26.0`.

**The copy's command** (V3): `go test ./internal/programs -run TestTheCopyIsTheNestedModule -update`.

**Exit codes** (0.1 design, section 4.4; section 5.5): an `error` of `deadexport` is exit code 2; a
finding or an unused suppression is exit code 1.

## Choices the plan makes

Each decides what the spec leaves open, or reads it where it is ambiguous. **Adopter** marks a choice
an adopter meets; **Reads** marks a reading of the spec's words. Tasks cite them as V1 to V29.

- **V1. The nested module.** Folder `deadexport/`, path `github.com/nzneit/gofloor/deadexport`,
  `go 1.26.0` and the same `toolchain` line as gofloor's `go.mod`. Why: gofloor's floor checks a
  module under the newer of its two lines, and with `go 1.26.0` alone it chose go1.26.0, whose
  standard library failed `vulnerabilities` with 54 advisories under `strict` (Run, T3); the line
  does not change an adopter's build, since gofloor sets `GOTOOLCHAIN` (Run, T2). Serves 6.1, D11.
- **V2. The copy.** Every file of `deadexport/`, at the same slash paths, with the root's `go.mod`
  and `go.sum` named `go.mod.txt` and `go.sum.txt`. The nested module holds no other file named
  `go.mod`, which would stop the embed (spec trials 15, 20), and no name that begins with `.` or
  `_`, which the embed leaves out (Read, go1.27.4 `src/embed/embed.go:74-76`). Its tests write their
  modules from strings. Serves 6.1, D3.
- **V3. The package `internal/programs`** embeds `testdata/deadexport`, gives `DeadExport()`, and
  holds the tests of D11 (Alternatives, `internal/programs` A). Serves 6.1, 6.4.
- **V4. The build path.** Adopter: a folder in the cache. The folder is
  `<tools' folder>/deadexport@<h>/<build toolchain>-<GOOS>-<GOARCH>/`, as a pinned tool's, `<h>` the
  first 16 hexadecimal digits of the SHA-256 of the source's files in path order, each path and
  content preceded by its length (6.1: "a hash of the embedded files, the build toolchain and the
  host's system and architecture"). The source goes into a new `build-*` folder there, module files
  under their own names; `go build -mod=readonly -o <that folder>/deadexport[.exe] .` builds it with
  `Build`'s environment and toolchain; the file is made 0755 and renamed into place. Run, T1, T2, for
  the build; the rest is `Build`'s (Read, `internal/tools/pinned.go:102-183`).
- **V5. How the build's errors reach the check.** Adopter: text. The check builds first (section 6.3,
  step 1); any error of `BuildEmbedded` is `error` with the note and lines of "Fixed texts". The
  texts are `Build`'s, without a version, which the program has none of. `RunTool`'s error is that
  set's run that could not run.
- **V6. A run's name in the text.** Adopter: text. `deadexport`, then ` -tags=<set>` when the set is
  not empty, as lint writes `golangci-lint run --build-tags <set>`; the `-api` flags are not named.
- **V7. The note's separators and the findings it counts.** Adopter: text. As "Fixed texts"; the
  findings counted are those of the groups `deadexport` and `nolintlint` together, as `crap`'s note
  counts its two groups (Read, `internal/checks/crap.go:117, 128`).
- **V8. Positions.** Every position the program prints is the file's own, `PositionFor(pos, false)`,
  whatever a `//line` comment says, with the file absolute (Read, go1.27.4
  `src/go/token/position.go:599-603`: `Position` follows `//line`).
- **V9. A file outside the module.** Reads: a finding whose file is outside the module makes the
  check `error`, whatever else stands, with the note `the analysis program could not run` and the
  text of each run that could not run, that run's among them: it is section 5.5's fourth cause of `error`, listed apart from the clause "and no kept
  finding is left that no suppression silences", and such a finding is a defect of the program, the
  case exit code 2 is for. A judged position outside the module, and a document that gofloor cannot
  read, make a run that could not run, as `readLintRun` treats a file outside the module (Read,
  `internal/checks/lint.go:280-320`); section 5.5's clause then applies to it.
- **V10. The field and its fill.** `checks.Shared.Imported map[string][]string`, by module `Path`,
  each list sorted. `runCheck` fills it on every run of `check`, after the count of suppressions;
  `shared` does not change, so `fix` gets none. The check passes its module's list as `-api` flags,
  in that order, after `-root` (V26).
- **V11. The files the scan reads.** Reads: "every Go file that gofloor searches" is each module's
  `BuildFiles`, since a file whose name begins with `_` or `.` is in no build (Read,
  `internal/repo/load.go:31-43`). A file that cannot be
  read is skipped as one whose import block does not parse (section 6.3: skipping only adds
  findings).
- **V12. The internal-packages count.** Adopter: the note. The number of `-api` paths the module's
  runs got. **V13. The note of a module nothing can call into.** Adopter: the note. Printed when
  every set ran and printed `"roots": 0` (sections 5.1, 5.5, 6.2: "zero in every set"); a set that
  could not run leaves it unknown, and the note is then not printed.
- **V14. A function's name.** Adopter: text. `Name`, or `Type.Method` for a method, without `*` and
  without type parameters, as deadcode prints them (5.2; Run, T6: `List.Push`).
- **V15. The program's other exits.** 2 for arguments it does not accept, a missing or empty
  `-root` among them (V26), with the cause on
  standard error and nothing on standard output; and 1, beside section 6.2's failed load, when the
  document could not be written to standard output, with the cause on standard error. gofloor reads
  any exit but 0 as a run that could not run.
- **V16. The document gofloor reads.** Exactly one JSON object with `judged`, `roots` and `findings`
  and no other field, nothing after it, and exit code 0; `roots` not negative; each `file` absolute;
  `line` and `col` from 1; each finding's `name` not empty. Anything else: printed what gofloor
  cannot read.
- **V17. Where section 7.3's fixtures stand.** What one tag set's analysis decides is a test of the
  program's module (tasks 3 to 5): trial 1's library, with and without tests and program; the
  judge's T1 to T3's hand-out paths and T6; the review's hand-out paths of 2026-12-12 (a `*Report`
  and an `Event` the caller supplies, the module's own `Handle[T]`); an internal generic type that a
  generic function returns with the caller's type arguments, and a generic alias; a module whose own
  path holds `internal`, whose answer `-root` decides; both `//go:linkname` forms and amd64
  assembly; reflection, interfaces, `var _ I = T{}`; examples, benchmarks, fuzz tests; an unexported
  type's method; a generated file and a `testdata` package. What needs gofloor's side is a fixture
  under `testdata/fixtures/` (tasks 8, 9): the row's module, trial 2's nested module, a nested
  module in the root's `internal/` folder, the judge's T7's Windows program, internal packages
  alone, trial 3's tag sets, the judge's T8 with and without a suppression and T9 beside `crap`, the
  three builds the floor does not make with and without suppressions, the suppressions that silence
  nothing, `build-compile`, and methods with type parameters, which need go1.27.4 (V28). A fixture
  test runs `check deadexport`, adding `lint` where a suppression's form is read and `crap` for the
  judge's T9. Each holds on every job (section 7.3).
- **V18. The order of the tasks, and no stages.** Every task leaves gofloor passing its gate. The
  program (3 to 5) passes gofloor's floor from its first commit; the copy (6) follows it, so it is
  written once; the check (7) has no row until task 8, where `TestEveryCheckHasItsRow` makes the row
  and `All` enter together. No function of gofloor must be cut first: `crap` and the prototype find
  nothing at `8995ba6` (Run, T4; spec trial 4), so the crap plan's first stage has no match here.
- **V19. The ledger's record of the program.** Adopter: `docs/ledger.md`. `Ledger.Programs`, JSON
  `programs`, one entry `deadexport`, `golang.org/x/tools`, `v0.53.0`, `go1.26.0`; the document's
  section as "Fixed texts" has it. Serves 6.1 ("the ledger records the x/tools version and the
  program's go line").
- **V20. The row's `expect`** gains `deadexport (1): ` before the spec's line, as the row `crap`
  holds `crap (1): ` (Read, `internal/ledger/ledger.json:1187`), so that proof 1 holds "exactly one
  finding" (section 7.2).
- **V21. The program's own tests.** They write each module from strings into `t.TempDir()` and run
  `run` in process with the target's variables in the load's environment, so they hold on every
  host. A test module imports no standard package that its class does not need: a module whose test
  imports `testing` took 0.9 s to judge, one with no import 0.1 s (Run, T8, without the race
  detector, which gofloor's own `test` adds). No test module holds a method with type parameters:
  these tests are built by the job's Go, and go1.26's `go/parser` refuses such a method (section
  7.3; V28).
- **V22. The program in the suite.** `builtTools` in `cmd/floor` builds it beside the pinned tools,
  once for the test process, so that each fixture's `check` finds it built; a fixture's own
  environment (`GOPROXY=off`, or `ModuleProxy`'s module cache) never builds it (Read,
  `cmd/floor/main_test.go:20-30`, and `internal/floortest/modproxy.go:21-57`). The one exception is
  V28's fixture, where the toolchain under test is not go1.27.4: its check builds the program under
  go1.27.4 in `builtTools`' folder, with `ToolProxy`'s environment.
- **V23. A guard of the proofs' fetch.** `TestTheProofsFetchTheProgramsModules` holds the versions
  of x/tools, x/mod and x/sync that `go.mod.txt` requires equal to those that govulncheck v1.10.0's
  `go.mod` requires, read from the machine's module cache, and its message names the fetch step of
  `.github/workflows/proofs.yml` (SPEC point 1).
- **V24. The evidence.** Adopter: the ledger's cells. Clones, in the scratch folder, of the clones
  beside gofloor's checkout: rollproof at `1f30fae` (two modules) and the canary at `90ae563` (both
  commits there: Run, `git cat-file -t` printed `commit` in each), under the toolchains their `go.mod` files give, go1.27.4 and
  go1.26.7, whose zips the machine's module cache holds (Run, `ls`); the `toolchain` cell reads `toolchain go1.27.4` and
  `go 1.26.7`. Until task 10 a cell holds `not measured: the evidence of this row is not taken yet`;
  a cell task 10 cannot measure holds `not measured: ` and its cause in one plain sentence.
- **V25. The line's time.** Adopter: the summary line. As for every check, it is the runner's time
  of the whole check: on a first run, the program's build too, as `lint`'s line holds
  golangci-lint's build. After that, it is the sum of the runs, one per tag set (section 5.1), plus
  the hash of the source and the read of the suppressions. The evidence's medians come after a
  warming run and so hold no build.
- **V26. The root module's path.** Adopter: the program's command line. The second field of
  sections 6.3 and 6.4 is `checks.Shared.RootModule string`, a name the spec does not give, after
  `GoMod.Module`, which holds a module path where `repo.Module.Path` holds a folder. It holds the
  `GoMod.Module` of the root module, `r.Modules[0]`, and is empty when that module's `go.mod` cannot
  be read; `runCheck` fills it beside `Imported` (V10), and `fix` gets none. The check passes
  `-root=<RootModule>` after `-tags=<set>` in every run, section 6.2's order. The program refuses a
  missing or empty `-root` as an argument it does not accept, exit 2 (V15): without the root's path
  the test of section 4.1 cannot be applied, and with the module's own path alone a package of a
  nested module in the root's `internal/` folder would read as API, which only removes findings
  (Run, T12, T13). So a module checked beside a root whose `go.mod` cannot be read gets `error`, never
  `ok` (Review Focus 6).
- **V27. The internal test, in two places.** Reads: section 4.1's test is one rule, applied by
  gofloor's scan of import blocks (task 2) and by the program (task 3), whose module cannot import
  gofloor's. Each place has a function `isInternal(path, module, root string) bool`: whether an
  element `internal` of the import path counts, that is, the path before it is root or module, or
  begins with one of them followed by `/`; an empty root or module matches nothing. A test in each
  place holds the function to this table, row for row (Run, T13: a program with that function gave
  each answer):

  | Import path | Module | Root | Internal | Why |
  | --- | --- | --- | --- | --- |
  | `example.com/r/internal/a` | `example.com/r` | `example.com/r` | yes | below the module |
  | `example.com/r/a/internal` | `example.com/r` | `example.com/r` | yes | the last element |
  | `example.com/r/internalx/a` | `example.com/r` | `example.com/r` | no | no element `internal` |
  | `example.com/r/n/internal/c` | `example.com/r/n` | `example.com/r` | yes | below a nested module |
  | `example.com/r/internal/x/shared` | `example.com/r/internal/x` | `example.com/r` | yes | a nested module in the root's `internal/` folder |
  | `example.com/r/internal/x/shared` | `example.com/r/internal/x` | (empty) | no | the root not known |
  | `corp.example/internal/billing/client` | `corp.example/internal/billing` | `corp.example/internal/billing` | no | above a root module |
  | `corp.example/internal/billing/client` | `corp.example/internal/billing` | `corp.example` | yes | the root decides |
  | `corp.example/internal/tool/x` | `corp.example/internal/tool` | `example.com/r` | no | a nested module whose path does not begin with the root's |
  | `corp.example/internal/billing/internal/db` | `corp.example/internal/billing` | `corp.example/internal/billing` | yes | the second element counts |
  | `example.com/rx/internal/a` | `example.com/r` | `example.com/r` | no | `example.com/rx` is not under `example.com/r` |
- **V28. The fixtures with methods that have type parameters.** Adopter: none; the proofs' jobs.
  `testdata/fixtures/deadexport-generic-methods/` and, for D16, `deadexport-generic-method-bodies/`,
  whose methods convert their type parameters to interfaces (the spike's `n07` and `n22`), name
  `go 1.27.0`, section 7.3's exception to the 0.1 design's section 9.4. Their tests (task 9; D16),
  `TestDeadexportMethodsWithTypeParameters` and
  `TestDeadexportMethodsWithTypeParametersThatConvertThem`, name the release in one constant,
  `genericMethodsToolchain = "go1.27.4"`, the 1.27 toolchain of the proofs' matrix, which the step
  "Put both toolchains in the module cache" caches on every job (Read,
  `.github/workflows/proofs.yml`), as `crapReleases` names releases (Read,
  `internal/checks/crap_test.go:26-28`); when the matrix moves, the constant moves with it. Each
  test calls `builtTools(t)` first, so that the suite's one build stays the toolchain under test's,
  then `t.Setenv("FLOOR_TEST_TOOLCHAIN", genericMethodsToolchain)`, as `TestTheToolchainLinkRuns`
  does on every proofs job (Read, `internal/floortest/floortest_test.go:99-127`):
  `floortest.Fixture` then writes `toolchain go1.27.4` into the copy, and `floortest.ToolProxy` puts
  go1.27.4 first on the `PATH` where it is not the running Go (Read,
  `internal/floortest/floortest.go:88-132`, `modproxy.go:55-74`, `tools.go:33-43`). `t.Setenv`
  forbids `t.Parallel()`, so each of the two runs alone. Each runs `check deadexport`, not a whole
  `check` (section 7.3), with `floortest.Env(t, floortest.ToolProxy(t)...)`, so that where the
  toolchain under test is not go1.27.4 the check can build the program under go1.27.4 from the
  machine's module cache (V22). Neither skips on a proofs job: the link they need is the one
  `TestTheToolchainLinkRuns` makes on every proofs job, whose step "Put both toolchains in the
  module cache" caches go1.27.4, and `.github/skips` names neither (Read). Where the module cache
  holds no go1.27.4, as in gofloor's own `floor` job, each skips as `ToolProxy` does there
  (`internal/floortest/modproxy.go:121-129`); that job's `test` already reads `3 tests skipped`,
  against 1 on this machine (Run, the `floor` run on `main` of 2026-12-12), and does not fail on a
  skip. gofloor built by go1.26.7 reads such a module's tags and suppressions with no error, and its
  `build` passes under go1.27.4 (Run, T9). The program's own tests hold no such method (V21); these
  fixtures are what prove task 4's rule and D16's general instance for one.
- **V29. Generic code as a root.** Reads: section 4.2, item 3 roots generic code by its general
  instance and an interface's unexported method by package and name, and item 5 roots no generic
  code. In `apiRoots`, an exported generic function, the exported methods of a generic type or of an
  instance whose type arguments hold a type parameter, and a method with type parameters of its own
  (which has no method value: Read, `go/ssa/methods.go:18-35`) are rooted by instances built with
  general type arguments. A generic type's methods are rooted by `prog.MethodValue` of the
  selections of `types.Instantiate(ctxt, origin, args, true)` and of its pointer, which builds the
  instance on demand (Read, `methods.go:112-121`, `instantiate.go:27-147`); an instance that
  `types.Instantiate` refuses fails the run. A generic function and a method with type parameters of
  its own are rooted by the functions that one synthetic package names,
  `_ = []any{p0.F[t1], t2.M[t3]}`, type-checked against the loaded packages with each argument an
  alias declared in its scope, created by `prog.CreatePackage` and built; the roots are the
  instances and thunks that its function's operands name. The arguments, per type parameter
  (`typeArgs`): for a constraint of methods only, a named type whose underlying type is the
  interface of the constraint's methods, `comparable` left out; for a type set, its first term that
  satisfies the constraint, or its first term where the constraint names a type parameter or no term
  satisfies it; for a tilde term with methods that the term's own type does not satisfy (or where
  the constraint is parameterized), or a tilde term that names a type parameter, a named type of
  that term's underlying type, with the methods and no bodies (a tilde term whose type already
  satisfies the constraint, as `~*S; M()` where `*S` has `M()`, uses `*S` directly); for
  `interface{ *T; M() }` or `interface{ ~*T; M() }`, `*N`, where `N`, the argument of `T`, carries
  the methods on its pointer. Such a named type is of the package of an unexported method among the
  constraint's methods, else of the synthetic package; one whose underlying type would be a pointer,
  with methods, is refused, as for `interface{ ~*int; M() }`. The unexported methods are rooted by
  package and name (`implementers`, reading `sealed` by index so constraints and conversions sealed
  while instantiating receivers are processed transitively). The interfaces are each one that the
  walk of item 3 meets in either direction, each constraint of a generic root, and each one that
  `converted` (via `packages.Visit`, with nil guards) and `scan` find as the target of a
  `TypeAssert`, `ChangeInterface` or `MakeInterface` or the receiver of an unexported interface
  method `CallInstruction` in any function of the module's packages: test variants, generic bodies,
  function literals, instantiated generic helpers (such as `errors.AsType`), non-initializer
  synthetic wrappers (such as bound method values and method expressions after `errors.As`), built
  general instances, and dead code too. `roots` builds the synthetic package and scans its operands
  before `implementers` runs. For each unexported method of these, `receivers` gives each
  package-level named type of the method's package that is no interface, or its pointer, whose
  method set has a method of that package and name, with no test that it satisfies the interface; a
  generic one is taken as its general instance, and only when its origin has a `*types.Func` method
  (not merely a struct field) of that name. `linkRoots` roots no generic code: `methodRoot` gives
  `MethodValue` alone, and `funcOf` gives nil for a generic function. The program fails with exit 1
  and the cause on stderr when a generic type's general arguments are refused, when such a named
  type is refused, when the synthetic file does not parse or type-check, and, before `rta.Analyze`,
  when a root is a generic body or has a type argument that holds a type parameter. `guarded` turns
  a panic in `apiRoots` (`exported`, `methods`, sealing, `implementers` and the synthetic package
  build), in `linkRoots`, or in `rta.Analyze` into exit 1 with `<step> panicked: <value>`. Task 9's fixture holds a method with
  type parameters on a public type, on an internal type handed out, and promoted from an embedded
  `Gen[int]`; `deadexport-generic-method-bodies` holds such methods whose bodies convert their type
  parameters (V28).

## Trials of this plan

Run by this plan's author on 2026-12-11, 16:00 to 16:12 EST, on linux/amd64 with 16 cores at load
average 17 to 43, in the session's scratch folder, `plan/architect/` (a reboot clears it), every
module and build cache there. "The prototype" is the independent judge's copy, `dx2/main.go` in the
judge's folder under the scratch folder's `work/`, with the drafter's `go.mod` and `go.sum`.

- **T1.** A fresh module cache filled as the proofs' fetch step fills it,
  `go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 -version`, holds x/tools v0.53.0, x/mod v0.43.0
  and x/sync v0.25.0. From it the prototype built with `GOFLAGS=-mod=readonly`, by file proxy and
  with `GOPROXY=off` and an empty build cache: exit 0 both; `go vet ./...` and `go test ./...` of a
  copy with one test file, `GOPROXY=off`: exit 0.
- **T2.** The prototype with `toolchain go1.27.4` in its `go.mod`, built with
  `GOTOOLCHAIN=go1.26.0 GOFLAGS=-mod=readonly`: exit 0, a binary of go1.26.0. `go mod tidy -diff`
  under go1.27.4, with the line and without: exit 0 both.
- **T3.** A copy of `8995ba6` with `deadexport/` holding the prototype, its `go.mod` naming
  `go 1.26.0` alone: `go tool floor check tidy compromised build vulnerabilities` checked it as
  `deadexport · go1.26.0`; `tidy`, `compromised` and `build` ok; `vulnerabilities FAIL 54 past
  grace`, every one against the standard library v1.26.0, none against x/tools, x/mod or x/sync.
- **T4, T5.** The gate's four forms on a copy of `8995ba6` (`git archive`), with the network for the
  two databases: as Global Constraints give them; under form 3, `cmd/floor` took 159.4 s.
- **T6.** The prototype, `main` using `list.New[int]` and `list.New[string]` and calling `Len`:
  `list.go:14:19: unreachable func: List.Push`, and `Map` at `17:6`. **T7.** An external test
  package under `internal/greet`: `Unused` at `greet_test.go:13:6` reported; `Want`, which the test
  calls, not. **T8.** The prototype took 911 ms on T7's module and 105 ms on T6's.

T9 to T13 were run by the editor of the update of 2026-12-12, from 22:00 to 22:05 EST, at load
average 1 to 6, in the scratch folder's `ripple/` (a reboot clears it), with its own module and
build caches, `GOPROXY` the machine's download cache as a file proxy and `GOSUMDB=off`, under
go1.27.4 unless another release is named. The tools: the review's copies of the prototype (`dx2`,
the judge's as it was; `dx4`, which roots a generic type's methods through its origin and a method
with no method value through `prog.FuncValue`; `dx5`, `dx4` with `-ownargs`, a type argument of the
module's own generic type handed out), all with `-roots=public -fix -anyrecv -link`; and `dx6`, a
copy of `dx5` with a flag `-root` that applies section 4.1's test in place of "any element
`internal`".

- **T9.** Task 9's `deadexport-generic-methods`, as its step 3 gives it: `gofmt -l`, `go build`,
  `go vet` and `go mod tidy -diff` silent or exit 0. `dx4` and `dx5` print exactly
  `internal/k/k.go:17:14: Shown.Never` and `internal/k/k.go:20:6: Dead`; `dx2` adds `Box.Map` at
  11:15 and `OnlyByGet` at 5:6. gofloor at `56339b6` built by go1.26.7, on a copy with `toolchain
  go1.27.4`: `check build` gives `build ok`, `tag sets: none`, `Suppressions in this repo: 0`,
  `Result: PASS`, exit 0. Reader D ran the fixture extended by `Gen`, `Pick` and `Outer` (V29):
  `dx4` and `dx5` print the same two, and `dx2` adds `Gen.Pick` at 26:15 too; rooted by the
  selection's own `*types.Func`, as V29 first said, the program panicked in `rta.Analyze`.
  At a22ace5 the program still rooted a generic body through the Origin fallback, and panicked on a
  public generic function or type whose body converts a slice of its type parameter to an interface
  (`p11`, `p12`) and on a `//go:linkname` pull of generic code never called (`p13`, `p14`); with the
  general instance it gives exit 0 and the true findings (Run, the spike of 2026-12-13).
  On the extended fixture, gofloor at `56339b6` built by go1.26.7
  gives `build ok` and `Result: PASS` (Run, reader D).
- **T10.** Task 4's `fill`: `dx5` prints `internal/k/k.go:8:6: Dead` alone; `dx2` and `dx4` add
  `ByOwnGeneric.Get`. Task 4's `instances`: `dx4` and `dx5` print nothing; `dx2` prints `Set.Has`
  and `Cache.Get`. `instances` builds under go1.26.7 too. Reader D ran `fill` with `k.Base` (D4's promoted
  field): `dx5 -ownargs` prints `Dead` alone, `dx2` and `dx4` add `ByOwnGeneric.Get` as before,
  and `dx4 -literal` adds `ByPromoted.Get`.
- **T11.** Task 3's `billing`: `dx6 -root=corp.example/internal/billing` prints nothing;
  `dx6 -root=corp.example` prints `client/client.go:5:18: Client.Refund`, as `dx2` does.
- **T12.** Task 8's `deadexport-internal-nested`, as its step 3 gives it: both modules build, vet,
  pass `go mod tidy -diff` and their tests, under go1.26.7 and go1.27.4, and gofmt is silent. In
  `internal/x`, `dx6 -root=example.com/internalnested` with `shared` given as `-extra` (the
  prototype's `-api`) prints `x.go:8:6: Dead` alone; without it, `shared/shared.go:5:6: Used` too;
  with `-root` the nested module's own path, nothing. In the root, nothing.
- **T13.** A program holding V27's `isInternal` gave each answer of V27's table.

## SPEC points for the maintainer

1. **Section 6.4: "The proofs' workflow does not change under D11 (b)."** It holds today only
   because the proofs' fetch of govulncheck v1.10.0 brings exactly the x/tools, x/mod and x/sync
   versions the program requires (Run, T1). A change of the program's requirements, or of
   govulncheck's pin, breaks the program's build on all six jobs until the fetch step brings its
   modules. The plan keeps the workflow (the spec's letter) and adds the guard of V23, which fails
   with this cause.
2. **P1, outside the spec, settled:** gofloor's own gate failed at `8995ba6` on `vulnerabilities`
   (Run, T4). The maintainer chose a commit of its own, pull request 13, and merged it as `769bfcb`,
   which the branch holds (Global Constraints).

## Not tried

From the spec's section 15, each with what settles it: the real program, its counts, exit codes and
document (tasks 3 to 5); gofloor's write, name, rename and folder rules for it (task 1); macOS and
Windows in every part (expected to work, not verified until the six jobs run); the timings as
medians of five (task 10); D7's `FAIL` (task 9); the scan of import blocks on a real repository
(task 2 tries fixtures only); the fixtures `compromised` and `vulnerabilities` with the row on
(task 8's suite run, through proof 2 of every other row); the program's own use of section 4.1's
test from `-root` (tasks 3 and 8; T11 and T12 ran a prototype that has it); the fixture with
methods that have type parameters on the jobs of the 1.26 release (task 9 runs it here under the
gate's form 3, go1.26.0; the jobs, only when they run).

Carried from the spec's section 15 with no task to settle them, so they stay unverified (fail
closed): a build of the program through a proxy on a clean machine; how the time divides between
loading, SSA and RTA, and the cut by export data (D13); hand-out paths beyond the four that the
judge's T1 and the review of 2026-12-12 found, which task 4's `paths`, `fill` and `kinds` hold and
which do not prove item 3's list closed (D4); the floor itself on a generator's callee deleted; a
plugin's exported functions, `//go:linkname` to a variable, and an assembly reference from another
module's package; a method with type parameters promoted from an embedded type, which
task 9's fixture holds for one embedded instance only; a function whose value the API hands out in a module with no test and no `reflect`
(section 4.6), and whether real code uses the paths that the review added to item 3; whether an
adopter's module path holds an element `internal`; a nested module whose own path holds `internal`
and does not begin with the root's, and a module in a folder gofloor does not search (V27's table
holds the first as a case of the function only); that the findings
never change between runs; that a CI runner has a C compiler; the time to a passing check on a clean
machine and the proofs' duration on each host (D13); whether any of the canary's 7 findings is also
a `crap` finding (D12); rollproof's `main` against `1f30fae`; that the program's loads need no
download after gofloor's fetch, for a module with dependencies; that golangci-lint logs nothing for
`//nolint:deadexport` in a file with no other issue; and the program's build on an adopter's hosted
runner (section 8, D10).

The plan's own:

- **The suite's time** with the program's builds and eleven more fixtures (three in task 8, eight
  in task 9), and, on each job whose toolchain is not go1.27.4, one more build of the program, under
  go1.27.4 (V28), against the proofs' limit
  of fifteen minutes for a package's tests and twenty for a job; `cmd/floor` took 159.4 s at
  `8995ba6` under load (T5). Task 9 times `go test ./cmd/floor` and reports it.
- **The program's tests under the race detector**, which gofloor's own `test` runs, and under
  `crap`'s measuring run: T8 measured the prototype without race only.
- **The evidence with no network.** `go mod download` and `go mod tidy -diff` of rollproof's two
  modules at `1f30fae` and of the canary at `90ae563` succeed from the machine's module cache as a
  file proxy (Run, 2026-12-11, by the plan's coherence reader); whether the checks' own runs need
  more is not known until task 10. Task 10 writes V24's sentence for a cell it cannot measure, and
  reaching the network needs the maintainer's word.
- **gofloor's own `deadexport` after tasks 1 to 7**, which add exported functions; task 8's gate
  measures it.

## Task index

Read this file first, then the file of the task at hand. One stage (V18).

| Task | Title | File | Spec | Depends on |
| --- | --- | --- | --- | --- |
| 1 | `tools`: the embedded program's build and a built tool's run | `tasks-01-seams.md` | 6.1; 6.4; 14 | none |
| 2 | `repo`: the test of every compiling set, and the internal imports | `tasks-01-seams.md` | 4.1; 4.2; 4.3; 6.3; 6.4 | none |
| 3 | The program: load, what is judged, roots of programs and tests, the document | `tasks-02-program.md` | 3; 4.1; 4.2; 5.5; 6.1; 6.2 | none |
| 4 | The program: the exported API and the packages other modules import | `tasks-02-program.md` | 3; 4.1; 4.2; D4; D15 | 3 |
| 5 | The program: the roots the Go code does not show, and section 4.5's classes | `tasks-02-program.md` | 4.2; 4.5 | 4 |
| 6 | The copy, its hold, and the ledger's record of the program | `tasks-03-copy.md` | 6.1; 6.4; 14; D3; D11 | 1, 5 |
| 7 | The check `deadexport` | `tasks-04-check-and-row.md` | 5.1 to 5.6; 6.2; 6.3; 6.4 | 1, 2, 6 |
| 8 | The row, its fixture, eight checks, and the imports in the command | `tasks-04-check-and-row.md` | 4.1; 5.1; 5.3; 5.4; 6.2; 6.3; 6.4; 7.1; 7.2; 7.3; 7.4; 8 | 7 |
| 9 | The fixtures of section 7.3 | `tasks-05-fixtures.md` | 4.2; 4.3; 4.4; 4.5; 4.6; 5.1; 5.3; 5.5; 7.3 | 8 |
| 10 | The evidence of the row | `tasks-06-evidence-and-documents.md` | 7.1; 8; 9; D13; D14 | 9 |
| 11 | The README and the 0.1 design's places | `tasks-06-evidence-and-documents.md` | 9; D4; D6 | 10; the spec's approval is recorded, done (`56339b6`; Global Constraints, "Commits") |

Order: 1, 2 and 3 in any order; then 4, 5 and 6 in that order; then 7 to 11 in order. Eleven tasks
in six files:

| File | Tasks | What |
| --- | --- | --- |
| `tasks-01-seams.md` | 1, 2 | One seam each in `tools` and `repo` |
| `tasks-02-program.md` | 3 to 5 | The nested module `deadexport/` |
| `tasks-03-copy.md` | 6 | The copy, `internal/programs`, the ledger's record |
| `tasks-04-check-and-row.md` | 7, 8 | The check, then the row and the command's wiring |
| `tasks-05-fixtures.md` | 9 | The fixtures of section 7.3 on gofloor's side |
| `tasks-06-evidence-and-documents.md` | 10, 11 | The evidence; the README and the 0.1 design |
