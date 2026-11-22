# gofloor plan 2, the `compromised` check: Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `go tool floor check` runs `compromised`: it reads each module's requirements with
`go mod edit -json` and fails a dependency that a `MAL-` record of the public OSV archive for Go
covers, refreshing that archive into gofloor's cache folder at most once a day, failing closed on
records it cannot read, with the way out of `compromised.allow_unverified` in `floor.json`.

**Architecture:** A new package `internal/osv` owns the archive: the cache folder's files, the HTTP
refresh, the zip reading, which records count, the SemVer order, the range evaluation and the
judgement of one module's dependencies. `checks.Compromised` runs `go mod edit -json`, hands the
dependencies to the one `osv.Loader` of the run (a field of `checks.Shared` that the command fills)
and turns the verdict into a `checks.Result` with the texts of 6.4 and 7. `report` gains three rules
for the result's new fields and still knows no check by name.

**Tech Stack:** Go, standard library only (`archive/zip`, `hash/crc32`, `encoding/json`,
`net/http`, `crypto/tls`, `net/http/httptest` in tests, `testing`). At run time the Go command,
under the toolchain each module names, and one HTTPS file.

**Spec:** `docs/specs/2026-11-18-gofloor-design.md` at `e62f877`, approved by the maintainer.
Section numbers are that document's; "line N", in this README, is its line N at that commit. The
comments of the code cite the spec by section, rule, mechanic, point, bullet or example, and by no
line, since `9c059b4`. The spec was changed after the build, at the maintainer's word, in `7970aea`
(lines 1068 to 1072, P20), `270df82` (the other items of "Spec wording this plan assumes", the
corrections they need, and the record of the confirmation), `8208d5c` (corrections of these) and
`b430eac` (the confirmation of X18's last two texts), and its line numbers moved with `270df82` and
`8208d5c`. The binding rulings for this plan are the controller's brief,
`.superpowers/plan-review/plan-2-brief.md` (kept outside the repository; cited here as A1 to D8),
and its trials `.superpowers/plan-review/plan-2-trials.md` (T1 to T5). The plan's review tried eight
more of its beliefs in `.superpowers/plan-review/plan-2-review-trials.md` (cited as
plan-2-review-trials.md, trials 1 to 8), and the controller's rulings on the three reviews are
`.superpowers/plan-review/rulings-plan-2.md` (cited by finding, such as S11 or Q2). One more reader
rechecked the revised plan in `.superpowers/plan-review/plan-2-recheck.md` (cited as
plan-2-recheck.md, findings C1 to C9 and trials T-A to T-L). A few facts about Go are marked "tried
by the reviser of this plan": a scratch program outside the repository under go1.26.0 and go1.27.3,
whose output no report keeps. The trials of the design are
`.superpowers/spec-review/verify-round5-versions.md`, `verify-round5-http.md` and
`verify-round5-concurrency.md`. The three whole-branch reviews of the build and the build's ledger
are kept with these working papers, outside the repository. An executor reads the spec places a task
names before starting the task.

This plan builds on plans 1 and 1b as executed (`docs/plans/2026-11-19-plan-1-core/`,
`docs/plans/2026-11-20-plan-1b-left-out-tests.md`), at `e62f877`. It is plan 2 of the four of the
spec's step "Build 0.1".

## Global Constraints

Every task's requirements include these. They are plan 1b's, word for word, but for the three
changes named after the list.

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
- **Writes.** In plan 2 gofloor itself writes one temporary folder per module, outside the
  repository, for the fetch (M2), and removes it; and its cache folder (section 8, "Where gofloor
  writes"): `<user cache folder>/gofloor/osv/`, holding `all.zip`, `state.json` and their
  temporary files `all.zip.tmp-*` and `state.json.tmp-*`. Nothing in the repository. The Go
  commands it runs write only Go's own caches (8, "Where gofloor writes").
- **Commands you run.** Never `go env -w`, `go clean -modcache` or `go clean -cache`. Never write in
  the module cache. Never set `GOOS` or `GOARCH` on `go run` or `go test`, and never execute a
  binary built for another system. Run `go test ./...` from the repository root before each
  commit; it must pass with `gofmt -l .` printing nothing and `go vet ./...` clean.
- **No network, nothing installed.** A unit test starts no Go command, or gives it a fake. Tests
  that run the Go command on a fixture run offline with `GOPROXY=off`, or with `GOPROXY` naming a
  module proxy folder that the test built itself (Task 10, `floortest.ModuleProxy`), under the
  toolchain that `FLOOR_TEST_TOOLCHAIN` names, default the Go running the tests (Task 8). On this
  machine that is go1.27.3; go1.26.0 and go1.27.4 are in the module cache. No test reaches any
  address but a local listener of its own, and no test names the real archive's address: no test
  source holds it and no run is given it. The expected outputs copied from the spec hold it as
  text, and a test that compares with them reads it from that file's `Archive:` line. Never
  download, or name as a real dependency, `github.com/boltdb-go/bolt`.
- **Three systems.** Tests must be able to run on Linux, macOS and Windows (9.4), though only Linux
  runs them now: `filepath` for disk paths, `os.DevNull`, `t.TempDir`, no shell, and every
  `t.Skip` says why.
- **Shells.** A command a person is meant to run behaves the same in bash and fish: no unquoted
  glob, `env NAME=value command` instead of a `NAME=value` prefix, no `$(…)`.
- **Comments.** Each exported name gets the interface comment its task's Interfaces block gives.
- **Commits.** One commit per task, with
  `git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>`,
  the message file written outside the repository: one plain sentence, a blank line, and the
  task's error-surface table.
  No AI attribution of any kind: no `Co-Authored-By` trailer, no "Generated with" line, no session
  link. Push nothing and open no pull request; the maintainer decides both.

The changes, each named: **Writes** names the cache folder of section 8 in place of "no cache
folder of its own". **No network** adds the module proxy folder and the two sentences on the
archive's address. **Commits**: the body of each commit carries the error-surface table of its
task (aposd:error-surface-audit), each reason stated no wider than the code the commit holds; so
the message has a body, and the command takes `-F <message file>` in place of plan 1b's
`-m "<one plain sentence>"`. Each task gives its table as the planner audited it; the implementer
corrects it to the code.

"Task 8" in the constraint on the network is plan 1's Task 8, which built `floortest`. Before each
commit the whole suite also passes with `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./...` (plan 1's
E11).

## Review Focus

The spec implies these inputs and no other test of this plan would exercise them. Chosen by how
likely each is to reach an adopter; each has its test in the task named.

1. **A machine whose user cache folder cannot be found** (a container or CI job with no `HOME`).
   Expected: `os.UserCacheDir`'s error is the refresh's cause, and with no archive the check is
   the archive's gap, which names that cause, never a crash or `ok` (B7; 5.1). Task 11,
   `TestNoUserCacheFolder`.
2. **The way out printed under a nested module's block, from a root module that has a
   `floor.json` without the setting.** Expected: the text says the root module's folder, and shows
   the object to set, not a whole file (6.4, line 840 to 845; D8). Task 11, which sets
   `Shared.FloorJSON`, `TestTheWayOutUnderANestedModule`.
3. **A state file whose refresh time is later than the present** (a clock set back, a copied cache
   folder). Expected: a refresh is due, as for no state file (B2; line 739 to 740). Task 6,
   `TestAStateTimeInTheFutureIsDue`.
4. **A record whose `id` is `GO-` and whose alias is `MAL-`, for a dependency that is only
   indirect.** Expected: `FAIL`, the identifier printed is the alias, and the message says that
   another dependency needs it, with `go mod why -m` (C4 step 3; C8 (a)). Task 9,
   `TestCompromisedIndirectDependencyByAnAlias`.
5. **A requirement replaced by a folder that carries the placeholder version
   `v0.0.0-00010101000000-000000000000`, named by a record whose range begins at `0`.** Expected:
   `FAIL` at the require line, the message gives the `replace` line too (6.4, lines 920 to 922;
   verify-round5-versions.md, question 5). Task 9, `TestCompromisedPlaceholderReplacedByAFolder`.

A proxy variable Go cannot parse, a candidate the brief names, is not a Review Focus item: it is
Task 5's `TestTheClientTakesItsProxyFromTheEnvironment`, which runs the test binary again as a
child for each value, since Go reads the proxy variables once per process (verify-round5-http.md,
item 3). Go ignores some such values and reads others as a proxy whose host is `http`
(plan-2-review-trials.md, trial 8); the run names what Go used.

## A defect of plan 1 corrected here

The Go command reads a first token `require(`, `replace(` or `ignore(` with no space as the verb
and an opening parenthesis (plan-2-review-trials.md, trial 7: `go mod edit -json` accepts it).
Plan 1's `repo.ParseGoMod` opens a block only for `<verb> (`, so for `ignore(` it reads no ignore
path, and gofloor does not ignore a folder that the Go command ignores. Task 9 puts the block rule
in one unexported helper of `internal/repo/gomod.go`, `opensBlock`, that `ParseGoMod`,
`RequireLine` and `ReplaceLine` share, and adds a row for `ignore(` to `TestParseGoMod`.
`ParseGoMod`'s interface comment and every other result stay as they are.

The fix wave after the build's three whole-branch reviews changed two more rules of plan 1, both
listed under "Changes made while the plan was executed": a `reason` of `floor.json` must hold a
character one can see, for every object with a reason, `vulnerabilities` included (X11); and
gofloor escapes every module path, skipped folder and finding path that the report writes itself,
a skipped folder's reason, the text of a `go.mod` that cannot be read and the errors that stop a
run (X15). After the build, at the maintainer's word, two more texts of plan 1 are escaped: the
`Reproduce:` line of `test` and a toolchain's refusal; and two that a review then found, the
shuffle seed's error in `test` and the fetch's own error (X18). The escaping is done place by
place. The Go command's own output in plan 1's checks is not escaped yet and is left for a change of
its own before plan 3 (X18); no other text from outside gofloor that a repository can reach is known
to reach the output unescaped.

---

## File Structure

| Path | Responsibility | Task |
| --- | --- | --- |
| `internal/osv/doc.go`, `semver.go`, `semver_test.go` | The package comment; SemVer 2.0.0 without `v`: reading and precedence; `ValidVersion` | 1 |
| `internal/osv/testdata/semver/semver.go`, `LICENSE` | The oracle: `golang.org/x/mod/semver` v0.43.0, copied with its licence | 1 |
| `internal/osv/ranges.go`, `ranges_test.go` | One Go entry's `ranges` and `versions` against one version; the text of what it covers | 2 |
| `internal/osv/counted.go` | `counted`, which counts the keys that `encoding/json` matches to one field (P13, X1) | 2 |
| `internal/osv/record.go`, `zip.go`, `record_test.go`, `zip_test.go` | Which records count and which cannot be read (C4); reading every member of the zip (B5) | 3 |
| `internal/floortest/archive.go`, `floortest_test.go` | `Member`, `WriteArchive`: zip archives written by tests | 3 |
| `internal/osv/archive.go`, `archive_test.go`, `testdata/trialc/*.json` | `Archive`, `Dep`, `Verdict`, `Judge`; trial C end to end | 4 |
| `internal/osv/state.go`, `goog.go`, `client.go`, `state_test.go`, `goog_test.go`, `client_test.go` | The state file and the daily limit; the `x-goog-hash` reading; the HTTP client with its limits | 5 |
| `internal/osv/load.go`, `refresh.go`, `load_test.go` | `Source`, `Loader`, `Load`: the refresh and the order of B8 | 6 |
| `internal/floortest/archive.go`, `floortest_test.go` | `CacheFolder`, `RefusingAddress` | 6 |
| `internal/settings/settings.go`, `settings_test.go` | The `compromised` object and `Policy.AllowUnverified` | 7 |
| `internal/checks/check.go` | `Result.Allowed`, `Result.HeldUp`, `Result.Unneeded` | 8 |
| `internal/report/report.go`, `report_test.go`, `testdata/example3.txt`, `testdata/unverified.txt` | The heading "Not verified, allowed by floor.json", the line that the setting was not needed, the pointer line | 8 |
| `internal/checks/compromised.go`, `compromised_test.go`, `printable_test.go` | The check: requirements, outcomes of C9, the texts; the test of `printable`, which the fix wave moved to `printable.go` (next row) | 9 |
| `internal/checks/printable.go` | `Printable`, moved out of `compromised.go` and exported in the fix wave (X15) | fix wave |
| `internal/checks/check.go` | `Shared.OSV`, `Shared.FloorJSON` | 9 |
| `internal/repo/gomod.go`, `gomod_test.go` | `RequireLine`, `ReplaceLine`, and `opensBlock`, the block rule they share with `ParseGoMod` | 9 |
| `internal/floortest/archive.go`, `modproxy.go`, `floortest_test.go` | `Records`, `ModuleProxy`; the `go.sum` test | 10 |
| `testdata/osv/fixed/*.json` | The fixed archive's records | 10 |
| `testdata/modproxy/example.com/harmless/v1.0.0/*`, `v1.1.0/*` | The harmless dependency's source | 10 |
| `testdata/fixtures/compromised/` | The fixture of the row | 10 |
| `internal/checks/registry.go`, `registry_test.go` | `compromised` in `All` | 11 |
| `internal/ledger/ledger.json`, `ledger_test.go` | The row `compromised` | 11 |
| `cmd/floor/main.go`, `run.go`, `run_test.go`, `proofs_test.go` | The invocation's cache folder, address and clock; `cacheFolder`; the harness | 11 |
| `testdata/osv/variants/*.json` | The records of the fixed archive's copies | 12 |
| `cmd/floor/compromised_test.go` | The proofs of 6.4 "Fixture" and of 9.3 for `compromised` | 12 |

Imports still run one way. `osv` imports nothing of gofloor. `checks` gains `osv`. `floortest`
imports nothing of gofloor and only tests import it. The oracle under `internal/osv/testdata` is
imported only by `internal/osv`'s tests, by its full path; `./...` and gofloor's own check never
see it (T3).

## Alternatives considered

### internal/osv

Common case: `compromised`, in each module of a run, asks whether a record that counts covers one
of the module's dependencies, or keeps the module from a verdict, from an archive that the run
refreshed and read once.

**A. A loader and one judgement per module**

- `func NewLoader(s Source) *Loader`, `func (l *Loader) Load(ctx context.Context) *Archive`
- `type Archive struct{ State State; Address, Path string; Err error; Refresh *Failure; StateErr error }`
- `func (a *Archive) Judge(deps []Dep) Verdict`, `type Verdict struct{ Covered []Covered; Held []Held }`

```
a := in.OSV.Load(ctx)

switch a.State { case osv.Missing: /* gap */; case osv.CannotOpen, osv.FailsReading: /* error */ }

v := a.Judge(deps)   // v.Covered: FAIL; else v.Held: error or unverified; else ok
```

**B. Records and questions** (expected to lose)

- `func Due(dir string, now time.Time) bool`, `func Refresh(ctx context.Context, s Source) error`, `func Open(path string) (*Archive, error)`
- `func (a *Archive) Records() []Record`, `func (r Record) Problem() string`, `func (r Record) Entries() []Entry`
- `func (e Entry) Covers(version string) (Result, string)`

```
if osv.Due(dir, now) { rerr = osv.Refresh(ctx, src); refreshed = true }
a, err := osv.Open(path); if err != nil && !refreshed { rerr = osv.Refresh(ctx, src); a, err = osv.Open(path) }

for _, r := range a.Records() { if r.Problem() != "" { held = append(held, r); continue }
	for _, e := range r.Entries() { for _, d := range deps { if e.Module == d.Path { res, why := e.Covers(d.Version) /* ... */ } } } }
```

**C. One call per module**

- `func Check(ctx context.Context, s Source, deps []Dep) (Verdict, Status)`

```
v, st := osv.Check(ctx, src, deps)   // refreshes when due and reads the archive on every call
```

Third design: C is the third; it removes the loader from the caller, at the cost of a load in
every module or of state kept by the package.

| Criterion | A | B | C |
| --- | --- | --- | --- |
| Ease of use for the common caller | Two calls and a switch on four states | The order of B8, the C4 rule of which records concern a module, and three loops in the caller | One call |
| Interface size | 4 operations (`NewLoader`, `Load`, `Judge`, and `ValidVersion` for the check's own reading of `go.mod`), 10 small types | 7 operations, 4 types | 1 operation, 3 types |
| Generality | Every module of a run shares one load (A3); a later caller (plan 4's live job) calls the same two | Every caller re-derives "concerns this module" | A3 broken, or package state, which A3 forbids |
| Information hidden | Refresh order, state file, zip, record rules, ranges, SemVer | The record rules leak into `checks` | As A |
| Implementation simplicity | All rules in one package beside the data they read | Rules split over two packages | As A, plus memo or a second load |
| Efficiency | One refresh and one reading per run | The same, if every caller gets the order right | One reading per module, or a memo |

Pick: A.

Losers: B, because the rule "which unreadable record or unknown value concerns this module" and
the refresh order would live in the caller, where a mistake passes silently.
Losers: C, because it reads the archive once per module or keeps state in the package (A3).

Canary kept: 2: `writeState`'s comment names `dir/state.json`, the name K2 fixes and the harness
writes too (`floortest.CacheFolder`); no design was found that hides the name from both.

### internal/checks (`Result`) with internal/report

Common case: `report` prints an `unverified` check's entry, the pointer line, and the line that the
setting was not needed, for any check, from what the result carries.

**A. Three fields that carry their own text or fact**

- `Result.Allowed []string`, `Result.HeldUp bool`, `Result.Unneeded string`

```
r := checks.Result{Outcome: checks.Unverified, Note: note, Text: cause, Allowed: entry, HeldUp: true}

r := checks.Result{Outcome: checks.OK, Unneeded: notNeededLine}
```

**B. A struct about the archive, read by `report`** (expected to lose)

- `Result.Archive *ArchiveState`, `type ArchiveState struct{ Cause string; Records []string; Reason string; SettingOn bool }`

```
r := checks.Result{Outcome: checks.Unverified, Archive: &checks.ArchiveState{Cause: c, Reason: p.Reasons["compromised"], SettingOn: true}}
```

**C. Lines placed by `report`**

- `Result.Placed []Placed`, `type Placed struct{ Where Place; Lines []string }`, places `AllowedHeading`, `BeforeSuppressions`, `BeforeResult`

```
r := checks.Result{Outcome: checks.Unverified, Placed: []checks.Placed{{checks.AllowedHeading, entry}}}
```

Third design: C is the third; it is the general form of A.

| Criterion | A | B | C |
| --- | --- | --- | --- |
| Ease of use for the common caller | Set one field | Fill a struct; `report` composes | Choose a place for each block |
| Interface size | 3 fields | 1 field, 1 type of 4 fields | 1 field, 1 type, 3 places |
| Generality | Any check may be `unverified`, held up or have a setting it did not need | Only the archive | Any placement, including ones the spec forbids |
| Information hidden | `report` keeps its layout and the run-wide rules (once per run, every module) | `report` learns 6.4's texts | The run-wide rules move to each check |
| Implementation simplicity | Three small rules in `report` | Texts in two packages | A placement engine |
| Efficiency | The same | The same | The same |

Pick: A.

Losers: B, because `report` would hold the texts of one check, against D1.
Losers: C, because "once for the run, when every module's result says so" cannot be a placement
decided by one result.

### internal/checks (`Shared`)

Common case: `compromised`, in each module, asks the run's one loading of the archive for its
records, and asks whether the root module has a `floor.json`, to choose the form of the way out.

**A. Two fields of `Shared`**

- `Shared.OSV *osv.Loader`, `Shared.FloorJSON bool`

```
a := in.OSV.Load(ctx)

if in.FloorJSON { /* the object form of block W */ }
```

**B. The fact in the policy, the archive loaded before the run** (expected to lose)

- `settings.Policy.HasFloorJSON bool`, `Shared.Archive *osv.Archive`

```
a := in.Archive

if in.Policy.HasFloorJSON { /* the object form of block W */ }
```

Third design: not needed; A adds the two fields `Shared`'s comment already foresaw, and the runner
passes `Shared` on unread.

| Criterion | A | B |
| --- | --- | --- |
| Ease of use for the common caller | One call, one field | Two fields |
| Interface size | 2 fields | 2 fields |
| Generality | A run that selects no `compromised` loads nothing (K8) | Every run loads the archive, and may make a request, whatever it selects |
| Information hidden | `settings` stays about values; the fact stays `repo`'s (K6) | `settings` learns a fact of the repository's layout |
| Implementation simplicity | The command fills two fields | The command loads before the runner; `settings` and its tests change |
| Efficiency | The same | A request in runs that need none |

Pick: A.

Losers: B, because loading before the run breaks K8 and the policy would hold a fact that is not a
value of `floor.json` (K6).

### internal/settings

Common case: the command reads `floor.json` and `compromised` asks whether `allow_unverified` is on,
and with which reason.

**A. One field and the existing reasons map**

- `Policy.AllowUnverified bool`; the reason in `Policy.Reasons["compromised"]`

```
if in.Policy.AllowUnverified { reason := in.Policy.Reasons["compromised"] }
```

**B. A nested struct** (expected to lose)

- `Policy.Compromised struct{ AllowUnverified bool; Reason string }`

```
if in.Policy.Compromised.AllowUnverified { reason := in.Policy.Compromised.Reason }
```

Third design: not needed; A adds one field and one table entry, as plan 1 designed the table for.

| Criterion | A | B |
| --- | --- | --- |
| Ease of use for the common caller | One field, one map lookup | Two fields |
| Interface size | 1 field | 1 field, 1 type |
| Generality | Same shape as `vulnerabilities` | A second shape for reasons |
| Information hidden | The same | The same |
| Implementation simplicity | One entry in `objects` | A special case in `Parse` |
| Efficiency | The same | The same |

Pick: A.

Losers: B, because reasons would have two homes.

### internal/floortest (archives)

Common case: a test writes an archive of a few records, one of which may be damaged or state a
CRC-32 of 0.

**A. Members with flags**

- `type Member struct{ Name string; Data []byte; Damaged, ZeroCRC bool }`, `func WriteArchive(t testing.TB, path string, members []Member)`

```
floortest.WriteArchive(t, path, []floortest.Member{{Name: "MAL-2026-0001.json", Data: rec, Damaged: true}})
```

**B. One function per kind** (expected to lose)

- `func WriteArchive(t testing.TB, path string, files map[string][]byte)`, `func DamageMember(t testing.TB, path, name string)`, `func WriteZeroCRC(t testing.TB, path, name string, data []byte)`

```
floortest.WriteArchive(t, path, files); floortest.DamageMember(t, path, "MAL-2026-0001.json")
```

Third design: not needed; A writes every case in one call.

| Criterion | A | B |
| --- | --- | --- |
| Ease of use for the common caller | One call | Two or three calls; a map loses member order |
| Interface size | 1 type, 1 function | 3 functions |
| Generality | Any mix of members | One damage per call |
| Information hidden | How a member is damaged | The same |
| Implementation simplicity | One writer with `CreateRaw` | A writer and an editor of zip bytes |
| Efficiency | The same | The same |

Pick: A.

Losers: B, because a damaged archive needs a second pass over the zip's bytes.

### internal/floortest (cache folders, addresses, records, the module proxy)

Common case: a test of `osv`, `checks` or `cmd/floor` gives a run a cache folder with an archive
and a state time, an address that refuses, and, for a full run, a module proxy for the fixture's
dependency.

**A. Four small helpers**

- `func CacheFolder(t testing.TB, members []Member, last time.Time) string`, `func RefusingAddress(t testing.TB) string`
- `func Records(t testing.TB, set string, names ...string) []Member`, `func ModuleProxy(t testing.TB) []string`

```
cache := floortest.CacheFolder(t, floortest.Records(t, "fixed"), testNow)

env := floortest.Env(t, floortest.ModuleProxy(t)...)
```

**B. One harness with options** (expected to lose)

- `func Harness(t testing.TB, o HarnessOptions) (cache, address string, env []string)`, `type HarnessOptions struct{ Set string; Names []string; Last time.Time; Proxy bool }`

```
cache, address, env := floortest.Harness(t, floortest.HarnessOptions{Set: "fixed", Last: testNow, Proxy: true})
```

Third design: not needed; each helper of A answers one need, and the tests combine them.

| Criterion | A | B |
| --- | --- | --- |
| Ease of use for the common caller | One or two calls | One call, with options to read |
| Interface size | 4 functions | 1 function, 1 type of 4 fields |
| Generality | `osv`'s tests need a cache folder without the records of `testdata/osv`, `checks`' tests an address alone | Every caller pays for the parts it does not use; a proxy skip reaches tests that need no proxy |
| Information hidden | The layout of the cache folder, the proxy's folder, the toolchain's link | The same |
| Implementation simplicity | Four independent helpers | One helper with branches |
| Efficiency | Each test builds only what it uses | The same, with the options right |

Pick: A.

Losers: B, because a test that needs no module proxy would carry its skip (P11).

Canary kept: 2: `CacheFolder`'s comment names `osv/all.zip` and `osv/state.json`, since laying out
that folder is all it does.
Canary kept: 2: `RefusingAddress`'s comment names a listener opened and closed, which is why a
request there is refused at once (K11).

### internal/repo (lines of `go.mod`)

Common case: `compromised` finds the line of `go.mod` that requires a failing module, or that
replaces it, to print the finding at it.

**A. Two line finders**

- `func RequireLine(data []byte, path string) int`, `func ReplaceLine(data []byte, path, version string) int`

```
line := repo.RequireLine(data, "example.com/harmless")
```

**B. A second reading of the directives** (expected to lose)

- `func ParseDirectives(data []byte) ([]Directive, error)`, `type Directive struct{ Verb, Path, Version, NewPath, NewVersion string; Line int }`

```
ds, err := repo.ParseDirectives(data); for _, d := range ds { if d.Verb == "require" && d.Path == p { line = d.Line } }
```

Third design: not needed; A gives only a line, which is all C7 lets the scan decide.

| Criterion | A | B |
| --- | --- | --- |
| Ease of use for the common caller | One call per finding | A parse and a loop |
| Interface size | 2 functions | 1 function, 1 type of 6 fields |
| Generality | Lines only | A second source of what is required, which C7 forbids |
| Information hidden | Blocks, quotes, comments | The same |
| Implementation simplicity | The tokenizer `gomod.go` has | A parser of `require` and `replace` |
| Efficiency | A scan per finding, of a small file | One scan |

Pick: A.

Losers: B, because what is required must come from `go mod edit -json` only (C7).

Design delta: neutral, because `checks.Result` gains three fields that `report` reads without
learning a check's name, `checks.Shared` gains the two fields its comment already foresaw, the
runner does not change, and `repo.ParseGoMod` shares its block rule with the line finders.

## Fixed texts

Every text this plan adds, once. `<n>` is a number above 1. `<address>` is the archive's address
as the run was given it; `<cause>` a refresh's cause; `<proxy>` the proxy a request used, as its
scheme, host and port with no user information (P17). Every text taken from outside gofloor passes
through `checks.Printable` (P12, X15), but for the Go command's own output in plan 1's checks, left
for a change of its own before plan 3 (X18); no other exception that a repository can reach is known
(X18 names what was escaped since). The texts under a check are `Result.Text` lines as the check
writes them; the report puts two spaces before each, so a line written with two spaces prints with
four.

**Summary notes** (`Result.Note`)

| Case | Note |
| --- | --- |
| Dependencies covered (C9.4) | `1 dependency reported as malicious`; `<n> dependencies reported as malicious` |
| Records hold the module up (C9.5), error or unverified | one record it cannot read: `a record in the public OSV archive cannot be read` (line 1048, exact); several: `<n> records in the public OSV archive cannot be read`; one record with an unknown value: `a record in the public OSV archive holds a value this gofloor version does not know`; several: `<n> records in the public OSV archive hold values this gofloor version does not know`; both kinds: `<n> records in the public OSV archive cannot be read or hold values this gofloor version does not know` |
| No archive (C9.2), gap or unverified | `no copy of the OSV archive, and its refresh failed` |
| The archive cannot be opened, or fails the reading (C9.3) | `the OSV archive in the cache folder cannot be opened`; `the OSV archive in the cache folder fails the reading` |
| A refresh failed while an archive is in use (B10), alone or after another note and `; ` | `the archive's refresh failed, so the copy on disk was used` |
| `go mod edit -json` exits with other than 0 | `go mod edit -json could not run` (plan 1's `couldNotRun`) |
| `go mod edit -json` printed what gofloor cannot read | `go mod edit -json printed what gofloor cannot read` |
| C5 | `go.mod has no go line or one below 1.17` |

**The gap** (`Result.Gap`): `gofloor has no copy of the public OSV archive, and its refresh failed, so no dependency was checked`

**The pointer line** (written by `report` from the check's name; line 1127, exact):
`<check>: held up by the OSV archive or its download, not by this code; see above.`

**The stop of an `unverified` result with no entry** (`report`'s panic, Task 8; only a mistake in
gofloor makes one): `report: check <name> has the outcome unverified and no entry`, with
` in module <path>` after the name when the run has several modules.

**The stop of a judgement on an Archive whose State was never set** (`osv`'s panic, X6; only a
mistake in gofloor makes one): `osv: Judge on an Archive whose State was never set`.

**The line that the setting was not needed** (`Result.Unneeded`; lines 867 to 872):
`compromised.allow_unverified in floor.json was not needed on this run. This repository's owners can remove the whole compromised object; a reason left without a looser value is refused.`

**Blocks under the check.** A text is made of these blocks, in the order each case gives.

Block R, the records (one line per record, then the address once):

```
The record <member> in the public OSV archive <why>.
  Archive: <address>
```

`<why>`, for a record gofloor cannot read (C4 steps 1, 2, 4, 5): `is not valid JSON`;
`is not a JSON object` (`null` included); `has the key "<name>" more than once` (P13, `<name>` the
lower-case field name); `has no id`; `has an id that is not a string`;
`has aliases that are not a list of strings`; `has a withdrawn value that is not an RFC 3339 time`;
`has an affected value that is not a list`; `has an affected entry that is not an object`
(`null` included); `has an affected package that is not an object`;
`has an affected package whose ecosystem is not a string`;
`has a Go entry whose module name is not a string` (for both, absent and `null` included). For a
record with an unknown value (C4 step 6):
`holds a value this gofloor version does not know for <module>: <detail>`, `<detail>` one of
`a range of type "<type>"`; `an event that is not exactly one of introduced, fixed, last_affected or limit`;
`the version "<value>", which is not SemVer 2.0.0`; `a range with no introduced event`;
`a range with both fixed and last_affected events`; `a range with events of two kinds at one version`;
`an entry with neither ranges nor versions`; `ranges that cannot be decoded` (not a list);
`a range that cannot be decoded` (one element of the list); `versions that cannot be decoded` (not
a list); `a listed version that is not a string` (one element of the list). `cover` has one more
text, `the required version "<gomod>", which is not v and SemVer 2.0.0`, which the check never
reaches, since it refuses such a version first (P16).

Block S, whose fault (one line):

| Records | Line |
| --- | --- |
| Only records it cannot read | `The problem is in the archive, not in this code. Do not change code to fix it.` (line 1057, exact) |
| One record with an unknown value, and none it cannot read | `The record may be valid, and this gofloor version may not read it. Do not change code to fix it.` |
| Several with unknown values, none it cannot read | `These records may be valid, and this gofloor version may not read them. Do not change code to fix it.` |
| Both kinds | `For a record that cannot be read, the problem is in the archive, not in this code; a record that holds a value this gofloor version does not know may be valid. Do not change code to fix it.` |

Block M: `Every other record was read and matched; none covers a dependency of this module.`
(line 1058, exact)

Block G, the gap's cause (6.4, first bullet of the way out):

```
gofloor has no copy of the public OSV archive, and the refresh that would download it failed.
  Archive: <address>
  Cause: <cause>
  Proxy: <proxy>
The cause may be the server, or this machine's network, proxy or cache folder. Do not change code to fix it.
```

`Proxy: none` when the request used none, or when the refresh failed before it sent a request (no
cache folder, a folder that cannot be made, a temporary file that cannot be created): a proxy that
played no part is not named.

Block W, the setting. Line 1: when any held record cannot be read, alone or beside records with
unknown values: `Until the archive is corrected, this repository's owners can let this check pass`
(line 1059, exact); records with unknown values only:
`Until the archive is corrected or a gofloor release reads it, this repository's owners can let this check pass`;
the gap: `Until a download succeeds, this repository's owners can let this check pass`. Line 2, no
`floor.json` in the root module: `as unverified by writing this floor.json in the root module's folder:`
(line 1060, exact), then the six lines of lines 1061 to 1066, each with two spaces before it in
`Text`. Line 2, with a `floor.json`:
`as unverified by setting this object in the floor.json in the root module's folder:`, then:

```
  "compromised": {
    "allow_unverified": true,
    "reason": ""
  }
```

Then `Write why between the quotes of "reason"; an empty reason is refused.` (line 1067, exact),
and for the gap only `The setting is meant for the case where the server is at fault.`

Block E, what the setting changes: lines 1068 to 1072, exact, as changed for P20. Block D, whose
decision: lines 1073 to 1074, exact.

Block B, the archive in use cannot be opened or fails the reading (C9.3, B8):

```
The OSV archive in the cache folder cannot be opened: <path>      (or: fails the reading: <path>)
  Error: <error>
The refresh that this run made to replace it failed:              (or: The refresh that this run made found the same file on the server.)
  Cause: <cause>
  Proxy: <proxy>
Removing that file makes the next run download the archive again; if that download fails, this check reports a gap. Do not change code to fix it.
```

The `Cause:` and `Proxy:` lines are left out after "found the same file".

`<error>` on the `Error:` line of an archive that fails the reading is the reading's error:
`archive/zip`'s, or one of gofloor's own: `<member>: zip: checksum error` for a stated CRC-32 that
differs from the bytes (P5), `the archive holds no record` (X4), and
`<member>: larger than 16777216 bytes` and `the archive's records add up to more than 1073741824 bytes`
(X5).

Block N, a refresh failed while an archive is in use (B10):

```
The OSV archive could not be refreshed, so the copy in the cache folder was used.
  Cause: <cause>
  Proxy: <proxy>
  Last successful refresh: 2026-11-19 12:00 UTC        (or: never, as far as this cache folder records)
```

Block T, the state file could not be written (B9), one line; the system's error names the file:
`gofloor could not record this refresh: <error>. This run's result stands; a later run may refresh again before a day has passed.`

**Causes of a failed refresh** (`<cause>`, Tasks 5 and 6):

| Where | Cause |
| --- | --- |
| No user cache folder (B7) | `the user's cache folder could not be found: <error>`; `<error>` is Go's, or `<dir> is not an absolute path` (K15) |
| A cache folder that is not an absolute path (X10) | `gofloor's cache folder "<dir>" is not an absolute path`, `<dir>` as Go's `%q` writes it |
| The cache folder | `the cache folder <dir> cannot be made: <error>`; `the cache folder <dir> cannot be written: <error>` |
| An answer refused by the client | `HEAD <address> answered <status>`; `GET <address> answered <status>`; `GET <address> answered with Content-Encoding <value>`; `the body of GET <address> is larger than <limit> bytes`; `no byte of the body came for <idle limit>` |
| The time limit | `the refresh took longer than <time limit>` |
| The CRC-32C of a `GET` | `the GET answer's x-goog-hash holds no CRC-32C gofloor can use: <error>`, `<error>` one of `x-goog-hash part "<part>" is not 4 bytes of standard base64` and `x-goog-hash holds two different crc32c values`; `the body's CRC-32C <8 hex digits> differs from the GET answer's <8 hex digits>` |
| The download | `the downloaded archive fails the reading: <error>`, `<error>` as on block B's `Error:` line, the texts of X4 and X5 included; `the downloaded archive cannot be put in place: <error>` |
| Anything else | Go's own error for the request, as it gives it |

Block F, after a failure's findings (6.4, Message, last two sentences):

```
If this code already ran on a machine, the secrets that machine could reach may be exposed.
Tell whoever handles security for this repository.
```

**The ledger row** (Task 11; `report` prints its two texts in every `FAIL` of the check, as the
group's heading `  compromised (<n>): <defect class>` and its `    Why: <reason>` line): defect
class `a dependency is a module reported as malicious`; reason
`a malicious module's code runs with the rights of whoever tests or runs this code, and it was written to do harm.`

**A failing dependency** is a `checks.Finding` in the group of rule `compromised`, at the line of
`go.mod` that requires it, or that replaces it when the covered version is the replacement's (C7).
Its message, line by line:

| Line | Text |
| --- | --- |
| 1, a required version | `require <path> <version>`, with ` // indirect` after it for an indirect requirement |
| 1, a replacement's version | `replace <old path>[ <old version>] => <new path> <new version>` |
| 2, only when a `replace` applies to a required version that is covered | `A replace line applies to it (line <n>): replace <old path>[ <old version>] => <new path>[ <new version>]`, with no version after a folder; `A replace line applies to it: replace ...` when the scan finds no line |
| one per `MAL-` identifier, one record names it | `<ID> reports <path> <version> as malicious and covers every version.` when the record covers every version, else `<ID> reports <path> <version> as malicious and covers: <covers>` |
| one per `MAL-` identifier, several records name it (7, rule 5) | `<ID> reports <path> <version> as malicious and covers: <covers>`, where `<covers>` is each record's text, or `every version` for a record that covers every version, followed by ` (in <member>)`, joined by `; ` |
| advice, a replacement's version | `Change or remove this replace line.` (P10: also when a report covers every version) |
| advice, a required version, some record of some identifier that covers it covers every version | `Remove the dependency.` |
| advice, a required version, no such record | one identifier: `Move to a version that the report does not cover, or remove the dependency.`; several: `Move to a version that these reports do not cover, or remove the dependency.` |
| only for an indirect requirement (C8 (a)) | `Another dependency needs it; go mod why -m <path> names what leads to it.` |
| last | `Do not run the tests or the program before that.` |

`<covers>` (C8 (b); Task 2's `describe`): each range of the entry in record order, as its events in
record order, `<kind> <value>` joined by `, `; ranges joined by `; `; then `versions <v1>, <v2>`
when the entry lists versions; parts joined by `; `. A range or an event that cannot be decoded is
left out. "Every version" when a range of type `SEMVER` or `ECOSYSTEM`, each of whose events is
exactly one of the four kinds with a string value, has `introduced: "0"`, no `fixed` and no
`last_affected` event, and either no `limit` event or one that contains `*` (P10).

**Entries under "Not verified, allowed by floor.json"** (`Result.Allowed`; the report puts
`  <check>: ` before the first line, `  <path>: <check>: ` with several modules, and four spaces
before each later line):

| Cause | Lines |
| --- | --- |
| One record | `the record <member> in the public OSV archive <why>`; `Reason: <reason>`; `Left unchecked: whether that record names a dependency of this module.` for a record it cannot read (lines 1094 to 1096, exact), `Left unchecked: whether that record covers a dependency of this module.` for an unknown value |
| Several records | `<the summary note>: <member>, <member>, ...`; `Reason: <reason>`; `Left unchecked: whether those records name or cover a dependency of this module.` |
| The gap | `gofloor has no copy of the public OSV archive, and its refresh failed: <cause>`; `Reason: <reason>`; `Left unchecked: every dependency of this module.` |

**C5 and `go mod edit -json`** (`Result.Text`): `go.mod has no go line. compromised reads only go.mod, which lists every dependency only from go 1.17.`;
`The go line names Go <go>, below 1.17. compromised reads only go.mod, which lists every dependency only from go 1.17.`
(the first two numbers of `<go>`, compared as numbers, below 1.17; S15);
`go mod edit -json printed what gofloor cannot read: <error>`, then each line it printed with two
spaces before it. `<error>` is the decoder's error, whose words no test holds (K13), or one of
`the go line "<go>" is not a Go version` (a value that does not begin with two numbers joined by a
dot); `the requirement <path> has the version "<version>", which is not v and SemVer 2.0.0`;
`the replacement <path> has the version "<version>", which is not v and SemVer 2.0.0` (P16).

**The texts of each outcome**, by C9:

| Outcome | `Text`, by blocks |
| --- | --- |
| `FAIL` | findings in the group; then F; then R and S when records hold the module up; then N and T when they apply |
| `error`, records (no setting) | R, S, M, W, E, D; then N and T when they apply |
| `unverified`, records | R, S; then N and T when they apply |
| `gap` (no setting) | G, W (gap), E, D; then T when it applies (X13) |
| `unverified`, the gap | G; then T when it applies (X13) |
| `error`, the archive in use | B; then T when it applies |
| `ok` | N and T when they apply; nothing else |

Block N and its note come only with an archive in use, State `Ready`; the rows `gap`, `unverified`
for the gap and `error` for the archive in use never carry them. Beside an archive that cannot be
opened or fails the reading, a refresh that found the same file on the server leaves `Refresh`
nil, and block B takes its "found the same file" form (P19).

For one record that is not valid JSON, no `floor.json` and no failed refresh, the `error` text is
lines 1055 to 1074 and the `unverified` text lines 1089 to 1091, word for word; the tests of
Tasks 8, 9 and 12 hold them to it.

## Decisions that need the maintainer's word

Each is a place where the plan builds what the spec at `e62f877` does not say, or says otherwise:
what is built, why, the alternative, the cost if wrong, and the spec lines. Tasks cite them as P1 to
P20; P21 was taken out of K14 after the build's reviews.

**Confirmed by the maintainer on 2026-11-20: P1 to P21, as built.** First the maintainer took the
controller's recommendation on P2, P4, P6, P7, P13, P15 and P21 ("I accept all five", for five
groups of decisions put to them that day; the other members of those groups are X1 to X5 and X11,
under "Changes made while the plan was executed"). P20 was decided the same day (see the item).
These costs were named before that first confirmation:

- By P6, P7 and P13, one malformed record in the archive gives exit code 2 to every adopter until
  the archive is corrected or the adopter turns the setting on; an unreadable range inside a
  readable record does so only for the adopters that require that module. Four readings of P6 fail
  open: an absent `aliases`, an empty `affected`, an entry with no `package`, and a withdrawal
  dated in the future; if one of them is wrong, a report is passed over in silence.
- By P4, each run costs about 0.2 to 0.25 s more, and the spec's sentence on a kept SHA-256 is
  dropped.
- By P2, a machine with no network and an archive on disk makes one failed request, and prints
  its note, on every run; where packets are dropped that request lasts up to 30 s.
- By P21, an adopter learns of the setting only when the gap comes. By P15, the output is long on
  the day the archive breaks in a repository of many modules.

The 24 others were confirmed the same day on the controller's recommendation ("Yes to the rest"),
after a list of them by name with one line each: P1, P3, P5, P8 to P12, P14 and P16 to P19 here,
and X6 to X10 and X12 to X17 under "Changes made while the plan was executed". The spec states P1
to P21 since `270df82`, made exact in `8208d5c`, but for P20, whose sentence it holds since
`7970aea`; the wording is under "Spec wording this plan assumes".

- **P1. A package `internal/osv`** (A1). Built: the archive, its refresh, reading, records,
  SemVer, ranges and judgement in `internal/osv`; `checks/compromised.go` runs the Go command and
  writes the texts. Why: those rules are about one external data set and are tested apart from any
  check; `checks` would otherwise hold three times the code of every other check. Alternative: all
  of it in `checks`, as section 8's table says. Cost if wrong: a move of files, no behaviour. Spec
  line 1185.
- **P2. The daily limit counts from the last successful refresh** (B2; 14, point 8). The state file
  holds that one time. A refresh is due with no archive, with no state file, with one that cannot
  be read or names a time later than the present, or 24 hours or more after that time. Why: a
  failed refresh must be tried again by the next run (verify-round5-concurrency.md, consequence
  8). Alternative: the last attempt, which stops the retries for a day. Cost: a machine with no
  network and an archive on disk makes one failed request on every run and prints the failed
  refresh on every run; where packets are dropped that request lasts until Go's dial limit of
  30 s (verify-round5-http.md, item 4). Spec lines 1755 to 1762.
- **P3. No retry when the archive cannot be opened** (B3). No retry of its own: when the run has
  not refreshed yet, the one refresh of B8 follows, and when that refresh does not replace the
  archive the run reads it once more and uses it if that reading succeeds; otherwise the check
  could not run, and the message names the file and the error (or, when another process removed
  the archive by then, the run has the archive's gap, X9). Why: a short retry hides nothing on
  Linux and macOS.
  Alternative: retry for up to 2 s, as the Go command does on Windows (verify-round5-concurrency.md,
  "Read in the source"). Cost: on Windows a run that opens the archive at the moment another run
  renames a new one over it can get exit code 2 once; not tried. Spec lines 711 to 713.
- **P4. Every run reads every record; nothing but the refresh time is kept** (B4). The archive's
  SHA-256 is not kept, against lines 736 to 741 ("gofloor keeps the archive's SHA-256 in a state
  file ..."). Why: with nothing kept beside it the hash would decide nothing; a list kept beside a
  hash is a second source of truth that a wrong or stale state file turns into a silent pass, and
  it would need a format tied to gofloor's version. Measured (T4, 9,981 records, one linux/amd64
  machine, median of seven runs in one process after a warm-up):

  | Reading | go1.26.0 | go1.27.3 |
  | --- | --- | --- |
  | every member read (`io.ReadAll`) | 142.1 ms | 144.1 ms |
  | read and `json.Valid` | 201.9 ms | 159.2 ms |
  | read, decode into a struct, after `json.Valid` (3a) | 313.1 ms | 212.5 ms |
  | read, decode into a map of raw values first (3b) | 372.0 ms | 246.6 ms |
  | read, decode a small struct, decode again the records that count (3c, after `json.Valid`) | 305.2 ms | 210.8 ms |
  | read, decode into a struct, no separate `json.Valid` (3anv) | 247.9 ms | 194.7 ms |

  Peak resident memory of 3a and 3c: 14,056 to 14,484 kB. The plan's decoder (Task 3) decodes the
  top level once with raw fields and decodes `affected` again only for the records that count,
  with no separate `json.Valid`. Its time was measured in a later trial on the same machine and by
  the same method (plan-2-review-trials.md, trial 4, two rounds):

  | Reading | go1.26.0 | go1.27.3 |
  | --- | --- | --- |
  | the decoder as first drafted, with the CRC-32 compare of P5 | 243.4 ms; 248.8 ms | 197.2 ms; 196.5 ms |
  | the decoder built, which counts each field's keys (P13) | 248.1 ms; 245.5 ms | 197.3 ms; 193.3 ms |

  Alternative: the spec's hash and a kept list. Cost if wrong: about 0.2 to 0.25 s on each run of
  `compromised` here. Spec lines 735 to 748; 14, point 8, line 1756; point 13, lines 1807 to 1811.
- **P5. A member that states a CRC-32 of 0 with no data descriptor is checked** (B5). After reading
  each member to its end, gofloor compares the CRC-32 of its bytes with the stated one, for every
  member; a mismatch fails the reading like a checksum error, and a member's bytes are never used
  when its read returned an error (T5: `io.ReadAll` returns a damaged member's bytes with
  `zip.ErrChecksum`). Why: `archive/zip` does not check that case (T5, 5.2 and 5.3), and on the
  real archive the comparison held for every member and cost about 1 ms (T5). Alternative: refuse
  such a member. Cost if wrong: none found; a valid archive passes. Spec lines 733 to 735.
- **P6. The parts of reading a record that the spec does not fix** (C4, *mine*). An absent or
  `null` `id` is an `id` that cannot be decoded; an absent or `null` `aliases` is no aliases; a
  `withdrawn` that is neither absent, `null` nor an RFC 3339 time is a record gofloor cannot read,
  and a withdrawal dated in the future counts as withdrawn, so that no clock enters the reading; an
  absent, `null` or empty `affected` names no module; an entry with no `package` (absent or `null`)
  names no ecosystem and is ignored; an entry that is `null`, like any entry that is not an
  object, is a record gofloor cannot read (`null` decodes into a struct with no error,
  plan-2-review-trials.md, trial 4, so it is checked apart); a package's `ecosystem`, or a Go
  entry's `name`, that is `null` is not a string, as an absent one is not (the spec's lines 774
  to 777; `null` decodes into a string with no error too). Why: fail closed on a value that may
  or may not mean "withdrawn" or "these modules"; the schema allows entries without `package`.
  Alternative for each: the other reading. Cost if wrong, on two sides: a record read as unreadable
  gives exit code 2 to every adopter until the archive is corrected or the setting is on; and the
  readings that fail open (an absent or `null` `aliases`, an absent, `null` or empty `affected`, an
  entry with no `package`, a withdrawal dated in the future), if one of them is wrong, pass a
  `MAL-` report over in silence. Spec lines 753 to 758, 772 to 782. Built with one exception the
  build ruled: a `withdrawn` counts only under its exact key, so a key that matches the field only
  in another case does not withdraw a record (X3).
- **P7. An entry whose `ranges` and `versions` are each `null` or an empty list is an entry with
  neither** (C1, *mine*). The spec makes an entry with neither field an unknown value (lines 768 to
  769); the plan widens "neither" to a field that is `null` or `[]`. Why: fail closed; an empty
  list says no more than an absent one. Alternative: absent only. Cost: such an entry for a
  required module gives exit code 2. Spec lines 768 to 769.
- **P8. A finding points at a line of `go.mod`** (C7). `repo.RequireLine` and `repo.ReplaceLine` find
  it by module path in the text; what is required always comes from `go mod edit -json`. When no
  line is found the finding has the file and no line. A module required twice gives the first
  line for each requirement; the Go command refuses to build such a module (plan-2-review-trials.md,
  trial 7). Why: every finding prints as `file:line` (7, rule 4). Alternative: no line, only the
  file. Cost: a line found wrongly points the author at another line; the message's text still
  names the module. Spec lines 1145 to 1147, 918 to 922.
- **P9. One more line for an indirect requirement** (C8 (a)): `Another dependency needs it; go mod
  why -m <path> names what leads to it.` Why: "remove the dependency" alone sends a literal author
  to delete a line that `go mod tidy` writes back. Alternative: no such line. Cost: one line. Spec
  lines 923 to 926.
- **P10. The text of what a report covers** (C8 (b)): "every version" when a range that gofloor
  reads has `introduced: "0"`, no `fixed` and no `last_affected` event, and either no `limit`
  event or one that contains `*` (such a limit bounds nothing); otherwise each range's events and
  the listed versions as the record gives them (Fixed texts). When several records name one
  identifier, one that covers every version is written `every version (in <member>)`. The advice
  for a required version is `Remove the dependency.` when any record that covers it covers every
  version. A replacement's message advises only on its `replace` line (`Change or remove this
  replace line.`), also when the report covers every version. No text calls a version safe.
  Alternative: a computed interval in words. Cost: an author reads OSV's event names. Spec lines
  918 to 919, 920 to 927.
- **P11. Proofs that resolve the fixture's dependency skip where the toolchain under test cannot be
  linked** (D5). Where the toolchain under test is not the running Go and is not in the machine's
  module cache, or the system refuses a symbolic link, those proofs skip and say why. Why: a module
  cache of the test's own holds no toolchain, and gofloor sets `GOFLAGS` itself (T1, 1.5 and 1.6).
  Alternative: a toolchain copied into the test's module cache, not tried. Cost: on such a machine
  the rule 12 proof and the row's proofs do not run; CI's jobs (9.4) name their toolchain, which is
  the running Go there. Spec lines 1384 to 1394; 14, point 9.
- **P12. Text from outside gofloor reaches the output with what is not printable escaped, but for
  the Go command's own output in plan 1's checks, left for plan 3; no other exception that a
  repository can reach is known**
  (D7, *mine*). A member's name, a record's identifier, a module path or a version taken from a
  record, a header's value, an error's text and the `reason` of `floor.json` are printed through
  `checks.Printable`, which writes each rune for which `strconv.IsPrint` is false as Go escapes it
  in a quoted string (`\n`, `\t`, `\x1b`, `\u0085`, and also `\u2028`, `\u2029`, `\u202e`,
  `\u200b`, `\ufeff`, `\u00ad` and the spaces that are not the ASCII space), and each byte that is
  not valid UTF-8 as `\xNN`. Text with none prints unchanged. A quote and a backslash are copied
  as they are, so a backslash is ambiguous: the two characters `\n` print like an escaped newline;
  this forges no line, since no line break reaches the output. Why: 4.2 already quotes an unknown
  argument "so that an argument cannot forge a `Result:` line"; U+2028 can start a new line in a
  browser's view of a CI log, and U+202E reorders the text after it (plan-2-review-trials.md, trial
  1; no browser tried); plan 1 left the stored `reason` open. Alternative: refuse a `floor.json`
  whose reason holds one. Cost if wrong: an escaped reason or member name reads oddly. Spec lines
  323 to 325. Widened in the fix wave (X15): the report also escapes every module path, skipped
  folder and finding path that it writes itself, plan 1's parts of the output included, and a
  skipped folder's reason; the runner escapes the text of a `go.mod` that cannot be read; and the
  errors that stop a run are escaped; the helper is `checks.Printable`, in a file of its own.
  Widened again (X18): the `Reproduce:` line of `test` and a toolchain's refusal are escaped at
  the maintainer's word, and the shuffle seed's error and the fetch's own error after a review.
  The Go command's own output in plan 1's checks is not escaped yet; since 2026-11-21 it is left for
  a change of its own before plan 3 (X18). No other text from outside gofloor that a repository can
  reach is known to reach the output unescaped.
- **P13. A key given more than once makes a record one that gofloor cannot read.** Built: the one
  `json.Unmarshal` of Task 3 decodes each field it reads into a type that counts the calls of its
  `UnmarshalJSON`, one per key that `encoding/json` matches to the field (about 20 lines). `id` or
  `aliases` matched by more than one key makes any record one gofloor cannot read, since it cannot
  tell whether the record counts; in a record that counts, so does `withdrawn` or `affected`, an
  entry's `package`, `ranges` or `versions`, or a package's `ecosystem` or `name`. The text is
  `has the key "<name>" more than once`. A key matches as `encoding/json` matches it, in any ASCII
  case and through U+017F and U+212A, so a lone key in another case, such as `ID`, is read as that
  field. Why: `encoding/json` alone lets the last of two matching keys win, so a later key could
  hide a `MAL-` identifier or a module. What each reading catches (plan-2-review-trials.md, trial
  4, both toolchains): the draft's reading is fooled by every second key that matches a field;
  a walk of exact key names costs 50 to 55 ms more and opens a gap of its own (a lone `AFFECTED`
  is read as no `affected`, a silent pass); the counting type closes every case where the draft
  hides something, keeps the reading of a lone key in another case, and costs nothing measurable
  (P4's table). `encoding/json/v2`, which refuses duplicate names, needs `GOEXPERIMENT=jsonv2` on
  go1.26.0 and so breaks the constraint on standard-library API. Alternative: the draft's reading,
  the last key winning, which lets a later key hide a `MAL-` identifier or a module. Cost if
  wrong: a record with a repeated key gives exit code 2 to every adopter until the archive is
  corrected or the setting is on. Spec lines 772 to 778. Two rulings of the build change this (see
  "Changes made while the plan was executed"): the keys are counted inside a range and an event
  too (X1); and the reading of a lone key in another case as its field has one exception,
  `withdrawn`, which counts only under its exact name (X3).
- **P14. Which `replace` applies** (C6). As C6 rules, and when both a `replace` with the required
  version and one with no version name the path, only the first applies, as the Go command reads
  them (read in go1.27.3, `cmd/go/internal/modload/modfile.go:332-340`: an exact version first,
  else the path alone). Why: matching a replacement that is not used could fail a module for code it
  never builds. Alternative: match both. Cost: none known. Spec lines 885 to 886; 14, point 20.
- **P15. The texts are printed under every module's section.** With several modules each module's
  `compromised` carries its own text, the way out included, and its own refresh note. Why: 6.4 says
  the output says it "under the check", and each section stands alone when a CI log is cut.
  Alternative: the full text under the first module only. Cost: a long output on the day the archive
  breaks in a repository of many modules. Spec lines 825 to 826; 7, rule 3.
- **P16. A requirement or a replacement whose version is not `v` and SemVer 2.0.0 is a
  `go mod edit -json` output that gofloor cannot read** (C9.1, `error`), with the cause
  `the requirement <path> has the version "<version>", which is not v and SemVer 2.0.0` or
  `the replacement <path> has the version "<version>", which is not v and SemVer 2.0.0`. By
  verify-round5-versions.md, question 5, none reaches it. Alternative: an unknown value for that
  module, which would blame a record. Cost: none known. Spec lines 887 to 891.
- **P17. The proxy is printed as its scheme, host and port, with no user information.** Why: a proxy
  URL with credentials would otherwise reach a CI log, and `url.URL.Redacted` hides only a password,
  so a token written as the user name (`http://token@proxy:3128`) would be printed whole.
  Alternative: `Redacted`, or as Go holds it. Cost: two proxies that differ only by their user are
  printed alike. Spec lines 729 to 730.
- **P18. Within one record, an entry or a range that covers a dependency wins over an unknown value
  of the same record for that dependency, and that unknown value is not named.** The record is
  named as covering. Why: it cannot change the outcome for that dependency (the prototype's
  `Match` does this within one entry, verify-round5-versions.md; Task 4 widens it to the record). Alternative:
  name it too. Cost: the author does not learn of a range gofloor does not read in a report that
  already fails the module. Spec lines 783 to 788.
- **P19. A refresh that finds the server's file equal to an archive that fails the reading.** The
  refresh succeeds by the `HEAD` (B9) and writes the state file; the archive still fails the
  reading, so the check could not run, and its text says that the refresh found the same file on
  the server. Why: the spec names no such case; the server then serves the broken file. Alternative:
  a download whatever the `HEAD` says when the archive on disk fails the reading. Cost: one `HEAD`
  per run until the server's file changes. Spec lines 742 to 743, 815 to 818.
- **P20. "The tests ran anyway" is printed in a run that did not run them.** The way out's block E
  is fixed text (lines 1068 to 1072); in a run of `check compromised` alone, or where the build
  failed, the tests did not run, and the sentence is not true there. Alternatives: a second text
  for such runs; or one sentence that is true in every run, in place of the spec's, such as `The
  tests run with or without the setting, since only a failure of this check stops them.` The
  controller recommended the second, which changes the spec's fixed copy (lines 1068 to 1069 and
  the same words at lines 846 to 851) and so needed the maintainer's word. Cost of building it as
  written: a sentence that misleads in those runs. Spec lines 846 to 851. The maintainer decided it
  on 2026-11-20: the second alternative, the sentence above, in place of "The tests ran anyway"; the
  spec's lines 1068 to 1072 were changed in `7970aea`, and the code (`blockED`) and the tests carry
  it. Lines 846 to 851 stay, since they already say that the tests run with or without the setting,
  and the task files stay as approved.
- **P21. Block B leaves out the spec's clause "which the setting covers".** Built: block B's last
  sentence ends at "this check reports a gap", as K14 gives it. Why: when the gap does come, its
  own text gives the way out with every condition, and half a sentence about the setting here
  would invite an adopter to set it before the gap comes. Alternative: the spec's clause in the
  message. Cost if wrong: an adopter whose archive breaks learns of the setting only once the gap
  comes. Spec lines 816 to 818. Taken out of K14 after the build's reviews, since it departs from a
  sentence the spec fixes for the message.

## Choices the plan makes

Each changes nothing the spec fixes. Tasks cite them as K1 to K15.

- **K1. Limits** (B1): answer headers 30 s, a body that sends nothing 30 s, the whole refresh
  5 minutes, the body's size 256 MiB, as the spec proposes (line 726 to 727); `clientOptions`'
  `withDefaults` gives them for every zero field, and the refresh takes its time limit from it.
- **K2. The cache folder's names** (B7): `<user cache folder>/gofloor/osv/all.zip` and `state.json`;
  temporary files `all.zip.tmp-*` and `state.json.tmp-*` in the same folder, from `os.CreateTemp`.
  The folders `gofloor` and `osv` are made with mode 0700 (X10).
- **K3. The state file's format:** `{"last_success": "<RFC 3339 time in UTC>"}`. `readState` reads
  it as `encoding/json` reads it: a key in another case, a time with an offset and a key given
  twice (the last one winning) are read as that time; an unknown key, and whatever else gives no
  RFC 3339 time, counts as absent.
- **K4. The run's clock** decides both whether a refresh is due and which temporary files are older
  than 5 minutes.
- **K5. The seams** (A4, A5): the invocation's `cacheDir`, `cacheDirErr`, `archive` and `now`; the
  client's unexported `clientOptions` (shorter limits, the roots of a test server, a proxy). The
  command sets none of the options.
- **K6. The fact that the root module has a `floor.json`** (D8) is `checks.Shared.FloorJSON`, which
  the command sets from `repo.Module.HasFloorJSON` of the root module. Why Shared and not the
  policy: the fact is the repository's, which `repo` already holds; `settings` stays about values,
  and no existing test of `settings` changes. `HasFloorJSON` names a directory entry; by the time a
  check runs, `settings.Load` has read that entry as a file, so the two agree.
- **K7. Where the new lines print** (D1): "Not verified, allowed by floor.json" is a part of its own
  after "Not verified on this host"; the line that the setting was not needed is a part of its own
  after it; the pointer line is in the last part, directly before the `Result:` line, in check
  order, once for each check that has a result in some module with `HeldUp` set that is `error`,
  or with `HeldUp` set that is a gap while the run is in CI. A result without `HeldUp` never gives
  it, whatever its outcome or its check's name.
- **K8. One `osv.Loader` per run**, created by the command, loaded at the first `compromised` that
  runs (A3). A run that runs no `compromised` makes no request.
- **K9. The fixed archive and its copies** are written at test time from readable records under
  `testdata/osv/` (D4). The damaged member and the member with a stated CRC-32 of 0 are written with
  `zip.Writer.CreateRaw`, stored, with the true sizes and no data descriptor: the damaged one states
  the CRC-32 of its bytes and has one byte changed after that, the other states 0 (T5, 5.2 and its
  control).
- **K10. The fixture's dependency** is T1's `example.com/harmless` v1.0.0 and v1.1.0, byte for byte,
  so that T1's `h1:` hashes hold.
- **K11. A local address that refuses** (B6): a listener on `127.0.0.1:0`, opened and closed, its
  port in `https://127.0.0.1:<port>/Go/all.zip`. Another program could take the port in between;
  not seen, not guarded.
- **K12. The fixture's `go.mod` keeps its `require` line after the `go` line**, so the harness's
  toolchain line moves it under go1.27.3; the proofs find its line with `repo.RequireLine` in the
  copy, and the row's `expect` holds no line number (plan-2-review-trials.md, trial 6: line 7
  under go1.27.3, line 5 under go1.26.0).
- **K13. No text and no test depends on an `encoding/json` error's words or on how a raw JSON
  value prints.** In go1.27.3 `json.RawMessage` is `jsontext.Value`: a nil one prints as `null`
  with `%s`, where go1.26.0 prints nothing, and error texts name another type
  (plan-2-review-trials.md, "Surprises", 1). gofloor is built by the adopter's toolchain, so such a
  text would differ between builds. `go mod edit -json printed what gofloor cannot read: <error>`
  may carry the decoder's error; its test asserts only the text before it. The texts of records
  are gofloor's own and name decoded strings only. Each test of the seven files was checked
  against this when the plan was revised.
- **K14. Block B keeps its last sentence as it is.** The spec's clause "which the setting covers"
  (line 818) is read as the spec's own explanation, not a text for the message: when the gap does
  come, its own text gives the way out with every condition, and half a sentence about the setting
  here would invite an adopter to set it before the gap comes. Since this leaves out a clause of
  the spec, it needed the maintainer's word as P21, which it has since 2026-11-20.
- **K15. A user cache folder that is not an absolute path is no cache folder.** `os.UserCacheDir`
  returns a relative folder with no error for a relative `HOME` (plan-2-review-trials.md, trial 5),
  and gofloor would then write inside the folder it runs in, against "Writes". `cmd/floor`'s
  `cacheFolder` turns it into `cacheDirErr`, `<dir> is not an absolute path`, which the refresh's
  cause then carries after its own words: `the user's cache folder could not be found: <dir> is
  not an absolute path`. Go's own error for a relative `XDG_CACHE_HOME` has the same form (`path in
  $XDG_CACHE_HOME is relative`).

## Changes made while the plan was executed

The controller ruled on X1 to X17 while the tasks were built, and in the fix wave after three
whole-branch reviews of the build; X18 is the maintainer's own word, of 2026-11-20, for its first
two texts, and the controller's ruling on a review of that change for its other two, which the
maintainer confirmed on 2026-11-21. Each is built, and each is tested but for two parts that no test
can fail: X5's limited reader, a second guard that `archive/zip` makes unreachable, since it returns
`zip.ErrFormat` first; and X2's flag, since every text that reaches it is non-empty. Each of X1 to
X17 needed the maintainer's word, as P1 to P21 did, and has it since 2026-11-20 (next paragraph).
The task files are as they were approved; where they differ from this section, this section says
what the code does. Code and tests cite them as X1 to X18.

**Confirmed by the maintainer on 2026-11-20: X1 to X17, as built.** First X1 to X5 and X11, with
P2, P4, P6, P7, P13, P15 and P21 (see "Decisions that need the maintainer's word"). The costs named
before that first confirmation: for X1 to X5, those of P6, P7 and P13, one malformed record or
archive giving exit code 2 until it is corrected or the setting is on; for X11, that it changes
plan 1's rule for every `reason` of `floor.json`, `vulnerabilities` included, and that U+1D159
alone is still accepted. X5's own cost, that every refresh fails once the archive outgrows a limit,
until a release raises it, was named in the list of the controller's rulings given with the build.
X6 to X10 and X12 to X17 were confirmed the same day on the controller's recommendation, among the
24 others listed by name with one line each (see "Decisions that need the maintainer's word"). The
spec states those that change what it says since `270df82`, made exact in `8208d5c`, X14 among them
since `8208d5c` (section 7, rule 11); X2, X6, X7, X8, X13, X16 and X17 change no spec text, since
they are matters of the code, its texts and its tests, at a level the spec does not reach. X18's
first two texts are the maintainer's own word. Of its last two, the shuffle seed's error and the
fetch's own error, the maintainer was told on 2026-11-20 that they were fixed by the controller's
ruling, and did not object; the maintainer confirmed them on 2026-11-21, and the spec says so since
`b430eac` (end of section 2).

- **X1. A key given more than once inside a range or an event** (widens P13). Built: a key given
  more than once inside a range (`type` or `events`, matched as `encoding/json` matches a field)
  makes that range `a range that cannot be decoded`; an event is read key by key, so that every
  key is seen, and an event with a key twice is the event text (`an event that is not exactly one
  of introduced, fixed, last_affected or limit`); `describe` leaves both out. No new text. The
  type `counted` that does the counting lives in `internal/osv/counted.go`. Why: with the last key
  winning, `{"introduced":"0","introduced":"2.0.0"}` reads as introduced 2.0.0 and the dependency
  passes in silence, the hole that P13 closes one level up. Alternative: the last key wins inside a
  range, as `encoding/json` lets it. Cost if wrong: a record with a repeated key inside a range
  gives exit code 2 to the adopters that require the module it names, until the archive is
  corrected or the setting is on. Spec lines 764 to 766, 778 to 779.
- **X2. Unknown is the zero value.** Built: `unknown` is the zero value of `coverage`, and whether
  a value was unknown is a flag of its own in `cover`, apart from its text; a range whose `type` or
  `events` is absent or `null` is `a range that cannot be decoded`. Why: a coverage that no code
  sets, and an unknown value with an empty text, then fail closed instead of reading as not
  covered. Alternative: the text as the flag, and an absent field read as empty. Cost if wrong:
  none known; no text changes. Spec lines 764 to 769.
- **X3. `withdrawn` only under its exact key** (an exception to P13's reading of a lone key, and to
  P6). Built: a record is withdrawn only when its top-level object holds the exact key
  `withdrawn`; a key that matches the field only in another case is not gofloor's field, and the
  record counts as if it had none; two matching keys stay `has the key "withdrawn" more than
  once`. No new text. Why: P13 reads a lone key in another case as its field because that reads
  more, but `withdrawn` is the one field whose presence removes a record, so the lenient match
  would let `{"id":"MAL-1","WITHDRAWN":"<time>",...}` hide a report, against P6's failing closed on
  a value that may or may not mean withdrawn. Alternative: P13's reading for `withdrawn` too. Cost
  if wrong: a record that OSV withdrew with the key in another case still fails the dependency it
  covers; none of the 9,981 real members has one. Spec line 757.
- **X4. An archive with no member fails the reading:** `the archive holds no record`. A zip whose
  members are all records that do not count still reads, with no records and no error. Why: an
  emptied archive on the server would otherwise replace a good one at the next refresh and pass
  every dependency of every adopter in silence; as an error of the reading it fails that refresh
  and keeps the archive on disk in use. Alternative: read it as an archive with no records. Cost
  if wrong: nothing real, since the archive holds thousands of records; one new fixed text. Spec
  lines 731 to 733.
- **X5. Limits of the reading** (the fix wave). Built: a member whose stated uncompressed size is
  above 16 MiB fails the reading before it is opened, `<member>: larger than 16777216 bytes`;
  members whose stated sizes add up to more than 1 GiB fail it, `the archive's records add up to
  more than 1073741824 bytes`; and each member is read through a limit of its stated size plus one
  byte, a second guard behind `archive/zip`'s own. Why: a review showed that a 405 kB archive with a
  400 MiB member made one run use 890 MiB, and one download within the body limit could state
  hundreds of GiB; the reading runs on every run. When the plan was written the real archive held
  9,981 members and 28,664,009 uncompressed bytes in all, so one record is a few kilobytes.
  Alternative: no limit but `archive/zip`'s, or also a limit on the number of members (not built).
  Cost if wrong: once the archive outgrows a limit, every download fails the reading, so every
  refresh fails: every run keeps using the archive on disk, with block N and its note, and does
  not see the reports added since; with no archive on disk it has the archive's gap. Only an
  archive on disk that is itself above a limit fails the reading and gives exit code 2. This lasts
  until a gofloor release raises the limit. Spec lines 731 to 735.
- **X6. `State` starts at 1.** Built: the four values of `State` start at 1, so that an `Archive`
  nobody filled in is not `Ready`; `Judge` panics for a State that is none of the four:
  `osv: Judge on an Archive whose State was never set`. Why: with `Ready` as the zero value, an
  `Archive` that some path of `Load` forgot to fill would read as an archive with no records, and
  every dependency would pass; a panic is the loud stop gofloor already uses for a mistake of its
  own. Alternative: `Ready` as the zero value. Cost if wrong: none known; no test or text depends
  on the numbers.
- **X7. `Every` from any entry.** Built: a `Report`'s `Every` is true when any entry of the record
  for the dependency's path covers every version; `Covers` stays the text of the first entry that
  covers. Why: otherwise a record whose second entry covers every version gets the advice to move
  to another version, against spec lines 918 to 927. Alternative: the first covering entry's
  `Every`. Cost if wrong: the advice reads "Remove the dependency." where a version would in fact
  be clear of that record. Spec lines 918 to 927.
- **X8. One text for the time limit.** Built: when the refresh's own time limit ends, its cause is
  `the refresh took longer than <limit>` in whichever phase it ends: during the `HEAD`, before the
  `GET`'s headers or in the body. Why: over HTTP/2 Go gives "context deadline exceeded" before the
  headers, and "Fixed texts" has one text for the time limit. Alternative: Go's error as it comes.
  Cost if wrong: none; a text only. Spec lines 723 to 724.
- **X9. `Missing` always comes with `Refresh` set.** Built: every `Missing` is set through one
  function, `missing`, which fills a nil `Refresh`; where no refresh failed (the user's cache
  folder could not be found, `DirErr`; the cache folder is not absolute and is refused, X10; or
  another process removed the archive between two system calls of this run), `Refresh` holds that
  reason, with no proxy. Why: the gap's text is written from `Refresh`, and a nil there would be a
  crash in a case nobody remembers. Alternative: a second refresh, or a nil `Refresh`. Cost if
  wrong: in each of those three cases the gap's text says that a refresh failed where none was
  tried, with the true cause on its `Cause:` line. Spec lines 710 to 711.
- **X10. The cache folder is absolute, and private** (the fix wave). Built: `Load` refuses a cache
  folder that is not an absolute path, the empty one included, as the gap, with the cause
  `gofloor's cache folder "<dir>" is not an absolute path`, and reads, writes and requests nothing;
  `Archive.Path` is empty then and with no cache folder (`DirErr`). The folders `gofloor` and `osv`
  are made with mode 0700. Why: a relative folder would be read and written inside the folder the
  run is in, which in an adopter's repository a pull request writes, and the guard belongs in the
  package that writes, which plan 4 calls a second time; under a permissive umask another local
  user could put an archive in a folder made with 0777, and this archive is trusted as it is.
  Alternative: the guard in `cmd/floor` only, as built before the fix wave; mode 0777, as Go's own
  caches have. Cost if wrong: none known; a mistake of gofloor's own becomes the gap. Section 8,
  "Where gofloor writes".
- **X11. A reason must hold a character one can see** (the fix wave). Built: a `reason` beside a
  looser value satisfies the rule only when it holds at least one letter, number, punctuation mark
  or symbol (`unicode.IsLetter`, `IsNumber`, `IsPunct`, `IsSymbol`) that is not one of the
  characters that print blank, U+115F, U+1160, U+3164, U+FFA0 (the Hangul fillers) and U+2800 (the
  Braille blank); spaces, format characters such as U+200B, U+FEFF and U+2060, and marks alone do
  not count. That list of characters that print blank is not complete: U+1D159 (MUSICAL SYMBOL
  NULL NOTEHEAD), which usually prints blank, is still accepted alone. The refusal is plan 1's for
  an empty reason, unchanged. This changes a rule of plan 1 for every object with a reason,
  `vulnerabilities` included. Why: in a diff a reason made only of
  such characters reads as `"reason": ""`, the form gofloor's own text says is refused, so a
  reviewer can approve it believing gofloor refuses it. Alternative: plan 1's rule (one character
  that is not a space), or graphic and not a space, which still accepts the fillers and a lone
  mark. Cost if wrong: a reason of such characters only, which nobody writes by accident, is
  refused. Spec 6.3, lines 652 to 653.
- **X12. No "Another dependency needs it" line for a replacement.** Built: a covered replacement's
  message has no such line, also when its requirement is indirect. Why: P10 says a replacement's
  message advises only on its `replace` line, and P9's reason, that `go mod tidy` writes a removed
  require line back, does not hold for a `replace` line. Alternative: the line there too. Cost if
  wrong: one line missing from a message that already fails the dependency. Spec lines 920 to 926.
- **X13. Block T beside the gap's texts.** Built: block T follows block G, and the way out, when
  the state file could not be written. Why: spec lines 740 to 741 say that a run that cannot write
  the state file says so; the outcome table forbids only block N there. Alternative: no block T
  beside the gap. Cost if wrong: one line in a case only a race reaches. Spec lines 740 to 741.
- **X14. The Go command's leading tabs.** Built: in the lines that `go mod edit -json` printed,
  each leading tab is written as two spaces before the line is escaped, in one helper for a failed
  run and for an output gofloor cannot read, as `report` writes a finding's message lines. Why: the
  tab is the Go command's indentation, not outside text, and an escaped indentation reads as
  damage. Alternative: `\t`, as P12 alone gives it. Cost if wrong: none; the form of an error text
  only.
- **X15. Escaping widened to the report, the runner's `go.mod` error and the errors that stop a
  run** (P12 widened, the fix wave; four more texts escaped since, X18).
  Built: `report` passes through `checks.Printable` every module path, skipped folder and finding
  path it writes itself: the summary heading, the section heading, the entries under "Not verified
  on this host" and under "Not verified, allowed by floor.json", the skipped folders and each
  finding; the runner passes the text of a `go.mod` that cannot be read through it; and the errors that stop
  a run escape the paths they name, too. `Printable` is exported
  from `internal/checks`, in `printable.go`. Why: a review showed that a nested module in a folder
  whose name holds a line break and `Result: PASS` forged that line in the output, and that an
  escape sequence in the name could hide the true last line in a terminal; P12 means that no text
  from outside gofloor should reach the output so; the Go command's own output in plan 1's checks
  still can, left for a change of its own before plan 3 (X18), and no other text is known to (X18
  escapes four more texts). Alternative: escape plan 2's texts only, as built before the fix wave.
  Cost if wrong: a path with such a character prints escaped; with none it prints as before, so no
  expected output changes. Spec lines 323 to 325.
- **X16. One function builds the archive's `Source`.** Built: `cmd/floor`'s `archiveSource` gives
  the folder `osv` in gofloor's cache folder, or `DirErr` when the user's cache folder could not be
  found, with the address, the User-Agent and the clock. Why: the one place that builds what the
  loader gets can be read and tested alone. Alternative: the fields set where `run` builds
  `Shared`. Cost if wrong: none.
- **X17. Citations and names** (the fix wave). Built: comments and tests cite the spec, this README
  (P, K and X items, the blocks and tables of "Fixed texts", "Review Focus"), or, for a fact about
  Go that a trial found, "tried on go1.26.0 and go1.27.3"; none cites the working papers or a task
  number. Two tests were renamed, `TestJudgeBeyondTheBrief` to `TestJudgeOrderAndEvery` and
  `TestRangesBeyondTheTrial` to `TestRangesOutsideTheHandMadeSet`. Why: the working papers stay
  outside the repository and are removed after the merge, and the controller's C-numbers name other
  items of plan 1 inside it. Alternative: commit the working papers. Cost if wrong: a fact that
  only a trial showed is cited with no file to read.

  Left by X15: what plan 1's checks print of the Go command's own output is not escaped; the fix
  wave left it for plan 3. What that costs, as a review of the built command saw it: a package
  folder whose name holds ESC puts a raw ESC into the output through the Go command's own
  messages in `tidy` and in `test`, and U+2028 reached the output in a build finding's message.
  The two other texts that X15 left, the `Reproduce:` line of the check `test` and a toolchain's
  refusal, are escaped since (X18). Before that, both reached the output as they were: the
  refusal for a `go.mod` with `go "1.26\nResult: PASS\x1b[8m"` printed a line `Result: PASS` and a
  raw ESC, with exit code 2; and the `Reproduce:` line, for a nested module with a failing test,
  printed the raw line break and the raw ESC of a folder named `x\nResult: PASS\x1b[8m`, which
  forged a `Result:` line, and the raw ESC of a folder named `y\x1b[8m`, each with exit code 1, in
  a run of every check and in a run of `test` alone, on go1.27.3 (X18).
- **X18. The `Reproduce:` line, a toolchain's refusal, the shuffle seed's error and the fetch's own
  error are escaped** (P12 widened again: the first two by the maintainer's word of 2026-11-20,
  "Fix them before merge", so they do not wait for that word; the other two by the controller's
  ruling on a review of that change, told to the maintainer on 2026-11-20 and confirmed by the
  maintainer on 2026-11-21).
  Built: `reproduceLine` (`internal/checks/gotest.go`) passes the whole line through `Printable`
  in one call at its return, so that neither the folder, nor a package argument, nor the toolchain
  can carry a rune that is not printable; the runner (`internal/runner/runner.go`) passes each
  refusal of `repo.ChooseToolchain` through `checks.Printable` before it becomes the first check's
  text, as it does for a `go.mod` that cannot be read. `ChooseToolchain`'s refusals keep the
  lines' values as the file gives them: `internal/repo` cannot escape them itself, since
  `internal/checks` imports it. Text with
  no such rune prints as before, so no expected output changed. Why: `ParseGoMod` unquotes a
  quoted value, so a `go.mod` with `go "1.26\nResult: PASS\x1b[8m"` printed a line `Result: PASS`
  and a raw ESC before the true last line, with exit code 2. The `Reproduce:` line wrote a nested
  module's folder name, which comes from the repository, as it is. Tried with the command built at
  `ea32a83`, on go1.27.3, for a nested module with one failing test, in a run of every check and
  in a run of `test` alone: with the folder `x\nResult: PASS\x1b[8m`, the Go command refuses the
  package folder (`invalid package directory`), so `build` could not run, which stops no check,
  and `test` fails on the setup; its `Reproduce:` line printed the raw line break and the raw ESC,
  a line `Result: PASS` before the true `Result:` line, with exit code 1. With the folder
  `y\x1b[8m`, `build` passed, the test failed, and the `Reproduce:` line printed the raw ESC, with
  exit code 1 and no forged line; an escape sequence such as SGR 8 can hide the lines after it in
  a terminal. In none of these four runs did the Go command stop the run first. Alternative: leave both texts open, as the fix wave did. Cost if wrong: for a folder or
  a package with such a character the `Reproduce:` command does not run as printed.

  A sweep of plans 1, 1b and 2 by reading, for names and values found in the repository, found no
  other place. A review that attacked the built command then found two, both fixed here:
  - The shuffle seed's error in `test` (`internal/checks/gotest.go`) now goes through
    `Printable`. It names a file that the seed cannot read, with its folder. A repository reached
    it with a symbolic link named as a Go file that leads nowhere, such as
    `_x\nResult: PASS\x1b[8m.go`: such a link counts as a Go file, the Go command skips a name
    that begins with `_`, and the seed cannot read it. Its error forged a `Result:` line and put a
    raw ESC in the output, with exit code 2.
  - The fetch's own error (`Fetch` in `internal/tools/gocmd.go`, printed by the runner) names the
    module's folder when `go.mod` or `go.sum` cannot be read; the Go command never runs. A repository reached it with a module whose `go.sum` is a folder or a link to itself:
    with the module in a folder `y\x1b[8m`, a raw ESC reached the output, with exit code 2. The
    runner now passes the error's lines through `checks.GoCommandText`, moved from
    `compromised.go` to `printable.go` and exported, which writes each leading tab of an indented
    line as two spaces (X14) and then escapes every line; so the Go command's own lines in a
    failed fetch are escaped too. `Fetch` keeps the paths as the system gives them, since
    `internal/checks` imports `internal/tools`. A line break in that folder's name still splits
    the error's line in two; the second part prints indented, so it begins no line with
    `Result:`.

  A second sweep, for errors from the system whose text can name a path, found no further place
  that a repository can reach and that prints such an error unescaped. Two texts from outside
  gofloor are known to reach the output unescaped, neither of them the Go command's own output in
  plan 1's checks, and no file of a repository is known to reach either: the probe's stop when a
  toolchain could not be had (`internal/runner/runner.go`), which holds what `go version` printed
  and `os/exec`'s error, and the first line of a command that could not start or was stopped
  (`couldNotRun` in
  `internal/checks/check.go`, for `tidy`, `build` and `test`), which holds `os/exec`'s error. The
  environment can reach the first: with a `PATH` that begins with a folder whose name holds ESC
  and that holds a `go` that cannot be executed, the probe's stop printed a raw ESC, with exit
  code 2. The escaping is done place by place, so no other place is known; that none exists is
  not shown. Spec lines 323 to 325,
  1133 to 1135, 1167 to 1169, 1204 to 1206.

  **Decided on 2026-11-21, not built: one escape in `report`.** The maintainer took the controller's
  recommendation: `report` escapes every line it writes, in one place (`writeParts` in
  `internal/report/report.go`); a tab is kept as it is; the rule is the plain one of
  `strconv.IsPrint`. Its cost was named: ordinary spaces and joiners of other languages, such as a
  no-break space, U+3000 and U+200D, print escaped; a kinder rule was named as the alternative and
  not chosen. It is built as a small pull request of its own after this plan's pull request is
  merged and before plan 3. The escapes in the single places stay. It was built on 2026-11-22
  (section 7, rule 11 of the spec).

## Spec wording this plan assumes

The sentences the spec needed for the maintainer's yes. On 2026-11-20 the maintainer confirmed
every decision behind them but the last two texts of X18 in item 22, of which the maintainer was
told and did not object; the maintainer confirmed those two on 2026-11-21, and the spec says so
since `b430eac`. The items were written into the spec on 2026-11-21 in `270df82` and made exact the
same day in `8208d5c`, item 18 on 2026-11-20 in `7970aea`; the items stay here as the record of what
was asked. Where the spec says something else than an item's words because the code differs, the
item says so.

1. Section 8, the table's `checks` row (P1): "... `compromised` asks the package `osv`, which
   refreshes, reads and matches the OSV archive (section 6.4)", and a row `osv`: "The OSV archive
   for Go: its refresh, its reading and the matching of a module's dependencies". The spec says
   "asks the part `osv`", since its table names parts.
2. Lines 736 to 739 (P4), the two sentences from "gofloor keeps the archive's SHA-256" to "(section
   14, point 13).", replaced by: "Each run reads every record of the archive; nothing is kept between runs
   but the time of the last successful refresh, in a state file of gofloor's own in its cache folder
   (section 8). A refresh reads a downloaded archive through the one open temporary file before it
   renames it into place." The three sentences around them (lines 735 to 736, 739 to 740 and 740 to
   741) stay; the code builds them. Lines 746 to 748 lose "Whether the records ... is for the plan".
   The spec changed one of the three: "and the next run reads the archive again" became "and a later
   run may refresh again before a day has passed", as the code's own text says, since every run
   reads the archive. It also dropped the SHA-256 time beside the 158 ms, which section 16 keeps.
3. Section 14, point 8 (P2): "Accepted on 2026-11-19: at most once a day, counted from the last
   successful refresh, the one time the state file keeps." The spec keeps what was accepted on
   2026-11-19, at most once a day from a time that the state file keeps, and gives the count from
   the last successful refresh as confirmed by the maintainer on 2026-11-20, the day P2 was
   confirmed.
4. Lines 712 to 713 (P3): "A run that cannot open the archive it has refreshes it whatever the time,
   as for one that fails the reading. When that refresh does not replace it, the run reads it once
   more and uses it when that reading succeeds, and could not run when it does not; there is no
   other retry." (If another process removed the archive by then, the run has the archive's gap,
   X9.)
5. Lines 733 to 735 (P5): "After reading each record to its end gofloor compares its CRC-32 with the
   stated one, so a record that states 0 and has no data descriptor is checked too."
6. Lines 772 to 782 (P6, P7, P13): "An absent or `null` `id` cannot be decoded; an absent or
   `null` `aliases` is none. A `withdrawn` that is neither absent, `null` nor an RFC 3339 time is a
   record gofloor cannot read; a withdrawal dated later than the present counts. An absent, `null`
   or empty `affected` names no module; an entry with no `package`, or a `null` one, is ignored,
   and an entry that is not an object, `null` included, is a record gofloor cannot read. An
   `ecosystem`, or a Go entry's `name`, that is `null` is not a string. A key is matched to a
   field as `encoding/json` matches it, in any ASCII case and through U+017F and U+212A, except
   `withdrawn`, which counts only under its exact name; a field that gofloor reads and that more
   than one key of the record matches makes the record one gofloor cannot read." And in "Unknown
   values": "an entry whose `ranges` and `versions` are each absent, `null` or empty", and "a key
   given more than once inside a range or an event makes that range one gofloor cannot decode"
   (X1, X3). The spec says otherwise where the code differs. Inside a range only a `type` or
   `events` key given more than once makes the range one gofloor cannot decode; the item's words
   were as wide as the spec's first wording. A key given more than once inside an event makes it an
   event that does not hold exactly one of the four, as X1 says, not a range that cannot be decoded.
   For `withdrawn`, a key that matches it only in another case is not read as `withdrawn`, and the
   record counts as if it had none, while two keys that `encoding/json` matches to it still make the
   record one gofloor cannot read. In a record that counts, a key given more than once for the
   `package`, `ranges` or `versions` of any entry, or the `ecosystem` or `name` of any package,
   whatever its ecosystem, makes the record one gofloor cannot read too, also in an entry that is
   otherwise ignored (P13); the spec says so, and names that exception where it calls entries for
   other ecosystems ignored. It also says "withdraws the record" in place of "counts", and "or with
   a `null` one".
7. Section 7, rule 5, the `compromised` item (P8, P9): "... at the line of `go.mod` that requires
   it, or that replaces it ...; for an indirect requirement, one more line names `go mod why -m`."
   The spec says "when the covered version is an indirect requirement's", since the code gives no
   such line for a covered replacement (X12). It also says, as the code does, that the finding has
   the file alone when the line is not found (P8), that both lines are given when a `replace`
   applies to a covered required version, and that an unknown value for a dependency that the same
   record covers is not named (P18).
8. Lines 918 to 919 (P10): "The versions the report covers are its ranges' events and listed
   versions as the record gives them, or 'every version' for a range from `0` with no bound. A
   replacement's message advises only on its `replace` line."
9. Section 9.3 (P11): "A proof that resolves the `compromised` fixture's dependency skips where the
   toolchain under test cannot be reached from a module cache of the test's own." The spec also
   names the two cases in which the code skips: a toolchain that is neither the Go that runs the
   tests nor in the machine's module cache, and a system that refuses the symbolic link.
10. Section 7, a rule after rule 8 (P12): "Text that comes from outside gofloor, the `reason` of
    `floor.json` included, is printed with each character that is not printable, and each byte
    that is not valid UTF-8, escaped as Go quotes it."
11. Section 14, point 20 (P14): "When a `replace` with the required version and one with no version
    both name the module, only the first applies, as for the Go command." The spec says "only the
    one with the version applies", since the code prefers it in whichever order the lines come.
12. Line 825 (P15): "... says, under the check of each module ...".
13. Lines 887 to 891 (P16): "A requirement or a replacement whose version is not SemVer 2.0.0
    after its `v` is a `go.mod` that `compromised` could not read." The spec says that such a
    version makes the output of `go mod edit -json` one that `compromised` cannot read, and that the
    check could not run, as the code's text says; in the spec "a `go.mod` that cannot be read" is
    another error (4.4). It adds that the Go command itself refuses such a version in `go.mod`, or
    writes it in full (`v1.2` as `v1.2.0`), and that when it refuses one the check could not run
    too: `go mod edit -json` then exits with other than 0 (`couldNotRun`).
14. Line 729 (P17): "... which proxy the request used, as its scheme, host and port, ...".
15. Line 730 (Task 5's `TestTheClientTakesItsProxyFromTheEnvironment`; plan-2-review-trials.md,
    trial 8), in place of "Go ignores a proxy value that it cannot parse, with no error": "Go
    ignores some proxy values that it cannot parse and reads others as a proxy of another name; in
    both cases the run names the proxy the request used, or none."
16. Lines 783 to 788 (P18): "... an unknown value in the same record as an entry that covers the
    dependency is not named." The spec says "an unknown value for the dependency", since the code
    still names an unknown value of that record for another dependency.
17. Lines 742 to 743 (P19): "When a refresh finds the server's file equal to an archive that fails
    the reading, the check could not run and says so."
18. Lines 1068 to 1072 (P20): none, since the maintainer chose the second alternative on
    2026-11-20 and those lines were changed in `7970aea` to hold the sentence "The tests run with
    or without the setting, since only a failure of this check stops them.", which the code and
    the tests carry.
19. Lines 731 to 735 (X4, X5), after "checks only what Go's `archive/zip` checks while reading":
    "... and that the archive holds at least one member; a member, or the members together, larger
    than gofloor's limits fails the reading." The spec says "checks what Go's `archive/zip` checks",
    without "only", since the same bullet lists gofloor's own checks beside it.
20. Section 6.3, lines 652 to 653 (X11), in place of "A `reason` has at least one character that is
    not a space": "A `reason` has at least one character that can be seen: a letter, a number, a
    punctuation mark or a symbol, other than the ones gofloor knows to print blank." (X11 names
    those five; the list is not complete.)
21. Lines 816 to 818 (P21): the sentence ends at "if that refresh fails, the run has the archive's
    gap"; the clause "which the setting covers" is left out of the message. The spec adds "That
    message does not name the setting.", which the code's text bears out.
22. Section 7, the rule of item 10 (P12, X15): "... the `reason` of `floor.json`, every module
    path, skipped folder and finding path that the report writes itself, a skipped folder's reason,
    the text of a `go.mod` that cannot be read, the errors that stop a run, the `Reproduce:` line,
    a toolchain's refusal, the shuffle seed's error and the fetch's own error included ..." (X18).
    The rule does not yet cover the Go command's own output in plan 1's checks, which this wording
    leaves out for plan 3; no other text it does not cover that a repository can reach is known.
    The spec holds items 10 and 22 as section 7, rule 11, after rule 10, so that no rule is
    renumbered. Since the code does not escape them, the rule there also names what it does not
    cover: the Go command's own output in `tidy`, `build` and `test`, and the two texts that only
    the machine's environment is known to reach (X18). As the code does, it names Go's
    `strconv.IsPrint` as the rule of what is printable, says that a quote and a backslash are
    printed as they are (P12), gives the two forms that differ (each leading tab of an indented line
    that `go mod edit -json` printed, or of the fetch's own error, printed as two spaces, X14; the
    unknown word of section 4.2, quoted as Go quotes a string), and gives the cost of escaping the
    `Reproduce:` line (X18).

## Deferred to later plans

Every requirement of section 6.4, 6.3's `compromised` object and the parts of sections 4, 5, 7, 8,
9 and 12 that concern `compromised` are a task here, or a row below.

| Spec | Requirement | Owner | Seam in plan 2 |
| --- | --- | --- | --- |
| 6.4, 9.3 | The job against the live sources, with the real typosquat as a hand-written `go.mod` through `compromised` alone | Plan 4 | `invocation.archive`; `check compromised` needs no resolution |
| 14, point 17 | The README's section on the day the archive breaks, and on TLS roots behind a proxy that intercepts TLS | Plan 4 | |
| 9.2 | The generated ledger document and the row's evidence (run time on rollproof and the canary) | Plan 4 | The row `compromised` (Task 11) |
| 5, 7 | `lint`, `vulnerabilities`, suppressions and their count, `fix`, built tools | Plan 3 | |
| 7 | Example 3 as a whole real run, with `lint`, `vulnerabilities` and the suppressions line | Plan 3 | Task 8 reproduces it from stand-ins; Task 12 holds its `compromised` parts to it in a real run |
| 4.2, 10 | `init` | Plan 4 | |
| 9.4 | The proofs on macOS and Windows | Plan 4's jobs | Tests written portable; `ModuleProxy` names a link with `.exe` on Windows (not tried) |
| 9.5, 3 | The `compromised` line of section 7's first example timed on rollproof | Plan 4 | |
| 6.4, 15 | An exception for one record, with a reason | A later release | |
| 12 | A setting for the archive's address | When an adopter needs it | `invocation.archive` |

Plan 1's README, "Deferred to later plans", gives these rows to plan 2. Each is a task here:

| Plan 1 row | Task |
| --- | --- |
| 4.2, named `compromised`; a named `test` running it | 11 (`checks.All`; `Test.After` names it already) |
| 4.4, exit 2 for the OSV archive and `allow_unverified` | 9 (outcomes), 12 (proofs) |
| 5, `compromised` (all of 6.4) | 1 to 6, 9 |
| 5, rule 12, the failure itself and its message for code that already ran | 9 (block F), 12 (`TestACompromisedDependencyStopsTheTests`) |
| 5.1, the advisory-data gap for the OSV archive | 9, 12 (`TestTheArchivesGapIsNamed`) |
| 6.3, the `compromised` object | 7 |
| 6.4, all of it; the test cache folder and its name | 1 to 6, 9; 6 and 11 (`CacheFolder`, the harness) |
| 6.4, 7, `unverified`: the entry, `Result`'s field, the heading, `unverified.txt`, `TestTheSettingOnRun`, the `unverified` half of `TestHeadingsWithSeveralModules` | 8 |
| 6.4, `go mod edit -json` in `Plain` | 9 |
| 6.4, 9.3, a module cache of the fixture's own, the toolchain, read-only folders | 10 (`ModuleProxy`) |
| 7, rule 2, the pointer line and the line that the setting was not needed | 8 |
| 7, rule 5, the messages of `compromised` | 9 |
| 7, example 3 as a real run | 12 for `compromised`'s parts; the rest plan 3 (above) |
| 8, writes into the user's cache folder | 6, 11 |
| 9.2, the row of `compromised` | 11 |
| 9.3, the fixed archive and the provoked gap | 10, 12 |
| 14, points 8, 9, 20 | 6; 10; 9 |

## Task index

Read this file first, then the file of the task at hand. Tasks are done in order.

| File | Tasks | What |
| --- | --- | --- |
| `tasks-01-osv-versions.md` | 1, 2 | SemVer and its oracle; one entry against one version |
| `tasks-02-osv-archive.md` | 3, 4 | Records and the zip; the judgement of a module's dependencies |
| `tasks-03-osv-refresh.md` | 5, 6 | The state file, `x-goog-hash`, the client; the refresh and `Load` |
| `tasks-04-settings-report.md` | 7, 8 | `allow_unverified`; the report's new rules and expected outputs |
| `tasks-05-check.md` | 9 | The check `compromised` and its texts |
| `tasks-06-command-proofs.md` | 10, 11, 12 | The fixed records, the harmless dependency, the fixture and the module proxy; the command, the harness and the row; the proofs |

Twelve tasks in all. The task files keep their names: Task 10 was split in two after the plan's
review, and the proofs became Task 12, in the file that held Tasks 10 and 11.

## Self-Review

Run against the spec and the brief after the plan was written, and again after the revision that
followed its three reviews; each line is true of the plan as it stands.

1. **Spec coverage.** Every sentence of 6.4 is a task (the table above maps plan 1's rows; Task 12's
   table maps "Fixture" and 9.3 sentence by sentence), or a row of "Deferred"; 6.3's object is
   Task 7; 7's two new lines and heading are Task 8; the ledger row is Task 11.
2. **Step scan.** Code bodies appear only in tests, test data, the oracle's copy and the fixture;
   every implementation step gives a signature, a rule and its values, or the exact text.
3. **Type consistency.** `osv.Source`, `Loader`, `NewLoader`, `Load`, `Archive`, `State` and its four
   values, `Failure`, `Dep`, `Verdict`, `Covered`, `Report`, `Held`, `Judge`, `ValidVersion`; the unexported
   `version`, `parseVersion`, `compareVersions`, `coverage`, `cover`, `describe`, `record`, `goEntry`,
   `counted`, `readRecord`, `readArchive`, `readArchiveFile`, `clientOptions`, `withDefaults`,
   `newClient`, `crc32cOf`, `readState`, `writeState`, `due`, `refresh`; `floortest.Member`,
   `WriteArchive`, `CacheFolder`, `RefusingAddress`, `Records`, `ModuleProxy`;
   `checks.Compromised`, `Shared.OSV`, `Shared.FloorJSON`, `Result.Allowed`, `Result.HeldUp`,
   `Result.Unneeded`, `printable`; `repo.RequireLine`, `repo.ReplaceLine`, `opensBlock`;
   `settings.Policy.AllowUnverified`; `cmd/floor`'s `invocation`, `osvAddress`, `userAgent`,
   `cacheFolder` are spelled the same in every task that names them.
4. **Review Focus.** Five lines, each with a named test in the task that owns its code.
5. **Proportion.** Code blocks are most of the task files: the 107 hand-made ranges, the record
   table, the comparator's corpus, the expected outputs and the proofs carry the spec's and the
   trials' exact values.
6. **Interface comments.** Every Produces entry has one of at most six lines, and no canary is
   open: each comment the quality review named was rewritten by what its caller needs, or has a
   `Canary kept:` line under its module in "Alternatives considered".
7. **Tasks.** Twelve, each ending green under both toolchains with one commit.
