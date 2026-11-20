# gofloor plan 1b, the second test run and the gaps for test files: Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `test` tests once more, without the race detector and cgo, each package in which its first
run leaves out a file, pins the CPU level, names the test files that no run on the host reaches,
counts skipped tests, and names in rule 4's note only the tags a test file needs.

**Architecture:** `repo.PlanHost` judges every file before any command, for the first run, for the
plain form (the host's platform, cgo off, no tags), for the full settings and for the target, and
returns one `HostPlan` with the second run's folders and two counts of test files. `checks.Test`
runs the first command as today, then the second for `HostPlan.Plain`, judges each run alone and
merges the two readings into one result. `tools.Go.OnHost` pins `GOAMD64` and `GOARM64`.

**Tech Stack:** Go, standard library only (`go/build`, `go/build/constraint`, `encoding/json`,
`os/exec`, `testing`). At run time the Go command, under the toolchain each module names.

**Spec:** `docs/specs/2026-11-18-gofloor-design.md` as amended on 2026-11-20, and the binding
rulings `docs/plans/2026-11-20-plan-1b-left-out-tests-rulings.md` (R1 to R8), committed beside
this plan. The places: section 5, the
table's `test` row, rule 4, rule 6 and rule 13 (new); 5.1; section 7, rule 9; section 8, the
Go-environment paragraph; 9.3. Where this plan and the rulings differ, the rulings hold. An
executor reads the rulings whole and the spec places a task names before starting the task.

This plan builds on plan 1 (`docs/plans/2026-11-19-plan-1-core/`) as executed on the branch
`plan-1-core`. Plan 1's README, "Changes made while the plan was executed", states the rules the
code holds today (M3, M5, M6, M7, E13, E14, E20, E21). This plan withdraws E20.

## Global Constraints

Every task's requirements include these. They are plan 1's, word for word, but for one sentence.

- **Module.** `github.com/nzneit/gofloor`, standard library only: `go.mod` never gets a `require`
  line (4.1). Its `go` line is `go 1.26.0`, the older supported release (4.1, 11.6). Code uses no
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
  `go env CC`).
- **Writes.** In plan 1 gofloor itself writes one temporary folder per module, outside the
  repository, for the fetch (M2), and removes it; nothing in the repository and no cache folder of
  its own. The Go commands it runs write only Go's own caches (8, "Where gofloor writes").
- **Commands you run.** Never `go env -w`, `go clean -modcache` or `go clean -cache`. Never write in
  the module cache. Never set `GOOS` or `GOARCH` on `go run` or `go test`, and never execute a
  binary built for another system. Run `go test ./...` from the repository root before each
  commit; it must pass with `gofmt -l .` printing nothing and `go vet ./...` clean.
- **No network, nothing installed.** A unit test starts no Go command, or gives it a fake. Tests
  that run the Go command on a fixture run offline with `GOPROXY=off`, under the toolchain that
  `FLOOR_TEST_TOOLCHAIN` names, default the Go running the tests (Task 8). On this machine that is
  go1.27.3; go1.26.0 and go1.27.4 are in the module cache. Never download, or name as a real
  dependency, `github.com/boltdb-go/bolt`.
- **Three systems.** Tests must be able to run on Linux, macOS and Windows (9.4), though only Linux
  runs them now: `filepath` for disk paths, `os.DevNull`, `t.TempDir`, no shell, and every
  `t.Skip` says why.
- **Shells.** A command a person is meant to run behaves the same in bash and fish: no unquoted
  glob, `env NAME=value command` instead of a `NAME=value` prefix, no `$(…)`.
- **Comments.** Each exported name gets the interface comment its task's Interfaces block gives.
- **Commits.** One commit per task, with
  `git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "<one plain sentence>"`.
  No AI attribution of any kind: no `Co-Authored-By` trailer, no "Generated with" line, no session
  link. Push nothing and open no pull request; the maintainer decides both.

The last sentence of **Commits** is the one departure from plan 1's words, whose clause on a local
repository no longer holds.

"Task 8" in the constraint on the network is plan 1's Task 8, which built `floortest`. Before each
commit the whole suite also passes with `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./...` (plan 1's
E11).

## Review Focus

The rulings imply these inputs and no other test of this plan exercises them. Each has its test
in the task named.

1. **One test name that fails in two packages, one package in each run.** Expected: two failed
   tests, since tests are counted by package and test name (R1, point 7). Task 5,
   `TestTestCountsByPackageAndTestName`.
2. **A failure that only the second run finds, with the command run from a folder above the
   module.** Expected: the second `Reproduce:` line begins with the `cd` part, as the first's does
   (C13, E14). Task 5, `TestTestSecondReproduceFromAnotherFolder`.
3. **A host whose C compiler works and whose platform has no race detector** (windows/arm64,
   linux/386). Expected: the first run has cgo on and no `-race`, the second has cgo off, and both
   run. Task 5, `TestTestSecondRunWithoutARaceDetector`.
4. **A test that fails in one run and skips in the other.** Expected: one failed test and no
   skipped test (R4). Task 5, a row of `TestTestCountsSkippedTestsOverTwoRuns`.
5. **A test that fails with the race detector and passes without it**, the common real case of
   the second run (a race in a package with a `race` and `!race` pair). Expected: `FAIL`, one
   failed test, the first run's block alone; a later `pass` never cancels a `fail` (R1, points 6
   and 7). Task 5, `TestTestFirstRunFailsSecondPasses`.

A package with no test files, which `go test -json` reports as a `skip` event without a `Test`,
stays a row of Task 4's `TestTestCountsSkippedTests`.

---

## File Structure

| Path | Change | Task |
| --- | --- | --- |
| `internal/tools/gocmd.go`, `gocmd_test.go` | The test run's environment pins `GOAMD64=v1` and `GOARM64=v8.0` | 1 |
| `internal/repo/tags.go`, `tags_test.go` | `judge.match` sets `arm64.v8.0` (1); `TagPlan.TestTags` from smallest sets (2); `HostPlan` and `PlanHost` for two runs and for test files (3); `HostPlan.Excluded` removed (5) | 1, 2, 3, 5 |
| `internal/checks/gotest.go`, `gotest_test.go` | Skipped tests (4); the second run, the merge, E20 withdrawn (5); the gaps for test files and R7 (6) | 4, 5, 6 |
| `internal/checks/testdata/events/lo-race.jsonl`, `lo-plain.jsonl`, `lo-plain-fail.jsonl`, `lo-race-both.jsonl`, `lo-plain-both.jsonl`, `nofirst.jsonl` | Real `go test -json` streams of two runs | 5 |
| `testdata/fixtures/test-norace/slow/*`, `testdata/fixtures/test-nocgo/pure/*` | Test files and comments rewritten for the second run | 5 |
| `testdata/fixtures/test-norace-file/` | New: a `!race` test file beside other code | 5 |
| `testdata/fixtures/host-gap/a/a_linux_test.go` | New: a Linux-only test file beside other code | 6 |
| `testdata/fixtures/test-needs-cgo/` | New: a test file behind `cgo` | 6 |
| `cmd/floor/proofs_test.go` | Proofs of the fixtures above | 5, 6 |

No change: `internal/report` (it prints `Note`, `Gap`, `Groups` and `Text` as they come, and a gap
of several parts on one line, as today), `internal/ledger` (no row's text names what changes),
`internal/floortest`, `internal/runner`, `cmd/floor` outside its tests.

## Alternatives considered

### internal/checks (the output of `test`), with internal/repo (`PlanHost`)

Common case: an author or an agent runs `go tool floor check` in a repository where one test file
says `//go:build !race`, reads the `test` line and the `Result:` line, and does what they say.

The interface is what a run prints and returns, so the signatures are texts and exit codes. The
survey of tests the run leaves out, kept with the build's working files outside the repository,
designed it twice in its section 4.2; this is its short form.

**A. Note**

- `test ok ...; 1 test file not run with the race detector or cgo on`
- exit 0, in CI too; nothing under "Not verified on this host"; E20's gap becomes this note

```
test              ok     30.4 s   host linux/amd64, seed 18463; 1 test file not run with the race detector or cgo on
Result: PASS                      -> exit 0; a broken left-out test is merged

test              FAIL    0.1 s   ...; 1 test failed; without the race detector: no working C compiler
Result: FAIL (test); gaps: test   -> exit 1 on a machine with no C compiler, for a test CI never runs
```

**B. Gap** (expected to lose)

- `1 test file does not build with the race detector or with cgo, so its tests did not run`
- exit 0 outside CI, 2 in CI; E20's gap widened from packages to files

```
Result: PASS with gaps (test)     -> exit 0 for the author

Result: ERROR (test)              -> exit 2 in CI on every run; code 2 says "do not change code"
```

**C. Finding**

- `test FAIL`, a group that lists each test file behind a line the run never satisfies, with a fix
- exit 1 on every machine, judged from the files alone

```
  test (1): a test file is behind a build line that the test run never satisfies
    alloc_test.go  //go:build !race
Result: FAIL (test)               -> exit 1; removes the line; the test now fails under -race
```

**D. Second run where files differ**

- after the first run, `CGO_ENABLED=0 go test -json -shuffle=<seed> <packages>` for each package
  in which the first run leaves out a file that the plain form compiles
- `test ok ...; 1 package tested without the race detector and cgo`
- a failure of either run is `FAIL`, with Go's output and that run's `Reproduce:` line; no gap

```
test              ok     30.9 s   host linux/amd64, seed 18463; 1 package tested without the race detector and cgo
Result: PASS                      -> exit 0

test              FAIL   30.9 s   ...; 1 test failed; 1 package tested without the race detector and cgo
    Reproduce: env GOTOOLCHAIN=go1.27.3 CGO_ENABLED=0 go test -shuffle=18463 .
Result: FAIL (test)               -> exit 1; runs the Reproduce line and fixes the test
```

**E. Two runs always**

- after every run with the race detector or cgo on, `CGO_ENABLED=0 go test -shuffle=<seed> ./...`
- `test ok ...; tested with and without the race detector`

```
test              ok     58.2 s   host linux/amd64, seed 18463; tested with and without the race detector
Result: PASS                      -> exit 0; the check takes about twice as long
```

Third design: D is the third design; A, B and C each leave work to the caller.

| Criterion | A. Note | B. Gap | C. Finding | D. Second run where files differ | E. Two runs always |
|---|---|---|---|---|---|
| Ease of use for the common caller | Nothing to do and nothing done | In CI a stop no caller can clear | Every adopter with the idiom edits code first | Nothing to do; a broken test is a `FAIL` with its command | Nothing to do; every caller waits longer |
| Interface size | 1 note part; E20's texts removed | E20's texts widened | 1 ledger row, 1 group text, 1 note part | 1 note part, a second `Reproduce:` form; E20's texts removed | 1 note part, a second `Reproduce:` form |
| Generality | Tells of L1 to L5; L6, L7 silent | Stops on L1 to L5; L6, L7 silent | Forbids L1 to L5; pushes callers into L6 | Runs L1 to L7, one rule for files and packages | Runs L1 to L7 and variants in other packages |
| Information hidden | Shows gofloor's settings, asks the caller to act | The same, in the exit code | Turns gofloor's settings into a rule on code | The settings stay inside `test` | The same |
| Implementation simplicity | A file count | Smallest | A ledger row with fixture and proofs | A package list, a second command, two readings merged | A second command and the merge |
| Efficiency | No added time | No added time | No added time | The plain test time of the named packages only | The whole plain test time on every run |

Pick: D.

Losers: A, because it is a quiet fallback: a broken test passes in CI under a note no one acts on.
Losers: B, because exit 2's "do not change code" is false for it; the `!race` idiom never passes CI.
Losers: C, because it fails code that `go test -race ./...` passes, and its fix leads to L6.
Losers: E, because every adopter pays on every run for a case few have.

### internal/repo (`PlanHost`, `HostPlan`)

Common case: before any command, `test` asks which packages each of its two runs tests and which
test files neither run on this host reaches.

**A. One plan value**

- `func PlanHost(m *Module, toolchain string, host Platform, cgo, race bool) HostPlan`
- `type HostPlan struct{ Packages int; Left, Plain []string; LeftFiles, RaceOrCgoFiles int }`

```
hp := repo.PlanHost(in.Module, in.Go.Toolchain, in.Host, cc, noRace == "")

if len(hp.Plain) != 0 { /* run go test -json -shuffle=<seed> <folders of hp.Plain> with cgo off */ }

gaps = append(gaps, filesGap(in.Host, hp.LeftFiles), raceOrCgoGap(hp.RaceOrCgoFiles))
```

**B. Facts per file** (expected to lose)

- `func JudgeFiles(m *Module, toolchain string, host Platform, cgo, race bool) []FileReach`
- `type FileReach struct{ Dir string; Test, First, Plain, Full, Target bool }`

```
for _, f := range repo.JudgeFiles(in.Module, in.Go.Toolchain, in.Host, cc, noRace == "") {
	if f.Plain && !f.First { differs[f.Dir] = true }
	if f.Plain && f.Test { plainTest[f.Dir] = true }
	if f.Test && !f.First && !f.Plain && f.Full { raceOrCgo++ }
}
```

Third design: not needed; A leaves the caller no judgement of files.

| Criterion | A | B |
| --- | --- | --- |
| Ease of use for the common caller | One call, read fields | One call and three loops over files |
| Interface size | 1 function, 1 type of 5 fields | 1 function, 1 type of 6 fields per file |
| Generality | Answers both runs and both file gaps; plan 4's other hosts need nothing more | The same facts, every rule redone by the caller |
| Information hidden | The rules of R1 and R3, the full settings, the Left exception | None of them |
| Implementation simplicity | The loops sit beside the matching they use | The same loops in `checks` |
| Efficiency | One pass over the files | The same |

Pick: A.

Losers: B, because R1's and R3's rules would move into `checks`, the one caller of five flags.

`tools.Go.OnHost`, `tools.Go.CCWorks` and `repo.DiscoverTags` keep their signatures. R2 and R5 fix
their new contracts and leave no interface to choose, so they get no entry.

Design delta: better, because E20's special case is removed instead of widened: a file that the
first run leaves out is run in the form `build` compiled, and one `HostPlan` answers both runs.

## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| `gotest.go` E20's gap for packages the race detector or cgo leave out | define-out | `test` is restated as "every package is tested in the form `build` compiled", so such a package is run, not reported | `TestTestsLeftOutOfTheFirstRunRunInTheSecond` |
| A single test file the first run leaves out (plan 1's open point) | define-out | the same restatement covers the file | `TestTestsLeftOutOfTheFirstRunRunInTheSecond`, fixture `test-norace-file` |
| The second command could not start, printed an unreadable line, failed to build a foreign package, or exited with no named failure | aggregate | the one reading of a run (`couldNotRun`, the decode, E21) judges it; the second command's name tells it apart | `TestTestSecondRunCouldNotRun` |
| The second run could not run and the first found a failure | aggregate | `FAIL`, with the second run's output beside the findings, after a line that names the command, as `build` shows a tag set that could not run (R1, point 6; R8, point 6; spec 4.4) | `TestTestSecondRunCouldNotRun` |
| The first run could not run | aggregate | as today; the second run is not started | `TestTestFirstRunCouldNotRun` |
| A package of the module that fails to build in the second run, on a host that is not the target | aggregate | counted once, by package, with the first run's failed builds in the host gap's number (M3, E13; R1, point 7) | `-` |
| A test file that needs the race detector or cgo the host's run lacks (R3, point 1) | expose | an author on such a host relies on CI or installs a C compiler; CI on such a runner changes the runner | `TestTheRaceOrCgoGapIsNamed` |
| A test file that does not build for this host (R3, point 2) | expose | an author on macOS or Windows relies on CI; CI on a runner that is not the target changes the runner | `TestTestGapsForTestFiles`; `TestTheHostGapIsNamed` (skips on Linux) |
| The CPU level of the test run (R2) | compute | gofloor pins it; no caller knows better than "the same as analysis" | `TestEnvironmentOfEachMode` |
| A setting to turn the second run off | default (not added) | R1, point 11: the default covers every caller, and an opt-out would bring back design A | `-` |
| A folder on the second run's list in which the Go command finds no Go file | aggregate | nothing is built for it (Q5, R8 point 5); it needs `PlanHost` and `go/build` to disagree. The Go command reports a failed build of the module's own package (recorded on 2026-11-20: a package `fail` whose `FailedBuild` names the folder). What a user would see: on the target, `test FAIL`, one failure counted, the lines `# <package>` and `package <package>: build constraints exclude all Go files in <folder>`, then `Seed:` and the second `Reproduce:` line naming that folder; on another host, that package counted in the host gap `the code does not build for this host (<host>), ...`. The survey's table said "could not run", which the recording refutes | `-` |

Handlers callers must write: 0 new. The host gap's handler exists already.

## Fixed texts

Every text this plan adds, changes or removes, once. `<n>` is a number above 1, `<host>` the host
as `os/arch`.

Added:

| Where | Text |
| --- | --- |
| Note part (R1, point 9), one text for the second run and for the one plain run of R1, point 2 | `1 package tested without the race detector and cgo`; `<n> packages tested without the race detector and cgo` |
| Name of the second command (R1, point 10) | `go test -json (without the race detector and cgo)`, in the note `<name> could not run` and in the texts `<name> exited with <code>:` and `<name> could not start or was stopped: <err>` |
| First line of the second run's output in a `FAIL` whose second run could not run (R8, point 6) | `go test -json (without the race detector and cgo) could not run:` |
| Second `Reproduce:` form (R1, point 8) | `Reproduce: [cd <folder> && ]env GOTOOLCHAIN=<toolchain> CGO_ENABLED=0 go test -shuffle=<seed> <packages>` |
| Gap (R3, point 1) | `1 test file needs the race detector or cgo, which the test run on this host does not have, so its tests did not run`; `<n> test files need the race detector or cgo, which the test run on this host does not have, so their tests did not run` |
| Note part (R3, point 1) | `1 test file needs the race detector or cgo`; `<n> test files need the race detector or cgo` |
| Gap (R3, point 2) | `1 test file does not build for this host (<host>), so its tests did not run`; `<n> test files do not build for this host (<host>), so their tests did not run` |
| Note part (R3, point 2) | `1 test file does not build here`; `<n> test files do not build here` |
| Note part (R4) | `1 test skipped`; `<n> tests skipped` |

Removed (R1, point 12): the gaps `1 package does not build with the race detector or with cgo, so
its tests did not run` and `<n> packages do not build with the race detector or with cgo, so their
tests did not run`; the note parts `1 package does not build with the race detector or cgo` and
`<n> packages do not build with the race detector or cgo`.

Changed: no text. The note `tests behind tags <tags> compiled, not run` names fewer tags (R5). The
parts of the note and the gaps take the order of R6.

## Decisions the plan makes

Each is a choice the rulings left open and that changes nothing a user sees.

- **N1. Names.** `HostPlan.Plain` (proposed by R1, point 12), `HostPlan.LeftFiles` (the files of the
  host gap, beside `Left`, its packages), `HostPlan.RaceOrCgoFiles`. Why: each names what it holds.
- **N2. `PlanHost` keeps its signature.** It works out the full settings from `host` with
  `RaceSupported`. Why: the judgement of files stays in one function, and no caller changes.
- **N3. With no first run, `Plain` holds every folder the plain form compiles.** `test` reads
  `Packages == 0` as "the plain run takes `./...`". Why: one list serves R1, points 1 and 2.
- **N4. `Excluded` stays through Task 3 and goes in Task 5.** Why: each task keeps the suite green.
- **N5. Two streams merge as sets.** Each run's reading holds, by package and test name, its failed
  tests, its failed packages (no failed test and no failed build in that run), its failed builds,
  its skipped tests and the tests it reports `pass` or `fail` for. The merge takes the union of each
  set; leaves are found over the union of a package's failed names. Why: R1, point 7 and R4 count
  "once each, by package and test name, over both runs", which a union gives directly.
- **N6. A run that could not run gives the note no counts.** Its output is shown; its tests,
  packages and skips are not counted. Its failed builds, when its stream was read, still count in
  the host gap's number, as R8, point 1 rules, and so in part 5 of the note, which has that
  number (R8, point 7). Why: an exit that no failure explains is not a reading (M7), and
  `gotest.go` works the host gap out before it judges the exit.
- **N7. Where the counts live.** All counting stays in `internal/checks/gotest.go`; `repo` gives
  only what the files say. Why: as plan 1 split it.
- **N8. Fixtures.** New `test-norace-file` and `test-needs-cgo`; `host-gap` gains
  `a/a_linux_test.go`. The passing variants of the proofs are written over the copy of a fixture.
  Why: one fixture per case, and a passing variant needs no second fixture.
- **N9. Streams.** Recorded with `-shuffle=42` from modules written from the test file's own file
  maps, so that the module on disk and the stream agree. Hand-written streams only where a row
  needs an event no real run gives in that combination (the skip rows, the failed packages,
  Review Focus 1).
- **N10. The test fake answers `go test` commands in turn.** It tells the first run from the second
  by order, not by `-race` or `CGO_ENABLED`, which depend on the host label.

## Ruled by the controller on 2026-11-20, for the maintainer to confirm

These change what a user sees. The controller ruled them on 2026-11-20 while the plan was written
and reviewed; the rulings file holds them as R8, points 1 to 7. Tasks cite points 1 to 5 by
their first names, Q1 to Q5.

- **Q1 (R8, point 1). The gaps of a result that could not run.** The race gap once a command
  started; the host gap and the gaps of R3 once a stream was read, the host gap counting the
  failed builds of each stream read, also of a run that could not run after its stream was read.
  So a first run that could not start, was stopped, printed an unreadable line or failed to build
  a foreign package names the race gap alone, as today, and a second run that could not run
  carries the gaps of the first. Pinned by `TestTestSecondRunCouldNotRunKeepsTheGaps` (Task 6),
  whose second row has a failed build in a run that could not run, and, for the first run, by
  plan 1's `TestTestCouldNotRun`.
- **Q2 (R8, point 2). The note of a `FAIL` whose second run could not run.** The parts of the
  first run's reading, without part 4, since those packages were not tested; the skipped count
  comes from the first run alone. Pinned by `TestTestSecondRunCouldNotRun` (`...; 1 test failed;
  2 tests skipped`). Part 5 is the one exception (R8, point 7, below).
- **Q3 (R8, point 3). The count with no first run.** Every folder that the plain form compiles
  counts, one with no test file too. Pinned by `TestTestWithNoFirstRun` (`2 packages tested
  without ...` for a module whose second folder has no test file).
- **Q4 (R8, point 4). The name of the plain run when there is no first run.** It is named
  `go test -json (without the race detector and cgo)` when it could not run, as the second command
  (R1, point 10). Pinned by `TestTestWithNoFirstRun`.
- **Q5 (R8, point 5). A folder on the second run's list in which the Go command finds no Go
  file.** Read as the Go command reports it; nothing is built for it. "Error surface" keeps its row
  and says what a user would see. No test.
- **R8, point 6. The second run's output in a `FAIL`.** When the first run found a failure and the
  second could not run, the second run's output follows the first run's block and begins with the
  line `go test -json (without the race detector and cgo) could not run:`. Pinned by
  `TestTestSecondRunCouldNotRun`.
- **R8, point 7. Part 5 of the note has the host gap's number**, in every result, so the two never
  differ, as in plan 1, where one variable gives both. In a `FAIL` whose second run could not run
  after its stream was read, that number counts the packages whose build failed in the second
  run. Pinned by the third row of `TestTestSecondRunCouldNotRunKeepsTheGaps` (Task 6). The
  controller added this row after the reviewer's last run of the plan's tests. Run on 2026-11-20
  against the reviewer's prototype, which does not have this ruling, the row fails in that number
  alone (`1 package does not build here` where it wants `2 packages do not build here`); the
  test's other rows pass there.

---

### Task 1: The CPU level of the test run (R2)

Spec: section 8, the Go-environment paragraph; section 5, rule 6 (one clause).

**Files:**
- Modify: `internal/tools/gocmd.go` (`hostEnv`, the comments of `OnHost` and `CCWorks`)
- Modify: `internal/repo/tags.go` (`judge.match`, the comment of `PlanHost`)
- Test: `internal/tools/gocmd_test.go`, `internal/repo/tags_test.go`

**Interfaces:**
- Consumes: plan 1's `tools.Go`, `repo.PlanHost`, `repo.Platform`, `repo.Target`.
- Produces: `func (g Go) OnHost(ctx context.Context, cgo bool, args ...string) Output`
  Runs go with args for this host: GOOS and GOARCH are the host's, CGO_ENABLED
  is 1 when cgo is true, else 0, and the CPU level is the lowest, GOAMD64=v1
  and GOARM64=v8.0, each in place of whatever Env holds (section 5, rule 6;
  section 8).
- Produces: `func (g Go) CCWorks(ctx context.Context) bool`
  True when the host has a working C compiler: the words of go env CC, split as
  the Go command splits them, run with --version, exit 0 within 30 seconds
  (C10). Both commands get OnHost's environment with cgo on.
- Produces: `func PlanHost(m *Module, toolchain string, host Platform, cgo, race bool) HostPlan`
  As plan 1 has it, with one more clause: the host is judged at the lowest CPU
  level, amd64.v1 or arm64.v8.0, which the test run pins (section 8). Task 3
  gives the whole comment.

- [ ] **Step 1: Write the failing tests**

In `internal/tools/gocmd_test.go`, change `TestEnvironmentOfEachMode`: add `"GOARM64=v9.0"` to
`base`, and make `want` read:

```go
	want := []map[string]string{
		{"GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "GOARM64": "v9.0", "CGO_ENABLED": "0"},
		{"GOOS": runtime.GOOS, "GOARCH": runtime.GOARCH, "GOAMD64": "v1", "GOARM64": "v8.0", "CGO_ENABLED": "1"},
		{"GOOS": runtime.GOOS, "GOARCH": runtime.GOARCH, "GOAMD64": "v1", "GOARM64": "v8.0", "CGO_ENABLED": "0"},
		{"GOOS": "windows", "GOARCH": "arm64", "GOAMD64": "v3", "GOARM64": "v9.0", "CGO_ENABLED": "1"},
	}
```

Add:

```go
// TestTheCCProbeHasTheTestRunsEnvironment: both commands of CCWorks get OnHost's environment with
// cgo on, the CPU level pinned (R2).
func TestTheCCProbeHasTheTestRunsEnvironment(t *testing.T) {
	var calls []call
	g := Go{Dir: "/m", Toolchain: "go1.27.3", Env: []string{"PATH=/bin", "GOAMD64=v3", "GOARM64=v9.0", "CGO_ENABLED=0"},
		Exec: fake(&calls, func(argv []string) Output {
			if argv[0] == "go" {
				return Output{Stdout: "gcc\n"}
			}
			return Output{}
		})}
	if !g.CCWorks(context.Background()) || len(calls) != 2 {
		t.Fatalf("CCWorks ran %v", calls)
	}
	want := map[string]string{"GOOS": runtime.GOOS, "GOARCH": runtime.GOARCH, "GOAMD64": "v1", "GOARM64": "v8.0", "CGO_ENABLED": "1"}
	for _, c := range calls {
		for k, v := range want {
			if got, n := lookup(c.env, k); got != v || n != 1 {
				t.Errorf("%q: %s = %q in %d entries, want %q in 1", c.argv, k, got, n, v)
			}
		}
	}
}
```

In `internal/repo/tags_test.go` add:

```go
// TestPlanHostJudgesTheArm64Level: an arm64 host is judged at arm64.v8.0, the level the test run
// pins (R2).
func TestPlanHostJudgesTheArm64Level(t *testing.T) {
	m := loadModule(t, map[string]string{
		"plain/p.go": "package plain\n",
		"v80/v.go":   "//go:build arm64.v8.0\n\npackage v80\n",
		"v81/v.go":   "//go:build arm64.v8.1\n\npackage v81\n",
	})
	for host, want := range map[Platform]int{{"linux", "arm64"}: 2, {"darwin", "arm64"}: 2, Target: 1} {
		if got := PlanHost(m, "go1.27.3", host, false, false).Packages; got != want {
			t.Errorf("PlanHost(%s).Packages = %d, want %d", host, got, want)
		}
	}
}
```

- [ ] **Step 2: Run the tests to see them fail**

Run:

```
go test ./internal/tools/ ./internal/repo/ -run 'TestEnvironmentOfEachMode|TestTheCCProbe|TestPlanHostJudgesTheArm64Level'
```

Expected: FAIL: `GOAMD64 = "v3"` and `GOARM64 = "v9.0"` for the `OnHost` calls and both `CCWorks`
calls; `PlanHost(linux/arm64).Packages = 1, want 2`.

- [ ] **Step 3: Implement**, with the interface comments from the Interfaces block

`hostEnv(cgo bool) []string` in `internal/tools/gocmd.go` adds `GOAMD64=v1` and `GOARM64=v8.0`
after `CGO_ENABLED`, so `OnHost` and `CCWorks` get them. `judge.match` in `internal/repo/tags.go`
adds the tool tag `arm64.v8.0` when `p.Arch` is `arm64`, as it adds `amd64.v1` for `amd64`. The
`Reproduce:` lines do not gain the two variables (R2, point 4). Only these two are pinned: on other
architectures their own level variables, such as `GORISCV64`, pass through (R2, point 3).

- [ ] **Step 4: Run the whole suite**

Run: `go test ./...`, then `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./...`, `gofmt -l .` and
`go vet ./...`
Expected: `ok` for every package under both toolchains; `gofmt` prints nothing; `go vet` is clean.

- [ ] **Step 5: Commit**

```
git add internal/tools/gocmd.go internal/tools/gocmd_test.go internal/repo/tags.go internal/repo/tags_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Pin the CPU level of the test run and judge an arm64 host at arm64.v8.0"
```

### Task 2: Rule 4's note names only the tags a test file needs (R5)

Spec: section 5, rule 4.

**Files:**
- Modify: `internal/repo/tags.go` (`DiscoverTags`, the comment of `TagPlan`)
- Test: `internal/repo/tags_test.go`

**Interfaces:**
- Consumes: plan 1's `DiscoverTags`, `smallestSet`, `tagsOf`, `excludesTarget`.
- Produces: `type TagPlan struct{ Sets [][]string; Uncompiled int; TestTags []string }`
  The tag sets DiscoverTags finds for a module. Sets: those under which some
  file compiles for Target, the empty set first when it is one, then by size and
  sorted order; none means no packages (M6). Uncompiled: the files no set
  compiles. TestTags: sorted, the tags of the smallest set of some _test.go
  file's build line, so a tag a test file only negates is not one (5, rule 4).

- [ ] **Step 1: Write the failing test** in `internal/repo/tags_test.go`

```go
// TestTestTagsAreThoseOfTheSmallestSet: a test file's tag is named in rule 4's note only when the
// smallest tag set of its build line holds it (R5).
func TestTestTagsAreThoseOfTheSmallestSet(t *testing.T) {
	for line, want := range map[string][]string{
		"//go:build !integration":         nil,
		"//go:build integration":          {"integration"},
		"//go:build integration && !race": {"integration"},
		"//go:build integration || e2e":   {"e2e"},
	} {
		m := loadModule(t, map[string]string{"a.go": "package p\n", "a_test.go": line + "\n\npackage p\n"})
		if got := DiscoverTags(m, "go1.27.3").TestTags; !slices.Equal(got, want) {
			t.Errorf("%s: TestTags = %q, want %q", line, got, want)
		}
	}
}
```

The last row follows from R5 as written: the smallest set of `integration || e2e` is `{e2e}`,
the first in sorted order (rule 3), so the note names `e2e` alone.

- [ ] **Step 2: Run the test to see it fail**

Run: `go test ./internal/repo/ -run TestTestTagsAreThoseOfTheSmallestSet`
Expected: FAIL: `//go:build !integration: TestTags = ["integration"], want []` and
`//go:build integration || e2e: TestTags = ["e2e" "integration"], want ["e2e"]`.

- [ ] **Step 3: Implement**, with the interface comment from the Interfaces block

In `DiscoverTags`, a test file no longer adds every discovered tag it names. After `discovered` is
known, for each `_test.go` file whose name does not exclude the target and whose constraint is not
nil, take the sorted discovered tags its line names, and add the tags of
`smallestSet(f.expr, named, j)` when it gives one. Compute it in a pass of its own: the loop that
builds the candidate sets skips a line it has seen, which may be a non-test file's.

- [ ] **Step 4: Run the whole suite**

Run: `go test ./...`, then `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./...`, `gofmt -l .` and
`go vet ./...`
Expected: `ok` for every package under both toolchains; `gofmt` and `go vet` clean.

- [ ] **Step 5: Commit**

```
git add internal/repo/tags.go internal/repo/tags_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Name in rule 4's note only the tags of a test file's smallest tag set"
```

### Task 3: The host plan for two runs and for test files (R1, points 1 and 2; R3)

Spec: section 5, rule 6 and rule 13; 5.1.

**Files:**
- Modify: `internal/repo/tags.go` (`HostPlan`, `PlanHost`)
- Test: `internal/repo/tags_test.go`

**Interfaces:**
- Consumes: `judge.match` with `arm64.v8.0` (Task 1); plan 1's `RaceSupported`, `readGoFiles`.
- Produces: `type HostPlan struct`, with the fields below
  What the test runs on a host reach, judged from the files before any command:
  the first run with its own settings, the plain form (this host's platform,
  cgo off, no tags) for the second, and the test files that no run here
  compiles (M3; rules 6 and 13). Lists hold the sorted slash paths of package
  folders.
- Produces: `func PlanHost(m *Module, toolchain string, host Platform, cgo, race bool) HostPlan`
  The HostPlan of module m on host when the first run has cgo on or off and the
  build tag race when race is true. Release tags, experiments and the CPU level
  (amd64.v1, arm64.v8.0) are judged as the Go command sets them under
  toolchain; a file Go cannot judge counts as compiled (M7). Reads files only.

The fields, with their comments, as the code holds them:

```go
type HostPlan struct {
	// Packages is the number of folders with a file that the first run compiles.
	Packages int
	// Left is the folders with a file that compiles for Target and none that the
	// first run or the plain form compiles: the packages of the host gap.
	Left []string
	// Plain is the folders the second run tests: those with a test file that the
	// plain form compiles and a file that it compiles and the first run leaves
	// out. With Packages 0, every folder with a file the plain form compiles.
	Plain []string
	// LeftFiles is the number of test files that do not build for this host: on a
	// host that is not Target, compiled for Target, compiled neither by the first
	// run nor by the plain form nor by the full settings, outside Left's folders.
	LeftFiles int
	// RaceOrCgoFiles is the number of test files that neither the first run nor
	// the plain form compiles and the full settings do: this host's platform,
	// cgo on, and the tag race where the platform has a race detector.
	RaceOrCgoFiles int
	// Excluded is as plan 1 left it, until Task 5 removes it.
	Excluded []string
}
```

- [ ] **Step 1: Write the failing test** in `internal/repo/tags_test.go`

```go
// TestPlanHostForTwoRuns covers R1, points 1 and 2, and R3: which folders the second run tests, and
// which test files no run on the host reaches, for hosts with and without a C compiler and a race
// detector. windows/arm64 has no race detector; darwin's race detector needs no cgo.
func TestPlanHostForTwoRuns(t *testing.T) {
	m := loadModule(t, map[string]string{
		"plain/p.go":             "package plain\n",
		"plain/p_test.go":        "package plain\n",
		"norace/n.go":            "package norace\n",
		"norace/n_test.go":       "//go:build !race\n\npackage norace\n",
		"nocgo/c.go":             "package nocgo\n",
		"nocgo/c_test.go":        "//go:build !cgo\n\npackage nocgo\n",
		"racefile/r.go":          "package racefile\n",
		"racefile/r_test.go":     "//go:build race\n\npackage racefile\n",
		"cgofile/g.go":           "package cgofile\n",
		"cgofile/g_test.go":      "//go:build cgo\n\npackage cgofile\n",
		"cgonorace/x.go":         "package cgonorace\n",
		"cgonorace/x_test.go":    "//go:build cgo && !race\n\npackage cgonorace\n",
		"pair/on.go":             "//go:build race\n\npackage pair\n",
		"pair/off.go":            "//go:build !race\n\npackage pair\n",
		"pair/pair_test.go":      "package pair\n",
		"whole/w.go":             "//go:build !race\n\npackage whole\n",
		"whole/w_test.go":        "//go:build !race\n\npackage whole\n",
		"notest/n.go":            "//go:build !race\n\npackage notest\n",
		"lxfile/l.go":            "package lxfile\n",
		"lxfile/l_linux_test.go": "package lxfile\n",
		"lxpkg/l_linux.go":       "package lxpkg\n",
		"lxpkg/l_linux_test.go":  "package lxpkg\n",
	})
	darwin, windows := Platform{"darwin", "arm64"}, Platform{"windows", "arm64"}
	tests := []struct {
		host      Platform
		cgo, race bool
		want      HostPlan
	}{
		// Linux with a C compiler: whole is left out whole, notest has no test file, cgonorace's
		// test runs nowhere here (choice 7).
		{Target, true, true, HostPlan{Packages: 9, Plain: []string{"nocgo", "norace", "pair", "whole"}}},
		// Linux without one: the first run is plain, so no second run; the race and cgo test files
		// are counted.
		{Target, false, false, HostPlan{Packages: 11, RaceOrCgoFiles: 2}},
		{darwin, true, true, HostPlan{Packages: 8, Left: []string{"lxpkg"}, Plain: []string{"nocgo", "norace", "pair", "whole"}, LeftFiles: 1}},
		// macOS without a C compiler: the race detector runs, cgo is off.
		{darwin, false, true, HostPlan{Packages: 8, Left: []string{"lxpkg"}, Plain: []string{"norace", "pair", "whole"}, LeftFiles: 1, RaceOrCgoFiles: 1}},
		{windows, true, false, HostPlan{Packages: 10, Left: []string{"lxpkg"}, Plain: []string{"nocgo"}, LeftFiles: 1}},
		{windows, false, false, HostPlan{Packages: 10, Left: []string{"lxpkg"}, LeftFiles: 1, RaceOrCgoFiles: 2}},
	}
	for _, tt := range tests {
		got := PlanHost(m, "go1.27.3", tt.host, tt.cgo, tt.race)
		if got.Packages != tt.want.Packages || !slices.Equal(got.Left, tt.want.Left) || !slices.Equal(got.Plain, tt.want.Plain) ||
			got.LeftFiles != tt.want.LeftFiles || got.RaceOrCgoFiles != tt.want.RaceOrCgoFiles {
			t.Errorf("PlanHost(%s, cgo %t, race %t) = %+v, want %+v", tt.host, tt.cgo, tt.race, got, tt.want)
		}
	}
	// No first run (R1, point 2): every folder the plain form compiles, with a test file or not.
	nf := loadModule(t, map[string]string{
		"a/a.go":      "//go:build !race\n\npackage a\n",
		"a/a_test.go": "//go:build !race\n\npackage a\n",
		"b/b.go":      "//go:build !race\n\npackage b\n",
	})
	if got := PlanHost(nf, "go1.27.3", Target, true, true); got.Packages != 0 || !slices.Equal(got.Plain, []string{"a", "b"}) || got.Left != nil {
		t.Errorf("no first run: PlanHost = %+v", got)
	}
	// R3: a test file falls in at most one group. b_test.go is compiled by the full settings and by
	// the target, by no run on this host, and its folder is not in Left (b.go runs): it counts in
	// RaceOrCgoFiles alone.
	gr := loadModule(t, map[string]string{
		"b/b.go":      "package b\n",
		"b/b_test.go": "//go:build linux || cgo\n\npackage b\n",
	})
	if got := PlanHost(gr, "go1.27.3", Platform{"darwin", "arm64"}, false, true); got.Left != nil || got.RaceOrCgoFiles != 1 || got.LeftFiles != 0 {
		t.Errorf("one group: PlanHost = %+v, want RaceOrCgoFiles 1, LeftFiles 0", got)
	}
}
```

Every row was computed on 2026-11-20 by a scratch implementation of the rules above under go1.27.3
and go1.26.0 on linux/amd64. In the last check `b.go` has no build line on purpose: behind the same
line as the test file, `b` would be in `Left`, and the rule on `Left` would hide a count in both
groups.

- [ ] **Step 2: Run the test to see it fail**

Run: `go test ./internal/repo/ -run TestPlanHostForTwoRuns`
Expected: FAIL to compile: `got.Plain undefined (type HostPlan has no field or method Plain)`.

- [ ] **Step 3: Implement `HostPlan` and `PlanHost`**, with the interface comments from the
  Interfaces block

`PlanHost` judges each file four ways with `j.match`: the first run (`host`, `race` tag when
`race`, `cgo`), the plain form (`host`, no tags, cgo off), the full settings (`host`, the `race`
tag when `RaceSupported(host)`, cgo on) and the target (`Target`, no tags, cgo off); an error
counts as compiled. Per folder it keeps: some file compiled by the first run, by the plain form,
by the target; some test file compiled by the plain form; some file compiled by the plain form and
not by the first run. A file is a test file when its name ends in `_test.go`. Then `Packages`,
`Left` and `Plain` follow the field comments, and each test file compiled by neither the first run
nor the plain form counts in `RaceOrCgoFiles` when the full settings compile it, else in
`LeftFiles` under that field's conditions. `Left` needs the folders first, so count the files
after the folders are known. `Excluded` is computed as plan 1 computes it.

- [ ] **Step 4: Run the whole suite**

Run: `go test ./...`, then `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./...`, `gofmt -l .` and
`go vet ./...`
Expected: `ok` for every package under both toolchains; `gofmt` and `go vet` clean.

- [ ] **Step 5: Commit**

```
git add internal/repo/tags.go internal/repo/tags_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Work out from the files which packages a second test run tests and which test files no run on the host reaches"
```

### Task 4: Skipped tests (R4)

Spec: section 7, rule 9.

**Files:**
- Modify: `internal/checks/gotest.go` (`readFailures`, `testNote`)
- Test: `internal/checks/gotest_test.go`

**Interfaces:**
- Consumes: plan 1's `checks.Test`, `input`, `goMod`, `seedOf` (test helpers in package
  `checks_test`), `floortest.WriteModule`.
- Produces: nothing exported; Test's note gains R6's part 8, after the parts of plan 1 and E20,
  before the tags part.
- Produces: `type testCall struct{ argv, env []string }`
  A test helper in gotest_test.go, as the two below: one go test command that
  Test started, its arguments and its environment.
- Produces: `func runTestIn(...) (checks.Result, []testCall)`, in full in the block below
  Runs Test on in with a fake Go command: go env CC prints gcc, which works when
  cc is true, and each go test command gets the next of answers; one more fails
  t. Returns the result and the go test commands in the order they ran.
- Produces: `func runTest(...) (checks.Result, int64, []testCall)`, in full in the block below
  runTestIn on a module written from files (slash path to content) with a go.mod
  for module (goMod), on the host label host; files is not changed. Also
  returns the module's seed.

```go
func runTestIn(t *testing.T, in checks.Input, cc bool, answers ...tools.Output) (checks.Result, []testCall)

func runTest(t *testing.T, module string, files map[string]string, host repo.Platform, cc bool,
	answers ...tools.Output) (checks.Result, int64, []testCall)
```

- [ ] **Step 1: Write the helpers and the failing test** in `internal/checks/gotest_test.go`

```go
func TestTestCountsSkippedTests(t *testing.T) {
	files := map[string]string{
		"sk.go":      "package sk\n",
		"sk_test.go": "package sk\n",
		"it_test.go": "//go:build integration\n\npackage sk\n",
	}
	ev := func(action, test string) string {
		return fmt.Sprintf(`{"Action":%q,"Package":"example.com/sk","Test":%q}`, action, test) + "\n"
	}
	done := `{"Action":"pass","Package":"example.com/sk"}` + "\n"
	tests := []struct{ stream, part string }{
		{ev("run", "TestS") + ev("skip", "TestS") + done, "; 1 test skipped"},
		{ev("skip", "TestS") + ev("skip", "TestT") + ev("pass", "TestU") + done, "; 2 tests skipped"},
		// A parent and its subtest count once, as failed tests do.
		{ev("skip", "TestP/a") + ev("skip", "TestP") + done, "; 1 test skipped"},
		// A package with no test files is a skip event without a test, as lo-race.jsonl shows.
		{`{"Action":"skip","Package":"example.com/sk/none"}` + "\n" + done, ""},
	}
	for _, tt := range tests {
		r, seed, _ := runTest(t, "example.com/sk", files, repo.Target, true, tools.Output{Stdout: tt.stream})
		note := fmt.Sprintf("host linux/amd64, seed %d%s; tests behind tags integration compiled, not run", seed, tt.part)
		if r.Outcome != checks.OK || r.Note != note {
			t.Errorf("with the stream\n%s: Test = %+v; want the note %q", tt.stream, r, note)
		}
	}
}
```

Write `testCall`, `runTestIn` and `runTest` with the comments of the Interfaces block; `runTest`
copies `files` with `maps.Clone`, so `gotest_test.go` gains the import `maps` (`slices` is there
already). The fake answers a
command whose `argv[1]` is `env` with `gcc\n`, the C compiler's `--version` with code 0 when `cc`
is true and 1 otherwise, and `go test` from `answers`, recording a copy of its `argv` and `env`.

- [ ] **Step 2: Run the test to see it fail**

Run: `go test ./internal/checks/ -run TestTestCountsSkippedTests`
Expected: FAIL: the notes lack `; 1 test skipped` and `; 2 tests skipped`.

- [ ] **Step 3: Implement**

`readFailures` also records, by package and test name, each test with a `skip` event whose `Test`
is not empty, and each test with a `pass` or `fail` event. A test is skipped when it has a skip and
no pass or fail; count the leaves among them with `leaves`, per package. `testNote` takes the
count and writes `; 1 test skipped` or `; <n> tests skipped` after the E20 part and before the tags
part (R6). Shape the reading as N5 says, sets by package and test name, so that Task 5 merges two
readings by union.

- [ ] **Step 4: Run the whole suite**

Run: `go test ./...`, then `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./...`, `gofmt -l .` and
`go vet ./...`
Expected: `ok` for every package under both toolchains; `gofmt` and `go vet` clean.

- [ ] **Step 5: Commit**

```
git add internal/checks/gotest.go internal/checks/gotest_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Count skipped tests on the test line"
```

### Task 5: The second run (R1, points 3 to 12)

Spec: section 5, the table's `test` row and rule 13; section 7, rule 9; 9.3.

**Files:**
- Modify: `internal/checks/gotest.go` (`test`, the comment of `Test`; E20's gap and note part go)
- Modify: `internal/repo/tags.go` (`HostPlan.Excluded` goes), `internal/repo/tags_test.go`
  (`TestPlanHostExcluded` goes)
- Create: `internal/checks/testdata/events/lo-race.jsonl`, `lo-plain.jsonl`, `lo-plain-fail.jsonl`,
  `lo-race-both.jsonl`, `lo-plain-both.jsonl`, `nofirst.jsonl`
- Modify: `testdata/fixtures/test-norace/slow/slow.go`, `slow_test.go`,
  `testdata/fixtures/test-nocgo/pure/pure.go`, `pure_test.go`
- Create: `testdata/fixtures/test-norace-file/go.mod`, `add.go`, `add_test.go`, `allocs_test.go`
- Test: `internal/checks/gotest_test.go`, `cmd/floor/proofs_test.go`

**Interfaces:**
- Consumes: `HostPlan.Plain`, `HostPlan.Packages`, `HostPlan.Left` (Task 3); `runTest`,
  `runTestIn`, `testCall` and the skipped count (Task 4); plan 1's `couldNotRun`,
  `decodeEvents`, `foreignBuild`, `readFailures`, `reproduceLine`, `packageArg`, `shellWord`.
- Produces: `var Test Check`
  Runs the module's tests on the host with the race detector and the seed of
  5, rule 11, without discovered tags (rules 4, 6), then, without the race
  detector and cgo, each package in which that run leaves out a file (rule
  13). A failure in either run fails; what the host lacks is a named gap
  (5.1), whatever the outcome. After: compromised and build.
- Produces: `type HostPlan struct`
  Task 3's comment and fields, without the field Excluded.

- [ ] **Step 1: Write the fixtures**

`test-norace` and `test-nocgo` keep their `go.mod`, `add.go` and `add_test.go`; four files change.
`test-norace-file` is new. Every file is as `gofmt` writes it.

```
-- test-norace/slow/slow.go --
//go:build !race

// Package slow builds only without the race detector, so only the run without it tests it.
package slow

// Answer returns 42.
func Answer() int { return 42 }
-- test-norace/slow/slow_test.go --
//go:build !race

package slow

import "testing"

// TestWithoutTheRaceDetector fails: only the run without the race detector reaches it, and its
// failure must fail the check.
func TestWithoutTheRaceDetector(t *testing.T) {
	t.Fatal("this test ran without the race detector and failed")
}
-- test-nocgo/pure/pure.go --
//go:build !cgo

// Package pure builds only without cgo, so only the run without cgo tests it where a C compiler
// works.
package pure

// Answer returns 42.
func Answer() int { return 42 }
-- test-nocgo/pure/pure_test.go --
//go:build !cgo

package pure

import "testing"

// TestWithoutCgo fails: only a run without cgo reaches it, and its failure must fail the check.
func TestWithoutCgo(t *testing.T) {
	t.Fatal("this test ran without cgo and failed")
}
-- test-norace-file/go.mod --
module example.com/noracefile

go 1.26.0
-- test-norace-file/add.go --
// Package add adds.
package add

// Add returns the sum of a and b.
func Add(a, b int) int { return a + b }
-- test-norace-file/add_test.go --
package add

import "testing"

func TestAdd(t *testing.T) {
	if got := Add(2, 3); got != 5 {
		t.Errorf("Add(2, 3) = %d, want 5", got)
	}
}
-- test-norace-file/allocs_test.go --
//go:build !race

package add

import "testing"

// TestAllocs stands for the allocation tests that a common idiom keeps from the race detector. It
// fails: only the run without the race detector reaches it, and its failure must fail the check.
func TestAllocs(t *testing.T) {
	t.Fatal("this test ran without the race detector and failed")
}
```

- [ ] **Step 2: Write the file maps, then record the streams** in
  `internal/checks/testdata/events/`

Add to `internal/checks/gotest_test.go`:

```go
// loFiles is the module example.com/lo from which the lo-*.jsonl streams were recorded. Its root
// package has a race and !race pair, so the run with the race detector leaves norace.go out, and
// plainonly has a test file only without the race detector: both are in the second run. LO_FAIL_BOTH
// and LO_FAIL_PLAIN made a test fail when the streams were recorded.
var loFiles = map[string]string{
	"lo.go":     "// Package lo has tests that run with and without the race detector.\npackage lo\n",
	"race.go":   "//go:build race\n\npackage lo\n\nconst raceEnabled = true\n",
	"norace.go": "//go:build !race\n\npackage lo\n\nconst raceEnabled = false\n",
	"lo_test.go": `package lo

import (
	"os"
	"testing"
)

func TestBoth(t *testing.T) {
	if os.Getenv("LO_FAIL_BOTH") != "" {
		t.Fatal("TestBoth failed")
	}
}

func TestSkipUnderRace(t *testing.T) {
	if raceEnabled {
		t.Skip("skipped under the race detector")
	}
}

func TestSkipAlways(t *testing.T) {
	t.Skip("always skipped")
}
`,
	"plainonly/p.go": "// Package plainonly has tests only without the race detector.\npackage plainonly\n",
	"plainonly/p_test.go": `//go:build !race

package plainonly

import (
	"os"
	"testing"
)

func TestPlainOnly(t *testing.T) {
	if os.Getenv("LO_FAIL_PLAIN") != "" {
		t.Fatal("TestPlainOnly failed")
	}
}
`,
}

// nofirstFiles is the module example.com/nofirst from which nofirst.jsonl was recorded: every file
// says //go:build !race, so a run with the race detector compiles none of them, and sub has no test
// file.
var nofirstFiles = map[string]string{
	"n.go":      "//go:build !race\n\n// Package nofirst builds only without the race detector.\npackage nofirst\n",
	"n_test.go": "//go:build !race\n\npackage nofirst\n\nimport \"testing\"\n\nfunc TestPlain(t *testing.T) {}\n",
	"sub/s.go":  "//go:build !race\n\n// Package sub has no test file.\npackage sub\n",
}
```

Record with go1.27.3 on linux/amd64 with a working C compiler. Write `loFiles` and `nofirstFiles`
into two folders outside the repository, each with a `go.mod` of `module example.com/lo` or
`module example.com/nofirst` and `go 1.26.0`. In each folder run, keeping standard output:

```
env -u GOFLAGS -u GOOS -u GOARCH -u GOAMD64 -u GOARM64 -u CC -u GOWORK -u GOEXPERIMENT GOTOOLCHAIN=local GOENV=off GOPROXY=off GOAMD64=v1 GOARM64=v8.0 <variables> go test -json <arguments> > <file>
```

| File | Folder | Variables | Arguments | Exit code |
| --- | --- | --- | --- | --- |
| `lo-race.jsonl` | lo | `CGO_ENABLED=1` | `-race -shuffle=42 ./...` | 0 |
| `lo-plain.jsonl` | lo | `CGO_ENABLED=0` | `-shuffle=42 . ./plainonly` | 0 |
| `lo-plain-fail.jsonl` | lo | `CGO_ENABLED=0 LO_FAIL_PLAIN=1` | `-shuffle=42 . ./plainonly` | 1 |
| `lo-race-both.jsonl` | lo | `CGO_ENABLED=1 LO_FAIL_BOTH=1` | `-race -shuffle=42 ./...` | 1 |
| `lo-plain-both.jsonl` | lo | `CGO_ENABLED=0 LO_FAIL_BOTH=1` | `-shuffle=42 . ./plainonly` | 1 |
| `nofirst.jsonl` | nofirst | `CGO_ENABLED=0` | `-shuffle=42 ./...` | 0 |

In each file replace the UTC offset of every `Time` by `Z`, as plan 1 did; change nothing else.
Check, as recorded on 2026-11-20: `lo-race.jsonl` holds `skip` events for `TestSkipAlways` and
`TestSkipUnderRace` and a `skip` without `Test` for `example.com/lo/plainonly`; `lo-plain.jsonl`
holds `pass` for `TestSkipUnderRace` and `TestPlainOnly` and `skip` for `TestSkipAlways`;
`lo-plain-fail.jsonl` holds the output line `    p_test.go:12: TestPlainOnly failed`; both
`-both` files hold `    lo_test.go:10: TestBoth failed`; `nofirst.jsonl` holds `pass` for
`TestPlain` and a `skip` without `Test` for `example.com/nofirst/sub`. The tests below also need
two elapsed times: `lo-plain-fail.jsonl` holds `--- FAIL: TestPlainOnly (0.00s)`, and both `-both`
files hold `--- FAIL: TestBoth (0.00s)`. When a recording prints another time, such as `(0.01s)` on
a loaded machine, record that file again; never edit a time by hand.

- [ ] **Step 3: Write the failing tests**

In `internal/checks/gotest_test.go`, delete `excludedRun`, the constant `excludedGap`,
`TestTestExcludedPackagesAreAGap`, `TestTestAllThreeGaps` and `TestTestOnlyExcludedPackages`. The
file gains the import `strconv`. Add the helpers `stream` and `envValue` with these comments, and
the tests:

```go
// stream returns the files testdata/events/<name>.jsonl, joined in the order given; write its body.
func stream(t *testing.T, names ...string) string

// envValue returns the value of the last entry of env that names name, or "" with none; write its
// body.
func envValue(env []string, name string) string

// second is the name of the second command where a run that could not run is named (R1, point 10).
const second = "go test -json (without the race detector and cgo)"

func TestTestBothRunsPass(t *testing.T) {
	r, seed, calls := runTest(t, "example.com/lo", loFiles, repo.Target, true,
		tools.Output{Stdout: stream(t, "lo-race")}, tools.Output{Stdout: stream(t, "lo-plain")})
	note := fmt.Sprintf("host linux/amd64, seed %d; 2 packages tested without the race detector and cgo; 1 test skipped", seed)
	if r.Outcome != checks.OK || r.Note != note || r.Gap != "" || len(calls) != 2 {
		t.Fatalf("Test = %+v after %d commands; want the note %q", r, len(calls), note)
	}
	shuffle := fmt.Sprintf("-shuffle=%d", seed)
	if !slices.Equal(calls[0].argv, []string{"go", "test", "-json", "-race", shuffle, "./..."}) || envValue(calls[0].env, "CGO_ENABLED") != "1" ||
		!slices.Equal(calls[1].argv, []string{"go", "test", "-json", shuffle, ".", "./plainonly"}) || envValue(calls[1].env, "CGO_ENABLED") != "0" {
		t.Errorf("commands = %q", calls)
	}
}

func TestTestOnlyTheSecondRunFails(t *testing.T) {
	r, seed, _ := runTest(t, "example.com/lo", loFiles, repo.Target, true,
		tools.Output{Stdout: stream(t, "lo-race")}, tools.Output{Stdout: stream(t, "lo-plain-fail"), Code: 1})
	want := []string{
		"=== RUN   TestPlainOnly", "    p_test.go:12: TestPlainOnly failed", "--- FAIL: TestPlainOnly (0.00s)",
		fmt.Sprintf("Seed: %d", seed),
		fmt.Sprintf("Reproduce: env GOTOOLCHAIN=%s CGO_ENABLED=0 go test -shuffle=%d ./plainonly", floortest.Toolchain(t), seed),
	}
	note := fmt.Sprintf("host linux/amd64, seed %d; 1 test failed; 2 packages tested without the race detector and cgo; 1 test skipped", seed)
	if r.Outcome != checks.Fail || r.Note != note || r.Gap != "" || len(r.Groups) != 1 || r.Groups[0].Count != 1 || !slices.Equal(r.Groups[0].Lines, want) {
		t.Fatalf("Test = %+v\nwant the note %q\nand the lines %q", r, note, want)
	}
}

// TestTestBothRunsFailOneTest: a test that fails in both runs counts once and prints under both
// runs, first then second, each with its Seed and Reproduce lines (R1, points 7 and 8).
func TestTestBothRunsFailOneTest(t *testing.T) {
	r, seed, _ := runTest(t, "example.com/lo", loFiles, repo.Target, true,
		tools.Output{Stdout: stream(t, "lo-race-both"), Code: 1}, tools.Output{Stdout: stream(t, "lo-plain-both"), Code: 1})
	tc := floortest.Toolchain(t)
	failed := []string{"=== RUN   TestBoth", "    lo_test.go:10: TestBoth failed", "--- FAIL: TestBoth (0.00s)", fmt.Sprintf("Seed: %d", seed)}
	want := slices.Concat(failed, []string{fmt.Sprintf("Reproduce: env GOTOOLCHAIN=%s CGO_ENABLED=1 go test -race -shuffle=%d .", tc, seed)},
		failed, []string{fmt.Sprintf("Reproduce: env GOTOOLCHAIN=%s CGO_ENABLED=0 go test -shuffle=%d .", tc, seed)})
	note := fmt.Sprintf("host linux/amd64, seed %d; 1 test failed; 2 packages tested without the race detector and cgo; 1 test skipped", seed)
	if r.Outcome != checks.Fail || r.Note != note || r.Groups[0].Count != 1 || !slices.Equal(r.Groups[0].Lines, want) {
		t.Fatalf("Test = %+v\nwant the note %q\nand the lines %q", r, note, want)
	}
}

// TestTestFirstRunFailsSecondPasses (Review Focus 5): a test that fails with the race detector and
// passes without it fails the check, with the first run's block alone; a later pass never cancels
// a fail (R1, points 6 and 7).
func TestTestFirstRunFailsSecondPasses(t *testing.T) {
	r, seed, _ := runTest(t, "example.com/lo", loFiles, repo.Target, true,
		tools.Output{Stdout: stream(t, "lo-race-both"), Code: 1}, tools.Output{Stdout: stream(t, "lo-plain")})
	want := []string{
		"=== RUN   TestBoth", "    lo_test.go:10: TestBoth failed", "--- FAIL: TestBoth (0.00s)",
		fmt.Sprintf("Seed: %d", seed),
		fmt.Sprintf("Reproduce: env GOTOOLCHAIN=%s CGO_ENABLED=1 go test -race -shuffle=%d .", floortest.Toolchain(t), seed),
	}
	note := fmt.Sprintf("host linux/amd64, seed %d; 1 test failed; 2 packages tested without the race detector and cgo; 1 test skipped", seed)
	if r.Outcome != checks.Fail || r.Note != note || r.Gap != "" || r.Groups[0].Count != 1 || !slices.Equal(r.Groups[0].Lines, want) {
		t.Fatalf("Test = %+v\nwant the note %q\nand the lines %q", r, note, want)
	}
}

// TestTestSecondRunCouldNotRun: after a first run with no failure, test could not run, named by the
// second command; after one with a failure, test fails and the second run's output follows the
// first run's lines after the line that names it (R1, point 6; R8, point 6). The note and the gaps
// follow Q1 and Q2.
func TestTestSecondRunCouldNotRun(t *testing.T) {
	tests := []struct {
		out   tools.Output
		first string // the first line of what the second run's failure to run shows
	}{
		{tools.Output{Code: 2, Stderr: "go: broken\n"}, second + " exited with 2:"},
		{tools.Output{Code: -1, Err: errors.New("signal: killed")}, second + " could not start or was stopped: signal: killed"},
		{tools.Output{Code: 1, Stdout: "not a test event\n"}, "go test printed a line that is not a test event:"},
		{tools.Output{Code: 1, Stdout: stream(t, "lo-plain")}, second + " exited with 1:"}, // no failure explains the exit
		{tools.Output{Code: 1, Stdout: stream(t, "cgobuild")}, "go test could not build runtime/cgo, which is not part of this module:"},
	}
	for _, tt := range tests {
		r, _, _ := runTest(t, "example.com/lo", loFiles, repo.Target, true, tools.Output{Stdout: stream(t, "lo-race")}, tt.out)
		if r.Outcome != checks.Error || r.Note != second+" could not run" || r.Gap != "" || len(r.Text) == 0 || r.Text[0] != tt.first {
			t.Errorf("after a first run that passed, with %+v: Test = %+v", tt.out, r)
		}
		r, seed, _ := runTest(t, "example.com/lo", loFiles, repo.Target, true, tools.Output{Stdout: stream(t, "lo-race-both"), Code: 1}, tt.out)
		note := fmt.Sprintf("host linux/amd64, seed %d; 1 test failed; 2 tests skipped", seed) // no part 4: not tested (Q2)
		if r.Outcome != checks.Fail || r.Note != note || r.Gap != "" || r.Groups[0].Count != 1 || len(r.Groups[0].Lines) < 7 ||
			!strings.HasPrefix(r.Groups[0].Lines[4], "Reproduce: ") || r.Groups[0].Lines[5] != second+" could not run:" ||
			r.Groups[0].Lines[6] != tt.first {
			t.Errorf("after a first run that failed, with %+v: Test = %+v; want the note %q", tt.out, r, note)
		}
	}
}

func TestTestFirstRunCouldNotRun(t *testing.T) {
	r, _, calls := runTest(t, "example.com/lo", loFiles, repo.Target, true, tools.Output{Code: 2, Stderr: "go: broken\n"})
	if r.Outcome != checks.Error || r.Note != "go test -json ./... could not run" || len(calls) != 1 ||
		!slices.Equal(r.Text, []string{"go test -json ./... exited with 2:", "  go: broken"}) {
		t.Fatalf("Test = %+v after %d commands", r, len(calls))
	}
}

// TestTestWithNoFirstRun: when the first run's settings compile no file, the plain form tests every
// folder it compiles, once, with ./... (R1, point 2; Q3, Q4).
func TestTestWithNoFirstRun(t *testing.T) {
	failed := `{"Action":"run","Package":"example.com/nofirst","Test":"TestPlain"}
{"Action":"output","Package":"example.com/nofirst","Test":"TestPlain","Output":"--- FAIL: TestPlain (0.00s)\n"}
{"Action":"fail","Package":"example.com/nofirst","Test":"TestPlain"}
{"Action":"fail","Package":"example.com/nofirst"}
`
	tests := []struct {
		out        tools.Output
		outcome    checks.Outcome
		note, last string // <seed> and <toolchain> stand for theirs; last is the FAIL group's last line
	}{
		{tools.Output{Stdout: stream(t, "nofirst")}, checks.OK, "host linux/amd64, seed <seed>; 2 packages tested without the race detector and cgo", ""},
		{tools.Output{Stdout: failed, Code: 1}, checks.Fail, "host linux/amd64, seed <seed>; 1 test failed; 2 packages tested without the race detector and cgo",
			"Reproduce: env GOTOOLCHAIN=<toolchain> CGO_ENABLED=0 go test -shuffle=<seed> ."},
		{tools.Output{Code: 2, Stderr: "go: broken\n"}, checks.Error, second + " could not run", ""},
	}
	for _, tt := range tests {
		r, seed, calls := runTest(t, "example.com/nofirst", nofirstFiles, repo.Target, true, tt.out)
		fill := strings.NewReplacer("<seed>", strconv.FormatInt(seed, 10), "<toolchain>", floortest.Toolchain(t)).Replace
		if len(calls) != 1 || !slices.Equal(calls[0].argv, []string{"go", "test", "-json", fmt.Sprintf("-shuffle=%d", seed), "./..."}) ||
			envValue(calls[0].env, "CGO_ENABLED") != "0" {
			t.Errorf("commands = %q", calls)
		}
		if r.Outcome != tt.outcome || r.Note != fill(tt.note) || r.Gap != "" ||
			(tt.last != "" && r.Groups[0].Lines[len(r.Groups[0].Lines)-1] != fill(tt.last)) {
			t.Errorf("with %+v: Test = %+v", tt.out, r)
		}
	}
}

// TestTestCountsSkippedTestsOverTwoRuns: a test counts as skipped when a run skips it and no run
// passes or fails it (R4).
func TestTestCountsSkippedTestsOverTwoRuns(t *testing.T) {
	ev := func(action, pkg, test string) string {
		return fmt.Sprintf(`{"Action":%q,"Package":%q,"Test":%q}`, action, pkg, test) + "\n"
	}
	const lo = "example.com/lo"
	tests := []struct {
		first, second tools.Output
		outcome       checks.Outcome
		note          string // <seed> stands for the seed
	}{
		// Skipped under the race detector and run without it: not skipped.
		{tools.Output{Stdout: ev("skip", lo, "TestS")}, tools.Output{Stdout: ev("pass", lo, "TestS")}, checks.OK,
			"host linux/amd64, seed <seed>; 2 packages tested without the race detector and cgo"},
		{tools.Output{Stdout: ev("skip", lo, "TestS")}, tools.Output{Stdout: ev("skip", lo, "TestS")}, checks.OK,
			"host linux/amd64, seed <seed>; 2 packages tested without the race detector and cgo; 1 test skipped"},
		// Review Focus 4: failed in one run and skipped in the other: failed, not skipped.
		{tools.Output{Stdout: ev("skip", lo, "TestS")}, tools.Output{Stdout: ev("fail", lo, "TestS") + `{"Action":"fail","Package":"example.com/lo"}` + "\n", Code: 1},
			checks.Fail, "host linux/amd64, seed <seed>; 1 test failed; 2 packages tested without the race detector and cgo"},
	}
	for _, tt := range tests {
		r, seed, _ := runTest(t, lo, loFiles, repo.Target, true, tt.first, tt.second)
		if note := strings.ReplaceAll(tt.note, "<seed>", strconv.FormatInt(seed, 10)); r.Outcome != tt.outcome || r.Note != note {
			t.Errorf("runs %q and %q: Test = %+v; want the note %q", tt.first.Stdout, tt.second.Stdout, r, note)
		}
	}
}

// TestTestCountsByPackageAndTestName (Review Focus 1): one test name that fails in two packages, one
// in each run, is two failed tests.
func TestTestCountsByPackageAndTestName(t *testing.T) {
	fail := func(pkg string) string {
		return `{"Action":"run","Package":"` + pkg + `","Test":"TestX"}
{"Action":"output","Package":"` + pkg + `","Test":"TestX","Output":"--- FAIL: TestX (0.00s)\n"}
{"Action":"fail","Package":"` + pkg + `","Test":"TestX"}
{"Action":"fail","Package":"` + pkg + `"}
`
	}
	r, seed, _ := runTest(t, "example.com/lo", loFiles, repo.Target, true,
		tools.Output{Stdout: fail("example.com/lo"), Code: 1}, tools.Output{Stdout: fail("example.com/lo/plainonly"), Code: 1})
	note := fmt.Sprintf("host linux/amd64, seed %d; 2 tests failed; 2 packages tested without the race detector and cgo", seed)
	if r.Outcome != checks.Fail || r.Note != note || r.Groups[0].Count != 2 {
		t.Fatalf("Test = %+v; want the note %q", r, note)
	}
	// One package that fails with no named test in both runs is one failed package (R1, point 7).
	died := `{"Action":"output","Package":"example.com/lo","Output":"panic: boom\n"}
{"Action":"fail","Package":"example.com/lo"}
`
	r, seed, _ = runTest(t, "example.com/lo", loFiles, repo.Target, true, tools.Output{Stdout: died, Code: 1}, tools.Output{Stdout: died, Code: 1})
	note = fmt.Sprintf("host linux/amd64, seed %d; 1 package failed; 2 packages tested without the race detector and cgo", seed)
	if r.Outcome != checks.Fail || r.Note != note || r.Groups[0].Count != 1 {
		t.Fatalf("Test = %+v; want the note %q", r, note)
	}
	// One package whose build fails in both runs is one failed package on the target (R1, point 7).
	broken := `{"ImportPath":"example.com/lo [example.com/lo.test]","Action":"build-output","Output":"lo.go:1:1: broken\n"}
{"ImportPath":"example.com/lo [example.com/lo.test]","Action":"build-fail"}
{"Action":"fail","Package":"example.com/lo","FailedBuild":"example.com/lo [example.com/lo.test]"}
`
	r, seed, _ = runTest(t, "example.com/lo", loFiles, repo.Target, true, tools.Output{Stdout: broken, Code: 1}, tools.Output{Stdout: broken, Code: 1})
	note = fmt.Sprintf("host linux/amd64, seed %d; 1 package failed; 2 packages tested without the race detector and cgo", seed)
	if r.Outcome != checks.Fail || r.Note != note || r.Groups[0].Count != 1 {
		t.Fatalf("Test = %+v; want the note %q", r, note)
	}
}

// TestTestSecondReproduceFromAnotherFolder (Review Focus 2): the second Reproduce line goes to the
// module's folder from the folder the command was run in, as the first's does (C13).
func TestTestSecondReproduceFromAnotherFolder(t *testing.T) {
	files := maps.Clone(loFiles)
	files["go.mod"] = goMod(t, "example.com/lo")
	dir := floortest.WriteModule(t, files)
	in := input(t, dir, floortest.Env(t))
	in.Host, in.Dir = repo.Target, filepath.Dir(dir)
	r, _ := runTestIn(t, in, true, tools.Output{Stdout: stream(t, "lo-race")}, tools.Output{Stdout: stream(t, "lo-plain-fail"), Code: 1})
	want := fmt.Sprintf("Reproduce: cd %s && env GOTOOLCHAIN=%s CGO_ENABLED=0 go test -shuffle=%d ./plainonly", filepath.Base(dir), in.Go.Toolchain, seedOf(t, in))
	if r.Outcome != checks.Fail || r.Groups[0].Lines[len(r.Groups[0].Lines)-1] != want {
		t.Fatalf("Test = %+v; want the last line %q", r, want)
	}
}

// TestTestSecondRunWithoutARaceDetector (Review Focus 3): on a platform without a race detector and
// with a C compiler, the first run has cgo on and no -race, and the second has cgo off.
func TestTestSecondRunWithoutARaceDetector(t *testing.T) {
	files := map[string]string{
		"main.go":         "package main\n\nfunc main() {}\n",
		"nocgo/c.go":      "package nocgo\n",
		"nocgo/c_test.go": "//go:build !cgo\n\npackage nocgo\n",
	}
	pass := tools.Output{Stdout: `{"Action":"pass","Package":"example.com/rf"}` + "\n"}
	r, seed, calls := runTest(t, "example.com/rf", files, repo.Platform{OS: "plan9", Arch: "amd64"}, true, pass, pass)
	shuffle := fmt.Sprintf("-shuffle=%d", seed)
	if len(calls) != 2 || !slices.Equal(calls[0].argv, []string{"go", "test", "-json", shuffle, "./..."}) || envValue(calls[0].env, "CGO_ENABLED") != "1" ||
		!slices.Equal(calls[1].argv, []string{"go", "test", "-json", shuffle, "./nocgo"}) || envValue(calls[1].env, "CGO_ENABLED") != "0" {
		t.Errorf("commands = %q", calls)
	}
	note := fmt.Sprintf("host plan9/amd64, seed %d; without the race detector: this platform has none; 1 package tested without the race detector and cgo", seed)
	if r.Outcome != checks.Gap || r.Note != note || r.Gap != "the race detector cannot run (this platform has none), so the tests ran without it" {
		t.Fatalf("Test = %+v; want the note %q", r, note)
	}
}
```

In `internal/repo/tags_test.go` delete `TestPlanHostExcluded`; `TestPlanHostForTwoRuns` covers its
folders. In `cmd/floor/proofs_test.go` replace `excludedEntry` and `TestExcludedPackagesAreNamed`
with:

```go
// firstRun reports whether the test run on this host has the race detector and cgo on, as test
// decides them (5, rule 6); write its body.
func firstRun(t *testing.T) (race, cgo bool)

// TestTestsLeftOutOfTheFirstRunRunInTheSecond: a package whose files all build only without the
// race detector (test-norace) or only without cgo (test-nocgo), and a test file that builds only
// without the race detector beside other code (test-norace-file), are tested without them. A failing
// test there fails the check on every host. A passing one passes with the note where the first run
// has the race detector, and for test-nocgo cgo as well, so that no race gap makes the line a gap.
func TestTestsLeftOutOfTheFirstRunRunInTheSecond(t *testing.T) {
	tests := []struct {
		fixture, file, failing, pkg, passing string
		needsCgo                             bool // whether the passing variant also needs cgo in the first run
	}{
		{"test-norace", "slow/slow_test.go", "TestWithoutTheRaceDetector", "./slow",
			"//go:build !race\n\npackage slow\n\nimport \"testing\"\n\nfunc TestWithoutTheRaceDetector(t *testing.T) {}\n", false},
		{"test-nocgo", "pure/pure_test.go", "TestWithoutCgo", "./pure",
			"//go:build !cgo\n\npackage pure\n\nimport \"testing\"\n\nfunc TestWithoutCgo(t *testing.T) {}\n", true},
		{"test-norace-file", "allocs_test.go", "TestAllocs", ".",
			"//go:build !race\n\npackage add\n\nimport \"testing\"\n\nfunc TestAllocs(t *testing.T) {}\n", false},
	}
	for _, tt := range tests {
		t.Run(tt.fixture, func(t *testing.T) {
			t.Parallel()
			code, out := runFloor(t, floortest.Fixture(t, tt.fixture), ledger.Embedded(), floortest.Env(t), "check")
			reproduce := slices.ContainsFunc(strings.Split(out, "\n"), func(l string) bool {
				return strings.HasPrefix(l, "    Reproduce: env GOTOOLCHAIN=") && strings.HasSuffix(l, " "+tt.pkg)
			})
			// The report ends with "Rerun one check:" after a FAIL, and a host with a gap adds
			// "; gaps: test" to the result line.
			if code != 1 || !strings.Contains(out, "\ntest              FAIL ") || !strings.Contains(out, "--- FAIL: "+tt.failing) || !reproduce ||
				!strings.Contains(out, "\nResult: FAIL (test)") {
				t.Fatalf("with the failing test: code %d, output:\n%s", code, out)
			}
			race, cgo := firstRun(t)
			if !race || tt.needsCgo && !cgo {
				t.Skipf("the test run on this host (%s) lacks the race detector or cgo, so the passing variant would read gap or need no second run", repo.Host())
			}
			dir := floortest.Fixture(t, tt.fixture)
			if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(tt.file)), []byte(tt.passing), 0o644); err != nil {
				t.Fatal(err)
			}
			code, out = runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check")
			if code != 0 || !strings.Contains(out, "\ntest              ok ") ||
				!strings.Contains(out, "; 1 package tested without the race detector and cgo") || lastLine(out) != "Result: PASS" {
				t.Fatalf("with the passing test: code %d, output:\n%s", code, out)
			}
		})
	}
}
```

- [ ] **Step 4: Run the tests to see them fail**

Run: `go test ./internal/checks/ ./cmd/floor/ -run 'TestTest|TestTestsLeftOut'`
Expected: every new unit test fails but one. The lo tests see one `go test` command (for example
`TestTestBothRunsPass`: `Note:host linux/amd64, seed ...; 2 tests skipped ... after 1 commands`);
each lo folder has a file the first run compiles, so they never see E20's gap. The nofirst rows
of `TestTestWithNoFirstRun` see E20's gap and no command. `TestTestFirstRunCouldNotRun` passes
already: it guards today's behaviour. `TestTestsLeftOutOfTheFirstRunRunInTheSecond` sees
`test gap` and exit 0 where it wants `FAIL` and exit 1.

- [ ] **Step 5: Implement**, with the interface comment of `Test` from the Interfaces block

`test` in `internal/checks/gotest.go`:

- With `hp.Packages`, `hp.Plain` and `hp.Left` all empty: `NotRun`, `no packages`, before the
  seed, as today. After the seed, with `Packages` and `Plain` empty and `Left` not: the gap with
  no command, as today.
- The first run, when `hp.Packages` is not 0, is today's command, named `go test -json ./...`. When
  it could not run, return as today; the second run is not started.
- The second run, when `hp.Plain` is not empty: `in.Go.OnHost(ctx, false, "test", "-json",
  "-shuffle=<seed>", <packages>...)`, its packages `./...` when `hp.Packages` is 0, else each folder
  of `hp.Plain` written `.` or `./<folder>`; named `second` (the constant of the tests, defined in
  `gotest.go` as `secondCommand`).
- Judge each run alone with one function over a command, its name and its `cgo` and `race`
  settings: code -1, an unreadable line, a foreign build (E21), or an exit that no failure in its
  own stream explains, each give that run's `couldNotRun`-shaped result under its name; otherwise
  its reading (N5). A run that could not run gives the note no counts (N6); its failed builds,
  when its stream was read, still count in the host gap's number (R8, point 1), as the one run's
  do today, since `gotest.go` works the host gap out before it judges the exit.
- Merge by R1, point 6. A failure in either reading is `FAIL`. Its count is T + P, plus B on the
  target, over the union of the readings (N5). Its lines: for each run that found a failure, in
  the order first, second, that run's lines, `Seed: <seed>` and its `Reproduce:` line, from
  `reproduceLine` with that run's `cgo` and `race` and its failed packages. When the second run
  could not run, the line `go test -json (without the race detector and cgo) could not run:`
  (R8, point 6) and then that run's result's `Text` follow the first run's lines in the group, as
  `build` appends a tag set's output. With no failure and a second run that could not run, the
  result is that run's.
- The note, of a result that is not `error`: R6's parts 1 to 5, 8 and 9 (parts 6 and 7 come in
  Task 6). Part 4 is `<n> package(s) tested without the race detector and cgo`, one text for
  every case, with `<n>` the number of folders of `hp.Plain`; it is printed only when the second
  run (or the one plain run with no first run) ran, and not when it could not run (Q2). Part 5 has
  the host gap's number in every result (R8, point 7): keep one variable for both, as today.
- The gaps, joined by `; `: the race gap whenever a command was started; the host gap, whose
  number is `len(hp.Left)` plus, off the target, the union of the failed builds of each stream read
  (Q1).
- Delete `excludedGap` and the E20 part of `testNote`, and `HostPlan.Excluded` with its loop in
  `PlanHost`. Rewrite the comment of `Test` from the Interfaces block.

- [ ] **Step 6: Run the whole suite**

Run: `go test ./...`, then `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./...`, `gofmt -l .` and
`go vet ./...`
Expected: `ok` for every package under both toolchains; `gofmt` and `go vet` clean. The proofs of
`TestTestsLeftOutOfTheFirstRunRunInTheSecond` run, not skip, on this machine (gcc and the race
detector work).

- [ ] **Step 7: Commit**

```
git add internal/checks internal/repo/tags.go internal/repo/tags_test.go cmd/floor/proofs_test.go testdata/fixtures/test-norace testdata/fixtures/test-nocgo testdata/fixtures/test-norace-file
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Test without the race detector and cgo the packages in which the first run leaves out a file, and withdraw the gap for packages it leaves out"
```

### Task 6: The gaps for test files, the order of the note, and when nothing runs (R3, R6, R7)

Spec: section 5, rule 6; 5.1; 9.3.

**Files:**
- Modify: `internal/checks/gotest.go` (`test`, `testNote`)
- Create: `testdata/fixtures/host-gap/a/a_linux_test.go`
- Create: `testdata/fixtures/test-needs-cgo/go.mod`, `add.go`, `add_test.go`, `cgo_test.go`
- Test: `internal/checks/gotest_test.go`, `cmd/floor/proofs_test.go`

**Interfaces:**
- Consumes: `HostPlan.LeftFiles`, `HostPlan.RaceOrCgoFiles` (Task 3); `runTest`, `testCall`,
  `envValue`, `stream`, the constant `second` (Tasks 4, 5); plan 1's `hostGap`, `notBuiltHere`.
  `gotest_test.go` already imports `maps` and `strconv` (Tasks 4, 5) and `slices` (plan 1).
- Produces: nothing exported; Test names the gaps of R3 and the note's parts 6 and 7.

- [ ] **Step 1: Write the fixtures**

```
-- host-gap/a/a_linux_test.go --
package a

import "testing"

func TestDoubleOnLinux(t *testing.T) {
	if got := Double(3); got != 6 {
		t.Errorf("Double(3) = %d, want 6", got)
	}
}
-- test-needs-cgo/go.mod --
module example.com/needscgo

go 1.26.0
-- test-needs-cgo/add.go --
// Package add adds.
package add

// Add returns the sum of a and b.
func Add(a, b int) int { return a + b }
-- test-needs-cgo/add_test.go --
package add

import "testing"

func TestAdd(t *testing.T) {
	if got := Add(2, 3); got != 5 {
		t.Errorf("Add(2, 3) = %d, want 5", got)
	}
}
-- test-needs-cgo/cgo_test.go --
//go:build cgo

package add

import "testing"

// TestWithCgo runs only where the test run has cgo on. With the C compiler disabled no run on the
// host compiles it, which is the gap of a test file that needs the race detector or cgo.
func TestWithCgo(t *testing.T) {
	if got := Add(1, 1); got != 2 {
		t.Errorf("Add(1, 1) = %d, want 2", got)
	}
}
```

On Linux `host-gap` still builds and passes (`TestTheHostGapFixturePassesOnLinux`). On another
system `a/a_linux_test.go` is a test file that does not build for the host beside other code.

- [ ] **Step 2: Write the failing tests**

In `internal/checks/gotest_test.go`, replace `TestTestBeforeTheRun` and add the rest:

```go
// TestTestBeforeTheRun covers the modules in which go test is not started (M3, R7): no package
// compiles for the host and none is left out of it, or every package is left out, and then the gap
// of R3, point 1 beside the host gap.
func TestTestBeforeTheRun(t *testing.T) {
	darwin := repo.Platform{OS: "darwin", Arch: "arm64"}
	toolsOnly := map[string]string{"t.go": "//go:build tools\n\npackage tools\n"}
	needsCgo := "//go:build cgo\n\npackage cg\n"
	tests := []struct {
		files     map[string]string
		host      repo.Platform
		cc        bool
		outcome   checks.Outcome
		note, gap string // <seed> stands for the seed
	}{
		{toolsOnly, repo.Target, true, checks.NotRun, "no packages", ""},
		// plan9 has no race detector: no race gap is named all the same, since no test ran.
		{toolsOnly, repo.Platform{OS: "plan9", Arch: "amd64"}, true, checks.NotRun, "no packages", ""},
		{map[string]string{"l_linux.go": "package l\n"}, darwin, true, checks.Gap, "host darwin/arm64, seed <seed>; 1 package does not build here",
			"the code does not build for this host (darwin/arm64), so the tests of 1 package did not run"},
		{map[string]string{"l_linux.go": "package l\n", "cg/g_test.go": needsCgo}, darwin, false, checks.Gap,
			"host darwin/arm64, seed <seed>; 1 package does not build here; 1 test file needs the race detector or cgo",
			"the code does not build for this host (darwin/arm64), so the tests of 1 package did not run; " +
				"1 test file needs the race detector or cgo, which the test run on this host does not have, so its tests did not run"},
		// With no package left out the result stays no packages, as plan 1 has it.
		{map[string]string{"cg/g_test.go": needsCgo}, darwin, false, checks.NotRun, "no packages", ""},
	}
	for _, tt := range tests {
		r, seed, calls := runTest(t, "example.com/before", tt.files, tt.host, tt.cc)
		note := strings.ReplaceAll(tt.note, "<seed>", strconv.FormatInt(seed, 10))
		if len(calls) != 0 || r.Outcome != tt.outcome || r.Gap != tt.gap || r.Note != note {
			t.Errorf("%v on %s: %d commands, Test = %+v", tt.files, tt.host, len(calls), r)
		}
	}
}

// TestTestGapsForTestFiles: the gaps of R3 and their note parts, singular and plural; on the target
// no test file is left to the host gap.
func TestTestGapsForTestFiles(t *testing.T) {
	darwin := repo.Platform{OS: "darwin", Arch: "arm64"}
	needsCgo := "//go:build cgo\n\npackage gf\n"
	pass := tools.Output{Stdout: `{"Action":"pass","Package":"example.com/gf"}` + "\n"}
	tests := []struct {
		files     map[string]string
		host      repo.Platform
		cc        bool
		part, gap string
	}{
		{map[string]string{"g_test.go": needsCgo}, darwin, false, "1 test file needs the race detector or cgo",
			"1 test file needs the race detector or cgo, which the test run on this host does not have, so its tests did not run"},
		{map[string]string{"g_test.go": needsCgo, "h_test.go": needsCgo}, darwin, false, "2 test files need the race detector or cgo",
			"2 test files need the race detector or cgo, which the test run on this host does not have, so their tests did not run"},
		{map[string]string{"f_linux_test.go": "package gf\n"}, darwin, true, "1 test file does not build here",
			"1 test file does not build for this host (darwin/arm64), so its tests did not run"},
		{map[string]string{"f_linux_test.go": "package gf\n", "g_linux_test.go": "package gf\n"}, darwin, true, "2 test files do not build here",
			"2 test files do not build for this host (darwin/arm64), so their tests did not run"},
		{map[string]string{"f_linux_test.go": "package gf\n"}, repo.Target, true, "", ""},
		// The commonest case of R3, point 1: the target with no C compiler. Part 3 comes before
		// part 7, and the race gap before the gap of R3, point 1.
		{map[string]string{"g_test.go": needsCgo}, repo.Target, false,
			"without the race detector: no working C compiler; 1 test file needs the race detector or cgo",
			"the race detector cannot run (no working C compiler), so the tests ran without it; " +
				"1 test file needs the race detector or cgo, which the test run on this host does not have, so its tests did not run"},
	}
	for _, tt := range tests {
		files := maps.Clone(tt.files)
		files["gf.go"] = "package gf\n"
		r, seed, _ := runTest(t, "example.com/gf", files, tt.host, tt.cc, pass)
		note, outcome := fmt.Sprintf("host %s, seed %d", tt.host, seed), checks.OK
		if tt.part != "" {
			note, outcome = note+"; "+tt.part, checks.Gap
		}
		if r.Outcome != outcome || r.Note != note || r.Gap != tt.gap {
			t.Errorf("%v on %s: Test = %+v\nwant the note %q and the gap %q", tt.files, tt.host, r, note, tt.gap)
		}
	}
}

// TestTestSecondRunCouldNotRunKeepsTheGaps (Q1; R8, points 1 and 7): on a host label that is not
// the target, a second run that could not run carries the gaps of the first: the host gap and the
// gap of a test file that only the target compiles. When it could not run after its stream was
// read, a package whose build failed in it counts in the host gap's number, and part 5 of the note
// has that number.
func TestTestSecondRunCouldNotRunKeepsTheGaps(t *testing.T) {
	files := map[string]string{
		"main.go":            "package main\n\nfunc main() {}\n",
		"norace/n.go":        "package norace\n",
		"norace/n_test.go":   "//go:build !race\n\npackage norace\n",
		"lx/l_linux.go":      "package lx\n",
		"fx/f.go":            "package fx\n",
		"fx/f_linux_test.go": "package fx\n",
	}
	pass := tools.Output{Stdout: `{"Action":"pass","Package":"example.com/kg"}` + "\n"}
	failed := tools.Output{Code: 1, Stdout: `{"Action":"run","Package":"example.com/kg","Test":"TestX"}
{"Action":"output","Package":"example.com/kg","Test":"TestX","Output":"--- FAIL: TestX (0.00s)\n"}
{"Action":"fail","Package":"example.com/kg","Test":"TestX"}
{"Action":"fail","Package":"example.com/kg"}
`}
	// A run that prints a failed build of the module's own package and exits 2 could not run.
	noBuild := tools.Output{Code: 2, Stdout: `{"ImportPath":"example.com/kg/norace [example.com/kg/norace.test]","Action":"build-fail"}
{"Action":"fail","Package":"example.com/kg/norace","FailedBuild":"example.com/kg/norace [example.com/kg/norace.test]"}
`}
	const fileGap = "1 test file does not build for this host (darwin/arm64), so its tests did not run"
	onePackage := "the code does not build for this host (darwin/arm64), so the tests of 1 package did not run; " + fileGap
	twoPackages := "the code does not build for this host (darwin/arm64), so the tests of 2 packages did not run; " + fileGap
	tests := []struct {
		run1, run2 tools.Output
		outcome    checks.Outcome
		note, gap  string // <seed> stands for the seed
	}{
		{pass, tools.Output{Code: 2, Stderr: "go: broken\n"}, checks.Error, second + " could not run", onePackage},
		{pass, noBuild, checks.Error, second + " could not run", twoPackages},
		// R8, point 7: part 5 of the note has the host gap's number, though the second run could not run.
		{failed, noBuild, checks.Fail,
			"host darwin/arm64, seed <seed>; 1 test failed; 2 packages do not build here; 1 test file does not build here", twoPackages},
	}
	for _, tt := range tests {
		r, seed, calls := runTest(t, "example.com/kg", files, repo.Platform{OS: "darwin", Arch: "arm64"}, true, tt.run1, tt.run2)
		note := strings.ReplaceAll(tt.note, "<seed>", strconv.FormatInt(seed, 10))
		if len(calls) != 2 || r.Outcome != tt.outcome || r.Note != note || r.Gap != tt.gap {
			t.Errorf("runs %+v and %+v: Test = %+v after %d commands; want the note %q and the gap %q",
				tt.run1, tt.run2, r, len(calls), note, tt.gap)
		}
	}
}

// TestTestNoteAndGapsInOrderWithoutARaceDetector: on a platform without a race detector and with a C
// compiler, R6's parts 1 to 6, 8 and 9 and three gaps, each in its order. The first run's stream is
// mixed.jsonl followed by panic.jsonl; the second skips one test.
func TestTestNoteAndGapsInOrderWithoutARaceDetector(t *testing.T) {
	files := map[string]string{
		"main.go":            "package main\n\nfunc main() {}\n",
		"it_test.go":         "//go:build integration\n\npackage main\n",
		"nocgo/c.go":         "package nocgo\n",
		"nocgo/c_test.go":    "//go:build !cgo\n\npackage nocgo\n",
		"lx/l_linux.go":      "package lx\n",
		"fx/f.go":            "package fx\n",
		"fx/f_linux_test.go": "package fx\n",
	}
	skipped := `{"Action":"skip","Package":"example.com/clean/nocgo","Test":"TestS"}
{"Action":"pass","Package":"example.com/clean/nocgo"}
`
	r, seed, _ := runTest(t, "example.com/clean", files, repo.Platform{OS: "plan9", Arch: "amd64"}, true,
		tools.Output{Stdout: stream(t, "mixed", "panic"), Code: 1}, tools.Output{Stdout: skipped})
	note := fmt.Sprintf("host plan9/amd64, seed %d; 1 test failed; 1 package failed; without the race detector: this platform has none; "+
		"1 package tested without the race detector and cgo; 2 packages do not build here; 1 test file does not build here; "+
		"1 test skipped; tests behind tags integration compiled, not run", seed)
	gap := "the race detector cannot run (this platform has none), so the tests ran without it; " +
		"the code does not build for this host (plan9/amd64), so the tests of 2 packages did not run; " +
		"1 test file does not build for this host (plan9/amd64), so its tests did not run"
	reproduce := fmt.Sprintf("Reproduce: env GOTOOLCHAIN=%s CGO_ENABLED=1 go test -shuffle=%d ./ft ./pi", floortest.Toolchain(t), seed)
	if r.Outcome != checks.Fail || r.Note != note || r.Gap != gap || r.Groups[0].Count != 2 || r.Groups[0].Lines[len(r.Groups[0].Lines)-1] != reproduce {
		t.Fatalf("Test = %+v\nwant the note %q\nthe gap %q\nthe last line %q", r, note, gap, reproduce)
	}
}

// TestTestNoteAndGapsInOrderOnMacOSWithoutACompiler: the race detector runs and cgo is off, so R6's
// parts 1 and 4 to 9 and the gaps of the host and of R3, each in its order. The second run fails
// with subtest.jsonl.
func TestTestNoteAndGapsInOrderOnMacOSWithoutACompiler(t *testing.T) {
	files := map[string]string{
		"main.go":            "package main\n\nfunc main() {}\n",
		"it_test.go":         "//go:build integration\n\npackage main\n",
		"norace/n.go":        "package norace\n",
		"norace/n_test.go":   "//go:build !race\n\npackage norace\n",
		"cg/g.go":            "package cg\n",
		"cg/g_test.go":       "//go:build cgo\n\npackage cg\n",
		"lx/l_linux.go":      "package lx\n",
		"fx/f.go":            "package fx\n",
		"fx/f_linux_test.go": "package fx\n",
	}
	skipped := `{"Action":"skip","Package":"example.com/clean","Test":"TestK"}
{"Action":"pass","Package":"example.com/clean"}
`
	darwin := repo.Platform{OS: "darwin", Arch: "arm64"}
	r, seed, calls := runTest(t, "example.com/clean", files, darwin, false,
		tools.Output{Stdout: skipped}, tools.Output{Stdout: stream(t, "subtest"), Code: 1})
	note := fmt.Sprintf("host darwin/arm64, seed %d; 1 test failed; 1 package tested without the race detector and cgo; "+
		"1 package does not build here; 1 test file does not build here; 1 test file needs the race detector or cgo; "+
		"1 test skipped; tests behind tags integration compiled, not run", seed)
	gap := "the code does not build for this host (darwin/arm64), so the tests of 1 package did not run; " +
		"1 test file does not build for this host (darwin/arm64), so its tests did not run; " +
		"1 test file needs the race detector or cgo, which the test run on this host does not have, so its tests did not run"
	reproduce := fmt.Sprintf("Reproduce: env GOTOOLCHAIN=%s CGO_ENABLED=0 go test -shuffle=%d ./st", floortest.Toolchain(t), seed)
	if r.Outcome != checks.Fail || r.Note != note || r.Gap != gap || r.Groups[0].Count != 1 || r.Groups[0].Lines[len(r.Groups[0].Lines)-1] != reproduce {
		t.Fatalf("Test = %+v\nwant the note %q\nthe gap %q\nthe last line %q", r, note, gap, reproduce)
	}
	if len(calls) != 2 || !slices.Contains(calls[0].argv, "-race") || envValue(calls[0].env, "CGO_ENABLED") != "0" ||
		slices.Contains(calls[1].argv, "-race") || calls[1].argv[len(calls[1].argv)-1] != "./norace" {
		t.Errorf("commands = %q", calls)
	}
}
```

The two order tests pin parts 1 to 6, 8 and 9 in order, and part 4 before parts 5 to 9. The last
row of `TestTestGapsForTestFiles` pins part 3 before part 7. Together they order all nine parts of
R6; no single note holds parts 3, 4 and 7 at once, since a run without the race detector and with
cgo on has the full settings already.

In `cmd/floor/proofs_test.go`, change `TestTheHostGapIsNamed` and add `TestTheRaceOrCgoGapIsNamed`:

```go
// TestTheHostGapIsNamed provokes the host gap of 5.1 (9.3): on another system, b's files are all
// for Linux and c does not compile, so the tests of 2 packages do not run, and a's Linux test file
// does not build there.
func TestTheHostGapIsNamed(t *testing.T) {
	h := repo.Host()
	if h.OS == "linux" {
		t.Skip("the fixture builds on Linux, so the host gap cannot be provoked here; plan 4's macOS and Windows jobs run it")
	}
	dir := floortest.Fixture(t, "host-gap")
	want := "the code does not build for this host (" + h.String() + "), so the tests of 2 packages did not run; " +
		"1 test file does not build for this host (" + h.String() + "), so its tests did not run"
	entry := func(out string) bool {
		return slices.ContainsFunc(strings.Split(out, "\n"), func(l string) bool {
			return strings.HasPrefix(l, "  test: ") && strings.HasSuffix(l, want) // the race gap may come first
		})
	}
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check")
	if code != 0 || !strings.Contains(out, "\ntest              gap ") || !entry(out) {
		t.Fatalf("outside CI: code %d, output:\n%s", code, out)
	}
	code, out = runFloor(t, dir, ledger.Embedded(), floortest.Env(t, "CI=true"), "check")
	if code != 2 || !entry(out) {
		t.Fatalf("in CI: code %d, output:\n%s", code, out)
	}
}

// TestTheRaceOrCgoGapIsNamed provokes the gap of R3, point 1 with the C compiler disabled (9.3): on
// every host the test run then has cgo off, so the test file of test-needs-cgo behind
// //go:build cgo runs nowhere here. On Linux and Windows the race gap comes first.
func TestTheRaceOrCgoGapIsNamed(t *testing.T) {
	const want = "1 test file needs the race detector or cgo, which the test run on this host does not have, so its tests did not run"
	entry := func(out string) bool {
		return slices.ContainsFunc(strings.Split(out, "\n"), func(l string) bool {
			return strings.HasPrefix(l, "  test: ") && strings.HasSuffix(l, want)
		})
	}
	dir := floortest.Fixture(t, "test-needs-cgo")
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t, "CC=floor-no-such-cc"), "check")
	if code != 0 || !strings.Contains(out, "\ntest              gap ") || !entry(out) || lastLine(out) != "Result: PASS with gaps (test)" {
		t.Fatalf("outside CI: code %d, output:\n%s", code, out)
	}
	code, out = runFloor(t, dir, ledger.Embedded(), floortest.Env(t, "CC=floor-no-such-cc", "CI=true"), "check")
	if code != 2 || !entry(out) || lastLine(out) != "Result: ERROR (test)" {
		t.Fatalf("in CI: code %d, output:\n%s", code, out)
	}
}
```

`TestTheHostGapIsNamed` skips on Linux with the reason it gives, as in plan 1; nothing runs it here,
and plan 4's macOS and Windows jobs do (plan 1's "Deferred", 9.3).

- [ ] **Step 3: Run the tests to see them fail**

Run: `go test ./internal/checks/ ./cmd/floor/ -run 'TestTest|TestTheRaceOrCgoGapIsNamed'`
Expected: FAIL: the notes lack `test file(s) ...` parts and the gaps lack the texts of R3;
`TestTheRaceOrCgoGapIsNamed` finds no line that ends with its gap.

- [ ] **Step 4: Implement**

In `test`, wherever the host gap may be named (after a stream was read, Q1, and in the gap with no
command, R7), add after it the gap of R3, point 2 when `hp.LeftFiles` is not 0, then the gap of
R3, point 1 when `hp.RaceOrCgoFiles` is not 0, each also when the host gap itself is not named. In
`testNote`, part 6 (`hp.LeftFiles`) and part 7 (`hp.RaceOrCgoFiles`) come after part 5 and before
part 8, in the note of every result that is not `error`, and in the note of the gap with no
command. The texts are those of "Fixed texts".

- [ ] **Step 5: Run the whole suite**

Run: `go test ./...`, then `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./...`, `gofmt -l .` and
`go vet ./...`
Expected: `ok` for every package under both toolchains; `gofmt` and `go vet` clean.
`TestTheHostGapIsNamed` reports SKIP on Linux.

- [ ] **Step 6: Commit**

```
git add internal/checks/gotest.go internal/checks/gotest_test.go cmd/floor/proofs_test.go testdata/fixtures/host-gap testdata/fixtures/test-needs-cgo
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Name test files that do not build for the host or that need the race detector or cgo"
```

## Self-Review

Run against the rulings after the plan was written; each line is true of the plan as it stands.

1. **Coverage.** R1, points 1 and 2: Task 3; points 3 to 12: Task 5 (point 11 by having no
   setting; point 13 is spec text). R2: Task 1. R3: Task 3 (counts) and Task 6 (texts). R4: Tasks
   4 and 5. R5: Task 2. R6: Tasks 4, 5 and 6, the order pinned by Task 6's two order tests and
   the last row of `TestTestGapsForTestFiles`. R7: Task 6, `TestTestBeforeTheRun`, and Task 5,
   `TestTestSecondRunWithoutARaceDetector` for point 3. R8: Tasks 5 and 6, as the section "Ruled by
   the controller" names.
2. **Step scan.** Code bodies appear only in tests, fixtures and the field comments of `HostPlan`;
   every implementation step gives a signature or a rule with its values.
3. **Type consistency.** `HostPlan.Plain`, `LeftFiles`, `RaceOrCgoFiles`, `runTest`,
   `runTestIn`, `testCall`, `stream`, `envValue`, `second` and `firstRun` are spelled the same in
   every task that uses them.
4. **Review Focus.** Five lines, each with a named test in its task.
5. **Proportion.** Code blocks are most of the plan: tests with the rulings' exact texts, fixtures
   and the recording table.
6. **Interface comments.** Every Produces entry has one of at most six lines.
