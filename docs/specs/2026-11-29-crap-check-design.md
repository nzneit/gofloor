# gofloor: the check `crap`, design

Date: 2026-11-29.

Status: the design below was agreed in conversation on 2026-11-29, in two rounds (section 2). In
round 1 the maintainer answered five questions, one at a time, and then approved the design in
four parts. Four readers then checked the written text for coherence, one after another, against
the trials' records, the 0.1 design, the code and the approved parts, and the text was corrected
after each. Fourteen adversarial reviewers, one for each numbered section, then attacked the
text at commit `cbb381d`. They reported about 100 findings, about 75 of them distinct; this
document names a finding by its section and number in the record of the reviews, as in "finding
8.1". The main session, which held the conversation, then made a trial of its own: under the
race detector, measuring coverage can hide a data race (section 10, trial 20). It put six
questions to the maintainer, who ruled on each, and then showed the changed design in four
parts, which the maintainer approved on the same day (round 2). The central decision changed:
`test` no longer measures coverage, and `crap` makes one test run of its own. This text is a
rewrite to the design of round 2. The main session checked fourteen findings itself, by running
the trial again or by reading the source, and found each true: 1.1, 2.1, 3.1 (with 13.1), 3.2,
3.4, 4.1, 4.2, 4.4, 6.1, 8.1, 9.1, 10.2, 12.1 and 12.5. Every other finding is a reviewer's
claim, most of them with a trial record; section 10 says who ran each trial from 20 on. A
drafter wrote this rewrite from the main session's verdict on each finding, and the main session
read it whole against the parts of round 2 and corrected six places. Two independent readers
then read it, one half each, and found eighteen points, among them two states that the text did
not cover: a host on which nothing of the module compiles for the measuring run, and a package
that fails in that run with no failed test. The text is written to them. A third reader checked
those corrections and found nine more points, several of them places where a correction said
more than its trial showed, and a fourth reader checked that batch and found eight points of
wording. All are in the text, the last eight in that reader's words where it gave them. A fifth
reader then read the whole text for agreement with itself, those eight corrections among it, and
reported twelve findings and seventeen smaller points. The main session checked each against the
text, the code and the trials' records, and the text is corrected for all of them; three points
that the correction decided are points 22 to 24 of section 2. A sixth reader checked that commit
against the review, the code and the records: it found every added fact true, no fault that
would change what is built, and ten smaller faults, two of them places where the text still
misled. Those are corrected, in that reader's words where it gave them, and point 25 of section
2 lists four approved wordings that the corrections changed. Nobody but the main session has
read the corrections made after the sixth reader: in section 2, point 25; in section 4.1, two
sentences; in section 5.1, one sentence; in section 5.6, two sentences and the `error` row; in
section 6.2, the comment on `Judge` and two phrases; in section 7.4, two tests; in section 9,
the item on the 0.1 design's section 5; the heading of trial 2; and one note in section 14. No
code is written. macOS and Windows were not tried. This document amends
`docs/specs/2026-11-18-gofloor-design.md`, called "the 0.1 design" below; a section number
without another name is a section of this document, and section 9 lists each place of the 0.1
design that it changes.

Every measurement in this document was made on 2026-11-29 on one Linux machine (linux/amd64),
with the toolchains that sections 3 and 10 name where a record shows them, on copies of the
repositories in a session scratch folder with the network cut off. The raw outputs, the trials'
modules, the probe's tool and the record of the reviews are in that scratch folder, which a
reboot clears; none of them is committed. The counts of skipped tests in section 4.6 do not come
from this machine: they are the line counts of the files of expected skips in `.github/skips`,
which gofloor's CI jobs compare against. Measure again before relying on a number.

## 1. Purpose

A function with many branches that no test runs is where the next change breaks unseen. An
agent writes such a function easily: the code compiles, passes the linter and passes the tests
that exist. The check `crap` refuses a commit that holds one. It joins the number of a
function's branches with the share of its statements that the tests ran, by the published CRAP
formula, and refuses a function at a score of 30 or higher. From 30 branches it refuses a
function whatever its tests, since at full coverage the score equals the number of branches. The
finding names the function and the number of statements the tests must run, or says that only a
split clears it or that no test binary wrote coverage for its file, so the author needs to know
nothing about the formula.

The model is the CRAP score of the tool `fallow`, for JavaScript and TypeScript, which the
maintainer named. This design takes its gate for one function and nothing else of its uses
(section 11). It departs from fallow in three ways: a closure counts into the function that
holds it, where fallow scores each function and closure alone; coverage is always measured, by a
test run that gofloor makes itself, where fallow can fall back to an estimate; and the score is
compared exactly, where fallow compares it after rounding to one decimal (section 3).

## 2. Decisions that shaped the design

The design was decided in two rounds on 2026-11-29. In each, the wording is the design's and
the decisions are the maintainer's.

### Round 1: five questions

Each point is the maintainer's answer to one question, in the order asked. The text cites them
as decision 1 to decision 5.

1. **What the score does.** It refuses. A function that is complex and thinly tested fails
   `check` with exit code 1, like any finding, and the finding gives the number of statements
   the tests must run. The rule enters as a candidate ledger row, earned by its counts on
   rollproof, the canary and gofloor itself, or not at all. This amends the 0.1 design's
   section 2, point 9, and its ruling on complexity scores in section 3 (section 9). The
   question was put with the claim that CRAP is "strictly neither a coverage threshold nor a
   complexity cap". From 30 branches that is false: at full coverage the score equals the
   number of branches, so the rule is a cap there (finding 2.3). The maintainer has since ruled
   on the limit with that known (ruling 2 below).
2. **The brief.** The maintainer confirmed eight assumptions and three conditions for "done":
   - coverage is always measured, by gofloor's own test run; there is no estimate and no
     coverage file from outside;
   - only the gate for one function: no ranking of files, no refactoring targets, no severity
     bands and no hot-path joins;
   - no coverage percentage for a project; only a function's own score can fail;
   - the whole repository, with no file of exempted old findings (0.1 design, section 2,
     point 6), to be brought back once the counts were in;
   - one fixed limit, 30, in both profiles, with no dial, until an adopter needs another value
     (0.1 design, section 2, point 8); the counts test this too;
   - gofloor computes both halves itself, with the standard library only and no new pinned
     tool;
   - it ships in a minor, with its measured counts (0.1 design, section 11);
   - the message serves the literal author (0.1 design, section 2, point 2).

   Done meant: the row passes the three proofs of the 0.1 design's section 9.3; rollproof and
   gofloor pass `check` with the row on; and the added test time is inside the 20% rule of the
   evidence pack, or explained. Round 1's fourth part then placed rollproof's adoption in a
   session of its own. The earlier text called rollproof's half of the second condition "met
   there"; it was put off, not met (finding 2.4). Ruling 6 below puts it back before the
   release.
3. **Thorough tests are not always enough.** The published formula is used as it is. From 30
   branches a function is refused whatever its tests, and must be split or suppressed with a
   reason. The maintainer chose this over a clause that would let full coverage pass. The
   question itself is in the session's transcript and not in the copied record (finding 2.5).
4. **Code that no test runs comes in through a folder exemption** in `floor.json`, with a
   written reason, printed on every run. This was the fourth assumption of the brief brought
   back with the counts: rollproof's module `proofs` alone has 125 refused functions (section
   3). A file of exempted old findings stays out.
5. **A seventh check, with coverage recorded in the runs `test` already makes.** `crap` was to
   be a check of its own, after `test`, and `test` was to hand it the coverage. The
   recommendation rested on three claims: the approach adds no measured time; module-wide
   coverage survived a package that does not build on Linux (trial 4); and merging the profiles
   of `test`'s two runs covers the 0.1 design's section 5, rule 13. Trial 9 then showed that a
   package that does not compile stops every test binary, which the second claim did not cover;
   trial 13 overturned the third (finding 12.1); and the first holds for wall time only (section
   3). Ruling 1 below replaced this decision.

The four parts the maintainer then approved: the rule, with the limit at "30 or higher"
(section 4); what the adopter sees and touches (section 5); the hand-off of coverage from `test`
to `crap` and the scoring package, which round 2 replaced (section 6); and the row, the proofs
and the rollout, with gofloor's own five largest functions split and none suppressed (sections 7
and 8).

The thirteen points that the earlier text listed as decided in the writing are each shown in a
part of round 2, gone with the mechanism they belonged to, or listed again at the end of this
section.

### Round 2: six rulings after the reviews

Before the questions the main session told the maintainer (17:16 EST): all fourteen reviews were
in, with about 100 findings, about 75 distinct, and fourteen of the weightiest were checked and
found true; its own trial showed that coverage measured in the run with the race detector hides
data races (trial 20); a correct test can fail under coverage (trial 29); and loop-heavy code
gets much slower under the race detector with coverage (trial 28). It gave the times of trial
21: coverage inside `test`'s race run costs 3 to 14% more CPU time and no wall time, and a
separate measuring run adds 69%, 92% and 95% to the test time. Each ruling below gives what was
before the maintainer and the answer.

1. **How coverage is measured** (answer "A", 17:38). A: `crap` makes one more test run of its
   own, without the race detector; `test` stays exactly as released; the design loses the
   hand-off between checks, the rerun logic and, on Linux, the case of a file that no test run
   compiled; the cost is about double the test time. B: keep coverage inside `test`'s runs, with
   no added wall time, but `test` can miss races, correct tests can fail, and one package that
   does not compile stops every test binary. C: park the check.
2. **The limit** (answer "B", 17:42). Shown: the authors' table for one method lets a score of
   exactly 30 pass; beside it they write that the metric should highlight "the truly crappy and
   risky code" and that they chose not to flag simple methods of complexity 5 and below that
   have no tests; their sentence "30 or higher" describes how they count crappy methods across
   a whole project, where they allow up to 5% of them; fallow reports a function at 30 or
   higher. With the counts of section 3: 44 functions depend on the choice. A, recommended:
   above 30. B: 30 or higher, as approved, so that a function of 5 branches needs at least one
   statement run and one of 30 branches is refused whatever its tests, as fallow does. The
   maintainer chose B. The main session also told the maintainer that no function in the probe
   has exactly 30 branches. That was wrong: rollproof's `serve` has 30, with 82 of its 87
   statements run. It is refused at either limit, so the counts shown stand.
3. **Closures** (answer "A", 17:46). Shown: the counts of section 3 with closures folded and
   with each closure alone, the six functions refused only because of folding, and that fallow
   scores each closure alone while `go tool cover -func` and gocyclo fold. A, recommended: keep
   folding, as approved, since a closure shares its parent's variables and wrapping part of a
   long function in a closure called at once would cut its count with no real change. B: score
   each closure alone.
4. **The exemption** (answer "A", 17:48). Shown: the design never checks that an exempt folder
   holds code that no test runs, with the counts of section 5.4. A, recommended: keep it as
   decided, say this cost plainly with these numbers, and match an entry by whole path elements,
   never as a file and never inside another entry. B: also refuse an entry when the tests run
   any statement in its folder.
5. **A verdict that can change without a commit** (answer "A", 18:07). Shown: a constructed
   function whose path depends on map order ran 22 of its 29 statements on one run and 12 on the
   next five (trial 24); the three repositories did not flip in the probe's repeated runs; the
   causes are ordinary (map order, scheduling, time, randomness). A, recommended: accept it and
   record it, amending the 0.1 design in the five places that say otherwise; the remedy for the
   author is a test that takes the same path every run, or a suppression with that reason. B:
   park the check.
6. **What must be true before the release** (answer "A", 18:12). Shown: the test time rises 69
   to 95%, outside the 20% rule, so it falls under "or explained"; rollproof's half of "done"
   was put off, not met. A, recommended: the release waits for rollproof. This build ends with
   gofloor passing its own `check` and the row merged; rollproof then adopts that commit in its
   own session, and the release is tagged only when rollproof passes. The release reports
   rollproof's numbers: its findings, the time to a passing `check`, and the suppressions and
   exemption it needed. The maintainer decides on the row from those numbers. B: release when
   gofloor passes.

The maintainer then approved the changed design in four parts: the rule and how it is measured
("Yes, that all looks right", 18:31; section 4); what the adopter sees ("Looks right", 18:38;
section 5); inside the tool ("Looks right", 18:44; section 6); and the proofs, gofloor's own
work, the build and the release ("Looks right", after 18:44; sections 7 to 9). Before part 1 the
main session showed that under the new measuring run the three repositories give the same
findings on the same functions (trial 23). Part 1 held one choice for the maintainer's yes: a
test that fails in the measuring run does not fail the floor by itself.

Done now means: the row passes the three proofs of the 0.1 design's section 9.3; gofloor passes
its own `check` with the row on, and the row is merged; rollproof adopts the merged commit and
passes before the release is tagged; and the added test time, which is outside the 20% rule, is
stated as such and explained in the release.

### Decided in the writing, for the maintainer's ruling

These points are in the text and neither round showed them to the maintainer.

1. **What a unit is** (section 4.1). The outermost function literal that stands outside every
   function declaration is a unit of its own; a function named `_` is not judged.
2. **What the reading drops** (section 6.2). A profile line that names a file `Judge` does not
   judge is dropped.
3. **What the read sample of this row means** (section 7.1).
4. **The name `function literal`, and the reach of one suppression** (sections 5.2 and 5.3): a
   function literal prints as `function literal`, and one suppression silences every finding of
   `crap` at its line.
5. **The full rules for the form of an entry of `crap.exempt`** (section 5.4). Round 2 said
   "tighter matching" and gave three rules; the text gives all of them.
6. **The `Reproduce:` line of `crap`, and how failed tests of the measuring run are named**
   (section 5.2): the command of the measuring run without `-json` and with `-cover` in place of
   the profile flag, for the packages of the failed tests, after one line for each failed test.
7. **The message for a function whose file no test binary wrote coverage for** (sections 4.5
   and 5.2), and that from 30 branches such a function gets the message of the cap instead.
8. **A suppression silences `crap` whatever `lint` says of its form** (section 5.3), when it
   names `crap` and stands at the end of the line; a comment that names every rule does not
   name `crap`.
9. **The limits of section 4.6 beyond those that part 1 of either round listed** (round 1's
   showed statements, not paths; a test that checks nothing; splitting; and a function near the
   limit that changes sides): package initialisation counts; coverage is this host's; a helper
   process that runs the test binary is measured; an example with no output line is not; each
   module alone; tests behind a discovered tag; a file edited during the run; and, among the
   ways past, a file behind a discovered tag beside a stub, a hand-written file under a
   generated header, a `//line` directive that names a hand-written file, code in a folder
   gofloor does not search, a suppression on any judged function of 5 branches or more, a file
   that imports `"C"` beside a stub, and `crap.exempt` on every folder.
10. **The options and picks of section 14** for `internal/settings`, `internal/suppress` and
    `internal/report`, among them the operation of `settings` that checks each entry against
    the files found; and, beside them, the alias `crap.Place` for `suppress.Place` (sections
    6.2 and 14) and the operation of `repo` that gives the files the floor's build compiles
    (section 6.2).
11. **"Linux" in the table of outcomes means the target, linux/amd64** (section 5.6), as the
    field `OnTarget` of part 3 says.
12. **The note on the summary line** (section 5.1): the order of its counts, the count
    `<n> not measured on this host` off the target, and the count of failed tests of the
    measuring run. The units judged are counted from the files alone, so the count is the same
    on every host, and the units not measured on a host are among them.
13. **How the gap names its functions** (section 5.6): each under the check, with an entry under
    "Not verified on this host".
14. **Which files the counts read** (section 6.2): `Judge` and `Exempt` both read every Go file
    of the module that the Go command may build and that is not a test file, so that the count
    on the line and the count in the listing agree. The comment on `Judge` that part 3 showed
    said that it reads the files the floor's build compiles; it is corrected.
15. **When `test` could not run, `crap` still runs** (section 5.5), since only a failed or
    not-run `test` stops it in the table of outcomes.
16. **The further fixtures and tests of section 7** beyond those part 4 named.
17. **How an unused suppression is reported** (section 5.3). Part 2 of round 2 showed which
    suppression counts as unused. The text adds: it is a finding of the row `nolintlint`,
    printed under the check `crap`, in golangci-lint's form of message; a comment that also
    breaks the one form is reported by `lint` as well; and it is not reported in a generated
    file, nor with the row `nolintlint` switched off.
18. **With the row `test` switched off, `crap` runs** (section 5.5). Only the harness does
    that. The earlier text made `crap` `not run` there.
19. **The declaration of `test` gains the note `the tests failed`** (section 6.4), for the
    runner to print on the `crap` line. Part 3 said "`test`: nothing"; what it does and what it
    prints do not change.
20. **A package that fails in the measuring run with no failed test is counted and named**
    (sections 5.1 and 5.2), as when a test calls `os.Exit` with a code other than 0. Part 3
    named only the tests that failed.
21. **When no file of the module compiles on the host with cgo off and no tags, `crap` starts
    no run** (section 6.1). Off the target each unit of 5 branches or more is then the gap; on
    the target no file is then judged.
22. **The `error` row of the table of outcomes** (section 5.6) is worded to hold every error of
    sections 6.1 and 6.2, which part 3 listed and the row that part 2 showed did not, and one
    that neither showed: suppressions that could not be read (section 14).
23. **The maintainer decides on the row twice** (sections 7.1 and 8): at the pull request,
    whether it merges, from the evidence of section 7.1, as part 4 said; and before the
    release, whether the release ships with it, from rollproof's numbers, as ruling 6 said.
    Neither said that these are two decisions.
24. **Four small states.** A file that `Judge` reads and cannot read, and a file of the floor's
    build outside every exempt folder that does not parse, are each an `error` (section 6.2).
    The entries of `crap.exempt` are checked also with the row `crap` switched off (section
    5.4). An unused suppression is reported whenever `crap` reaches `Judge`, also when it
    started no measuring run (section 5.3). A package whose build failed in the measuring run
    is not named among the packages that failed (section 6.1).
25. **Four wordings of the approved parts, changed without a change of meaning.** The `FAIL`
    row of the table of outcomes says "and no suppression silences it", where part 2 showed "A
    function is refused" (section 5.6). Stage 2 of the build names the entry check and the
    listing with the setting, where part 4 named the setting alone (section 8). The functions
    of every fixture lie in a subfolder, those of the four that part 4 named among them
    (section 7.3). And the 0.1 design names `crap` as "one more" check whose answer can change,
    a third where its section 10 counts two, where part 4 said "a second" (section 9).

## 3. Background

**The metric.** Alberto Savoia and Bob Evans published the CRAP score in 2007 (section 13). The
formula stands in part 2 of Savoia's series "Pardon My French, But This Code Is C.R.A.P." (19
July 2007), for one method, with `comp` its cyclomatic complexity and `cov` the percentage of it
that tests cover:

```
CRAP = comp² × (1 − cov/100)³ + comp
```

They measured basis path coverage. The threshold and how to read it stand in a later post that
introduces the crap4j plug-in (2 October 2007), under two headings. Under "Individual Method
Interpretation" the authors write that they "decided to INITIALLY use a CRAP score of 30 as the
threshold", and give a table of the coverage "required to stay below the CRAP threshold":
complexity "0 – 5" needs 0%, 25 needs 80%, 30 needs 100%, and for "31+", "No amount of testing
will keep methods this complex out of CRAP territory." Complexity 5 at 0% and complexity 30 at
100% both score exactly 30, so the table lets a score of 30 pass. (Its row "15 | 57%" scores
32.9 by the formula.) Beside the table they write: "we don't recommend having zero tests – even
for simple methods of complexity 5 and below … the CRAP metric will be more useful if it
highlights the truly crappy and risky code". Under "Aggregate (Project-Level) Interpretation"
they write that they "report the percentage of methods above the CRAP threshold (i.e., all
methods with a CRAP score of 30 or higher)", and: "Project wide, we allow up to 5% crappy
methods before labeling the entire project as crappy", adding that they may "let people set
their own thresholds". The post's disclaimer calls "The CRAP metric and the crap4j plug-in"
"highly experimental" and the numbers "a starting point". The maintainer kept "30 or higher"
with both passages and the 5% rule before them (section 2, ruling 2). Under the 5% rule each of
gofloor (6 of 334 functions, 1.8%), rollproof's root module (13 of 655, 2.0%) and the canary (26
of 752, 3.5%) would pass as a project.

**fallow.** fallow computes the same formula (`crates/engine/src/health/scoring.rs`, lines 832
to 841, at commit `5fa1db8`). It rounds the score to one decimal and compares the rounded score
(lines 364 and 466), so it reports a function at a rounded score of 30 or higher, as an error by
default; in exact terms its limit is 29.95. Its complexity is McCabe's. Its unit is each
function, method, arrow function and closure alone ("Each function/method/arrow gets its own
independent complexity frame", `crates/extract/src/complexity.rs`, line 4), and since fallow
3.26.0 each statement of measured coverage counts only for the innermost function that holds it
(its change log, entry #2620). Its coverage comes from a coverage file of another tool, or, with
none, from an estimate of 85, 40 or 0 percent. Its change log shows where its trouble came from:
the estimate, which gave false failures (#3822); and the matching of a foreign coverage file to
functions, which once fell back to the estimate in silence (#166), and once scored as fully
covered a function to which the file attributed nothing, a false pass (#2453). A reviewer also
reports entries in which the estimate gave false passes, crediting a module that only a mock
reached (finding 3.8). gofloor has no estimate. It still matches the profile's names to files; a
failed match refuses or leaves a gap, never a pass (section 6).

**What Go gives.** `go test -coverprofile` writes, for each block of statements, its position,
its number of statements and a count. By default a test is credited only with its own package;
`-coverpkg=./...` credits every test of a run with every package of the module that the run
builds, a package the run only imports included (trials 18 and 22). Without the race detector
the profile's mode is `set`, so a block's count is 0 or 1; with it the mode is `atomic` (trial
35). `go tool cover -func` reports one percentage for a function declaration and folds closures
into it (trial 35). Go measures statements, not paths.

**The probe.** On 2026-11-29 a throwaway tool measured what the rule would refuse, on rollproof
at commit `f4fdd61`, the canary `github/gh-actions-lock` at `90ae563`, and gofloor at `c27e2c3`.
rollproof and the canary ran under the machine's go1.27.3, and gofloor under go1.27.4, which its
`go.mod` names; gofloor itself would set go1.27.0 for rollproof and go1.26.7 for the canary,
from their `go` lines, and neither was on the machine. Its runs used the race detector with
module-wide coverage. The probe's coverage percentages agreed with `go tool cover -func` on all
27 profiles it read, with no mismatch. The probe judged the files its profile named; it set
aside a file the profile did not name (finding 3.7). On these three commits those are the files
the floor's build compiles: a run in the measuring form, which compiles those files on the
target (section 4.1), gave the same functions (trial 23). With module-wide coverage and closures
folded:

| Module | Functions | Refused | Tests could clear | 30 branches or more |
|---|---|---|---|---|
| gofloor | 334 | 6 | 1 | 5 |
| rollproof, root module | 655 | 13 | 9 | 4 |
| rollproof, module `proofs` | 354 | 125 | 120 | 5 |
| canary | 752 | 26 | 18 | 8 |

"Tests could clear" counts the refused functions of fewer than 30 branches. gofloor's one is
`main`, which exits on every path, so no test can run it as it stands (section 8).

rollproof's root count is 13 in exact arithmetic. The probe counted 12: for one function with
25 branches and 52 of 65 statements run, the score is exactly 30, and the probe's
floating-point score was 29.999999999999996. So the design computes in whole numbers (section
4.4). The module `proofs` holds programs run by hand: none of its 4,370 statements ran, and
115 of its 125 refused functions are in `package main`.

What the probe and the trials after it settled:

- **The measuring form gives the same counts.** One run of each module in the form of section
  6.1 gave the same units and refused the same functions, 6, 13, 125 and 26; one function in the
  four modules differs in its statements run, rollproof's `(*marks).sync`, 7 against 8 of 8
  (trial 23).
- **Other packages' tests must count.** With each test credited only with its own package the
  probe's records refuse 51 functions in the canary against 26, 7 in gofloor against 6 (the
  seventh is `floortest.RunTests`), 13 in rollproof's root against 13, and 125 in `proofs`
  against 125. A reviewer found that all 25 extra functions of the canary are run by the
  in-process tests of its package `main`, ten of them by nothing else (finding 12.2).
- **Closures fold.** By the maintainer's ruling 3. The counts with closures folded and with each
  closure alone:

  | Module | Refused, closures folded in | Refused, each closure alone |
  |---|---|---|
  | gofloor | 6 | 4 |
  | rollproof, root | 13 | 12 |
  | rollproof, `proofs` | 125 | 126 |
  | canary | 26 | 25 |

  Six functions are refused only because of folding: gofloor's `lint` (29 branches alone, all 81
  statements run) and `vulnDB` (28 alone, 59 of 64 run), rollproof's `serve`, two in `proofs`,
  and the canary's `WriteJSON` (findings 1.1 and 3.4). Scored alone, `proofs` also refuses some
  closures as units of their own.
- **The limit.** By the maintainer's ruling 2. The counts at "30 or higher" and at "above 30":

  | Module | Refused at "30 or higher" | Refused at "above 30" |
  |---|---|---|
  | gofloor | 6 | 5 |
  | rollproof, root | 13 | 10 |
  | rollproof, `proofs` | 125 | 89 |
  | canary | 26 | 22 |

  Of those 44 functions, 43 have exactly 5 branches and no statement run (gofloor's `main` is
  one); the other is rollproof's `setUp`, 25 branches at exactly 80%.
- **From 30 branches the rule is a cap.** Of the 45 functions refused in gofloor, rollproof's
  root and the canary, 17 have 30 branches or more and tests run 75 to 100% of their statements
  (5 of gofloor's 6), 21 have no statement run, and 7 are run in part. A clause that let full
  coverage pass would spare exactly 4 of the 17: gofloor's `test` and `lint`, and rollproof's
  `validate` and `ParseLine`. These are a reviewer's recounts (findings 1.2 and 12.7); the
  drafter repeated them on the records of trial 23.
- **Time.** Wall time and CPU time (user and system), the median of three runs, in seconds, of
  three forms of one test run of each repository (trial 21). T is `test` as released: `-race`,
  no coverage. X is the earlier design: `-race` with `-coverpkg=./... -coverprofile`. N is the
  measuring run of this design: `CGO_ENABLED=0`, no `-race`, with `-coverpkg=./...
  -coverprofile`.

  | Repository | T wall / CPU | X wall / CPU | N wall / CPU |
  |---|---|---|---|
  | canary | 4.0 / 8.7 | 4.1 / 9.9 | 2.8 / 4.7 |
  | rollproof | 42.6 / 20.7 | 42.6 / 21.6 | 39.1 / 11.7 |
  | gofloor | 56.9 / 251.4 | 56.8 / 259.3 | 53.8 / 247.2 |

  So coverage inside the race run costs 0 to 3% wall time and 3 to 14% CPU time on these three,
  and a measuring run of its own adds to the wall time of `test` as released 71% on the canary,
  92% on rollproof and 95% on gofloor, and to its CPU time 54%, 56% and 98%. These come from the
  medians before rounding; the canary's wall times are 3.97 s for T and 2.82 s for N. The
  figures shown to the maintainer, 69%, 92% and 95%, divide by X; only the canary's differs. The
  earlier text said "Coverage added no time that these runs could show". That was wrong for
  single packages: gofloor's `internal/osv` took 14.9 s with no coverage, 15.2 s with its own
  and 21.4 to 22.1 s with module-wide coverage, on every run, and gofloor's packages other than
  `cmd/floor` summed to 42.1 to 43.1 s plain against 49.9 to 53.8 s module-wide. The wall time
  hid it because `cmd/floor` sets the wall time and runs beside the others on 16 cores (finding
  3.2). The 0.1 design's 20% rule asks the median of five runs (its section 9.6); these are of
  three.
- **Coverage is not quite repeatable.** In the probe's repeated runs of the three repositories
  no verdict changed between the runs of one module; in rollproof's, one or two functions
  changed by one statement from run to run. A constructed function swings by ten statements
  between runs (trial 24).

## 4. The rule

### 4.1 What is judged

A unit is one of:

- a function or method declaration with a body, whose name is not `_`;
- a function literal that stands outside every function declaration, in the value of a
  package-level variable or elsewhere, such as inside a constant's expression (trial 41). The
  outermost such literal is the unit.

A function literal inside a unit counts toward that unit: its branches and its statements are
the unit's. This is what `go tool cover -func` and gocyclo do for a declaration. Go measures
no coverage for a function named `_`, which nothing can call (trial 14).

The units judged are those of **the files the floor's build compiles**: the Go files of the
module that are not test files (a name that ends in `_test.go`) and that `build` compiles for
linux/amd64 with cgo off and none of the discovered tags (0.1 design, section 5, rules 3 and 5).
These are the files that every host analyses, so every host judges the same units. On the
target the measuring run compiles exactly these files of the module's searched folders, since
it has that build's system, architecture, cgo setting and tags; trial 22 shows it for the kinds
of file it tried. It can compile packages outside those folders too, whose lines are dropped
(section 6.2). Section 4.5 says what happens to the units of other files.

### 4.2 Branches

The number of branches of a unit is 1, plus one for each of these inside it:

- an `if`, a `for` and a `for ... range`;
- a `case` of a `switch` or of a `select` that is not `default`;
- an `&&` and an `||`.

This is the count of gocyclo v0.6.0, read in its source (section 13). It is counted from the
syntax tree alone.

### 4.3 Coverage

A unit's statements are those of the profile's blocks that begin inside the unit, from its
`func` keyword to its closing brace. A statement was run when its block ran at least once, in
any test binary of the one measuring run (section 6.1). So a test in one package counts for a
function in another.

The blocks are assigned by where they begin because the two supported Go releases place them
differently: go1.26.0 begins a function's first block at the body's opening brace, and
go1.27.3 at its first statement (section 10, trial 6). On gofloor's own code the two gave
every one of 334 functions the same statements and the same statements run (trial 7).

A unit with no statement is run in full.

### 4.4 The score and the limit

With `b` the unit's branches, `s` its statements and `r` those the tests ran, the unit is
refused when

```
b² × (s − r)³ + b × s³  ≥  30 × s³
```

and, for a unit with no statement, when `b ≥ 30`. This is the published formula with both
sides multiplied by `s³`, so the comparison is made in whole numbers of any size and nothing
is rounded at the limit. The limit is 30 in both profiles. No setting moves it.

What follows from the formula:

| Branches | The tests must run |
|---|---|
| up to 4 | nothing |
| 5 | at least one statement |
| 6 | more than 12.6% of the statements |
| 8 | more than 29.9% |
| 10 | more than 41.5% |
| 15 | more than 59.5% |
| 20 | more than 70.8% |
| 25 | more than 80.0% |
| 29 | more than 89.4% |
| 30 or more | refused whatever the tests run |

The percentages are rounded to the nearest tenth: at 6 branches the limit is 12.64%, and at 15
it is 59.45%. The comparison above is exact, and the finding gives the exact number of
statements. For a refused unit with fewer than 30 branches, the finding gives the smallest
number of statements `n` for which the comparison is false with `r = n`.

### 4.5 What is not judged, and a file the profile does not name

Each of these is counted on the check's line (section 5.1), and none can fail. A unit to which
more than one applies is counted under the first:

- **A unit in an exempt folder** (section 5.4).
- **A unit in a generated file,** one that Go's `ast.IsGenerated` marks, as `lint` leaves such
  a file out.
- **A unit in a file that a `//line` or `/*line` directive touches:** a file that holds one,
  and a file of the same package whose base name a directive gives. Go writes the blocks
  after a directive under the package's path and the base name of the directive's file; in
  the trials go1.26.0 gave them the directive's lines and go1.27.3 the file's own (trials 15
  and 17). So the profile does not say which file they came from, and they fall on a file of
  that name in the package when there is one, where they can match a block of that file in
  position and count (trial 32). `lint` already refuses such a directive outside a generated
  file (0.1 design, section 7, rule 6), so there the run fails on it whatever `crap` does.
- **A unit in a file outside the floor's build:** a file for another system or architecture,
  one that imports `"C"`, or one whose build line needs a tag that the floor's build does not
  set: a discovered tag, `ignore`, `tools`, or a tag the Go command sets for other builds, such
  as `cgo` or `race`. A file whose build line the target meets, such as `linux` or `amd64`, is
  in the build and is judged. This holds on every host, also on one whose test runs compile the
  file. A file behind a discovered tag is analysed by `build`
  and `lint` (0.1 design, section 5, rule 3), but no test runs with such a tag (rule 4), so
  there is no coverage to judge. A file that does not parse among them adds nothing to the
  count.

A file behind `!race` or `!cgo` is in the floor's build, and the measuring run compiles it, also
in a package with no test file (trial 22). The case of a file that no test run compiled, which
the earlier design had, does not arise on the target.

What remains is a judged file that the profile does not name. For a unit that holds a statement
in such a file there are two cases:

- **On the target, the unit is judged as run by no test.** With no statement run the
  comparison of section 4.4 does not depend on the number of statements: the unit is refused
  from 5 branches. On the target the measuring run compiles every judged file, so the profile
  leaves one out only when no test binary wrote coverage for it. The case met in the trials:
  every test binary of the module has a `TestMain` that exits without calling `m.Run` (trial
  27). One other test binary that runs is enough to name the file, at 0 (trial 22). With fewer
  than 30 branches the message is
  `<name> has <n> branches; no test binary wrote coverage for its file` (section 5.2).
- **On another host, a unit of 5 branches or more cannot be measured, and that is a named gap:**
  the measuring run there did not measure it, whether its file is not compiled on that host or
  its package did not build there. It is named as not measured on this host and counted on the
  line (sections 5.1 and 5.6). A unit of fewer than 5 branches passes, since no run could refuse
  it.

A unit whose body holds no statement passes on every host, whatever the profile names: it has
one branch, so the clause of section 4.4 for a unit with no statement never refuses one.

### 4.6 Limits

- **Statements, not paths.** The authors measured basis path coverage. Go's figure can be
  higher or lower than theirs: one `if` around ten statements that the test does not take gives
  Go 23.1% and basis paths 50% (trial 38), while a function of 6 branches whose last `if` holds
  200 statements gives Go 6.1% and a score of 35.8, refused, where 5 of 6 basis paths would give
  6.17. Go's coverage also does not see inside `a && b`: the statement ran, whichever side
  decided it (trial 35). fallow makes the same substitution.
- **Run is not checked.** The score shows that a test binary ran the code, not that a test
  checks anything. A test with no assertion clears a finding.
- **Package initialisation counts as a test.** Whatever an `init` function or a package
  variable's initial value calls is covered in every test binary that links the package. An
  `init` that calls a function under `testing.Testing()`, in a package with no test, gave that
  function 93.8% through one empty test of another package; a lookup table built at start does
  the same with no guard and looks like ordinary code (trial 26).
- **Splitting untested code passes.** A function of 20 untested branches cut into seven of at
  most 4 passes. The rule cannot tell a good split from this one; review can.
- **From 30 branches the rule is a cap on branches.** The 0.1 design ruled a complexity score
  out as a convention (its section 3). The maintainer chose the published formula knowing this
  (section 2, decision 3 and ruling 2). In the three repositories outside `proofs`, 17 of the 45
  refused functions are refused for their size, with 75 to 100% of their statements run (section
  3, by a reviewer's recount that the drafter repeated). gofloor's five such functions are named
  in section 8.
- **The verdict can change between runs of the same code.** A function whose path depends on map
  order, scheduling, the time or randomness can run a different number of statements on each
  run. A constructed function of 10 branches and 29 statements that ranges over a map ran either
  12 or 22 of its statements, with a fixed seed, so it was refused on some runs and passed on
  others (trial 24). The three repositories did not change a verdict in the probe's repeated
  runs, and one function moved by one statement between the race form and the measuring form
  (section 3). The maintainer accepted this (section 2, ruling 5). The finding prints the
  statements run and their total, so such a change can be seen. The remedy is a test that takes
  the same path on every run, or a suppression with that reason.
- **Coverage is this host's.** A test that skips before it reaches a function counts nothing for
  it; what it ran before it skipped counts (trial 37). So a function can be refused on one host
  and pass on another, or be refused in CI and pass on the author's machine, wherever a test
  skips by the system or by the environment. By the files of expected skips, 26 of gofloor's own
  tests skip on Windows, 3 on macOS and 1 on Linux. The remedies are a test that runs there, a
  split, or a suppression with that reason, which no run reports as unused (section 5.3). The
  verdict that gates is CI's, on the target.
- **Tests that build only with the race detector or cgo do not count,** since the measuring run
  has neither.
- **A test that fails in the measuring run counts for what it ran, unless it panics or
  exits.** It does not fail the floor by itself (section 2, part 1 of round 2); `crap` names it
  (section 5.2). A package with a failing test is named in the profile with what the test ran
  before it failed (trial 22). A test that panics, or that calls `os.Exit` or `log.Fatal`, ends
  its test binary before it writes coverage, so every test of that package counts for nothing on
  that run; a test binary that the time limit ends still writes what ran (trials 43 and 46).
  Lost coverage can only refuse more functions, never pass more. Two correct tests that pass
  with `-race` alone failed with coverage added: one that runs its own test binary as a child
  and expects its exact output, which then ends with a `coverage:` line, and one that gives a
  child a clean environment and checks its standard error, which then holds `warning: GOCOVERDIR
  not set, no coverage data emitted` (trial 29). Both fail in the measuring form too.
- **A child that runs the test binary can be measured; a separately built program is not.** The
  Go command sets `GOCOVERDIR` for the test, and a helper process that inherits it and ends in
  `os.Exit` adds its counters (trial 30). A child that ran to the end of `m.Run`, and one given
  a clean environment, added nothing (trial 29). A program built without `-cover` gives no
  coverage. Go can measure one built with `-cover` and read back through `GOCOVERDIR` (trial
  34), so this is a choice of the design, not a limit of Go (section 11).
- **Never measured:** code that runs after `m.Run()` in a `TestMain`, since the profile is
  written inside `m.Run` (trial 33); code that only a benchmark reaches, or only an example with
  no `// Output:` line, since neither runs in a plain test run (trial 34; an example with an
  output line and a fuzz test's seed corpus are measured); and a `main` that exits on every
  path, which no test can run. gofloor's `floortest.RunTests` has 6 branches and 14 statements,
  of which tests run 3 and must run 2; by a reviewer's count the other 11 come after `m.Run`, so
  one more branch would leave no test able to clear it (finding 8.3).
- **Each module is measured alone.** A test in one module gives no coverage to a function of
  another, a nested module of integration tests included (0.1 design, section 5, rule 7).
- **Tests behind a discovered tag do not count,** since gofloor compiles them and does not
  run them (0.1 design, section 5, rule 4).
- **A file edited while the run goes can be misjudged on that run.** The profile's positions are
  the file's as it was compiled, and `Judge` reads the file as it is afterwards. A swap of a
  tested function and an untested one of the same length could pass a function that no test ran,
  with no error (reasoned by a reviewer, not tried; finding 6.5). It needs a local edit during a
  run; CI does not edit. No guard is built.
- **Ways past the rule that show in a diff and nowhere else:**
  - a file behind a discovered tag with a stub for the default build is only counted;
  - a file behind `cgo` beside a `!cgo` stub, or one that imports `"C"` beside a stub, is only
    counted, and the stub is judged, while a build with cgo ships and tests the real file
    (trials 22 and 40);
  - a hand-written file under a `// Code generated ... DO NOT EDIT.` line is only counted, as
    `lint` leaves it out;
  - a `//line` directive in a file under that line, when it gives the name of a hand-written
    file of its package, leaves that file only counted too, a function of 30 branches included
    (section 4.5; trial 32);
  - code in a folder gofloor does not search, a `testdata` package that the program imports
    among them, is seen by no check of the floor;
  - a `TestMain` or a test that rewrites the profile: the test binary can read the flag
    `test.coverprofile` and change the file after `m.Run`; one such `TestMain` of about 20 lines
    gave 100% to a function of 13 branches that no test calls, and under `-coverpkg=./...` it
    covers the whole module, so that only units of 30 branches or more are still refused (trial
    25);
  - an `init` or a package variable's initial value that calls the function (trial 26);
  - one in-process test of `main` that credits every package it reaches, since every test is
    credited with every package (section 3);
  - a suppression can stand, unreported, on any judged function of 5 branches or more;
  - and `crap.exempt` can name every folder of a repository but its root: exempting the folders
    that hold today's findings clears every finding, exempting 324 of 655 functions in
    rollproof's root, 538 of 752 in the canary and 224 of 334 in gofloor (section 5.4).

  Each needs a line that review can see, and the last two a written reason.
- **A package's own coverage percentage is nowhere printed or judged.**

## 5. What the adopter sees and touches

### 5.1 The summary line

`crap` is the seventh line of the summary, after `test`:

```
test              ok     42.6 s   host linux/amd64, seed 1846304985172261937
crap              FAIL   39.4 s   3 findings; 655 functions judged, 354 exempt
```

The example is made up: its seed and its times are invented, and its counts are those of
rollproof's two modules drawn as one. The `crap` line's time is the measuring run's own, so its
cost shows on every run. The note gives the findings when there are some, then the units judged,
then each of these when it is not zero, in this order: `<n> exempt`, `<n> in generated files`,
`<n> in files a line directive touches`, `<n> outside the target's build`, off the target `<n>
not measured on this host`, and, when the measuring run had failures, `<n> tests failed in the
measuring run`, `<n> packages failed in the measuring run`, or `<n> tests and <n> packages
failed in the measuring run` (`1 test` and `1 package` for one). A package is counted there when
it failed with no failed test and its build did not fail (sections 5.2 and 6.1). The units
judged are counted from the files alone, so their count is the same on every host; off the
target the units not measured are among them. With several modules each module has its own line,
as for every check.

### 5.2 A finding

```
crap
  crap (3): a function has many branches and tests run too few of its statements, or it has 30 branches or more
    Why: branchy code that tests do not run, or that is too large to test whole, breaks unseen at the next change.
    Fix: add tests that run more of the function's statements, or split it; from 30 branches only a split clears it
    internal/images/images.go:39:6  Store has 9 branches; tests run 0 of its 27 statements and must run at least 10
    internal/run/run.go:296:20  setUp has 25 branches; tests run 52 of its 65 statements and must run at least 53
    internal/config/validate.go:109:6  validate has 36 branches; from 30 branches no test clears it: split it
```

The three are real functions of rollproof at `f4fdd61`, with the probe's numbers. The defect
class, the reason and the fix are new in round 2, because the old ones were false for a function
refused only for its size. A finding stands at the unit's name; a method prints its name without
its receiver, since the position tells which it is; a function literal outside every function
declaration stands at its `func` keyword and prints as `function literal`. The score is not
printed: the author cannot act on it, and the two numbers beside it say the same.

A unit of a judged file that the profile does not name, on the target (section 4.5), has no
count of statements run. With fewer than 30 branches its message is
`<name> has <n> branches; no test binary wrote coverage for its file`. From 30 branches it is
the message of the third finding above, since no test clears such a unit.

The reason and the fix come from the ledger row (section 7.1); the position and the message
from the check.

When a test fails in the measuring run, the line says how many (section 5.1), and the check's
section names each failed test, then gives the seed and the command that reruns them:

```
crap
  Failed in the measuring run (crap judged the coverage that was written):
    ./internal/run  TestChildNormalEnd
  Seed: 1846304985172261937
  Reproduce: env GOTOOLCHAIN=go1.27.0 CGO_ENABLED=0 go test -shuffle=1846304985172261937 -coverpkg=./... -cover ./internal/run
```

The example is made up. Each failed test is named by its package, written as the `Reproduce:`
line writes a package, and its name. The `Reproduce:` line has the form of `test`'s
(`reproduceLine` in `internal/checks/gotest.go`; 0.1 design, section 7, rule 9): the measuring
run's command, without `-json` and with `-cover` in place of `-coverprofile=<file>`, so that the
author's rerun writes no file (trial 44), for the packages of the failed tests. These lines
print with any outcome of `crap`, below its findings when it has some.

A package can fail in the measuring run with no failed test. When a test calls `os.Exit` with a
code other than 0, or `log.Fatal`, the Go command reports the package as failed and names no
test, and the test binary writes no coverage, so its functions can read as run by no test
(trials 43 and 46). The time limit also fails a package with no failed test, but that binary
writes what ran (trial 46). Such a package is named in the same list, by its package alone, and
joins the packages of the `Reproduce:` line, so that the author sees why functions were refused.

### 5.3 The suppression

The one form of the 0.1 design's section 7, rule 6, with the name `crap`, at the end of the
line the finding stands on:

```go
func (s *runState) setUp(ctx context.Context) bool { //nolint:crap // <reason>
```

- gofloor's scan of suppressions accepts the name `crap` while the ledger holds the row, and
  refuses it as it does today when the row is off. Every other rule of the one form applies
  to it unchanged, and it may stand beside the names of lint rules.
- A suppression silences `crap` whenever the comment names `crap` and stands at the end of the
  line; a fault of its form is `lint`'s to report. A comment that names every rule does not name
  `crap`; `lint` refuses it in any case.
- It silences every finding of the row `crap` at that line, the finding of a unit whose file
  no test binary wrote coverage for included.
- golangci-lint reports no issue for the name. It logs a warning that it does not know the
  linter, which `lint` does not read; an author who runs golangci-lint directly, or in an
  editor, sees it (section 10, trial 11).
- So the check `crap` reports a suppression of `crap` that can never suppress anything: one
  that names `crap` and does not stand at the end of the line of a unit of 5 branches or more,
  in a judged file. A unit below 5 branches is never refused, and neither is a unit of any
  other file. It is a finding of the row `nolintlint`, whose reason and fix already say what
  to do, printed under the check `crap`, with the message
  `` directive `<the comment>` is unused for linter "crap" ``, which is golangci-lint's own
  form for a name it knows. A comment that also breaks the one form, one with no reason for
  example, is reported twice, by `lint` and by `crap`, as a space after `//` is reported
  twice today (0.1 design, section 9.5).
- A suppression on a unit of 5 branches or more that this run passes is not reported. Coverage
  differs between a machine and CI wherever a test skips (section 4.6), and a report here would
  leave a repository with no way to pass on both.
- It is not reported in a generated file, where no suppression is counted or judged today,
  nor with the row `nolintlint` switched off, as no suppression is judged then. In an exempt
  folder it is reported: no file there is judged, so a suppression of `crap` there can suppress
  nothing while the folder is exempt. It is reported whenever `crap` reaches `Judge`, also when
  it started no measuring run (section 6.1), and not when `crap` is `not run` or an `error`.
- The count under "Suppressions in this repo" lists `crap` by name with no change (tried,
  section 10, trial 11).

### 5.4 The exemption

```json
{
  "crap": {
    "exempt": ["proofs"],
    "reason": "Programs run by hand against a cluster."
  }
}
```

- `crap.exempt` is a list of folders, each given as a path from the root module's folder. The
  root module is the module that holds the directory the command is run in, and its folder is
  where `floor.json` is read (0.1 design, sections 4.2 and 4.3, and section 5, rule 7). In a
  repository with several modules the paths still start there, and an entry may name a folder
  of a nested module, or a nested module's own folder.
- An entry is a slash path that `path.Clean` leaves unchanged: not `.`, with no `..` and no
  backslash, and not absolute. It is compared element by element, with exact case, to the paths
  of the files that the search finds (0.1 design, section 5, rule 7), so `proof` does not match
  `proofs`. It names a folder when a Go file that is not a test file lies below it, and anything
  else is exit code 2: an empty entry, `proofs/`, `./proofs`, the path of a file, a folder with
  only test files, a folder gofloor does not search. So is an entry twice, an entry at or below
  another entry, and an entry with no `reason`. The Go files are those the Go command may build,
  which gofloor reads for the count of suppressions (0.1 design, section 7, rule 7).
- The check of the entries is made on every run of `check` and of `fix`, before the checks, as
  invalid settings are, so that an entry does not outlive its folder. Its cost: an agent that
  removes the last Go file that is not a test file from an exempt folder is stopped with exit
  code 2 on `fix` as well as on `check`. The instruction file tells it not to edit `floor.json`
  and, for exit code 2, not to change code, so it must stop until an owner removes the entry.
- Every unit at or below an exempt folder is exempt, in whichever module its file lies, a
  nested module included.
- A list with an entry is looser than the profile, so it needs a `reason` in the same object,
  by the rule of the 0.1 design's section 6.3. A `reason` beside no entry is exit code 2, by
  the same rule.
- Only `crap` leaves the folder out. Its code is still built, linted, scanned and tested, and
  its tests count toward the coverage of every other function.
- A suppression of `crap` in an exempt folder is reported as unused (section 5.3). So exempting
  a folder that holds such suppressions makes each of them a finding of the row `nolintlint`
  until it is removed.
- Every run of `check` that reaches the checks lists each entry, whatever checks are named
  and whatever their outcomes, under "Not verified, allowed by floor.json", with the number of
  units at or below it over all modules:

  ```
  Not verified, allowed by floor.json
    crap: 354 functions in proofs are exempt
      Reason: Programs run by hand against a cluster.
      Left unchecked: whether tests run the branches of those functions.
  ```

  gofloor counts them before the checks, from the files alone, as it counts the suppressions
  (0.1 design, section 7, rule 7): every unit of section 4.1 at or below the folder, in the
  files that `Judge` reads (section 6.2). A file that does not parse adds nothing to the count;
  a file that cannot be read stops the run with exit code 2 before the checks, as it does for
  the count of suppressions. The folder and the reason are escaped where the entry is built (0.1
  design, section 7, rule 11). The run's `Result:` line is not changed by an exemption: the
  check ran, and its outcome is its own. With the row `crap` switched off, which only the test
  harness does, there is no listing; the entries are still checked.

The cost, as ruled (section 2, ruling 4): the design never checks that an exempt folder holds
code that no test runs. A new file in an exempt folder is exempt with no change to `floor.json`,
and no entry is ever reported as no longer needed while its folder holds a Go file that is not a
test file. The count in the listing on every run is the only trace, and review of it stays with
the repository's owners. What exempting the folders that hold today's findings would do, by a
reviewer's recount of the probe (finding 11.1):

| Repository | Folders that hold a finding | Findings cleared by exempting them | Functions exempted |
|---|---|---|---|
| rollproof, root | 8 | all 13 | 324 of 655 |
| canary | 9 | all 26 | 538 of 752 |
| gofloor | 5 | all 6 | 224 of 334 |

The exemption is not the file of exempted old findings that the 0.1 design puts off (its section
2, point 6): it names a folder for a stated reason, not a list of findings that happened to
exist. It is looser in one way: an exempt folder also takes in every new function, where such a
file freezes the findings it lists (section 9).

### 5.5 When it runs

- `crap` runs after `test`, and `test` is the one check it lists as stopping it.
- When `test` failed, `crap` is `not run: the tests failed`. A failing run's coverage is
  partial, and its findings would be noise beside the failure.
- When `test` was `not run`, `crap` is `not run` with the same note: `no packages`,
  `a compromised dependency` or `the build failed`. This is a new rule of the runner for
  every check: a check is `not run` when a check it lists was `not run`, with that check's
  note. The runner applies it after its own test for a module with no packages, so it changes
  no line of 0.1: there the one listed check that can be `not run` is `build`, in a module
  with no packages, and the checks that list it already read `no packages`.
- So the line names the first cause that applies of: no packages; a compromised dependency;
  the build failed; the tests failed.
- When `test` could not run or is a gap, `crap` runs: its measuring run is its own, and the
  table of section 5.6 decides.
- With the row `test` switched off, which only the test harness does, `crap` simply runs. The
  runner leaves a switched-off check out of what a check lists, as it must go on doing for the
  proofs of the rows `build` and `compromised`. Proof 2 of the row `test` needs no change
  (section 7.2).
- `go tool floor check crap` runs `compromised`, `build` and `test` before it.
- The scheduled scan of the workflow, `check vulnerabilities compromised`, does not run it.
- `fix` repairs nothing for it.

### 5.6 Outcomes

The first row that applies decides:

| Case | `crap` is |
|---|---|
| `test` failed or was not run | `not run` |
| The measuring run could not run; on the target, it could not build a package of the module; its coverage, a file of the module or the suppressions could not be read; or a file of the floor's build outside every exempt folder does not parse | `error` |
| A function is refused and no suppression silences it, or a suppression is reported as unused | `FAIL` |
| No finding, the host is not Linux, and a function of 5 branches or more could not be measured there | `gap` |
| Otherwise | `ok` |

"Linux" here means the target, linux/amd64, as the field `OnTarget` of section 6.2 says.
Sections 6.1 and 6.2 give each cause of an `error`, and section 14 the one of suppressions that
could not be read. Coverage that does not fit the files, which is errors 2, 4 and 5 of section
6.2, counts in the table as coverage that could not be read. A finding is a refused unit that no
suppression silences, or a suppression of `crap` that section 5.3 reports. A test or a package
that failed in the measuring run is not a finding (sections 4.6 and 6.1).

The gap names each function that could not be measured, under the check, as `<file>:<line>:<col>
<name> has <n> branches; not measured on this host`, and gives one entry under "Not verified on
this host", as the gaps of `test` do. When there is a finding and a function could not be
measured as well, `crap` is `FAIL` and the gap is listed, as for `test`. An `error` is exit code
2 and a gap in CI is exit code 2, by the rules of the 0.1 design's section 4.4. Of the units
judged, nothing in this table passes one that a measurement could have refused, unless a
suppression silences it. The listing of section 5.4 is printed in every case.

## 6. Inside the tool

### 6.1 The measuring run

After `test`, unless it failed or was not run (section 5.5), the check `crap` starts one test
run of its own:

```
env GOTOOLCHAIN=<the module's> CGO_ENABLED=0 go test -json -shuffle=<seed> -coverpkg=./... -coverprofile=<file> ./...
```

- The seed is the one `test` computes from the module (`repo.Seed`; 0.1 design, section 5,
  rule 11), so the order is the same. The environment is otherwise that of `test`'s runs, with
  cgo off (`tools.Go.OnHost`; 0.1 design, section 8): no race detector, no build tags.
- The profile goes in a folder of the run's own under the system's temporary folder, made as the
  fetch makes its folder (`os.MkdirTemp`, `internal/tools/gocmd.go`), and is removed when the
  check returns (section 6.3).
- When no file of the module compiles on the host with cgo off and no tags, `crap` starts no
  run. It judges that from the host's plan, as `test` does before it starts any command:
  `repo.PlanHost` with cgo and the race detector off gives no package. This includes the case in
  which `test` reads a gap without a command, and the hosts where `test`'s first run compiles
  only files that need cgo or `race`, such as macOS when the module's files for it import `"C"`:
  there `test` runs, and the measuring run has nothing to compile. The Go command would find no
  package to test, as it does on Linux with cgo off in a module whose only files import `"C"`
  (trial 46): it prints nothing on standard output, exits with failure and writes no profile
  (trial 43), which would read as a run that could not run. The check then
  gives `Judge` an empty `Profile`, and each unit of 5 branches or more is the gap of section
  4.5. On the target no file is then judged.
- What it reads from the run: the profile, and the names of the tests that failed and of the
  packages that failed with no failed test (section 5.2). A package whose build failed is not
  among them: the reader keeps it apart, and the next item says what it means. It reads the
  stream with the reader `test` already has (`decodeEvents` and `readFailures` in
  `internal/checks/gotest.go`) and judges the run as `test` judges each of its runs
  (`judgeRun`; 0.1 design, section 5, rule 10). A run that could not start or was stopped,
  printed a line that is not a test event, could not build a package outside the module, or
  exited with a code that no failure in its stream explains, could not run, and `crap` is
  `error`. When the Go command cannot write the profile it exits with failure and no event
  (trial 39), which is such a run.
- A failed build of one of the module's packages in this run is an `error` on the target, where
  the floor's build has already passed on the same files. On another host the packages that did
  not build were not measured, which is the gap of section 4.5. Under `-coverpkg=./...` a
  package that does not compile, in the run or only imported by it, fails the build of every
  test binary of the run (trials 9 and 31), and the Go command still writes the profile, with
  its mode line alone (the record of trial 9); every function of 5 branches or more is then
  named in the gap. A setup failure, such as a package whose files the host's constraints
  exclude, and a test file that does not compile fail only their own package (trial 31).
- A failed test is not a failure of `crap` (section 4.6), and neither is a package that failed
  with no failed test. Its name goes into the check's section with the `Reproduce:` line
  (section 5.2), and the count into the note.

The profile repeats a block's line for each test binary that holds the block (trial 2): the
probe's gofloor profile holds its 3,024 blocks in 34,672 lines (2.4 MB) and the canary's its
6,072 blocks in 109,392 lines (8.7 MB), in either form. `Judge` reads it as a stream and merges
the lines by position. A profile line is read from its end, since a file name can hold spaces
and colons: Go wrote `example.com/tj/p/a:1.2,3.4 5 6.go:4.2,4.11 1 1` for a legal file name
(trial 36).

### 6.2 The scoring package, `internal/crap`

One call takes what the check has and returns what it prints:

```go
// Judge reads the Go files of a module that are not test files, and the profile of
// the measuring run, and gives what the check prints. Files names those the floor's
// build compiles.
func Judge(in Input) (Verdict, error)

type Input struct {
    Module   *repo.Module
    Files    []string // the files the floor's build compiles
    Profile  string   // the profile's path
    OnTarget bool     // the host is linux/amd64
    Exempt   []string // the folders of crap.exempt
    Nolint   []Place  // where a suppression names crap
}

type Verdict struct {
    Findings   []Finding // refused functions no suppression silences, with their messages
    Unused     []Place   // suppressions that can never suppress anything
    Unmeasured []Finding // off Linux: functions of 5 branches or more not measured there
    Counts     Counts    // judged, exempt, generated, line directive, outside the build
}

// Exempt counts the functions at or below each exempt folder, for the listing.
func Exempt(m *repo.Module, folders []string) (map[string]int, error)
```

The comment on `Judge` differs from the one part 3 showed, which said that it reads the files
the floor's build compiles: it reads more, to count the units outside that build (below). This
replaces the interface of the earlier text, which had seven operations and a `Coverage` value
that `test` filled; round 1 approved four of the seven, and the writing added three. `Place` is
the place of one suppression as `suppress.Places` gives it (section 6.4); `crap` declares it as
an alias of `suppress.Place`, so the check hands the list on unchanged. A `Finding` holds a
file, a line, a column and a message, which the check copies into its own findings.

`Files` comes from the tag plan the check already has, `in.Tags` (`repo.TagPlan`). Its
`Compiles` maps each file of the module's `BuildFiles` that some tag set compiles for the target
to the indexes of those sets, in the order of `Sets`, whose first is the empty set when any file
compiles with no tag (`internal/repo/tags.go`). A file the floor's build compiles with none of
the discovered tags is one whose first index is 0 while `Sets[0]` is empty; a file whose build
line the Go command cannot evaluate, which the comments of `internal/repo/tags.go` call "a file
Go cannot judge", counts as one, since it compiles under the empty set alone. `Files` is those
files that are not test files. `repo` needs no new reading of the files; it gains one small
operation of `TagPlan`, `Untagged() []string`, that gives the list, so that the reading of
`Sets` stays in the part that makes it.

`Judge` reads every Go file of the module that the Go command may build and that is not a test
file, and `Exempt` reads the same files, so that the count on the line and the count in the
listing agree. Both hold an entry of `crap.exempt` against a file's path from the root module's
folder, which they form from the module's own path there (`Module.Path`) and the file's path in
the module. Each unit goes to the first bucket of section 4.5 that applies, with
`Files` deciding which are outside the build; the others are judged. Both sides of the
comparison of section 4.4, the messages, and the suppressions held against the findings are
inside the package. `OnTarget` decides the case of a judged file that the profile does not name:
on the target its units of 5 branches or more are refused, and off it they go to `Unmeasured`.

What makes `crap` an `error` from `Judge`:

1. the profile is missing, cannot be read, or holds a line that is neither its mode line nor a
   block; an empty `Profile`, which the check gives only when it started no run, is no error:
   no file is then named by a profile (section 4.5);
2. one block has two different numbers of statements;
3. a file that `Judge` reads cannot be read, or a file of `Files` outside every exempt folder
   does not parse, in which case it cannot be told whether the file is generated;
4. a block of a judged file lies in no unit;
5. a unit of more than one branch has no block, in a judged file that the profile names.

The last two mean that a file changed during the run or that gofloor misread it, and neither is
ever a pass; the probe met neither in 2,095 units, and a reviewer's trials of about 30 kinds of
function body met neither (trial 42). A file in an exempt folder is not judged, so one that does
not parse adds nothing to the count and is no error.

For error 3: gofloor's parser is never that of an older release than the module's toolchain (0.1
design, section 8, mechanic 7), so no file is refused here only because an older Go built gofloor.

A profile line that names a file whose units `Judge` does not judge is dropped, whatever the
file. Such a line can only withhold coverage from a unit and never give it, so dropping it
cannot turn a refusal into a pass. The cases met in the trials:

- a `testdata` package that a test imports (trial 5);
- a package of another module of the repository, which a local `replace` brings into the
  run: its files belong to that module's own run (trials 16 and 42);
- a package in a folder that an `ignore` directive names, which a test imports (trial 42);
- the name of a grammar file that a `//line` directive in a generated parser gives (trial
  15);
- a file that section 4.5 does not judge.

A `//line` directive that names another Go file of the package lays its blocks on that file's
units, and could give them coverage they do not have (trial 32). So that file is left out too
(section 4.5), and its lines are dropped with the rest.

The cost of dropping: a profile whose names gofloor failed to match to the module's files
would no longer stop the run. Its units of 5 branches or more would be refused as run by no test
on the target, with a message that names the wrong cause, and be the gap of section 4.5 on
another host, which is wrong and is never a pass. The form of a profile's names on Windows is
not tried (section 10). The fixtures of section 7 whose functions pass only when a test's
coverage reaches them are what would show such a fault on each job: each function lies in a
subfolder of its module (sections 7.2 and 7.3), proof 1 expects exactly one finding, and a
fixture proven as a passing run must read `crap ok` there (section 7.2).

A block with no statement adds nothing; go1.27.3 writes one for an empty body (trial 10). The
profile's mode is `set` without the race detector, and `Judge` asks only whether a block ran.

The check `crap`, in `internal/checks`, starts the measuring run, asks `suppress` for the places
of the suppressions that name `crap`, calls `Judge`, and turns the `Verdict` into its result:
the group of the row `crap` from `Findings`, the group of the row `nolintlint` from `Unused`
when that row is on (section 5.3), the gap from `Unmeasured`, the note from `Counts` and the
failed tests and packages, and the outcome by the table of section 5.6. The command counts the
exempt units with `Exempt` before the checks, for the listing of section 5.4.

### 6.3 Where gofloor writes

One more kind of file, in the system's temporary folder: the profile of a measuring run, in a
folder of the run's own, made with `os.MkdirTemp` as the fetch makes its folder, and removed
when the check returns. `os.MkdirTemp` makes the folder with mode 0700. A run that is killed can
leave its folder behind; the system's temporary folder is cleaned by the system, and no later
run reads it. This changes what round 1 approved, a folder under gofloor's cache folder: with no
cache folder `crap` still runs, and that is no longer a way for it to fail.

### 6.4 Effect on the existing code

- `checks`: the check `crap`, declared as `test` is, with `NeedsPackages` and
  `NeedsDependencies`, and with `After: []string{"test"}`. `Check` and `Input` gain no field.
  What `test` does and what it prints do not change; its function is still split, because the
  rule refuses it for its size (section 8). Its declaration gains the note `the tests failed`,
  in the field `StopNote` that `Check` already has, which the runner gives a check that lists it
  when it fails, and which no check of 0.1 prints.
- `runner`: a check is `not run` when a check it lists was (section 5.5).
- `suppress`: the name `crap` while the row is on, and one operation,
  `Places(m *repo.Module, rule string) ([]Place, error)`, which gives the places of the
  suppressions that name a rule (section 14).
- `settings`: the object `crap`, with `Policy.CrapExempt` and the reason in `Policy.Reasons`;
  the rules of form of an entry in `Parse`; and one operation that checks each entry against the
  slash paths of the files the search found, which the command gives it (section 14).
- `report`: the listing of section 5.4, from a new field of its `Input`, `Exempt`, and not
  from a check's result.
- `cmd/floor`: `run.go` checks the entries against the files found, on `check` and on `fix`;
  counts the exempt units with `crap.Exempt` for each module before the checks; and passes the
  listing to `report`. The evidence tests change with the row: `TestEvidenceFindings` runs
  `check lint` only, and `TestEvidenceTimes` would stop with "a run's summary has no crap
  line", since `checkSummaryLine` in `cmd/floor/evidence_test.go` knows six check names. The
  evidence
  template, `docs/evidence/template.md`, gives findings "For each lint rule" and has no place
  for this row's findings, read sample and time.
- `repo`: one operation of `TagPlan`, `Untagged`, that gives the files the floor's build
  compiles (section 6.2).
- `ledger`: a row may hold findings, a run time and a read sample together, where today a lint
  row holds the first and last and a row of another check the run time only; its test and its
  document change with it; and the seventh check name.
- `scaffold`: one more item of the instruction file (section 9).
- `crap`: the new package of section 6.2.

What is gone from round 1's design: the hand-off of coverage between two checks; the rerun of a
run without coverage; the dropped `coverage:` output line of `test`; the changed `Reproduce:`
line of `test`; and three of the eight rows of the table of outcomes.

## 7. The ledger row and how the check proves itself

### 7.1 The row

| Field | Value |
|---|---|
| Rule and check | `crap` |
| Tool | `gofloor` |
| Defect class | a function has many branches and tests run too few of its statements, or it has 30 branches or more |
| Reason | branchy code that tests do not run, or that is too large to test whole, breaks unseen at the next change. |
| Fix | add tests that run more of the function's statements, or split it; from 30 branches only a split clears it |
| Fixture | `testdata/fixtures/crap` |

The row comes after the row `test`. Its evidence holds, for rollproof and for the canary, its
findings, as a lint row's; its run time, as the row of another check's, which is the `crap`
line's own time and now holds the whole cost of the measuring run; and a read sample: of the
first ten findings read on each, how many name a function where tests or a split are the right
answer, against one the reader would suppress. gofloor's evidence tests measure them in the
build: the findings, the read sample, and the `crap` line's time as the median of five runs.
rollproof is measured two ways: as it is, with 138 findings by the probe, those of `proofs`
included, and with `"exempt": ["proofs"]` written into the copy, with 13. The maintainer decides
on the row from those numbers at the pull request, and a second time before the release, from
rollproof's adoption (section 8).

The row is a candidate, as the rows of the 0.1 design's section 9.5 were: a rule that cannot
produce a fixture it alone rejects is dropped and reported to the maintainer, and the
maintainer decides on the row from its numbers (0.1 design, section 9.1).

### 7.2 The three proofs

The fixture is a module with two exported functions of 6 branches each, in a subfolder: one that
no test runs and one that a test runs. It is clean under every other row.

1. `check` exits with 1 and names `crap` at the line of the function that no test runs, with
   the row's reason and fix and the message of section 5.2. It expects exactly one finding,
   `crap (1):`, so a check that credits no test run fails the proof.
2. With the row switched off the same module passes, and the summary holds no `crap` line.
3. The shared clean module still passes with the row on.

A fixture proven as a passing run must read `crap ok` on every job it applies to. A gap does
not count as a pass there.

Proof 2 of the row `test` needs no change: with that row switched off `crap` runs (section 5.5).
Its fixture's test races, and passes without the race detector, so it passes in the measuring
run (trial 45); the fixture holds no function of 5 branches or more, so `crap` reads `ok`, which
that proof allows.

### 7.3 More fixtures

Each is proven by the outcome it states, on the jobs it names: by proof 1 where a function is
refused, as a passing run where `crap` reads `ok`, and by the outcome stated otherwise. The
functions of each lie in a subfolder of its module, as those of section 7.2 do, so that a
profile name with a folder in it must be matched on every job. None needs a C compiler on any
job.

- A function of 30 branches that the tests run in full is refused, with "split it".
- A function of 5 branches is refused when no test runs it and passes when one statement runs.
- A function of 5 branches that only another package's test runs passes.
- A function of 5 branches in a file behind `!race`, in a package with no test file, which
  another package's test runs, passes, on every job.
- A module whose only test binary has a `TestMain` that exits without calling `m.Run`, with a
  function of 5 branches: refused on the Linux jobs with the message
  `... no test binary wrote coverage for its file`, and a gap on the macOS and Windows jobs.
- A function of 5 branches in a file for Linux alone, which a test runs: `ok` on the Linux jobs,
  and a gap on the macOS and Windows jobs that names it; beside a refused function, `FAIL` with
  the gap listed there.
- On the macOS and Windows jobs, a package in which a file calls a function that only a file
  for Linux defines, beside a tested package with a function of 5 branches that its test runs:
  `test` and `crap` are each a gap. On the Linux jobs both read `ok`.
- A test that fails only in the measuring run, by failing when `testing.CoverMode()` is not
  empty: `test` reads `ok`, and `crap` reads `ok` with the count in its note, the test named and
  the `Reproduce:` line.
- A function literal outside every function declaration is refused, and a function named `_`
  is not judged.
- A declaration with two `if`s that holds a function literal with two more, and that no test
  runs, is refused as one unit of 5 branches. A check that scored each closure alone would pass
  it.
- A refused method prints its name without its receiver; a function of 30 branches in a file
  that no test binary wrote coverage for gets the message of the cap on the Linux jobs, and is a
  gap on the macOS and Windows jobs.
- A function of 5 branches that only a test in an exempt folder runs passes: the tests of an
  exempt folder count for every other function.
- A suppressed function passes; a suppression at a function of 5 branches that the tests run
  passes; a suppression at a function of 4 branches, and one at a line that holds no function,
  each fail under `nolintlint`; a suppression of `crap` with no reason silences `crap` and is
  reported by `lint`.
- An exempt folder passes and is listed, also on `check lint` alone. An entry with no Go file
  below it, an entry with no `reason`, `.` as an entry, the entry `proof` beside a folder
  `proofs`, the entry `proofs/`, and the path of a file as an entry are each exit code 2, on
  `check` and on `fix`.
- A unit in a generated file, one in a file for Windows, one in a file that imports `"C"`, and
  one in a file behind the `cgo` tag beside a `!cgo` stub are counted and not judged, on every
  job; the stub is judged. The stub holds a function of 5 branches that a test runs, so `ok`
  shows that the measuring run compiled the stub, with cgo off, on a job that has a C compiler
  too.
- A generated file whose `//line` directive names a grammar file leaves the run `ok`.
- A generated file whose `//line` directive names a hand-written file of its package, which
  holds a function of 30 branches: `ok`, with the generated file's units counted under
  `in generated files` and the hand-written file's under `in files a line directive touches`.
- A root module that requires a nested module through a local `replace`, with a root test
  that runs a function of 5 branches of the nested module, which has no test of its own: the
  root module's line is `ok`, and the nested module's line refuses that function with 0 of
  its statements run, so the root's test gave it no coverage.
- A failed test leaves `crap` `not run`, and so does a module whose files are all behind a
  discovered tag, with the note `no packages`.
- A module of `go 1.27.0` with a method that has type parameters, which a test runs, under the 1.27
  toolchain of the matrix on every job: `ok` where a Go of release 1.27 builds the tests, and
  `error` with the cause of the 0.1 design's mechanic 7 where one of release 1.26 does.

### 7.4 Tests of the parts

Each rule of sections 4 to 6 has a fixture above or a test here, as far as two readers could
find; the end of this section names what has none.

- `internal/crap`: branch counts against counts made by hand, for each construct of section 4.2
  and for a function literal inside a declaration; the assignment of blocks from recorded
  profiles of both supported Go releases; the comparison at every exact point of the limit (5,
  12, 18 and 25 branches) against exact arithmetic, one statement either side, and with numbers
  too large for 64 bits; a unit with no statement; each bucket of section 4.5 and its order,
  with a file behind `ignore`, one behind `tools` and one behind a discovered tag among those
  outside the build; each of the five errors and each dropped line of section 6.2; a profile
  line whose file name holds spaces and colons; the merge of a block over many lines; the case
  of a judged file that the profile does not name, on the target and off it; a suppression at a
  unit whose file no test binary wrote coverage for, in a generated file, in an exempt folder,
  and at a unit of a file outside the build; the counts of `Exempt` against those of `Judge`, a
  nested module and a file that does not parse included.
- The check `crap`: the seed of the measuring run, which is `test`'s; and recorded streams of a
  measuring run under both releases: one with failed tests, with their names, the note and the
  `Reproduce:` line; a failed build on the target, `error`; a failed build off it, a gap; a run
  that could not run, `error`; a run that exits with failure and no event, as when the profile
  cannot be written, `error`; and the folder of the profile, removed when the check returns; a
  package that failed with no failed test, named with the tests; no run when no file compiles on
  the host with cgo off, a gap; an unused suppression reported when no run started; no report of
  an unused suppression with the row `nolintlint` off; and a comment that breaks the one form,
  reported by `lint` and by `crap` both. No fixture makes the measuring run fail to run or the
  profile fail to read: neither can be caused without breaking the job.
- `runner`: a check that lists a check that was `not run`, for each of its three notes; and a
  check that runs after a listed check that could not run, as `crap` does after `test`.
- `checks`: that a named `crap` selects `compromised`, `build` and `test` before it.
- `settings`: each rule of section 5.4 for an entry, and the check against the files found.
- `suppress`: the name `crap` with the row on and off, alone and beside a lint rule's name; and
  `Places`, with a comment that names every rule.
- `report`: the listing, with several entries and with none, and with a folder and a reason
  that need escaping; a gap of `crap` in CI, which is exit code 2.
- `repo`: `Untagged`, on a module with a discovered tag and on one with none.
- `ledger` and `scaffold`: a row that holds findings, a run time and a read sample together;
  the instruction file with its new item.
- `cmd/floor`: the entry check on `check` and on `fix`; the entry check with the row `crap` off;
  the count over several modules; a file that cannot be read for the count; no listing with the
  row off. Its tests that hold the number of checks as six change with the row (`proofs_test.go`
  and `run_test.go`).

Without a test: the mode of the profile's folder, which is `os.MkdirTemp`'s own; and macOS and
Windows in every fixture, until the six jobs run.

The proofs run on the six jobs of the 0.1 design's section 9.4. A proof that holds on some
jobs only skips on the others, and its name joins that system's file of expected skips
(`.github/skips`), which the job compares. Until the jobs run, macOS and Windows are expected
to work and not verified.

## 8. gofloor's own findings, the build and the release

gofloor must pass its own `check` under `strict` (0.1 design, section 9.4). At `c27e2c3` the
rule refuses six of its functions, the same six under the measuring form (trial 23):

| Function | Branches | Statements run |
|---|---|---|
| `internal/osv/ranges.go:189` `coverRange` | 40 | 96.7% |
| `internal/checks/gotest.go:38` `test` | 37 | 100% |
| `internal/repo/tags.go:98` `DiscoverTags` | 34 | 98.5% |
| `internal/checks/lint.go:100` `lint` | 33 | 100% |
| `internal/floortest/vulndb.go:34` `vulnDB` | 31 | 89.3% |
| `cmd/floor/main.go:33` `main` | 5 | 0% |

- The five with 30 branches or more are split, each as its own task under the tests that
  already run them: `coverRange`, `test`, `DiscoverTags`, `lint` and `vulnDB`. Two of them,
  `lint` and `vulnDB`, are refused only because closures fold (section 3).
- `main` cannot be tested as it stands, because it exits on every path. It keeps only the exit
  call, and its body moves into a function that tests call. Moving one branch into an untested
  helper would also pass, and the design rules that out.
- `run` (`cmd/floor/run.go:83`) has 28 branches and gains code in this build, the entry check
  and the count, so it is split first as well.
- `readFailures` (`internal/checks/gotest.go:494`) and `PlanHost` (`internal/repo/tags.go:222`)
  have 29 branches each, and tests run all their statements. They do not change in this build;
  they are one branch from the cap. What section 6.1 needs of them they give today:
  `readFailures` already keeps apart the packages that failed with no failed test and those
  whose build failed, and `PlanHost` already takes the cgo and race settings.
- `floortest.RunTests` passes with one statement to spare, and by a reviewer's count eleven of
  its statements can never be measured (section 4.6).
- gofloor suppresses none of them, and is counted again after the build.

The counts of `run`, `readFailures` and `PlanHost` are gocyclo v0.6.0's on the worktree, checked
by the main session (finding 8.1), and agree with the records of trial 23.

**The build, in two stages.** 1. The splits. They change no behaviour and can merge on their
own. 2. Everything else of section 6.4: the scoring package, the check, the setting with its
entry check and its listing, the suppression, the runner's rule, the row with its evidence, and
the documents.

**The evidence** is that of section 7.1.

**The release.** It waits for rollproof to adopt the merged commit and pass, and it reports
rollproof's numbers: its findings, the time to a passing `check`, and the suppressions and the
exemption it needed (section 2, ruling 6). So the maintainer decides on the row twice: at the
pull request, whether it merges, from the evidence of section 7.1; and before the release,
whether the release ships with it, from rollproof's numbers. It is a minor by the 0.1 design's
section 11, point 2, as section 9 amends it: a new rule adds findings, and the new object in
`floor.json` is optional, so nothing an adopter already touches changes; point 7 adds that
before version 1 anything may change. The test time, 71 to 95% more than `test` as released
(section 3), is stated as outside the 20% rule and explained; the maintainer was shown 69 to
95%, of which the 69% divided by the earlier design's run. The 0.1 design gives version 0.2 to
the template for new projects and 0.3 to the first real upgrade (its section 2, point 15, and
section 13.3). This release is an upgrade that adds findings; an adopter with findings must fix
or suppress them, which the 0.1 design's section 13.4 counts as hand repair. The maintainer
chooses the number at the release.

On 2026-11-30 the maintainer chose the number: the release that holds the check `crap` is version
0.2. The 0.1 design's roadmap moved with it: version 0.2 is this release, version 0.3 is the
template for new projects, and version 0.4 is the first real upgrade. The 0.1 design records this in
the paragraph of that date at the end of its section 2, which amends its point 15, and in its
section 13.3. This amends two sentences of the paragraph above: "The 0.1 design gives version 0.2 to
the template for new projects and 0.3 to the first real upgrade", and "The maintainer chooses the
number at the release." It also amends the item "Section 2, point 6, amended" in section 9, at the
two places of the 0.1 design that it describes by version 0.3: the end of section 11 ("0.3 decides
whether it is needed") and section 13.4 ("from what 0.3 showed"). Both places of the 0.1 design now
name version 0.4. Those sentences and that item stand as they were approved, and nothing else of
this document changes.

On 2026-11-30 the maintainer had the release tagged before rollproof's adoption: the tag `v0.2.0`,
on `6a3b73c`, was published that day at the maintainer's word, and no evidence pack came before
it. rollproof adopted that release on 2026-12-01 in its own session, in its pull request 5, merged
as `b99fdba`, and its job `floor` passed on that commit. The 0.1 design records this in the
paragraphs of 2026-12-29 at the end of its section 2 and in a sentence of its status. This amends
the sentences that put rollproof's adoption before the tag: in section 2, round 1, item 2, "Ruling 6
below puts it back before the release."; in ruling 6, "rollproof then adopts that commit in its
own session, and the release is tagged only when rollproof passes"; in the paragraph "Done now
means" after the six rulings, "rollproof adopts the merged commit and passes before the release is
tagged"; in this section, "It waits for rollproof to adopt the merged commit and pass"; and in
section 11, "The release waits for it (section 2, ruling 6)." The maintainer's second decision on
the row, from rollproof's numbers (section 2, point 23; section 7.1; and the paragraph "The
release." of this section), did not come before the tag. It came on 2026-12-29: the row stays as it
is. Those numbers are in `docs/evidence/0.2.md`. The sentences and places named here stand as they
were approved, and nothing else of this document changes.

## 9. What this changes in other documents

The 0.1 design is edited in the build, and an independent reader checks the edits. Each changed
point gets a dated paragraph at the end of the 0.1 design's section 2, where later decisions
amend the points, and a dated sentence in its status, whose statement "The release is not built"
is out of date. The 0.1 text as released stays readable at the tag `v0.1.0`. The places:

- **A verdict that can change without a commit** (section 2, ruling 5), in five places: section
  2, point 2 ("one command with a deterministic result"); point 7 (vulnerabilities is "the one
  exception to point 4"); section 5, rule 11 ("running the check again cannot turn a failure
  into a pass"); section 10 (the scan runs "the two checks whose answer can change without a
  commit"); and section 11, point 4 (code that passes at a pinned version "passes at that
  version for good"). Each names `crap` as one more check whose answer can change while the
  code does not, with its cause and trial 24; in section 10 it is a third beside the two that
  the scan runs, and the scan does not run it (section 5.5).
- **Section 2, point 9.** A coverage threshold for a project stays out. A function's own
  coverage-based score now gates.
- **Section 2, point 6, amended.** The check still covers every module, but a folder can be
  exempted from `crap`, where the point says the whole repository is always covered. The
  exemption is looser than the file of exempted old findings that the point puts off: that file
  freezes old findings, and an exempt folder also takes in every new function. Two more places
  put that file off and are amended with it: the end of section 11 (0.3 decides whether it is
  needed) and section 13.4 (the decision on it, from what 0.3 showed). Section 15 lists the file
  among what the first release leaves out; that stays true and is not amended.
- **Section 2, point 8, amended.** "The rule set is not tunable": `crap.exempt` is a setting
  with a reason that moves what one rule judges, added because the first adopter needs it; the
  limit is not a dial.
- **Section 2, point 11.** A passing run can also list folders that `floor.json` exempts.
- **Section 3.** gocyclo and gocognit stay out as tools. The ruling that a complexity score is a
  convention is amended: a cap of 30 branches now gates, as the published formula has it, by
  the maintainer's choice (section 2, decision 1 and ruling 2).
- **Section 4.2.** A named `crap` runs `compromised`, `build` and `test` before it.
- **Section 4.4.** Exit code 2 also covers every `error` of `crap` (section 5.6), and an entry
  of `crap.exempt` that is not accepted, on `check` and on `fix`. The paragraph on a check that
  another stopped gains `crap`, which a failed `test` stops and which never makes the code 2
  then.
- **Section 5.** Seven checks; the table gains `crap`, which runs the command of section 6.1.
  Rule 1 names the new rule beside rules 2 and 12. Rules 2 and 12 also leave `crap` `not run`,
  through `test`. Rule 10 gains the measuring run, in which a failed test, or a package that
  failed with no failed test and no failed build, is named and is not a failure. A new rule
  states section 5.5 and the measuring run.
- **Section 5.1.** The gap of `crap` (section 5.6) joins the fixed list; and four causes of
  `not run` where it says three.
- **Section 6.3.** The object `crap` (section 5.4).
- **Section 6.4.** It governs the heading "Not verified, allowed by floor.json": printed when
  `compromised` is `unverified` in at least one module, one entry for each module and check,
  each with the module's path when there are several. The listing of section 5.4 is printed on
  every run with the row on, whether or not anything is unverified, one entry for each folder
  summed over modules, with no module path.
- **Section 7.** The examples gain a `crap` line. Rule 1: the fourth cause of `not run`, which
  is `crap`'s only; a compromised dependency, which is no longer `test`'s only; the order of the
  causes; and the counts on the `crap` line. Rule 5: `crap` is the sixth check that is not a
  lint rule; its reason and its fix come from its row, its position and message from the tool.
  Rule 6: the name `crap`, and the suppression of it that `crap` reports. Rule 8: `crap` can be
  suppressed in the code, and a folder exempted in the settings file. Rule 9: the failed tests
  and packages of the measuring run and their `Reproduce:` line. Rule 11: an exempt folder and
  its reason join the texts escaped where they are built.
- **Section 8.** The part `crap`; the table's job of `settings` gains the check of each folder
  that `crap.exempt` names against the files found; one more check where mechanic 3 says six;
  and "Where gofloor writes" gains the folder of section 6.3.
- **Sections 9.1 and 9.2.** The evidence of the row `crap` holds findings, run time and a read
  sample, where point 4 of section 9.1 gives a read sample to a lint row only, and where
  section 9.2 gives findings and a read sample to a lint row and a run time to a row of another
  check; the row names gofloor; and 9.2's sentence on the five checks that are not lint rules
  becomes six, of which `crap` takes its fix from its row.
- **Section 9.3.** The list of gaps that are tested by provoking them gains the gap of `crap`,
  with a fixture that builds only for Linux, on the macOS and Windows jobs. Its proof 2
  accepts `ok` or a gap for the check of every other row, and its proof 3 for the `test` line;
  a fixture of section 7 that is proven as a passing
  run must read `crap ok` (section 7.2).
- **Section 6.4, the fixture of `compromised`.** Its `test` is `not run` for a compromised
  dependency; so is its `crap`, through `test`.
- **Section 8, the environment of the Go commands.** The list names the test run, "both its
  runs"; the measuring run joins it, with the host's `GOOS` and `GOARCH` and `CGO_ENABLED=0`.
- **Section 9.4.** The files of expected skips gain the proofs of section 7 that hold on some
  jobs only.
- **Section 10.** The instruction file gains one item:

  ```
  - `crap` names a function with too many branches for the share of it that tests
    run. Add tests that run those branches and check their results, or split the
    function. From 30 branches, split it.
  ```

  `init` never overwrites a file, so an adopter of 0.1 does not get it; the finding's own
  `Fix:` line has to be enough, and is written to be. gofloor's own repository holds no
  `AGENTS.md`, so nothing of its own changes with the item.
- **Section 11, points 2 and 4.** Point 2 makes a change to what the adopter touches, such as
  the settings, a major; it gains that a new object of `floor.json` that is optional, as `crap`
  is, comes in a minor (section 8). Point 4: as in the first item of this list.
- **Sections 16 and 17.** A pointer to sections 10, 13 and 14 of this document.

The README says seven checks where it says six and gains `crap` in its table, `crap.exempt`
under the settings, and one line on the suppression. `docs/ledger.md` is generated from the
ledger. The evidence template, `docs/evidence/template.md`, gains the row's findings, read
sample and time (section 6.4).

## 10. Trials

All on 2026-11-29, on linux/amd64, with the network cut off, on throwaway modules unless a
repository is named. Trials 1 to 19 are the earlier text's, under go1.27.3 unless another
toolchain is named. Trials 5, 13, 18 and 19 were made for the approach that round 2 turned
down, coverage in `test`'s two runs (section 12); the design still cites trial 5 for a
`testdata` package that a profile names and trial 18 for a package that a run only imports.
Trials 20 to 46 came after the reviews; each names who ran it, its toolchains and the folder of
its record in the session scratch folder. Where a toolchain is given "by the reviewer's report",
the reviewer's report says that every trial of that review ran under those releases, and the
record itself was not read for it. The reviewers' reports are in the session's transcript and
not in the scratch folder, since no reviewer could save its own, so a later reader cannot check
them; the commands of trials 21 and 23 are in the transcript too, and set no toolchain. A
reviewer is named by the section it reviewed.

1. **A package with no tests is in the profile,** with every block at 0. Tried under go1.26.0
   too.
2. **`-coverpkg=./...` repeats a block's line for each test binary that holds the block;** the
   lines merge by position.
3. **The profile is still written when a test fails.**
4. **Module-wide coverage survived** a package that builds only for Windows, which the
   profile leaves out; a package with only tests; a `main`; a generated file; and a file that
   imports `"C"`, which is measured at its own source lines. Exit code 0, nothing on standard
   error, no line of the `-json` stream that is not an event. Tried under go1.26.0 too. No
   package here failed to compile; trial 9 shows what one that does fail does.
5. **The second run of `test`,** with `CGO_ENABLED=0`, no `-race` and one folder as its
   argument, wrote a profile that names that folder's files, the `!race` file the first run
   leaves out among them, and no other package's; that folder's package imports no other
   package of its module, so this agrees with trials 18 and 19. On gofloor itself the first
   run's profile named `internal/osv/testdata/semver/semver.go`, a `testdata` package that a
   test imports.
6. **The two releases place blocks differently.** For one source, go1.26.0 wrote
   `a/a.go:5.19,6.11` and `6.11,8.3`, and go1.27.3 `6.2,6.11` and `7.3,8.1`.
7. **The verdicts do not differ.** gofloor at `c27e2c3` under go1.26.0 and under go1.27.4:
   334 functions, each with the same branches, statements and statements run, and the same
   six refused, although 43 functions had a different number of blocks. The canary could not
   be tried under go1.26.0, which its `go` line refuses, and no other toolchain of 1.26 was
   on the machine.
8. **Coverage changes the events of a package.** With no test file: `pass` and a line that
   ends `coverage: 0.0% of statements`, against `skip` and `[no test files]`. A failed package
   with no failed test gains the line `coverage: 20.0% of statements in ./...` in its own
   output. Under go1.26.0 and go1.27.3. The measuring run's reader meets this stream.
9. **One package that does not compile stops every test binary under `-coverpkg=./...`.** A
   package with a file behind `//go:build race` that does not compile, beside a tested
   package: without coverage the tested package passed and one package failed; with coverage
   both failed to build, and each `fail` event named the same failed build. The same with a
   `main` package. Under go1.26.0 and go1.27.3. Without coverage too, the Go command compiled
   the package that has no test. The independent reader ran the first form again under both
   releases, with the same result. The profile of the run with coverage holds its mode line
   alone.
10. **A package that no test imports does not run in the test binary.** Its `init` printed
    nothing under coverage, while the tested package's own `init` printed in both runs. Under
    go1.26.0 and go1.27.3. In that profile go1.27.3 wrote a block with no statement for a
    function with an empty body.
11. **The suppression.** With gofloor at `c27e2c3` and golangci-lint 2.15.0, on a module with
    `//nolint:crap // <reason>` and `//nolint:errcheck,crap // <reason>`: golangci-lint reported
    the second as unused for `errcheck` and reported no issue for `crap`; gofloor's own scan
    refused the name in both; and the count listed `crap 2`. The earlier text said that
    golangci-lint said nothing about `crap`. It does: on standard error it logs `level=warning
    msg="[runner/nolint_filter] Found unknown linters in //nolint directives: crap"`, which
    `lint` does not read (the reviewers of sections 5, 10 and 13; record
    `adv/13/m2/stderr.txt`).
12. **The race that failed one run of rollproof's tests** in the probe was in a run without
    coverage. Every run of the probe with coverage passed. Trial 20 shows one way coverage
    under the race detector hides a race; whether it hid this one was not tried.
13. **A file behind `!race` in a package with no test file is in neither profile.** The first
    run, with `-race` and `./...`, did not name it. A second run with `-coverpkg=./...` and
    another folder as its argument named only that folder's file: the pattern covers the
    packages a run tests and what they import, not every package of the module. Under
    go1.26.0 and go1.27.3.
14. **Go measures no coverage for a function named `_`.** The independent reader's trial: a
    `func _()` with three branches got no block under go1.26.0 or go1.27.3.
15. **A `//line` directive changes the name in the profile.** The independent reader's trial:
    for a generated file with `//line grammar.y:10`, go1.26.0 wrote
    `example.com/ld/p/grammar.y:10.0,11.0 1 1` and go1.27.3
    `example.com/ld/p/grammar.y:7.2,7.11 1 1`.
16. **A nested module that a local `replace` brings in is in the profile.** The second
    reader's trial: a root module requires `example.com/root/sub` with `replace => ./sub`, and
    a root test calls into it. `go test -coverpkg=./... -coverprofile` in the root wrote lines
    for `example.com/root/sub/s.go`. Under go1.26.0 and go1.27.3.
17. **The name a `//line` directive gives is the package's path and the directive's base
    name.** The second reader's trial: `//line /abs/grammar/g.y:10` and
    `//line ../other/h.y:20` in one generated file gave `example.com/ld2/p/g.y` and
    `example.com/ld2/p/h.y`. Under go1.26.0 and go1.27.3. The first blocks began at lines 10
    and 20, the directives' own, under go1.26.0, and at lines 7 and 15, the generated file's,
    under go1.27.3.
18. **A file behind `!race` in a package with no test file is in the second run's profile
    when a package of that run imports it.** The third reader's trial: package `a` has a file
    behind `!race` and a test, and imports package `b`, which has a file behind `!race` and no
    test. `CGO_ENABLED=0 go test -coverpkg=./... -coverprofile` with the folder of `a` as its
    argument named `b`'s file, and marked as run the blocks that `a`'s test ran. Under
    go1.26.0 and go1.27.3.
19. **An import through another package counts, and so does one that only a test file
    makes.** The fourth reader's trial: package `a` is in the second run for a test file
    behind `!race` alone; it imports `c`, which imports `b`; a second test file of `a` imports
    `d`, which `a`'s own code does not. `b` and `d` each have a file behind `!race` and no
    test. The same command with the folder of `a` as its argument named both files, with the
    blocks that the tests ran marked as run. Under go1.26.0 and go1.27.3.
20. **Coverage under the race detector can hide a data race.** The main session's trial
    (`adv/mask`), under go1.26.0 and go1.27.3. Package `p` has `var x int`, a function `A` that
    writes `x` and calls a helper, and a function `B` that calls the helper and reads `x`; the
    test starts `A` in one goroutine and, 50 ms later, `B` in another, with nothing between
    them. `go test -count=1 -race ./...` printed `WARNING: DATA RACE` in 3 runs of 3; with
    `-coverpkg=./... -coverprofile` added it printed none in 3 runs of 3, and the test passed.
    The cause, as far as reasoned and not read in Go's source: with the race detector the
    coverage counters are atomic operations, which the race detector treats as synchronisation.
    No reviewer found this.
21. **The time of three forms of one test run** (section 3). The main session's trial
    (`adv/timing`): three runs of each form on each of the probe's clones, with `-count=1` and
    without `-shuffle` and `-json`, timed for wall, user and system seconds. All 27 runs passed.
    The script sets no toolchain, so the Go command chose as it did for the probe; the logs do
    not record it. The first run of the measuring form on each clone includes compiling without
    the race detector.
22. **Which files the measuring form names.** The main session's trial (`adv/form`), under
    go1.26.0 and go1.27.3 with the same result: `CGO_ENABLED=0 go test -count=1 -shuffle=7
    -coverpkg=./... -coverprofile=<file> ./...`. A file behind `!race` in a package with no test
    file is named, with the blocks that another package's test ran marked as run. Of a pure-Go
    file behind the `cgo` tag and its `!cgo` stub, only the stub is named. A package that
    nothing imports and that has no test is named at 0. A package whose `TestMain` exits 0
    without `m.Run` is named at 0, since the other test binaries write its blocks. A package
    with a failing test is named with what the test ran before it failed, and the Go command
    exits with failure.
23. **The three repositories under the measuring form.** The main session's trial (`adv/plain`;
    the script sets no toolchain, as in trial 21): the probe's tool on the profile of one run of
    each module in the measuring form, against its records of the race form: gofloor 334 units
    and 6 refused in both; rollproof's root 655 and 13; `proofs` 354 and 125; the canary 752 and
    26; the same units refused; one unit in all four modules differs in its statements run,
    rollproof's `(*marks).sync`, 7 against 8 of 8. All four runs passed.
24. **A verdict that changes between runs.** The reviewer of section 9 (`adv/09/flip`): one
    function of 10 branches and 29 statements that ranges over a map, with a `break`, one
    passing test, a fixed `-shuffle` seed, `-coverpkg=./... -coverprofile`: 8 runs under
    go1.27.4 and 6 under go1.26.0 ran either 12 of the 29 statements, refused, or 22, passing.
    The main session ran it 6 times under go1.27.3 with a fixed seed: 22, 12, 12, 12, 12 and 12.
25. **A test that rewrites the profile.** The reviewer of section 4 (`adv/04/forge`, under
    go1.26.0 and go1.27.3 by the reviewer's report): a `TestMain` of about 20 lines in package
    `q` changes each trailing ` 0` of the file that the flag `test.coverprofile` names to ` 1`
    after `m.Run`; `go tool cover -func` then shows 100% for `p.Classify`, 13 branches, which no
    test calls. The main session ran it again under go1.27.3 with `-race`: the Go command's own
    line said 5.9%, and `go tool cover -func` on the profile said 100% for `Classify`. The
    reviewer of section 10 (`adv/10/forge`), under go1.26.0 and go1.27.3: one package holding
    only such a `TestMain` gave 100% to `big.Branchy`, 6 branches, which nothing calls.
26. **Package initialisation counts as a test.** The reviewer of section 4 (`adv/04/ex`), under
    go1.26.0 and go1.27.3: package `p` has no test, and its `init` calls `Classify` inside `if
    testing.Testing()`; package `q` imports `p`, and its only test is empty; `Classify` read
    93.8%. The main session ran it again, with the same result.
27. **A `TestMain` that exits without `m.Run`.** The reviewer of section 4 (`adv/04/tm`), under
    go1.26.0 and go1.27.3: `q`'s `TestMain` calls `os.Exit(0)` with no `m.Run`, and the profile
    names only `p/p.go`; `q/q.go`, compiled and linked, is absent. The main session ran it
    again, with the same result. The reviewer of section 10 (`adv/10/t8`, folder `m0`) found the
    same under both releases. In that module no other test binary wrote `q`'s blocks; with one,
    the file is named at 0 (trial 22).
28. **A loop under the race detector with coverage.** The reviewer of section 6 (`adv/06/td`,
    under go1.26.0 and go1.27.3 by the reviewer's report): a loop test took 0.03 s without
    coverage and 3.69 s with `-coverpkg=./... -coverprofile`, both with `-race`; a word counter
    over 2.2 MB 0.05 s and 1.15 s; without `-race` coverage added nothing. The main session ran
    it again under go1.27.3: 1.09 s with `-race` alone, 5.85 s with `-race` and module-wide
    coverage (mode `atomic`), 0.045 s with coverage and no `-race` (mode `set`).
29. **Two correct tests fail under coverage.** The reviewer of section 10 (`adv/10/child2`,
    under go1.26.0 and go1.27.3 by the reviewer's report): a test runs its own test binary as a
    child and expects `hiPASS\n`; `go test -race ./...` passes; with `-coverpkg=./...
    -coverprofile` added it fails, since the output is `hiPASS\ncoverage: 100.0% of statements
    in ./...\n`. The main session ran it again under go1.27.3, with `-race`: with coverage added
    two tests failed, that one and one that gives the child a clean environment and checks its
    standard error, which held `warning: GOCOVERDIR not set, no coverage data emitted`. A helper
    that ends in `os.Exit(0)`, the usual form, is not affected (the reviewer, `adv/10/child`).
    The main session then ran it in the measuring form, with cgo off and no `-race`, under
    go1.26.0 and go1.27.3: the same two tests failed, and the profile held the one function
    those children call with its block at 0.
30. **A helper process that runs the test binary is measured.** The reviewer of section 10
    (`adv/10/child`, under go1.26.0 and go1.27.3 by the reviewer's report): the Go command sets
    `GOCOVERDIR` in the test's environment, a child that ends in `os.Exit(0)` inherits it, and
    its counters are merged; `Hello`'s block reads `1 0` without the child and `1 1` with it.
    The main session ran it again under go1.27.3, with `-race` and in the measuring form: `1 1`
    in both. In trial 29 the child that runs to the end of `m.Run` and the child with a clean
    environment added nothing.
31. **Which build failures stop every test binary.** The reviewer of section 2 (`adv/02/depx`),
    under go1.26.0 and go1.27.4: package `r` imports a package whose only file is behind an
    unset tag; under `-coverpkg=./...` the `fail` event of `r` names a failed build, while a
    tested package ran, passed and wrote its profile. The main session ran it again under
    go1.27.3, with the same result. The reviewer of section 10 (under go1.26.0 and go1.27.3 by
    the reviewer's report): a compile failure in a package that the run only imports also fails
    every test binary (`adv/10/t9b`: `go test -coverpkg=./... ./x ./y` gave both a failed build
    of `brk`, which only `x` imports; without coverage `y` passed); a test file that does not
    compile, and a vet failure in a race file, fail only their own package (`adv/10/t9v`).
32. **A `//line` directive that names a Go file of its package.** The reviewer of section 7
    (`adv/07/fx/linedir`): a generated `gen.go` puts `//line hand.go:5` over a function a test
    runs; the profile names only `p/hand.go`; an untested function of 5 branches in `hand.go`
    then gets 8 of its 18 statements run under go1.26.0 and 9 of 19 under go1.27.3, and passes
    without the rule of section 4.5. The reviewer of section 10 (`adv/10/ldgo`), under go1.26.0
    and go1.27.3: the blocks land on that file, and under go1.27.3 one matched an untested block
    of it in position and count.
33. **Code after `m.Run` is never measured.** The reviewer of section 8 (`adv/08/afterrun`),
    under go1.26.0 and go1.27.3: the profile is written inside `m.Run`, so what a `TestMain`
    runs after it counts for nothing.
34. **Benchmarks, examples, fuzz seeds and a separately built program.** The reviewer of section
    11 (`adv/11/bench`), under go1.26.0 and go1.27.3, with `-coverpkg=./...`: code reached only
    by a benchmark read 0.0%; by an example with no `// Output:` line 0.0%; by an example with
    one 66.7%; by a fuzz test's seed 66.7%; and by a separately built program read back through
    `GOCOVERDIR` 66.7%.
35. **Four claims that cited no trial.** The reviewer of section 13, under go1.26.0 and
    go1.27.3, reports that four statements of the earlier text hold: the profile's mode is `set`
    without the race detector and `atomic` with it; code that only another process runs is not
    measured, for a program built without coverage; `go tool cover -func` folds closures into
    their function; and coverage does not see inside `&&`. The record names no folder.
36. **A file name with spaces and colons.** The reviewer of section 6 (`adv/06/tj`, under
    go1.26.0 and go1.27.3 by the reviewer's report): for the file `a:1.2,3.4 5 6.go`, Go wrote
    `example.com/tj/p/a:1.2,3.4 5 6.go:4.2,4.11 1 1`.
37. **A test that skips after it ran code.** The reviewer of section 13 (`adv/13/m3`), under
    go1.26.0 and go1.27.3: what the test ran before it skipped is counted.
38. **Go's figure against basis paths.** The reviewer of section 13 (`adv/13/m1`), under
    go1.26.0 and go1.27.3: one `if` around ten statements, which the test does not take, gives
    Go 23.1% and basis paths 50%. The reviewer of section 4 (`adv/04/paths`, under go1.26.0 and
    go1.27.3 by the reviewer's report): 6 branches, the sixth `if` holding 200 statements: Go
    6.1%, a score of 35.8, refused; 5 of 6 basis paths gives 6.17.
39. **A profile that cannot be written.** The reviewer of section 6 (`adv/06/th`), under
    go1.26.0 and go1.27.3: the Go command exits with 1, prints one line on standard error,
    `open …/c.out: permission denied`, and writes no event.
40. **Code behind `cgo` beside a stub.** The reviewer of section 1 (`adv/01/cgoway`), under both
    releases: of a file that imports `"C"` and a `//go:build !cgo` stub, `go list` with cgo off
    gives the stub and ignores the real file, and with cgo on gives the real file. The reviewer
    of section 2 (`adv/02/cgotag`), under both releases: a file behind `//go:build cgo` is
    compiled and measured by a run with cgo, and is outside the floor's build. The reviewer of
    section 4 (`adv/04/cg`, under go1.26.0 and go1.27.3 by the reviewer's report): a pure-Go
    file behind `cgo` beside a one-line `!cgo` stub; the floor's form lists the stub, a default
    build with cgo lists the real file. Trial 22 shows the measuring form.
41. **A literal outside every function declaration.** The reviewer of section 4 (`adv/04/g`),
    under go1.26.0 and go1.27.3: Go instruments `const c = unsafe.Sizeof(func() int {…})` and
    `type A [unsafe.Sizeof(func(){…})]byte`, which are in no variable's value.
42. **Three cases the earlier text listed as not tried.** The reviewer of section 10 (folders
    `repl`, `ign` and `bodies` under `adv/10`, each with a record under go1.26.0 and go1.27.3):
    a nested module that a `replace` brings in under a path that is not below the root's, and
    one in a folder whose name begins with `_`, are in the profile, and their lines are dropped;
    a package in a folder that an `ignore` directive names, which a test imports, is in the
    profile, and its lines are dropped; and of about 30 kinds of function body, only `func _()`
    and methods named `_` have no block, and none gave a block outside a unit.
43. **Four states of the measuring run.** The first reader of the rewrite (`adv/reread-a`,
    folders `t1` to `t4`), under go1.26.0 and go1.27.3. When no test binary writes coverage, the
    Go command still writes the profile, with its mode line alone. A test that calls
    `os.Exit(3)` gave a `fail` event of its package and no `fail` event of a test, and its test
    binary wrote no coverage. With no
    package to test, `go test ./...` printed nothing on standard output, printed
    `no packages to test` on standard error, exited with 1 and wrote no profile. A package that
    does not compile also failed a package with no test, and the profile held its mode line
    alone.
44. **Two statements that cited no trial.** The main session's trial, on the module of trial 22
    (`adv/form`). `go test -cover -coverpkg=./...` with no profile flag printed the coverage and
    wrote no file, under go1.26.0 and go1.27.3. With `-coverprofile` and no `-coverpkg`, under
    go1.27.3, the test of package `a`, which calls a function of package `b`, marked only `a`'s
    own block as run: by default a test is credited only with its own package.
45. **The fixture of the row `test` in the measuring form.** The second reader of the rewrite
    (`adv/reread-b/testrace`, a copy of the fixture, under go1.27.3): its test passed in 3 runs
    of 3 in the measuring form, with a profile that holds the mode line alone, and failed with
    `-race`.
46. **Three more states of the measuring run.** The third reader of the rewrite
    (`adv/reread-c`, folders `timeout`, `panic` and `cgoonly`). Under go1.26.0 and go1.27.3: a
    test that runs a function and then sleeps past `-timeout=1s` failed its package with no
    failed test, and the profile marked the function's blocks as run; a test that panics after
    it ran a function got a `fail` event of its own, and the function's blocks read 0; and for a
    module whose only files import `"C"`, `CGO_ENABLED=0 go test ./...` printed
    `no packages to test`. The fourth reader of the rewrite ran the three again under both
    releases (`adv/reread-d`), with the same results and exit code 1 for the last, and added
    two: `log.Fatal` in a test fails the package and names no test, and `os.Exit(0)` in a test
    gives the test a `fail` event of its own, since Go turns that call into a panic. In the
    record of the first (`adv/reread-d/fatal`, read by the main session), the test calls a
    function before `log.Fatal`, and the function's blocks read 0 under both releases.

Not tried:

- macOS and Windows, in every part; the measuring run off Linux among them, and the path of a
  profile on Windows.
- A second 1.26 toolchain, and the canary and rollproof under 1.26 or under the toolchains
  gofloor would set for them.
- The timings as medians of five runs, as the 0.1 design's section 9.6 asks, and a CPU-bound
  module.
- How often coverage under the race detector hides a real race (trial 20).
- Whether coverage changes the outcome of any real test, beyond the probe's runs and the two
  constructed tests of trial 29.
- A build that fails only because of coverage. The trials did not produce one.
- A file saved during a run (section 4.6).
- CRLF line ends, the positions of a `//line` directive beyond trials 15, 17 and 32, and a
  profile forged through `-test.gocoverdir`.

## 11. Not in this design

Each line names where its exclusion comes from.

- A coverage percentage for a package, a module or a repository, printed or judged: the
  maintainer's decision (section 2, the third assumption of the brief) and the 0.1 design's
  section 2, point 9.
- A dial for the limit, in a profile or in `floor.json`: the maintainer's decision (the fifth
  assumption) and the 0.1 design's section 2, point 8.
- A complexity rule below 30 branches, or one of another measure, that does not look at the
  tests: the 0.1 design's section 3. From 30 branches this rule is a cap on branches (section
  4.6), by the maintainer's choice (section 2, decision 3 and ruling 2).
- fallow's other uses of the score: its ranking of files, its refactoring targets, its severity
  bands and its hot-path joins: the maintainer's decision (the second assumption). Its
  thresholds for one path, and its gate that judges only new code, were not in the brief; the
  gate is ruled out by the 0.1 design's section 2, point 6. The cost of having no such gate: an
  upgrade that adds findings carries its own fixes in the same change (0.1 design, section 11),
  so rollproof's root must clear its 13 findings, four of them by a split or a suppression only.
- A file of exempted old findings: the 0.1 design's section 2, point 6, and section 15, and the
  maintainer's decision 4.
- Path coverage, and coverage inside `&&` and `||`: limits of Go.
- Coverage from tests behind a discovered tag, which gofloor compiles and does not run: the 0.1
  design's section 5, rule 4.
- Coverage from another module's tests: the 0.1 design's section 5, rule 7.
- Coverage of a separately built program: the design's choice (section 4.6); Go could give it.
- Judging a file outside the floor's build: one for another system, behind any build tag, or
  one that imports `"C"`: the maintainer's approval of round 2's first part; the 0.1 design's
  section 15 has the analysis of cgo code.
- Any listing of the functions that pass, or of how near a function is to the limit: the
  maintainer's decision (the second assumption: only the gate for one function).
- Any use of the coverage outside `crap`: the design's own limit, in line with the third
  assumption.
- rollproof's adoption: a session of its own (round 1, fourth part). The release waits for it
  (section 2, ruling 6).

## 12. Approaches turned down

- **Coverage inside the runs of `test`.** Approved first, in round 1, and turned down in round 2
  (section 2, ruling 1). `test` would add `-coverpkg=./...` and a profile to the runs it already
  makes and hand the coverage to `crap`. Its one advantage: it adds almost no time, 0 to 3% wall
  time and 3 to 14% CPU time on the three repositories (section 3). Its costs: coverage under
  the race detector can hide a data race, so `test` would get weaker for every adopter, and a
  rerun without coverage cannot repair it, since the covered run passes (trial 20); a correct
  test can fail under coverage, and nothing could turn coverage off (trial 29); loop-heavy code
  gets much slower under the race detector with coverage, in one package from 1.09 s to 5.85 s,
  and by a reviewer's reasoning a CPU-bound package could then pass Go's ten-minute limit on
  honest code (trial 28; finding 6.1); and one package that does not compile stops every test
  binary of the run, which needed a second attempt without coverage and its rules (trial 9).
- **A second rule inside `test`.** The ledger lets several rules share a check, so no
  second run would be needed. But `test` would read `FAIL` when every test passes, and its
  function, already refused for its size, would grow. The suppressible names come from the lint
  rows (`internal/suppress/judge.go`), so `crap` needs an exception there either way (finding
  12.5).
- **Each test credited only with its own package.** The probe's records give 51 refused
  functions in the canary against 26, 7 in gofloor against 6, 13 in rollproof's root against 13,
  and 125 in `proofs` against 125 (section 3). It would join no package's build to another's,
  and it would close the way past of one in-process test of `main` that credits every package it
  reaches (finding 12.2). But it doubles the canary's findings and refuses code that an
  integration test in another package runs.
- **A verdict on the target only, and a gap on every other host.** Every host would agree, and
  the measuring run's time would be spared off the target. Under the chosen design a test that
  skips on a host can refuse there a function that CI passes, and the remedy of section 4.6, a
  suppression, then silences it in CI for good (finding 12.4). But an author on macOS or Windows
  would learn of every finding only from CI.
- **A report of every suppression that suppresses nothing on this run.** It is what
  golangci-lint does for its own rules. But this rule's answer changes with the tests a host
  runs (section 5.3).
- **A pinned tool.** gocyclo counts branches and reads no coverage. `crap4go`
  (`github.com/unclebob/crap4go`, read on 2026-11-29 through a fetch agent) computes the same
  formula with the standard library, but carries no open-source licence: its repository says
  "All rights reserved". It has no tagged version, which a pseudo-version would get round; the
  licence alone decides.
- **A clause that lets full coverage pass from 30 branches.** It would spare exactly 4 functions
  in the probe, all with every statement run: gofloor's `test` and `lint`, and rollproof's
  `validate` and `ParseLine` (finding 12.7). The maintainer chose the published formula (section
  2, decision 3).
- **Scoring each closure alone.** The maintainer kept folding (section 2, ruling 3).
- **A limit of "above 30".** The maintainer kept "30 or higher" (section 2, ruling 2).
- **Refusing an exempt folder whose code the tests run.** The maintainer kept the exemption as
  decided (section 2, ruling 4).
- **Exit code 2 when a test fails in the measuring run.** It would let one coverage-sensitive
  but correct test block the floor. The maintainer approved reading whatever ran (round 2, part
  1).
- **The exempt count on the `crap` line only, and the folder and reason on every run.** It saves
  an operation and a parse on every run (finding 11.6). But the count on every run is what
  ruling 4 rests on: it is the only trace of what an exemption takes in.

Never weighed in the conversation, listed by the reviewer of section 12, who judged that none
beats the design. The reasons are the reviewer's:

- **`GOCOVERDIR`,** so that a program a test starts would count: the test's own build would need
  `GOFLAGS`, which changes every Go command that an adopter's tests run.
- **`go tool cover -func`** in place of a parser of gofloor's own: it gives rounded percentages,
  no counts, and nothing for a function literal outside a function declaration.
- **Cognitive complexity:** it is not the published formula.
- **A limit that scales with a function's size:** it is a dial (the fifth assumption).
- **Changed functions only,** which is fallow's own gate for new code: it needs a base commit,
  against the 0.1 design's section 2, point 6 (section 11).
- **A first release that does not fail:** it was an option of the first question, and the
  maintainer chose that the score refuses (decision 1).
- **A ratchet:** it is a file of exempted old findings in another form, which stays out
  (decision 4).

## 13. Sources

- Alberto Savoia, "Pardon My French, But This Code Is C.R.A.P. (2)", Artima, 19 July 2007:
  `https://www.artima.com/weblogs/viewpost.jsp?thread=210575`. The formula and basis path
  coverage. Read on 2026-11-29.
- Alberto Savoia, "The Code C.R.A.P. Metric Hits the Fan - Introducing the crap4j Plug-in",
  Artima, 2 October 2007: `https://www.artima.com/weblogs/viewpost.jsp?thread=215899`. The
  threshold, "INITIALLY", the table, both passages beside it, the sentence "30 or higher", the
  5% rule and the disclaimer. Read on 2026-11-29. No archived copy of either page is cited; the
  session scratch folder holds a saved copy of each, which a reboot clears.
- fallow, `fallow-rs/fallow` at commit `5fa1db8`, in a local checkout:
  `crates/engine/src/health/scoring.rs`, lines 832 to 841 for the formula and lines 364 and 466
  for the rounded comparison; `crates/extract/src/complexity.rs`, line 4, and the test
  `nested_arrow_functions_independent_complexity`, for the unit; and its change log, at
  version 3.51.0, entries #2620 (3.26.0), #3822, #166 and #2453, with its rule `complexity-crap`
  and its setting `health.maxCrap`, for the rest of section 3. The reviewers of sections 1, 3
  and 13 named these; the drafter read each of them at that commit, and the reviewer's
  statement on false passes of the estimate (section 3) was not read again.
- gocyclo v0.6.0, `complexity.go`, in the machine's module cache, for section 4.2. Read on
  2026-11-29.
- golangci-lint 2.15.0, for the warning of section 5.3 (trial 11).
- `crap4go`, `github.com/unclebob/crap4go`, read on 2026-11-29 through a fetch agent, for
  section 12.
- The Go command and `go tool cover`, go1.26.0, go1.27.3 and go1.27.4, by the trials of section
  10. Each statement about them in this document is meant to cite a trial; two readers found
  two that did not, which trial 44 now covers. The mode of the folder that `os.MkdirTemp` makes
  (section 6.3) is taken from Go's documentation of the package `os`, and is not tried.
- The probe's tool, its records and the trials' modules are in the session scratch folder
  (Status), and are not committed.

## 14. Alternatives considered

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

Design delta: better, because the new check adds no field to `Check` or `Input` and hands no data between checks (`crap` lists `test` only to be stopped by it, with a note that `test`'s declaration gains), the scoring sits whole in one package with two operations, and the functions the rule refuses are split; against that, the runner gains a rule and `ledger` loses the rule that a row holds findings or a run time and never both.
