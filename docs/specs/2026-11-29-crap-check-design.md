# gofloor: the check `crap`, design

Date: 2026-11-29.

Status: the design below was agreed in conversation on 2026-11-29. The maintainer answered five
questions, one at a time (section 2), and then approved the design in four parts (sections 4 to
8 here). Before and between those answers the beliefs the design rests on were tried by
experiment or read in their sources (sections 3 and 10). Trials made after the last part was
approved showed that under module-wide coverage one package that does not compile stops every
test of its run. An independent reader then checked the first text against the trials' records,
the 0.1 design, the code and the approved parts, and found, among other things, two cases in
which honest code would get exit code 2, a verdict that depended on the host more than the text
said, and a count given wrongly to the maintainer in a part (section 3). The text is written to
those findings. A second reader checked the corrections and found fifteen more points, among
them a nested module that a local `replace` brings into the profile and a test run that could
not run beside a profile that was read; the text is written to those too. A third reader
checked that batch alone and found eleven points, among them a second attempt that passes on
a host that is not the target, for which the text named no outcome, and a remedy that the
text wrongly called the only one; the text is written to those. A fourth reader checked that
batch in turn, judged all eleven answered, and found six smaller points, two of them
sentences that said more than the code does about which test reaches a file behind `!race`;
the text is written to those, in the reader's words where it gave them. So thirteen points
were decided in the writing and were not shown to the maintainer in a part, and ten of them
change what a part said; the end of section 2 lists them, and they wait for the maintainer's
ruling at the review of this text. Nobody but the writer has read the corrections made after
the fourth read: one sentence each in section 2 (point 3), section 4.5 and section 6.5, four
fixtures of section 7.3, and trials 5 and 19 of section 10. No code is written. macOS and
Windows were not tried. This document
amends `docs/specs/2026-11-18-gofloor-design.md`, called "the 0.1 design" below; a section
number without another name is a section of this document, and section 9 lists each place of
the 0.1 design that it changes.

Every measurement in this document was made on 2026-11-29 on one Linux machine (linux/amd64),
with the toolchains named beside it, on copies of the repositories in a session scratch folder
with the network cut off. The raw outputs are not kept. Measure again before relying on one.

## 1. Purpose

A function with many branches that no test runs is where the next change breaks unseen. An
agent writes such a function easily: the code compiles, passes the linter and passes the tests
that exist. The check `crap` refuses a commit that holds one. It joins the number of a
function's branches with the share of its statements that the tests ran, by the published CRAP
formula, and refuses a function at a score of 30 or higher. The finding names the function and
the number of statements the tests must run, so the author needs to know nothing about the
formula.

The model is the CRAP score of the tool `fallow`, for JavaScript and TypeScript, which the
maintainer named. This design takes its gate for one function and nothing else of it (section
11).

## 2. Decisions that shaped the design

Each point is the maintainer's answer to one question, in the order asked. The wording is the
design's; the decisions are the maintainer's.

1. **What the score does.** It refuses. A function that is complex and thinly tested fails
   `check` with exit code 1, like any finding, and the finding gives the number of statements
   the tests must run. The rule enters as a candidate ledger row, earned by its counts on
   rollproof, the canary and gofloor itself, or not at all. This amends the 0.1 design's
   section 2, point 9, and its ruling on complexity scores in section 3 (section 9).
2. **The brief.** The maintainer confirmed eight assumptions and three conditions for "done":
   - coverage is always measured, by gofloor's own test run; there is no estimate and no
     coverage file from outside;
   - only the gate for one function: no ranking of files, no refactoring targets, no severity
     bands;
   - no coverage percentage for a project; only a function's own score can fail;
   - the whole repository, with no file of exempted old findings (0.1 design, section 2,
     point 6), to be brought back once the counts were in;
   - one fixed limit, 30, in both profiles, with no dial (point 8);
   - gofloor computes both halves itself, with the standard library only and no new pinned
     tool;
   - it ships in a minor, with its measured counts (0.1 design, section 11);
   - the message serves the literal author (point 2).

   Done means: the row passes the three proofs of the 0.1 design's section 9.3; rollproof and
   gofloor pass `check` with the row on; and the added test time is inside the 20% rule of the
   evidence pack, or explained. The maintainer later placed rollproof's adoption outside this
   design (section 8), so rollproof's half of the second condition is met there; this build
   ends with gofloor passing and rollproof's counts measured.
3. **Thorough tests are not always enough.** The published formula is used as it is. From 30
   branches a function is refused whatever its tests, and must be split or suppressed with a
   reason. The maintainer chose this over a clause that would let full coverage pass.
4. **Code that no test runs comes in through a folder exemption** in `floor.json`, with a
   written reason, printed on every run. This was the fourth assumption of the brief brought
   back with the counts: rollproof's module `proofs` alone has 125 refused functions (section
   3). A file of exempted old findings stays out.
5. **A seventh check.** `crap` is a check of its own, after `test`; `test` records coverage
   in the runs it already makes and hands it on. A second rule inside `test`, and a check that
   runs the tests again, were turned down (section 12).

The four parts the maintainer then approved: the rule, with the limit at "30 or higher"
(section 4); what the adopter sees and touches (section 5); the hand-off and the scoring
package (section 6); and the row, the proofs and the rollout, with gofloor's own five largest
functions split and none suppressed (sections 7 and 8).

**Decided in the writing, for the maintainer's ruling.** These thirteen points are in the text
and were not shown in a part. Points 1 to 6, 8, 10, 11 and 13 change what a part said, point
13 in one number only; the others add what no part held.

1. **`test` measures coverage whenever the ledger holds the row, whatever checks are named.**
   The part said that `go tool floor check test` alone would run as in 0.1. The run's last
   lines tell the author to rerun one check, and a test run without coverage is a different
   build from the one that failed. So `test` has one command for one ledger (section 6.2).
2. **A run whose coverage a package's build broke is run again without coverage** (section
   6.3). The part did not know that module-wide coverage joins the build of every test binary
   of a run to every package the run tests (section 10, trial 9). Without this, an author on a
   host where one package does not compile would run no test at all.
3. **Which files are judged** (sections 4.1 and 4.5). The part judged every file of the
   module's packages that is not a test file, and made a file that the test build never
   compiles a gap off the target and a count on it. The text judges, on every host, only the
   files that `build` compiles for the target with none of the discovered tags, so that every
   host judges the same files, as every host analyses the same files (0.1 design, section 5,
   rule 5). Three things follow. A file for another system, or one that imports `"C"`, is a
   count even on a host whose tests compile it. A file of the target that no test run
   compiles is, on the target, judged as run by no test, where the part made it a count:
   otherwise the build line `//go:build !race` on an untested file would pass the rule. Its
   cost is that a test in another package reaches such a file only when the second run tests
   that package and it imports the file's package, directly or through others; a test file
   of the file's own package that builds without the race detector and cgo brings it into the
   second run (section 4.5). And off the target the gap covers only functions of 5 branches
   or more, since no others can be refused.
4. **Which suppression of `crap` is reported as useless** (section 5.3). The part said: one
   that suppresses nothing. The text reports only one that can suppress nothing on any run:
   one that stands at no function of 5 branches or more in one of the target's files.
   Coverage differs between hosts and between a machine and CI wherever a test skips, so a
   suppression that one run needs can suppress nothing on another; were that a failure, a
   repository could be left with no way to pass on both. The finding is one of the row
   `nolintlint`, whose texts already say this. Its message has golangci-lint's form, and a
   comment that also breaks the one form is reported by `lint` and by `crap` both.
5. **The scoring package's operations** (section 6.4): `AddProfile` returns no error and keeps
   it for `Judge`; `HostGap` and `Lost` are new; `Judge` also takes the exempt folders, and
   also gives the host's cause when the host kept a run from measuring; `Exempt` is new.
6. **What a unit is** (section 4.1): the part said each function or method with a body. A
   function literal outside every function is judged as a function of its own, as the probe
   counted it, since otherwise moving code into `var f = func() { ... }` would pass the rule;
   a function named `_` is not judged, since Go measures no coverage for it (trial 14).
7. **The Go command's `coverage:` line is left out of a failed package's printed lines**
   (section 6.2), so `test` prints what it printed in 0.1.
8. **The rules for an entry of `crap.exempt`** beyond the part's (a path from the root
   module's folder, no pattern, a folder with no Go file is exit code 2, a list needs a
   reason): no `..`, no absolute path, no empty entry, no entry twice, never the root module's
   folder itself; "no Go file" means none that is not a test file, where the part said no Go
   file; and the check of an entry is made on every run of `check` and of `fix` (section 5.4).
   The listing is made by a count of its own, so that it prints on every run of `check` that
   reaches the checks, as the maintainer's answer says, and not only on a run that reaches
   `crap`. An exemption does not change the `Result:` line.
9. **How `crap` follows `test`** (section 5.5): `crap` lists `test` as the check that stops
   it; `test` gains the note `the tests failed`; a check is now also `not run` when a check it
   lists was `not run`, with that check's note; and with the row `test` switched off, `crap`
   is `not run`.
10. **What the reading refuses and what it drops** (section 6.4). The part made a source file
    that does not parse an error; the text makes it one only for the target's files outside
    the exempt folders. Four more causes make `crap` an `error`: a profile line that is not a
    block, a block given two numbers of statements, a block in no unit, and a unit of more
    than one branch with no block. A profile line that names a file `Judge` does not judge is
    dropped. A file that a `//line` directive touches is not judged.
11. **A killed run can leave its folder of profiles** in the cache folder (section 6.2). The
    part said "removed once read", which a killed run cannot do.
12. **What the read sample of this row means** (section 7.1).
13. **Smaller texts:** the message of a unit run by no test, and the name `function literal`
    (section 5.2); that one suppression silences every finding of `crap` at its line (section
    5.3); and the column of the method in the example of section 5.2, which the part showed
    as 6 and is 20.

## 3. Background

**The metric.** Alberto Savoia and Bob Evans published the CRAP score in 2007 (section 13).
For one method, with `comp` its cyclomatic complexity and `cov` the percentage of it that
tests cover:

```
CRAP = comp² × (1 − cov/100)³ + comp
```

Their text says that a method "with a CRAP score of 30 or higher" is crappy. Their table says
that complexity up to 5 needs no coverage and that complexity 30 passes at 100%; both of those
score exactly 30, so the table means "above 30". The two disagree. They measured basis path
coverage, called the numbers "highly experimental", and wrote that 30 was chosen "initially".

**fallow.** fallow computes the same formula (its `crates/engine/src/health/scoring.rs`, read
in a local checkout), rounds to one decimal, and reports a function at a score of 30 or
higher, as an error by default. Its complexity is McCabe's. Its coverage comes from a coverage
file of another tool, or, with none, from an estimate of 85, 40 or 0 percent. Its change log
shows where its trouble came from: the estimate, which gave false failures, and the matching
of a foreign coverage file to functions, which fell back to the estimate in silence. gofloor
has neither: it runs the tests itself, so coverage is always measured (section 2, point 2).

**What Go gives.** `go test -coverprofile` writes, for each block of statements, its
position, its number of statements and how often it ran. By default a test is credited only
with its own package; `-coverpkg=./...` credits every test of a run with every package the
run tests. `go tool cover -func` reports one percentage for a function declaration and folds
closures into it. Go measures statements, not paths.

**The probe.** On 2026-11-29 a throwaway tool measured what the rule would refuse, on
rollproof at commit `f4fdd61`, the canary `github/gh-actions-lock` at `90ae563`, and gofloor
at `c27e2c3`. rollproof and the canary ran under the machine's go1.27.3, and gofloor under
go1.27.4, which its `go.mod` names; gofloor itself would set go1.27.0 for rollproof and
go1.26.7 for the canary, from their `go` lines, and neither was on the machine. The probe's
coverage percentages agreed with `go tool cover -func` on all 27 profiles it read, with no
mismatch. It judged every file of a module that is not a test file, where this design judges
the target's files (section 4.1), so gofloor's own numbers can differ a little from these.
With module-wide coverage and closures folded:

| Module | Functions | Refused | Tests could clear | 30 branches or more |
|---|---|---|---|---|
| gofloor | 334 | 6 | 1 | 5 |
| rollproof, root module | 655 | 13 | 9 | 4 |
| rollproof, module `proofs` | 354 | 125 | 120 | 5 |
| canary | 752 | 26 | 18 | 8 |

rollproof's root count is 13 in exact arithmetic. The probe counted 12: for one function with
25 branches and 52 of 65 statements run, the score is exactly 30, and the probe's
floating-point score was 29.999999999999996. So the design computes in whole numbers (section
4.4). The module `proofs` holds programs run by hand: none of its 4,370 statements ran, and
115 of its 125 refused functions are in `package main`.

What the probe settled:

- **Other packages' tests must count.** With each test credited only with its own package the
  canary had 51 refused functions and not 26.
- **Closures fold.** Scoring each closure alone never refused a function that folding passed.
- **The limit.** "30 or higher" refuses, beyond "above 30", 4 functions in the canary, 1 in
  gofloor, 3 in rollproof's root and 36 in `proofs`. The part that put this choice to the
  maintainer said 4 for rollproof's root; 3 is the count in whole numbers.
- **Time.** Medians of three runs, in seconds, with each package's own coverage, with
  module-wide coverage, and with none: canary 4.01, 4.07, 4.00; gofloor 56.7, 59.3, 67.1
  (runs spread from 56 to 76); rollproof 43.1, 43.5, 45.1; `proofs` 2.36, 2.48, 3.51. Four
  first timings were lost, so the numbers are rough. Coverage added no time that these runs
  could show.
- **Coverage is not quite repeatable.** In rollproof one or two functions changed by one
  statement from run to run. No verdict changed between the runs of one module.

## 4. The rule

### 4.1 What is judged

A unit is one of:

- a function or method declaration with a body, whose name is not `_`;
- a function literal that stands outside every function declaration, in the value of a
  package-level variable. The outermost such literal is the unit.

A function literal inside a unit counts toward that unit: its branches and its statements are
the unit's. This is what `go tool cover -func` and gocyclo do for a declaration. Go measures
no coverage for a function named `_`, which nothing can call (trial 14).

The units judged are those of **the target's files**: the Go files of the module that are not
test files (a name that ends in `_test.go`) and that `build` compiles for the target with none
of the discovered tags (0.1 design, section 5, rules 3 and 5). These are the files that every
host analyses, so every host judges the same units. Section 4.5 says what happens to the
units of other files.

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
any test binary, in either run of `test` (0.1 design, section 5, rule 13). So a test in one
package counts for a function in another, and a file that only the second run compiles is
measured there.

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

For a refused unit with fewer than 30 branches, the finding gives the smallest number of
statements `n` for which the comparison is false with `r = n`.

### 4.5 What is not judged, and a file that no test run compiled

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
  that name in the package when there is one.
  `lint` already refuses such a directive outside a generated file (0.1 design, section 7,
  rule 6), so there the run fails on it whatever `crap` does.
- **A unit in a file that is not one of the target's:** a file for another system or
  architecture, behind a discovered tag, behind the tags `ignore` or `tools`, or one that
  imports `"C"`. This holds on every host, also on one whose test run compiles the file. The
  floor's analysis does not reach such a file either (0.1 design, section 5, rules 3 and 5,
  and section 15). A file among them that does not parse adds nothing to the count.

A file that no test run on this host compiled is one that the merged profile does not name.
For a unit that holds a statement, in such a file of the target's, there are two cases:

- **On the target, the unit is judged as run by no test.** With no statement run the
  comparison of section 4.4 does not depend on the number of statements: the unit is refused
  from 5 branches. Such a file is one that the first run's settings leave out, behind `!race`
  or `!cgo`, in a package that the second run does not test, because the plain form compiles
  no test file of it (0.1 design, section 5, rule 13), and that no package of the second run,
  nor a test of one, imports, directly or through others (trials 13, 18 and 19). A test file
  of that package which the plain form compiles brings the package into the second run, and
  the finding names that remedy (section 5.2). A test of another package reaches the file
  only when the second run tests that package too, which needs a file of it, test or not,
  that the first run leaves out and a test file of it that the plain form compiles (0.1
  design, section 5, rule 13), and when that package or one of its tests imports the file's
  package, directly or through others; the file is then in the profile, and its units are
  judged like any other. On a target host with no working C compiler the first run is the
  plain form, so the file is compiled and measured there like any other.
- **On another host, a unit of 5 branches or more is not judged, and that is a named gap,** as
  the packages that do not build for the host are a gap of `test` (0.1 design, section 5,
  rule 6): the host cannot tell what the target's tests run. It is counted on the line. A
  unit of fewer than 5 branches passes, since no run could refuse it.

A unit with no statement passes on every host, whatever the profile names: it has one branch.

### 4.6 Limits

- **Statements, not paths.** The authors measured basis path coverage. With the same tests
  Go's figure is higher, so the rule is more lenient than the authors meant. Go's coverage
  also does not see inside `a && b`: the statement ran, whichever side decided it. fallow
  makes the same substitution.
- **Run is not checked.** The score shows that tests ran the code, not that they check
  anything. A test with no assertion clears a finding.
- **Splitting untested code passes.** A function of 20 untested branches cut into five of 4
  passes. The rule cannot tell a good split from this one; review can.
- **From 30 branches the rule is a cap on branches.** The 0.1 design ruled a complexity score
  out as a convention (its section 3). The maintainer chose the published formula knowing
  this (section 2, point 3). gofloor's five such functions are named in section 8; the other
  seventeen the probe found were not read.
- **Coverage is this run's, on this host.** A test that skips itself counts for nothing, so a
  function can be refused on one host and pass on another, or be refused in CI and pass on
  the author's machine, wherever a test skips by the system or by the environment. gofloor's
  own tests skip 26 times on Windows and once on Linux. The remedies are a test that runs
  there, a split, or a suppression with that reason, which no run reports as useless (section
  5.3). The verdict that gates is CI's, on the target.
- **A function within one statement of the limit can change sides between runs,** when its
  tests take different paths on different runs. The finding prints the statements run and
  their total, so such a change can be seen. `test` does not rerun to settle it.
- **Code that only another process runs is not measured:** a test that starts the built
  program, or itself again, gives the functions it reaches no coverage.
- **Each module is measured alone.** A test in one module gives no coverage to a function of
  another, a nested module of integration tests included (0.1 design, section 5, rule 7).
- **Tests behind a discovered tag do not count,** since gofloor compiles them and does not
  run them (0.1 design, section 5, rule 4).
- **Ways past the rule that show in a diff and nowhere else:** a file behind a discovered tag
  with a stub for the default build is only counted; a hand-written file under a
  `// Code generated ... DO NOT EDIT.` line is only counted, as `lint` leaves it out; a
  `//line` directive in a file under that line, when it gives the name of a hand-written file
  of its package, leaves that file only counted too (section 4.5); code in a folder gofloor
  does not search, a `testdata` package that the program imports among them, is seen by no
  check of the floor; a suppression can stand, unreported, on any function of 5 branches or
  more; and `crap.exempt` can name every folder of a repository but its root. Each needs a
  line that review can see, and the last two a written reason.
- **A package's own coverage percentage is nowhere printed or judged.**

## 5. What the adopter sees and touches

### 5.1 The summary line

`crap` is the seventh line of the summary, after `test`:

```
test              ok     43.5 s   host linux/amd64, seed 1846304985172261937
crap              FAIL    0.3 s   3 findings; 655 functions judged, 354 exempt
```

The example is made up: its seed and its time are invented, and its counts are those of
rollproof's two modules drawn as one. The note gives the findings when there are some, then
the units judged, then each of these when it is not zero, in this order: `<n> exempt`,
`<n> in generated files`, `<n> in files a line directive touches`, `<n> outside the target's
build`, and, off the target, `<n> not compiled on this host`. With several modules each module
has its own line, as for every check.

### 5.2 A finding

```
crap
  crap (3): a function has many branches and tests run too few of its statements
    Why: branchy code that no test runs breaks unseen at the next change.
    Fix: add tests that run more of the function's statements, or split it
    internal/images/images.go:39:6  Store has 9 branches; tests run 0 of its 27 statements and must run at least 10
    internal/run/run.go:296:20  setUp has 25 branches; tests run 52 of its 65 statements and must run at least 53
    internal/config/validate.go:109:6  validate has 36 branches; from 30 branches no test clears it: split it
```

The three are real functions of rollproof at `f4fdd61`, with the probe's numbers. A finding
stands at the unit's name; a method prints its name without its receiver, since the position
tells which it is; a function literal outside every function stands at its `func` keyword and
prints as `function literal`. The score is not printed: the author cannot act on it, and the
two numbers beside it say the same. A unit judged as run by no test (section 4.5) has no
count of statements. With fewer than 30 branches its message is
`<name> has <n> branches; no test run compiles its file: add a test file to its package that builds without the race detector and cgo`.
From 30 branches it is the message of the third finding above, since no test clears such a
unit.
The reason and the fix come from the ledger row (section 7.1); the position and the message
from the check.

### 5.3 The suppression

The one form of the 0.1 design's section 7, rule 6, with the name `crap`, at the end of the
line the finding stands on:

```go
func (s *runState) setUp(ctx context.Context) bool { //nolint:crap // <reason>
```

- gofloor's scan of suppressions accepts the name `crap` while the ledger holds the row, and
  refuses it as it does today when the row is off. Every other rule of the one form applies
  to it unchanged, and it may stand beside the names of lint rules.
- It silences every finding of the row `crap` at that line, the finding of a unit judged as
  run by no test included.
- golangci-lint 2.15.0 says nothing about the name: its report of a suppression that matches
  nothing names only the linters it knows (section 10, trial 11). So the check `crap` reports
  a suppression of `crap` that can suppress nothing on any run: one that names `crap` and
  does not stand at the end of the line of a unit of 5 branches or more, in one of the
  target's files. A unit below 5 branches is never refused, and neither is a unit of any
  other file. It is a finding of the row `nolintlint`, whose reason and fix already say what
  to do, printed under the check `crap`, with the message
  `` directive `<the comment>` is unused for linter "crap" ``, which is golangci-lint's own
  form for a name it knows. A comment that also breaks the one form, one with no reason for
  example, is reported twice, by `lint` and by `crap`, as a space after `//` is reported
  twice today (0.1 design, section 9.5).
- A suppression on a unit of 5 branches or more that this run passes is not reported. Another
  host, or CI, may refuse that unit (section 4.6), and a report here would leave the
  repository with no way to pass on both.
- It is not reported in a generated file, where no suppression is counted or judged today,
  nor in an exempt folder, nor with the row `nolintlint` switched off, as no suppression is
  judged then. It is reported only by a run in which `crap` judges.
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

- `crap.exempt` is a list of folders, each a path from the root module's folder with forward
  slashes. An entry names one folder: no pattern, no `..`, no absolute path, no empty string,
  no entry twice, and never the root module's folder itself, since an entry is for a folder
  of the repository and not for the repository.
- Every unit at or below an exempt folder is exempt, in whichever module its file lies, a
  nested module included.
- A list with an entry is looser than the profile, so it needs a `reason` in the same object,
  by the rule of the 0.1 design's section 6.3. A `reason` beside no entry is exit code 2, by
  the same rule.
- An entry at or below which gofloor finds no Go file that is not a test file, in the folders
  it searches, is exit code 2, as invalid settings are, on every run of `check` and of `fix`,
  so that an entry does not outlive its folder.
- Only `crap` leaves the folder out. Its code is still built, linted, scanned and tested, and
  its tests count toward the coverage of every other function.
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
  (0.1 design, section 7, rule 7): every unit of section 4.1 at or below the folder, in a
  file of any kind that is not a test file. A file that does not parse adds nothing to the
  count; a file that cannot be read stops the run with exit code 2 before the checks, as it
  does for the count of suppressions. The folder and the reason are escaped where the entry
  is built (0.1 design, section 7, rule 11). The run's `Result:` line is not changed by an
  exemption: the check ran, and its outcome is its own. With the row `crap` switched off
  there is no listing.

The cost: a new file in an exempt folder is exempt with no change to `floor.json`. The count
in that listing is the only trace, and review of it stays with the repository's owners. The
exemption is not the file of exempted old findings that the 0.1 design puts off (its section
2, point 6): it names a folder for a stated reason, not a list of findings that happened to
exist.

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
- With the row `test` switched off, which only the test harness does, `crap` is
  `not run: test is switched off`. The check `crap` gives that result itself, from the ledger
  in use, before it reads anything: the runner leaves a switched-off check out of what a
  check lists, and must go on doing so for the proofs of the rows `build` and `compromised`.
  So with that row off the line of `crap` names one of two causes: `no packages`, which the
  runner finds first, or this one. `test` is the one check that `crap` lists, so no other
  check stops it then.
- `go tool floor check crap` runs `compromised`, `build` and `test` before it.
- The scheduled scan of the workflow, `check vulnerabilities compromised`, does not run it.
- `fix` repairs nothing for it.

### 5.6 Outcomes

A finding below is a refused unit that no suppression silences, or a suppression of `crap`
that section 5.3 reports. The first row that applies decides.

| Case | `crap` is |
|---|---|
| `test` failed, was `not run`, or is switched off | `not run` |
| A run of `test` could not run, also when the other run was measured | `error` |
| A run of `test` gave no coverage for a cause that is not known to be the host's: no cache folder, or a second attempt in which every package built, on any host (sections 6.3 and 6.5) | `error` |
| The reading fails (section 6.4) | `error` |
| The host is not the target, and it kept a run of `test` from measuring: a package does not compile there, or none builds there (section 6.3) | `gap`, and nothing is judged |
| Coverage was read, and there is a finding | `FAIL` |
| Coverage was read, there is no finding, the host is not the target, and a unit of 5 branches or more is in a file of the target's that no test run here compiled (section 4.5) | `gap` |
| Coverage was read, and none of the above | `ok` |

When there is a finding and the gap of the seventh row applies as well, `crap` is `FAIL` and
the gap is listed, as for `test`. An `error` is exit code 2 and a gap in CI is exit code 2, by
the rules of the 0.1 design's section 4.4. Nothing in this table is a pass that was not
measured. The listing of section 5.4 is printed in every case.

## 6. Inside the tool

### 6.1 The hand-off from `test` to `crap`

`crap` needs the coverage that `test` measured for the same module in the same run. A check
declares that need, as it declares that it needs packages or dependencies:

```go
type Check struct {
    Name                                            string
    NeedsPackages, NeedsDependencies, NeedsCoverage bool
    // ...
}

type Input struct {
    Shared
    Module   *repo.Module
    Go       tools.Go
    Tags     repo.TagPlan
    Coverage *crap.Coverage // nil unless a check of the ledger in use needs coverage
}
```

When a check that the ledger in use holds declares `NeedsCoverage`, the runner makes one
`Coverage` for each module and gives it to every check of that module, whatever checks are
named. `test` fills it when it is there, and `crap` reads it. The runner still knows no check
by name. With the row off there is no `Coverage`, and `test` runs exactly as in 0.1.

### 6.2 What `test` changes

With a `Coverage`:

- Each run it starts adds `-coverpkg=./...` and `-coverprofile=<file>`. Nothing else of the
  command changes: the seed, the race detector, cgo and the packages are those of the 0.1
  design's section 5, rules 6, 11 and 13.
- The profile's file is in a folder of this run's own, made under `coverage` in gofloor's
  cache folder with mode 0700. `test` hands each profile to the `Coverage`, which reads it at
  once, and removes the folder before it returns. A run that is killed can leave its folder
  behind; no later run reads it or removes it.
- The `Reproduce:` line carries `-cover -coverpkg=./...`, so the rerun is the same build. It
  names no profile file, so the author's rerun writes nothing.
- A failed package that has no failed test prints its own output (0.1 design, section 7, rule
  9). Under coverage the Go command adds a line to it, such as
  `coverage: 20.0% of statements in ./...` (trial 8). `test` leaves out a package's own output
  line that begins `coverage:`, so its lines are those of 0.1.
- A coverage problem never changes `test`'s outcome. It is `crap`'s to report.

The same `test` command runs whatever checks the author names.

What `test` reads of the stream does not change. Under coverage a package with no test file
ends with a `pass` event and a line that ends `coverage: 0.0% of statements`, where a plain
run gives a `skip` event and `[no test files]` (trial 8); `test` reads neither event of a
package for its verdict, only a `fail`.

### 6.3 A package that does not compile in the test's form

Under `-coverpkg=./...` the build of every test binary of a run depends on every package that
the run tests. A package among them that fails to compile then fails the build of every test
binary of the run, with each package's `fail` event naming the one failed build (trial 9;
under go1.26.0 and go1.27.3, for a `main` package and for another). The first run tests every
package of the module. Without coverage only that package fails. A package can pass `build`,
which analyses for linux/amd64 with cgo off, and still not compile in a test run's form: on a
host that is not the target, or, on the target, in a file behind the `race` tag or one that
imports `"C"`.

So: **when a run with coverage reports a failed build of one of the module's own packages,
`test` discards that run, runs the same command again without the two coverage flags, and
judges the second attempt alone**, as 0.1 judges it. A `Reproduce:` line of that run gives
the command of the attempt that was judged, with no coverage flag. A failed build of a
package outside the module is still a run that could not run (0.1 design, section 5, rule
10), with no second attempt. Then, by what the second attempt reports:

- **A package fails to build, on the target.** `test` fails as it does in 0.1, with one
  failed package, and `crap` is `not run: the tests failed`.
- **A package fails to build, on another host.** That is the host gap of 0.1 for that
  package, and the other packages' tests run. `test` tells the `Coverage` that the host kept
  this run from measuring (`HostGap`), and `crap` is a gap: it names the host and says that a
  package does not compile there, so coverage was not measured and no function was judged.
- **Every package builds, on any host.** The trials did not produce this: coverage alone
  would have to break the build. `test` tells the `Coverage` that the run's coverage is lost
  (`Lost`), and `crap` is an `error` with the output of the first attempt's failed build.

In the last two cases a failed test of the second attempt makes `test` fail, and `crap` is
then `not run`, by the first row of section 5.6.

`test` also calls `HostGap` when no package builds on the host and `test` is a gap with no
run (0.1 design, section 5, rule 6). And it calls `Lost` for every run that could not run,
so that a profile of the other run is never read as the whole: the first run can be measured
and the second not run at all (0.1 design, section 5, rule 13), and the files that only the
second run compiles would then look as if no test ran them.

The cost is a second start of the Go command in those cases. The first attempt stops at the
build, so it is short.

What coverage does not change: a package that no test imports is not linked into the test
binary, and its `init` does not run there (trial 10).

### 6.4 The scoring package, `internal/crap`

The check has a module and its coverage, and wants every unit with its numbers.

```go
// Coverage is what the test runs of one module measured.
func (c *Coverage) AddProfile(path string) // test: a run ended and measured; read its profile now
func (c *Coverage) HostGap(cause string)   // test: this host kept a run from measuring
func (c *Coverage) Lost(cause string)      // test: a run gave no coverage for any other cause

// Judge reads the module's files and gives every unit: its place and name, its branches,
// its statements and those run, and, for a unit that is not judged, why. When the host kept
// a run from measuring, it gives no unit and the cause that HostGap was told.
func Judge(m *repo.Module, c *Coverage, exempt []string) (units []Function, hostGap string, err error)

func (f Function) Refused() bool                    // 30 or higher, in whole numbers
func (f Function) Needs() (statements int, ok bool) // ok is false from 30 branches

// Exempt counts the units at or below each folder, from the files alone.
func Exempt(m *repo.Module, folders []string) (map[string]int, error)
```

Which files are the target's comes from the part `repo`, which works it out for `build`; how
`Judge` is given it is for the plan, and its signature, here and in section 14, may gain an
argument for it.

`Judge` returns an error, and `crap` is then `error`, in six cases:

1. `test` told the `Coverage` that a run's coverage is lost, or no run added a profile and
   none was told a host gap;
2. a profile is missing, cannot be read, or holds a line that is not a block;
3. two lines give one block different numbers of statements;
4. one of the target's files, outside the exempt folders, does not parse;
5. a block of a file that is judged lies in no unit;
6. a unit with more than one branch has no block, in a judged file that the profile names.

`AddProfile` keeps a failure of the second or third kind for `Judge` to return, so `test` has
no branch for it. The last two mean that a file changed during the run or that gofloor misread
it, and neither is ever a pass; the probe met neither in 2,095 units. An error comes before a
host gap: with both, `Judge` returns the error and `crap` is `error`. With a host gap and no
error it returns the cause and no unit, and `crap` is the gap of the fifth row of section
5.6, with that cause in its text.

A profile line that names a file whose units `Judge` does not judge is dropped, whatever the
file. Such a line can only withhold coverage from a unit and never give it, so dropping it
cannot turn a refusal into a pass. The cases met in the trials:

- a `testdata` package that a test imports (trial 5);
- a package of another module of the repository, which a local `replace` brings into the
  run: its files belong to that module's own run (trial 16);
- the name of a grammar file that a `//line` directive in a generated parser gives (trial
  15);
- a file that section 4.5 leaves out.

A `//line` directive that names another Go file of the package would lay its blocks on that
file's units, and could give them coverage they do not have. So that file is left out too
(section 4.5), and its lines are dropped with the rest.

The cost of dropping: a profile whose names gofloor failed to match to the module's files
would no longer stop the run. Its units of 5 branches or more would be refused as run by no
test on the target, and be the gap of section 4.5 on another host, which is wrong and is
never a pass. The form of a profile's names on Windows is not tried (section 10). The
fixtures of section 7.3 that pass only when a test's coverage reaches its function are what
would show such a fault on each job.

A block with no statement adds nothing; go1.27.3 writes one for an empty body (trial 10). The
profile's mode is the Go command's own choice, `atomic` with the race detector and `set`
without, and `Judge` asks only whether a block ran.

The check `crap`, in `internal/checks`, turns the units into the result: the findings, the
counts and the gap. `Judge` says of a unit that no test run compiled its file; the check,
which knows the host, decides between the two cases of section 4.5. It asks the part
`suppress` for the places of the suppressions that name `crap`, which is one new operation of
that part, and holds them against the units (section 5.3). The command counts the exempt
units with `Exempt` before the checks, for the listing of section 5.4.

### 6.5 Where gofloor writes

One more kind of file in the user's cache folder: the coverage profiles of a run, in a folder
of the run's own, removed before `test` returns. With no cache folder, or when that folder
cannot be made, `test` runs without coverage and calls `Lost`, and `crap` is `error` on every
host, as `lint` and `vulnerabilities` could not run with no cache folder (0.1 design, section
8). `test` calls `Lost` for a run it starts: when no package builds on the host and it starts
none, it calls only `HostGap` (section 6.3), and `crap` is the gap of the fifth row of section
5.6.

### 6.6 Effect on the existing code

- `checks`: one more declared need, in the form `Check` already has; one more field of
  `Input`; the check `crap`; the changes of `test` (sections 6.2 and 6.3).
- `runner`: it makes the `Coverage`, and a check is `not run` when a check it lists was
  (section 5.5).
- `report`: the listing of section 5.4, from the command's count and not from a check's
  result.
- `settings`: one more object, and the check of its entries against the folders.
- `suppress`: one more name, and one operation.
- `ledger`: a row may hold findings, a run time and a read sample together, where today a lint
  row holds the first and last and a row of another check the run time only; its test and its
  document change with it.
- `scaffold`: one more item of the instruction file (section 9).

The function `test` grows while it has 37 branches, so it is split first (section 8).

## 7. The ledger row and how the check proves itself

### 7.1 The row

| Field | Value |
|---|---|
| Rule and check | `crap` |
| Tool | `gofloor` |
| Defect class | a function has many branches and tests run too few of its statements |
| Reason | branchy code that no test runs breaks unseen at the next change. |
| Fix | add tests that run more of the function's statements, or split it |
| Fixture | `testdata/fixtures/crap` |

The row comes after the row `test`. Its evidence holds, for rollproof and for the canary, both
its findings, as a lint row's, and its run time, as the row of another check's, and a read
sample: of the first ten findings read on each, how many name a function where tests or a
split are the right answer, against one the reader would suppress. The numbers are measured
by gofloor's own evidence tests in the build, not taken from the probe.

The row is a candidate, as the rows of the 0.1 design's section 9.5 were: a rule that cannot
produce a fixture it alone rejects is dropped and reported to the maintainer, and the
maintainer decides on the row from its numbers (0.1 design, section 9.1).

### 7.2 The three proofs

The fixture is a module with one exported function of 6 branches that no test runs, beside a
function that a test runs, clean under every other row.

1. `check` exits with 1 and names `crap` at the function's line, with the row's reason and fix
   and the message of section 5.2.
2. With the row switched off the same module passes, and `test` there runs without coverage.
3. The shared clean module still passes with the row on.

Proof 2 of the row `test` changes: with that row switched off, the line of `crap` reads
`not run` (section 5.5), which that proof allows for `crap` alone.

### 7.3 More fixtures, each proven by proof 1 or as a passing run

- a function of 30 branches that the tests run in full is refused, with "split it";
- a function of 5 branches is refused when no test runs it and passes when one statement runs;
- a function at exactly the limit (25 branches, 52 of 65 statements) is refused, and passes
  with one statement more;
- a function of 5 branches that only another package's test runs passes;
- a function of 5 branches in a file behind `!race` that only the second run compiles passes;
- a function of 5 branches in a file behind `!race`, in a package with no test file, which
  no package that the second run tests imports, directly or through others, is refused as
  run by no test on the Linux jobs, and is a gap on the macOS and Windows jobs; one of 30
  branches there is refused on the Linux jobs with "split it". The gap on the Windows job
  needs that job's C compiler, with which its first run uses the race detector; without one
  its first run is the plain form, which compiles the file, and the function is refused
  there. Whether the Windows job has one is not verified;
- a function of 5 branches in a file behind `!race`, in a package with no test file, passes
  when a package that the second run tests imports its package and runs the function;
- a function literal outside every function is refused, and a function named `_` is not
  judged;
- a suppressed function passes; a suppression at a function of 5 branches that the tests run
  passes; a suppression at a function of 4 branches, and one at a line that holds no function,
  each fail under `nolintlint`;
- an exempt folder passes and is listed, also on `check lint` alone; an entry with no Go file
  below it, an entry with no `reason`, and the root module's folder as an entry are each exit
  code 2;
- a unit in a generated file, one in a file for Windows and one in a file that imports `"C"`
  are counted and not judged, on every job;
- a generated file whose `//line` directive names a grammar file leaves the run `ok`;
- a root module that requires a nested module through a local `replace`, with a root test
  that runs a function of 5 branches of the nested module, which has no test of its own: the
  root module's line is `ok`, and the nested module's line refuses that function with 0 of
  its statements run, so the root's test gave it no coverage;
- a failed test leaves `crap` `not run`, and so does a module whose files are all behind a
  discovered tag, with the note `no packages`;
- a package with a file behind the `race` tag that does not compile, beside a tested package:
  on the Linux jobs `test` fails with the lines of 0.1 and one failed package, and `crap` is
  `not run`; on the macOS and Windows jobs `test` and `crap` are each a gap;
- on the macOS and Windows jobs, a package in which a file calls a function that only a file
  for Linux defines, beside a tested package: the other package's tests run, and `test` and
  `crap` are each a gap;
- `go tool floor check test` with the row on runs the same test command as `check`.

### 7.4 Tests of the parts

- `internal/crap`: branch counts against counts made by hand, for each construct of section
  4.2; the assignment of blocks from recorded profiles of both supported Go releases; the
  comparison at the limit, one statement either side, and with numbers too large for 64 bits;
  each error and each dropped line of section 6.4.
- `test`: the events of a run with coverage, a package with no test file among them, recorded
  under both releases; the dropped `coverage:` line; the second attempt of section 6.3, in
  each of its three cases; a second run that could not run after a first that was measured,
  which makes `crap` `error`.
- `runner`: a check that lists a check that was `not run`.
- `settings`: each rule of section 5.4 for an entry.
- `suppress`: the name `crap` with the row on and off, alone and beside a lint rule's name.

The proofs run on the six jobs of the 0.1 design's section 9.4. A proof that holds on some
jobs only skips on the others, and its name joins that system's file of expected skips
(`.github/skips`), which the job compares. Until the jobs run, macOS and Windows are expected
to work and not verified.

## 8. gofloor's own findings, the rollout and the version

gofloor must pass its own `check` under `strict` (0.1 design, section 9.4). At `c27e2c3` the
rule refuses six of its functions:

| Function | Branches | Statements run |
|---|---|---|
| `internal/osv/ranges.go:189` `coverRange` | 40 | 96.7% |
| `internal/checks/gotest.go:38` `test` | 37 | 100% |
| `internal/repo/tags.go:98` `DiscoverTags` | 34 | 98.5% |
| `internal/checks/lint.go:100` `lint` | 33 | 100% |
| `internal/floortest/vulndb.go:34` `vulnDB` | 31 | 89.3% |
| `cmd/floor/main.go:33` `main` | 5 | 0% |

The five with 30 branches or more are split, each as a task of its own under the tests that
already run them, and `main` is thinned. gofloor suppresses none of them. `test` is split
before it gains the code of section 6.

rollproof's adoption is its own piece of work, outside this design. By the probe it has 13
functions to clear in its root module, and its module `proofs` is the case the exemption was
designed for.

The rule adds failures, so it ships in the next minor (0.1 design, section 11, point 2) with
its numbers (point 3). The maintainer chooses the number at the release.

## 9. What this changes in other documents

The 0.1 design is edited in the build, and an independent reader checks the edits. The places:

- **Section 2, point 9.** A coverage threshold for a project stays out. A function's own
  score is in. The amendment is recorded where later decisions amend the points.
- **Section 2, points 6, 8 and 11.** Point 6 stands (section 5.4 says why the exemption is not
  the file it puts off). Point 8: `crap.exempt` is a setting with a reason, added because the
  first adopter needs it; the limit is not a dial. Point 11: a passing run can also list
  folders that `floor.json` exempts.
- **Section 3.** gocyclo and gocognit stay out as tools; the ruling that a complexity score is
  a convention is amended by section 2, point 3 here.
- **Section 4.2.** A named `crap` runs `compromised`, `build` and `test` before it.
- **Section 4.4.** Exit code 2 also covers coverage that could not be measured or read, and
  an entry of `crap.exempt` that is not accepted. The paragraph on a check that another
  stopped gains `crap`, which a failed `test` stops and which never makes the code 2 then.
- **Section 5.** Seven checks; the table gains `crap`. Rule 1 names the new rule beside rules
  2 and 12. Rules 2 and 12 also leave `crap` `not run`. Rule 13 gains the coverage flags and
  the second attempt of section 6.3. A new rule states section 5.5.
- **Section 5.1.** The two gaps of `crap` (section 5.6); four causes of `not run` where it
  says three; and beside them the note `test is switched off`, which only the harness
  produces.
- **Section 6.3.** The object `crap` (section 5.4).
- **Section 7.** The examples gain a `crap` line. Rule 1: the fourth cause of `not run`, which
  is `crap`'s only; a compromised dependency, which is no longer `test`'s only; the order of
  the causes; the note `test is switched off`, which only the harness produces; and the
  counts on the `crap` line. Rule 5: `crap` is the sixth check that is not a lint rule; its
  reason and its fix come from its row, its position and message from the tool. Rule 6: the
  name `crap`, and the suppression of it that `crap` reports. Rule 8: `crap` can be
  suppressed in the code, and a folder exempted in the settings file. Rule 9: the
  `Reproduce:` line's flags and the line left out. Rule 11: an exempt folder and its reason
  join the texts escaped where they are built. The part "Not verified, allowed by floor.json"
  also lists exempt folders, on every run.
- **Section 8.** The part `crap`; one more check where mechanic 3 says six; where gofloor
  writes (section 6.5).
- **Sections 9.1 and 9.2.** The evidence of the row `crap` holds findings, run time and a read
  sample; the row names gofloor; and 9.2's sentence on the five checks that are not lint rules
  becomes six, of which `crap` takes its fix from its row.
- **Section 9.3.** The fixtures of section 7, and proof 2 of the row `test` (section 7.2).
- **Section 10.** The instruction file gains one item:

  ```
  - `crap` names a function whose branches the tests do not run. Add tests that
    run them, or split the function and test its parts.
  ```

  `init` never overwrites a file, so an adopter of 0.1 does not get it; the finding's own
  `Fix:` line has to be enough, and is written to be. gofloor's own repository holds no
  `AGENTS.md`, so nothing of its own changes with the item.
- **Section 9.4.** The files of expected skips gain the proofs of section 7 that hold on some
  jobs only.
- **Sections 16 and 17.** A pointer to sections 10, 13 and 14 of this document.

The README says seven checks where it says six and gains `crap` in its table, `crap.exempt`
under the settings, and one line on the suppression. `docs/ledger.md` is generated from the
ledger.

## 10. Trials

All on 2026-11-29, on linux/amd64, with the network cut off, on throwaway modules unless a
repository is named. Under go1.27.3 unless another toolchain is named.

1. **A package with no tests is in the profile,** with every block at 0. Tried under go1.26.0
   too.
2. **`-coverpkg=./...` repeats each block once for each test binary;** the lines merge by
   position.
3. **The profile is still written when a test fails.**
4. **Module-wide coverage survived** a package that builds only for Windows, which the
   profile leaves out; a package with only tests; a `main`; a generated file; and a file that
   imports `"C"`, which is measured at its own source lines. Exit code 0, nothing on standard
   error, no line of the `-json` stream that is not an event. Tried under go1.26.0 too.
5. **The second run of `test`,** with `CGO_ENABLED=0`, no `-race` and one folder as its
   argument, wrote a profile that names that folder's files, the `!race` file the first run
   leaves out among them, and no other package's; that folder's package imports no other
   package of its module, so this agrees with trials 18 and 19. On gofloor itself the first
   run's profile
   named `internal/osv/testdata/semver/semver.go`, a `testdata` package that a test imports.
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
   output. Under go1.26.0 and go1.27.3.
9. **One package that does not compile stops every test binary under `-coverpkg=./...`.** A
   package with a file behind `//go:build race` that does not compile, beside a tested
   package: without coverage the tested package passed and one package failed; with coverage
   both failed to build, and each `fail` event named the same failed build. The same with a
   `main` package. Under go1.26.0 and go1.27.3. Without coverage too, the Go command compiled
   the package that has no test. The independent reader ran the first form again under both
   releases, with the same result.
10. **A package that no test imports does not run in the test binary.** Its `init` printed
    nothing under coverage, while the tested package's own `init` printed in both runs. Under
    go1.26.0 and go1.27.3. In that profile go1.27.3 wrote a block with no statement for a
    function with an empty body.
11. **The suppression.** With gofloor at `c27e2c3` and golangci-lint 2.15.0, on a module with
    `//nolint:crap // <reason>` and `//nolint:errcheck,crap // <reason>`: golangci-lint
    reported the second as unused for `errcheck` and said nothing about `crap`; gofloor's own
    scan refused the name in both; and the count listed `crap 2`.
12. **The race that failed one run of rollproof's tests** in the probe was in a run without
    coverage. Every run of the probe with coverage passed.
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

Not tried:

- macOS and Windows, in every part; the path of a profile on Windows among them.
- A second 1.26 toolchain, and the canary and rollproof under 1.26 or under the toolchains
  gofloor would set for them.
- A build that fails only because of coverage (section 6.3, the third case).
- Whether `-coverpkg=./...` changes the outcome of any real test, beyond the probe's runs.
- The time of a second attempt (section 6.3).
- A module with a `go.mod` `ignore` directive under `-coverpkg=./...`.
- Whether Go leaves any function but one named `_` without a block.
- A `//line` directive that names another Go file of its package (section 6.4).
- A nested module that a `replace` brings in under a module path that is not below the
  root's.
- The probe's counts with only the target's files judged.

## 11. Not in this design

- A coverage percentage for a package, a module or a repository, printed or judged.
- A dial for the limit, in a profile or in `floor.json`.
- A complexity rule that does not look at the tests.
- fallow's other uses of the score: its ranking of files, its refactoring targets, its
  severity bands, its thresholds for one path, and its gate that judges only new code.
- A file of exempted old findings (0.1 design, section 15).
- Path coverage, and coverage inside `&&` and `||`.
- Coverage from tests behind a discovered tag, which gofloor compiles and does not run (0.1
  design, section 5, rule 4).
- Judging a file that is not one of the target's: one for another system, behind a discovered
  tag, or one that imports `"C"` (0.1 design, section 15, has the analysis of cgo code).
- Any use of the coverage outside `crap`.
- rollproof's adoption.

## 12. Approaches turned down

- **A second rule inside `test`.** The ledger lets several rules share a check, so no
  hand-off would be needed. But `test` would read `FAIL` when every test passes, and `test`
  cannot be suppressed in the code while this rule must be.
- **`crap` runs the tests itself.** Self-contained, and `test` stays as it is. But every test
  runs twice, about 45 s more on rollproof and 57 s on gofloor, and two runs can disagree.
- **Each test credited only with its own package.** No package's build is joined to another's
  (section 6.3), but it doubled the canary's findings (section 3) and refuses code that an
  integration test in another package runs.
- **A verdict on the target only, and a gap on every other host.** Every host would agree,
  and `test` would run as in 0.1 off the target. But an author on macOS or Windows would
  learn of a finding only from CI.
- **A report of every suppression that suppresses nothing on this run.** It is what
  golangci-lint does for its own rules. But this rule's answer changes with the tests a host
  runs (section 5.3).
- **A pinned tool.** gocyclo counts branches and reads no coverage. `crap4go` computes the
  same formula with the standard library, but its repository says "All rights reserved" and
  has no tagged version, so it cannot be pinned.
- **A clause that lets full coverage pass from 30 branches.** The maintainer chose the
  published formula (section 2, point 3).

## 13. Sources

- Alberto Savoia, "Pardon My French, But This Code Is C.R.A.P.", part 2, Artima, 2007:
  `https://www.artima.com/weblogs/viewpost.jsp?thread=210575`. The formula, the sentence "30
  or higher", the table, basis path coverage, "highly experimental". Read on 2026-11-29.
- Alberto Savoia, the crap4j post, Artima, 2007:
  `https://www.artima.com/weblogs/viewpost.jsp?thread=215899`. Read on 2026-11-29.
- fallow, in a local checkout: `crates/engine/src/health/scoring.rs`, lines 832 to 841, for
  the formula; its rule `complexity-crap`, its setting `health.maxCrap` and its change log for
  the rest of section 3. Read on 2026-11-29.
- gocyclo v0.6.0, `complexity.go`, in the machine's module cache, for section 4.2. Read on
  2026-11-29.
- The Go command and `go tool cover`, go1.26.0, go1.27.3 and go1.27.4, by the trials of
  section 10. Nothing about them is taken from documentation alone.

## 14. Alternatives considered

### internal/settings

Common case: an adopter has a folder of programs that no test runs, and wants the rule to leave it alone with the reason on record.

**A. One list and one reason**

- `crap.exempt`: a list of folders
- `crap.reason`: one string, by the rule every object of `floor.json` has

```
{ "crap": { "exempt": ["proofs"], "reason": "Programs run by hand against a cluster." } }

{ "crap": { "exempt": ["proofs", "tools/gen"], "reason": "Programs run by hand; the generator is run by its author." } }
```

**B. A reason for each folder**

- `crap.exempt`: a list of objects, each with `folder` and `reason`

```
{ "crap": { "exempt": [ { "folder": "proofs", "reason": "Programs run by hand against a cluster." } ] } }

{ "crap": { "exempt": [ { "folder": "proofs", "reason": "Run by hand." }, { "folder": "tools/gen", "reason": "Run by its author." } ] } }
```

**C. No setting; a comment in each file** (expected to lose)

- `//floor:exempt crap // <reason>` at the end of a file's `package` line

```
package main //floor:exempt crap // run by hand against a cluster
```

Third design: not needed; option A asks one line of the adopter for the common case.

| Criterion | A | B | C |
|---|---|---|---|
| Ease of use for the common caller | One line for one folder | One object for one folder | One comment in every file, and in every new file |
| Interface size | 1 key, and the `reason` the object has anyway | 1 key and 2 keys inside it | A second form of comment beside `//nolint` |
| Generality | One reason must cover every folder listed | A reason for each folder | A reason for each file |
| Information hidden | Which files a folder holds stays out of the file | The same | Nothing: the list is spread over the code |
| Implementation simplicity | The reason rule of `settings` as it is | A list of objects, which `floor.json` has none of, and a second reason rule | A new comment to scan, judge and count |
| Efficiency | One prefix test for a file | The same | One read of each file's package line |

Pick: A.

Losers: B, because `floor.json` has no list of objects and one reason rule for an object, and one reason can name two folders.
Losers: C, because every file needs a comment, the one form of a suppression gets a second, and the maintainer chose a folder exemption (section 2, point 4).

### internal/checks

Common case: the check `crap` needs the coverage that `test` measured for the same module in the same run.

**A. A need the check declares, and a slot the runner gives**

- `Check.NeedsCoverage bool`
- `Input.Coverage *crap.Coverage`, nil unless a check of the ledger in use needs coverage

```go
var Crap = Check{Name: "crap", NeedsPackages: true, NeedsCoverage: true,
	After: []string{"test"}, Run: crapRun}

if in.Coverage != nil { // in test
	args = append(args, "-coverpkg=./...", "-coverprofile="+profile)
}

units, gap, err := crap.Judge(in.Module, in.Coverage, in.Policy.Exempt) // in crap
```

**B. `crap` reads the result of `test`**

- `Result.Coverage *crap.Coverage`
- `Input.Earlier map[string]Result`

```go
return Result{Outcome: OK, Note: testNote(note), Coverage: cov} // in test

units, gap, err := crap.Judge(in.Module, in.Earlier["test"].Coverage, in.Policy.Exempt) // in crap
```

**C. Files by convention in a work folder** (expected to lose)

- `test` writes `<cache>/coverage/<module>/run-1.out` and `run-2.out`
- `crap` reads every file it finds there

```go
args = append(args, "-coverprofile="+filepath.Join(in.CacheDir, "coverage", key, "run-1.out")) // in test

units, err := crap.JudgeFiles(in.Module, filepath.Join(in.CacheDir, "coverage", key)) // in crap
```

Third design: not needed; in option A neither check does anything for the other beyond reading or filling the field.

| Criterion | A | B | C |
|---|---|---|---|
| Ease of use for the common caller | `test` fills a field; `crap` reads it | `crap` must know the name `test` and look its result up | Both must build the same path |
| Interface size | 1 field of `Check`, 1 of `Input` | 1 field of `Result`, 1 of `Input` | No field; a naming rule |
| Generality | Any later check that needs coverage declares it | Any check reads any earlier result, which nothing else needs | Only for what fits in a file |
| Information hidden | Who measures stays between the runner and `test` | `Result`, which the report prints from, carries what no report prints | The coupling hides in file names |
| Implementation simplicity | A few lines of the runner, which reads the ledger for the need | The runner passes every earlier result on | Clean-up, and a rule for a stale file |
| Efficiency | The profile is read once | The same | Read from disk a second time |

Pick: A.

Losers: B, because `Result` is what the report prints from and coverage does not belong there, and `crap` would name `test` to find it.
Losers: C, because a file left by a killed run could be read as this run's, and nothing in the code would show that the two checks are joined.

### internal/crap

Common case: the check has a module and its coverage, and wants every function with its numbers and a verdict.

**A. One call that judges a module**

- `func (c *Coverage) AddProfile(path string)`
- `func (c *Coverage) HostGap(cause string)`
- `func (c *Coverage) Lost(cause string)`
- `func Judge(m *repo.Module, c *Coverage, exempt []string) (units []Function, hostGap string, err error)`
- `func (f Function) Refused() bool`
- `func (f Function) Needs() (statements int, ok bool)`
- `func Exempt(m *repo.Module, folders []string) (map[string]int, error)`

```go
in.Coverage.AddProfile(profile) // in test, after a run that measured

units, gap, err := crap.Judge(in.Module, in.Coverage, in.Policy.Exempt)
// with an error crap is error; with a gap it is a gap, and there is no unit
for _, f := range units {
	if f.Refused() {
		n, ok := f.Needs()
		// one finding
	}
}
```

**B. The pieces, for the check to join** (expected to lose)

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
```

Third design: not needed; option A leaves the caller no work between the profile and the verdict.

| Criterion | A | B |
|---|---|---|
| Ease of use for the common caller | One call, then a loop over its result | The caller parses files and assigns blocks itself |
| Interface size | 7 operations, 2 types | 3 operations, 1 type, and the syntax tree in the caller's hands |
| Generality | One module with its coverage, which is every use | Any use, none of which exists |
| Information hidden | The syntax tree, block positions, the difference between two Go releases, the formula | Only the formula and the profile's text |
| Implementation simplicity | More inside the package | Less inside, and the hard part in the check |
| Efficiency | Each file parsed once | The same |

Pick: A.

Losers: B, because the check would hold syntax trees and block positions, and the rule for assigning a block, which two Go releases make delicate, would sit outside the package that is tested for it.

Design delta: neutral, because the hand-off adds one declared need in the form `Check` already has, while the runner gains a rule, `test` gains a second attempt and so must be split before the change, and `ledger` loses the rule that a row holds findings or a run time and never both.
