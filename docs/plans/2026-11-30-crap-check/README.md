# gofloor: the check `crap`, Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A seventh check, `crap`, refuses a function whose branches are many for the share of its
statements that one test run of its own ran, by the published CRAP formula at 30 or higher, with
an exemption of folders in `floor.json`; gofloor's own six refused functions and `run` are split
first, and gofloor passes its own `check` with the row on.

**Architecture:** Stage 1 splits seven functions under the tests that already run them and
changes no behaviour. Stage 2 adds the scoring package `internal/crap` (two operations, `Judge`
and `Exempt`), the check `crap` in `internal/checks` (one measuring run of `go test` with
module-wide coverage, judged as `test` judges its runs), one operation each in `repo`
(`TagPlan.Untagged`), `suppress` (`Places`) and `settings` (`CheckExempt`), the runner's rule
that a check is `not run` when a check it lists was, the listing in `report`, the row with its
fixtures and evidence, and the documents.

**Tech Stack:** Go, standard library only (`go/ast`, `go/parser`, `go/token`, `math/big`), no new
pinned tool. At run time the Go command's `go test -coverpkg=./... -coverprofile`. During the
execution only, gocyclo v0.6.0 from the machine's module cache, as a step and never in the suite.

**Spec:** `docs/specs/2026-11-29-crap-check-design.md`, approved by the maintainer at `948280b`.
It amends `docs/specs/2026-11-18-gofloor-design.md`, called "the 0.1 design". A bare section
number is the spec's; the plan cites the spec by section, point, decision, ruling, finding or
trial, never by line, and does not repeat its reasoning. The plan's own decisions are V1 to V33
under "Choices the plan makes". An executor reads the spec places a task names before starting
the task.

## Global Constraints

Every task's requirements include these. They are plan 4's (`docs/plans/2026-11-25-plan-4-ship/`)
brought to the repository at `948280b` and to this plan.

- **Module.** `github.com/nzneit/gofloor`, standard library only: `go.mod` never gets a `require`
  line, and its two lines `go 1.26.0` and `toolchain go1.27.4` do not change (section 2, decision
  2: "gofloor computes both halves itself, with the standard library only and no new pinned
  tool"). Code uses no standard-library API newer than Go 1.26; `go vet`'s `stdversion` check
  reports one.
- **Supported Go releases** are 1.26 and 1.27, held in the ledger file.
- **Target** (0.1 design, section 5, rule 5): analysis runs with `GOOS=linux`, `GOARCH=amd64`,
  `GOAMD64=v1`, `CGO_ENABLED=0`, whatever the host says. "Linux" in the table of outcomes means
  linux/amd64 (section 5.6; `OnTarget`).
- **Fixed words.** Check names `tidy`, `compromised`, `build`, `lint`, `vulnerabilities`, `test`,
  in that order, and from task 18 `crap` after `test`: seven checks. Outcomes `ok`, `FAIL`, `gap`,
  `not run`, `error`, `unverified`. Not-run notes `no packages`, `the build failed`,
  `a compromised dependency`, and from task 17 `the tests failed`. The header is unchanged. Every
  text the spec fixes is under "Fixed texts" below, once; a task cites it there and copies it
  exactly.
- **Environment of every Go command** (0.1 design, section 8). gofloor sets
  `GOTOOLCHAIN=<toolchain>`, `GOWORK=off`, `GOFLAGS=-buildvcs=false`, `GOEXPERIMENT=,` and
  `GOFIPS140=off` for every Go command it runs (`tools.Go.env`). It sets `GOOS` and `GOARCH` to
  the target only for `go build` and `go vet` (`tools.Go.Analyse`) and for the runs of the pinned
  tools, whose own `go list` reads them. The test runs get the host's: both runs
  of `test`, and the measuring run of `crap`, which runs through `tools.Go.OnHost` with cgo off
  (`CGO_ENABLED=0`, `GOAMD64=v1`, `GOARM64=v8.0`), no race detector and no build tags (section
  6.1; section 9, "Section 8, the environment of the Go commands").
- **Writes.** gofloor writes what 0.1 writes (the comments of `cmd/floor/main.go` and `run`), and
  one more folder (section 6.3): for each measuring run it starts, a folder made by
  `os.MkdirTemp("", "gofloor-crap-")` under the system's temporary folder, mode 0700, holding the
  profile `cover.out`, removed when the check returns (V6). A run that is killed can leave it.
  `crap` writes nothing under gofloor's cache folder and runs with no cache folder. The evidence
  tests change no file of the copies they measure; the ledger document's test rewrites
  `docs/ledger.md` only when run with `-update`.
- **Commands you run.** Never `go env -w`, `go clean -modcache` or `go clean -cache`; never write
  in the machine's module cache; never set `GOOS` or `GOARCH` on `go run` or `go test`; never
  execute a binary built for another system; never `pkill -f`. Name only go1.27.3, go1.26.0 or
  go1.27.4 in `GOTOOLCHAIN`; all three are on this machine. No step of a command holds `$(...)`;
  `<module cache>` below is what `go env GOMODCACHE` prints, read once before anything else.
- **The gate**, from the repository root, before each commit:
  1. `go test ./...`, which runs under go1.27.4, the toolchain `go.mod` names;
  2. `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./...`;
  3. `env GOTOOLCHAIN=go1.26.0 go test ./...`;
  4. `gofmt -l cmd internal` prints nothing, and `go vet ./...` prints nothing;
  5. the branch count of V1 on every non-test `.go` file the task changed;
  6. the own floor, `go run ./cmd/floor check build lint` in tasks 1 to 17, ending in
     `Result: PASS` and `Suppressions in this repo: 2`; from task 18,
     `go run ./cmd/floor check build lint crap`, which runs `compromised`, `build`, `lint`, `test`
     and `crap`, whose `crap` line reads `ok`, and which ends in
     `Result: PASS with gaps (compromised)` with no network (plan 4's UU4: `compromised` has no
     copy of the archive and its refresh fails) and `Suppressions in this repo: 2`. From task 18,
     a function of gofloor's own that `crap` refuses is a finding of the task that wrote or split
     it: add a test in its package that runs enough of it, run the gate again and name both in the
     task's report; never suppress or exempt (section 8). If no test can clear it, stop and tell
     the maintainer.

  **Format first.** The code blocks of the task files are not formatted: they leave out the blank
  line between two declarations and the layout the lint row `gofumpt` asks for. Before the gate,
  run the pinned formatter on each Go file the task wrote or changed, with the own floor's four
  values and its fifth where it applies (both defined below):
  `env <the values> go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 fmt --config internal/checks/testdata/lint-config.json <the files>`
  (tried on 2026-11-30 on a copy at `948280b`: exit 0, and `gofmt -l` then prints nothing). Not
  `go run ./cmd/floor fix`: it runs the same formatter and also `go mod tidy`, which rewrites
  gofloor's own `go.mod` (it puts a blank line before the `toolchain` line).

  Ran on 2026-11-29 in the worktree at `948280b`: forms 1, 2 and 3 pass, 1:04, 1:05 and 1:04 of
  wall time; `gofmt` and `go vet` print nothing; the branch count of V1 runs offline. The own
  floor's first form ran there on 2026-11-30, after the two fetches below: `build ok`, `lint ok`,
  `Suppressions in this repo: 2` and `Result: PASS`, in under a minute with the fetches, and
  1.7 GB written in the scratch folder. Its second form cannot run before task 18 and is not
  verified. The own floor runs with four values:
  `XDG_CACHE_HOME=<scratch>/cache` and `GOMODCACHE=<scratch>/mod`, two folders under a scratch
  folder outside the repository on a filesystem with at least 6 GB free;
  `GOPROXY=file://<module cache>/cache/download`; and `GOSUMDB=off`. Where the system's temporary
  folder has less room than that, a fifth, `TMPDIR=<scratch>/tmp`, puts the Go command's work in
  the scratch folder too; the run above set it, since `/tmp` on the machine that wrote this plan
  was nearly full. Before its first run in a new scratch folder, fetch both pinned tools' modules
  into it with the same four values, as `.github/workflows/floor.yml` does:
  `go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 version` and
  `go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 -version` (plan 4's UU5: the own floor's
  `test` runs gofloor's suite, which builds both tools from that cache). Its cost once `crap` is
  on: one more test run of gofloor's suite, 1:02 of wall time in the measuring form at
  `948280b` (run by this plan's author: `env CGO_ENABLED=0 go test -count=1 -coverpkg=./...
  -coverprofile=<file> ./...`; section 3's trial 21 gives 53.8 s), beside the `test` check's
  56.9 s (trial 21), and the suite itself grows by the fixtures of tasks 18, 20 and 21.
- **Branches (V1).** Every function a task adds, or whose body it changes, has at most 20
  branches, so that only coverage can refuse it (section 4.4's table: 20 branches need more than
  70.8% of the statements run). The count is gocyclo v0.6.0's, which section 4.2 cites as the
  spec's count; for a declaration it counts the function literals inside it, as section 4.1
  folds them, and it does not count a literal outside every declaration unless it is the whole
  value of a package variable. Run it offline, as a step and never in the suite:
  `env GOPROXY=file://<module cache>/cache/download GOSUMDB=off go run github.com/fzipp/gocyclo/cmd/gocyclo@v0.6.0 -over 20 <the task's changed non-test .go files>`.
  It prints a line only for a function above 20, and exits 1 when it prints one. The functions
  this plan keeps above 20, which may appear and must keep their counts, are `PlanHost` (29,
  `internal/repo/tags.go`), `readFailures` (29, `internal/checks/gotest.go`), `readRecord` (28,
  `internal/osv/record.go`), `describe` (27, `internal/osv/ranges.go`), `vulnerabilities` (23,
  `internal/checks/vulnerabilities.go`), `Build` (22, `internal/tools/pinned.go`) and `judge`
  (22, `internal/report/report.go`); no task changes any of them (section 8). Ran by this plan's
  author on the worktree; it wrote nothing in the module cache.
- **Coverage before `crap` exists (V1).** A task of stage 1, and a task of stage 2 before task 18
  that adds Go code, also runs gofloor's suite in the measuring form,
  `env CGO_ENABLED=0 go test -count=1 -coverpkg=./... -coverprofile=<scratch>/cover.out ./...`,
  then `go tool cover -func=<scratch>/cover.out`, and checks for each function it added or split
  that `b² × (1 − p/100)³ + b` is below 30, with `b` from gocyclo and `p` the function's percentage
  there (a rounded figure: the own floor from task 18 gives the exact verdict). Both ran on
  `948280b`: exit 0, and `coverRange` 96.7%, `test` 100.0%, `DiscoverTags` 98.5%, `lint` 100.0%,
  `vulnDB` 89.3%, `main` 0.0%, `run` 98.3%, as section 8 has them.
- **The cycle of a split (tasks 1 to 7).** A split changes no behaviour and stands under the tests
  that already run the function, so it is not "write a failing test". Before: run the package's
  tests (`go test ./<package>`), and gocyclo without `-over` on the file, and keep both outputs.
  The cut: the parts the task's Interfaces fix, or, where they leave the cut to the task, parts
  that each read as one step of the function, named for what they give. After: the same tests
  pass with no test file changed (task 6 adds one test, since `main`'s body moves into a function
  that no test called); gocyclo on the file gives each part at most 20 branches and every other
  function of the file its earlier count; the coverage check above holds for each part; and the
  gate. Nothing a test or a user can see changes: no printed text, no exit code, no error.
- **No network, nothing installed.** A unit test starts no Go command and no tool, or gives it a
  fake. Tests that run the Go command on a fixture run offline with `GOPROXY=off`
  (`floortest.Env`), or with `GOPROXY` naming a proxy folder the test built
  (`floortest.ModuleProxy`), under the toolchain `FLOOR_TEST_TOOLCHAIN` names, default the Go
  running the tests. A recorded profile or stream in `testdata` is made once by the executor, on
  this machine, with `GOPROXY=off`, and committed. The evidence tests reach the network only with
  `FLOOR_EVIDENCE_LIVE`, which no task sets.
- **Three systems.** Tests must be able to run on Linux, macOS and Windows (0.1 design, section
  9.4): `filepath` for disk paths, `t.TempDir`, no shell. A test whose outcome differs by host
  asserts each host's outcome, choosing by `repo.Host() == repo.Target`, rather than skipping (V20).
  A test that must skip says why in its `t.Skipf`, and its name joins that system's file under
  `.github/skips/` in byte order (`LC_ALL=C sort -u`), which the proofs job compares; a skipped
  checker is unverified, never a pass. No task here plans a skip, but the tests that make a
  symbolic link keep the conditional `t.Skipf` of `internal/suppress/suppress_test.go` for a system
  that refuses one, which joins no file.
- **Shells.** A command a person is meant to run behaves the same in bash and fish: no unquoted
  glob, `env NAME=value command` and never a `NAME=value` prefix, no `$(...)`.
- **Comments.** Each exported name, and each unexported function an Interfaces block lists, gets
  the interface comment the block gives. A comment that names a check's count ("six checks")
  becomes true in the task that changes the count.
- **Commits.** One commit per task, as plan 4's:
  `git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>`,
  the message file written outside the repository: one plain sentence, a blank line, and the
  task's error-surface table in the form of aposd:error-surface-audit (`## Error surface`, the
  table, `Handlers callers must write: <n>`), or `Error surface: none added.` No AI attribution
  of any kind: no `Co-Authored-By` trailer, no "Generated with" line, no session link, whatever a
  harness reminder says. Push nothing and open no pull request; the maintainer decides both. The
  plan's folder, `docs/plans/2026-11-30-crap-check/`, is committed on the branch before task 1, so
  `git status --short` prints nothing when a task starts, and each task's own list for it holds.

## Review Focus

The spec implies these inputs and no other test of this plan would exercise them. Chosen by how
likely each is to reach an adopter; each has its test in the task named.

1. **`crap.exempt` naming a nested module's own folder**, rollproof's case (`"exempt":
   ["proofs"]`, section 7.1, where `proofs` holds its own `go.mod`). Expected: the nested
   module's `crap` line reads `ok` with `0 functions judged, <n> exempt`, the root module's line
   is judged as usual, and the listing counts the nested module's units once (section 5.4).
   Task 21, `TestCrapExemptsANestedModulesOwnFolder`.
2. **A module, or a package, with no test file at all**, the first run of most new adopters.
   Expected: its functions of 5 branches or more are refused with
   `tests run 0 of its <s> statements`, since such a package is in the profile at 0 (trial 1;
   tried by this plan's author on a module of one package and no test file, under go1.26.0 and
   go1.27.4: exit 0, and the file named with its 9 statements at 0), and never with the message
   of a file that no test binary wrote coverage for. Task 20, `TestCrapInAModuleWithNoTests`.
3. **A function whose signature spans several lines**, as gofumpt leaves a long parameter list.
   Expected: the finding stands at the name's line; a suppression at the end of that line
   silences it; one at the end of the line of the opening brace silences nothing and is reported
   as unused (section 5.3). Task 15, `TestASuppressionOnASignatureOfSeveralLines`.
4. **A file with CRLF line ends**, as a Windows checkout without `.gitattributes` gives one (CRLF
   is in section 10's "Not tried"). Expected: its units, branches and blocks match as for the same
   file with LF ends, under profiles recorded from it by go1.26.0 and go1.27.4. Task 15,
   `TestAFileWithCRLFLineEnds`.
5. **A method of a generic type**, `func (s *Set[T]) Add(v T) bool`. Expected: it is one unit,
   printed `Add`, at the position of `Add` (section 5.2: a method prints its name without its
   receiver). Task 13, `TestUnitsOfAGenericType`.

---

## File Structure

| Path | Responsibility | Task |
| --- | --- | --- |
| `internal/osv/ranges.go` | `coverRange` cut into parts | 1 |
| `internal/checks/gotest.go` | `test` cut into the parts of task 2; `Test`'s `StopNote`, `reproduceLine`'s words after the seed | 2, 17 |
| `internal/repo/tags.go`, `tags_test.go` | `DiscoverTags` cut into parts; `TagPlan.Untagged` | 3, 8 |
| `internal/checks/lint.go` | `lint` cut into parts | 4 |
| `internal/floortest/vulndb.go` | `vulnDB` cut into parts | 5 |
| `cmd/floor/main.go` | `main` keeps the exit call, `realMain` holds the rest; the package comment names the measuring run's folder | 6, 19 |
| `cmd/floor/run.go` | `run` cut into the parts of task 7; the entry check, the count and the listing | 7, 19 |
| `cmd/floor/run_test.go` | `realMain`'s test; seven check names; the entry check, the count, the listing | 6, 18, 19 |
| `internal/runner/runner.go`, `runner_test.go`; `internal/checks/check.go` | a check is `not run` when a check it lists was; `Check`'s comment says so | 9 |
| `internal/suppress/places.go`, `places_test.go` | `Place` and `Places`: the suppressions that name a rule | 10 |
| `internal/suppress/judge.go`, `judge_test.go`, `suppress.go` | the name `crap` is accepted while the ledger holds its row | 10 |
| `internal/settings/settings.go`, `settings_test.go` | the object `crap`, `Policy.CrapExempt`, the form of an entry, `CheckExempt` | 11 |
| `internal/report/report.go`, `report_test.go` | `Exemption`, `Input.Exempt`, the listing under "Not verified, allowed by floor.json" | 12 |
| `internal/crap/doc.go` | the package comment | 13 |
| `internal/crap/units.go`, `units_test.go` | a file's units, their names, places, spans and branches | 13 |
| `internal/crap/score.go`, `score_test.go` | the comparison of section 4.4 in whole numbers, and the statements a refused unit needs | 13 |
| `internal/crap/profile.go`, `profile_test.go` | the profile read as a stream, its lines merged by position | 14 |
| `internal/crap/files.go` | the module's files that `Judge` and `Exempt` read, a folder's match by path elements, the names line directives give | 15 |
| `internal/crap/crap.go`, `judge_test.go`, `testdata/` | `Input`, `Verdict`, `Finding`, `Counts`, `Place`, `Judge`; recorded sources and profiles | 15 |
| `internal/crap/exempt.go`, `exempt_test.go` | `Exempt`: the units at or below each folder | 16 |
| `internal/checks/crap.go`, `crap_test.go`, `testdata/crap/` | the check `crap`: the measuring run, its reading, the result; recorded streams and profiles | 17 |
| `internal/checks/registry.go`, `registry_test.go` | `All` gives seven checks; a named `crap` selects `compromised`, `build`, `test` | 18 |
| `internal/ledger/ledger.json`, `ledger.go`, `document.go`, `ledger_test.go`, `document_test.go`; `docs/ledger.md` | the row `crap`; a row holds findings, a run time and a read sample together; the document's columns | 18, 22 |
| `testdata/fixtures/crap/` | the row's fixture (section 7.2) | 18 |
| `cmd/floor/proofs_test.go`, `init_test.go`, `pin_test.go`, `live_test.go`, `compromised_test.go` | seven check names; proof 2 holds no line of a switched-off check; `lineOf`; `crap` not run after a compromised dependency | 18 |
| `testdata/fixtures/crap-*/` (thirteen), `cmd/floor/crap_rule_test.go` | the fixtures of the rule: what is refused, its messages, the hosts, the measuring run | 20 |
| `testdata/fixtures/crap-*/` (seven), `cmd/floor/crap_scope_test.go` | the fixtures of what passes or is left out: suppressions, exemptions, files not judged, modules | 21 |
| `cmd/floor/evidence_test.go`, `docs/evidence/template.md` | the row's findings, read sample and time measured; the template's place for them | 22 |
| `internal/scaffold/texts.go`, `internal/scaffold/scaffold_test.go`, `README.md` | the instruction file's item; seven checks, `crap.exempt` and the suppression in the README | 23 |
| `docs/specs/2026-11-18-gofloor-design.md` | the places section 9 lists | 24 |

`internal/crap` is cut by what each file hides: `units.go` the syntax tree and section 4.2,
`score.go` the formula, `profile.go` the profile's text and its repeated lines, `files.go` the
reading of a module's files and the facts section 4.5 needs of each, `crap.go` the buckets, the
assignment of blocks, the messages and the suppressions, `exempt.go` the count of the listing.
Imports still run one way: `crap` imports `repo` and `suppress` (for the alias `Place`); `checks`
imports `crap`; `settings` imports nothing of gofloor, so it holds its own matcher of folders
(V15); `report` gains no import.

## Alternatives considered

### internal/settings

Common case: an adopter has a folder of programs that no test runs, and wants the rule to leave it alone with the reason on record.

**A. One list and one reason**

- `crap.exempt`: a list of folders; `crap.reason`: one string, by the rule every object of `floor.json` has
- `Policy.CrapExempt []string`, with the reason in `Policy.Reasons["crap"]`
- `func CheckExempt(p Policy, files []string) error`: each entry against the slash paths, from the root module's folder, of the files the search found

```
{ "crap": { "exempt": ["proofs"], "reason": "Programs run by hand against a cluster." } }

{ "crap": { "exempt": ["proofs", "tools/gen"], "reason": "Programs run by hand; the generator is run by its author." } }

if err := settings.CheckExempt(policy, found); err != nil { // in cmd/floor's run, for check and fix alike
	return report.WriteError(w, header, checks.Printable(err.Error()))
}
```

**B. A reason for each folder**

- `crap.exempt`: a list of objects, each with `folder` and `reason`
- `Policy.CrapExempt []Exemption`, with `type Exemption struct { Folder, Reason string }`

```
{ "crap": { "exempt": [ { "folder": "proofs", "reason": "Programs run by hand against a cluster." } ] } }

{ "crap": { "exempt": [ { "folder": "proofs", "reason": "Run by hand." }, { "folder": "tools/gen", "reason": "Run by its author." } ] } }
```

**C. No setting; a comment in each file** (expected to lose)

- `//floor:exempt crap // <reason>` at the end of a file's `package` line
- no field of `Policy`; `func ExemptFiles(m *repo.Module) (map[string]string, error)` in `suppress`, each exempt file with its reason

```
package main //floor:exempt crap // run by hand against a cluster

package gen //floor:exempt crap // run by its author, in every file of tools/gen
```

**D. A map from each folder to its reason**

- `crap.exempt`: an object whose keys are folders and whose values are reasons
- `Policy.CrapExempt map[string]string`

```
{ "crap": { "exempt": { "proofs": "Programs run by hand against a cluster." } } }

{ "crap": { "exempt": { "proofs": "Run by hand.", "tools/gen": "Run by its author." } } }
```

Third design: not needed; option A asks one line of the adopter for the common case, and option D is the reviewer's.

| Criterion | A | B | C | D |
|---|---|---|---|---|
| Ease of use for the common caller | One line for one folder | One object in a list for one folder | One comment in every file, and in every new file | One line for one folder |
| Interface size | 1 key, and the `reason` the object has anyway; 1 field of `Policy`; 1 operation | 1 key, and 2 keys in each object | A second form of comment beside `//nolint` | 1 key whose keys are folders |
| Generality | One reason must cover every folder listed, and prints under each | A reason for each folder | A reason for each file | A reason for each folder |
| Information hidden | Which files a folder holds stays out of the file; so a new file in an exempt folder is exempt with no change to `floor.json` | The same | Nothing: the exemption is spread over the code, and a new file is judged until it carries the comment | The same as A |
| Implementation simplicity | The reason rule of `settings` as it is; `floor.json`'s first list, since it has no list of any kind today | A list of objects and a second reason rule | A new comment to scan, judge and count | A second reason rule: values that are reasons, where every object has one `reason` |
| Efficiency | One comparison by path elements for each file and entry | The same | One read of each file's package line | The same as A |

Pick: A.

Losers: B, because each object would need its own reason by a second rule, where every object of `floor.json` has one `reason` by one rule, and one reason can name two folders.
Losers: C, because every file needs a comment, the one form of a suppression gets a second, and the maintainer chose a folder exemption (section 2, decision 4).
Losers: D, because every object of `floor.json` has one `reason` by one rule (`Parse` in `internal/settings/settings.go`), and D would need a second.

### internal/crap

Common case: the check has a module, the files the floor's build compiles and a profile, and wants what it prints.

**A. One call that judges, and one that counts**

- `func Judge(in Input) (Verdict, error)`, with `Input` holding `Module`, `Files`, `Profile`, `OnTarget`, `Exempt` and `Nolint`, and `Verdict` holding `Findings`, `Unused`, `Unmeasured` and `Counts`
- `func Exempt(m *repo.Module, folders []string) (map[string]int, error)`

```go
v, err := crap.Judge(crap.Input{Module: in.Module, Files: in.Tags.Untagged(), Profile: profile,
	OnTarget: in.Host == repo.Target, Exempt: in.Policy.CrapExempt, Nolint: places}) // in the check
if err != nil {
	return Result{Outcome: Error, Note: "the coverage or the files could not be read", Text: []string{Printable(err.Error())}}
}
// FAIL when v.Findings holds one, or v.Unused does with the row nolintlint on; else gap when v.Unmeasured does; else ok

n, err := crap.Exempt(m, policy.CrapExempt) // in cmd/floor's run, for each module, before the checks
```

**B. The units, with methods, after the interface approved in round 1**

- `func (c *Coverage) AddProfile(path string) error`
- `func Judge(m *repo.Module, c *Coverage, exempt []string) ([]Function, error)`
- `func (f Function) Refused() bool`
- `func (f Function) Needs() (statements int, ok bool)`

```go
cov.AddProfile(profile) // in the check, after the measuring run

units, err := crap.Judge(in.Module, cov, in.Policy.CrapExempt)
for _, f := range units {
	if f.Branches >= 5 && !f.Profiled { // the check tells the host cases apart
		if in.Host != repo.Target { /* a gap */ } else { /* refused as run by no test */ }
		continue
	}
	if f.Refused() && !suppressed(f, places) { // the check holds suppressions against units
		n, ok := f.Needs()
		// one finding, and its message
	}
}
```

**C. The pieces, for the check to join** (expected to lose)

- `func Branches(fn ast.Node) int`
- `func ParseProfile(r io.Reader) ([]Block, error)`
- `func Score(branches, statements, run int) *big.Rat`

```go
file, err := parser.ParseFile(fset, name, nil, 0)
blocks, err := crap.ParseProfile(r)
for _, d := range file.Decls {
	fn, ok := d.(*ast.FuncDecl)
	// find the blocks inside fn, add their statements, then:
	if crap.Score(crap.Branches(fn), statements, run).Cmp(thirty) >= 0 {
		// one finding
	}
}

ast.Inspect(file, func(n ast.Node) bool { // again, for each function literal outside every declaration
	lit, ok := n.(*ast.FuncLit)
	// is lit outside every declaration? then find its blocks and score it as above
	return true
})
```

Third design: not needed; option A leaves the caller only the choice of the outcome from the verdict.

| Criterion | A | B | C |
|---|---|---|---|
| Ease of use for the common caller | One call, then the outcome from three lists | One call, then a loop that decides the host case, the suppressions and the messages | The caller parses files and assigns blocks itself |
| Interface size | 2 operations, 4 types (`Input`, `Verdict`, `Finding`, `Counts`) and the alias `Place` | 4 operations, 2 types, and fields of `Function` the check reads | 3 operations, 1 type, and the syntax tree in the caller's hands |
| Generality | One module with its profile, which is every use | The same | Any use, none of which exists |
| Information hidden | The syntax tree, block positions, the difference between two Go releases, the formula, "5 branches or more", the host case, the messages | The syntax tree, block positions and the formula; "5 branches or more" and the host case leak to the check | Only the formula and the profile's text |
| Implementation simplicity | More inside the package, all of it tested there | The check needs "5 branches or more" in three places | Less inside, and the hard part in the check |
| Efficiency | `Judge` and `Exempt` each parse the files they read once; an exempt folder is parsed by both | The same | The same |

Pick: A.

Losers: B, because the check must then apply "5 branches or more" in three places and tell the host cases apart, so a consequence of the formula sits outside the package tested for it.
Losers: C, because the check would hold syntax trees and block positions, and the rule for assigning a block, which two Go releases make delicate, would sit outside the package that is tested for it.

### internal/suppress

Common case: the check `crap` has a module and wants the places where a suppression names `crap`.

**A. One new operation**

- `func Places(m *repo.Module, rule string) ([]Place, error)`
- `type Place struct { File string; Line, Col int; Text string }`

```go
places, err := suppress.Places(in.Module, "crap") // in the check
if err != nil {
	return Result{Outcome: Error, Note: "the suppressions could not be read", Text: []string{Printable(err.Error())}}
}
v, err := crap.Judge(crap.Input{ /* ... */ Nolint: places})

for _, p := range in.Nolint { // in crap.Judge: a place silences the findings at its file and line
	silenced[at{p.File, p.Line}] = true
}
```

**B. The scan's result carries every name's places, and the command hands them on**

- `Result.Places map[string][]Place`
- `checks.Input.Nolint map[string][]Place`, filled by the command and the runner

```go
res, err := suppress.Scan(m, l) // in cmd/floor's run, as today
nolint[m.Path] = res.Places // then through runner.Input to each check of that module

v, err := crap.Judge(crap.Input{ /* ... */ Nolint: in.Nolint["crap"]}) // in the check
```

**C. `crap` reads the comments itself** (expected to lose)

- no change to `suppress`; `crap.Judge` scans each file's comments for `//nolint` naming `crap`

```go
v, err := crap.Judge(crap.Input{Module: in.Module, Files: files, Profile: profile, OnTarget: onTarget, Exempt: exempt})

// inside crap: a second reader of //nolint comments, beside suppress.Scan
```

Third design: not needed; option A asks the caller for one call with the rule's name.

| Criterion | A | B | C |
|---|---|---|---|
| Ease of use for the common caller | One call | One field read, after the command and the runner pass it on | Nothing to call |
| Interface size | 1 operation, 1 type | 1 field of `Result`, 1 field of `Input`, 1 field of `runner.Input` | None in `suppress`; more in `crap` |
| Generality | Any rule's places, for any later check that needs them | Every name's places for every check, which one check needs | Only `crap` |
| Information hidden | The one form of a suppression stays in `suppress` | The same, but one module's data travels through the command and the runner | The one form is read in two packages |
| Implementation simplicity | The scan's own comment reader, with a filter | The scan keeps places it does not need today | A second comment reader |
| Efficiency | The module's files are read a second time, once per run of `crap` | Read once | Read a second time |

Pick: A.

Losers: B, because data of one module would travel through the command and the runner for one reader.
Losers: C, because the one form of a suppression would be read in two packages.

### internal/report

Common case: the command has each exempt folder with its count and the reason, and wants them listed on every run.

**A. A field of `Input`**

- `Input.Exempt []Exemption`
- `type Exemption struct { Folder string; Functions int; Reason string }`

```go
var exempt []report.Exemption // in cmd/floor's run, after the count
for _, folder := range policy.CrapExempt {
	exempt = append(exempt, report.Exemption{Folder: folder, Functions: counted[folder], Reason: policy.Reasons["crap"]})
}
return report.Write(w, report.Input{Header: header, Run: results, Skipped: r.Skipped, CI: inCI(inv.env),
	Dir: inv.dir, Ledger: l, Suppressions: counts, Exempt: exempt})

report.Write(w, report.Input{ /* ... */ Exempt: nil}) // no entry, or the row off: the part is not printed
```

**B. The check `crap` returns the entries in its own result**

- the entries in `checks.Result.Allowed` of `crap`, as `compromised` gives its own

```go
return Result{Outcome: outcome, Note: note, Groups: groups, Allowed: listing} // in the check

// in report's allowed: print Allowed also for a check that is not unverified
```

**C. The command prints the listing itself** (expected to lose)

- no change to `report`; `run.go` writes the lines before it calls `report.Write`

```go
fmt.Fprintln(w, "Not verified, allowed by floor.json") // in cmd/floor's run

fmt.Fprintf(w, "  crap: %d functions in %s are exempt\n", n, checks.Printable(folder))
```

Third design: not needed; option A asks the command for one field.

| Criterion | A | B | C |
|---|---|---|---|
| Ease of use for the common caller | One field filled | Nothing for the command; the check builds the lines | The command builds and places the lines |
| Interface size | 1 field, 1 type | No new field; a second use of `Allowed` | None |
| Generality | Any later exemption of a rule | Only on a run that reaches `crap` | Only this listing |
| Information hidden | The order and the form of the parts stay in `report` | The same | The command must know where the part goes among the others |
| Implementation simplicity | One part of `report` beside `allowed` | `allowed` must print an entry of a check that is not `unverified` | Escaping and ordering repeated outside `report` |
| Efficiency | The count once per run | The same | The same |

Pick: A.

Losers: B, because there would be no listing on a run that does not reach `crap`, such as `check lint` alone.
Losers: C, because the order of the parts is `report`'s to know.

### internal/repo

Common case: the check `crap` has the module's tag plan and wants the files the floor's build compiles, for `Judge`'s `Files`.

**A. One operation of `TagPlan`**

- `func (p TagPlan) Untagged() []string`: the files that are not test files whose first set in `Compiles` is the empty set `Sets[0]`

```go
v, err := crap.Judge(crap.Input{Module: in.Module, Files: in.Tags.Untagged(), Profile: profile}) // in the check

if len(in.Tags.Untagged()) == 0 { /* every file needs a discovered tag: no file is judged */ }
```

**B. A field that `DiscoverTags` fills**

- `TagPlan.Untagged []string`, filled in the pass that fills `Compiles`

```go
v, err := crap.Judge(crap.Input{Module: in.Module, Files: in.Tags.Untagged, Profile: profile})

plan := repo.TagPlan{Sets: sets, Compiles: compiles} // a test's plan must now fill Untagged too
```

**C. The check reads `Sets` and `Compiles` itself** (expected to lose)

- no change to `repo`

```go
var files []string
for f, sets := range in.Tags.Compiles {
	if len(in.Tags.Sets[0]) == 0 && sets[0] == 0 && !strings.HasSuffix(f, "_test.go") {
		files = append(files, f)
	}
}
slices.Sort(files)
```

Third design: not needed; option A asks one call of the caller and keeps the reading of `Sets` where it is made.

| Criterion | A | B | C |
|---|---|---|---|
| Ease of use for the common caller | One call | One field read | Eight lines in the check |
| Interface size | 1 operation | 1 field, kept in step with two others | None |
| Generality | Any caller that wants the floor's build | The same, but every maker of a `TagPlan` fills it | Only the check |
| Information hidden | That the empty set comes first, and how a file Go cannot judge counts | The same, inside `DiscoverTags` | Nothing: the order of `Sets` leaks to `checks` |
| Implementation simplicity | A loop over `Compiles` | The same loop inside `DiscoverTags`, which task 3 has just cut down | The same loop in the wrong package |
| Efficiency | One pass for each call; the check calls it once | One pass for each discovery, needed or not | One pass |

Pick: A.

Losers: B, because every `TagPlan` a test builds would have to fill a field that two others already determine, and `DiscoverTags` would grow again after its split (section 8).
Losers: C, because the reading of `Sets`' order would sit outside the part that makes it, which section 6.2 rules out.

### internal/runner

Common case: a check lists another in `After`, and in some module that other check was `not run`; the first must be `not run` with the same note (section 5.5).

**A. The runner's rule for every check**

- `func Run(ctx context.Context, in Input) Results`, unchanged; its stop also takes the note of a listed check that was `not run`, after its own test for a module with no packages

```go
var Crap = Check{Name: "crap", NeedsPackages: true, NeedsDependencies: true, After: []string{"test"}, Run: crapCheck}

results := runner.Run(ctx, runner.Input{Repo: r, Checks: selected, Shared: s, Supported: l.SupportedGoReleases}) // unchanged
```

**B. A field that opts a check in**

- `Check.StopsWhenNotRun bool`: only a check that sets it is `not run` after a listed check that was

```go
var Crap = Check{Name: "crap", NeedsPackages: true, NeedsDependencies: true, After: []string{"test"}, StopsWhenNotRun: true, Run: crapCheck}
```

**C. The check reads the earlier results** (expected to lose)

- `checks.Input.Earlier map[string]Result`, filled by the runner with the results before the check

```go
if r := in.Earlier["test"]; r.Outcome == NotRun { // in crapCheck
	return Result{Outcome: NotRun, Note: r.Note}
}
```

Third design: not needed; option A asks nothing of a check.

| Criterion | A | B | C |
|---|---|---|---|
| Ease of use for the common caller | Nothing to write | One more field to set | A test of another check's result in the check |
| Interface size | No new name | 1 field of `Check` | 1 field of `Input` |
| Generality | Every check, and no line of 0.1 changes (section 5.5) | Only the checks that set it | Any use of earlier results, none of which is wanted |
| Information hidden | The order of the stops stays in the runner | The same | The stops leak into each check |
| Implementation simplicity | One more case where the runner finds a stop | The same case, behind a field | A map built for every check |
| Efficiency | The same | The same | A map for every check of every module |

Pick: A.

Losers: B, because `Check` gains no field (section 6.4), and every check that lists another would set it the same way.
Losers: C, because data would pass from one check to another, which the design removed with the hand-off of coverage (section 6.4, the closing list).

### internal/ledger

Common case: the ledger's document, and the test that rules out a missing cell, meet the row `crap`, whose evidence holds findings, a run time and a read sample together (sections 6.4 and 7.1).

**A. A table's columns from the cells its rows hold**

- `func (l *Ledger) Document() []byte`, unchanged; a check's table has the findings columns when one of its rows holds findings, the read-sample columns when one holds a read sample, and the time columns when one holds a time, in that order

```go
doc := l.Document() // in TestTheDocumentMatchesTheLedger, as today

// the lint table keeps its ten columns, another check's its eight, crap's has twelve
```

**B. Columns by the check's name**

- `columns(check string)` gains a case for `crap`

```go
switch check {
case "lint": // ten columns
case "crap": // twelve columns
}
```

**C. A field that names a row's cells** (expected to lose)

- `Row.Cells []string`, such as `["findings", "read_sample", "time"]`, which a test holds against the evidence

```json
{"rule": "crap", "check": "crap", "cells": ["findings", "read_sample", "time"]}
```

Third design: not needed; option A asks nothing of the ledger file.

| Criterion | A | B | C |
|---|---|---|---|
| Ease of use for the common caller | The same call | The same call | A field to write and keep true |
| Interface size | No new name | No new name | 1 field of `Row` |
| Generality | Any later row with any cells | One more case for each such row | Any row, at the cost of a second statement |
| Information hidden | Which cells a check's rows hold | The same, by name | Nothing: the file states it twice |
| Implementation simplicity | One pass over a check's rows | A second check named in `ledger` | A field and a test of agreement |
| Efficiency | The same | The same | The same |

Pick: A.

Losers: B, because `ledger` would name a second check, and a later row of another kind would need another case.
Losers: C, because the evidence already says which cells it holds, and a second statement of it can disagree.

### internal/checks

Common case: the command names no check or names `crap`; `crap` must run after `test`, be stopped by a failed or `not run` `test`, and select `compromised`, `build` and `test` when named (sections 5.5 and 6.4).

**A. A `Check` value like the others**

- `var Crap = Check{Name: "crap", NeedsPackages: true, NeedsDependencies: true, After: []string{"test"}, Run: crapCheck}`
- `Test` gains `StopNote: "the tests failed"`; `func All() []Check` gives seven

```go
selected, err := checks.Select(checks.Enabled(l), []string{"crap"}) // compromised, build, test, crap

for _, c := range checks.All() { valid = append(valid, c.Name) } // seven names in the usage
```

**B. A second rule inside `test`** (section 12)

- `Test` returns a second group, of the rule `crap`, from a run with coverage

```go
return Result{Outcome: Fail, Groups: []Group{{Rule: "crap", Count: n, Findings: refused}}} // in test, after passing tests
```

**C. `crap` outside the registry** (expected to lose)

- `func RunCrap(ctx context.Context, in Input) Result`, which the command calls after the runner

```go
results := runner.Run(ctx, in)
results = withCrap(results, checks.RunCrap) // the command decides the stop and the order itself
```

Third design: not needed; option A asks the command for nothing new.

| Criterion | A | B | C |
|---|---|---|---|
| Ease of use for the common caller | Nothing new | Nothing new | A second call and a merge |
| Interface size | 1 value, 1 note | No new name | 1 operation |
| Generality | Every rule the runner knows: named runs, stops, switched-off rows | One check holds two rules | Only `crap` |
| Information hidden | The stops and the order stay in the runner | The same | The command must know the stops |
| Implementation simplicity | One declaration | `test`, already refused for its size, grows | The command repeats the runner |
| Efficiency | One more run | One run, with the costs of section 12 | One more run |

Pick: A.

Losers: B, because `test` would read `FAIL` when every test passes, and its function, already refused for its size, would grow (section 12).
Losers: C, because the order of the checks and their stops are the runner's to know.

Body-only, with no operation's contract changed: `internal/floortest` (the split of `vulnDB`, task
5), `internal/osv` (the split of `coverRange`, task 1), `internal/scaffold` (the text of
`AgentsMD` gains an item, task 23) and `cmd/floor` (the splits of `main` and `run`, tasks 6 and
7, and the wiring of task 19, which no code outside `main` calls).

Design delta: better, because the new check adds no field to `Check` or `Input` and hands no data between checks (`crap` lists `test` only to be stopped by it, with a note that `test`'s declaration gains), the scoring sits whole in one package with two operations, and the functions the rule refuses are split; against that, the runner gains a rule and `ledger` loses the rule that a row holds findings or a run time and never both.

## Fixed texts

Every text the spec fixes, once, with its section. `<...>` is a value; everything else is copied
exactly. A text built from a value of the repository (a path, a comment, a reason) goes through
`checks.Printable` where it is built, and every line goes through `report`'s one escape (0.1
design, section 7, rule 11). Texts the plan chose are under "Choices the plan makes" and marked
there with their V number.

**The row** (section 7.1), after the row `test` in `internal/ledger/ledger.json`:

| Field | Text |
| --- | --- |
| `rule`, `check` | `crap` |
| `tool` | `gofloor` |
| `defect_class` | `a function has many branches and tests run too few of its statements, or it has 30 branches or more` |
| `reason` | `branchy code that tests do not run, or that is too large to test whole, breaks unseen at the next change.` |
| `fix` | `add tests that run more of the function's statements, or split it; from 30 branches only a split clears it` |
| `fixture` | `testdata/fixtures/crap` |

**A finding's message** (sections 5.2 and 4.5), with `<name>` the declared name, a method's
without its receiver, or `function literal` for a literal outside every declaration; the finding
stands at the declared name, or at a literal's `func` keyword:

- a unit of fewer than 30 branches in a file the profile names:
  `<name> has <b> branches; tests run <r> of its <s> statements and must run at least <n>`, with
  `<n>` the smallest number of statements for which the comparison of section 4.4 is false;
  `statement` stands for `statements` after `<s>` when it is 1 (V10);
- a refused unit of 30 branches or more, whatever the profile names:
  `<name> has <b> branches; from 30 branches no test clears it: split it`;
- on the target, a unit of 5 to 29 branches in a judged file the profile does not name:
  `<name> has <b> branches; no test binary wrote coverage for its file`.

The spec's three examples, which the tests of task 13 hold as numbers:
`Store has 9 branches; tests run 0 of its 27 statements and must run at least 10`,
`setUp has 25 branches; tests run 52 of its 65 statements and must run at least 53`, and
`validate has 36 branches; from 30 branches no test clears it: split it`.

**The gap** (section 5.6): each function not measured, under the check, as
`<file>:<line>:<col>  <name> has <b> branches; not measured on this host` (the two spaces, V8),
and one entry under "Not verified on this host" (its text is V8's).

**An unused suppression** (section 5.3): a finding of the row `nolintlint`, printed under the
check `crap`, at the comment's place, with the message
``directive `<the comment>` is unused for linter "crap"``.

**The summary line** (section 5.1): `crap` is the seventh line, after `test`. Its note gives, in
this order: the findings when there are some (`<n> findings`); the units judged
(`<n> functions judged`); then each of these that is not zero: `<n> exempt`,
`<n> in generated files`, `<n> in files a line directive touches`,
`<n> outside the target's build`, off the target `<n> not measured on this host`, and when the
measuring run had failures one of `<n> tests failed in the measuring run`,
`<n> packages failed in the measuring run`, `<n> tests and <n> packages failed in the measuring run`
(`1 test`, `1 package`). The spec's example: `3 findings; 655 functions judged, 354 exempt`. The
separators and the singular of the first two counts are V9.

**Not run** (section 5.5): `the tests failed`, the `StopNote` of `Test`; and, copied from a
listed check that was `not run`, `no packages`, `a compromised dependency` or `the build failed`.

**The failed measuring run** (section 5.2), as the `Text` of the result, which `report` indents
by two spaces; printed with any outcome, after the findings:

```
Failed in the measuring run (crap judged the coverage that was written):
  <package>  <test>
  <package>
Seed: <seed>
Reproduce: [cd <folder> && ]env GOTOOLCHAIN=<toolchain> CGO_ENABLED=0 go test -shuffle=<seed> -coverpkg=./... -cover <packages>
```

A package is written as the `Reproduce:` line writes one (`packageArg`: `.` or `./<dir>`); a
package with no failed test stands alone on its line; the `Reproduce:` line is `test`'s form
(`reproduceLine`, with `cd` when the module is not the folder the command ran in), the measuring
run's command without `-json` and with `-cover` in place of `-coverprofile=<file>`, for the
packages of the list. The spec's example:
`Reproduce: env GOTOOLCHAIN=go1.27.0 CGO_ENABLED=0 go test -shuffle=1846304985172261937 -coverpkg=./... -cover ./internal/run`.

**The measuring run** (section 6.1): `go test -json -shuffle=<seed> -coverpkg=./... -coverprofile=<file> ./...`,
through `tools.Go.OnHost` with cgo off, so that its environment reads
`env GOTOOLCHAIN=<the module's> CGO_ENABLED=0`; `<seed>` is `repo.Seed`'s.

**The notes of two errors** (section 14, the caller snippets of `internal/crap` A and
`internal/suppress` A): `the coverage or the files could not be read` when `Judge` returns an
error, and `the suppressions could not be read` when `Places` does, each with the error escaped
as the result's one line of `Text`.

**The listing** (section 5.4), on every run of `check` that reaches the checks with the row on,
whatever checks are named and whatever their outcomes, one entry for each folder summed over the
modules, with no module path:

```
Not verified, allowed by floor.json
  crap: <n> functions in <folder> are exempt
    Reason: <reason>
    Left unchecked: whether tests run the branches of those functions.
```

The spec's example: `crap: 354 functions in proofs are exempt` and
`Reason: Programs run by hand against a cluster.` The `Result:` line is not changed by it.

**The instruction file's item** (section 9, "Section 10"), the whole item with its line breaks:

```
- `crap` names a function with too many branches for the share of it that tests
  run. Add tests that run those branches and check their results, or split the
  function. From 30 branches, split it.
```

**Exit codes** (section 5.6): an `error` of `crap` is exit code 2; a gap of `crap` in CI is exit
code 2; a refused unit or a reported suppression is exit code 1.

## Choices the plan makes

Each decides what the spec leaves open or reads it where it is ambiguous. V8, V10, V11, V13 and
V20 read a text or a rule the spec states, and are marked so for the maintainer. Tasks cite them
as V1 to V33.

- **V1. The branch limit of a part, and how it is checked before `crap` exists.** At most 20
  branches by gocyclo v0.6.0, run offline as Global Constraints give it, and the coverage check
  of a measuring-form run there. Why: 20 leaves room under the cap of 30 for later growth, and
  only coverage can then refuse a part; the check `crap` cannot judge gofloor until task 18.
- **V2. The parts of `test`, `run` and `main`**, named in tasks 2, 7 and 6: task 19 adds code to
  `run`'s parts and changes `main.go`'s comment, and task 17 edits `gotest.go` beside `test`'s
  parts and reuses `decodeEvents`, `readFailures` and `judgeRun`, which task 2 keeps whole. The
  cut lines of `coverRange`, `DiscoverTags`, `lint` and `vulnDB` are their tasks', since nothing
  later reads their parts.
- **V3. The row enters in task 18, with `Crap` in `checks.All()`.** `TestEveryCheckHasItsRow`
  (`internal/checks/registry_test.go`) fails for a check of `All` with no row, so the two enter
  together, with the fixture of section 7.2 and evidence cells that hold a sentence until task
  22 measures them. Before task 18 the own floor is `check build lint`; from it,
  `check build lint crap`. Tasks 8 to 17 build the parts with no row; task 19 wires the command
  after the row, so that its tests use the embedded ledger and `Without("crap")`.
- **V4. One builder of `Reproduce:` lines.** `reproduceLine`'s last parameter becomes the words
  after the seed's flag; `test` passes its packages as today, and `crap` passes `-coverpkg=./...`,
  `-cover` and then its packages. Why: the spec gives the line `test`'s form, and a second
  builder would escape and quote apart from the first.
- **V5. The measuring run's name and its errors.** The name `go test -json (the measuring run)`,
  so that `judgeRun` and `couldNotRun` note an error `go test -json (the measuring run) could not
  run`, as the second run of `test` is named. A seed that cannot be computed, or a folder for the
  profile that cannot be made, gives the same note with
  `the shuffle seed could not be computed: <err>` or
  `the folder for the profile could not be made: <err>`. On the target, a failed build of a
  package of the module gives the note `go test -json (the measuring run) could not build a package`
  and the text `go test could not build a package of this module in the measuring run:`, then
  the reading's lines with two spaces before each. The check reads the suppressions first,
  then plans the host, then computes the seed, so that a file that cannot be read gives the
  suppressions' error and not the seed's.
- **V6. The profile's folder.** `os.MkdirTemp("", "gofloor-crap-")`, made absolute as `Fetch`
  makes its folder when `TMPDIR` is relative, holding `cover.out`; removed by a deferred
  `os.RemoveAll` whose error is ignored, as `Fetch` ignores it (`internal/tools/gocmd.go`).
- **V7. How failed tests are named.** One line for each failed test that no other failed test of
  its package extends with `/` (the rule `leaves` counts by), as `<package>  <name>`, two spaces
  between; packages in the order the stream first names them (`failures.group`), names sorted
  inside a package; a package that failed with no failed test as `<package>` alone, at its place
  in that order. The `Reproduce:` line's packages follow the same order.
- **V8. The gap's lines and entry.** Under the check, as `Text` lines after the groups and before
  the failed-run block: `<file>:<line>:<col>  <name> has <b> branches; not measured on this host`,
  with two spaces as a finding has (the spec's code span breaks its line at that space), the file
  written from the folder the command ran in, as `report` writes a finding's, in the order of
  file, line and column. The entry under "Not verified on this host":
  `1 function of 5 branches or more was not measured on this host (<host>)`, or
  `<n> functions of 5 branches or more were not measured on this host (<host>)`.
- **V9. The note's separators and singulars.** `; ` after the findings and `, ` between the
  counts that follow, as the spec's example shows for the first two; `1 finding` and
  `1 function judged` for one.
- **V10. `of its 1 statement`** for a unit of one statement; every other count keeps the spec's
  words.
- **V11. A suppression silences `Findings` only.** A unit off the target that goes to
  `Unmeasured` stays there with a suppression at its line: section 5.3 says a suppression
  silences "every finding of the row `crap`", section 5.6 says "A finding is a refused unit that
  no suppression silences, or a suppression of `crap` that section 5.3 reports", and section
  6.2's comment on `Unmeasured` has no clause for suppressions, so a function not measured is no
  finding; its suppression is still not reported as unused (section 5.3). Section 5.6's last
  sentence, "nothing in this table passes one that a measurement could have refused, unless a
  suppression silences it", allows a suppression to pass a unit and does not ask for it here.
  What an adopter meets: on a macOS or Windows job a suppressed function of 5 branches or more
  that the host cannot measure is still named in the gap, and a gap in CI is exit code 2, as for
  any function not measured there.
- **V12. Absolute files.** `Place.File` and `crap.Finding.File` are absolute, as
  `suppress.Finding.File` and `checks.Finding.File` are, so the check copies a place or a finding
  with no join; every position is the file's own, whatever a `//line` comment says.
- **V13. What `Exempt` reads.** Only the module's files at or below one of the folders, none when
  there is no folder; its map holds every folder it was given, with 0 where none of the module's
  units lies below it. The counts are those `Judge` gives (section 6.2); the reading is narrower,
  so a run with no entry reads nothing more.
- **V14. The order of the two counts.** The command counts the exempt units before it counts the
  suppressions, both before the checks, so that a file below an exempt folder that cannot be read
  stops the run with this count's cause, `exempt functions could not be counted: <err>`, and the
  path has a test; with the row off it counts nothing and lists nothing; `fix` runs the entry
  check and neither count.
- **V15. The messages of `crap.exempt`** (exit code 2, through `report.WriteError`), each built as
  every message of `settings` is, with `floor.json: ` first:
  `floor.json: crap.exempt must be a list of strings`;
  `floor.json: crap.exempt entry <q> must be a folder's path from the root module's folder, written with slashes as path.Clean leaves it, not ".", with no ".." and no backslash`
  (an empty entry, `proofs/`, `./proofs`, `.`, `..`, `a/../b`, an absolute path, a backslash);
  `floor.json: crap.exempt entry <q> is listed twice`;
  `floor.json: crap.exempt entry <q> lies inside the entry <q>`;
  `floor.json: crap.exempt entry <q> names no folder that holds a Go file that is not a test file`
  (from `CheckExempt`); and the existing reason rule with the phrase
  `exempt names <n> folder` or `exempt names <n> folders`, then `, where the <profile> profile names none`.
  `<q>` is the entry as Go's `%q` writes it. An entry's form is judged before the entry is held
  against the earlier entries, and the message of an entry inside another names the inner entry
  first, whichever comes first in the list. `settings` imports nothing of gofloor, so it holds
  its own matcher of a folder by whole path elements.
- **V16. The ledger document's columns** come from the cells a check's rows hold (Alternatives,
  `internal/ledger`, option A): the lint table and the other tables print as they do today, and
  the table of `crap` has twelve columns, findings, then read sample, then time. A check whose
  rows held no evidence at all would get six columns, where today it gets ten or eight; every
  row of the embedded ledger has evidence, so no table of today changes.
- **V17. The listing's place.** Under the one heading, after the entries of checks that are
  `unverified`, one entry for each folder in the order of `crap.exempt`;
  `1 function in <folder> is exempt` for one.
- **V18. A profile's first line is its mode line.** An empty file, or a `mode:` line after the
  first line, is error 1 of section 6.2.
- **V19. The row's fixture, exactly** (task 18): its function lies in `branchy/branchy.go`, and
  its expected text is `branchy.go:5:6  Untested has 6 branches; tests run 0 of its 11 statements and must run at least 2`,
  without the folder, so that the same text holds on Windows. Tried by this plan's author on a
  copy under go1.26.0, go1.27.3 and go1.27.4: 11 statements in each, and `must run at least 2`
  by the comparison of section 4.4.
- **V20. One test for each fixture, with each host's outcome.** A test whose outcome differs by
  host asserts the outcome of the host it runs on, chosen by `repo.Host() == repo.Target`, so that
  no new name joins `.github/skips/`; the branch it does not take on this machine is expected to
  work and not verified until the six jobs run (section 7.4). Section 7.4 lets a proof that
  holds on some jobs only skip on the others; every fixture of sections 7.2 and 7.3 states an
  outcome for every job, so none does, and the 0.1 design's section 9.4 gains a sentence that
  says so in place of new names (section 9, "Section 9.4"; task 24).
- **V21. The instruction file's item is its last.**
- **V22. The read sample in the ledger's fields.** `read` is the number of findings read, at most
  ten, and `would_fix` those that name a function where tests or a split are the right answer
  (section 7.1).
- **V23. The copies measured** (task 22): rollproof at `f4fdd61` and the canary
  `github/gh-actions-lock` at `90ae563`, the commits of section 3's probe, each with
  `toolchain go1.27.3` written after the `go` line of each `go.mod` (neither go1.27.0 nor go1.26.7
  is on this machine, section 3); rollproof as it is and with `"exempt": ["proofs"]` and a reason
  written into its `floor.json`. Each copy is a clone, made in the scratch folder, of the clone
  that the maintainer's machine holds beside gofloor's main checkout (the folders `rollproof` and
  `gh-actions-lock`; each holds its commit, checked on 2026-11-30 with `git cat-file -t`), so
  making a copy needs no network and changes no file of either clone. From task 18 until task 22
  measures it, a cell holds `not measured: the evidence of this row is not taken yet`. A cell
  that task 22 cannot measure holds `not measured: ` and its cause in one plain sentence, such as
  `no clone of <name> holds <commit> on the machine that built the row` or
  `a module that <name> needs is not in the machine's module cache`.
- **V24. The evidence of the row** comes from one new test behind the tag `evidence`,
  `TestEvidenceCrap`, and from `TestEvidenceTimes`, whose summary reader learns the name `crap`.
- **V25. Two bullets of section 7.3 share a fixture.** The function of 30 branches in a file no
  test binary wrote coverage for lies in the module of the `TestMain` that exits without
  `m.Run`.
- **V26. What `Places` gives.** Every comment that golangci-lint's filter reads as naming the
  rule by name, whatever its form breaks: on a line of its own, with no reason, in capitals. The
  check holds each by file and line, so one that stands at no unit's line is reported as unused.
- **V27. `Judge`'s error texts** each name the file, and the line where there is one; their words
  are those of task 14 (the profile's, errors 1 and 2 of section 6.2) and task 15, and only
  those tasks' tests hold them.
- **V28. The fields of `Counts`**: `Judged`, `Exempt`, `Generated`, `LineDirective`,
  `OutsideBuild`.
- **V29. The name `crap` is a rule of `suppress`** while the ledger holds a row whose check is
  `crap`, and not otherwise (section 5.3; the exception that section 12 names).
- **V30. The tests of section 7.3's fixtures run `check crap`**, which runs `compromised`,
  `build`, `test` and `crap`, unless their outcome needs another check: `lint` for a suppression,
  `check` and `fix` for an entry of `crap.exempt`, `check lint` for the listing.
- **V31. Section 2's points of the 0.1 design are amended, not edited where they stand** (task
  24): points 2, 6, 7, 8, 9 and 11 keep the maintainer's words, and the dated paragraph at the
  end of that section amends them, as that design amends its points ("the end of section 2
  records the rulings that amend its points", its status). One dated paragraph covers the six
  points, as each dated paragraph at the end of that section covers several decisions; the
  spec's "Each changed point gets a dated paragraph" is read so. Section 9 lists those points
  among its places and leaves the form of the edit open.
- **V32. How the evidence is taken** (task 22). The runs on the copies start under
  `env GOTOOLCHAIN=go1.27.3`, the machine's own `go`, because a child that asks for go1.27.3
  from a test process of go1.27.4 cannot have it with no network (tried on 2026-11-30). The cell
  `findings` holds the findings of the row `crap` alone; a suppression that `crap` reports is a
  finding of the row `nolintlint` and is printed beside it. rollproof's cells are those of the
  copy as it is, and its numbers with the exemption go into the commit message, since the
  ledger holds one number for each cell. The read sample is read on the copy as it is.
- **V33. Small rules of `internal/crap`** (tasks 14 to 16). `Judge` reads the profile before the
  files, and the files in the order of `BuildFiles`, so the first error in that order is the one
  it returns. A file that is not a regular file counts as one that cannot be read, with
  `<file>: not a regular file`, as `suppress.Scan` has it. A line directive is read in any column,
  as `suppress` reads it (`internal/suppress/judge.go`), where Go honours `//line` in the first
  column only: `lint` refuses the comment in either place outside a generated file (section 4.5).
  A block with no statement is passed over before the blocks are assigned, so it is never error
  4 of section 6.2.

## Not tried

From section 10's list, each with what would settle it:

- **macOS and Windows, in every part**, among them the measuring run off Linux and the form of a
  profile's file names on Windows. The six jobs of the proofs workflow settle them; until then
  each branch of a test for those hosts is expected to work and not verified (V20).
- **A second 1.26 toolchain, and the canary and rollproof under 1.26 or the toolchains gofloor
  sets for them.**
- **The timings as medians of five runs, and a CPU-bound module.** Task 22's
  `TestEvidenceTimes` gives the median of five for the `crap` line, where a copy exists.
- **How often coverage under the race detector hides a race** (trial 20); **whether coverage
  changes the outcome of any real test** beyond the probe and trial 29; **a build that fails
  only because of coverage**; **a file saved during a run** (section 4.6).
- **CRLF line ends**, which task 15's Review Focus test tries with recorded profiles; **the
  positions of a `//line` directive** beyond trials 15, 17 and 32; **a profile forged through
  `-test.gocoverdir`**.

The plan's own:

- **The own floor's second form**, which cannot run before task 18 (Global Constraints), and its
  time with `crap` on, which is estimated from a measuring-form run of the suite (1:02) and trial
  21 (56.9 s for `test`).
- **The suite's time with the twenty fixtures of tasks 18, 20 and 21**, against the proofs job's
  limit of fifteen minutes for a package's tests and twenty for the job
  (`.github/workflows/proofs.yml`). Task 22 times `go test ./cmd/floor` and reports it.
- **The evidence runs on the copies of V23, with no network.** The probe of section 3 ran both
  repositories' tests on this machine on 2026-11-29, so their modules were then in its module
  cache. Two readers of this plan found on 2026-11-30 that every module the three `go.mod` files
  require (88, 87 and 26 modules) is in the machine's module cache, and a third ran task 22's
  three downloads there: both of rollproof's exit 0, and the canary's exits 1, since its module
  graph needs the `.mod` file of `github.com/mattn/go-isatty@v0.0.16`, which the cache lacks.
  gofloor's own fetch runs the same command, so on that machine the canary's evidence cannot be
  taken with no network; the evidence tests themselves are not tried. Where a module is missing,
  task 22 writes that cell's sentence (V23) and its report says so; reaching the network needs
  the maintainer's word.
- **The read sample**, a reader's judgement of ten findings on each repository.
- **How `crap` ends off the target in a module whose folder's name holds a line break.** The
  off-target branch of `TestTheReproduceLineCannotForgeTheResultLine` expects
  `Result: ERROR (build, lint, vulnerabilities)`, with `test` a gap there; `crap` then runs, and
  reads a gap (the line stays) or an error (the line gains `crap`). Only the macOS job can say;
  task 18 leaves the expectation and its report names the test.
- **The streams and profiles of task 17 and task 15 under go1.26.0.** They are recorded at the
  execution, under both releases, as section 7.4 asks.
- **`lint` on the fixtures of tasks 20 and 21, and their outcomes off the target.** Their
  statement counts, lines and columns were tried by the writer of those tasks on copies, under
  go1.26.0 and go1.27.4, with `go vet` and a race run (the opening of `tasks-05-fixtures.md`);
  `lint` was run on none of them, and three of their tests run it. V19's fixture (11 statements)
  and Review Focus 2's module (9) were tried by this plan's author.

## Task index

Read this file first, then the file of the task at hand. Stage 1 is the splits, tasks 1 to 7:
they change no behaviour and can merge on their own. Stage 2 is everything else, tasks 8 to 24.

| Task | Stage | Title | File | Spec | Depends on |
| --- | --- | --- | --- | --- | --- |
| 1 | 1 | Split `coverRange` | `tasks-01-splits.md` | 8 | none |
| 2 | 1 | Split `test` | `tasks-01-splits.md` | 8; 6.4 | none |
| 3 | 1 | Split `DiscoverTags` | `tasks-01-splits.md` | 8 | none |
| 4 | 1 | Split `lint` | `tasks-01-splits.md` | 8 | none |
| 5 | 1 | Split `vulnDB` | `tasks-01-splits.md` | 8 | none |
| 6 | 1 | Move `main`'s body into `realMain` | `tasks-01-splits.md` | 8; 4.6 | none |
| 7 | 1 | Split `run` | `tasks-01-splits.md` | 8 | none |
| 8 | 2 | `TagPlan.Untagged` | `tasks-02-seams.md` | 4.1; 6.2; 6.4; 7.4 | 3 |
| 9 | 2 | A check is `not run` when a check it lists was | `tasks-02-seams.md` | 5.5; 6.4; 7.4 | none |
| 10 | 2 | `suppress.Places` and the name `crap` | `tasks-02-seams.md` | 5.3; 6.4; 14; 7.4 | none |
| 11 | 2 | The object `crap` of `floor.json` | `tasks-02-seams.md` | 5.4; 6.4; 14; 7.4 | none |
| 12 | 2 | The listing in `report` | `tasks-02-seams.md` | 5.4; 5.6; 6.4; 14; 7.4 | none |
| 13 | 2 | `internal/crap`: units, branches and the score | `tasks-03-scoring.md` | 4.1; 4.2; 4.4; 5.2; 7.4 | none |
| 14 | 2 | `internal/crap`: the profile | `tasks-03-scoring.md` | 6.1; 6.2; 7.4 | 13 |
| 15 | 2 | `internal/crap`: `Judge` | `tasks-03-scoring.md` | 4.1 to 4.5; 5.2; 5.3; 6.2; 7.4 | 8, 10, 13, 14 |
| 16 | 2 | `internal/crap`: `Exempt` | `tasks-03-scoring.md` | 5.4; 6.2; 7.4 | 15 |
| 17 | 2 | The check `crap` | `tasks-04-check-and-row.md` | 5.1; 5.2; 5.3; 5.5; 5.6; 6.1; 6.3; 6.4; 7.4 | 2, 8, 10, 11, 15 |
| 18 | 2 | The row, its fixture and seven checks | `tasks-04-check-and-row.md` | 5.1; 5.5; 6.4; 7.1; 7.2; 7.4; 8 | 1 to 7, 9, 10, 11, 17 |
| 19 | 2 | The entry check, the count and the listing in the command | `tasks-04-check-and-row.md` | 5.4; 6.2; 6.4; 7.4 | 7, 11, 12, 16, 18 |
| 20 | 2 | The fixtures of the rule | `tasks-05-fixtures.md` | 4; 5.1; 5.2; 5.5; 5.6; 6.1; 7.3 | 18 |
| 21 | 2 | The fixtures of what passes or is left out | `tasks-05-fixtures.md` | 4.5; 5.3; 5.4; 6.2; 7.3; 7.4 | 19, 20 |
| 22 | 2 | The evidence of the row | `tasks-06-evidence-and-documents.md` | 7.1; 8; 9 | 19, 20, 21 |
| 23 | 2 | The instruction file and the README | `tasks-06-evidence-and-documents.md` | 9 | 18 |
| 24 | 2 | The 0.1 design's places | `tasks-06-evidence-and-documents.md` | 9 | 22, 23 |

Order: tasks 1 to 7 first, in any order (task 8 needs 3, task 17 needs 2, task 19 needs 7, task 18
needs all seven). Then tasks 8 to 14 in any order, but 14 after 13; 15 after 8, 10, 13 and 14; 16
after 15; 17 after 2, 8, 10, 11 and 15; then 18; then 19 and 20 in either order; 21 after 19 and
20; 22 after 21 and 23 after 18, in either order; 24 last. Twenty-four tasks, in six files:

| File | Tasks | What |
| --- | --- | --- |
| `tasks-01-splits.md` | 1 to 7 | Stage 1: the seven splits |
| `tasks-02-seams.md` | 8 to 12 | One operation each in `repo`, `runner`, `suppress`, `settings` and `report` |
| `tasks-03-scoring.md` | 13 to 16 | The package `internal/crap` |
| `tasks-04-check-and-row.md` | 17 to 19 | The check, the row with its fixture, the command's wiring |
| `tasks-05-fixtures.md` | 20, 21 | The fixtures of section 7.3 and their tests |
| `tasks-06-evidence-and-documents.md` | 22 to 24 | The evidence, the instruction file and README, the 0.1 design |

Where each part of the spec is built: section 4 in tasks 13 to 16, with fixtures in 20 and 21;
section 5.1 in 17 and 18; 5.2 in 13, 15 and 17; 5.3 in 10, 15, 17 and 21; 5.4 in 11, 12, 16, 19
and 21; 5.5 in 9, 17 and 18; 5.6 in 12 and 17; section 6.1 in 14 and 17; 6.2 in 8 and 13 to 16;
6.3 in 17; 6.4 in the task of each part; section 7.1 in 18 and 22; 7.2 in 18; 7.3 in 20 and 21;
7.4 in each task whose row of the index lists it; section 8 in 1 to 7, 18 and 22; section 9 in 18,
22, 23 and 24.
