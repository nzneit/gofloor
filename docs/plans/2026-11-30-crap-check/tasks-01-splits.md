# Tasks 1 to 7: the splits (stage 1)

Read `README.md` first, above all "The cycle of a split", "Branches (V1)" and "Coverage before
`crap` exists (V1)" under Global Constraints. Spec: section 8 (the table of gofloor's six refused
functions, the five to split, `main`, `run`, and `readFailures` and `PlanHost` left as they are);
section 3 ("Closures fold"; "From 30 branches the rule is a cap"); section 4.2; section 6.4 (`test`
"is still split, because the rule refuses it for its size"). Choices V1, V2.

Each task here changes no behaviour, edits no test file except task 6, and leaves every other
function of its file with its count. The seven can be done in any order; all come before task 18.

### Task 1: Split `coverRange`

Spec: section 8, first table row (`internal/osv/ranges.go`, 40 branches, 96.7%).

**Files:**
- Modify: `internal/osv/ranges.go`
- Test: `internal/osv/ranges_test.go` (unchanged)

**Interfaces:**
- Consumes: nothing.
- Produces: nothing that a later task reads; the function keeps its signature and comment, and
  its parts are unexported and named by this task.

**Before starting:** every test of `ranges_test.go` holds this task, through `cover`. The parts
read a range in today's order, so every input gives the same first `unknown` text.

- [ ] **Step 1: Before**

`go test ./internal/osv`: `ok`. V1's gocyclo without `-over 20` on `internal/osv/ranges.go`; keep
it: `coverRange` 40, `describe` 27, `cover` 20, `decodeEvent` 10, `decodeRange` 9,
`decodeList` 3, `versionText` 1.

- [ ] **Step 2: Cut `coverRange` into four parts, in `internal/osv/ranges.go`**

`coverRange` keeps its signature and comment and calls `rangeEvents` and `kindsText` (each on
`!ok`, `return unknown, text`), `sortEvents` (on a tie, `return unknown, tieText`), then
`return evaluateRange(events, limits, want), ""`. Each part follows it, unexported, with a comment:

- `rangeEvents(raw json.RawMessage) (events, limits []event, text string, ok bool)`: the events
  and, apart, the limits, or the first unknown text; today's statements from `decodeRange` to the
  end of the loop over `pairs`, without the three `has` flags.
- `kindsText(events []event) (text string, ok bool)`: the three flags, set in one loop over
  `events`, then today's two refusals, `noIntroducedText` and `fixedAndLastText`.
- `sortEvents(events []event) (tie bool)`: today's sort of `events` in place, then its loop that
  finds two events of different kinds at one version.
- `evaluateRange(events, limits []event, want version) coverage`: today's statements from
  `if len(limits) > 0` to the end.

- [ ] **Step 3: After, and the coverage check of V1**

`go test ./internal/osv`: `ok`; `git status --short` lists only `internal/osv/ranges.go`. gocyclo:
`rangeEvents` 16 (15 if today's two empty cases are merged), `evaluateRange` 13, `sortEvents` 10,
`kindsText` 8, `coverRange` 4, and every other function with step 1's count; with `-over 20` only
`describe` (27), exit 1 (`go run` adds `exit status 1`). V1's measuring form, then
`go tool cover -func=<scratch>/cover.out | grep osv/ranges.go`: at `948280b` all of `coverRange`
ran but the comparator's `return 0` and `return -1`, so `sortEvents` (10) must print above 41.5%
(about 82%); `rangeEvents` (16) above 62.0%, `evaluateRange` (13) above 53.5%, `kindsText` (8)
above 29.9%, each 100.0% by that profile; `coverRange` (4) at any figure.

- [ ] **Step 4: The gate, then the commit**

Forms 1 to 4; form 5 on `internal/osv/ranges.go` (only `describe` may print); form 6, first form.
Then `git add internal/osv/ranges.go` and Global Constraints' commit command with the message
`Split coverRange into the parts that read, check, sort and evaluate a range`, a blank line and
`Error surface: none added.` (the `ok` and `tie` results carry today's early returns).

### Task 2: Split `test`

Spec: section 8 (`internal/checks/gotest.go`, 37 branches, 100%); section 6.1 (the measuring run
reuses `decodeEvents`, `readFailures` and `judgeRun`, which stay as they are); section 6.4.

**Files:**
- Modify: `internal/checks/gotest.go`
- Test: `internal/checks/gotest_test.go` (unchanged)

**Interfaces:**
- Consumes: nothing.
- Produces: `func test(ctx context.Context, in Input) Result`
  Unchanged in what it does and in its comment: it plans the host, computes
  the seed, starts the runs, judges each alone and merges the readings into
  one result.
- Produces: `func raceDetector(ctx context.Context, in Input) (cc bool, noRace string)`
  cc reports whether the host has a working C compiler (Go.CCWorks); noRace is
  why the race detector cannot run on in.Host, "this platform has none" or
  "no working C compiler", and empty when it runs (0.1 design, 5, rule 6).
- Produces: `type testPlan struct { in Input; hp repo.HostPlan; cc bool; noRace string; seed int64 }`
  One run of test once its plan is made: the input, the host plan, whether
  the host has a working C compiler, why the race detector cannot run (empty
  when it runs), and the seed of 0.1 design 5, rule 11.
- Produces: `func seedError(hp repo.HostPlan, err error) Result`
  The error result of a seed that cannot be computed: noted for the plain run
  when there is no first run and the plain run would start, else for the first
  run; its text names the error, escaped (R8, point 4; X18).
- Produces: `func (p testPlan) withoutRuns() Result`
  The gap of a host on which no test run starts: the host gap and the gaps of
  the test files that no run reaches, with the note, and no race gap (R7).
- Produces: `func (p testPlan) startRuns(ctx context.Context) []testRun`
  Starts the first run when the host plan has packages, then the run without
  the race detector and cgo when Plain is not empty and the first run did not
  fail to run (R1, point 6); gives the runs started, in that order.
- Produces: `func (p testPlan) gaps(runs []testRun) (gap string, notBuilt int)`
  The gap of runs, the runs started: the race gap when the race detector
  cannot run, then, once a stream was read, the host gap and the gaps of the
  test files that no run reaches (Q1). notBuilt is the host gap's number; off
  the target it also counts the packages that failed to build (M3; R8, point
  7).
- Produces: `func (p testPlan) readings(runs []testRun) (all failures, second *Result)`
  The union of the readings of the runs that ran, and the result of the run
  without the race detector and cgo when it could not run, nil otherwise.
- Produces: `func (p testPlan) failedLines(runs []testRun, second *Result) []string`
  The lines of the FAIL group: for each run that ran with failures its lines,
  its Seed line and its Reproduce line; then, when the plain run could not
  run, the line naming it and its text (R1, point 6; R8, point 6).

**Before starting:** every test of `gotest_test.go` holds this task. `Test`, `testRun`,
`judgeRun`, `decodeEvents`, `readFailures`, `failures`, `reproduceLine` and `packageArg` do not
change here (task 17 reuses them, and changes `Test` and `reproduceLine`). Each comment inside
today's body moves with its statements.

- [ ] **Step 1: Before**

`go test ./internal/checks`: `ok`. V1's gocyclo without `-over 20` on `internal/checks/gotest.go`;
keep it: `test` 37, `readFailures` 29, `testNote` 12, `foreignBuild` 11, 18 more from 9 to 1.

- [ ] **Step 2: Cut `test` into the parts of the Interfaces block, in `internal/checks/gotest.go`**

Each part with its interface comment from the Interfaces block, after `test`, reads `p.in`, `p.hp`,
`p.cc`, `p.noRace` and `p.seed` for today's `in`, `hp`, `cc`, `noRace` and `seed`, and computes
`onTarget` and `module` as today's lines do.

- `raceDetector`: today's `cc := in.Go.CCWorks(ctx)` and the switch that sets `noRace`.
- `seedError`: the body of `if err != nil` after `repo.Seed`.
- `withoutRuns`: the note's literal, `notBuilt = len(p.hp.Left)`, the gap and the result of
  today's block `hp.Packages == 0 && len(hp.Plain) == 0`.
- `startRuns`: `onTarget`, `module`, `shuffle`, the first run's block and, when that run's
  `failed` is not nil, `return runs`; then the plain run's block.
- `gaps`: the closure's body; its comment from "Off the target" to "a failure" goes above
  `if !onTarget`.
- `readings`: the loop that fills `ran` and `second`, then `union(ran...)`.
- `failedLines`: today's FAIL block up to its result.
- `test` keeps: `raceDetector`, `repo.PlanHost`, the no-packages result, `repo.Seed` with
  `return seedError(hp, err)`, `p := testPlan{...}`, `return p.withoutRuns()` in its block,
  `runs := p.startRuns(ctx)`, today's early return when `len(runs) == 1 && runs[0].failed != nil`
  with `r.Gap, _ = p.gaps(runs)`, `p.gaps(runs)`, `p.readings(runs)`, the note's fields, and the
  choice among FAIL (`Lines: p.failedLines(runs, second)`), the plain run's error, gap and ok.
  `test` keeps its own `note` literal and `onTarget`; `withoutRuns` builds the same literal.
  With no first run, a plain run that could not run now leaves by the early return, with the
  result today's `second != nil` gives: `*second` with the same gap.

- [ ] **Step 3: After, and the coverage check of V1**

`go test ./internal/checks`: `ok`; `git status --short` lists only `internal/checks/gotest.go`.
gocyclo: `test` 14, `(testPlan).startRuns` 7, `(testPlan).gaps` 7, `(testPlan).failedLines` 6,
`raceDetector` 4, `seedError` 3, `(testPlan).readings` 3, `(testPlan).withoutRuns` 1, and every
other function with step 1's count; with `-over 20` only `readFailures` (29), exit 1. V1's
measuring form, then `go tool cover -func=<scratch>/cover.out | grep checks/gotest.go`: all of
`test` ran at `948280b` and every part holds paths tests take today, so each prints 100.0%. The
bounds: `test` (14) above 56.6%, `startRuns` and `gaps` (7) above 22.3%, `failedLines` (6) above
12.6%, the others (4 or fewer) at any figure.

- [ ] **Step 4: The gate, then the commit**

Forms 1 to 4; form 5 on `internal/checks/gotest.go` (only `readFailures` may print); form 6, first
form. Then `git add internal/checks/gotest.go` and Global Constraints' commit command with the
message `Split the check test into a plan and the parts that start, read and judge its runs`, a
blank line and `Error surface: none added.`

### Task 3: Split `DiscoverTags`

Spec: section 8 (`internal/repo/tags.go`, 34 branches, 98.5%; `PlanHost`, 29, does not change).

**Files:**
- Modify: `internal/repo/tags.go`
- Test: `internal/repo/tags_test.go` (unchanged)

**Interfaces:**
- Consumes: nothing.
- Produces: nothing that a later task reads; the function keeps its signature and comment, and
  its parts are unexported and named by this task.

**Before starting:** every test of `tags_test.go` holds this task. `PlanHost`, `readGoFiles`,
`smallestSet`, `discoveredIn` and the methods of `judge` do not change; task 8 adds
`TagPlan.Untagged`. Each comment inside today's body moves with its statements.

- [ ] **Step 1: Before**

`go test ./internal/repo`: `ok`. V1's gocyclo without `-over 20` on `internal/repo/tags.go`; keep
it: `DiscoverTags` 34, `PlanHost` 29, `fileConstraint` 20, 10 more from 11 to 1.

- [ ] **Step 2: Cut `DiscoverTags` into five parts, in `internal/repo/tags.go`**

`DiscoverTags` keeps its signature and comment: `readGoFiles`, `newJudge`, `discoveredTags`,
`candidateSets` (on an error, `return TagPlan{}, err`), `testTagsOf` (the same), `compiledSets`,
`plan := TagPlan{Sets: sets, TestTags: testTags}`, `plan.Compiles = compilesOf(sets, files, j)`,
today's count of `Uncompiled`. Each part follows it, unexported, with a comment of what it gives:

- `discoveredTags(files []*goFile, j judge) map[string]bool`: today's first loop (M5).
- `candidateSets(files []*goFile, discovered map[string]bool, j judge) (map[string][]string, error)`:
  the candidate sets by their text, or the cap's error; today's `candidates`, `seen`, second loop.
- `testTagsOf(files []*goFile, discovered map[string]bool, j judge) ([]string, error)`: the test
  tags sorted, nil when none, or the cap's error (which `candidateSets` gives first, as today);
  today's third loop, then the loop and `slices.Sort` that fill `plan.TestTags`.
- `compiledSets(files []*goFile, candidates map[string][]string, j judge) (sets [][]string, compiled []bool)`:
  the sets that compile some file, in the plan's order, `sets` nil when none, and whether some set
  compiles each file; today's loops that fill `compiled` and `kept`, the loop over `kept` and the
  sort.
- `compilesOf(sets [][]string, files []*goFile, j judge) map[string][]int`: `Compiles`, nil when
  no set compiles a file; today's loop over `plan.Sets`.

- [ ] **Step 3: After, and the coverage check of V1**

`go test ./internal/repo`: `ok`; `git status --short` lists only `internal/repo/tags.go`. gocyclo:
`testTagsOf` 9, `compiledSets` 9, `candidateSets` 8, `compilesOf` 6, `DiscoverTags` 5,
`discoveredTags` 4, and every other function with step 1's count; with `-over 20` only `PlanHost`
(29), exit 1. V1's measuring form, then
`go tool cover -func=<scratch>/cover.out | grep repo/tags.go`: at `948280b` all of `DiscoverTags`
ran but the test-tag loop's cap return, so `testTagsOf` (9) must print above 36.2% (about 93%);
`compiledSets` (9) above 36.2%, `candidateSets` (8) above 29.9% and `compilesOf` (6) above 12.6%,
each 100.0% by that profile; `DiscoverTags` (5) above 0% (93.8% by that profile: the return after
`testTagsOf` is the second statement no test runs); `discoveredTags` (4) at any figure.

- [ ] **Step 4: The gate, then the commit**

Forms 1 to 4; form 5 on `internal/repo/tags.go` (only `PlanHost` may print); form 6, first form.
Then `git add internal/repo/tags.go` and Global Constraints' commit command with the message
`Split DiscoverTags into the parts that find tags, sets, test tags and memberships`, a blank line
and `Error surface: none added.`

### Task 4: Split `lint`

Spec: section 8 (`internal/checks/lint.go`, 33 branches, 100%; refused only because closures
fold, section 3).

**Files:**
- Modify: `internal/checks/lint.go`
- Test: `internal/checks/lint_test.go`, `internal/checks/lint_internal_test.go` (unchanged)

**Interfaces:**
- Consumes: nothing.
- Produces: nothing that a later task reads; the function keeps its signature and comment, and
  its parts are unexported and named by this task.

**Before starting:** every test of `lint_test.go` and `lint_internal_test.go` holds this task.
The closures `note` and `add` count in `lint`'s branches; they become a function and a method.
`lintPrepare`, `readLintRun` and `suppressionMessage` do not change.

- [ ] **Step 1: Before**

`go test ./internal/checks`: `ok`. V1's gocyclo without `-over 20` on `internal/checks/lint.go`;
keep it: `lint` 33, `readLintRun` 15, `suppressionMessage` 13, `readLintDocument` 7,
`lintPrepare` 5, `moduleSlashPath` 4.

- [ ] **Step 2: Cut `lint` into parts, in `internal/checks/lint.go`**

Each part follows `lint`, unexported, with a one-line comment of what it gives; each comment
inside today's body moves with its statements. The file imports `internal/repo` for `TagPlan`.

- `lintNote(first, generated string) string`: the closure `note`.
- `type lintRuns struct`: what lint gathers from its runs; its fields `found`, `seen`, `read`,
  `reported`, `first` and `failed` are today's variables of those names, types and comments.
- `(r *lintRuns) add(rule string, f Finding)`: the closure `add` (5, rule 3).
- `lintRunSets(ctx context.Context, in Input, setup lintSetup) (runs *lintRuns, notHad []string, stop bool)`:
  `rules`, the maps and `read`, and today's loop over `in.Tags.Sets`; stop true, with the text
  `GoCommandText` gives the tool's error, where today's loop returns its error result.
- `(r *lintRuns) keepUnused(tags repo.TagPlan)`: today's loop over `reported` (W13, J10).
- `lintGroups(rows []ledger.Row, found map[string][]Finding) (groups []Group, count, fixable int)`:
  today's loop over the rows that builds the groups.
- `lint` keeps: `lintPrepare`, `generated`, `lintRunSets` and on its stop today's error result,
  `keepUnused(in.Tags)`, the loop over the scan's findings, `lintGroups`, the text of the runs
  that could not run, and the switch, each `note(x)` written `lintNote(x, generated)`.

- [ ] **Step 3: After, and the coverage check of V1**

`go test ./internal/checks`: `ok`; `git status --short` lists only `internal/checks/lint.go`.
gocyclo: `lintRunSets` 13, `lint` 10, `(*lintRuns).keepUnused` 6, `lintGroups` 5,
`(*lintRuns).add` 3, `lintNote` 2, and every other function with step 1's count; with `-over 20`
nothing, exit 0. V1's measuring form, then
`go tool cover -func=<scratch>/cover.out | grep checks/lint.go`: all of `lint` ran at `948280b`,
so each part prints 100.0%. The bounds: `lintRunSets` (13) above 53.5%, `lint` (10) above 41.5%,
`keepUnused` (6) above 12.6%, `lintGroups` (5) above 0%, the others at any figure.

- [ ] **Step 4: The gate, then the commit**

Forms 1 to 4; form 5 on `internal/checks/lint.go` (prints nothing); form 6, first form. Then
`git add internal/checks/lint.go` and Global Constraints' commit command with the message
`Split lint into its runs, its kept reports and its groups`, a blank line and
`Error surface: none added.`

### Task 5: Split `vulnDB`

Spec: section 8 (`internal/floortest/vulndb.go`, 31 branches, 89.3%; refused only because
closures fold, section 3). `floortest`'s files are not test files, so `crap` judges them.

**Files:**
- Modify: `internal/floortest/vulndb.go`
- Test: `internal/floortest/floortest_test.go` (unchanged)

**Interfaces:**
- Consumes: nothing.
- Produces: nothing that a later task reads; VulnDB and vulnDB keep their signatures and
  comments, and the parts are unexported and named by this task.

**Before starting:** `TestVulnDB`, `TestVulnDBRefusesAnIndexThatCouldHideAnAdvisory` (through a
recorder whose `Fatalf` ends its goroutine) and `cmd/floor`'s suite hold this task. Each part that
takes `tb` takes it first, calls `tb.Helper()` first (the lint row `thelper`) and keeps today's
`Fatal` and `Fatalf` calls and their formats. `RunTests` is untouched.

- [ ] **Step 1: Before**

`go test ./internal/floortest ./cmd/floor`: `ok` for both. V1's gocyclo without `-over 20` on
`internal/floortest/vulndb.go`; keep it: `vulnDB` 31, `versionBelow` 5, `VulnDB` 1.

- [ ] **Step 2: Cut `vulnDB` into parts, in `internal/floortest/vulndb.go`**

Each part follows `vulnDB`, unexported, with a one-line comment of what it gives; each comment
inside today's body moves with its statements. The reads, writes and checks keep today's order.

- `type indexVuln struct` and `type indexModule struct`: today's local `vuln` and `module`, with
  their comment and JSON tags, at the file's level; `indexModule.Vulns` is `[]indexVuln`.
- `type advisory struct`: today's anonymous type of `adv`, with its JSON tags.
- `advisoryNames(tb testing.TB, src string) []string`: the body of today's `if len(names) == 0`,
  which stays in `vulnDB` around the call.
- `writeFile(tb testing.TB, dir, name string, data []byte)`: the closure `write`.
- `readAdvisory(tb testing.TB, src, name string) (adv advisory, data []byte, modified time.Time)`:
  today's statements from `os.ReadFile` to the check of the id and the modified time.
- `highestFixes(tb testing.TB, name string, adv advisory) (order []string, fixed map[string]string)`:
  the modules adv names, in order, with the last fixed event of each; today's `order`, `fixed`
  and loop over `adv.Affected`, with its refusals.
- `marshalJSON(tb testing.TB, v any) []byte`: the closure `marshal`.
- `writeIndex(tb testing.TB, dir string, modules map[string]*indexModule, modified string)`:
  today's `index` loop, which keeps `index := []indexModule{}`, so that `index/modules.json` reads
  `[]` for an empty folder, and the writes of `index/modules.json` and `index/db.json`.
- `vulnDB` keeps: `tb.Helper()`, the names, `dir`, `modules`, `latest`, `latestText`, the loop over
  the names (`readAdvisory`, the latest time, `writeFile` of `ID/<id>.json`, `highestFixes`, the
  loop over `order`), `writeIndex`, and `filepath.Abs` with `FileURL`.

- [ ] **Step 3: After, and the coverage check of V1**

`go test ./internal/floortest ./cmd/floor`: `ok` for both; `git status --short` lists only
`internal/floortest/vulndb.go`. gocyclo: `highestFixes` 14, `vulnDB` 8, `readAdvisory` 5,
`versionBelow` 5, `advisoryNames` 3, `writeFile` 3, `marshalJSON` 2, `writeIndex` 2, `VulnDB` 1;
with `-over 20` nothing, exit 0. V1's measuring form, then
`go tool cover -func=<scratch>/cover.out | grep floortest/vulndb.go`: at `948280b` no test ran
eight `tb.Fatal` calls of `vulnDB` (a folder, file or JSON value that cannot be read or written,
an id or modified time that cannot be used). So `readAdvisory` (5; three of them) must print above
0%; `vulnDB` (8; the one after `filepath.Abs`) above 29.9%; `highestFixes` (14) above 56.6%,
100.0% by that profile; the others (3 or fewer) at any figure.

- [ ] **Step 4: The gate, then the commit**

Forms 1 to 4; form 5 on `internal/floortest/vulndb.go` (prints nothing); form 6, first form. Then
`git add internal/floortest/vulndb.go` and Global Constraints' commit command with the message
`Split the test helper vulnDB into the parts that read, check and write advisories`, a blank line
and `Error surface: none added.`

### Task 6: Move `main`'s body into `realMain`

Spec: section 8 ("`main` cannot be tested as it stands, because it exits on every path. It keeps
only the exit call, and its body moves into a function that tests call. Moving one branch into an
untested helper would also pass, and the design rules that out"); section 4.6 ("a `main` that
exits on every path, which no test can run").

**Files:**
- Modify: `cmd/floor/main.go`
- Test: `cmd/floor/run_test.go`

**Interfaces:**
- Consumes: nothing.
- Produces: `func main()`
  Runs realMain on the command line after the program's name and on standard
  output, and exits with its code; it holds no other statement (section 8).
- Produces: `func realMain(args []string, stdout io.Writer) int`
  main's whole work, for a test to call: the build's version, the folder the
  command runs in, the user's cache folder and the tools' folder, then run with
  args, the machine's environment, stdout, real processes, the public archive
  and database, and the real clock; returns run's exit code, or 2 after
  writing the error, escaped, when the folder it runs in cannot be read (P12).

**Before starting:** `realMain` holds every statement of today's `main` but the exit, in order,
with each comment, `args` for `os.Args[1:]`, `stdout` for `os.Stdout` and `return` for each
`os.Exit(...)`. The new test asserts only the exit code, the last line, which task 18's seventh
check leaves, and the folder it runs in.

- [ ] **Step 1: Before, and the failing test**

`go test ./cmd/floor`: `ok`. V1's gocyclo without `-over 20` on `cmd/floor/main.go`; keep it:
`main` 5, `cacheFolder` 3, `userAgent` 3, `toolsFolder` 1. Add to `cmd/floor/run_test.go`, which
imports `maps`, `slices`, `strings` and `floortest` and defines `lastLine`:

```go
// TestRealMainRunsTheCommandLine: realMain is main's work but the exit. Given the unknown command
// fx it returns 2 and ends its output with the Result line, which shows that its arguments reach
// run, that its output goes to stdout and that its exit code is run's; it writes nothing in the
// folder it runs in.
func TestRealMainRunsTheCommandLine(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	var out strings.Builder
	if code := realMain([]string{"fx"}, &out); code != 2 || lastLine(out.String()) != `Result: ERROR (unknown command "fx")` {
		t.Fatalf("code %d, output:\n%s", code, out.String())
	}
	if tree := floortest.Tree(t, dir); len(tree) != 1 {
		t.Errorf("realMain wrote in the folder it ran in: %q", slices.Sorted(maps.Keys(tree)))
	}
}
```

`go test -run TestRealMainRunsTheCommandLine ./cmd/floor`: the build fails with
`undefined: realMain`. The command line is refused before any check, so no process starts.

- [ ] **Step 2: Move the body, in `cmd/floor/main.go`**

`func main()` and `func realMain(args []string, stdout io.Writer) int`, each with its interface
comment from the Interfaces block; `main` is
`os.Exit(realMain(os.Args[1:], os.Stdout))`. The file imports `io`. The comment of `osvAddress`
that says "which main gives every run" names `realMain` in place of `main`.

- [ ] **Step 3: After, and the coverage check of V1**

`go test ./cmd/floor`: `ok`, `TestRealMainRunsTheCommandLine` included; `git status --short` lists
only `cmd/floor/main.go` and `cmd/floor/run_test.go`. gocyclo: `realMain` 5, `main` 1, and every
other function with step 1's count; with `-over 20` nothing, exit 0. V1's measuring form, then
`go tool cover -func=<scratch>/cover.out | grep floor/main.go`: `main` (1) prints 0.0% and scores
2; `realMain` (5) must print above 0%; the new test runs all of it but the return after `os.Getwd`
fails, where the user cache folder is found, the version line included (`go version -m` on a test
binary of this module printed `mod github.com/nzneit/gofloor (devel)`; run by this plan's writer).

- [ ] **Step 4: The gate, then the commit**

Forms 1 to 4; form 5 on `cmd/floor/main.go` (prints nothing); form 6, first form. Then
`git add cmd/floor/main.go cmd/floor/run_test.go` and Global Constraints' commit command with the
message `Move the body of main into realMain, which a test calls`, a blank line and
`Error surface: none added.`

### Task 7: Split `run`

Spec: section 8 ("`run` (`cmd/floor/run.go:83`) has 28 branches and gains code in this build, the
entry check and the count, so it is split first as well"). Task 19 adds to the parts fixed here.

**Files:**
- Modify: `cmd/floor/run.go`
- Test: `cmd/floor/run_test.go` and every other test file of `cmd/floor` (unchanged)

**Interfaces:**
- Consumes: nothing.
- Produces: `func run(ctx context.Context, inv invocation) int`
  Unchanged in what it does and in its comment: reads the command line, loads
  the repository, then gives init, fix or check to the parts below and returns
  the exit code; it keeps every stop that comes before a command's own work.
- Produces: `type command struct { name string; selected []checks.Check; strict bool }`
  What the command line asks for: name is "check", "fix" or "init"; selected
  is check's checks in run order, with the checks they need (checks.Select);
  strict is init's --profile strict.
- Produces: `func readCommandLine(inv invocation) (cmd command, code int, done bool)`
  Reads inv.args against the checks of inv.ledger (C14). done is true when it
  refused the command line, and then it has written report.WriteUsage's lines
  to inv.stdout and code is the exit code, 2; else cmd is what the line asks
  for.
- Produces: `func checkNames() []string`
  The names of checks.All(), in order, for the usage's line of valid checks.
- Produces: `func runInit(inv invocation, root *repo.Module, strict bool) int`
  The command init in the root module root: the git root, or the stop with
  exit code 2 when it cannot be found, then scaffold.Init and its lines.
- Produces: `func nestedFloorJSON(r *repo.Repo) string`
  The cause that stops check and fix when a module other than the root holds
  a floor.json, its path escaped; empty when none does (0.1 design, 5, rule 7).
- Produces: `func runFix(ctx context.Context, inv invocation, header report.Header, r *repo.Repo, policy settings.Policy) int`
  The command fix, once the settings are read and accepted: each check's Fix,
  every module, and WriteFix's lines and exit code.
- Produces: `func runCheck(ctx context.Context, inv invocation, header report.Header, r *repo.Repo, policy settings.Policy, selected []checks.Check) int`
  The command check, once the settings are read and accepted: the count of
  suppressions over every module, which stops the run on an error, then the
  runner and report.Write.

**Before starting:** every test of `cmd/floor` holds this task, those of `init_test.go` and
`fix_test.go` among them. `archiveSource`, `initCommandLine`, `shared` and `inCI` do not change.
Task 19 adds its entry check to `run` and its count and listing to `runCheck`.

- [ ] **Step 1: Before**

`go test ./cmd/floor`: `ok`. V1's gocyclo without `-over 20` on `cmd/floor/run.go`; keep it: `run`
28, `initCommandLine` 6, `inCI` 5, `archiveSource` 2, `shared` 1.

- [ ] **Step 2: Cut `run` into the parts of the Interfaces block, in `cmd/floor/run.go`**

Each part with its interface comment from the Interfaces block, after `run`; each comment inside
today's body moves with its statements; `w` and `l` become `inv.stdout` and `inv.ledger`, and
`root` is `r.Modules[0]`.

- `readCommandLine`: today's statements from the switch on the command line to the end of the
  block `if !fix && !initCmd`, `valid` from `checkNames()`; a refusal returns
  `command{}, report.WriteUsage(...), true`, the end `cmd, 0, false`, `cmd.name` the first word.
- `checkNames`: today's loop that fills `valid`.
- `runInit`: the body of today's `if initCmd` after the loading, `checkNames()` in its usage.
- `nestedFloorJSON`: today's loop over `r.Modules[1:]`, returning the cause it writes.
- `runFix`: the body of today's `if fix`.
- `runCheck`: today's statements from `counts` to the end.
- `run` keeps: `readCommandLine` with `if done { return code }`, the header, `repo.Load` and its
  stop, `root`, `runInit` when `cmd.name == "init"`, the header's toolchain, `settings.Load` and
  its stop, the profile, `report.WriteError(inv.stdout, header, cause)` when `nestedFloorJSON`
  gives a cause, then `runFix` when `cmd.name == "fix"`, else `runCheck` with `cmd.selected`.

- [ ] **Step 3: After, and the coverage check of V1**

`go test ./cmd/floor`: `ok`; `git status --short` lists only `cmd/floor/run.go`. gocyclo:
`readCommandLine` 15 (14 without today's `fix`, `initCmd` and `if !fix && !initCmd`), `run` 8,
`runCheck` 4, `runInit` 3, `nestedFloorJSON` 3, `checkNames` 2, `runFix` 1, and every other
function with step 1's count; with `-over 20` nothing, exit 0. V1's measuring form, then
`go tool cover -func=<scratch>/cover.out | grep floor/run.go`: at `948280b`
all of `run` ran but the return after a git root that cannot be found, now in `runInit` (3, at
any figure; about 83%). `readCommandLine` (15) must print above 59.5% and `run` (8) above 29.9%,
each 100.0% by that profile; the others (4 or fewer) at any figure.

- [ ] **Step 4: The gate, then the commit**

Forms 1 to 4; form 5 on `cmd/floor/run.go` (prints nothing); form 6, first form. Then
`git add cmd/floor/run.go` and Global Constraints' commit command with the message
`Split run into the command line, init, fix and check`, a blank line and
`Error surface: none added.`
