# Tasks 22 to 24: the evidence, the instruction file and README, and the 0.1 design

Read `README.md` first. Spec: section 7.1 (the evidence of the row); section 8 ("gofloor
suppresses none of them, and is counted again after the build"; "The evidence is that of section
7.1"; the release, outside this plan by ruling 6); section 9, whole; section 6.4 (the evidence
tests and the template). Choices V20 to V24, V31 and V32. Task 24's last step says when the plan
is done.

### Task 22: The evidence of the row

Spec: section 7.1 (findings as a lint row's, the `crap` line's time as the median of five runs, a
read sample of the first ten findings on each; rollproof as it is, 138 findings by the probe, and
with `"exempt": ["proofs"]`, 13); section 6.4 (`TestEvidenceFindings` runs `check lint` only;
`TestEvidenceTimes` would stop with "a run's summary has no crap line", since `checkSummaryLine`
knows six names; the template has no place for this row's findings, read sample and time);
section 9 (the template gains them); section 8 (gofloor counted again). Choices V22, V23, V24.

**Files:**
- Modify: `cmd/floor/evidence_test.go`, `docs/evidence/template.md`, `internal/ledger/ledger.json`
  (the cells of the row `crap`), `docs/ledger.md` (written again by its test with `-update`)

**Interfaces:**
- Consumes: `evidenceRepo`, `evidenceName`, `printTable`, `parseSummary`, `summaryCheck`,
  `lintRuleLine`, `lintFindLine`, `runFloorIn`, `testInvocation` (cmd/floor's evidence tests); the
  row `crap` (task 18); the listing (task 19).
- Produces: `var checkSummaryLine = regexp.MustCompile(…)`
  One check's line of the summary, as today, with crap among the seven names,
  so that TestEvidenceTimes reads the crap line and its time (6.4).
- Produces: `func TestEvidenceCrap(t *testing.T)`
  Behind the tag evidence: one run of check crap on the copy FLOOR_EVIDENCE_REPO
  names; per module the crap line's note, the findings of the rows crap and
  nolintlint under the check and their sum; then each module's first ten
  findings as file:line and message, for the read sample (7.1; V24).

**Before starting:** the file builds only under `-tags evidence`, which `go test ./...` and
`go vet ./...` leave out and the own floor's `build` and `lint` set (0.1 design, section 5, rule
4). Task 22 runs after task 21, so that step 9's suite time counts the fixtures of tasks 20 and
21. `<clones>` is the folder that holds gofloor's main checkout (`/home/nn/Projects` on the
maintainer's machine), so `<clones>/rollproof` and `<clones>/gh-actions-lock` are V23's clones;
`<scratch>` and `<module cache>` are the gate's, `<scratch>` one where the pinned tools' modules
were fetched (`builtTools` builds from it). Runs on a copy start with `env GOTOOLCHAIN=go1.27.3`:
in a test process of go1.27.4, whose `go` is first on `PATH`, a child's `GOTOOLCHAIN=go1.27.3`
under `GOPROXY=off` stops with `go: download go1.27.3 for linux/amd64: toolchain not available`;
under go1.27.3, the machine's `go`, it runs (tried by the plan's author on 2026-11-30). A second
file of the tag, `cmd/floor/evidence_unix_test.go` (tags `evidence && unix`), holds
`TestEvidenceEachCheck`, which loops over `checks.All()`: from task 18 it runs `crap` too, and it
cannot read that line until step 2 widens `checkSummaryLine`. This task changes nothing in that
file.

- [ ] **Step 1: The run before the change**

Run: `go test -tags evidence -count=1 -run '^TestEvidence(Crap|Times)$' -v ./cmd/floor`. Expected
(run by the plan's author at `948280b`): only `--- SKIP: TestEvidenceTimes`, with
`FLOOR_EVIDENCE_REPO is not set: name the folder of the copy of the repository to measure`.

- [ ] **Step 2: `var checkSummaryLine = regexp.MustCompile(…)` in `cmd/floor/evidence_test.go`**

With its interface comment from the Interfaces block, the expression
`^(tidy|compromised|build|lint|vulnerabilities|test|crap) +(ok|FAIL|gap|not run|error|unverified) +([0-9]+\.[0-9]) s(?:   (.*))?$`;
`summaryLineStart`, `headingLine` and `lintSectionEnder` gain `|crap` after `test` alike.

- [ ] **Step 3: `func TestEvidenceCrap(t *testing.T)` in `cmd/floor/evidence_test.go`**

With its interface comment from the Interfaces block, after `TestEvidenceFindings`: `evidenceRepo`,
`evidenceName`, `repo.Load`, then one `runFloorIn(t, t.TempDir(), dir, ledger.Embedded(),
floortest.Env(t), "check", "crap")`. It reads each module's `crap` line from `parseSummary` (the
note is group 4 of `checkSummaryLine` applied to the `line` of its `summaryCheck`, which holds no
note), and its section, from the heading `crap` (one module) or `crap · <module>` to the first
line neither empty nor indented: a line `lintRuleLine` matches begins its rule's group with its
count, one `lintFindLine` matches is a finding of it, `    Why: `, `    Fix: ` and six-space lines
are none, and the first two-space line `lintRuleLine` does not match begins the check's `Text` (gap
lines, the failed-run block), read no further. It fails, with the line or both numbers, on a
module with no `crap` line or one not `ok`, `FAIL` or `gap`; a rule but `crap` and `nolintlint`, or
another line; a group whose count differs from its findings; a module whose groups do not sum to
its note's `<n> findings` (`1 finding`; 0 if the note does not begin so). It prints with
`printTable`, modules in `repo.Load`'s order:

| Title | Header | Rows |
| --- | --- | --- |
| `### <name>: findings of crap by module` | `Rule`, each module's path, `Sum` | `crap`, `nolintlint`, `Total` (the note's count) |
| `### <name>: the crap line of each module` | `Module`, `Outcome`, `Note` | one for each module, the note as printed |
| `### <name>: first ten findings of crap` | `Module`, `File:line`, `Message` | each module's first ten of the group `crap`, in the order printed, `File:line` as `TestEvidenceFindings` writes it |

- [ ] **Step 4: The runs that show them skip, and one on the row's fixture**

Step 1's command: `--- SKIP: TestEvidenceCrap` and `--- SKIP: TestEvidenceTimes`, each with its
sentence, then `PASS`; after `env FLOOR_EVIDENCE_REPO=.`, both skip with
`FLOOR_EVIDENCE_NAME is not set: name the copy for the output`; `go vet -tags evidence ./cmd/floor`
prints nothing.

Then the parser once, on the row's own fixture, before the long runs of step 7. From gofloor's
repository root:

```
mkdir -p <scratch>/copies <scratch>/tmp
cp -R testdata/fixtures/crap <scratch>/copies/crap-fixture
env GOTOOLCHAIN=go1.27.3 go mod edit -toolchain=go1.27.3 <scratch>/copies/crap-fixture/go.mod
env GOTOOLCHAIN=go1.27.3 XDG_CACHE_HOME=<scratch>/cache GOMODCACHE=<scratch>/mod GOPROXY=file://<module cache>/cache/download GOSUMDB=off TMPDIR=<scratch>/tmp FLOOR_EVIDENCE_REPO=<scratch>/copies/crap-fixture FLOOR_EVIDENCE_NAME=crap-fixture go test -tags evidence -count=1 -run '^TestEvidenceCrap$' -v ./cmd/floor
```

Expected: `--- PASS: TestEvidenceCrap` and `ok`, and between `=== RUN   TestEvidenceCrap` and that
line these three tables, one function refused and no suppression (task 18's fixture, whose module
has one package and two functions judged):

```
### crap-fixture: findings of crap by module
| Rule | . | Sum |
| --- | --- | --- |
| crap | 1 | 1 |
| nolintlint | 0 | 0 |
| Total | 1 | 1 |
### crap-fixture: the crap line of each module
| Module | Outcome | Note |
| --- | --- | --- |
| . | FAIL | 1 finding; 2 functions judged |
### crap-fixture: first ten findings of crap
| Module | File:line | Message |
| --- | --- | --- |
| . | branchy/branchy.go:5 | Untested has 6 branches; tests run 0 of its 11 statements and must run at least 2 |
```

This expected output is derived from step 3 and task 18's fixture and was not run when the plan was
written. A difference is a fault of the test or of this expectation: find which before step 6.

- [ ] **Step 5: The template's places for the row**

In `docs/evidence/template.md`, at the end of "## Findings before and after": "For the row `crap`,
on each module of the first adopter and their sum, and on the canary: its findings and the read
sample of its first ten, the number read and the number that name a function where tests or a
split are the right answer; from `TestEvidenceCrap`. `fix` repairs nothing for it." At the end of
"### Wall time and CPU time of each check": "The `crap` line's time is its measuring run's, which
adds 71 to 95% to the test time of `test` as released (`docs/specs/2026-11-29-crap-check-design.md`,
section 3), outside the 20% rule; the release explains it."

- [ ] **Step 6: Make the three copies, and their modules in the scratch module cache**

From gofloor's repository root; nothing is written in either clone. Both commits are on their
clone's `main`, neither holds a `floor.json`, and the machine's module cache holds the zip of each
module their `go.mod` files require (read by the plan's author with `git -C` and by file name):

```
mkdir -p <scratch>/copies <scratch>/tmp <scratch>/evidence
git clone <clones>/rollproof <scratch>/copies/rollproof
git -C <scratch>/copies/rollproof checkout --detach f4fdd61
env GOTOOLCHAIN=go1.27.3 go mod edit -toolchain=go1.27.3 <scratch>/copies/rollproof/go.mod
env GOTOOLCHAIN=go1.27.3 go mod edit -toolchain=go1.27.3 <scratch>/copies/rollproof/proofs/go.mod
cp -R <scratch>/copies/rollproof <scratch>/copies/rollproof-exempt
printf '%s\n' '{"crap": {"exempt": ["proofs"], "reason": "Programs run by hand against a cluster."}}' > <scratch>/copies/rollproof-exempt/floor.json
git clone <clones>/gh-actions-lock <scratch>/copies/gh-actions-lock
git -C <scratch>/copies/gh-actions-lock checkout --detach 90ae563599cf303ff91eb5b46277ff04f5d2b4fc
env GOTOOLCHAIN=go1.27.3 go mod edit -toolchain=go1.27.3 <scratch>/copies/gh-actions-lock/go.mod
env GOTOOLCHAIN=go1.27.3 XDG_CACHE_HOME=<scratch>/cache GOMODCACHE=<scratch>/mod GOPROXY=file://<module cache>/cache/download GOSUMDB=off go mod download -C <scratch>/copies/rollproof
env GOTOOLCHAIN=go1.27.3 XDG_CACHE_HOME=<scratch>/cache GOMODCACHE=<scratch>/mod GOPROXY=file://<module cache>/cache/download GOSUMDB=off go mod download -C <scratch>/copies/rollproof/proofs
env GOTOOLCHAIN=go1.27.3 XDG_CACHE_HOME=<scratch>/cache GOMODCACHE=<scratch>/mod GOPROXY=file://<module cache>/cache/download GOSUMDB=off go mod download -C <scratch>/copies/gh-actions-lock
```

`go mod edit` writes `toolchain go1.27.3` after the `go` line, `printf` the same bytes in bash and
fish, `go mod download -C` reads that folder's `go.mod` (each tried by the plan's author); the last
three fill `<scratch>/mod`, as `floortest.Env` gives the tests `GOPROXY=off`. Expected, as tried
on the machine that wrote this plan on 2026-11-30: exit 0 for each command but the last; then
`git -C <scratch>/copies/<copy> status --short`, for each of the three copies, lists ` M go.mod`
and ` M proofs/go.mod` for `rollproof`, those two and `?? floor.json` for `rollproof-exempt`, and
` M go.mod` for `gh-actions-lock`, no more. The last command exited 1 there: `go mod download`
loads the whole module graph, `github.com/mattn/go-colorable@v0.1.13` requires
`github.com/mattn/go-isatty@v0.0.16`, and the machine's module cache lacks that version's `.mod`
file. gofloor's own fetch runs the same command (`tools.Go.Fetch`), so `check` cannot run on the
canary with no network while that file is missing; filling the cache another way would not help.
Do not reach the network for it without the maintainer's word (README, "Not tried"). On a
missing module, that repository's cells keep V23's sentence, cause
`a module that <name> needs is not in the machine's module cache`; step 7 skips its copies.

- [ ] **Step 7: Run the two tests on each copy**

For `<copy>`/`<name>` `rollproof`/`rollproof`, `rollproof-exempt`/`rollproof-exempt` and
`gh-actions-lock`/`github/gh-actions-lock`, these two:

```
env GOTOOLCHAIN=go1.27.3 XDG_CACHE_HOME=<scratch>/cache GOMODCACHE=<scratch>/mod GOPROXY=file://<module cache>/cache/download GOSUMDB=off TMPDIR=<scratch>/tmp FLOOR_EVIDENCE_REPO=<scratch>/copies/<copy> FLOOR_EVIDENCE_NAME=<name> go test -tags evidence -count=1 -timeout 60m -run '^TestEvidenceCrap$' -v ./cmd/floor > <scratch>/evidence/<copy>-crap.txt
env GOTOOLCHAIN=go1.27.3 XDG_CACHE_HOME=<scratch>/cache GOMODCACHE=<scratch>/mod GOPROXY=file://<module cache>/cache/download GOSUMDB=off TMPDIR=<scratch>/tmp FLOOR_EVIDENCE_REPO=<scratch>/copies/<copy> FLOOR_EVIDENCE_NAME=<name> go test -tags evidence -count=1 -timeout 60m -run '^TestEvidenceTimes$' -v ./cmd/floor > <scratch>/evidence/<copy>-times.txt
```

`-timeout 60m`: `TestEvidenceTimes` runs `check` six times, each with `test` and the measuring run
(42.6 s and 39.1 s on rollproof, section 3); `go test` stops at ten minutes (section 12). Expected:
`PASS`, `ok`; the probe gave 138 findings (13 in `.`, 125 in `proofs`), 13 (`proofs` `ok`,
`0 functions judged, 354 exempt`) and 26 (section 3; trial 23); a count unlike it fails nothing. A
`test` that fails leaves `crap` `not run`, which fails the run: those cells keep V23's sentence.

- [ ] **Step 8: Write the cells of the row `crap`**

In `internal/ledger/ledger.json`, the row `crap`'s `evidence` (commits and toolchain lines are task
18's): `date` the day of step 7; each repository's cells from its step 7 files (rollproof's as is):

| Cell | Value |
| --- | --- |
| `findings` | `{"number": n}`: the `Sum` of the row `crap` of `findings of crap by module` |
| `read_sample` | `{"read": r, "would_fix": w}` by V22: `r` the rows read of `first ten findings of crap`, its first ten in the order printed (the root module's first), or all when fewer; `w` those whose function a test or a split should clear rather than a suppression, judged by reading each function at its line in the copy |
| `time` | `{"number": m}`: the sum of `Milliseconds` over the rows whose `Check` is `crap` in `time of each check, the median of five runs after one warming run` (the ledger document: a repository's time is the sum over its modules) |

A cell not measured holds `{"not_measured": "not measured: <cause>"}` (V23). Then
`go test ./internal/ledger -run TestTheDocumentMatchesTheLedger -update`, then the package's tests.

- [ ] **Step 9: The gate, and gofloor counted again**

The gate of Global Constraints: forms 1 to 4, form 1 as `time go test -count=1 ./...` (`time` is a
keyword of bash and fish); form 5 on no file; form 6 in its second form: `crap ok`, no `crap` under
`Suppressions in this repo: 2` (section 8), `Result: PASS with gaps (compromised)` (`Result: PASS`
where the archive can be downloaded). Keep its `crap` line, form 1's wall time and `cmd/floor`'s
time; `cmd/floor`'s time above 13 minutes (the proofs job's limit is 15 a package), or form 1's
wall time above 10 minutes (its limit is 20 the job), goes into the report; no workflow changes.

- [ ] **Step 10: Commit**

Message file: `Measure the row crap on rollproof and the canary`, a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| A missing FLOOR_EVIDENCE_REPO or FLOOR_EVIDENCE_NAME | expose | the test skips and names the variable | step 4's runs |
| A module with no crap line, or one not run or an error | expose | the test fails with the line: no number to read | `TestEvidenceCrap` |
| A crap section's line of an unknown shape, or a rule but crap and nolintlint | expose | the test fails with the line | `TestEvidenceCrap` |
| A group's count, or the note's, that the findings printed do not bear out | expose | the test fails with both numbers | `TestEvidenceCrap` |
| A cell that cannot be measured | mask | the cell holds V23's sentence, which the document prints | `TestEveryRowHasEvidence` |

Handlers callers must write: 0
```

then each copy's findings by module beside the probe's, the `crap` time beside section 3's N wall
time (39.1 s rollproof, 2.8 s canary), the read samples, each cell not measured with its cause, and
step 9's line and times. The report names each cell not measured and what the maintainer runs for
it: steps 6 and 7 on that copy, with the network only on the maintainer's word.

```
git add cmd/floor/evidence_test.go docs/evidence/template.md internal/ledger/ledger.json docs/ledger.md
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 23: The instruction file and the README

Spec: section 9, "Section 10" (the item; `init` never overwrites a file, so an adopter of 0.1 does
not get it; gofloor's own repository holds no `AGENTS.md`), and its paragraph on the README
("seven checks where it says six", `crap` in its table, `crap.exempt` under the settings, one line
on the suppression). Choice V21.

**Files:**
- Modify: `internal/scaffold/texts.go`, `README.md`
- Test: `internal/scaffold/scaffold_test.go`

**Interfaces:**
- Consumes: the row `crap` (task 18).
- Produces: `const AgentsMD string`
  The instruction file init writes: the text of 0.1 with the item of the Fixed
  texts as its last item, each line as given (section 9; V21).

- [ ] **Step 1: The failing test, in `internal/scaffold/scaffold_test.go`**

```go
// TestTheInstructionFileNamesCrap: the item of the check crap is the
// instruction file's last, each line as section 9 gives it (V21).
func TestTheInstructionFileNamesCrap(t *testing.T) {
	const tail = "  code to fix it. Report the output.\n" +
		"- `crap` names a function with too many branches for the share of it that tests\n" +
		"  run. Add tests that run those branches and check their results, or split the\n" +
		"  function. From 30 branches, split it.\n"
	if !strings.HasSuffix(AgentsMD, tail) {
		t.Errorf("AgentsMD does not end with the item of crap after its last item:\n%s", AgentsMD)
	}
}
```

- [ ] **Step 2: Run it to see it fail**

Run: `go test ./internal/scaffold -run '^TestTheInstructionFileNamesCrap$'`. Expected: `FAIL`, with
`AgentsMD does not end with the item of crap after its last item:` and the file's ten lines.

- [ ] **Step 3: `const AgentsMD string` in `internal/scaffold/texts.go`**

With its interface comment from the Interfaces block, above `AgentsMD` in the `const` block: the
item's three lines join the sum after `"  code to fix it. Report the output.\n"`, one string each.
No other Go file holds the text (`grep`), and nothing else in `internal/scaffold` changes (5.5).

- [ ] **Step 4: Run them to see them pass**

Run: `go test ./internal/scaffold ./cmd/floor -run 'TestTheInstructionFileNamesCrap|TestInit'`:
`ok` for both (`TestInitWritesEveryFile` and `cmd/floor/init_test.go` compare with `AgentsMD`).

- [ ] **Step 5: The README**

Four edits of `README.md`, from 145 lines to 150 (plan 4's Z18: at most 150; `wc -l README.md`),
the added lines but the table row within 100 columns (measured by the plan's author): `six checks`
becomes `seven checks`; after the row of `test`, the row
`` | `crap` | No function scores 30 or higher by the published CRAP formula, from its branches and the share of its statements that a test run of gofloor's own ran; from 30 branches no test clears a function, only a split. | ``;
and these two:

1. The two lines that begin `The rules behind the checks` become:
   ```
   The rules behind the checks, with their numbers on real repositories, are in
   [`docs/ledger.md`](docs/ledger.md). A finding of `crap` is silenced by `//nolint:crap // <reason>`
   at the end of the line the finding names.
   ```
2. After the bullet of `compromised.allow_unverified`:
   ```
   - `crap.exempt` lists folders, from the root module's folder, whose functions `crap` does not judge.
     It needs a `reason`, and every run of `check` that reaches the checks lists each folder with its
     number of functions.
   ```

- [ ] **Step 6: The gate**

The gate of Global Constraints, forms 1 to 4; form 5 on `internal/scaffold/texts.go`, whose
functions have 3 branches at most (read, not run), so it prints nothing; form 6 as in task 22's
step 9.

- [ ] **Step 7: Commit**

Message file: `Name crap in the instruction file and the README`; body `Error surface: none added.`

```
git add internal/scaffold/texts.go internal/scaffold/scaffold_test.go README.md
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 24: The 0.1 design's places

Spec: section 9, every bullet, and its opening: "The 0.1 design is edited in the build, and an
independent reader checks the edits. Each changed point gets a dated paragraph at the end of the
0.1 design's section 2, where later decisions amend the points, and a dated sentence in its
status, whose statement 'The release is not built' is out of date. The 0.1 text as released stays
readable at the tag `v0.1.0`."

**Files:**
- Modify: `docs/specs/2026-11-18-gofloor-design.md`

**Interfaces:**
- Consumes: the built behaviour of tasks 1 to 23, as the commits on the branch hold it.
- Produces: nothing that code reads.

**Before starting:** each edit says what changed and points to the spec as "the crap design,
section <n>", a name step 1 defines, without the spec's reasoning. Section 2's points stay as the
maintainer answered them, as the 0.1 design keeps them ("the end of section 2 records the rulings
that amend its points", its status; V31): step 1 amends points 2, 6, 7, 8, 9 and 11. Section 15
stays (section 9). `<date>` is the day of the commit; the tag `v0.1.0` is at `c27e2c3`
(`git rev-list -n1 v0.1.0` prints `c27e2c39d60a3dbd74cdefc857eaf82663e2ef49`).

- [ ] **Step 1: The dated paragraph at the end of section 2**

After the paragraph `On 2026-11-27 the maintainer confirmed ...`, before `A limit stated plainly`:

```
On <date> the check `crap` was built, as `docs/specs/2026-11-29-crap-check-design.md` designs it
(called the crap design here), which the maintainer approved on 2026-11-29. It amends six points.
Points 2 and 7: `crap` is one more check whose answer can change while the code does not, since a
function whose path depends on map order, scheduling, the time or randomness can run a different
number of statements on each run (the crap design, section 4.6 and trial 24); the maintainer
accepted that (its section 2, ruling 5). Point 6: the check still covers every module, but
`floor.json` can exempt a folder from `crap`; that is looser than the file of exempted old findings,
which freezes old findings, where an exempt folder also takes in every new function (its section
5.4). Point 8: `crap.exempt` is a setting with a reason that moves what one rule judges, added
because the first adopter needs it; the limit of 30 is not a dial. Point 9: a coverage threshold for
a project stays out, and a function's own score, which rests on its coverage, now gates. Point 11: a
passing run can also list the folders that `floor.json` exempts from `crap`.
```

- [ ] **Step 2: The dated sentences in the status**

After `The release is not built, and the repository is not public.`: "On 2026-11-29 0.1 was
released at the tag `v0.1.0`, where this text as released stays readable. On <date> the check
`crap` was built, as `docs/specs/2026-11-29-crap-check-design.md` designs it, amending this text at
the places its section 9 lists (end of section 2); its tests have run on linux/amd64 only, and its
release waits for rollproof's adoption and the maintainer's decision (that design, section 8)."

- [ ] **Step 3: The places, each where it stands**

Section numbers in the third column are the crap design's; each quote occurs once (`grep -cF`).

| Place | The 0.1 text the edit touches | What the edit says |
| --- | --- | --- |
| 3 | "not candidates: a complexity score is a convention, which is out of scope (section 2, point 9)." | after it: gocyclo and gocognit stay out as tools; the ruling is amended, since from 30 branches `crap` refuses a function whatever its tests, by the published formula and the maintainer's choice (section 2, decision 1 and ruling 2) |
| 4.2 | "A named `test` also runs `compromised`" | a named `crap` runs `compromised`, `build` and `test` before it (section 5.5) |
| 4.4 | "reads `default` (section 8, mechanic 2), or, in CI, a named gap.", and "and a `test` that a compromised dependency stopped is" | code 2 gains every `error` of `crap` (section 5.6) and an entry of `crap.exempt` not accepted, on `check` and on `fix` (section 5.4); a `crap` that a failed `test` stopped is part of that failure too, and never makes the code 2 (section 5.5) |
| 5 | "Six checks, in this order.", and the table's "`go test -race -shuffle=<seed>`, then, where files differ" | "Seven checks"; a row after `test`: `crap`, no function refused by the CRAP formula at 30 or higher (section 4), run by the measuring run of section 6.1 |
| 5, rule 1 | "**A failed check does not stop the ones after it**, apart from rules 2 and 12, so the author" | the new rule 14 joins rules 2 and 12 |
| 5, rules 2 and 12 | "They are reported as "not run: the build failed"", and "module's `test` is reported as "not run: a compromised dependency"." | in each, `crap` is then `not run` too, through `test` (rule 14) |
| 5, rule 10 | "`test` fails only for a failure that the Go command names" | in the measuring run of `crap`, a failed test, or a package that failed with no failed test and no failed build, is named and is not a failure (sections 4.6 and 6.1) |
| 5, rule 11 | "so running the check again cannot turn a failure into a pass." | the verdict of `crap` can change between runs of the same code, with its cause (section 4.6 and trial 24) |
| 5, rule 14 (new) | after rule 13's last line, "`cgo && !race` runs only on a host with a C compiler and no race detector." | `crap` runs after `test`: `not run: the tests failed` when `test` failed, `not run` with `test`'s note when `test` was; else one measuring run with `test`'s seed, cgo off and no race detector (sections 5.5 and 6.1) |
| 5.1 | "- Some test files need the race detector or cgo, which the test run on this host does not have,", and "apart from the three causes of `not run` (section 7, rule 1)" | a bullet after that one: a function of 5 branches or more that the measuring run of `crap` could not measure on a host that is not linux/amd64 (sections 4.5 and 5.6); "four causes" |
| 6.3 | "- A key the tool does not know is exit code 2" | a bullet before it: the object `crap`, whose `exempt` lists folders from the root module's folder that `crap` does not judge, with a `reason`, each entry checked on every run of `check` and `fix` (section 5.4) |
| 6.4 | "The run prints the heading "Not verified, allowed by floor.json" when `compromised` is", and "fails `compromised` alone: its `test` is `not run` for that reason and its other checks pass." | the heading prints also on every run with the row `crap` on whose `crap.exempt` names a folder, one entry for each folder summed over modules, with no module path, whether or not anything is `unverified` (section 5.4); the fixture's `test` and, through it, its `crap` are `not run` |
| 7, the examples | "test              ok     30.4 s   host linux/amd64, seed 1846304985172261937; tests behind tags", "test              gap     9.2 s   host windows/amd64", "test              ok     30.1 s   host linux/amd64, seed 5237718940261535804" | after each, a `crap` line: in the first, section 5.1's line, section 5.2's first block as its section, section 5.4's listing before `Suppressions in this repo: 0`, `Result: FAIL (lint, vulnerabilities, crap)`, and a caption sentence that these are the crap design's; in the second `crap              ok      6.1 s   38 functions judged`, in the third `crap              ok     27.9 s   38 functions judged` |
| 7, rule 1 | "`not run` has three causes, and the line names the one that applies", and "A `test` that one of them stopped is `not run`, never a gap." | four causes: the tests failed is `crap`'s only, and a compromised dependency stops `test` and `crap`; the order ends with the tests failed; `crap` as well as `test`; the `crap` line counts what section 5.1 says |
| 7, rule 5 | "For the five checks that are not lint rules the row supplies the" | "six checks", and a bullet: `crap` takes its reason and its fix from its row, its position and message from the tool (section 5.2) |
| 7, rules 6 and 8 | "Each rule is a lint rule of this floor, in lower case, other than nolintlint;", and "**What cannot be suppressed in the code:** `tidy`, `compromised`, `build` and `test`." | rule 6: or `crap` while its row is on, and `crap` reports a suppression of `crap` that can never suppress anything as a finding of `nolintlint` (section 5.3); rule 8: `crap` can be suppressed in the code, and a folder exempted from it in the settings file (section 5.4) |
| 7, rules 9 and 11 | "**A failed test shows Go's own output for the failing tests**", and "`reason` of `floor.json`," | rule 9: `crap` names the failed tests and packages of its measuring run, with the seed and their `Reproduce:` line (section 5.2); rule 11: a folder of `crap.exempt` joins the texts escaped where they are built |
| 8, the parts | "The OSV archive for Go: its refresh, its reading and the matching", and "Read `floor.json` and resolve the profile and overrides into one policy value" | a row after `osv`: `crap`, which judges a module's functions from its files and the measuring run's profile, and counts those in exempt folders (section 6.2); `settings` also checks each folder `crap.exempt` names against the files found |
| 8, mechanic 3 | "0.1 assumes nowhere that the six checks are the only ones." | "seven" |
| 8, the environment | "its C compiler probe, the host's `GOOS` and `GOARCH`, `GOAMD64=v1`, `GOARM64=v8.0` and its own" | the measuring run of `crap` gets the host's `GOOS` and `GOARCH`, `GOAMD64=v1`, `GOARM64=v8.0` and `CGO_ENABLED=0` |
| 8, where gofloor writes | "temporary folder for each module's fetch, in the system's temporary folder, removed after it." | and a folder for each measuring run, made by `os.MkdirTemp` in the system's temporary folder with mode 0700, holding its profile and removed when the check returns; a killed run can leave it (section 6.3) |
| 9.1 and 9.2 | "row of another check its run time on each, and for a lint row a read sample that says how many", "sum over its modules, and, for a row of another check, its run time as the sum over its modules of", "rows of the five checks that are not lint rules hold a reason", "`compromised` row names gofloor itself." | in 9.1, point 4, and in the sentence of 9.2 that holds the second quote, the row `crap` holds findings, run time and a read sample together (section 7.1); "six", of which `crap` takes its fix from its row; the rows `compromised` and `crap` name gofloor |
| 9.3 | "and the host gap with a fixture that builds only for Linux", and "3. **The clean module still passes.**" | and the gap of `crap`, with a fixture whose function lies in a file for Linux alone, on the macOS and Windows jobs; after the list: proofs 2 and 3 accept `ok` or a gap as before, but a fixture proven as a passing run must read `crap ok` (section 7.2) |
| 9.4 | "skip that its file does not hold fails the job, and so does a line of the file that no test" | no proof of the row `crap` skips on any job, since each of its tests asserts the outcome of the host it runs on, so the files gain no name (the crap design, section 7.4) |
| 10, the scan | "`go tool floor check vulnerabilities compromised`: the two checks whose answer can" | `crap` is a third whose answer can change while the code does not (section 4.6 and trial 24), and the scan does not run it (section 5.5) |
| 10, the item | "  code to fix it. Report the output.", and "It is a plain file, so that any coding agent can use it." | the item of the Fixed texts after the first, as the block's last lines; after the second: `init` never overwrites a file, so an adopter of 0.1 lacks the item, and the finding's own `Fix:` line has to be enough |
| 11, points 2 and 4 | "   - Major: changes what the adopter touches, such as the settings, a command or what a profile", and "**New failures arrive only by choice.** Code that passes at a pinned version passes at that" | a new object of `floor.json` that is optional, as `crap` is, comes in a minor (section 8); `crap` is one more check whose answer can change while the code does not (section 4.6 and trial 24) |
| 11's end; 13.4 | "(section 2, point 6) is designed then.", and "- The decision on the file of exempted old findings, from what 0.3 showed." | the folder exemption of `crap` is not that file, and is looser: it takes in every new function, where that file freezes old findings (section 5.4) |
| 16 and 17 | "Pages read on 2026-11-18, with the sentence each point rests on.", and "## 17. Alternatives considered" | before the first and under the second, one line: the trials, sources and alternatives of `crap` are sections 10, 13 and 14 of the crap design |

- [ ] **Step 4: Keep the 0.1 design's form**

`git diff -U0 -- docs/specs/2026-11-18-gofloor-design.md | grep '^+' | grep -v '^+|' | awk 'length > 101'`
prints only the six lines of the `crap` block that row 7 copies from section 5.2 into the first
example (110 to 116 columns with the `+`: the group line, `Why:`, `Fix:` and the three findings; the
0.1 design's own example lines run to 128, and its table rows pass 100 too), and nothing else; the
same with `grep -nP '\t| +$'` or `grep -nP '[^\x00-\x7F]'` in place of the last two filters prints
nothing.

- [ ] **Step 5: The independent reader**

One Opus subagent of the general kind, given only this brief, `<worktree>` the repository's folder:

```
You check edits to one design document, and you change no file. In <worktree>, read section 9 of
docs/specs/2026-11-29-crap-check-design.md, from its heading "## 9. What this changes in other
documents" to "## 10. Trials"; the whole of docs/specs/2026-11-18-gofloor-design.md as it now
stands; and the output of `git diff HEAD -- docs/specs/2026-11-18-gofloor-design.md`. Section 9
lists places of the second document, and its opening asks for a dated paragraph at the end of that
document's section 2 and a dated sentence in its status. Give one row for each place it lists and
for those two: the place; whether the diff edits it; whether the edit says what section 9 says
there and nothing that contradicts section 9; where the edit says more than section 9 does, mark
the row "more" and say what; and, where it falls short, the words you would write. The edits cite
the first document by section, decision, ruling or trial (for example "the crap design, section
5.4"): open each place that an edit cites, and say for each whether it says what the edit says
there. Then list each hunk of the diff that no place of section 9 asks for, and each sentence of
the edits that is not true of the code under internal/ and cmd/. Report that table and those two
lists, and nothing else.
```

The executor holds the reader's table against the rows of step 3. A row marked "more" is no fault
where step 3 asks for the extra (the examples of section 7, the sentence of section 9.4, the two
variables of the environment). A row that falls short, an edit that contradicts section 9 and a
cited place that does not say what the edit says are findings. Each finding is applied, unless a
choice of the plan's README rules it out (9.4 against V20; section 2's points against V31), which
the report names. A row of step 3 that no row of the reader's table matches, or a reader that dies
or returns nothing, leaves that place unverified in the report. After changes, steps 4 and 5 again,
with a new reader.

- [ ] **Step 6: The gate**

The gate of Global Constraints, forms 1 to 4; form 5 on no file; form 6 as in task 22's step 9.

- [ ] **Step 7: Commit**

Message file: `Edit the 0.1 design at the places the design of the check crap changes`, a blank
line, `Error surface: none added.`, then the reader's table of step 5 and what was not applied.

```
git add docs/specs/2026-11-18-gofloor-design.md
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

- [ ] **Step 8: Done, and the report to the maintainer**

Done: form 6 of the gate in its second form passes at this commit (`crap ok`,
`Suppressions in this repo: 2`, `Result: PASS with gaps (compromised)`, or `Result: PASS` where the
archive can be downloaded); each of the 24 tasks is one commit on the branch and
`git status --short` prints nothing (the plan's own folder was committed before task 1, as Global
Constraints say); nothing is pushed and no pull request is opened; the release and rollproof's
adoption are outside the plan (section 8; section 2, ruling 6), and the maintainer pushes, opens the
pull request, tags the release and has rollproof adopt, each if and when they decide. The executor
reports to the maintainer: (1) the commits, `git log --oneline
<base>..HEAD` from the commit the execution started at; (2) task 22's numbers beside section 3's,
rollproof's with `proofs` exempt among them, the read samples, and each cell not measured with its
cause and the steps that would measure it; (3) the own floor's `crap` line and the suite's times;
(4) what is not verified: the README's "Not tried" items still open, the macOS and Windows
branches of the tests of tasks 15 to 21 (V20), the off-target branch of
`TestTheReproduceLineCannotForgeTheResultLine` (task 18), and any check that died, printed nothing
or was skipped; (5) the readers' findings of task 24, applied or not, and any place left
unverified; (6) the maintainer's two decisions (section 8): at the pull request, whether the row
merges, from section 7.1's evidence, and before the release, whether it ships, from rollproof's
numbers; (7) each subagent that ran with its model (task 24's readers are Opus), and how many
Fable agents ran: the plan asks for none.
