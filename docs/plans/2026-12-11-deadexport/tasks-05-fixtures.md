# Task 9: the fixtures of section 7.3 on gofloor's side

Read `README.md` first. Spec: section 7.3, whole, with its paragraph on the fixture with methods
that have type parameters; sections 3 and 4.2, item 3 (such a method rooted through its generic
function — superseded by V29 as replaced by D16), 4.3 (tag sets), 4.4 (the target), 4.5
(the builds the floor does not make, and the row of such a method), 4.6 (its limit), 5.1 (the note),
5.3 (suppressions), 5.5 (outcomes, and a module
that nothing can call into); D2, D5, D7, D8, D12; trials 3 and 9; the judge's T7, T8 and T9; the
review's F2 and the fold-in's runs (section 10). Choices V7, V13, V17, V22, V28, V29. Review Focus 4.

The fixtures of section 7.3 that one tag set's analysis decides are tests of the program's module
(tasks 3 to 5; V17); this task holds the rest. Each fixture is a module under `testdata/fixtures/`
with a `go.mod` of `go 1.26.0` and no dependency, but `deadexport-generic-methods`, whose `go.mod`
names `go 1.27.0` (V28). Each test copies its fixture with
`floortest.Fixture`, runs it with `runFloor`, the embedded ledger and `floortest.Env`, by
`check deadexport` unless the bullet below names another command, and asserts one outcome for every
job, since the analysis is the target's on every host (section 4.4); the test of
`deadexport-generic-methods` runs it under go1.27.4 on every proofs job, with `ToolProxy`'s environment,
and skips where the module cache holds no go1.27.4 (V28). Every count is exact, so that a
check that finds too much fails (section 7.3).

### Task 9: The fixtures of section 7.3

Spec: the bullets of section 7.3 on: a module whose only program is for Windows; a function behind
one tag whose only caller is behind another; a dead function of 5 branches beside `crap`; the tag
sets of trial 3; a caller in a file for another system, in a file that imports `"C"`, and in a
generator behind `//go:build ignore`; a module of internal packages alone; the suppressions that
silence nothing, and one with no reason; a module whose build fails; methods with type parameters.

**Files:**
- Create: `testdata/fixtures/deadexport-windows-only/` (the judge's T7: `internal/svc` with `Start`
  and `Stop`, called only from `cmd/tool/main_windows.go`)
- Create: `testdata/fixtures/deadexport-internal-only/` (internal packages, no program, no test)
- Create: `testdata/fixtures/deadexport-tag-sets/` (trial 3: the sets none and `e2e`)
- Create: `testdata/fixtures/deadexport-two-tags/` (the judge's T8: `F` behind `e2e`, a plain form
  behind `!e2e`, its only caller behind `cluster`)
- Create: `testdata/fixtures/deadexport-crap/` (the judge's T9: a dead exported function of 5
  branches under `internal/`, no test)
- Create: `testdata/fixtures/deadexport-other-builds/` (a caller in a file for Windows, one in a file
  that imports `"C"`, one in a generator behind `//go:build ignore`)
- Create: `testdata/fixtures/deadexport-suppress/` (a suppression at a function that is called, one
  at a line with no function, one at a function only some tag sets report, one with no reason at a
  dead function, and a dead function whose signature spans three lines, with a suppression at the end
  of its name's line and one at the end of its opening brace's line)
- Create: `testdata/fixtures/deadexport-generic-methods/` (section 7.3; V28: `go 1.27.0`; a public
  type's method with type parameters, the only caller of an internal function; an internal type
  handed out with such a method; such a method of a type that the program converts to an interface;
  a method with type parameters that a handed-out type promotes from an embedded `Gen[int]`; a
  function that nothing calls)
- Test: `cmd/floor/deadexport_rule_test.go`

**Interfaces:**
- Consumes: `runFloor`, `lastLine`, `ranAndPassed` (`run_test.go`, `proofs_test.go`); `lineOf`
  (`proofs_test.go`); `lineReads`, `filePos`, `crapGroup` (`crap_rule_test.go`); `sectionOf`
  (`crap_scope_test.go`); `builtTools` (`main_test.go`); `floortest.Fixture`, `floortest.Env`,
  `floortest.ToolProxy`; the row `deadexport` and its fixed texts (task 8).
- Produces: `func deadexportGroup(findings ...string) string`
  The group of the row deadexport as report prints it: its heading with the
  number of findings, the row's reason and fix, then one line for each finding,
  each written as filePos writes a file, two spaces, and the message.
- Produces: `func suppressAt(t *testing.T, dir, file string, lines ...int)`
  Appends " //nolint:deadexport // kept for a build this floor does not make"
  to each given line of file, a slash path in dir, in the copy the test owns.
- Produces: `const genericMethodsToolchain = "go1.27.4"`
  The 1.27 toolchain of the proofs' matrix, which every proofs job holds in
  its module cache: the release that deadexport-generic-methods, whose
  methods have type parameters, runs under on every proofs job (7.3; V28).
  It moves with the matrix, as crapReleases does.

**Delivers.** Task 9 delivers section 7.3's fixtures that need gofloor's side, each a test in
`deadexport_rule_test.go` that calls `t.Parallel()` first, but the one under go1.27.4 (V28). `deadexport-windows-only` exits 1 with
`Start` and `Stop` and the note `2 findings; 2 functions judged; no program, test or API that this
floor builds calls into this module (1 file not compiled for linux/amd64)`;
`deadexport-internal-only` fails with each of its functions and the same clause without a count of
files; `deadexport-tag-sets` gives exactly the function called by nothing and the dead function in
the file behind `e2e`; `deadexport-two-tags` gives one finding, `F` in the file behind `e2e`, and
with `suppressAt` on that line reads `ok` with no unused suppression; `deadexport-crap`, by
`check deadexport crap`, gives one finding of each check and prints `deadexport`'s section before
`crap`'s (D2, D12); `deadexport-other-builds` gives the three functions, and with `suppressAt` on each
reads `ok`; `deadexport-suppress`, by `check lint deadexport`, gives four findings of `nolintlint`
under `deadexport`, the three suppressions of section 7.3 that silence nothing and Review Focus 4's
at the opening brace's line, while its function, found at its name's line, is silenced by the
suppression there (`TestADeadexportSuppressionOnASignatureOfSeveralLines`), and the suppression
with no reason silences its function while `lint` reports that it gives no reason; and the
existing `build-compile`, by `check deadexport`, reads `deadexport` `not run` with the note
`the build failed`; and `deadexport-generic-methods`, under go1.27.4, exits 1 with exactly `Dead`
and the method with type parameters of the type converted to an interface, while the function that
only a public method with type parameters calls, such a method of an internal type the API hands
out, and such a method that a handed-out type promotes from an embedded `Gen[int]`, are not findings
(section 7.3; V28, V29). The task's report gives the wall time of `go test -count=1 ./cmd/floor` before and after
it, against the proofs' limit of fifteen minutes for a package's tests (Not tried).

**Before starting.** Every count, position and note below was read from the fixtures as step 3
gives them, each `go.mod` given `toolchain go1.27.4` as `floortest.Fixture` gives it (run on
2026-12-11; under gofloor's `toolchain` line since P1, `Fixture` gives `toolchain go1.27.5`, and no count,
position or note below depends on it): the judge's build of the prototype (`dx2 -roots=public -fix -anyrecv -link
-tags=<set> ./...`, `CGO_ENABLED=0`, once per set) printed each position below, and section 4.3's
form over its sets keeps exactly the findings below; today's floor (`8995ba6`) read `build ok` with
`tag sets: none; cluster; e2e` on `deadexport-two-tags`, `none; e2e` on `deadexport-tag-sets` and
`deadexport-suppress`, and `1 file` and `3 files not compiled for linux/amd64` on
`deadexport-windows-only` and `deadexport-other-builds`; its `check lint` on `deadexport-suppress`
found only the six comments, at 5:17, 8:36, 11:31, 14:34, 17:14 and 19:9, as naming no rule (task 8
makes `deadexport` one); its `check crap` on `deadexport-crap` gave `1 finding; 3 functions judged`
and Grade's message below. `deadexport-generic-methods`'s positions, its two findings and its
`build ok` under gofloor built by go1.26.7 are T9's, the extension by `Gen`, `Pick` and `Outer`
included (Run, 2026-12-12, with the review's `dx4` and `dx5` under go1.27.4, and by reader D); its count of judged functions is derived. Not run: the check `deadexport`
itself.

- [ ] **Step 1: Time the suite, then write the failing tests**

Run `time go test -count=1 ./cmd/floor` and keep the wall time (`time` is a keyword of bash and
fish). Then `cmd/floor/deadexport_rule_test.go`, package `main`, importing `fmt`, `os`,
`path/filepath`, `strings`, `testing`, `floortest` and `ledger`:

`func deadexportGroup(findings ...string) string`, with the Interfaces block's comment: the body
of `crapGroup` (`crap_rule_test.go`), for the row `deadexport`.

```go
// suppressAt appends " //nolint:deadexport // kept for a build this floor does not make" to each
// given line of file, a slash path in dir, in the copy the test owns.
func suppressAt(t *testing.T, dir, file string, lines ...int)

const (
	isDead           = " is dead: no program, test or exported API of this module reaches it"
	noRoot           = "; no program, test or API that this floor builds calls into this module"
	unusedDeadexport = "    %s  directive `//nolint:deadexport // %s` is unused for linter \"deadexport\"\n"
	deadNoReason     = "  suppression `//nolint:deadexport` gives no reason; the one form is //nolint:<rule> // <reason>, at the end of the line it is for\n"
)

// genericMethodsToolchain is the 1.27 toolchain of the proofs' matrix, which every proofs job holds
// in its module cache: the release that deadexport-generic-methods, whose methods have type
// parameters, runs under on every proofs job (7.3; V28). It moves with the matrix, as crapReleases
// does.
const genericMethodsToolchain = "go1.27.4"
```

`suppressAt` calls `t.Helper()` first, splits the file at `"\n"`, appends the text to each numbered
line (from 1), writes it back with mode `0o644`, and fails `t` on an error or a line past the end.

Each test below calls `t.Parallel()` first, copies its fixture into `dir` with `floortest.Fixture`,
runs `code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), <command>...)`, and fails
with `t.Fatalf("code %d, output:\n%s", code, out)` unless `code` is the exit given,
`lineReads(lineOf(out, "deadexport"), "deadexport", <outcome>, <note>)` holds and each item of
"Also" holds. In the table `F(p, l, n)` is `filePos(p, l, 6)+"  "+n+isDead`, a finding at a
function's name; `U(p, l, c, r)` is `fmt.Sprintf(unusedDeadexport, filePos(p, l, c), r)`; "the
group of" is `strings.Contains(out, "\n\ndeadexport"+deadexportGroup(...))`; `s` is
`"internal/s/s.go"`.

| Test | Fixture; command | Exit, outcome, note | Also |
| --- | --- | --- | --- |
| `TestDeadexportAModuleWhoseOnlyProgramIsForWindows` | `deadexport-windows-only`; `check deadexport` | 1, `FAIL`, `"2 findings; 2 functions judged"+noRoot+" (1 file not compiled for linux/amd64)"` | the group of `F("internal/svc/svc.go", 5, "Start")`, `F("internal/svc/svc.go", 8, "Stop")` |
| `TestDeadexportAModuleOfInternalPackagesAlone` | `deadexport-internal-only`; `check deadexport` | 1, `FAIL`, `"2 findings; 2 functions judged"+noRoot` | the group of `F("internal/store/store.go", 5, "Open")`, `F("internal/store/store.go", 8, "Size")` |
| `TestDeadexportTheTagSetsOfTrial3` | `deadexport-tag-sets`; `check deadexport` | 1, `FAIL`, `"2 findings; 5 functions judged"` | the group of `F("internal/lib/lib.go", 14, "Nothing")`, `F("internal/lib/tagged.go", 6, "TaggedDead")` |
| `TestDeadexportACallerBehindASecondTag` | `deadexport-two-tags`; `check deadexport`, then again after `suppressAt(t, dir, "internal/p/f_e2e.go", 6)` | 1, `FAIL`, `"1 finding; 2 functions judged"`; then 0, `ok`, `"2 functions judged"` | first the group of `F("internal/p/f_e2e.go", 6, "F")`; then no `"is unused for linter"` in `out` |
| `TestDeadexportComesBeforeCrap` | `deadexport-crap`; `check deadexport crap` | 1, `FAIL`, `"1 finding; 2 functions judged"` | `lineReads(lineOf(out, "crap"), "crap", "FAIL", "1 finding; 3 functions judged")`; the group of `F("internal/k/k.go", 8, "Grade")` found at a lower `strings.Index` than `"\n\ncrap"+crapGroup(filePos("internal/k/k.go", 8, 6)+"  Grade has 5 branches; tests run 0 of its 9 statements and must run at least 1")`, which is found; `"\nResult: FAIL (deadexport, crap)\n"`; `lastLine(out) == "Rerun one check: go tool floor check deadexport"` |
| `TestDeadexportCallersInBuildsTheFloorDoesNotMake` | `deadexport-other-builds`; `check deadexport`, then again after `suppressAt(t, dir, "internal/work/work.go", 8, 11, 14)` | 1, `FAIL`, `"3 findings; 4 functions judged"`; then 0, `ok`, `"4 functions judged"` | first the group of `F(w, 8, "ForWindows")`, `F(w, 11, "ForCgo")`, `F(w, 14, "ForGenerator")`, `w` the file; then `"\nSuppressions in this repo: 3\n  deadexport 3\n"` (5.3: the count lists the name) and `lastLine(out) == "Result: PASS"` |
| `TestDeadexportSuppressionsThatSilenceNothing` | `deadexport-suppress`; `check lint deadexport` | 1, `FAIL`, `"4 findings; 4 functions judged"` | `sectionOf(t, out, "deadexport")` holds `"\n  nolintlint (4): "` and `"\n"+U(s, 5, 17, "no function stands at this line")+U(s, 8, 36, "the program calls it")+U(s, 11, 31, "only one tag set reports it")+U(s, 19, 9, "at the opening brace, not at the name")`, and no `"\n  deadexport ("`; `lineReads(lineOf(out, "lint"), "lint", "FAIL", "1 finding")`; `sectionOf(t, out, "lint")` holds `"\n    "+filePos(s, 14, 34)+deadNoReason`; `"\nSuppressions in this repo: 6\n  deadexport 6\n"`; `"\nResult: FAIL (lint, deadexport)\n"`; neither `"NoReason"+isDead` nor `"Spread"+isDead` |
| `TestADeadexportSuppressionOnASignatureOfSeveralLines` (Review Focus 4) | `deadexport-suppress`; `check deadexport`, then again after ` //nolint:deadexport // kept for a build this floor does not make` is cut from `s` (`os.ReadFile`, `strings.Replace` once, `os.WriteFile`) | 1, `FAIL`, `"4 findings; 4 functions judged"`; then 1, `FAIL`, `"5 findings; 4 functions judged"` | both runs: `U(s, 19, 9, "at the opening brace, not at the name")`; the first: no `"Spread"+isDead`; the second: the group of `F(s, 17, "Spread")` |
| `TestDeadexportIsNotRunWhenTheBuildFails` | `build-compile`; `check deadexport` | 1, `not run`, `"the build failed"` | none |
| `TestDeadexportMethodsWithTypeParameters` (V28) | `deadexport-generic-methods`; `check deadexport`, as V28 runs it | 1, `FAIL`, `"2 findings; 5 functions judged"` (derived) | the group of `filePos("internal/k/k.go", 17, 14)+"  Shown.Never"+isDead`, `F("internal/k/k.go", 20, "Dead")`; `ranAndPassed(out, "build")`; `" · go1.27.4 · "` in the header; neither `"OnlyByGet"+isDead`, nor `"Box.Map"+isDead`, nor `"Gen.Pick"+isDead` (V29) |

`TestDeadexportMethodsWithTypeParameters` does not call `t.Parallel()`: it calls `builtTools(t)`,
then `t.Setenv("FLOOR_TEST_TOOLCHAIN", genericMethodsToolchain)`, before `floortest.Fixture`, and
runs with `floortest.Env(t, floortest.ToolProxy(t)...)` in place of `floortest.Env(t)` (V28). Its
comment says why, in one sentence each: `builtTools` first, so that the suite's one build of the
tools is the toolchain under test's; `t.Setenv`, so that the copy names go1.27.4 and go1.27.4 is
first on the `PATH`; `ToolProxy`, so that the check can build the program under go1.27.4 where the
suite built it under another release.

- [ ] **Step 2: Run them to see them fail**

Run: `go test -count=1 -run Deadexport ./cmd/floor`
Expected: FAIL. Every test but `TestDeadexportIsNotRunWhenTheBuildFails` stops in
`floortest.Fixture` with `stat .: no such file or directory` (that text run on 2026-12-11:
`os.CopyFS` from a missing folder, under go1.27.4); that one passes, since task 8 already stops
`deadexport` after a failed `build`.

- [ ] **Step 3: Create the eight fixtures**

Each `go.mod` holds `module <module>`, an empty line and `go 1.26.0`, but `go 1.27.0` in
`deadexport-generic-methods` (V28). Each Go file holds, in order:
its build line and an empty line, when the table gives one; a one-line package comment, in the first
file listed for a package other than `main`; the package clause; an empty line and the import of
the module's package it calls, when it calls one; then each function after an empty line, under a
one-line doc comment unless it is in package `main` or a test. The tests' positions follow.

| Fixture, module | Files and functions |
| --- | --- |
| `deadexport-windows-only`, `example.com/windowsonly` (the judge's T7, without `fmt`) | `internal/svc/svc.go`: `func Start() string { return "started" }`, `func Stop() string { return "stopped" }`; `cmd/tool/main_windows.go`: `func main() { println(svc.Start(), svc.Stop()) }` |
| `deadexport-internal-only`, `example.com/internalonly` | `internal/store/store.go`: `func Open() int { return Size() }`, `func Size() int { return 0 }` |
| `deadexport-tag-sets`, `example.com/tagsets` (trial 3) | `internal/lib/lib.go`: `func ByE2E() {}`, `func ByE2ETest() {}`, `func ByNotE2E() {}`, `func Nothing() {}`; `internal/lib/tagged.go`, `//go:build e2e`: `func TaggedDead() {}`; `internal/lib/lib_e2e_test.go`, `//go:build e2e`, importing `testing`: `func TestByE2ETest(*testing.T) { ByE2ETest() }`; `cmd/app/main.go`: `func main() {}`; `cmd/app/e2e.go`, `//go:build e2e`: `func init() { lib.ByE2E() }`; `cmd/app/note2e.go`, `//go:build !e2e`: `func init() { lib.ByNotE2E() }` |
| `deadexport-two-tags`, `example.com/twotags` (the judge's T8) | `internal/p/f_plain.go`, `//go:build !e2e`: `func F() string { return "plain" }`; `internal/p/f_e2e.go`, `//go:build e2e`: `func F() string { return "e2e" }`; `cmd/app/main.go`: `func main() {}`; `cmd/app/cluster.go`, `//go:build cluster`: `func init() { _ = p.F() }` |
| `deadexport-crap`, `example.com/deadexportcrap` (the judge's T9, without its test) | `internal/k/k.go`: `func Live(n int) int { return n + 1 }`, then `func Grade(n int) string` of four `if n > <90, 80, 70, 60> { return "<a, b, c, d>" }` and `return "f"`; `cmd/app/main.go`: `func main() { println(k.Live(1)) }` |
| `deadexport-other-builds`, `example.com/otherbuilds` | `internal/work/work.go`: `Live`, `ForWindows`, `ForCgo`, `ForGenerator`, each `func <name>() int { return <1, 2, 3, 4> }`; at the root `main.go`: `func main() { println(work.Live()) }`; `main_windows.go`: `func init() { println(work.ForWindows()) }`; `cgo.go`, `import "C"` and an empty line before its other import: `func init() { println(work.ForCgo()) }`; `gen.go`, `//go:build ignore`: `func main() { println(work.ForGenerator()) }` |
| `deadexport-suppress`, `example.com/deadexportsuppress` | `internal/s/s.go` below; `cmd/app/main.go`: `func main() { println(s.Called()) }`; `cmd/app/e2e.go`, `//go:build e2e`: `func init() { _ = s.ByE2E() }` |
| `deadexport-generic-methods`, `example.com/genericmethods` (the review's F2; T9) | `lib/lib.go` and `internal/k/k.go` below; `cmd/app/main.go`: `func main() { println(any(k.Shown{}) != nil) }`, a conversion to an interface in live code |

`deadexport-suppress/internal/s/s.go`, whose columns the tests name:

```go
// Package s holds suppressions of deadexport, four of which silence nothing.
package s

// Limit is a constant, at whose line no function stands.
const Limit = 4 //nolint:deadexport // no function stands at this line

// Called is called by the program.
func Called() int { return Limit } //nolint:deadexport // the program calls it

// ByE2E is called only from a file behind e2e, so the set none alone reports it.
func ByE2E() int { return 2 } //nolint:deadexport // only one tag set reports it

// NoReason is called by nothing.
func NoReason() int { return 3 } //nolint:deadexport

// Spread is called by nothing; gofumpt leaves its signature on three lines.
func Spread( //nolint:deadexport // kept for a build this floor does not make
	first, second int,
) int { //nolint:deadexport // at the opening brace, not at the name
	return first + second
}
```

`deadexport-generic-methods/lib/lib.go` and `deadexport-generic-methods/internal/k/k.go`, which
only go1.27 parses (V28), whose positions the test names. They are formatted by the gofmt of
go1.27.5, gofloor's toolchain; go1.26's refuses them, and no gate form and no job runs gofmt on
`testdata/fixtures` (Read, `.github/workflows/proofs.yml`, `gofmt -l cmd internal`):

```go
// Package lib is the API of the fixture with methods that have type parameters.
package lib

import "example.com/genericmethods/internal/k"

// Client is a public type with a method that has type parameters.
type Client struct{}

// Get is the only caller of k.OnlyByGet; only another module calls Get.
func (c *Client) Get[T any](v T) T { k.OnlyByGet(); return v }

// New hands out a *k.Box, whose method Map has type parameters.
func New() *k.Box { return &k.Box{} }

// Wrap hands out a *k.Outer, which embeds a k.Gen[int].
func Wrap() *k.Outer { return &k.Outer{} }
```

```go
// Package k holds the internal code of the fixture with methods that have type parameters.
package k

// OnlyByGet is called only by lib's Client.Get, a method with type parameters.
func OnlyByGet() {}

// Box is handed out by lib.New.
type Box struct{}

// Map is a method with type parameters that only another module calls.
func (b *Box) Map[T any](v T) T { return v }

// Shown is converted to an interface by the program.
type Shown struct{}

// Never is a method with type parameters that nothing calls.
func (Shown) Never[T any](v T) T { return v }

// Dead is called by nothing.
func Dead() {}

// Gen is a generic type with a method that has type parameters.
type Gen[T any] struct{}

// Pick is a method with type parameters that Outer promotes; only another module calls it.
func (Gen[T]) Pick[U any](u U) U { return u }

// Outer is handed out by lib.Wrap and embeds a Gen[int].
type Outer struct{ Gen[int] }
```

No fixture imports a standard package but the test of `deadexport-tag-sets`, so that each set's
run stays short (V21). No fixture needs a C compiler: `build` and `deadexport` analyse with cgo off,
and `test` runs on `deadexport-crap` alone.

- [ ] **Step 4: Run them to see them pass**

Run: `go test -count=1 -run Deadexport ./cmd/floor`
Expected: `ok  	github.com/nzneit/gofloor/cmd/floor`. A count or a position that differs from the table
is a finding to report, not a value to copy into the test. Then `time go test -count=1 ./cmd/floor`
again; the report gives both wall times against the fifteen minutes.

- [ ] **Step 5: The gate**

The gate of Global Constraints. Nothing under `deadexport/` changes, so the copy's command does not
run. Form 2 reads `deadexport ok` on both modules and `Suppressions in this repo: 2`: the fixtures
and their comments lie under `testdata`, which gofloor's own floor does not search (0.1 design,
section 5, rule 7); its `lint` holds the new test file to every row (`thelper`: `suppressAt` calls
`t.Helper()` first).

- [ ] **Step 6: Commit**

Message file: `Prove the check deadexport on the fixtures of section 7.3 that need gofloor's side`, a
blank line, then `Error surface: none added.`

```
git add cmd/floor/deadexport_rule_test.go testdata/fixtures/deadexport-windows-only testdata/fixtures/deadexport-internal-only testdata/fixtures/deadexport-tag-sets testdata/fixtures/deadexport-two-tags testdata/fixtures/deadexport-crap testdata/fixtures/deadexport-other-builds testdata/fixtures/deadexport-suppress testdata/fixtures/deadexport-generic-methods
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

Alternatives considered: n/a, no interface change in scope.
