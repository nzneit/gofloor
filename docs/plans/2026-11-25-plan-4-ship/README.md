# gofloor plan 4, `init`, the proofs on every host, the ledger document and the README: Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `go tool floor init` writes the starting files once; gofloor passes its own `check` under
`strict`; its own workflows prove it on Linux, macOS and Windows with the two supported Go releases,
and run once against the live sources; the ledger holds the evidence of every row and generates
`docs/ledger.md`; the repository gains a README, a licence and an evidence pack.

**Architecture:** A new package `internal/scaffold` holds the texts of the starting files and writes
them once, and `repo` gains `GitRoot`. `ledger.Row` gains `Evidence` and `(*Ledger).Document` writes
the readable table. `report` gains the writer of `init`'s lines, and `floortest` gains three
helpers. `cmd/floor` gains the command `init`, three test files behind build tags and four test files
behind none. The workflows, the README, the licence and the pack are files of the repository, with a
test that holds the ones `init` also writes.

**Tech Stack:** Go, standard library only, and no YAML library: the YAML the plan writes is
checked by a step of the execution and not by the suite. At run time the Go command, golangci-lint
2.15.0, govulncheck 1.10.0, the Go vulnerability database and the OSV archive for Go.

**Spec:** `docs/specs/2026-11-18-gofloor-design.md`, which the maintainer approved at `13c1dbe`.
Section numbers are that document's, and this plan cites the spec by section, rule, mechanic, point,
bullet or example, never by line. The binding rulings are the controller's brief, cited as G57 to
G112, and the trials it rests on, cited as H11 and H13 to H26, each by its section. This plan is plan 4 of
the four of the spec's step "Build 0.1"; it builds on plans 1, 1b, 2 and 3 as executed
(`docs/plans/2026-11-19-plan-1-core/`, `docs/plans/2026-11-20-plan-1b-left-out-tests.md`,
`docs/plans/2026-11-20-plan-2-compromised/`, `docs/plans/2026-11-22-plan-3-tools/`).

The brief and the trial reports are kept outside the repository with the plan's other working
papers. A fact about Go, git, golangci-lint, govulncheck, GitHub Actions or Dependabot in this plan
cites the spec, a trial or a file of the code, or is marked "not tried". An executor reads the spec
places a task names before starting the task.

## Global Constraints

Every task's requirements include these. They are plan 3's, with the changes named after the list.

- **Module.** `github.com/nzneit/gofloor`, standard library only: `go.mod` never gets a `require`
  line (4.1). Its `go` line is `go 1.26.0`, the older supported release (4.1, 11.6); from task 3 it
  also names `toolchain go1.27.4` (U2), and the `go` line stays as it is. Code uses no
  standard-library API newer than Go 1.26; `go vet`'s `stdversion` check reports one.
- **Supported Go releases** are 1.26 and 1.27 (11.6), held in the ledger file (C12).
- **Target** (5, rule 5): analysis runs with `GOOS=linux`, `GOARCH=amd64`, `GOAMD64=v1`,
  `CGO_ENABLED=0`, whatever the host and the environment say.
- **Fixed words.** Check names `tidy`, `compromised`, `build`, `lint`, `vulnerabilities`, `test`, in
  that order (5). Outcomes `ok`, `FAIL`, `gap`, `not run`, `error`, `unverified` (7, rule 1).
  Not-run notes `no packages` (5, rule 7), `the build failed` (5, rule 2) and
  `a compromised dependency` (5, rule 12; C20). The header is
  `floor <version> · profile <profile> · <toolchain> · target linux/amd64` (7), with U+00B7 between
  spaces.
- **Environment of every Go command** (M1). gofloor sets `GOTOOLCHAIN=<toolchain>`, `GOWORK=off`,
  `GOFLAGS=-buildvcs=false`, `GOEXPERIMENT=,` and `GOFIPS140=off` for every Go command it runs, in
  place of the environment's values; of the machine's other settings it honours those for
  fetching. gofloor sets `GOOS` and `GOARCH` to the target only for `go build`, `go vet` and
  `go list`, and to this host's own values for everything else that reads them (`go test`,
  `go env CC`). A pinned tool's build gets, in place of the environment's values, the host's `GOOS`
  and `GOARCH`, `CGO_ENABLED=0`, `GOAMD64=v1`, `GOARM64=v8.0` and `GOBIN` (14, point 22; G2). A
  pinned tool's run gets the target's variables, `GOROOT` set to the module's toolchain's folder,
  the `bin` folder of the module's toolchain first on `PATH`, `PWD` set to the module's folder,
  `GOPACKAGESDRIVER=off` and no `GOVERSION`; golangci-lint also gets `GOLANGCI_LINT_CACHE`
  and neither `GOLANGCI_DIFF_PROCESSOR_PATCH` nor `GOLANGCI_LINT_CACHEPROG` (G5).
- **Writes.** gofloor itself writes one temporary folder per module, outside the repository, for the
  fetch (M2), and removes it; and its cache folder (section 8, "Where gofloor writes"):
  `<user cache folder>/gofloor/osv/`, holding `all.zip`, `state.json` and their temporary files; the
  tools' folder with the built tools and golangci-lint's own cache; and
  `<user cache folder>/gofloor/lint/config-<hex>.json` with its temporary files. Every folder it
  makes there has mode 0700. Through `fix` it writes the module's `go.mod`, `go.sum` and `.go`
  files. Through `init` it writes, into the repository, `AGENTS.md`, `CLAUDE.md`, `.gitattributes` and,
  with `--profile strict`, `floor.json`, at the module's folder, and `.github/workflows/floor.yml`
  and `.github/dependabot.yml` at the git root when the module is at the git root (when it is not,
  it prints the two and writes neither: G72, G76), each only when no file and no link is at its
  path, with mode 0644 under the umask and LF ends, in a folder it makes with mode 0755 (G72, G73).
  The evidence tests of task 15 change no file of the repositories they measure; the test of task
  13's document rewrites `docs/ledger.md` only when it is run with `-update`.
- **Commands you run.** Never `go env -w`, `go clean -modcache` or `go clean -cache`. Never write in
  the module cache. Never set `GOOS` or `GOARCH` on `go run` or `go test`, and never execute a
  binary built for another system. Name only go1.27.3, go1.26.0 or go1.27.4 in `GOTOOLCHAIN`.
  Before each commit run, from the repository root, the gate (G59): tasks 1 and 2 run
  `go test ./...`, then `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./...`, then
  `env GOTOOLCHAIN=go1.26.0 go test ./...`; from task 3 the first is `go test ./...` under the
  toolchain `go.mod` names, go1.27.4 (H11, "Surprises": the Go command switches before it builds),
  and the other two are as they are (H13: the suite passes under go1.27.4); H25: the three forms
  pass in a module that names `toolchain go1.27.4`, and the third runs the suite under go1.26.0.
  Each must pass, with `gofmt -l cmd internal` printing nothing and `go vet ./...` clean. From task 6
  each gate adds the own floor: `go run ./cmd/floor check build lint` ends in `Result: PASS` and
  `Suppressions in this repo: 2` (G67). The own floor runs with four values (G59, Z1; H11, "What
  ran"): `XDG_CACHE_HOME=<scratch>/cache` and `GOMODCACHE=<scratch>/mod`, two folders under a
  scratch folder outside the repository; `GOPROXY=file://<the module cache>/cache/download`, the
  download folder of the machine's own module cache as one `file://` folder; and `GOSUMDB=off`.
  `go env GOMODCACHE` gives the module cache's folder before anything is changed; no step of a
  command holds `$(...)` (G60). Nothing is written in the machine's module cache: the pinned tools
  are built from its download folder into the scratch cache.
- **No network, nothing installed.** A unit test starts no Go command and no tool, or gives it a
  fake. Tests that run the Go command on a fixture run offline with `GOPROXY=off`, or with `GOPROXY`
  naming a module proxy folder that the test built itself (plan 2's `floortest.ModuleProxy`), under
  the toolchain that `FLOOR_TEST_TOOLCHAIN` names, default the Go running the tests (plan 1's Task
  8). On this machine that is go1.27.3; go1.26.0 and go1.27.4 are in the module cache. A test never
  builds a tool inside a run of gofloor: each test package that needs the real tools builds each once
  for the test process, through `tools.Build`, with `GOPROXY` naming the download folder of the
  machine's module cache as a file proxy (`floortest.ToolProxy`; T1c), which writes nothing into the
  module cache. The vulnerability database of every test is a local folder that the test writes
  (`floortest.VulnDB`). No test reaches any address but a local listener of its own, and no test names
  the real archive's address or the real database's address, but the tests behind the two tags:
  `live`'s typosquat test gives a run the archive's address `osvAddress`, which `main` declares, and
  reaches the public archive (G98(a)); `live`'s date test reads one toolchain's date through the
  machine's own settings and reaches the module proxy (G98(b)); and, when `FLOOR_EVIDENCE_LIVE` is
  set, two of the five tests behind `evidence` reach the public archive and the real database, which
  only task 19's run sets (Z26). With the tags off neither file is compiled, so the gate never
  reaches either. The tag `evidence` compiles five tests that change no file; they run only when
  someone sets it and the two variables that name the copy. Never download, or name as a real
  dependency, `github.com/boltdb-go/bolt`.
- **Three systems.** Tests must be able to run on Linux, macOS and Windows (9.4). The suite's skips
  are audited in every proofs job: `go test -json` writes its stream, and a step compares the skipped
  tests with `.github/skips/<system>.txt`, one test's name to a line in byte order, and fails when one
  is not expected there (G93). Each skip's reason is the message its `t.Skipf` prints, written in the
  test's source; the table "Expected skips" under the Review Focus names each, and a skip that the
  table does not explain fails the job: a skipped checker is unverified, never a pass. `filepath` for
  disk paths, `os.DevNull`, `t.TempDir`, no shell, and every `t.Skip` says why.
- **Shells.** A command a person is meant to run behaves the same in bash and fish: no unquoted
  glob, `env NAME=value command` instead of a `NAME=value` prefix, no `$(...)` (G60).
- **Escapes.** A file that must hold a backslash followed by `u` and four hex digits is written from
  a script that builds the backslash (Python's `chr(92)`), never typed, and its bytes are checked
  afterwards.
- **Comments.** Each exported name gets the interface comment its task's Interfaces block gives.
- **Commits.** One commit per task, with
  `git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>`,
  the message file written outside the repository: one plain sentence, a blank line, and the task's
  error-surface table. No AI attribution of any kind: no `Co-Authored-By` trailer, no "Generated
  with" line, no session link. Push nothing and open no pull request; the maintainer decides both.

The changes, each named: **Module** adds the `toolchain` line of task 3 and says the `go` line
stays. **Writes** is plan 3's made shorter: the tools' folder's layout, the temporary files' names
and the sentence on Go's own caches are plan 3's and are not repeated; it adds what `init` writes,
the two files of the evidence tests that change nothing, and the `-update` flag. **Commands you
run** makes the gate three forms before and after task 3, adds the own floor from task 6 with its
environment, and says the fourth value `GOMODCACHE`. **No network** adds the two tags `live` and
`evidence` and what each reaches. **Three systems** adds the skip audit and the three files of
expected skips.

## Review Focus

The spec implies these inputs and no other test of this plan would exercise them. Chosen by how
likely each is to reach an adopter; each has its test in the task named.

1. **`init` run a second time.** Every file is skipped, the run exits 0, and no byte of any file
   changes. Expected: five `skipped <path>: it is already there` lines and `Result: DONE` (G73, G75).
   Task 10, `TestInitTwiceSkipsEveryFile`.
2. **A folder standing where `init` is to write a file.** Expected: `could not write <path>: <the
   error>`, the other files written, exit 2 and `Result: ERROR (<the paths>)` (G74). Task 10,
   `TestInitWhenAFolderStandsAtAFilePath`.
3. **`init` in a module below the git root whose root already has `.github/workflows/`.** Expected:
   nothing written at the root, the module's files written, and the two root files printed with the
   module's path in the workflow and in the Dependabot entry (G72, G76, G80, G81; the hosting
   repository of the first adopter has such a folder, H14, section 3(b)). Task 10,
   `TestInitInAModuleBelowTheGitRoot`.
4. **`init --profile strict` where a `floor.json` is already there.** Expected: the file is left byte
   for byte, the other files are written, one `skipped` line, exit 0 (G73). Task 10,
   `TestInitDoesNotOverwriteTheSettings`.
5. **A build line of 17 tags in a file named `x_windows.go`.** Expected: no error for the target,
   because the file's name excludes it, and a run of that module is not stopped (G61;
   `excludesTarget`, in `internal/repo/tags.go`, is the code's rule). Task 1,
   `TestDiscoverTagsRefusesMoreThan16Tags`.

### Risks that were only read, and the proof of each

Each of these was read in the code or in Go's source and not tried on the system it concerns
(H17, section 8). The test that proves it runs where the last column says.

| Risk | The test that proves it | Where it runs |
| --- | --- | --- |
| The host gap: a fixture that builds only on Linux | `TestTheHostGapIsNamed` | The macOS and the Windows jobs; on Linux it skips (H17, section 3.6) |
| The race gap: no C compiler for the race detector | `TestTheRaceGapIsNamed` | The Linux and the Windows jobs; on macOS the race detector needs no compiler, so the test skips there by design (H17, section 3.2) |
| A test file that needs the race detector or cgo | `TestTheRaceOrCgoGapIsNamed` | The three systems |
| The link named with `.exe` (G104) | `TestTheToolchainLinkRuns` | The three systems, task 8 |
| A module folder reached through a link (G101) | `TestTheModuleFolderReachedThroughALink` | The three systems, task 8 |
| A Unix socket at a Go file's path (G99) | The socket subtest of `TestACountThatCannotReadAFileStopsTheRun` | The three systems after task 8 (H17, section 4) |
| The suite's three forms, the third after the `toolchain` line (G59, G92) | The gate's three forms | The maintainer's machine (H13, H25) and the six jobs' `GOTOOLCHAIN` |

### Expected skips

Task 16 writes the three files of `.github/skips/` from this table, one test's name to a line in
byte order and nothing else; task 21 rewrites them from what ran on each system. A skipped checker
is unverified, never a pass, so a skip that is not here fails the job (G93).

| System | Test | Why it skips there |
| --- | --- | --- |
| Linux | `TestTheHostGapIsNamed` | The fixture builds on Linux, so the host gap cannot be provoked here |
| macOS | `TestRaceGapWithoutACompiler` | On this host the race detector needs no C compiler, so its gap cannot be provoked |
| macOS | `TestTheHostGapFixturePassesOnLinux` | The fixture builds only on Linux and this host is darwin/arm64; `TestTheHostGapIsNamed` runs it here |
| macOS | `TestTheRaceGapIsNamed` | On this host the race detector needs no C compiler, so its gap cannot be provoked |
| Windows | `TestABuiltToolIsMadeGofloorsOwn` | Windows has no mode of this kind, and `Build` makes no chmod there |
| Windows | `TestACacheFolderThatCannotBeWritten` | Windows ignores a folder's mode, so a folder that cannot be written cannot be made there |
| Windows | `TestAFetchErrorIsEscaped` | Windows refuses a folder name that holds ESC |
| Windows | `TestBuildRefusesAToolFileThatIsNotGofloorsOwn` | On Windows `Build` checks neither the tools' folder's nor the tool's file's owner and mode |
| Windows | `TestBuildRefusesAToolsFolderThatIsNotGofloorsOwn` | On Windows `Build` checks neither the tools' folder's nor the tool's file's owner and mode |
| Windows | `TestCompromisedArchiveThatCannotBeOpened` | Windows ignores a file's mode, so a file that cannot be opened cannot be made there |
| Windows | `TestErrorsThatStopTheRunEscapeTheirPaths/a floor.json in a nested module` | Windows refuses a folder name with a line break or ESC |
| Windows | `TestErrorsThatStopTheRunEscapeTheirPaths/a floor.json that cannot be read` | Windows refuses a folder name with a line break or ESC |
| Windows | `TestErrorsThatStopTheRunEscapeTheirPaths/a folder that cannot be read` | Windows ignores a folder's mode, so a folder that cannot be read cannot be made there |
| Windows | `TestErrorsThatStopTheRunEscapeTheirPaths/no go.mod` | Windows refuses a folder name with a line break or ESC |
| Windows | `TestFetchWithARelativeTMPDIR` | On Windows `os.TempDir` reads `TMP`, `TEMP` or `USERPROFILE` and never `TMPDIR`, so a relative `TMPDIR` cannot be set up there |
| Windows | `TestGitRootStopsWhereItCannotLook` | Windows ignores a folder's mode, so a folder that cannot be searched cannot be made there |
| Windows | `TestLoadCannotOpenTheArchive` | Windows ignores a file's mode, so a file that cannot be opened cannot be made there |
| Windows | `TestLoadListsAnUnreadableSkippedFolder` | Permission bits do not stop a read of a folder on Windows |
| Windows | `TestLoadStopsOnAnUnreadableSearchedFolder` | Permission bits do not stop a read of a folder on Windows |
| Windows | `TestTestReproduceIsEscaped/a folder with a line break and ESC` | Windows refuses a folder name with a line break or ESC |
| Windows | `TestTheCacheFoldersGrantNothingToOthers` | Windows does not keep a folder's Unix mode, so the bits for group and others cannot be read there |
| Windows | `TestTheFetchErrorCannotHideALine` | Windows refuses a folder name that holds ESC |
| Windows | `TestTheGoCommandsOwnOutputIsEscaped` | Windows refuses a folder name that holds ESC |
| Windows | `TestTheHostGapFixturePassesOnLinux` | The fixture builds only on Linux and this host is windows/amd64; `TestTheHostGapIsNamed` runs it here |
| Windows | `TestTheReproduceLineCannotForgeTheResultLine/ESC alone, every check` | Windows refuses a folder name that holds ESC |
| Windows | `TestTheReproduceLineCannotForgeTheResultLine/ESC alone, test alone` | Windows refuses a folder name that holds ESC |
| Windows | `TestTheReproduceLineCannotForgeTheResultLine/a line break and ESC, every check` | Windows refuses a folder name with a line break and ESC |
| Windows | `TestTheReproduceLineCannotForgeTheResultLine/a line break and ESC, test alone` | Windows refuses a folder name with a line break and ESC |
| Windows | `TestTheSeedErrorCannotForgeTheResultLine` | Windows refuses a symbolic link whose name holds a line break and ESC |
| Windows | `TestTidyFixWhenAFileCannotBeRead` | Windows ignores a file's mode, so a file that cannot be read cannot be made there |

---

## File Structure

| Path | Responsibility | Task |
| --- | --- | --- |
| `internal/repo/tags.go`, `tags_test.go`; `internal/checks/tidy_test.go`; `internal/runner/runner.go`; `cmd/floor/proofs_test.go`; `testdata/fixtures/many-tags/` | `DiscoverTags`'s error, `maxTagsInALine`, the module stopped by it | 1 |
| 35 `.go` files under `cmd/` and `internal/` | What `go tool floor fix` writes: formatting | 2 |
| `go.mod`, `floor.json` | The toolchain line and the settings of profile `strict` | 3 |
| `internal/floortest/archive.go`, `floortest.go`, `floortest_test.go`, `modproxy.go`, `tools.go`, `toolsdir.go`, `vulndb.go` | The 32 findings of that package | 4 |
| `internal/osv/client.go`, `client_test.go`, `goog.go`, `load.go`, `load_test.go`, `ranges.go`, `record.go`, `refresh.go`, `semver.go`, `state.go`, `zip.go`; `internal/tools/gocmd.go`, `gocmd_test.go`, `main_test.go`, `pinned.go`, `real_test.go`; `internal/settings/settings.go` | The 33 findings of those packages | 5 |
| `cmd/floor/compromised_test.go`, `fix_test.go`, `lint_test.go`, `proofs_test.go`, `run_test.go`; `internal/checks/gotest.go`, `gotest_test.go`, `compromised.go`, `compromised_test.go`, `grace.go`, `lint.go`, `lint_test.go`, `lintfix_test.go`, `vulnerabilities.go`, `vulnerabilities_test.go`; `internal/report/report_test.go`; `internal/repo/tags.go`, `experiments_test.go`; `internal/suppress/judge.go`, `directive.go` | The 53 findings of those packages | 6 |
| `internal/floortest/modproxy.go`, `floortest.go`, `tools.go`, `vulndb.go`, `floortest_test.go`; `cmd/floor/pin_test.go` | `ToolchainOnPath`, `FileURL`; the pin proved through a proxy folder | 7 |
| `internal/floortest/floortest.go`, `floortest_test.go`; `cmd/floor/run.go`, `run_test.go`, `link_test.go` | `ShortTempDir`; `inCI`; the module through a link; the toolchain's link | 8 |
| `internal/repo/gitroot.go`, `gitroot_test.go`; `internal/scaffold/scaffold.go`, `texts.go`, `scaffold_test.go`, `testdata/workflow.yml`, `testdata/dependabot.yml` | `GitRoot`; the starting files, their two fixed texts and the write-once rule | 9 |
| `cmd/floor/run.go`, `run_test.go`, `init_test.go`; `internal/report/report.go`, `report_test.go` | The command `init` and its lines; the third usage line | 10 |
| `.gitattributes`, `.github/dependabot.yml`, `cmd/floor/own_files_test.go` | gofloor's own copies of what `init` writes | 11 |
| `internal/ledger/ledger.go`, `ledger.json`, `ledger_test.go` | `Row.Evidence` and its numbers | 12 |
| `internal/ledger/document.go`, `document_test.go`; `docs/ledger.md` | The readable table generated from the ledger | 13 |
| `cmd/floor/live_test.go`, `run_test.go` (`testInvocationWithoutTools`) | The typosquat and one toolchain's date, behind the tag `live` | 14 |
| `cmd/floor/evidence_test.go`, `evidence_unix_test.go` | The five measurements, behind the tag `evidence` | 15 |
| `.github/workflows/floor.yml`, `proofs.yml`; `.github/skips/*.txt` | gofloor's own workflows and the expected skips | 16 |
| `README.md`, `LICENSE` | The front page and the licence | 17 |
| `docs/evidence/template.md`, `0.1.md` | The pack's template and the pack of 0.1 | 18 |
| `internal/ledger/ledger.json`; `cmd/floor/live_test.go`; `docs/ledger.md`; `docs/evidence/0.1.md` | Every cell from the run with the network; the toolchain's day | 19 |
| `docs/specs/2026-11-18-gofloor-design.md` | The sentences this plan needs | 20 |
| `.github/skips/*.txt`; `docs/evidence/0.1.md`; `docs/specs/2026-11-18-gofloor-design.md` | The first run's audits and its measured cost; the systems of the Status paragraph | 21 |

Imports still run one way. `repo` and `ledger` import nothing of gofloor. `scaffold` imports `repo`
only. `report` gains `scaffold`'s Result as an argument of one writer, and imports `scaffold` for it.
`floortest` imports nothing of gofloor and only tests import it. `cmd/floor` calls `scaffold` and
`report`.

## Alternatives considered

### internal/scaffold

Common case: the command `init` asks for the starting files of one module and sees what was written,
what was skipped and what the user must add by hand.

**A. One call, one result**

- `func Init(moduleDir, gitRoot, dir string, strict bool) Result`, `type Result struct { Wrote,
  Skipped []File; Failed []Failure; AddByHand []File }`
- `type File struct { Display string; Data []byte }`, `type Failure struct { Display, Cause string }`
- `func Workflow(strict bool, modulePath string) []byte`, `func Dependabot(modulePath string) []byte`, and the four texts as values: `AgentsMD`, `ClaudeMD`, `GitAttributes`, `FloorJSON`

```
res := scaffold.Init(root.Dir, gitRoot, inv.dir, strict)

code := report.WriteInit(w, res)
```

**B. The plan first, then the writing** (expected to lose)

- `func Files(moduleDir, gitRoot string, strict bool) (write, print []File)`, `func Write(files []File) (wrote, skipped []string, failed []Failure)`

```
write, print := scaffold.Files(root.Dir, gitRoot, strict)
wrote, skipped, failed := scaffold.Write(write)
```

Third design: C, a value that holds the folder and writes itself, `scaffold.Plan{...}.Write()`; it
saves one argument and hides the two rules of G72 and G73 in a state.

| Criterion | A | B |
| --- | --- | --- |
| Ease of use for the common caller | One call | Two calls, and the caller keeps the two lists in the order of G75 |
| Interface size | 1 operation, 4 types | 2 operations, 2 types |
| Generality | Any caller that wants the texts too (`Workflow`, `Dependabot`) | The same, with the split repeated |
| Information hidden | Which file goes where, the write-once rule, the folder's mode | The split, which is the ruling |
| Implementation simplicity | One loop over the plan of G72 | Two loops, and a caller that can pass the wrong list |
| Efficiency | The same | The same |

Pick: A.

Losers: B, because the caller would hold the order of G75 and the split of G72, and a mistake there
writes a repository file at a module's folder.

Canary kept: 2: `Workflow` and `Dependabot` name the text they build, since a test of task 11
compares a repository file with one of them and a retyped copy is what G79 forbids.

### internal/ledger (a row's evidence and the document)

Common case: a reader of `docs/ledger.md` wants one row's numbers on each repository; the test wants
to know that no cell is missing and none is a default.

**A. A row's evidence as typed cells, one per repository**

- `Row.Evidence *Evidence`, `type Evidence struct { Date string; Repos []RepoEvidence }`
- `type RepoEvidence struct { Name, Commit, Toolchain string; Findings, Time *Measurement; Read *ReadSample }`
- `type Measurement struct { Number *int; NotMeasured string }`, `type ReadSample struct { Read, WouldFix *int; NotMeasured string }`
- `func (l *Ledger) Document() []byte`

```
for _, r := range l.Rows { for _, e := range r.Evidence.Repos { if e.Findings.Number == nil && e.Findings.NotMeasured == "" { /* missing */ } } }
```

**B. One flat list of named numbers** (expected to lose)

- `Row.Evidence []Cell`, `type Cell struct { Repo, Name, Value, Why string }`, `func (l *Ledger) Document() []byte`

```
row.Evidence = []ledger.Cell{{Repo: "rollproof", Name: "findings", Value: "189"}, {Repo: "rollproof", Name: "read", Value: "10/4"}}
```

Third design: not needed; A is B with the names the document needs made fields.

| Criterion | A | B |
| --- | --- | --- |
| Ease of use for the common caller | A field per cell | A string to parse, and a name to look up |
| Interface size | 1 field, 4 types, 1 operation | 1 field, 1 type, 1 operation |
| Generality | A lint row and a row of another check differ by which cells are set | Any number, and no way to tell a missing one from a zero |
| Information hidden | The shape of one row's numbers | Nothing: the strings are the document |
| Implementation simplicity | `Parse` refuses an unknown field, so the JSON is the shape | A switch on the name in the document |
| Efficiency | The same | The same |

Pick: A.

Losers: B, because G88's test must tell a measured zero from a number that was not measured, and a
string `"0"` and a string `"not measured"` are told apart only by a convention no type holds.

### internal/report (the lines of `init`)

Common case: `init` has written some files, skipped others and failed on one, and prints the lines of
G75 to G76.

**A. One writer that takes `scaffold`'s result**

- `func WriteInit(w io.Writer, res scaffold.Result) int`

```
return report.WriteInit(w, res)
```

**B. The command prints the lines itself** (expected to lose)

- `report.InitLine(path string) string`, `report.InitFailure(path, cause string) string`, and the command writes each to `inv.stdout`

```
for _, p := range wrote { fmt.Fprintln(w, report.InitLine(p)) }
```

Third design: not needed; A keeps the one escape and the one write of `writeParts`.

| Criterion | A | B |
| --- | --- | --- |
| Ease of use for the common caller | One call | A loop in the command |
| Interface size | 1 operation, no type of its own | 2 operations |
| Generality | The same shape as `WriteFix` | Only `init` |
| Information hidden | The escape, the blank lines between parts, the `Result:` line | The escape is in `report`, the order in the command |
| Implementation simplicity | One `parts` build | A second writer of lines beside `writeParts` |
| Efficiency | The same | The same |

Pick: A.

Losers: B, because a line written outside `writeParts` is a line that misses the escape of 7, rule
11, and the spec's section 16 records, on 2026-11-21, that no other writer of standard output was
found.

### internal/repo (a line of many tags; the git root)

Common case: the tag discovery meets a build line that names 17 tags, and `init` wants the git root of
the module.

**A. An error return, and a walk of its own**

- `func DiscoverTags(m *Module, toolchain string) (TagPlan, error)`, `const maxTagsInALine = 16`
- `func GitRoot(dir string) (string, bool)`

```
tags, err := repo.DiscoverTags(p.m, p.goCmd.Toolchain)
if err != nil { p.stop("build tags could not be discovered", lines(err)) }

root, ok := repo.GitRoot(m.Dir)
```

**B. The cap as a plan value and a package variable for the root** (expected to lose)

- `TagPlan.TooManyTags string` and `var GitRoot string`

```
if tags.TooManyTags != "" { /* the check reads it */ }
```

Third design: not needed; A is the two seams the runner and `init` need, and nothing else.

| Criterion | A | B |
| --- | --- | --- |
| Ease of use for the common caller | One error to handle, one pair to read | A field to test at each caller, a value that a second call overwrites |
| Interface size | 2 operations, 1 constant | 1 field, 1 variable |
| Generality | The runner stops the module; a test with no runner reads the error | A plan that a caller may ignore |
| Information hidden | The walk and the count | Neither |
| Implementation simplicity | Two small functions | A field that every reader must check |
| Efficiency | The same | The same |

Pick: A.

Losers: B, because a caller that ignores the field hides the files behind the line, which is the
failure G61 rules out.

### internal/floortest and cmd/floor (the pin, the socket path, the link)

Common case: three tests need the same two things the suite already builds: a `PATH` entry that puts
the toolchain under test first, and a folder short enough for a Unix socket's path.

**A. Three small helpers**

- `func ToolchainOnPath(t testing.TB) []string`, `func ShortTempDir(t testing.TB) string`, and `TestTheModuleCanBePinned`'s zip function in the test file

```
env := floortest.Env(t, floortest.ToolchainOnPath(t)...)
dir := floortest.ShortTempDir(t)
```

**B. Each test builds its own** (expected to lose)

- The link in `pin_test.go`, the socket folder in `run_test.go`, a third copy in `floortest_test.go`

```
link := makeLink(t, floortest.Toolchain(t))   // a third copy of linkToolchain's rules
```

Third design: not needed; A is what `ModuleProxy` and `ToolProxy` already share.

| Criterion | A | B |
| --- | --- | --- |
| Ease of use for the common caller | One call | A copy per test |
| Interface size | 2 operations | 0 |
| Generality | The pin's test, the link's test, the socket's subtest | One test each |
| Information hidden | Which toolchain, how the link is made, where the short folder comes from | Nothing |
| Implementation simplicity | `toolchainFirst` becomes `ToolchainOnPath`'s body | Two more copies of a skip and a link |
| Efficiency | The same | The same |

Pick: A.

Losers: B, because `linkToolchain`'s two skips (no toolchain in the cache, no link allowed here)
would be written three times and only one copy would be corrected.

Design delta: better, because `repo` gains the two seams a caller needs and hides their rules,
`report` gains one writer for one command, and `floortest`'s third copy of a link is removed.
Better design: a caller of `DiscoverTags` can no longer ignore a line of 17 tags, and `init`'s
caller cannot write a file a second time.

## Fixed texts

Every text this plan fixes, once. A text built from a value of the repository or the machine is
escaped through `checks.Printable` where the code builds it, and every line goes through `report`'s
one escape (7, rule 11). `<path>` is a slash path, and in `init`'s lines it is the file's path from
the directory the command ran in, but for the two files to place at the git root, which are named by
their path from the git root (G75, G76).

**The starting files** (`internal/scaffold`; G79):

| File | Text |
| --- | --- |
| `AGENTS.md` | The instruction file of section 10, below, byte for byte |
| `CLAUDE.md` | `@AGENTS.md` and a newline |
| `.gitattributes` | `* text=auto eol=lf` and a newline (H14, section 1) |
| `floor.json` | `{`, then `  "profile": "strict"`, then `}`, each with a newline; only with `--profile strict` |
| `.github/workflows/floor.yml` | `Workflow(strict, modulePath)` of G80 |
| `.github/dependabot.yml` | `Dependabot(modulePath)` of G81 |

The instruction file, the whole of `AGENTS.md` (section 10):

```
## Quality floor
Before every commit, run `go tool floor check` and make it pass.
- Run `go tool floor fix` first. It tidies `go.mod` and `go.sum` and formats the code.
- Never weaken the floor to get to green. Do not edit `floor.json` or delete a test.
- A suppression is `//nolint:<rule> // <reason>` on the one line it is for.
  The reason says why the rule is wrong here.
- Exit code 2 means the check could not run. Do not change code to fix it.
  Report the output.
- If `go tool floor check` prints no `Result:` line, it did not start. Do not change
  code to fix it. Report the output.
```

The workflow, at the git root and standard (G80). The strict text differs in its `cron` line alone,
which is `cron: '23 6 * * *'` in place of `cron: '23 6 * * 1'`:

```yaml
name: floor
on:
  pull_request:
  push:
  schedule:
    - cron: '23 6 * * 1'
  workflow_dispatch:
permissions:
  contents: read
jobs:
  floor:
    if: ${{ github.event_name != 'push' || github.ref == format('refs/heads/{0}', github.event.repository.default_branch) }}
    runs-on: ubuntu-latest
    timeout-minutes: 30
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - uses: actions/setup-go@b7ad1dad31e06c5925ef5d2fc7ad053ef454303e # v7.0.0
        with:
          go-version-file: go.mod
      - run: go tool floor check
        if: ${{ github.event_name == 'pull_request' || github.event_name == 'push' }}
      - run: go tool floor check vulnerabilities compromised
        if: ${{ github.event_name == 'schedule' || github.event_name == 'workflow_dispatch' }}
```

Nested, with `modulePath` the module's path from the git root, three lines are added under `floor:`
and the Go version's line changes:

```yaml
    defaults:
      run:
        working-directory: "<modulePath>"
```

and `go-version-file: "<modulePath>/go.mod"` in place of `go-version-file: go.mod`. `modulePath` is
written as a YAML double-quoted scalar with a backslash and a quote escaped (G76).

The Dependabot file, at the git root (G81):

```yaml
version: 2
updates:
  - package-ecosystem: gomod
    directory: "/"
    schedule:
      interval: weekly
    allow:
      - dependency-type: all
  - package-ecosystem: github-actions
    directory: "/"
    schedule:
      interval: weekly
```

Nested: `directory: "/<modulePath>"` for the `gomod` entry (a backslash and a quote escaped, as the
workflow's paths are) and `"/"` for `github-actions`.

**The lines of `init`** (G73 to G77):

| Case | Text |
| --- | --- |
| A file written | `wrote <path>` |
| A file or a link at the path | `skipped <path>: it is already there` |
| A folder at the path | `could not write <path>: <the error, escaped>` |
| A file that cannot be written | `could not write <path>: <the error, escaped>` |
| The module is not at the git root | `The module is not at the root of the git repository. Add these files by hand, at the root:` |
| Each of the two, in turn | `--- <path> ---`, then the file's whole text, then an empty line |
| The last line before the result | `To make the job floor required before a merge is a setting of the repository, which gofloor cannot make.` |
| The last line | `Result: DONE` when every file is written or skipped; `Result: ERROR (<the paths>)` else, the paths in write order, joined by `, ` |

**The usage** (G78): the two lines `Usage: go tool floor check [check ...]` and
`       go tool floor fix`, then `       go tool floor init [--profile strict]`, then
`Valid checks: <names>` and `Result: ERROR (<cause>)`. The command's own causes:
`init takes no argument: "<word>"`, `unknown flag "<flag>"`,
`--profile takes one value, strict`, `--profile names strict only: "<word>"`, and the
unknown-command and no-command causes as they are.

**The cap's error** (G61): `<file>: the build line names <n> tags, more than the 16 gofloor
discovers in one line`, and the note of every check of the stopped module:
`build tags could not be discovered` (G62).

**The document's own texts** (G87): the title `# The ledger`; the sentence
`This file is generated from the ledger that gofloor ships with; the command that writes it again is
 go test ./internal/ledger -run TestTheDocumentMatchesTheLedger -update.`; `## Supported Go
releases`, one line; `## Tools`, one line for each; then one `## <check>` section for each check in
the order of section 5.

**The README and the licence** are texts of their own: the README in task 17, at most 150 lines; the
licence a file of 11,358 bytes whose SHA-256 is
`cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30` (H21; G106).

**The skips' files** (G93): `.github/skips/Linux.txt`, `macOS.txt` and `Windows.txt`, each one
test's name to a line, in byte order as `LC_ALL=C sort -u` gives it, no empty line; task 16 gives the
three as they stand before task 21.

## Decisions that need the maintainer's word

Each was a place where the plan would build what the spec does not say, or says otherwise: what is
built, why, the alternative, the cost if wrong, and the spec's place by section, rule, mechanic,
point or bullet. Tasks cite them as U1 to U18. Each needs the word named beside it, and task 19,
20 or 21 carries the ones that need the network, the spec or Actions.

- **U1. The cap is plan 4's first task and not a pull request of its own** (G61 to G63). Built: a
  build line that names more than 16 discovered tags is an error of the module's discovery, and exit
  2. Why: the walk is exponential (H19: 40 ms for a line of 16 tags, 87 ms for 17, and the time
  doubles with every tag), and about 25 tags hang `floor check` with no `Result:` line. Alternative:
  a pull request of its own from `main`, which costs a push, a description and a merge before any
  adopter exists. Cost if wrong: a repository with a build line of 17 custom tags gets exit 2 until
  the line is split; the message names the file. Spec 5, rule 3.
- **U2. The toolchain the module names: `go1.27.4`** (G65). Built: `toolchain go1.27.4` in gofloor's
  `go.mod`, after the `go` line. Why: at `go 1.26.0` gofloor's own module has 48 advisories of the
  standard library with a finding, 29 of them called (plan 3's trial H10), so it fails its own floor
  until its `go.mod` names a patched toolchain (6.2, rule 4); go1.27.4 is the newest on the
  maintainer's machine and the suite passes under it (H13); the line changes nothing for an adopter
  (H15, section 2). Alternative: no line, and the own check fails `vulnerabilities` in every job.
  Cost if wrong: gofloor's own tests and its own check run under go1.27.4; the real database decides
  whether a later patch is needed, on the maintainer's word (task 19). Spec 8, mechanic 2; 9.4.
- **U3. The findings: fixed by hand, two suppressions** (G66, G67). Built: the 118 findings that
  remain after `fix` are fixed as their messages say, in three tasks, with two suppressions and no
  loosened setting. Why: the rows were earned by plan 3's trials and the rule set is not tunable (2,
  point 8). Alternative: a setting of a row loosened for gofloor's own tree. Cost if wrong: about
  400 changed lines in tests and six packages; the suppressions are two lines that a later release
  can undo. Spec 9.4; 2, point 8.
- **U4. `floor.json` of profile `strict` committed at the root** (G65). Built: gofloor's repository
  carries the file `init --profile strict` writes. Why: 9.4 asks that gofloor pass its own check
  under `strict`, and a run reads only the root module's `floor.json` (5, rule 7). Alternative: the
  workflow writes the file before the check, which hides it from a local run. Cost if wrong: a local
  `go run ./cmd/floor check` without the network ends in `PASS with gaps`, as today. Spec 9.4; 5,
  rule 7.
- **U5. A test that the module can be pinned** (G68 to G70). Built: `TestTheModuleCanBePinned` serves
  gofloor's own tree from a proxy folder at `v0.0.0` and pins it with `go get -tool`. Why: the pin is
  the seam the adoption needs (13.2, step 1) and no test proves it; plan 1's deferred row gives the
  tag and the publication to the maintainer, and the publication cannot be undone. The trial found
  that a zip made by another rule is refused (H15, section 1). Alternative: no test; the first `go
  get -tool` against the proxy is the proof. Cost if wrong: one test that builds gofloor once more
  in each gate form (H23: under a second with a warm build cache). Spec 4.1; 13.2, step 1; 9.2.
- **U6. The workflow's text** (G80). Built: the YAML above. Why: the spec gives the workflow's
  properties and not its lines (10). Alternatives: the expression
  `${{ github.event.repository.default_branch }}` inside `on.push.branches`, which the documentation
  does not support and which, unevaluated, matches no branch (H20, section 1); `ubuntu-24.04` for a
  runner that does not move. Cost if wrong: every adopter has the file and may edit it (4.5); its
  first run on Actions proves it (task 21, and the first adopter's adoption). A push to any branch
  other than the default branch starts a run whose `floor` job is skipped, since the job runs for a
  push only to the default branch; the job is never skipped for a pull request, so a required check
  is always run there (H20, sections 1 and 9). Spec 10; 6.1; 8.
- **U7. The line that names the setting** (G77). Built: the sentence above, the last line before
  `Result:`. Why: the job to require is the one step `init` cannot make (10), and the spec says
  `init` prints what to add by hand. Alternative: only the README names it. Cost if wrong: one line
  of output that a later release removes. Spec 10.
- **U8. The evidence and the document** (G84 to G88). Built: `Row.Evidence`, the numbers of a
  machine, `docs/ledger.md` and two tests. Why: 9.2 asks for the evidence in the row, the generated
  document and the test that fails when the two differ; no plan built them. Alternatives: the
  document under `internal/ledger` (not readable on the repository's front page); a `go generate`
  directive. Cost if wrong: one file of about 200 lines to keep; the test names the command. Spec
  9.2; 9.1, point 4.
- **U9. gofloor's Dependabot file is `init`'s text** (G82). Built: `.github/dependabot.yml` with the
  text of G81, and a test that holds it, `.gitattributes` and `floor.json` byte for byte equal to
  `scaffold`'s texts. Why: the repository then carries what an adopter gets. Alternative: a file of
  gofloor's own with the `gomod` entry left out (gofloor has no dependency to update). Cost if
  wrong: one entry that proposes nothing. Spec 14, points 1 and 2; 4.5.
- **U10. The runner labels are pinned** (G90). Built: `ubuntu-24.04`, `macos-15` (arm64),
  `windows-2022` (H20, section 6(a)). Why: a proof that moves with `-latest` changes without a
  commit. Alternative: `-latest` on each, which follows the system's versions until a label retires,
  then fails. Cost if wrong: a move of three labels when GitHub retires one. Spec 9.4.
- **U11. The own check runs on Linux only** (G95). Built: the job `floor` on `ubuntu-24.04`; the
  proofs run the suite on three systems. Why: the cost of a macOS job is ten times a Linux one's
  (H20, section 6(c)). Alternative: the job `floor` on three systems, about 45 Linux-minutes' worth
  more a run. Cost if wrong: a failure of the own check that only macOS or Windows shows is not seen by
  the job `floor`; the proofs run the suite on those systems and would show a failure of the code
  or of a test, but not one that only the check shows, such as a lint finding or a gap. Spec 9.4; 9.3.
- **U12. The live tests** (G97, G98). Built: two tests behind `//go:build live`, and the job `live`;
  the job `floor`'s own check is the other half of 9.3, since its `vulnerabilities` and `compromised`
  reach the real database and the real archive (G97). Why: 9.3 asks for `vulnerabilities` and
  `compromised` against the live sources and for the real typosquat, and 14 point 10 for
  the date of one toolchain; no test reaches the network today. Alternative: the checks by hand in
  the workflow's steps, which no test can repeat. Cost if wrong: two tests that need the network and
  the word once. Spec 6.4, Fixture; 9.3; 14, point 10.
- **U13. The portability fixes** (G99, G100, G104). Built: `ShortTempDir`, `inCI` without case on
  Windows, and the test of the toolchain's link. Why: the readings of H17 found them; none changes a
  verdict. Alternative: leave them; the first run's audit lists the socket subtest among the skips of
  two systems, and `ci=true` reads as not CI on Windows. Cost if wrong: one helper, one comparison
  and one test. Spec 5, rule 6; 4.4; 9.4.
- **U14. The README and the licence file** (G105, G106). Built: `README.md` and `LICENSE`. Why: 14
  point 17 asks for both with the first code, and no plan wrote them; the repository becomes public
  at step 3 of 13.3. Alternative: licence headers in every file. Cost if wrong: a text to edit; a
  public page. Spec 14, point 17; 8; 13.3.
- **U15. The evidence tests** (G107 to G109). Built: five tests behind `//go:build evidence` that
  print Markdown and change no file. Why: every minor ships its numbers (11, point 3) and an agent
  prepares the pack (9.6); by hand that is about fifty commands and as many numbers copied.
  Alternative: a written procedure and a hand-filled pack. Cost if wrong: about 400 lines of tests
  that the gate never runs. Spec 9.6; 9.1, point 4; 11, point 3.
- **U16. The canary is measured on the maintainer's machine and not in CI** (G110). Built: the
  evidence tests run on a local copy of the canary at a pinned commit; nothing of the canary is
  copied. Why: 14 point 4 allows either; a job would spend minutes to read a repository whose numbers
  move only with a new commit. The spec's sentence that the canary "carries no licence" is out of
  date: its `LICENSE` is the MIT licence, tracked since its first public release (H14, section 4;
  H16, section 3(a)), and the spec's wording says so. Alternative: a job that clones the canary at
  its commit on every run. Cost if wrong: one more job. Spec 14, point 4.
- **U17. The spec's wording** (G112). Built: one commit of seventeen items, each with the spec's place
  and the old and the new words, in "Spec wording this plan assumes". Why: the plan builds what the
  spec does not say, and the spec changes only on the maintainer's word. Cost if wrong: one commit to
  revert. Spec, the places named in the list.
- **U18. The ledger names the first adopter and the canary by the names the spec uses.** Built: each
  row's evidence holds a `repos` list whose entries are `rollproof` and `github/gh-actions-lock`; the
  document's tables head their columns with those names; the README names neither repository, and
  the repository names the canary through the document (14, point 4). Why:
  9.1 point 4 asks for the numbers on rollproof and the canary, and a column headed "the first
  adopter" hides which code the numbers describe; the spec already names both (3; 9.1; 9.5; 14,
  point 4). Alternative: two columns headed `the first adopter` and `the canary`, and the numbers
  unlabelled. Cost if wrong: one word in a data file and in the document. Spec 9.1, point 4; 14,
  point 4.

**The three words this plan hands over** (13.3, steps 3 and 5): publishing the repository, tagging the
release candidate, and approving the pack. The plan names them and dates none.

## Choices the plan makes

Each changes nothing the spec fixes. Tasks cite them as Z1 to Z28.

- **Z1.** The own floor's environment is G59's three values and `GOMODCACHE`, which names a folder
  under the scratch folder, so that the machine's module cache is read through `GOPROXY` alone and
  nothing is written in it (plan 3's "Commands you run"; H11, "What ran" set it).
- **Z2.** `maxTagsInALine` is unexported in `repo`; the count is `len(named)` tested before each of
  the two calls of `smallestSet`, and the error's path is the file's slash path from the module.
- **Z3.** `init` writes and prints its files in one order: `AGENTS.md`, `CLAUDE.md`,
  `.gitattributes`, `floor.json`, then `.github/workflows/floor.yml`, `.github/dependabot.yml`; the
  module's files first, as G76's place of the printed ones requires.
- **Z4.** `scaffold.Init` has no error return: every failure is a row of `Result.Failed`, so that
  `init` goes on with the other files (G74).
- **Z5.** `repo.GitRoot` stops at any entry named `.git`, read with `os.Lstat`: a folder, a file or a
  link. H14's six layouts have a folder or a file (section 2); a link is the third kind a checkout
  can hold, and the walk treats it as the root.
- **Z6.** With no git root, the module's folder is the git root (10), so every file is written there;
  G72's parenthetical "(or there is no git root)" is read as naming a case in which the module's
  folder *is* the git root. The alternative reading would make G76's fixed sentence false and would
  leave a new project without its workflow before `git init`.
- **Z7.** The evidence's JSON names are `date`, `repos`, `name`, `commit`, `toolchain`, `findings`,
  `time`, `number`, `read_sample`, `read`, `would_fix` and `not_measured`; each cell is a pointer,
  so that a number that was not measured is the sentence and never a zero.
- **Z8.** The ledger's two repositories are named as U18 says.
- **Z9.** `TestEveryRowHasEvidence` lives with the fields, in task 12; `TestTheDocumentMatchesTheLedger`
  lives with the document, in task 13.
- **Z10.** The document's own texts are those of "Fixed texts"; each row's texts are written as they
  are with every character Markdown reads escaped by a backslash before it.
- **Z11.** The document's test rewrites `docs/ledger.md` only under `-update`, a flag of the test.
- **Z12.** The three files of expected skips are named after the values of `RUNNER_OS`: `Linux.txt`,
  `macOS.txt`, `Windows.txt`.
- **Z13.** Task 6's gate is `check build lint`; its own verification also runs
  `check tidy build lint test`, the state G67 gives.
- **Z14.** Task 8 also carries the two tests of G101 and G104, which need no host but this one to run
  and no fix at all; the brief's item 8 names the socket path and `inCI`, and the cut is the plan's
  (G58).
- **Z15.** The pin's test builds the zip by one function of its file, and gives its module cache of
  its own a `t.Cleanup` that makes every folder writable, as `ModuleProxy` does (`internal/floortest/modproxy.go`),
  since the Go command leaves it read-only (G69; H23, "Surprises").
- **Z16.** The live tests' `go.mod` for the typosquat is `module example.com/typo`, an empty line,
  `floortest.GoLines(t, "1.26.0")`, an empty line and `require github.com/boltdb-go/bolt v1.3.1`, with
  a newline at the end, and no Go file beside it. `GoLines` names the toolchain under test, which the
  environment's `GOPROXY=off` needs: without its line the module would ask for go1.26.0.
- **Z17.** The evidence tests print one Markdown table for each measurement, headed by the
  repository's name from `FLOOR_EVIDENCE_NAME`, and change no file; their helpers are
  `evidenceRepo(t)`, `evidenceName(t)` and `printTable(t, title string, rows [][]string)`.
- **Z18.** The README is one file of at most 150 lines, in the order of G105's sections.
- **Z19.** `init`'s usage is three lines and sits where the two are now (G78); `report.WriteUsage`
  gains the third line for every cause, since `init`'s causes print it too.
- **Z20.** The YAML quoting of a module's path lives in `scaffold`, one function, so that the
  workflow and the Dependabot text quote a path the same way; the Dependabot `directory` is a
  double-quoted scalar too, `"/"` at the git root.
- **Z21.** `floortest.fileURL` becomes `FileURL`, exported, since task 7's test builds a proxy
  address and a second copy of the rule would drift on Windows' drive letters (G69; plan 3's Y22).
- **Z22.** The child of `TestEvidenceEachCheck` runs with `HTTPS_PROXY` naming a local address that
  refuses and `NO_PROXY` empty, so that `compromised` and `vulnerabilities` are gaps and no request
  leaves the machine; the check runs as a process and has none of the run's seams (G107, G108(c);
  H17, section 6 measured the two so).
- **Z23.** `proofs.yml` puts both toolchains in each job's module cache with two steps, one for each
  value of the matrix, in place of G90's one line with "the other toolchain of the matrix", which
  has no expression for a two-value matrix; the effect is the one G90 names (G104).
- **Z24.** `floor.yml`'s two jobs carry `concurrency` of their own, since one workflow-level group
  would make the two jobs cancel each other and the groups must differ from `proofs.yml`'s anyway
  (G94; H20, section 7); and the `proofs.yml` group has the prefix `proofs-`, so that a push cancels
  the run of one workflow and never the other's.
- **Z25.** The two files that `init` prints for the git root are named by their path from the git
  root, which is where they go, and not by their path from the folder the command ran in; G75's rule
  names the files the run writes (G75, G76).
- **Z26.** A third variable of the evidence tests, `FLOOR_EVIDENCE_LIVE`: when it is set,
  `TestEvidenceTimes` and `TestEvidenceEachCheck` give their runs the real archive's address, the
  real database's address and the real date lookup, and the child of the second no refusing proxy;
  without it they use the suite's and reach no address. The alternative: two more files behind
  another tag, or a flag of the test. The cost if wrong: one variable read in three places.
- **Z27.** `testInvocation` is split: `testInvocationWithoutTools` fills every seam but the tools'
  folder, and `testInvocation` calls it and adds `builtTools(t)`. The live tests call the first,
  since `compromised` needs no tool and the job `live` then fetches and builds none (G97). The
  alternative: the two commands of the fetch step in the job `live`, which would build two tools
  for a check that needs neither. The cost if wrong: one helper of ten lines.
- **Z28.** The standard workflow at the git root and the Dependabot file at the git root are copied
  once into `internal/scaffold/testdata/`, byte for byte, and one test holds what `Workflow` and
  `Dependabot` build to the copies and the strict and the nested forms to the copies' lines of
  difference; task 9 names the copies' SHA-256 (H26). The alternative: to compare a builder's text
  with itself, which proves no fixed text. The cost if wrong: two files to keep beside the plan.

## Changes made while the plan is executed

The controller's changes, in the series UU, will be written here as they are ruled, each with what
made it: its task, a review's finding or a run. The task files are as they were approved; where they
differ from this section, this section says what the code does.

- **UU1.** Where the runner stops a module, it escapes the cause as `prepare` does for the other
  stops, `[]string{checks.Printable(err.Error())}`, and a unit test of the runner holds it,
  `TestATagDiscoveryErrorIsEscaped`, whose file name holds one character that `Printable` escapes.
  Made by: task 1's review and the controller's reading of the spec, against the plan's
  `lines(err)`. Why: the spec is the binding authority, and the escape of a stop's cause is the
  rule every other stop follows. Cost if wrong: one line, one test and one entry of this section.
- **UU2.** The two trailing comments of a test literal stand on lines of their own, above their
  elements, so that gofmt of 1.26 and of 1.27 agree and `fix` leaves the literal alone. Made by:
  the controller, before task 2's review, running gofmt under go1.26.0. Why: task 16's proofs job
  runs `gofmt -l cmd internal` under each of its two toolchains and fails on a path, so as the
  commit stood the three Go 1.26 jobs would fail at their first run on Actions.
  Cost if wrong: one literal of a test file, whose comments moved from the line's end to the line
  above.
- **UU3.** Both `noctx` calls take `tb.Context()`. Made by: task 4's review; it rules the calls of
  tasks 4, 5 and 8. Why: the brief's Interfaces block says "the caller's context" and its Step 2
  says `context.Background()` "where the test has no context", which is false for a `testing.TB`
  of Go 1.26: the plan contradicts itself and its reason is wrong. Cost if wrong: one argument at
  two calls; a command of a test is now cancelled with the test.
- **UU4.** The brief's Step 2 is wrong where it expects `Result: PASS` for
  `check tidy build lint test` with no network: `test` runs `compromised` through `After`, and
  with no network and no copy of the archive that check is a named gap, so the run ends
  `PASS with gaps (compromised)`. The gate's own floor, `check build lint`, is what must end
  `PASS`. Made by: task 6, the implementer's report, against the plan's sentence. Why: the
  implementer was right about what the code does. Cost if wrong: one line of a README.
- **UU5.** With the own floor's four values and a scratch `GOMODCACHE` (Z1), the own floor's `test`
  check runs gofloor's own suite, which builds the two pinned tools from the download folder of
  the `GOMODCACHE` it reads; on a cold scratch that folder holds only what the earlier checks
  built (golangci-lint's modules, not govulncheck's), so Step 2's second command needs a copy of
  the tools' download entries in the scratch cache, as the implementer made from the machine's
  cache with no download. Made by: task 6, an observation of the implementer's. Why: it is an
  observation about the plan's Step 2, not a defect of the code; the jobs of task 16 fetch both
  tools' modules into the runner's real cache first. Cost if wrong: one sentence of a README.
- **UU6.** The sentinel `errNoMessage` is built: an unexported sentinel of
  `internal/checks/vulnerabilities.go`, returned at the clean end of govulncheck's stream alone.
  Made by: task 6's reviews. Why: the `errorlint` fix wraps with `%w` and compares with
  `errors.Is`, and `errors.Is(err, io.EOF)` read a message that ends before its value as the
  clean end under go1.26.0; both reviewers hold it the smallest right fix. Cost if wrong: one
  variable and two comparisons.
- **UU7.** `TestAStreamGofloorCannotRead` gains three streams (`{"a`, `{"a":1`, `{"a":1]`) that
  reach the two error branches, and the two rows of the commit's table name the test. Made by:
  task 6's reviews, B's Important and A's Minor. Why: the error-surface audit asks a test for
  every `mask` row, and a stream gofloor cannot read must error on every path. Cost if wrong:
  three lines of a test.
- **UU8.** The brief's "`var`" is a wording of the plan: the dead assignment's variable is
  declared with `code :=`, not with `var`, and the plan's sentence is corrected in this list.
  Made by: task 6's review, A's Minor. Why: the code declares it with `code :=`. Cost if wrong:
  none.
- **UU9.** `TestToolchainOnPath` takes its other toolchain from the machine's module cache, not by
  the patch's name: `go1.26.0` and `go1.27.4` are this machine's patches, the proofs jobs hold
  others (go1.26.11 and go1.27.4), and there the test would skip in every job and fail the job's
  audit of the skips. A helper finds the first in name order that is not the running Go and that
  `supported` accepts, skipping with its reason when there is none; task 8's test calls the same
  helper. Made by: the controller, before task 7's review. Why: the brief says "a toolchain the
  cache holds". Cost if wrong: one helper of about fifteen lines.
- **UU10.** `Init` prints the two repository files, and writes neither, whenever the module is not
  the git root, above it included (the nested text with the path `Rel` gives); a `Rel` error
  gives two `Failure`s (`the module's path from the git root cannot be computed: ...`) and
  writes nothing. Made by: task 9's reviews. Why: the Writes constraint says so, and a root-form
  text would misstate the module's place. Cost if wrong: one test and about ten lines.
- **UU11.** `GitRoot` returns an error: `func GitRoot(dir string) (root string, ok bool,
  err error)`; it stops where it cannot look (an `Lstat` error that is not "not exist", or a
  `dir` that cannot be made absolute) and decides nothing there. Task 10's `init` stops on that
  error with exit 2 and a cause, a fixed text the plan does not hold. Made by: task 9's reviews.
  Why: a quiet fallback is the maintainer's stated dislike, and the answer would otherwise be an
  outer repository's root. Cost if wrong: one return value more, and one line of output in
  task 10. Tests: `TestGitRootStopsWhereItCannotLook` (a folder with mode 0; it skips on Windows
  and as root, like the suite's other folder that cannot be read) and `TestGitRootAcceptsALink`.
- **UU12.** The README's table "Expected skips" gains a Windows row,
  `TestGitRootStopsWhereItCannotLook` (Windows ignores a folder's mode), and task 16's
  `Windows.txt` gains its line in byte order. Made by: task 9's reviews. Why: a new skip must be
  expected where it fires, and the audit fails on one that is not. Cost if wrong: one row of a
  table.
- **UU13.** `writeOnce` creates the file with `O_CREATE|O_EXCL` and looks again on "exists": a
  file or a link is skipped, a folder or a vanished entry is a `Failure`; a close that fails
  after a write is a `Failure`, and the file a failed write or close leaves is removed. Made by:
  task 9's reviews. Why: "written once, never overwritten" is the spec's promise and `O_EXCL` is
  the only atomic way to keep it. Cost if wrong: about fifteen lines, and the "exists" branch has
  no portable test.
- **UU14.** When `GitRoot` answers with an error, task 10's `init` writes nothing and ends
  `Result: ERROR (the git root could not be found: <the system's error>)`, exit 2, through
  `report.WriteUsage` with `NoUsage` and the cause escaped where it is built. Made by: the
  controller, during task 9's fix round 1. Why: the plan holds no text for an error it did not
  foresee, and a stop must say its cause in the report's one form. Cost if wrong: one line of
  output, a text to change. Recorded for task 20's item 4, if the maintainer wants it in the spec.
- **UU15.** `WriteInit` passes every `Display` and `Cause` through `checks.Printable` where it
  builds its line; `TestWriteInitEscapesWhatTheRepositoryNames` holds it. Made by: task 10's
  reviews. Why: a repository's name must never reach the output raw, and a tab is the one
  character the report's own writer keeps. Cost if wrong: one call at five places and one test.
- **UU16.** This is a wording of the plan, for this list: Z3's sentence "prints its files in one
  order" is rule 3's grouping by outcome. Made by: task 10's reviews. Why: the grouping by outcome
  is rule 3's. Cost if wrong: one sentence. The skip of the link case and `noGitRootAbove`'s are
  conditional and fire on none of the three runners (read).
- **UU17.** `scaffold.yamlScalar` also writes a line break, a carriage return and a tab as their
  two-character escapes; `TestAYamlScalarKeepsItsLine` holds it. Made by: task 10's reviews. Why:
  the text `init` prints for the git root is output, and no folder's name may split its lines or
  forge a `Result:` line; the fixed texts hold no path and do not change. Cost if wrong: three
  replacements and one test.
- **UU18.** The three lines of task 12's test are replaced: on the real ledger, two writes in the
  plan's own style with each ledger's own index for the first lint row (through the clone's
  `Findings.Number` and through the clone's `Read.NotMeasured`), each checked against the
  original; and, because no read sample of the real ledger holds a number before task 19, a
  ledger of the test's own with a number in every cell has its four `*int`s written through the
  clone while the originals keep 1, 2, 3. `Without` copies the evidence deeply (a new `Evidence`,
  new `Repos`, a new value for each cell, new pointers for each number set; nil stays nil). Made by:
  task 12, whose implementer reported the brief blocked and was right. Why: the test's
  purpose stands (a write through the clone leaves the original unchanged) and the brief's lines
  presumed numbers the data does not hold. Cost if wrong: about twenty lines of a test instead of
  three.
- **UU19.** `measuredRead`'s first side gains `*r.WouldFix >= 0`, held by a table test of the two
  helpers with the cases its fix brief lists. Made by: task 12's reviews. Why: the helper's own
  comment promises numbers that are not negative, a count cannot be negative, and task 19 writes
  these numbers. Cost if wrong: none (no read sample holds a number before task 19).
- **UU20.** An empty text of the five text columns is written `-`. Made by: task 13, a concern the
  implementer reported, ruled before the review. Why: an empty cell reads as a default where the
  ledger has a meaning (the fix is the tool's own output), and the document's own sign for what a
  row does not carry is `-`. Cost if wrong: four cells show `-` where the plan's letter shows
  nothing.
- **UU21.** The brief's `const go1260Published = time.Date(...)` is a `var` in the commit.
  Made by: task 14, whose implementer reported it as a typing error of the brief, as rule 5 asks.
  Why: a Go `const` cannot hold a function call. Cost if wrong: none.
- **UU22.** The comment's second line becomes two: "No test the gate runs gives a run this
  address: only tests behind a build tag do, and they need the network." Made by: task 14's
  review B. Why: a comment the task made false is the task's to correct, and the file is not in
  the brief's list. Cost if wrong: one comment.
- **UU23.** The unit of `Maxrss` is `kilobytes` when the figure is nearer 256*1024 than
  256*1024*1024, `bytes` otherwise. Made by: the controller, before task 15's review. Why: an
  equality on the figure cannot hold (the Go runtime adds a few megabytes: 268016 here) and would
  label Linux's kilobytes as bytes. Cost if wrong: a label.
- **UU24.** The evidence tests of this build are run under `GOTOOLCHAIN=go1.27.3` on this machine,
  as the measurement found: the worktree's go1.27.4 cannot obtain the copy's
  `toolchain go1.27.3` offline. Made by: the controller, before task 15's review. Why: the plan's
  plain command cannot run here. Cost if wrong: none (with the network the plain command works;
  task 19 decides).
- **UU25.** A check that is a gap in a run has `gap` in its cell in the tables of (b) and (c),
  never a number. Made by: the controller, in task 15's dispatch before the task started. Why: its
  printed duration is that of the fetch that failed, and no number may read as a measurement that
  was not made. Cost if wrong: two cells read `gap` where a time would stand.
- **UU26.** (d) measures every module of the copy, as `floor check lint` makes a run (one fresh
  tools folder per run; the durations summed, the findings merged), and its Findings column is
  the repository's. Made by: task 15's reviews. Why: the spec (9.6) asks for its cost on
  rollproof; the measurement is the repository's, and the single input was a shortcut.
  Cost if wrong: (d)'s numbers are the repository's instead of the root module's; a run takes
  about 16 s instead of 15.
- **UU27.** `printTable` writes the delimiter row under the header and escapes a pipe in a cell
  with a backslash; the Interfaces block's comment gains the two facts. Made by: task 15's
  review B. Why: without the delimiter row the block is no Markdown table, and a pipe in a
  message would cut the row. Cost if wrong: none.
- **UU28.** A row of (c) is the command for the check: the checks it needs first and every module
  included, as the binary measures it; its title says so; Step 2's control belongs to (b), since
  (b) prints the durations, and (c) has no control of its own on rollproof. Task 18's pack must
  say what a row of (c) is. A gap in one module makes the row `gap` (UU25), and a check whose
  outcome changed between two runs fails the test, as in (b). Made by: task 15's reviews. Why:
  that is what the binary does, as measured. Cost if wrong: the pack explains two rows.
- **UU29.** The evidence tests are run with `-timeout 90m`, each command naming it. Made by: the
  controller's run of the long trial, after task 15's reviews. Why: the plan's command has
  `go test`'s default of ten minutes, which (c) and (d) exceed and which kills the plan's own
  single command; a test cannot extend its own deadline. Cost if wrong: none. It applies to task
  19's commands and to task 18's template if it cites the command.
- **UU30.** `.github/skips/Windows.txt` spells its nine subtests as `go test -json` does, each
  space an underscore. Made by: task 16's review A. Why: the audit compares the stream's names
  with the file's, and the plan spelled them as the source does. Cost if wrong: nine lines of a
  file.
- **UU31.** `proofs.yml` carries `concurrency` at the workflow level, its group and its flag
  unchanged. Made by: task 16's review A. Why: a matrix job is six jobs, and six jobs in one group
  with `cancel-in-progress: true` cancel one another, while at the workflow level the member of
  the group is the run. Cost if wrong: none that is not seen at the first run (the six jobs of a
  pull request's newer run start together or they do not).
- **UU32.** The job `live` fails closed: its step writes the stream of `go test -tags live -json
  -count=1 -run '^TestLive' ./cmd/floor` to `$RUNNER_TEMP/live.jsonl`, exits with the command's
  code after printing the stream's `output` lines, and, on 0, exits 1, naming each that is
  missing, unless the stream holds a `pass` event for each of the two live tests, named in the
  step. Made by: task 16's reviews A and B. Why: a green job that ran no live test is a silent
  pass of two proofs. Cost if wrong: about ten lines of a workflow, at its first run.
- **UU33.** The job `floor` gains the step "Put both toolchains in the module cache" (the two
  lines `proofs.yml` has), and the test step of `proofs.yml` prints the stream's `output` lines
  beside its `fail` lines. Made by: task 16's review B. Why: two portability proofs skip where
  the module cache holds one toolchain only, and a log that says what failed but not why costs a
  rerun. Cost if wrong: two steps more, about ten seconds each.
- **UU34.** The README's list "What is not in this version" gains the analysis of cgo code, in the
  design's words made shorter (a file that imports `"C"` is compiled by the tests where cgo is
  on, and is not vetted, linted or scanned). Made by: task 17's review B. Why: the design's
  section 15 names it, the checks analyse with cgo off (`internal/tools/gocmd.go`, `Analyse`),
  and a reader with cgo code would believe it checked. Cost if wrong: two lines of the README.
- **UU35.** The same list gains the template for new projects, colour, and releases, signatures,
  software bills of materials and container images. Made by: task 17's review B. Why: the
  design's section 15 names them and a reader may look for them in the page. Cost if wrong: two
  lines of the README (145 lines after the round, under the cap of 150).
- **UU36.** The variables sentence says of the test run "the host's `GOOS` and `GOARCH`,
  `CGO_ENABLED` and the CPU level". Made by: task 17's reviews A and B. Why: `OnHost` sets the
  host's `GOOS` and `GOARCH` too (`internal/tools/gocmd.go`, `hostEnv`), so "every other variable
  passes through" was not true of them. Cost if wrong: one line.
- **UU37.** The `vulnerabilities` row states what the check verifies: "No dependency and no
  package of the standard library has a known vulnerability whose published fix is past the
  profile's grace period." Made by: task 17's review B. Why: the row gave the finding's defect
  class under the head "What it verifies", and the code fails an advisory past grace and no other
  (`internal/checks/vulnerabilities.go`). Cost if wrong: one row's wording.
- **UU38.** The README's `vulnerabilities` row becomes "No dependency and no package of the
  standard library has a known vulnerability that counts for the profile and whose published fix
  is past the profile's grace period." Made by: task 17's re-review A of fix round 1. Why: the
  profile has two dials and the row of UU37 named one, so it stated more than the default profile
  verifies. Cost if wrong: one row's wording. It supersedes UU37.
- **UU39.** The README's cgo sentence becomes "A file that imports `"C"` is not vetted, linted or
  scanned; only a test run with cgo on can compile it." Made by: task 17's re-review A of fix
  round 1. Why: the sentence of UU34 affirmed that the tests compile such a file, which is false
  for a module whose files all import `"C"` and for a test file behind `cgo && !race` on a host
  with a race detector, and a sentence that says what no run does is true in every case where
  the design's own qualifier would leave the second false. Cost if wrong: one sentence of the
  README. It supersedes UU34.
- **UU40.** The README's `vulnerabilities` row becomes "No dependency and no package of the
  standard library has a known vulnerability that counts for the profile, has a published fix and
  is past the profile's grace period." Made by: task 17's re-reviews of fix round 2. Why: a
  finding that counts fails once its own grace period is over (the design's 6.2, rule 1), one
  with no published fix never fails (rule 3), and the row of UU38 hung the period on the fix.
  Cost if wrong: one row's wording. It supersedes UU37.
- **UU41.** A line of the evidence template names a test by its name and a run by what it is,
  never by a task's number, a ruling's letter or a trial. Made by: the controller, at task 18's
  dispatch. Why: committed text names no working paper (the plan's rule for every committed
  text), and the brief's own rule 1 cites task numbers ("task 21's runs"). Cost if wrong: the
  wording of the template's lines.
- **UU42.** The pack publishes no finding's file, line or message of either repository, not in an
  appendix; the read sample waits for a reader. Made by: the controller, at task 18's dispatch.
  Why: the design's 14, point 4, has gofloor publish only the counts of a repository's findings,
  and the findings test prints the first ten findings of each rule. Cost if wrong: the pack's
  read-sample cells stay `not measured yet`.
- **UU43.** (b)'s `vulnerabilities` time is `not measured yet` in the pack (it was taken against
  the suite's made-up database, with no network), as are the findings after `fix` and the read
  samples. Made by: the controller, at task 18's dispatch. Why: a cell that reads as a measurement
  where none was made is the worst defect the pack can have. Cost if wrong: cells a reader takes
  for measurements against the real database.
- **UU44.** The pack's sentence on the canary says that one module of its build is not on this
  machine, so its run needs the network; the cells' cause ("the canary's run needs the network")
  stands; the pack does not name the module. Made by: task 18's review A. Why: the direct
  requires are present, the graph needs one that is not, and gofloor then checks nothing.
  Cost if wrong: one sentence of the pack.
- **UU45.** The Windows cell's cause and the template's peak line say that Go's standard library
  does not report the peak memory of a child on Windows (the design's 14, point 14), not "the
  system", which the plan's own ruling said. Made by: task 18's reviews. Why: Windows has an
  interface for it and the standard library does not expose it, and a false cause closes an open
  point. Cost if wrong: one cell and one line.
- **UU46.** The wall-time and CPU section and the peak-memory section each gain the canary: one
  line after each of the three tables, "On the canary: not measured yet: the canary's run needs
  the network"; the template's lines for those sections say "on the first adopter and on the
  canary". Made by: task 18's review B. Why: 9.6 asks the medians on the same repositories and
  the design's 14, point 4, confirmed by the maintainer, lets the pack publish the canary's run
  times and memory; the cost of each lint rule stays on the first adopter, as 9.6 says.
  Cost if wrong: three lines of the pack and two of the template.
- **UU47.** A cell whose check was a gap in the run reads "not measured yet: the check was a gap
  in that run, which had no OSV archive" (`compromised`) or "... which had no vulnerability
  database" (`vulnerabilities`), not `gap` alone. Made by: task 18's reviews. Why: the brief's
  rule 2 has every unmeasured cell read `not measured yet: <why>`, and the pack's introduction
  promises it. Cost if wrong: ten cells' wording (two in (b)'s table, three and three in (c)'s,
  two in the peak table). It supersedes UU25.
- **UU48.** In the template, "(from 0.2 also on the template's sample program)" modifies the
  findings before and after, not those after `fix` alone. Made by: task 18's review A. Why: 9.6
  says so. Cost if wrong: one line.
- **UU49.** The template drops "No section repeats them." A section states what its log's own
  heading states of its figure (the median of five runs after one warming run; the range and the
  noise; the empty build cache); the machine's other conditions are said once, in "How the
  numbers were taken": so the template's line and the pack's line for the cost of each lint rule
  drop "with an empty golangci-lint cache for every run", and the pack's line for the wall time
  drops "whose runs had no network". Made by: task 18's reviews. Why: the promise was false as
  written, and a table must be able to say what its figure is. Cost if wrong: three lines.
- **UU50.** The peak-memory section and the template's peak line say that the command is that of
  the wall-time section's second table, `floor check` with the check named, the checks it needs
  first and every module included, so that a figure is the command's peak and not the check's
  own. Made by: task 18's reviews. Why: the log's heading says so, and the figures of `build` and
  `lint` are large for that reason. Cost if wrong: one sentence.
- **UU51.** The read samples are said apart: on the first adopter they were printed, not read; on
  the canary its run needs the network. Made by: task 18's review B. Why: one cause for both was
  true of one. Cost if wrong: one line.
- **UU52.** In the pack the canary has one name, the design's and the tables',
  `github/gh-actions-lock`; the three lines take it, the Windows line is wrapped as the pack's
  other prose, and the template's sentence on the findings becomes the form of the amend brief.
  Made by: the controller, before task 18's re-review. Why: one repository has one name in one
  pack, the pack's wrap is its own, and the sentence of UU48 was unclear. Cost if wrong: five
  lines. It supersedes UU46.
- **UU53.** The standing question is answered: who writes fix code is the controller's to choose
  by round, by safety: the implementer from a ruling, or a patch of the controller's tried first.
  Made by: task 18's close. Why: the user said "Use whatever is most convenient for the fix
  code", and each round's safer way depends on whether a text is fixed by the plan. Cost if
  wrong: none beyond the round; the ledger says which way each round took.
- **UU54.** In the ledger's five rows that are not lint rows, a repository's time is the sum of
  its modules' medians from the times table. Made by: task 19's run. Why: gofloor checks the
  modules one after another and the table prints one row per module; the first adopter has two.
  Cost if wrong: five cells (the plan's third step says "the five other rows' `Time` in
  milliseconds on both" and its fifth "the median of five runs" without saying how two modules
  make one cell).
- **UU55.** The pack keeps the first adopter's cells of 2026-11-26 and gains only what this run
  measures (the two rows' times on the first adopter; the canary's cells; the read samples),
  every value of this run with its date, 2026-11-27, and "How the numbers were taken" gains one
  sentence on the run with the network. Made by: task 19's run. Why: the plan's sixth step says
  "Fill the pack's cells that are now measured ... leave the rest", and a reader must not take
  cells of two dates for one series. Cost if wrong: the pack's form.
- **UU56.** A read sample is judged by one rule, stated in the implementer's report, and the
  report lists every finding it read with its decision; in doubt a finding is not repaired.
  Made by: task 19's run. Why: the plan's rule (the adopter would accept the change) is a judgment
  that only a listed table lets a reviewer audit, and the doubt counts against the tool's claim.
  Cost if wrong: the `would_fix` counts.
- **UU57.** When a command under the wrapper fails for want of a checksum lookup or a toolchain,
  the agent stops and says so, and no Go command runs outside the wrapper as a remedy. Made by:
  the controller, after task 19's build, on the implementer's report of a wrapped command's
  failure. Why: the machine's rule forbids every write under the module cache, and the wrapper is
  the only thing that keeps the network out. Cost if wrong: a stopped round, which the user's
  word can end in a minute. Every dispatch from here on carries it.
- **UU58.** The rule of a read sample is the task's own, and the report states it so: a finding
  is repaired when the tool would stop reporting it after a change the row's `Fix` names and a
  maintainer of that repository would take in an ordinary commit; a suppression is such a change
  when the code gives its reason, in a comment on the line, in the function's doc, or in the
  code's own shape that carries the error to the caller; in doubt, not repaired. Made by: task
  19's reviews. Why: the implementer's rule (the line itself must document the need) was stricter
  than the task's, and both reviewers read the two doc comments as a reason. Cost if wrong: the
  `would_fix` counts that rest on a suppression.
- **UU59.** The ledger's document says in its introduction that a repository's time is the sum of
  the medians of its modules. Made by: task 19's reviews. Why: two reviewers found that a reader
  of the document alone cannot tell a sum from a median, the design's 9.2 does not fix the
  document's shape, and only the pack says it. Cost if wrong: one sentence of a generated
  document.
- **UU60.** The pack's sentence on gaps says what the run of 2026-11-26 measured of
  `vulnerabilities`: a gap in its command tables, and a time against the tests' own database that
  is not published. Made by: task 19's reviews. Why: its logs say so (UU43 had ruled that time
  `not measured yet`) and the committed sentence says less. Cost if wrong: one sentence.
- **UU61.** The day of items 16 and 17 is the day of task 20's commit, and the systems of item 16
  are `linux/amd64`. Made by: the controller, at task 20's dispatch. Why: the list says "the day
  of this commit" and "task 20 writes ... linux/amd64 as the one system". Cost if wrong: two
  dates of the design.
- **UU62.** Item 15: the first example's `compromised` line reads `0.2 s`, the check's own time on
  the first adopter's root module against the real archive on 2026-11-27 (the median of five runs
  after one warming run; `proofs` 0.0 s; the ledger's 200 ms their sum), and the caption's
  sentence on osv-scanner's time gives way to one that says where the time comes from. Made by:
  the controller, at task 20's dispatch. Why: the number is timed with the real archive on the
  first adopter, and the example is drawn as for a single module. Cost if wrong: one number of an
  example.
- **UU63.** Where the list's own words seem to contradict themselves, they are written as the
  list has them and the doubt is named in the report. Made by: the controller, at task 20's
  dispatch. Why: the list is the maintainer's word, sentence by sentence. Cost if wrong: one
  sentence of the design, for the maintainer's word to mend. One such place: item 2 opens "Three
  forms differ:" and names five.
- **UU64.** A record in section 16 says what its run found and no more: the record of the long
  command line says that, at a mean path of 20 characters, the second run's command line passes
  32,767 characters at 1,423 packages, a limit read and not measured, and its "Not tried" names
  the limit itself and the two other toolchains, its header naming go1.27.3; the record of the
  file ends gives the carriage returns of its two `.go` files (8 and 6) and says that a file with
  mixed ends is left as committed without the `eol=lf` attribute; the record of the socket's path
  says "over the limit"; the record of the toolchains' run times says "run times" and "tracked in
  the commit the trial copied". Made by: task 20's review A. Why: the list asks for each record
  "with what it did not try", and a record that says more than its run found is this task's worst
  defect. Cost if wrong: four records.
- **UU65.** Four clauses of the record at the end of section 2 say what their decisions say: U1's,
  that a longer line is an error of the module's discovery and the run gives exit code 2; U8's,
  that a row's evidence, its document and the two tests that hold them are built; U10's, the
  three labels with section 9.4 named for the three systems and not for the labels it does not
  hold; U17's, "the places its seventeen sentences name". Made by: task 20's review A. Why: a
  clause is to name the place its decision names. Cost if wrong: four clauses.
- **UU66.** Two composed sentences are made exact: 9.4's says that a concurrency group cancels an
  earlier run of the same pull request; 9.3's opening says that four proofs of the systems, not
  of a row, need the jobs of section 9.4. Made by: task 20's review A. Why: `github.head_ref` is
  set only for a pull request, and 9.3's title is "Three proofs for every row".
  Cost if wrong: two sentences.
- **UU67.** In 9.1, point 4, the parenthetical "(from 0.2 also on the template's sample program)"
  moves to the end of the sentence, so that the list's words stand contiguous and the
  parenthetical qualifies all three of the sentence's numbers, as it qualified the old sentence's
  two. Made by: task 20's review A. Why: the list replaces its quoted words alone and leaves the
  rest of the sentence, and this is the one place where the rest keeps both the list's words
  whole and its own scope. Cost if wrong: one parenthetical's place, for the user's word, with
  the row of item 7 and the labels that 9.4 does not hold.
- **UU68.** The short line after item 2's insertion is rewrapped; nothing else of the commit
  changes. Made by: task 20's review A. Why: the ledger gives none beyond the rewrap.
  Cost if wrong: none.
- **UU69.** The second round of task 20 is wrapping only: the three paragraphs are reflowed with no
  word changed, from the controller's tried text, a patch tried first (UU53), which the
  implementer places by script. Made by: task 20's re-reviews of fix round 1. Why: a rewrap was
  asked for in words once and was not done, and a reflow is mechanical. Cost if wrong: the line
  breaks of three paragraphs.
- **UU70.** The short line at line 283 when ruled (285 since task 21's own commit) is no finding
  of this build and is not rewrapped: the maintainer's commit of plan 3 on `main` brought it (line
  281 there), and no task of plan 4 touched its paragraph; the design's prose on `main` is not
  strictly greedy (102 such pairs of lines). Made by: task 20's re-reviews of fix round 2. Why:
  the controller traced the line to the maintainer's own commit. Cost if wrong: one short line
  stays inside the paragraph before the section 2 record; and the maintainer's own reading of the
  spec is where it would be seen.
- **UU71.** The controller itself does every push of task 21 and opens the draft pull request, by
  the commands pinned with the ruling; an implementer writes the files from the controller's
  logs. Made by: the controller, before task 21. Why: the push and the pull request spend the
  user's word and the repository's minutes, and they are done once, by the agent that holds the
  reading of the word, as task 19's network steps were. Cost if wrong: the implementer sees only
  what the controller kept; a reading wanted and not kept costs one more `gh run view` of a
  finished run, which spends no minutes.
- **UU72.** A proofs job's skipped tests are read through its audit step: the workflow of task 16
  keeps the suite's stream in a file on the runner and prints it only when the suite fails, so a
  green audit step means the committed list is what ran, and a red one gives what ran as the
  committed list without its `-` lines and with its `+` lines. Made by: the controller, before
  task 21. Why: a green audit step means the committed list is what ran. Cost if wrong: if that
  step's own `grep` misses a skip, a file is written short of it, and the next push's audit is
  the proof that shows it.
- **UU73.** The measured cost of a run is the sum over its jobs of the job's minutes, each
  rounded up to the whole minute, times its system's rate ($0.006, $0.010, $0.062), a job's time
  being GitHub's own, from the job's start to its end in the run's JSON. Made by: the controller,
  while the first run was going. Why: it is the rule GitHub prints for its billing.
  Cost if wrong: cents on one run's figure; the rule is printed with the number, so a reader can
  redo it.
  The most a run can cost by its timeouts: `floor` 20 x 0.006 = $0.12; `live` 10 x 0.006 = $0.06;
  two Linux proofs 40 x 0.006 = $0.24; two Windows 40 x 0.010 = $0.40; two macOS 40 x 0.062 =
  $2.48; $3.30 in all.
- **UU74.** The seven failing events (six tests) are mended in the tests, and the product's code
  does not change. Made by: the first run on Actions. Why: on each point the product does what the
  design says (section 5, rule 6: a package of the module that fails to build on a host that is
  not the target is a named gap; and the system's own error line), and the tests encoded one
  host, Linux, where alone they had ever run. Cost if wrong: macOS and Windows turn green while a
  wart of the product stays; the wart is put to the user.
- **UU75.** `TestAToolchainThatCannotBuildIsNotAFailure` gets a fixture, `clean-cgo` (the clean
  fixture's three files byte for byte, and one file that imports C), and not a skip on darwin.
  Made by: the first run on Actions. Why: a skip would be a new named gap on macOS, where a
  fixture makes the test mean the same thing on every host with a working C compiler.
  Cost if wrong: one fixture folder to remove; the test on Linux passes with it.
- **UU76.** The fixture is completed with `integration_test.go`, byte for byte, in a new commit.
  Made by: task 21's review of fix round 1. Why: it is what the comment and the message say and
  what the controller meant; a commit a reviewer has read is never rewritten, and the sentence
  becomes true instead of being corrected in a second message. Cost if wrong: one file to remove.
- **UU77.** The fix of the first run stands, and push 2 carries the two commits alone. Made by:
  task 21's re-review of fix round 2. Why: two reviews and two re-reviews are clean of every
  Critical and Important finding, the controller's checks and gates are green on each commit, and
  a green run on Actions is needed before the files of task 21 can be written from it.
  Cost if wrong: one of the three pushes left, and at most $3.30 of runners.
- **UU78.** The commit of task 21's files changes the pack and the design alone, and its sentence
  says so, "Write the proofs' duration and cost in the pack, and the three systems in the
  design", in place of the task's eighth step's "Write the files of expected skips from the first
  run on Actions". Made by: the second run on Actions. Why: no file of skips changes, each audit
  step having found its file equal to what ran, and a message that names a change its commit does
  not hold misleads. Cost if wrong: one sentence of one commit's message. The task's body is kept:
  the audit step's differences and the measured cost, in one table.
- **UU79.** The sentence names Linux with go1.26.11 beside `floor`, and the commit, which no
  reviewer has read, is amended in place with the message unchanged. Made by: the controller,
  after task 21's own commit was built and before its review. Why: the build's rule forbids
  rewriting a commit a reviewer or re-reviewer has read, and this one none has; an amend keeps one
  commit for the task's own commit, as the plan gives one a task. Cost if wrong: one commit's SHA
  in the ledger, superseded and named.
- **UU80.** Review A's Minor and review B's first Minor are mended in the final fix wave, in the
  commit that mends the other deferred minors, before push 4; B's second Minor is not mended.
  Made by: task 21's review of the task's commit. Why: both are a sentence of the controller's in
  a document the final wave touches anyway, neither makes a number or a clause false, and that
  wave has its own review, so a round now would repeat it; and the commit has been read by two
  reviewers and is never rewritten, the pack being the record and saying `macOS (arm64)`.
  Cost if wrong: one commit more in that wave, and two cells of one message name the system
  without its architecture. Task 21's own commit stands.
- **UU81.** The review of the whole branch is mended in one fix wave before the last push: nine
  entries of this section, the comments the branch had made false, the reasons of six ignored
  closes put beside their lines, five names, every citation of a working paper's number or of a
  plan's name in the Go files of `cmd/` and `internal/`, and the three texts deferred by UU80 and
  by task 19's review. Made by: the whole-branch reviews of two, before push 4. Why: a reader of
  the repository cannot open a working paper, and a comment that is partly false is false.
  Cost if wrong: one commit to revert.
- **UU82.** `TestJudgeTrialC` is named `TestJudgeTheMatching` and its fixture folder
  `testdata/matching`: the old names were an earlier plan's trial's. Made by: the whole-branch
  review B. Why: a trial's report is not in the repository. Cost if wrong: one rename to revert;
  the earlier plan's task file names the old test.
- **UU83.** The 24 citations of the earlier plans' K items in comments older than this plan stay,
  and so do the references to "Fixed texts": they name items of committed documents a reader can
  open. Made by: the whole-branch review B's note; the controller's ruling. Why: the sweep of this
  plan covers what this plan's build wrote and the papers no reader can open. Cost if wrong: 24
  comments to sweep, which the maintainer's word can ask.
- **UU84.** Two interface comments stay as they are, `FileURL`'s and `ShortTempDir`'s, with the
  reasons they give. Made by: the whole-branch reviews: B read the reasons as internals, A as
  reasons. Why: a reason is not an implementation step, and a reason belongs beside the lines it
  explains. Cost if wrong: two comments to move.
- **UU85.** `medianTime` and `medianInt64` stay two functions, and `Failed` keeps its name: the
  first is a refactor for a Minor, and the second is the plan's own Interfaces text. Made by: the
  whole-branch reviews, B's Minor and both. Cost if wrong: three lines duplicated; a name that
  reads as a verb.
- **UU86.** Three commits whose bodies go beyond the plain form (`0271386`, `1a7cecf`, `e185be3`)
  are reported and never rewritten. Made by: the whole-branch review A. Why: each has been read by
  a reviewer (UU76). Cost if wrong: three messages less plain than the rules ask.
- **UU87.** The implementer of this fix wave runs at the highest effort the tier allows, by
  UU53's standing word on the fix code. Made by: the fix wave of UU81, before its implementer was
  chosen. Why: one commit of about seventy edits in about thirty files, with one rename. Cost if
  wrong: more minutes of one agent.
- **UU88.** The parameter `u` of `WriteUsage` keeps the name the plan's Interfaces block
  gives, as `Failed` does (UU85); UU81's six names are five. Made by: the re-review of the
  fix wave: B's finding. Why: a name the plan's Interfaces block gives is the plan's own text.
  Cost if wrong: one parameter's name.

## Spec wording this plan assumes

The sentences the spec needs, for the maintainer's yes, in one commit (task 20). Each item gives the
spec's place and the old and the new words. Items 1 to 3 are plan 3's proposal, copied from its file;
where a quote below differs from the spec's text it is because the proposal's words are quoted and
the spec has not taken them yet.

1. Section 7, rule 11, the list of the texts escaped where they are built, now ending "... a pinned
   tool's folder, and the errors of the lint configuration and of the count of suppressions.":
   "... a pinned tool's folder, the errors of the lint configuration and of the count of
   suppressions, the name of each suppression in the count, and the system's error when a fix cannot
   examine or read a file."
2. Section 7, rule 11, "Two forms differ: in the lines that `go mod edit -json` printed and in the
   fetch's own error, each tab at the start of a line ...": "Three forms differ: in the lines that
   `go mod edit -json` printed, in the fetch's own error, in the lines of a pinned tool's run that
   `lint` and `vulnerabilities` print when the run could not run, be read or reach the vulnerability
   database, in the error of a call that was to run a pinned tool and could not be had, and in the
   warnings that `fix` prints of the calls of `lint`'s fix, each tab at the start of a line, after
   the two spaces that indent it, is printed as two spaces before the line is escaped; ... The lines
   a call of `lint`'s fix printed when the call could not run are not so printed: they keep a tab,
   as every line does that is not named here."
3. Section 7, rule 7, "`Suppressions in this repo: <total>`, then `<name> <count>` for each name with
   one or more:": "`Suppressions in this repo: <total>`, then `  <name> <count>` for each name with
   one or more:".
4. Section 4.2, the bullet of `init`, "`init` writes the starting files once (section 10).": "`init`
   writes the starting files once (section 10). It writes each file only when no file and no link is
   at its path, and skips the file that is there with a line that says so; a folder at the path is a
   file it could not write, which is one line and exit code 2 while the other files are written. It
   prints what it skipped and what to add by hand. It takes no argument but `--profile strict`."
   (G71 to G78)
5. Section 7, rule 2, "`Result: DONE`, at the end of `fix` when every fix ran.": "`Result: DONE`, at
   the end of `fix` when every fix ran, and at the end of `init` when every file was written or
   skipped."
6. Section 7, rule 11, the paragraph on the texts escaped where they are built: it gains the lines
   of `init`, and a sentence: "A path that `init` prints and the system's error of a file that
   `init` cannot write are escaped where they are built." (G75)
7. Section 8, the table's row `scaffold`, "`init`: write the starting files once": "`init`: write the
   starting files once, and say what was written, what was skipped and what is to be added by hand
   (section 10)." Its "Where gofloor writes" paragraph gains: "through `init`, the starting files at
   the module's folder and the git root, each only when no file and no link is at its path" (G71,
   G72, G73). A sentence follows in section 5, rule 4: "A test file behind the tags `live` or
   `evidence` is compiled by `build` and `lint` and runs only where its tag is set." (G97, G107)
8. Section 9.2: "Each row holds ... the evidence (findings, run time, read sample, date)." gains the
   shape: a date; the commit measured and the toolchain line written beside it; for each of the two
   repositories of 9.1 point 4, a lint row's findings as the sum
   over its modules and, for a row of another check, its run time as the sum over its modules of the
   median duration the summary prints; for a lint row the read sample as two numbers, those read and
   those a fix would repair; and, for a number not measured, a sentence that says why. "The readable
   ledger document is generated from this file" gains its place and command: `docs/ledger.md`, by
   `go test ./internal/ledger -run TestTheDocumentMatchesTheLedger -update` (G84, G87, G88). Section
   9.1, point 4, "findings and run time on rollproof and the canary" becomes "for a lint row its
   findings on each of rollproof and the canary, for a row of another check its run time on each,
   and for a lint row a read sample".
9. Section 9.3 and 9.4: the jobs' names and triggers, the toolchain pinned in each job's
   environment (G92), the files of expected skips and the step that compares them (G93), the
   timeouts (G90, G94), and the proofs of G99 to G104: the socket subtest under a short folder, the
   module folder reached through a link, the `CI` name read without case on Windows, and the link to
   a toolchain run by name. Section 9.4 gains the sentence that gofloor's own workflows are
   `floor.yml` and `proofs.yml`, and its Dependabot configuration is `.github/dependabot.yml`.
10. Section 10: the lines of the workflow and of the Dependabot file that the spec leaves open (G80,
    G81): the job-level `if`, the two `cron` lines, `timeout-minutes: 30`, `persist-credentials:
    false`, `weekly`, the file's place and its two printed forms when the module is not at the git
    root (G72, G76), and the line that names the setting (G77). Its sentence "with none, the module
    root counts as the git root" stays, and is the reading Z6 gives (G72).
11. Section 14, point 4, "`github/gh-actions-lock` is public and carries no licence.": "`github/
    gh-actions-lock` is public, and its licence is the MIT licence, tracked since its first public
    release." (H14, section 4; H16, section 3(a)). Section 9.4 gains: gofloor's `go.mod` names
    `toolchain go1.27.4` and its repository carries the `floor.json` of profile `strict` (U2, U4).
12. Section 14, point 14, "Peak memory on Windows, which the standard library does not report for a
    child process.": "Peak memory is read from `syscall.Wait4` on Linux and macOS, with the unit
    measured and not assumed, and is not reported on Windows." (G108(c)). Section 9.6 gains: a lint
    rule's cost is measured with an empty golangci-lint cache for each run, and a rule whose
    difference lies inside the band of the full runs is reported as inside the noise (G108(d)).
13. Section 5, rule 3, after its sentence on the smallest tag set: "A build line that names more than
    16 discovered tags is an error of the module's discovery: the run gives exit code 2, and the
    line names the file and the count." (G61).
14. Section 16 gains the records of H11 and H13 to H25, each in the style of the section's records, with its
    date and what it did not try.
15. Section 7, the first example: the `compromised` line and its caption, after the maintainer's run
    of task 19 gives the check's cost with the real archive on the first adopter (G110).
16. The Status paragraph at the head: "A row's evidence and the readable ledger document (section
    9.2) are not built yet. `init` and the release are not built, and the repository is not public."
    becomes, in the style of the paragraph's records: "On <the day> the cap on a build line's
    tags, `init`, a row's evidence and the readable ledger document (section 9.2) were built, as
    the maintainer confirmed the decisions the text did not hold, and the text states them (end of
    section 2). Their tests have run on <the systems>. The release is not built, and the
    repository is not public." Task 20 writes the day of its commit and `linux/amd64` for the
    systems; task 21 writes the systems its proofs ran on, in the commit of the first run on Actions.
17. The end of section 2 gains a record in the style of its records: "On <the day> the maintainer
    confirmed the decisions that the build of the cap on a build line's tags, `init` and its files,
    gofloor's workflows, a row's evidence and its document, the evidence tests, the README and the
    licence file needed and the text did not hold:" then one clause for each of U1 to U18 with the
    place in the spec it names, and the sentence "The smaller rulings of the build are written in
    where they apply." The clauses are written from the list "Decisions that need the maintainer's
    word".


## Not tried

What no trial could settle, each with what would settle it.

- **The workflows on Actions.** No workflow of this plan has run: `floor.yml`, `proofs.yml` and the
  four texts of `init` are read against H20's quotations of GitHub's documentation, not run. Task 21
  settles them, on the maintainer's word, and the first adopter's adoption after it.
- **macOS, Windows and arm64.** Nothing of this plan runs on macOS or Windows here (H17, section 8).
  The three jobs settle them; until then every statement about them is read from H17 and Go's source.
- **The real database, the real archive and a real toolchain's date.** Tasks 19 and the job `live`
  reach them, on the maintainer's word; nothing here has.
- **`actions/setup-go`'s reading of a `toolchain` line.** The documentation on this machine says
  nothing of it (H20: no page of the documentation on this machine speaks of it), so whether the
  action installs go1.27.4 or leaves the Go command to switch is not known here.
- **`persist-credentials` with this version of the checkout action.** The string appears nowhere in
  the documentation (H20, section 8), so its effect is read from the first adopter's own workflow
  (H14, section 3(e)) and not tried here.
- **Whether Dependabot proposes a change to a tool's `require` line** (14, point 1; H20, section
  5(b)). Only the first upgrade proves it.
- **The canary's numbers.** Its module graph cannot be resolved on this machine (H16, section 3(b)),
  so its cells hold a sentence until task 19.
- **A rename over a running tool on Windows** (G103(a)): `Build` renames only when no valid file is at
  the final name, and a failed rename falls back to the file there (plan 3's W4); two runs and a
  running tool cannot be ordered by a test. What would settle it: a Windows machine and two runs.
- **A rename over an archive another run holds open on Windows** (G103(b)): whether Go's `os.Open`,
  which shares deletion, lets the rename replace the file is not known here (H17, section 2.8). What
  would settle it: a Windows test with two runs, which would have two outcomes and prove neither.
- **Windows' command line** (G103(c)): the second run passes 32,767 characters at about 1,423
  packages of a mean path of 20 characters (H17, section 5); the failure is loud (`test` could not
  run, exit 2). What would settle it: a repository of that many packages on Windows.
- **The unit of `Maxrss` on darwin** (H17, section 6): the source says nothing, so the evidence test
  finds it by measurement on each system and the pack says which it found.
- **A cold build cache for the pin's test.** H23's 62 to 64 ms are warm, and the first compile of
  gofloor in a cold build cache is not measured; H24 measured the two tools' cold builds (3.7 s and
  10.5 s).

## Deferred to later plans

Every requirement of sections 4.2, 8, 9, 10, 12, 13 and 14 that concerns `init`, the proofs, the
ledger's document, the README and the pack is a task here, or a row below.

| Spec | Requirement | Owner | Seam in plan 4 |
| --- | --- | --- | --- |
| 13.3, step 3 | Publishing the repository, tagging the release candidate | the maintainer's word | Task 21's first step |
| 13.2, 13.3 step 4 | The first adopter's adoption; the amendment in the hosting repository | the maintainer's word | `init`, the pin, the workflow |
| 13.3, step 5 | Approving the pack | the maintainer's word | `docs/evidence/0.1.md` |
| 4.2, 9.5 | A lint rule's own fix in `fix`; an exception for one advisory; a whole local copy of the database; nilaway and gosec | a later release | plan 3's W24, W20, W21 |
| 0.2 | The template for new projects, and the step that renames the module | a later plan (13.3, step 6) | `scaffold`'s texts |
| 15 | Layers; a git hook; severity; an exception for one record; targets other than linux/amd64 | later, as the spec says | |
| 2, point 8 | An organization-wide profile | later | `settings` |
| plan 3's Y16, Y17 | The seven accepted skips of the linters, and `//go:linkname` | the maintainer's word | none; the plan changes neither |
| plan 3's M-62 | The old cgo header: the spec's sentence or the scan | the maintainer's word | none |
| spec's open points | The five points of the spec's wording open with the maintainer | the maintainer's word | none |
| 14, point 21 | A test file that only the host compiles, and its gap | later | none |

Plan 1's, 2's and 3's rows that plan 4 owns, each a task here:

| Row | Task |
| --- | --- |
| plan 1: 4.2, `init [--profile strict]` | 9, 10 |
| plan 1: 4.4, README: a CI system that does not set `CI` must set it | 17 |
| plan 1: 6.1, the scheduled scan, the third dial | 9, 10, 17 |
| plan 1: 8, part `scaffold`, `init` and its files (section 10) | 9, 10, 11 |
| plan 1: 9.2, the generated ledger document and its test; row evidence | 12, 13 |
| plan 1: 9.3, the host gap provoked on macOS and Windows, the race gap on Windows | 16, 21 |
| plan 1: 9.4, the six CI jobs; gofloor's own `check` under `strict` | 2 to 6, 16 |
| plan 1: 4.4, 8, the README says which variables gofloor ignores (M1), and that nested modules are checked without the repository's `go.work` | 17 |
| plan 1: 14, points 1 to 4, 10, 14, 16, 17, Dependabot, the canary, the live job, the evidence pack, the README | 11, 12, 14 to 19 |
| plan 2: 6.4, 9.3, the job against the live sources, with the real typosquat as a hand-written `go.mod` through `compromised` alone | 14, 16 |
| plan 2: 14, point 17, the README's section on the day the archive breaks, and on TLS roots behind a proxy that intercepts TLS | 17 |
| plan 2: 9.2, the generated ledger document and the row's evidence (run time on rollproof and the canary) | 12, 13, 19 |
| plan 2: 4.2, 10, `init` | 9, 10 |
| plan 2: 9.4, the proofs on macOS and Windows | 16, 21 |
| plan 2: 9.5, 3, the `compromised` line of section 7's first example timed on rollproof | 19, 20 |
| plan 3: 4.2, 10, `init` and its files | 9 to 11 |
| plan 3: 9.4, gofloor's own CI, and gofloor passing its own `check` under `strict` | 2 to 6, 16 |
| plan 3: 9.2, the generated ledger document and the rows' evidence | 12, 13 |
| plan 3: 14, point 17, the README, which says for an adopter: the first run needs the network to build the tools; the tools use Go's own resolver; the Go command and govulncheck write Go's telemetry counters | 17 |
| plan 3: 9.3; 14, point 10, the job against the live sources: one real run of govulncheck against the real database, and the date of one known toolchain | 14, 16 |
| plan 3: 9.4, the proofs on macOS and Windows; among them a module folder reached through a symbolic link, and a rename over a running tool on Windows (not tried) | 8, 16, 21, and "Not tried" |

## Task index

Read this file first, then the file of the task at hand. Tasks are done in order.

| File | Tasks | What |
| --- | --- | --- |
| `tasks-01-cap-and-own-floor.md` | 1 to 6 | The cap on a line's tags; `fix`; the toolchain line and `floor.json`; the 118 findings |
| `tasks-02-pin-and-portability.md` | 7, 8 | The module can be pinned; the socket path, `inCI`, the two links |
| `tasks-03-init.md` | 9 to 11 | `GitRoot` and `scaffold`; the command `init`; gofloor's own files |
| `tasks-04-ledger.md` | 12, 13 | A row's evidence; the document and its tests |
| `tasks-05-live-and-evidence.md` | 14, 15 | The live tests; the evidence tests |
| `tasks-06-workflows-and-docs.md` | 16 to 18 | gofloor's workflows and the skips; the README and the licence; the pack |
| `tasks-07-word.md` | 19 to 21 | The numbers that need the network; the spec's wording; the first run |

Twenty-one tasks in all.

## Self-Review

Run against the spec and the brief after the plan was written; each line is true of the plan as it
stands.

1. **Spec coverage.** Each item of the brief's scope is a task: `init` (9 to 11), the own check under
   `strict` (2 to 6), gofloor's workflows (16), each risk that was only read (the table under the
   Review Focus, 8, 16 and "Not tried"), the ledger's evidence and document (12, 13), the README and
   the licence (17), Dependabot (11, 16), the parts of the pack a machine measures (15, 18), the
   `compromised` line timed (19), the tag cap (1), the pin (7), and the spec's wording (20). Each
   item out of scope is a row of "Deferred".
2. **Step scan.** Code bodies appear only in tests, fixtures and fixed texts; every implementation
   step gives a signature, its rules and values, or the exact text, and no function body that the
   signature and tests determine.
3. **Type consistency.** `repo.DiscoverTags`, `TagPlan`, `maxTagsInALine`, `repo.GitRoot`;
   `scaffold.Init`, `Result`, `File`, `Failure`, `Workflow`, `Dependabot`, `AgentsMD`, `ClaudeMD`,
   `GitAttributes`, `FloorJSON`; `report.WriteInit`, `WriteUsage`, `Usage`; `ledger.Evidence`,
   `RepoEvidence`, `Measurement`, `ReadSample`, `(*Ledger).Document`; `floortest.ToolchainOnPath`,
   `ShortTempDir`, `FileURL`; `checks.GoListDate`, `checks.GoVulnDB`, `osvAddress`; and the test
   names of every task are spelled the same in every task that names them.
4. **Review Focus.** Five lines, each with a named test in the task that owns its code. The two
   tables under the list hold the risks that were only read and the expected skips.
5. **Proportion.** Most of the task files' length is the 118 findings' lines, the fixed texts and the
   trials' exact values; the rules of each step are a few lines each.
6. **Interface comments.** Every Produces entry has a comment of at most six lines; the one canary is
   kept with its reason under "Alternatives considered" (`Workflow` and `Dependabot`); the comments of
   `DiscoverTags`, `GitRoot`, `Init` and `Document` say what a caller sees, and the rules behind them
   are in the tasks' numbered rules and in the spec's places the Interfaces blocks cite.
7. **Tasks.** Twenty-one, each ending green in the gate (G59) with one commit; the existing tests
   that a task's change is known to turn red are named in that task.
8. **Counts.** 21 tasks; 18 decisions U1 to U18; 28 choices Z1 to Z28; seventeen items of spec
   wording; 118 findings in 17 rules; four workflow texts (standard and strict, each at the root and
   nested) and two Dependabot texts (at the root and nested).
