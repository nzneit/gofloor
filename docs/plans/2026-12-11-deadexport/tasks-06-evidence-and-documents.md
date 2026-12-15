# Tasks 10 and 11: the evidence, then the README and the 0.1 design

Read `README.md` first. Spec: section 7.1 (the row's evidence and the numbers known today), section
8 (versions, adopters, gofloor itself, what an adopter meets), section 9, whole; D10, D13, D14; the
0.1 design's sections 9.2 and 9.6, and the end of its section 2 (how a later design amends it).
Choices V19, V24, V25. The tag and the release's number are the maintainer's (D10), not a task's.

### Task 10: The evidence of the row

Spec: section 7.1, the paragraph and table after the row; section 8, the bullets "rollproof", "The
canary" and "What an adopter meets"; section 9, the paragraph on the evidence template; D13, D14.

**Files:**
- Modify: `cmd/floor/evidence_test.go` (`checkSummaryLine`, `summaryLineStart`, `headingLine` and
  `lintSectionEnder` learn the name `deadexport`; `TestEvidenceDeadExport` and
  `TestEvidenceCrap` through `evidenceOfCheck`; `TestEvidenceFirstBuild` builds the program;
  `downloadBytes` passes over `(devel)`)
- Modify: `docs/evidence/template.md` (the row `deadexport` under "Findings before and after"; the
  program under "Upkeep"; its time under "Wall time and CPU time of each check"; its build under
  "First run on a clean machine"; and, under "Version changes", the record that an upgrade with no
  finding counts toward the 0.1 design's section 13.4 and had none)
- Modify: `internal/ledger/ledger.json` (the row's evidence: findings, read sample and time on
  rollproof and on the canary, with the date of the measurement, or V24's sentences)
- Modify: `docs/ledger.md` (written by the document test's `-update`)

**Interfaces:**
- Consumes: `evidenceRepo`, `evidenceName`, `printTable`, `parseSummary`, `runFloorIn`,
  `testInvocation`, `shared`, `policyOf`, `downloadBytes`, `folderBytes` (the evidence tests);
  `programs.DeadExport` (task 6); `tools.Pinned.BuildEmbedded` (task 1); the row (task 8).
- Produces: `func downloadBytes(tb testing.TB, g tools.Go, file string) int64`
  As today: the summed bytes of the module zips that go version -m file
  names, from the machine's module cache; it passes over a mod line of
  version (devel), the main module of a program built from its own source,
  which no cache holds as a zip.
- Produces: `func evidenceOfCheck(t *testing.T, check string)`
  TestEvidenceCrap's body, for any check: one run of check on the copy that
  FLOOR_EVIDENCE_REPO names, and its three tables; per module the findings of
  the rows check and nolintlint under the check and their sum; each module's
  line of check; each module's first ten findings as file:line and message.
- Produces: `func TestEvidenceCrap(t *testing.T)`
  As today, comment and output kept: evidenceOfCheck(t, "crap").
- Produces: `var checkSummaryLine = regexp.MustCompile(…)`
  One check's summary line: its name, one of the eight with deadexport
  after lint, its outcome, its printed duration and its note when it has one.
- Produces: `func TestEvidenceDeadExport(t *testing.T)`
  Behind the tag evidence: one run of check deadexport on the copy that
  FLOOR_EVIDENCE_REPO names; per module the deadexport line's note, the
  findings of the rows deadexport and nolintlint under the check and their
  sum; then each module's first ten findings as file:line and message, for the
  read sample (7.1; V24).
- Produces: `func TestEvidenceFirstBuild(t *testing.T)`
  As today, and the analysis program's first build on an empty build cache is
  a row of its table: wall time, download size and the bytes of its folder.

**Delivers.** Task 10 delivers the row's numbers and the template's place for them. The evidence tests compile
under `go vet -tags evidence ./cmd/floor`, and `TestEvidenceDeadExport`, `TestEvidenceTimes` and
`TestEvidenceFirstBuild` run on the copies of V24, each as `env FLOOR_EVIDENCE_REPO=<copy>
FLOOR_EVIDENCE_NAME=<name> go test -tags evidence -run <test> ./cmd/floor`, with no network; their
tables give the ledger's cells: rollproof's findings are the sum over its two modules, its time the
sum of the two modules' medians (the ledger document's sentence), and the read sample is read on the
canary, where section 7.1 expects 7 findings, 7/7. A cell that cannot be measured with no network
holds V24's sentence, and the task's report says which and why. `TestEveryRowHasEvidence` and
`TestTheDocumentMatchesTheLedger` pass. The template states the time of `deadexport` as any check's,
beside the ledger's other times on the first adopter, with no previous release's number to compare
(D13), and records that an upgrade with no finding counts toward section 13.4 whatever the release's
number (D14).

**Before starting.** `<scratch>` is outside the repository; `<clones>` holds gofloor's checkout and
V24's clones; `<toolchain>` is the version that the `toolchain` line of gofloor's `go.mod` names,
such as `go1.27.5`. The machine's module cache, which the tests read under `GOPROXY=off`, holds
every module the three modules need (run on 2026-12-11: `go mod download` in each, from it as a
`file://` proxy: exit 0). From gofloor's root:

```
mkdir -p <scratch>/copies <scratch>/evidence
git clone <clones>/rollproof <scratch>/copies/rollproof
git -C <scratch>/copies/rollproof checkout --detach 1f30fae
git clone <clones>/gh-actions-lock <scratch>/copies/gh-actions-lock
git -C <scratch>/copies/gh-actions-lock checkout --detach 90ae563
cp -R testdata/fixtures/deadexport <scratch>/copies/deadexport-fixture
go mod edit -toolchain=<toolchain> <scratch>/copies/deadexport-fixture/go.mod
```

- [ ] **Step 1: See the reading fail on the row's fixture**

Run: `env FLOOR_EVIDENCE_REPO=<scratch>/copies/deadexport-fixture FLOOR_EVIDENCE_NAME=deadexport-fixture go test -tags evidence -count=1 -v -run '^TestEvidenceTimes$' ./cmd/floor`
Expected (derived, not run): `--- FAIL: TestEvidenceTimes`, `a run's summary has no deadexport
line for module .`, since `parseSummary` passes over a line that `summaryLineStart` does not know.

- [ ] **Step 2: `var checkSummaryLine = regexp.MustCompile(…)` in `cmd/floor/evidence_test.go`**

With its interface comment from the Interfaces block, the expression
`^(tidy|compromised|build|lint|deadexport|vulnerabilities|test|crap) +(ok|FAIL|gap|not run|error|unverified) +([0-9]+\.[0-9]) s(?:   (.*))?$`
(run on 2026-12-11 on three `deadexport` lines as `report` writes them: each matched, its note in
group 4); `summaryLineStart`, `headingLine` and `lintSectionEnder` gain `|deadexport` after `lint`.

- [ ] **Step 3: `func TestEvidenceDeadExport(t *testing.T)`, through `evidenceOfCheck`**

`func evidenceOfCheck(t *testing.T, check string)`, with its interface comment from the Interfaces
block (7.1; V24). Its body is `TestEvidenceCrap`'s, `check`
for `crap` in the command, headings, messages, rules and titles. `TestEvidenceCrap`, comment and
output kept, calls it with `"crap"`; `TestEvidenceDeadExport`, after it, with `"deadexport"`.

- [ ] **Step 4: `func TestEvidenceFirstBuild(t *testing.T)`**

With its interface comment from the Interfaces block: after the loop over `l.Tools`, one more timed
build, with a new `bg` and folder as each tool's: `tools.Pinned{Dir: folder}.BuildEmbedded(
t.Context(), bg, programs.DeadExport())`, its error fatal with `floortest.FetchHint`; its row
`deadexport`, the time, `downloadBytes(t, bg, file)`, `folderBytes(t, folder)`, `none` and the
folder's bytes. `downloadBytes` passes over a `mod` line of version `(devel)`, with its interface
comment from the Interfaces block.

- [ ] **Step 5: Run them on the row's fixture, and with no variable**

Step 1's command, `-run '^TestEvidence(DeadExport|Times)$'`. Expected (derived, not run): `PASS`, a
times row `. | deadexport`, and the rows `| deadexport | 1 | 1 |`, `| nolintlint | 0 | 0 |`,
`| Total | 1 | 1 |`, `| . | FAIL | 1 finding; 2 functions judged |` and `| . |
internal/greet/greet.go:11 | Farewell is dead: ...`; a difference is the test's or this text's
fault. With neither variable, `go test -tags evidence -count=1 -v -run
'^TestEvidence(DeadExport|Times|FirstBuild)$' ./cmd/floor` prints three `--- SKIP`; `go vet -tags evidence ./cmd/floor` prints nothing.

- [ ] **Step 6: The template's places**

In `docs/evidence/template.md`, `<D>` being `docs/specs/2026-12-09-dead-exports-design.md`:

| Section | Change |
| --- | --- |
| "## Version changes" | at its end: "For the release that adds `deadexport`: whether the first adopter's upgrade brought a finding of it. An upgrade that is the version line alone counts toward section 13.4 whatever the release's number, and the pack records that it had no finding (`<D>`, D14)." |
| "## Findings before and after" | at its end: "For the row `deadexport`, on each module of the first adopter and their sum, and on the canary: its findings and the read sample of its first ten, the number read and the number whose function is better deleted, or called where it was meant to be, than suppressed; from `TestEvidenceDeadExport`. `fix` repairs nothing for it." |
| "## Upkeep" | "For each pinned tool," becomes "For each pinned tool and for the analysis program of `deadexport`, which gofloor builds from its own source," |
| "### Wall time and CPU time of each check" | at its end: "In the release that adds `deadexport`, its line's time is stated as any check's, beside the ledger's other times on the first adopter; it has no previous release's number, so the 20% rule says nothing of it (`<D>`, D13)." |
| "### First run on a clean machine" | "each tool's build time" becomes "each tool's build time and the analysis program's, which the first run builds too," |

- [ ] **Step 7: Run the three tests on each copy**

For `<copy>`/`<name>` `rollproof`/`rollproof`, then `gh-actions-lock`/`github/gh-actions-lock`
(`-timeout 60m`: `TestEvidenceTimes` runs `check` six times, `test` and `crap` in each):

```
env FLOOR_EVIDENCE_REPO=<scratch>/copies/<copy> FLOOR_EVIDENCE_NAME=<name> go test -tags evidence -count=1 -v -timeout 60m -run '^TestEvidence(DeadExport|Times|FirstBuild)$' ./cmd/floor > <scratch>/evidence/<copy>.txt
```

Expected: `PASS`; `deadexport` 0 in each module of rollproof, 7 on the canary (section 7.1), another
count failing nothing. A failed test leaves the cells it feeds V24's sentence, the failure its cause.

- [ ] **Step 8: Write the cells of the row `deadexport`**

In `internal/ledger/ledger.json`, the row's `evidence`: `date` the day of step 7, commits and
toolchains as task 8 wrote them (V24); per repository, from its step 7 file: `findings` `{"number":
n}`, the `Sum` of the row `deadexport`; `read_sample` `{"read": r, "would_fix": w}`, `r` the first
ten findings read, `w` those whose function is better deleted or called than suppressed, judged by
reading it in the copy (section 7.1 expects 0/0 and 7/7); `time` `{"number": m}`, the `Milliseconds`
of its `deadexport` rows summed (the ledger document's sentence); a cell not measured,
`{"not_measured": "not measured: <cause>"}`. Then `go test ./internal/ledger -run
TestTheDocumentMatchesTheLedger -update` and `go test ./internal/ledger`: `ok`.

- [ ] **Step 9: The gate**

The gate of Global Constraints; no copy's command (nothing under `deadexport/` changes). Form 2,
whose `build` and `lint` compile the evidence tests: `Result: PASS`, `Suppressions in this repo: 2`.

- [ ] **Step 10: Commit**

Message file: `Measure the row deadexport on rollproof and the canary`, a blank line, `Error surface:
none added.` The report: step 7's tables, the cells, and each cell not measured with its cause.

```
git add cmd/floor/evidence_test.go docs/evidence/template.md internal/ledger/ledger.json docs/ledger.md
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 11: The README and the 0.1 design's places

Spec: section 9, whole, and its last paragraph's list; D4 and D6, as the maintainer amended and
ruled them on 2026-12-12; the crap plan's V31 for the form of the 0.1
design's edits (a dated paragraph at the end of its section 2 amends a point; the point's own words
stay). The spec's approval is recorded, done: commit `56339b6` gives "Status: approved by the
maintainer on 2026-12-12." (README, Global Constraints, "Commits"), so task 11 waits for task 10
alone.

**Files:**
- Modify: `README.md` ("eight checks"; `deadexport` in the table after `lint`, with one sentence on
  `//nolint:deadexport // <reason>`; "The network" names the program as a third thing the first run
  builds; the sentence on telemetry does not change)
- Modify: `docs/specs/2026-11-18-gofloor-design.md` (each place section 9 lists)

**Interfaces:**
- Consumes: the texts of "Fixed texts"; the row (task 8); the evidence's numbers (task 10).
- Produces: nothing that code reads.

**Delivers.** Task 11 delivers the documents of section 9. In the 0.1 design: a dated paragraph at the end of
section 2 for the check `deadexport`, the program built from embedded source and D1 to D15 as the
maintainer gave them; section 2, point 15, and section 13.3 only once the maintainer has given the
release its number (section 8), and otherwise the task's report says they wait for it; sections
4.1, 4.2, 4.4; section 5 (eight checks, the table's row after `lint`, rules 2, 3, 5 and 10, and a
new rule that states sections 4.2 and 4.3); section 7 (an example line, rules 1, 5, 6 and 8);
section 8 (the part `tools`, mechanics 1, 2 and 3, "Where gofloor writes"); sections 9.1, 9.2, 9.4
(each job also builds the program; the two fixtures with methods that have type parameters name
`go 1.27.0` and every job holds them under go1.27.4) and 9.6; section 12; section 14, point 22 (the
program is built with the same settings as the two tools); section 15. Each edit says what section 9 says and cites the deadexport design
by section. The README names none of section 4.6's limits, those of 2026-12-12 among them: section
9's list of the README's changes holds none, and the 0.1 design's paragraph cites the deadexport
design, where they stand. No test reads these files; the gate's `go tool floor check` and a read of each place
against section 9's list prove the task, and the task's report lists each place with its line.

- [ ] **Step 1: The README**

"runs seven checks" becomes "runs eight checks"; after the row `lint`, the row `` | `deadexport` |
Every exported function or method that only this module can call is reached by one of its programs,
its tests or its exported API. | ``; after the sentence on `//nolint:crap`: "A finding of
`deadexport` is silenced by `//nolint:deadexport // <reason>` at the end of the line it names, for a
function that only a build this floor does not make calls."; in "The network", "golangci-lint and
govulncheck" becomes "golangci-lint, govulncheck and the analysis program of `deadexport`, which
gofloor builds from its own source on golang.org/x/tools". Telemetry's sentence stays (D3).

- [ ] **Step 2: The 0.1 design's places**

In `docs/specs/2026-11-18-gofloor-design.md`, each place of section 9's list as it words it, citing
"the deadexport design" by section as the crap design's edits cite theirs. Section 2, before "A
limit stated plainly": "On <the day> the check `deadexport` was built, as
`docs/specs/2026-12-09-dead-exports-design.md` designs it (called the deadexport design here), which
the maintainer approved on 2026-12-12.", then a sentence for each of D1 to D15, the maintainer's
word as its row gives it: D4's with its amendment of 2026-12-12 (every exported type name of an API
package, and a type argument of a generic type of the module, count as handed out), and D6's with
"under `internal/`" read as the internal test of the deadexport design's section 4.1, as the
maintainer ruled on 2026-12-12. Section 5's row verifies what the README's says and runs "gofloor's
analysis program, once for each tag set"; its new rule 15, "**`deadexport` counts what reaches a
function.**", states sections 4.2 and 4.3. Section 7's examples gain a line after `lint`: rollproof's
root `deadexport` line as task 10's report gives it (its outcome and note from
`TestEvidenceDeadExport`, its time the median from `TestEvidenceTimes`; with no report at hand,
rerun task 10's step 7 command for rollproof), then twice `deadexport        ok      0.8 s   2 functions judged`. The counts
read "Eight checks" (5), "the eight checks" (8, mechanic 3), "the seven checks that are not lint
rules" (7, rule 5; 9.2). Section 9.4 and section 14, point 22, as section 9 words them: each job
also builds the program; "Each fixture's `go` line names the older supported release" gains its
exception, the two fixtures `testdata/fixtures/deadexport-generic-methods` and
`deadexport-generic-method-bodies`, which name `go 1.27.0` and which every job holds
under the 1.27 toolchain of the matrix (the deadexport design, section 7.3; task 9); and
the program is built with the same settings as the two tools. Point 15 and section 13.3 change only once the release is numbered. Rule 1's
sentence on the `deadexport` line states its time as V25 has it, not as section 5.1's last sentence
does.

- [ ] **Step 3: The gate, and a read of each place**

The gate of Global Constraints; no test reads these files. Then a read of each place against
section 9's list. The report lists each place with its line, and point 15 and 13.3 if they wait.

- [ ] **Step 4: Commit**

Message file: `Write the check deadexport into the README and the places of the 0.1 design that its
design lists`, a blank line, `Error surface: none added.`

```
git add README.md docs/specs/2026-11-18-gofloor-design.md
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

Alternatives considered: n/a, no interface change in scope.
