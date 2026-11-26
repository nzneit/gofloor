# Tasks 19 to 21: the numbers that need the network, the spec's wording, the first run

Read `README.md` first. Spec: 6.2, rule 2; 6.4; 7, the first example; 9.3; 9.4; 9.5; 9.6; 11, point 3;
13.3, steps 3 and 5; 14, points 4, 10 and 16; 16. Trials: H16, sections 2, 3 and 5; H20, sections 4,
6 and 9; H22, item 4. Rulings G96, G98(b), G110, G111, G112, U16, U17.

Each of these three tasks' first step is the maintainer's word, and each word covers only what its
task names.

### Task 19: The numbers that need the network

**Files:**
- Modify: `internal/ledger/ledger.json` (every cell of every row, from the run with the network)
- Modify: `docs/ledger.md` (by the test's `-update`)
- Modify: `cmd/floor/live_test.go` (`go1260Published`)
- Modify: `docs/evidence/0.1.md` (the cells that were `not measured yet`, where now measured)

**Interfaces:**
- Consumes: task 12's evidence types, task 15's tests, task 18's pack.
- Produces: the numbers in the ledger, the document and the pack; and the measured cost of one
  `compromised` check, for task 20's item 15.

**The maintainer's word, which is this task's first step:** it covers the dependencies of the two
copies, fetched by `go mod download` into a module cache under a scratch folder; one run of the five
evidence tests with the network, `FLOOR_EVIDENCE_LIVE` set, on each copy, against the real
vulnerability database and the real OSV archive; and one read of Go's release page for the day of
G98(b). Nothing else (G110).

- [ ] **Step 1: Make the two copies and their module cache**

Make the two copies and their module cache. `GOMODCACHE` names a folder under a scratch folder
outside the repository for every command of this task, and nothing is written in the machine's
module cache (Global Constraints, "Commands you run"); the tests and their children inherit it. A
copy of the first adopter at `ed08ae8` and a copy of the canary at
`90ae563599cf303ff91eb5b46277ff04f5d2b4fc`, each with `toolchain go1.27.3` after the `go` line of
each of its `go.mod` files (H16, section 1). In each copy, `go mod download`.
`github.com/mattn/go-isatty@v0.0.16` is not on the machine (H16, section 3(b)), so the canary is
measured only now. Then the two commands of `floortest.FetchHint`, with the network, put the pinned
tools' modules into the same scratch cache, since the evidence tests build the tools from the module
cache they find.

- [ ] **Step 2: Run the five evidence tests with the network**

Run the five evidence tests with the network: `go test -tags evidence -count=1 -run '^TestEvidence'
-v ./cmd/floor` once for each copy, with `FLOOR_EVIDENCE_REPO`, `FLOOR_EVIDENCE_NAME` and
`FLOOR_EVIDENCE_LIVE` set (Z26). If a check is a gap again, its cell stays the sentence with its
cause, and the commit body says which.

- [ ] **Step 3: Rewrite every cell of every row**

Rewrite every cell of every row from that one run (G86, G110): each lint row's `Findings` on both
repositories; the five other rows' `Time` in milliseconds on both, `compromised`'s and
`vulnerabilities`' against the real sources; the read samples, by G86's rule below, from the first
ten findings the tests printed on each repository; the date, the day of the run; the commit and the
toolchain line of each copy. Task 12's numbers, which were H16's, are replaced and not compared.
G86's rule: for each lint row and each repository, take the first ten findings in the output's order
(the root module first, then each nested module, each rule's findings in the tool's order); for
each, decide whether a change the adopter would accept from the row's `Fix` would repair it; `Read`
is the count read and `WouldFix` the count repaired. A rule with fewer than ten findings reads all
of them, and one with none `0/0`.

- [ ] **Step 4: Fill the day of one toolchain**

Read go1.26.0's publication day from Go's release page and write it into `go1260Published` as
`time.Date(<y>, <m>, <d>, 0, 0, 0, 0, time.UTC)`. Then run
`go test -tags live -count=1 -run '^TestLiveTheDateOfOneToolchain' ./cmd/floor` with the network: it
passes (G98(b)).

- [ ] **Step 5: Time one `compromised` check with the real archive**

Record `compromised`'s cost. The `Time` cell of the row `compromised` on the first adopter, in
milliseconds, is the median of five runs with the real archive; in seconds as the summary prints
it, it goes into the commit body for task 20's item 15, the spec's first example (H16, section 5
timed it with a made-up archive of the real size).

- [ ] **Step 6: Rewrite the document and the pack**

Run: `go test ./internal/ledger -run TestTheDocumentMatchesTheLedger -update`, then
`go test ./internal/ledger/`. Fill the pack's cells that are now measured: the two rows' times, the
canary's and the read samples; leave the rest.

- [ ] **Step 7: Run the gate and the own floor**

Expected: the three forms pass; `gofmt -l cmd internal` prints nothing; `go vet ./...` clean; the own
floor ends `Result: PASS` with `Suppressions in this repo: 2`.

- [ ] **Step 8: Commit**

Message file: `Measure both repositories with the network, and record every number`, a blank line,
then the error-surface table (the parse failures of a new number; none of them is expected) and the
measured cost of Step 5 as one line.

```
git add internal/ledger docs/ledger.md cmd/floor/live_test.go docs/evidence
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 20: The spec's wording

**Files:**
- Modify: `docs/specs/2026-11-18-gofloor-design.md` (the seventeen items of "Spec wording this plan
  assumes")

**Interfaces:**
- Consumes: the items of the README's list, plan 3's proposal for its first three, and task 19's
  measured cost for item 15.
- Produces: the spec's sentences, in one commit.

**The maintainer's word, which is this task's first step:** it covers each sentence of the list; a
sentence the maintainer changes is written as changed (G112, U17).

- [ ] **Step 1: Write the seventeen items, each in its place**

The places are the spec's section, rule, mechanic, point or bullet, as the list gives them. Item 1
to 3 are plan 3's proposal's words; item 4 to 13 the sentences this plan needs; item 14 the records
of H11 and H13 to H25, each dated, with what it did not try; item 15 the first example's `compromised` line
and its caption, with task 19's cost; item 16 the Status paragraph's record, with the day of this
commit and linux/amd64 as the one system its tests have run on (task 21 corrects the systems);
item 17 the record at the end of section 2, one clause for each of U1 to U18.

- [ ] **Step 2: Keep the spec's form**

Run each of these and expect no line: the checks read the lines the diff adds, since the spec's
tables hold lines longer than 100 columns today.

- `git diff -U0 -- docs/specs/2026-11-18-gofloor-design.md | grep '^+' | awk 'length > 101'`
- `git diff -U0 -- docs/specs/2026-11-18-gofloor-design.md | grep '^+' | grep -nP '\t'`
- `git diff -U0 -- docs/specs/2026-11-18-gofloor-design.md | grep '^+' | grep -nP ' +$'`
- `git diff -U0 -- docs/specs/2026-11-18-gofloor-design.md | grep '^+' | grep -nP '[^\x00-\x7F]'`
  (a line is at most 100 characters, 101 with its `+`; the spec already holds U+00B7 in its two
  examples, so only added characters are checked)

- [ ] **Step 3: Read the diff against the list**

Each of the seventeen items is the hunk or hunks of the places it names (items 7, 9, 11 and 12 name
two places each), and no hunk outside those places is there. A hunk that the list does not name is
removed, or the list is changed first, on the word.

- [ ] **Step 4: Run the gate and the own floor**

Expected: as in task 19. The spec is no Go file, and no check reads it.

- [ ] **Step 5: Commit**

Message file: `Write the spec's sentences for init, the proofs, the ledger and the readme`, a blank
line, then:

```
## Error surface

None added.
```

```
git add docs/specs/2026-11-18-gofloor-design.md
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 21: The first run on Actions, and what follows from it

**Files:**
- Modify: `.github/skips/Linux.txt`, `macOS.txt`, `Windows.txt` (from what ran)
- Modify: `docs/evidence/0.1.md` (the proofs' duration on each system, and the cost)
- Modify: `docs/specs/2026-11-18-gofloor-design.md` (the systems of the Status paragraph's record)

**Interfaces:**
- Consumes: task 16's three workflow files; H20, section 4, on which trigger can start a workflow that
  is not yet on the default branch; H17, section 3.5 on the Windows job's C compiler.
- Produces: the three files of expected skips as the runs showed them, and the pack's measured cost.

**The maintainer's word, which is this task's first step:** it covers the push of the branch, a
draft pull request, and up to three more pushes to that pull request, for the rounds of fixing that
this task needs. A `pull_request` event is the one trigger that can start a workflow that is not
yet on the default branch, and `workflow_dispatch` needs the file there and a first run (H20, section
4). This word replaces, once, the Global Constraints' "Push nothing and open no pull request".

- [ ] **Step 1: Push the branch and open a draft pull request**

- [ ] **Step 2: Read the run**

For each of the six proofs jobs: its duration; the list of skipped tests on its system, from the
suite stream; and, on Windows, whether a C compiler was on `PATH`, so that `TestRowProofs/test` ran
there (H17, section 3.5). Read the audit step's diff on each system. The job `floor` and the job
`live` write no stream: read their duration and their outcome, and the two lines of the `live`
tests.

- [ ] **Step 3: Write the three files from what ran**

Each line is a test's name that skipped on that system, in byte order as `LC_ALL=C sort -u` gives
it, and nothing else (G93). Each
difference from the list of task 16 is a change made while the plan is executed (UU), with the proof
on that system that closes it, in the README's "Changes made while the plan is executed".

- [ ] **Step 4: Write the pack's cost**

The proofs' duration on each system, and the measured cost against G96's estimate: a Linux job 2 to
4 minutes, a Windows job 3 to 6, a macOS job 2 to 4, the job `floor` 2 to 4 and the job `live` 1 to
2; billed at $0.006, $0.010 and $0.062 a minute from $12 or $18 a month (H20, section 6(c)); the
standard runners free once the repository is public. Every job's timeout costs its 10 or 20 minutes
at most, not 360.

- [ ] **Step 5: Write the Status paragraph's systems**

When the proofs have run on macOS and on Windows, the record of item 16 names the three systems where
task 20 wrote linux/amd64 alone; the `live` job's two lines say whether one job has reached the real
archive and the real database.

- [ ] **Step 6: Know what may differ, and say so**

What may differ, and what it changes: a C compiler missing on Windows, so that the job must put the
mingw folder on `PATH`; a runner label retired, so that the matrix's three lines change; the two
toolchains newer than the day task 16 read them, so that the matrix's two lines change; and a job
whose duration is more than double the estimate.

- [ ] **Step 7: Run the gate and the own floor**

Expected: as in task 19, on the branch as pushed.

- [ ] **Step 8: Commit**

Message file: `Write the files of expected skips from the first run on Actions`, a blank line, then
the error-surface table (the audit step's differences) and the measured cost as one table.

```
git add .github/skips docs/evidence/0.1.md docs/specs/2026-11-18-gofloor-design.md
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```
