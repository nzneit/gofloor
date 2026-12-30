# gofloor: the check `deadexport`, design

Date: 2026-12-09.

Status: approved by the maintainer on 2026-12-12. On 2026-12-09 the maintainer approved a design for
the first-ranked candidate of the spike in `.superpowers/fallow-spike/`, the rule on dead code, and
asked that the first drafting go ahead without questions to them. A drafter wrote this text from the
brief `.superpowers/dead-exports-design/brief.md`; it asked the maintainer nothing. Where a choice
is the maintainer's, the text recommended one and listed it under "Decisions for the maintainer"
below, with a cell for the maintainer's word, which every decision now carries. An independent
reader then read the draft and reported 5 important and 25 smaller findings (`reader-findings.md`,
beside the brief); the drafter applied them, and `rulings.md` records each place where it departed
from the reader's words. The reader's findings moved the recommendation of D3 from C1 to C2. At the
maintainer's request an independent judge then gave a second opinion on D1 to D10 (the judge's
review, beside the brief). On 2026-12-11 the maintainer accepted the judge's recommendations as
amended and asked the drafter to fold them in: D1 to D10 now carry the maintainer's word, the name
of the rule became `deadexport`, and D11 to D15 are new decisions that the judge's review or an
amendment left open. The reader read the fold-in, and its findings were applied. Later on 2026-12-11
the maintainer ruled on D11 to D15: the recommendation for D11, D13, D14 and D15, and for D12 the
alternative, no hand-off between `crap` and `deadexport`. Every decision now carries the
maintainer's word. On 2026-12-12 a review at the maintainer's request found 3 important and 5 minor
problems (`fable-spec-review.md`, beside the brief, F1 to F8); the maintainer ruled on F1, F3 and
F4, and all eight were folded in (`fable-review-fold-in.md`, beside the brief, says where). The
reviewer checked the fold-in on 2026-12-12 and found one important and three minor problems
(`fable-spec-review-check.md`, beside the brief, whose items G1 to G4 are its own, not the
hand-back's G1 named below), which were folded in. The reviewer checked that second fold-in on
2026-12-12 and found it clean; its two minor findings, on this paragraph, were applied
(`fable-spec-review-check-2.md`, beside the brief); the maintainer approved the spec as a whole on
2026-12-12. The program was then built on the branch `deadexport` (pull request 15). The other two
items of the spike's answer, whole-module duplication and the wording of the `crap` fix line, are
deferred by the brief and are not in this design. On 2026-12-13 a review of pull request 15 found
that the program rooted generic bodies, which RTA cannot take. A spike
(`.superpowers/deadexport-plan/generic-roots-spike.md`) compared three fixes, and on 2026-12-14 the
maintainer approved D16 and the amendment that carries it. On 2026-12-14 a review of its
implementation (`.superpowers/deadexport-plan/review-d16.md`) found false findings and a panic, and
the maintainer ruled to close its findings C1 to C3 by one rule: an interface's unexported method is
rooted by package and name. On 2026-12-15 a scoped re-review
(`.superpowers/deadexport-plan/review-d16-r1.md`) found transitive sealing and generic-helper
assertions (including `errors.AsType` and `errors.As`), unguarded paths, an overbroad tilde-pointer
refusal, and a field-name collision in `receivers`; fix round 2 closed them.

This document amends `docs/specs/2026-11-18-gofloor-design.md`, called "the 0.1 design" below, at
the places section 9 lists. "The crap design" is `docs/specs/2026-11-29-crap-check-design.md`, whose
structure this text follows. "The spike" is `.superpowers/fallow-spike/`, with its agents A
(experimenter of dead code), the main session and the spike's judge. "G1" is item G1 of the
rollproof hand-back draft, `.superpowers/rollproof-handback/draft.md`, line 503, which waits for the
maintainer; this design does not decide it (the paragraph after the decisions says what it depends
on). A section number without another name is a section of this document.

Every trial of the drafter was made on 2026-12-09, and trial 23 on 2026-12-11, on one Linux machine
(linux/amd64, 16 cores, with other work running beside it), on copies of the spike's snapshots:
rollproof at `1f30fae`, the canary `github/gh-actions-lock` at `90ae563`, and gofloor at `8995ba6`.
The snapshots ran under the toolchain their `go.mod` names, go1.27.4, and the canary under go1.26.7,
as gofloor would set them; the drafter's own fixtures ran under go1.27.4, and today's floor chose
go1.26.0 for them from their `go` lines. macOS and Windows were built for and never run. The records
are in the session scratch folder (`work/drafter/`), which a reboot clears, and the trials and the
drafter's rulings are in `trials.md` and `rulings.md` beside the brief; none of these is tracked.
Measure again before relying on a number.

Marks: **Run** means the drafter ran it and saw the output (section 10, by trial number). **Run,
spike** means an agent of the spike ran it, as its file records, and the drafter did not run it
again unless the text says so. **Run, reader** means the independent reader ran it, on 2026-12-09
unless the text gives 2026-12-11, as the reader's findings beside the brief record, and the drafter
did not run it again. **Run, judge** means the independent judge of D1 to D10 ran it on 2026-12-11,
as the judge's review, beside the brief, records under its trial number T1 to T13, and the drafter
did not run it again; the spike's own judge is always called "the spike's judge". **Run, the
review of 2026-12-12** means the reviewer of F1 to F8 ran it on that day, as its review, beside the
brief, records; "Read, the review of 2026-12-12" is a read of its own. **Run, the fold-in** means
the editor who folded that review in ran it on 2026-12-12, as `fable-review-fold-in.md` records.
**Run, the spike of 2026-12-13** means the generic-roots spike ran it on that day, as
`.superpowers/deadexport-plan/generic-roots-spike.md` records. **Run, the review of 2026-12-14** and
**Run, the review of 2026-12-15** mean the D16 reviews ran it on those days, as `review-d16.md` and
`review-d16-r1.md` record. **Run, the implementation of 2026-12-14** and **Run, the implementation
of 2026-12-15** mean the D16 implementation rounds ran it on those days, as `generic-roots-impl.md`
and `STATE.md` record. **Read, that run's result** means read in the recorded CI run on pull request
15 at `fc6ac5d`. **Read** means read in source or documentation, at the place named. **Unverified**
means neither; every such item is in section 15, which fails closed: nothing listed there counts as
a pass.

## Decisions for the maintainer

| # | Decision | Recommended | Alternatives, and their cost | Your word |
|---|---|---|---|---|
| D1 | The name of the rule, of its check and of its suppression (section 5.3); the three are one word on purpose, since the output is where an author learns which name to write | `deadexport`, suppressed with `//nolint:deadexport // <reason>`. It names what sets the rule apart from `unused`, an exported name; it says "dead", which holds where the only call of a function is from dead code, and "uncalled" does not (Run, judge, T6); and it is free: golangci-lint v2.15.0 names it nowhere, and no `//nolint` in this machine's module cache names it (Run, judge, T12). Its cost: `deadexport: ok` can be read as "no dead exported name", while types, constants and variables are not judged; and "export" is a less plain word than "called" | `uncalled`, the earlier recommendation: the published analyzer `github.com/stevenh/go-uncalled` has the name, with the reverse sense (a call that should be there is missing), and golangci-lint's pull request 3348, "feat: add uncalled linter", is open and labelled `blocked` (Run, judge, T11; Run, reader, 2026-12-11: still open, with the same labels, last updated 2025-05-20); a merge would leave gofloor unable to admit that rule set under its name, and a rename of gofloor's rule is hand repair of every suppression in every adopter. `deadcode`: the name of golangci-lint's removed linter (Read, golangci-lint v2.15.0 `pkg/commands/internal/migrate/migrate_linter_names.go:832`, its list of deprecated linters); `//nolint:deadcode` lives on in real code (7 files in this machine's module cache, trial 12), and gofloor would read such comments as this rule's | accepted, 2026-12-11, the judge's recommendation as amended |
| D2 | Where the rule runs (section 5.4) | An eighth check of its own, `deadexport`, right after `lint`. It must come before `crap` in the output: for a dead function of 5 branches or more, which both report, the two give opposite fixes, and `crap`'s fix, a test, clears both findings and keeps the function (Run, judge, T9; D12), so that, read from the top, the author meets "delete it" first | A rule inside `lint`: the lint configuration is golangci-lint's, a program that cannot be built would make `lint` an `error` although golangci-lint ran, and `check lint` would grow by one whole-program run per tag set. An eighth check after `crap`: no summary line moves, but the static checks are no longer together and `crap`'s fix is read first | accepted, 2026-12-11, the judge's recommendation as amended |
| D3 | The tool (section 6.1) | C2: gofloor's own analysis program on golang.org/x/tools v0.53.0, its source kept in gofloor's module as embedded data under `testdata`, with its module files named `go.mod.txt` and `go.sum.txt`, written into gofloor's cache folder and built there by the Go command. One version number, one pull request per change, and gofloor's own job `floor` builds what an adopter builds. With the judge's condition: the program must pass the floor, by a test (D11), since gofloor's own floor does not search `testdata`. Its costs: a new build path (its parts tried, trials 20 to 22) and the way of D11. One more reason for it: the hashes of x/tools, x/mod and x/sync are in the `go.sum` that gofloor ships, and gofloor's own hash is in the adopter's `go.sum`, so a changed hash stops the build (Run, judge, T10); under A and C1 the build does not read the `go.sum` that the program's module ships: `go install <module>@<version>` of a module whose `go.sum` held a wrong hash of x/mod built with `GOSUMDB=off`, where a build of the same files with `-mod=readonly` stopped (Run, reader), so the checksum database is its one check (that part Go's documented behaviour, not run) | C1, the same program as a nested module of gofloor's repository, pinned in the ledger's table of tools and built as golangci-lint is: mechanic 1 unchanged and the program under gofloor's own floor, but gofloor's own job `floor` cannot fetch a pinned version before its tag exists, so each change of the program needs a tagged commit of its own before a pull request pins it, or that job must build from the working tree and so run what no adopter runs (Read; section 12). A, pin `golang.org/x/tools/cmd/deadcode` v0.53.0: its roots are fixed, so A exists only with D4's "programs and tests only"; the false findings of a library and of a nested module stay (trials 1, 2), the one filter that removes them drops 6 of the canary's 7 true findings (trial 6), and 36 of gofloor's 72 fixture folders end "no main packages" (trial 11); it writes Go telemetry and starts a crash-reporting child, as govulncheck, already pinned, does (telemetry: trial 19; the child: Read, `golang.org/x/telemetry` `start.go:144-176`, none seen in trial 19; govulncheck: Read, `golang.org/x/vuln@v1.10.0/cmd/govulncheck/main.go:18`). B, x/tools in gofloor's own `go.mod`: against the 0.1 design's section 4.1, and an adopter's `go get` then chooses the x/tools that gofloor runs (trial 14). D, an analysis of gofloor's own on the standard library: the most code and the most risk, in the one part where a miss is a silent wrong fix (a method that an implicit conversion keeps alive, reported as dead, and its deletion compiles) | accepted, 2026-12-11, the judge's recommendation as amended |
| D4 | What counts as a caller (section 4.2) | Programs; tests, benchmarks, fuzz tests and examples with an output line; the exported API of each package that is neither `main` nor under `internal/`, in the narrow form: the exported methods of the module's types whose values the API hands out, by the closed list of paths of section 4.2, item 3, which holds an exported constant of a module type and a type argument of a generic type, of this module or another, wherever that type stands (`iter.Seq[T]`, `*atomic.Pointer[T]`, the module's own `Handle[T]`), and in which every exported type name of an API package, an alias included, counts as handed out with what it holds, and by the rule that where the walk cannot tell whether a type is handed out, it counts as handed out; each internal package that another module of the repository imports, as a whole (D15); each function that a `//go:linkname` directive or an assembly file names, other than generic code (D16). Without the constant and the type argument of another module's generic type the prototype gave 3 false findings that another module's code calls (Run, judge, T1, T2); with them the four modules still give 0 / 0 / 7 / 0 (Run, judge, T4). Without the exported type names and the type argument of the module's own generic type, the text gave 3 false findings and the prototype, which already walked the type names, 1 (Run, the review of 2026-12-12); with them the counts stay 0 / 0 / 7 / 0 on the sets run, the canary's one and the others' set with no tags (Run, the review of 2026-12-12). Its cost: it reports a method of a type that the API only accepts, which another module can still reach by a zero value that type inference or reflection makes, as `zero(lib.Take).Method()` does (Run, reader); no code that does this was seen. The amendment of 2026-12-12 narrows that cost: a method of an internal type that is an exported field of an exported API struct is not reported, although the API only accepts the struct | The wide form, the exported methods of every module type that the API names, parameters included: it reports no such method, and so, on the canary, it reports 5 of the 7, dropping two methods that nothing calls and that another module could reach only through a zero value of a type that packages public by their path only take as a parameter (trial 5; Run, judge, T4, with its own implementation). A's roots, programs and tests alone: 7 false findings of 9 in a library (trial 1), and one through a nested module (trial 2) | accepted, 2026-12-11, the judge's recommendation as amended; amended 2026-12-12 by the maintainer after the Fable review (F3) |
| D5 | Tag sets (section 4.3) | One analysis per tag set; a finding is kept only when every set that compiles its file reports it, which is G1's form. "Nothing calls X" is true only if it is true in every build that holds X. D5 does not depend on the ruling on G1, and does not decide it. A limit of the tag plan, not of the form: a function in a file behind one tag whose only caller is behind another tag is kept as a finding, although a build with both tags calls it, since gofloor builds two tags together only when one constraint asks for both (Run, judge, T8); D8's Fix line covers it | The union, as `lint` keeps its findings today: 3 false findings in trial 3, and 2 kept in T8. Every set, the spike's judge's first words: never keeps a finding in a tagged file (trial 3), and keeps nothing in T8 | accepted, 2026-12-11, the judge's recommendation as amended |
| D6 | What is judged (section 4.1) | Exported functions, and exported methods of any receiver type, in a package under `internal/` or named `main`, where "under `internal/`" is the exact test of section 4.1 (the maintainer's ruling of 2026-12-12 on the Fable review, F1); not in `testdata`, not in a generated file, and never a test, benchmark, fuzz test or example function | A's rule, which leaves out the exported methods of an unexported type. `unused` does not report such a method that nothing calls either, so under A's rule it is in no rule's reach (Run, judge, T5); and a function whose only caller is such a method is reported with no cause the author can see, while with any receiver type both are reported (Run, judge, T6). It adds no false class: a method of a type that live code converts to an interface is reachable whatever its receiver (Read, `rta.go:437`). The four modules give the same counts either way (trial 4) | accepted, 2026-12-11, the judge's recommendation as amended |
| D7 | A module that nothing can call into, one in which no tag set has a root of section 4.2. It has two causes: the module has no program, no test, no package outside `internal/`, no other module of the repository that imports it, and no function that a `//go:linkname` directive or an assembly file names, other than generic code (section 4.2, item 5); or its only program is in a file the floor does not build, as a program for another system (Run, judge, T7) (section 5.5) | `FAIL`, with each judged function as a finding, and the note `no program, test or API that this floor builds calls into this module`, with the count of files not compiled for the target that the `build` line already prints (Run, judge, T7). In the second cause each finding is D8's case | `not run`, with a fifth cause of the 0.1 design's section 7, rule 1: it never changes the exit code and stands for "nothing in the module to check", while here there is code and all of it is dead (only a module that gofloor does not see, whose path is below this one's or the root's, can call it: section 4.6), so the module would pass in silence. `error`, exit code 2, would tell the author not to change code, where code must change | accepted, 2026-12-11, the judge's recommendation as amended; the aside's words aligned with section 4.6 on 2026-12-12, the choice unchanged |
| D8 | The Fix line (section 5.2) | It says by the class when to suppress instead of deleting: when only a build that this floor does not make calls the function, with the kinds of file as examples: a file for another system or architecture, one that imports "C", one behind `//go:build ignore` or `tools`, and one behind a second build tag (Run, judge, T8) | The `unused` row's fix as it is: deleting a function that only a file for another system calls passes the floor on Linux (trial 9). Naming, in each finding, a file outside the floor's build that mentions the function: not designed and not needed for the row (section 11) | accepted, 2026-12-11, the judge's recommendation as amended |
| D9 | The instruction file that `init` writes (section 9) | No new item. Its weak spot: the file's item for `crap` says to add tests, and for a dead function of 5 branches or more one test clears both findings and the function stays (Run, judge, T9). The repair in the tool was declined (D12), and an item would reach no adopter of today, so D2's order is the only help | One item, as for `crap`. `init` never overwrites a file, so only new adopters would get it, and gofloor's own `AGENTS.md` changes with it | accepted, 2026-12-11, the judge's recommendation as amended |
| D10 | The release (section 8) | A minor that does not wait for rollproof's adoption; its evidence pack and the maintainer's approval of it gate it, as for any minor. The wait of `crap` was for rollproof's numbers on a rule with 138 findings there; here rollproof has none (Run, trial 4; Run, judge, T4), and the evidence tests measure it with no adoption. The precedent itself did not hold: for 0.2 the maintainer first ruled that the release waits, and then the tag `v0.2.0` was published, on `6a3b73c`, before the adoption, which merged the next day by the tag (as the judge's review records). D10 cannot be chosen apart from three things: whether an upgrade with no finding counts toward the 0.1 design's section 13.4 (D14); whether the second half of G1 ships in the same minor, in which case rollproof removes 15 suppressions by hand and its upgrade is no longer the version line alone (G1 is not decided here); and that no adopter has built the program on a hosted runner, which one run of rollproof's workflow on a pre-release would show without gating the tag | Wait for rollproof's adoption, as the release of `crap` was first ruled to | accepted, 2026-12-11, the judge's recommendation as amended |
| D11 | How the program is held under the floor, D3's condition (section 6.1) | (b): the program lives as a real nested module of gofloor's repository, which gofloor's own floor checks as every module at or below the root module's folder (0.1 design, section 5, rule 7): `tidy`, `build`, the lint rows, `deadexport`, `test` and `crap` on its code, and the daily scan of `vulnerabilities` and `compromised` on x/tools, x/mod and x/sync, the one way in which x/tools is ever scanned against the live sources. The copy under `testdata` that gofloor embeds is written from it and held equal to it by a test, as `docs/ledger.md` is held equal to the ledger (0.1 design, section 9.2). Its costs: two copies of one program in the repository; a step that writes the copy; and, under gofloor's profile `strict`, an advisory against x/tools, x/mod or x/sync, called or not, fails gofloor's own job `floor` and its daily scan at once, until the module files are bumped by hand | (a): a test writes the folder out as a module and runs `check` on it, as the harness runs a fixture. One copy only, but each of the six proof jobs pays a whole `check`, and its `vulnerabilities` and `compromised` read the harness's fixed data (0.1 design, section 9.3), so x/tools is never scanned against the live sources. Neither way was tried | accepted, 2026-12-11, the recommendation |
| D12 | `crap` and `deadexport` on one function (section 4.6; D2, D9) | The judge's lean: `crap` does not judge a function that `deadexport` reports, so that the author meets one finding and one fix, "delete it". A function whose `deadexport` finding a suppression silences is judged by `crap` as before. Its cost: a hand-off between two checks, which the crap design took out on purpose (its section 6.4), and an amendment of the crap design; `deadexport` runs before `crap` (D2), so the runner can hand its kept findings on. When `deadexport` gave no kept findings to hand on (switched off, `not run`, `error`, or not in the run, as in `go tool floor check crap`), `crap` judges every function as today; whether a named `crap` should run `deadexport` before it is part of this decision | Leave it, with D2's order as the only help: no hand-off, but `crap`'s fix, a test, clears both findings and keeps the dead function (Run, judge, T9), and whether an agent then tests or deletes is not known (section 15) | the alternative, 2026-12-11: leave both as they are; the maintainer does not want to build and keep a hand-off between checks |
| D13 | The run time (section 8) | Accept it, and state it in the evidence pack as any check's: on rollproof about 21 s at low load (Run, judge, T4, one run) and 25 s under load (trial 7), 16 to 19% of the sum of the ledger's other times there (129.3 s). The 0.1 design's section 9.6 compares each number with the previous release's and gives a slowdown above 20% to the maintainer; a new check has no previous number, so that line does not decide this one. What the release changes against the previous one is the time to a passing check on a clean machine and the duration of the proofs on each host, which the pack measures and this design has not. The one precedent, the crap design, stated its time against `test` as released (71 to 95%) and explained it as outside the rule; against `build` (7.0 s) this check's time would be so too. A module with more tag sets costs more. A cut is a later trial (section 15) | Cut it before the release by a way not yet tried: load the dependencies from export data, or skip a tag set that cannot change a verdict; each costs a trial, and the first trades precision for time | accepted, 2026-12-11, the recommendation |
| D14 | Whether an upgrade with no finding counts toward the 0.1 design's section 13.4 (section 8; D10) | It counts, by the letter of section 13.4 ("a move to a newer minor release" with no change "beyond the version line and what `go tool floor fix` writes"), and the evidence pack records that it had no finding, so that the maintainer sees how little of "without hand repair" it tested; it still tests the first build of the program on the adopter's runner. The 0.1 design's roadmap calls version 0.4 "the first real upgrade" (its section 2, the paragraph of 2026-11-30, and section 13.3); by this choice it counts whatever the release's number, a release numbered before 0.4 included | It does not count: an upgrade with no finding tests little of "without hand repair" (the judge's words), so version 1 waits for upgrades that brought work | accepted, 2026-12-11, the recommendation; confirmed the same day: it counts whatever the release's number, a release numbered before 0.4 included |
| D15 | The grain of "an internal package that another module imports" (section 4.2, item 4) | The whole package is API, so none of its functions is judged, as the judge recommends to start with: the import block is all the scan reads, and rollproof's nested module imports none (Run, judge, T13), so it costs the first adopter nothing | Only what the other module names is a root: more is judged, but the scan must read the other module's uses, not its import blocks alone. Under the coarse form a repository whose nested modules import much of the root's internal code has little judged | accepted, 2026-12-11, the recommendation |
| D16 | How generic code is rooted (sections 3, 4.2 items 3 and 5) | The general instance: each generic root built once with type arguments from its constraints (an interface of a constraint's methods; a type of a type set). Each unexported method of an interface rooted by package and name, on each type of the method's package, or its pointer, that has a method of that package and name, for three sources of interfaces: what the API hands out or accepts, the constraints of the generic roots (including constraints sealed transitively), and every interface that a package of the module asserts or converts a value to, or invokes an unexported method on, directly or through instantiated generic helpers, closures or synthetic wrappers (the maintainer's ruling of 2026-12-14 on the review's C1 to C3, extended in fix round 2 for `errors.AsType`, `errors.As` and generic helpers). Nothing rooted for a `//go:linkname` or assembly reference to generic code. A safety net: a guard that fails with a stated cause if a root is still a generic body, and a `recover` that turns a panic of x/tools during rooting, in the general instances or in `rta.Analyze` into exit 1 with its cause. On the spike's 51 probes no false finding, `n04b` included, no lost true finding, and no panic where the earlier roots panicked on 23 (Run, the spike of 2026-12-13; Run, the review of 2026-12-14); the reviews' `q01`, `q02`, `q03c`, `q04`, `q04b`, `r01` to `r04`, `r22`, `r23` and `r28` to `r30` give only their true findings (Run, the implementation of 2026-12-14; Run, the implementation of 2026-12-15); 0 / 7 on rollproof and the canary, unchanged (Run, the spike of 2026-12-13; Run, the implementation of 2026-12-15). Its cost: about 770 lines in three new files, a synthetic package and a type substitution that x/tools and go/types do not export among them (Read, `deadexport/general.go`, `typeargs.go`, `subst.go`); a method that only shares a sealed method's name keeps what it calls alive (`q06`), and on x/tools 2 true findings of 497 are lost, since dead code is read for conversions; and generic code with no general instance stops the check (section 4.6) | Root the instances the module builds, else walk the generic body: 3 true findings lost, and a false finding where the module instantiates with one type and another module with another. Walk the generic body: no false finding on the probes, 3 true findings lost, and a hand-made model of RTA's runtime types, calls through interfaces and calls of function values, blind to a dependency's types. Leave the generic body as root: `rta.Analyze` panics on common public code (`fmt.Sprint(xs)` in a generic function), and the check reads `could not run` | accepted, 2026-12-14, the maintainer: A as drafted, and n04b closed by the same rule; 2026-12-14, after review: C1 to C3 closed by one rule, by package and name |

What this design depends on, G1: the design takes G1's form for its own findings because trial 3
shows it is the only form of the three that keeps both true findings and no false one, and because a
finding that says "nothing uses this" is true only if it is true in every build that holds the
function (D5). If the maintainer takes G1, `unused` and `deadexport` share the form, and the 0.1
design's section 5, rule 3 states it once for both. The two share one helper either way, since
`keepUnused` already makes the same test for a suppression (section 6.4). If the maintainer declines
G1, `deadexport` keeps the form all the same, the 0.1 design's section 5, rule 3 needs one sentence
of its own for `deadexport`, and the floor holds two rules on dead code that treat a caller behind a
tag differently: an unexported function that only a file behind a tag calls is a finding of
`unused`, and an exported one is no finding of `deadexport`. If the maintainer wants the two to
agree while declining G1, `deadexport` must take the union, with the false findings of trial 3. The
design depends on G1 in no other way: `deadexport` has no suppressions in any adopter today, so G1's
question of a patch or a minor does not arise for it.

## 1. Purpose

An agent writes an exported function for a feature and forgets the call, or keeps one after a
change made it useless. The code compiles, the tests pass, and `lint` says nothing: golangci-lint
runs `unused` with every exported name counted as used (Read, golangci-lint v2.15.0,
`pkg/golinters/unused/unused.go:92`), so the ledger's row `unused` covers unexported names only.
In an internal package, by the test of section 4.1, only the repository's own modules can import
the function, apart from a module elsewhere whose path lies under the root module's or this one's
(section 4.6); in a `main` package no module can. So nothing else calls it. It misleads the next
reader, and it can hide a call that was meant to be made.

The check `deadexport` refuses a commit that holds such a function. It builds the module's program
in the way `golang.org/x/tools/cmd/deadcode` does, finds every function that its programs, its tests
and its exported API can reach, and names each exported function under `internal/` or in `main` that
none of them reaches. The finding names the function at its declaration, and the fix says what to
change.

The model is fallow's rule `unused-export` for JavaScript and TypeScript, by way of the spike, which
ranked it first of all fallow's analyses for gofloor (the spike's `judge.md`, rank 1). This design
keeps the spike's rule where its evidence holds and changes it in five places (section 2).

## 2. What this design rests on

The candidate as the spike left it (Run, spike: `a-deadcode.md`, "Closing", and `judge.md`, rank
1): run `deadcode -test` (x/tools v0.53.0); roots are the module's main packages and its tests;
report the exported functions and methods under an `internal/` folder or in a `main` package; drop
`testdata/` and generated files; leave unexported names to `unused`. Findings 0 / 0 / 7 / 0 on
rollproof, rollproof's module `proofs`, the canary and gofloor; read 7/7; under 5 s per module; the
floor passes the broken fixture today.

What the drafter's trials changed:

1. **Roots for a library.** The main session believed, and had not tried, that a function under
   `internal/` that only the public API reaches is reported. It is: in a fixture, deadcode reported
   nine functions of an internal package, seven of them reached through the module's exported API,
   by a plain call, a method, a generic function, an `io.Reader`, a concrete type the API returns
   and a callback (Run, trial 1). The roots of section 4.2 remove the seven and keep the two true
   ones. The pinned command cannot take those roots (Read, `cmd/deadcode/deadcode.go:163-166`),
   which decides D3.
2. **A nested module.** A module whose path lies under another's may import that module's internal
   packages; the Go command allows it, and deadcode run on the parent reports the function that only
   the nested module calls (Run, trial 2). The spike did not list this class.
3. **Tag sets.** The spike's judge wrote "keep a finding only when every tag set reports it"; G1
   corrects that to "every tag set that compiles its file". G1's form is the one that holds (Run,
   trial 3).
4. **What is judged.** Exported methods of unexported types are judged too (D6), and a test,
   benchmark, fuzz test or example function is never a finding, since deadcode reports an example
   with no output line (Run, trial 10).
5. **The name.** `deadexport`, by the maintainer's ruling of 2026-12-11 on the judge's
   recommendation; the earlier `uncalled` and the old `deadcode` are turned down (D1).

The 0.1 design's agreed points apply unchanged: the whole repository, no baseline file, no setting,
one plain-text output, and the outcomes pass, fail and named gap with no advisory tier (its section
2, points 6, 8, 11 and 16).

## 3. Background

**deadcode.** `golang.org/x/tools/cmd/deadcode` loads a Go program from source and runs Rapid Type
Analysis (RTA) from the program's main functions; with `-test` the test executables are programs too
(Read, `cmd/deadcode/doc.go:10-25`). It reports each function and method of the module that no root
reaches, and no type, constant, variable or field. It does not report functions in generated files,
nor marker methods with an empty body (Read, `doc.go:42-51`; `deadcode.go:352-361`). Its
documentation names two false classes: a method that is needed only to satisfy an interface whose
method is never called, and a function reached only through `//go:linkname` (Read,
`doc.go:35-40, 53-57`). Its analysis is valid for one system, architecture and tag set (Read,
`doc.go:59-63`). It exits 0 with findings, and 1 through `log.Fatalf` for "no main packages", for
"packages contain errors" and for a load error (Read, `deadcode.go:122-131, 159-162`). It calls
`telemetry.Start` at start (Read, `deadcode.go:67`).

**RTA.** A conversion of a value to an interface makes its type a runtime type, and every exported
method of a runtime type is reachable, "since they may be accessed via reflection" (Read,
`go/callgraph/rta/rta.go:58-60`; the code at `286-291, 436-449`). A method with type parameters of
its own, which go1.27 admits, is the exception: it has no method value in SSA, and RTA skips it,
since reflection cannot call it (Read, `rta.go:443-448`). A function whose value is taken is
reachable when a call of its signature is, and `reflect.Value.Call` reaches every such function
(Read, `rta.go:190-214`). So a method called through an interface, by `fmt`, by `encoding/json`, by
a template or by `reflect.Value.MethodByName` is never reported (Run, trial 8, for an interface and
`MethodByName`; `fmt`, `encoding/json` and `text/template`: Run, reader, deadcode v0.53.0). RTA's
roots must be entry points of a program built with `ssa.InstantiateGenerics` (Read,
`go/callgraph/rta/rta.go:304-310`). That a generic body cannot be one is an inference, and a panic
is its evidence: a generic body that converts a value of a type built from a type parameter to an
interface, as `fmt.Sprint(xs)` with `xs []X` does, makes `rta.Analyze` panic (Read,
`internal/typesinternal/element.go:137-139`; Run, the spike of 2026-12-13: a public
`func Show[X any](xs []X) string { return fmt.Sprint(xs) }` gives exit 2). Section 4.2, item 3
therefore roots generic code by an instance.

**The spike's numbers** (Run, spike). With `-test` and A's rule: 0 / 0 / 7 / 0, in 4447 / 2607 / 811
/ 680 ms (A, median of 3, with three other agents running); the spike's judge's run with cgo off
gave the same counts. Read sample 7/7 on the canary (A read each; the spike's judge searched for
each name and found it only at its declaration and in comments). Without `-test` (programs alone),
unexported names counted too: 49 findings on the canary and 39 on gofloor, read 10/7 and 10/0. The
spike's judge rejected the form because it refuses the shared test helper package: gofloor would
fail with 39, all kept on purpose (`judge.md`, the row "Code that only tests reach").

**The drafter's prototype.** A program on x/tools v0.53.0 that does deadcode's analysis with the
roots of section 4.2, and a driver built inside a copy of gofloor's snapshot that discovers
gofloor's tag sets, runs the program once per set in the analysis environment of the 0.1 design's
section 8, and keeps the findings by each of three forms (section 10; `trials.md`, "Tools made for
the trials"). On deadcode's roots the program printed exactly deadcode's nine findings (Run, trial
1). It is not the program that section 6.1 designs (section 15).

## 4. The rule

### 4.1 What is judged

A function or method is judged when all of these hold:

- its name is exported; a method is judged whatever its receiver type (D6);
- it is declared in a package of the module that is internal, by the test below, or whose name is
  `main`, and that section 4.2, item 4 does not make API;
- its file is not in a folder named `testdata` (gofloor searches no such folder, but a test can
  import such a package: A's 10 findings on gofloor were all in `internal/osv/testdata/semver`,
  Run, spike);
- its file is not generated, as Go's `ast.IsGenerated` marks it, which is the mark `lint` and
  deadcode use;
- it is not a function that `go test` runs by its name, in a test file: `Test`, `Benchmark`, `Fuzz`
  or `Example`, alone or followed by a character that is not a lower-case letter, and `TestMain`
  (Read, go1.27.4 `src/cmd/go/internal/load/test.go:614-623, 753-782`; examples are found by
  `go/doc`, `src/go/doc/example.go:67-80`: Read, the review of 2026-12-12). An example with no
  output line is never run, and deadcode reports it (Run, trial 10).

**The internal test.** An element `internal` of a package's import path counts when the path before
that element is the root module's path or the module's own path, or lies under one of them. A
package is internal when an element of its path counts. The test is exact: Go lets only the
packages at or under the path before `internal` import the package (Run, the fold-in: a module
`example.com/other` may not import `example.com/root/internal/x/shared`, and a module
`example.com/root/tools` may). Here those are the repository's modules, whose imports are counted
(section 4.2, item 4; D15), or modules outside the repository whose path lies under one of the two
paths (the limit of section 4.6). An element `internal` in the module's own path, above the module,
counts only in that way: when the path before it is the root module's path or lies under it. In a
root module it never counts. Where it does not count, other modules import the package freely, so
it is API: `corp.example/payments` imports `corp.example/internal/billing/client` and calls a
method of it that the module `corp.example/internal/billing` does not call (Run, the review of
2026-12-12). A nested module in the root's `internal/` folder, whose path is the root's followed by
`/internal/`, stays judged, like an internal package. On such a module, whose package `shared` the
root module's program imports, the prototype reports exactly the function that nothing calls once
`shared` is API by section 4.2, item 4, and `shared`'s function too without it (Run, the fold-in;
the prototype counts every element `internal`, which on this module gives what the test gives).
Where this document says that a package of the module is under `internal/` or outside it, it means
this test; section 2's account of the spike's rule aside.

An exported helper in a test file is judged: one that no test calls is dead test code. Function
literals are not judged on their own; deadcode reports declarations only (Read,
`deadcode.go: 193-199`), and a literal of a dead function dies with it. Unexported names stay with
`unused`, which reports the same ones: on the canary deadcode's 4 unexported findings were exactly
`unused`'s 4 (Run, spike). A dead unexported helper of a dead exported function is reported by
`unused` once the exported one is deleted.

### 4.2 What counts as a caller

The analysis starts from these roots, and a judged function that none of them reaches is a finding:

1. **Every program:** each `main` package's `init` and `main`.
2. **Every test binary:** with deadcode's `-test`, the test main that `go test` generates, and so
   `TestMain`, each test, benchmark and fuzz test, and each example with an `// Output:` or
   `// Unordered output:` line (Run, trial 10, for `// Output:`; `TestMain` and
   `// Unordered output:`: Run, the review of 2026-12-12). A test behind a discovered tag calls in
   the tag set that compiles it (section 4.3): such tests are compiled and linted, and not run (0.1
   design, section 5, rule 4), and a call does not need to run to be a call.
3. **The exported API:** for each package of the module, test packages and test variants left out,
   that is neither `main` nor internal by the test of section 4.1, its `init`, each exported
   function, and each exported method of its exported types; then each exported method of each named
   type of the module whose values that API hands to a caller in another module. A type's methods
   are those of its method set and of its pointer's, so a method promoted from an embedded type is
   one of them. A method with type parameters of its own is one of them too (Run, the review of
   2026-12-12: without it, a function that only such a method calls, and such a method that only
   another module calls, are both reported). Every exported type name of such a package, an alias
   included, counts as handed out, with what it holds: a caller can declare a
   value of it and give the API its address, or a channel, a slice or a map of it, to fill. The
   paths by which a value is handed out are a closed list: a result of an exported function or
   method; an exported variable; an exported constant of a module type; an exported field of a
   value handed out, a promoted one included; a type argument of a generic type, of this module or
   of another, wherever that type stands, as in `iter.Seq[T]`, `*atomic.Pointer[T]` or the module's
   own `Handle[T]`; and a parameter of a function or interface method that the caller supplies,
   such as a callback. Where the walk cannot tell whether a type is handed out, it counts as handed
   out. The first prototype lacked the constant and the type argument, and reported three methods
   that another module's code calls, through `lib.Default.String()`, `for it := range lib.All()`
   and `p.Load().Value()` (Run, judge, T1, T2); with both paths added the four modules still give
   0 / 0 / 7 / 0 (Run, judge, T4). A later review found two more: an exported type whose value the
   caller supplies for the API to fill, which the prototype already walked and the text did not
   state, and a type argument of the module's own generic type read by a generic function (Run, the
   review of 2026-12-12). The judge had read the rest of the prototype's walk and found only the
   first two missing; neither read is a proof that the list is now closed (section 15). A type of
   the module that the API only accepts as a parameter is not handed out, unless it is an exported
   type name of such a package or such a type holds it. Another module can still make a zero value
   of it, by type inference from the API's own signature or by reflection, and call its methods;
   the rule counts neither as a caller (section 4.6; Run, trials 1 and 5; Run, reader).

   **Generic code is rooted by its general instance,** never by its generic body, which RTA cannot
   take (section 3). A generic function, each method of a generic type, and a method with type
   parameters of its own are each built once, with type arguments that stand for whatever a caller
   in another module could give. For a type parameter whose constraint has methods only, the
   argument is a named type whose underlying type is an interface of those methods, so a call of one
   of them is a call through an interface, as in a function that takes that interface. For one whose
   constraint has a type set, the argument comes from the first term of the set that satisfies the
   constraint. An exact term — or a tilde term whose type already satisfies the constraint's
   methods, as `~*S` where `*S` has `M()` — is the argument itself, so that type's own methods run.
   Any other term with a tilde, when the constraint has methods too, gives a new named type of the
   term's underlying type, with those methods and no bodies, so a call of one of them reaches
   nothing. A type argument
   that another module gives is its own type, or a type of this module that it can name or receive,
   which this item counts as handed out and whose exported methods it roots. So the general instance
   reaches what such an instance reaches through exported methods. It does not reach an unexported
   method of the type argument, which only an interface with an unexported method can call: a
   constraint's, or one that the body asserts or converts a value to, as
   `any(x).(interface{ foo() })` does (Run, the review of 2026-12-14, `q01`: another module's
   `pub.F(pub.T{})` calls `T.foo`, and `Helper`, which only `T.foo` calls, was reported). The rule
   below roots such methods. A generic type that the API hands out with type arguments that hold no
   type parameter, as `*k.List[int]`, is rooted by that instance (Run, the spike of 2026-12-13: on
   51 probes the general instance gave no false finding apart from `n04b`, which holds no generic
   code and which the rule below closes, and lost no true one; rooting the instances the module
   builds, or walking the generic body, each lost 3 true findings).

   **An interface's unexported method is rooted by package and name.** The interfaces with an
   unexported method come from three sources: an interface that the API hands out or accepts, as the
   walk of this item finds it in either direction; the constraint of a type parameter of generic
   code that this item roots (including constraints of generic types reached transitively while
   rooting sealed methods); and an interface that a package of the module asserts or converts a
   value to, explicitly or not, or invokes an unexported method on, in any of its functions, dead
   ones and those of test files included, descending into instantiated generic helpers (such as
   `errors.AsType`), closures, synthetic wrappers (such as bound method values and method
   expressions after `errors.As`) and the built general instances. Each unexported method of such
   an interface is rooted on each named type of the method's package, or its pointer, that has a
   method of that package and name. No test says whether the type satisfies the interface. Only an
   instantiation that another module chooses can tell that for a generic type, as `W[int]` for
   `func (W[X]) m(X)` and `interface{ m(int) }`, and a type of another package can satisfy it by
   embedding a type of the method's package. Another module can pass a value of such a type where
   the interface stands, and the method is then called with no conversion in this module that RTA
   sees (Run, the spike of 2026-12-13, `n04b`: another module's `pub.G(pub.T{})` compiles and calls
   the method). Before this rule and its fix round 2, the reviews' probes `q01`, `q02`, `q03c`,
   `q04`, `q04b`, `r01` to `r04`, `r22`, `r23` and `r28` to `r30` each gave a false finding (Run,
   the review of 2026-12-14; Run, the review of 2026-12-15); with it, each gives only its true
   findings (Run, the implementation of 2026-12-14; Run, the implementation of 2026-12-15). The rule
   only adds roots; its cost is a method that merely shares the name (section 4.6).
4. **Internal packages that another module imports:** an internal package of this module, by the
   test of section 4.1, that a Go file of another module of the repository imports is treated as
   API, by item 3. The repository is the modules gofloor checks (0.1 design, section 5, rule 7).
   Every Go file that gofloor searches counts, test files and files behind any tag included, since a
   root too many only removes findings.
5. **What the Go code does not show:** each function that a `//go:linkname` directive in a Go file
   of the module names, as its local name when it has a body or as its target; and each function
   that an assembly file of a module package names, as `·Name(SB)`, or `path·Name(SB)` with `∕`
   (U+2215) for each `/` of the path (Run, trial 8). Both are exact evidence of a use. The wrong fix
   for either fails the floor, but for the assembly case and the pull-only form of `//go:linkname`
   it fails with exit code 2 and the instruction not to change code (Run, trial 9 for the assembly
   case; the pull-only form run by the reader with today's floor: `build error`, exit 2). A
   directive or an assembly reference that names generic code roots nothing: a generic function, a
   method of a generic type or one promoted into it, or a method with type parameters of its own.
   Such code has no symbol of its own, so a reference that a built program uses does not link (Run,
   the spike of 2026-12-13: `relocation target … not defined` for a called pull of a generic
   function, for an assembly call of one, and for a called pull of a method promoted into a generic
   type; an instantiation is refused when compiled, Run, the review of 2026-12-13). A reference that
   is never used is no evidence of a call, so the function it names stays judged.

With item 3, tests are never needed to keep an internal function alive that the API reaches. Tests
only remove findings: a feature that only its own tests call is not reported (A found such functions
on the canary with programs as the only roots, Run, spike). Only a module with no program and no API
needs its tests for its functions to count as called, and no other code that gofloor checks can run
such a module's code (section 4.6). So the rule is no coverage threshold, which the 0.1 design puts
out of scope (its section 2, point 9).

Item 3 had two forms; the maintainer chose the narrow one (D4):

- **The narrow form, above, chosen.** It roots the methods of the types whose values the API hands
  out. On the canary it keeps all 7 true findings (Run, trial 4; with the closed list, Run, judge,
  T4; with the list as amended on 2026-12-12, Run, the review of 2026-12-12). In the library
  fixture it keeps `Dead` and `Impl2.Method` and removes the seven that the API reaches (Run, trial
  1). Its cost: it reports a method of a type that the API only accepts as a parameter, although
  another module can reach that method through a zero value: with
  `func zero[T any](func(T)) (t T)`, the call `zero(lib.Take).Method()` compiles and runs in another
  module (Run, reader), and reflection can do the same. `Impl2.Method` is such a method, and so are
  the canary's two methods that the wide form loses. No code that does this was seen.
- **The wide form.** It roots the exported methods of every module type that the API names,
  parameters included, so it reports no such method. Its cost: on the canary it reports 5 of the
  7; the two it drops are those two methods (Run, trial 5; Run, judge, T4, with the judge's own
  implementation of the form, the same 5), which nothing calls and which the read sample counted as
  true.

On the canary the two forms differ only on these two methods. The narrow form reports them, and
the wide form does not. The narrow form reports them because nothing calls them, and a call would
need code that makes a value which the API never hands out; the maintainer chose it (D4).

### 4.3 Tag sets

The analysis runs once for each tag set of the module's plan (0.1 design, section 5, rule 3), with
that set's tags. A finding is kept when every tag set that compiles its file reports it. The sets
that compile a file are `TagPlan.Compiles` (Read, `internal/repo/tags.go:29-34`), the same that
`keepUnused` reads for a suppression that matches nothing (Read, `internal/checks/lint.go:231-249`).

On a fixture with the sets none and `e2e` (Run, trial 3), set none reported a function called only
from a file behind `e2e`, one called only from a test behind `e2e`, and one called by nothing; set
`e2e` reported a function called only from a file behind `!e2e`, the one called by nothing, and one
in a file behind `e2e` called by nothing. Kept:

| Form | Kept | Of them true |
|---|---|---|
| Every set that compiles the file (G1) | 2 | 2 |
| Any set (the union, as `lint` today) | 5 | 2 |
| Every set (the spike's judge's words) | 1 | 1; the dead function in the tagged file is lost |

On the four modules the three forms agree: 0 / 0 / 7 / 0, since no finding stands in a file that
only some sets compile (Run, trial 4). The cost is one load of the whole program per set: rollproof
has four sets (none; cluster; e2e; mirror), its module `proofs` two, gofloor three, the canary one.

A limit of the tag plan, not of the form (D5): a function in a file behind one tag whose only caller
is in a file behind another tag is kept as a finding, although a build with both tags calls it. In
the judge's fixture `F` stands in a file behind `e2e`, with a plain form behind `!e2e`, and its only
caller in a file behind `cluster`; the sets are none, `cluster` and `e2e`; this form keeps 1, `F` in
the `e2e` file; the union keeps 2; every set keeps 0 (Run, judge, T8). gofloor builds two tags
together only when one constraint asks for both (0.1 design, section 5, rule 3), so no set sees the
call. The Fix line names the case (D8). G1's draft lists this case as not known
(`rollproof-handback/draft.md:510`); T8 settles it for this rule and decides nothing for G1.

The form does not depend on G1's fate; the paragraph under the decisions says what changes if G1 is
declined.

### 4.4 The target

The analysis is for linux/amd64 with cgo off, on every host, as `build`, `lint` and
`vulnerabilities` are (0.1 design, section 5, rule 5; Read, `internal/tools/pinned.go:73`). So every
host gets the same findings, and the check has no named gap.

The cost: a function that only a file outside the floor's build calls is a finding. Such a file is
one for another system or architecture, one that imports `"C"`, or one behind a tag that gofloor
does not discover (`ignore`, `tools`). `unused` has the same false finding today (Run, trial 18; the
main session ran it first). What is new is the cost of the wrong fix: deleting the function passes
the whole floor on Linux, since `build` compiles for linux/amd64 only. On A's fixture, with the
function deleted, today's floor gives `Result: PASS`, and the program no longer builds for Windows
(Run, trial 9). For a caller in a file that imports `"C"`, `test` catches the deletion where its run
has cgo on, as on a Linux host with a C compiler, and passes it where there is none (Run, trial 9).
For a generator behind `//go:build ignore`, `go build`, `go vet` and the link, with cgo on and off,
pass with the function deleted (Run, trial 9); the floor was not run on it (section 15).

The remedy is a suppression with its reason, and the Fix line says when (D8). A run for each target
with the findings intersected is turned down (section 12). On the four modules no finding is of this
kind (Run, trial 4), although rollproof's root module has 41 files behind `//go:build linux` at
`1f30fae`, 16 of them tests (Run, reader; the 0.1 design's section 13.1 counted 24 at `75570bb`).

### 4.5 Callers the analysis cannot see

The classes that deadcode's documentation names, and the others the brief asked for, each on one
fixture (Run, trials 8 and 9):

| Class | What the analysis reports | The wrong fix, deleting it | How the rule treats it |
|---|---|---|---|
| A method needed only for an interface, the type converted to it in live code | nothing: the type is a runtime type | - | no finding |
| The same, converted only in a dead function | the method, and `unused` reports the dead function | `build` fails at a position: a finding | a finding; it is dead with the function that converts it |
| The same, needed only by `var _ I = T{}` | the method | `build` fails at a position: a finding | a finding: nothing calls the method; delete it with the assertion, or suppress with the reason the type must satisfy the interface |
| A function reached only through `//go:linkname`, in the push form and the pull-only form | the function | `build` fails at the directive (push form), or the link fails with no position, which `build` reads as could not run, exit code 2 (pull-only form; Run, reader) | a root (section 4.2, item 5): no finding |
| A function called only from assembly | the function | the link fails with no position: `build error`, exit code 2 (today's floor, trial 9) | a root: no finding |
| A method called through `reflect.Value.MethodByName`, a function through `reflect.Value.Call` | nothing | - | no finding |
| A function declared in a generated file | nothing (deadcode skips it) | - | not judged (section 4.1) |
| A function called only by a generator behind `//go:build ignore` | the function | passes `go build`, `go vet` and the link | a finding; the Fix line names the case (section 4.4) |
| A Go function called only from a file that imports `"C"`, for example by an `//export` function there | the function; the file itself is not in the build, so its `//export` function is not judged | `test` fails where its run has cgo on, passes where it has none | a finding; the Fix line names the case |
| A method of a type used only through an interface | nothing | - | no finding |
| An exported method of a type converted to an interface, which nothing calls | nothing | - | no finding: a miss (section 4.6) |
| The same, a method with type parameters of its own (go1.27; Run, the review of 2026-12-12) | the method: RTA skips it (section 3) | - | a finding, and a true one: neither an interface nor reflection can call it (section 4.6) |
| A function called only by an example with no output line | the function, and the example | - | the function is a finding; the example is not judged |

### 4.6 Limits

- **Reachable is not run.** RTA reaches more than a run does: a function that a program could call
  passes, whether or not it ever is. A function value is reachable when a call of its signature is
  (Read, `rta.go`).
- **A function whose value the API hands out is reported in a program that holds no `reflect`.**
  RTA reaches a function whose value is taken only through a call of its signature or through
  `reflect.Value.Call` (section 3). A module with no test, none of whose packages imports
  `reflect` directly or through a dependency, has neither for a function that an exported
  variable, a result or a field hands out as a value, and the function is a finding although
  another module calls it (Run, the review of 2026-12-12). One test in the module removes it.
- **An exported method of a type that live code converts to an interface is never reported,** since
  reflection could call it (Read, `rta.go:436-449`; Run, trial 8). Methods of types that reach
  `fmt` or `encoding/json` are often in this case. A method with type parameters of its own is the
  exception: neither an interface nor reflection can call it, so it is reported when nothing calls
  it, which is a true finding (Run, the review of 2026-12-12).
- **Generic code is judged as its general instance reaches it** (section 4.2, item 3). For a
  constraint of methods only, a call of one of its methods in a generic body counts as a call
  through an interface, so it reaches that method of every type that live code converts to an
  interface and that satisfies the constraint, whatever the caller passes; for a constraint with a
  tilde term and methods that the term's own type does not satisfy, the call reaches nothing, and
  the method is rooted only as section 4.2, item 3 roots it. A constraint's unexported method is rooted by package and name, as the next
  bullet says. A function that only reflection over the parts of a type argument would reach,
  through a field that is not exported or the parameters of the argument's methods, is reported, as
  for any type under section 4.2, item 3.
- **A method that only shares the name of a sealed interface's unexported method keeps what it calls
  alive.** Section 4.2, item 3 roots such a method by package and name, on each type of the method's
  package that has a method of that name, whether or not the type can satisfy the interface. In
  `Max[X interface{ less(X) bool }]`, a `U.less(int)` that nothing calls is rooted beside the
  `T.less(T)` that another module reaches, so a function that only `U.less` calls is not reported
  (Run, the review of 2026-12-14, `q06`). The interfaces that a package asserts or converts a value
  to are read in each of its functions, dead ones included, as the maintainer's ruling words them,
  so a dead conversion roots the method too. On x/tools v0.53.0 with its tests deleted, the program
  gives 495 findings against 497. The two lost, `WireError.Error` and `WireError.Is` in
  `internal/jsonrpc2_v2`, are true findings: that package is dead, it converts its messages to
  `Message`, whose `marshal` is unexported, and the method so rooted reaches them (Run, the
  implementation of 2026-12-14; unchanged at 495 after fix round 2: Run, the implementation of
  2026-12-15). The maintainer accepted the cost of `q06` on 2026-12-14, and the
  reading of dead code was kept within it the same day.
- **Generic code that has no general instance stops the check.** The program derives each type
  argument from its constraint, one type parameter at a time, taking for a type set the first term
  that satisfies it, or the first term where the constraint names a type parameter (section 4.2,
  item 3). Where the arguments it derives do not satisfy a constraint, or would make a type that Go
  does not allow, the run exits 1 with `no general instance of`, the code's name and the cause, and
  the check reads `could not run`, which no suppression clears. Another module can instantiate some
  such code: a constraint that intersects a term naming an earlier type parameter with a fixed term
  that the earlier parameter's chosen term does not fit, as
  `F[T ~int | ~string, U interface{ ~[]T; ~[]string }]`, which another module can call as
  `F[string, []string]`, or the same with maps (`s18`, `s20`); the same constraint on a generic type
  whose methods the API roots, or on a generic type in the package of a sealed interface's
  unexported method when it has a method (not merely a field) of that name; a union whose first
  term cannot take the constraint's methods or `comparable` (`r15`: `interface{ ~*int | ~int; M() }`,
  `r25`: `interface{ comparable; ~[]int | ~int; M() }`); an exact named type whose pointer takes a
  method (`r24`: `F[A interface{ Level }, B interface{ *A; M() }]`); and a type set whose unexported
  methods come from two packages (`r17`: `interface{ ~struct{ b.Base }; m(); b.J }`), since one
  placeholder belongs to one package (Run, the review of 2026-12-14; Run, the review of 2026-12-15).
  Uninstantiable constraints stop in the same way, such as an empty type set
  (`s16`: `interface{ int; String() string }`) or a tilde pointer whose pointer type has no methods
  (`s45`: `interface{ ~*int; M() }`, whose placeholder would be a named pointer type with methods;
  where the pointer type already has the methods, as `~*S; M()`, `r14` uses `*S` directly and passes:
  Run, the implementation of 2026-12-15). A panic of x/tools during rooting or in `rta.Analyze` ends
  the run in the same way, with exit 1 and its cause. None of these fail-closed shapes was found in
  the canary, rollproof, the standard library's `slices` and `maps`, or x/tools v0.53.0 (Run, the
  spike of 2026-12-13; Run, the review of 2026-12-14; Run, the implementation of 2026-12-15).
- **A package outside `internal/` that is not `main` is API by its path.** Its exported functions
  are never judged, and a function that only they reach is never reported, even in an application
  where nothing outside imports that package. A's one true finding of this kind on the canary is
  lost (Run, spike). That is the price of a rule with no setting for entry points.
- **A method of a type that the API only accepts is reported, although another module can reach
  it** through a zero value that type inference or reflection makes from the API's signature
  (`zero(lib.Take).Method()` with `func zero[T any](func(T)) (t T)` compiles and runs; Run,
  reader). The canary's two methods that trial 5 turns on are of this kind; no code that does this
  was seen (D4). Since D4's amendment of 2026-12-12, a type that an exported type of an API package
  holds, as an exported field of a struct that the API only accepts, is handed out, so its methods
  are not of this kind (section 4.2, item 3).
- **Types, constants, variables and fields are not judged** (section 11).
- **Each module is analysed alone,** with the imports of the repository's other modules counted
  (section 4.2, item 4). A module whose path lies under this module's, or under the root module's,
  can import internal packages of this module (section 4.1), and is not seen when it is outside the
  repository or in a folder that gofloor does not search (0.1 design, section 5, rule 7).
- **Files outside the floor's build are not analysed** (section 4.4).
- **One finding can hide the next:** a dead unexported helper of a dead exported function shows in
  `unused` after the exported one is deleted.
- **`crap` and `deadexport` on one function.** A dead exported function under `internal/` with 5
  branches or more is a finding of both. `crap`'s fix, a test, clears both, since a test is a
  caller, and the dead function stays (Run, judge, T9). D2 puts `deadexport` first, and that order
  is the only help: `crap` judges such a function as any other, with no hand-off between the two
  checks (D12).
- **Ways past the rule that show in a diff:** a call from a test (a test that calls a function only
  to keep it counts as a caller), a call from a `main` that no one runs, an exported function moved
  to a package outside `internal/`, and a suppression. Each needs a line that review can see, and
  the suppression a written reason.

## 5. What the adopter sees and touches

### 5.1 The summary line

`deadexport` is the line after `lint` (D2):

```
lint              ok      4.8 s
deadexport        FAIL    0.8 s   1 finding; 2 functions judged
vulnerabilities   ok      5.9 s
```

The example is made up. The note gives the findings when there are some, then the functions judged
over all tag sets, then, when it is not zero, `<n> internal packages another module imports` (the
packages section 4.2, item 4 makes API). When no tag set has a root (section 5.5), the note ends
`; no program, test or API that this floor builds calls into this module`, followed, when the module
has files not compiled for the target, by their count, as `(1 file not compiled for linux/amd64)`,
the count that the `build` line prints (Run, judge, T7). gofloor counts the functions judged from
their positions, so that a function that several sets compile counts once. With several modules each
module has its own line, as for every check. The line's time is the sum of the runs, one per tag
set.

### 5.2 A finding

The broken fixture of section 7.2 gives:

```
deadexport
  deadexport (1): an exported function or method that only this module can call is reached by none of its programs, tests or exported API
    Why: dead code misleads the reader and can hide a call that was forgotten.
    Fix: delete it, or call it where it was meant to be called; if only a build this floor does not make calls it, such as a file for another system or architecture, one that imports "C", one behind //go:build ignore or tools, or one behind a second build tag, suppress with //nolint:deadexport // <reason>
    internal/greet/greet.go:11:6  Farewell is dead: no program, test or exported API of this module reaches it
```

The finding stands at the function's name, as deadcode gives it (Run, trial 13). A method prints as
`Type.Method`, without a `*`, as deadcode prints it; the receiver type helps, since two types of one
package may have methods of one name. The reason is the `unused` row's, word for word, because the
defect is the same. The fix follows the `unused` row's, with `it` for `the declaration` and one
clause added for the one case where deleting passes the floor and breaks a build that the floor
does not make (section 4.4, D8; Read, `docs/ledger.md:58`, the review of 2026-12-12). The
clause names the class, a build the floor does not make, and gives the kinds of file as examples,
since the class holds one more member than the kinds the target leaves out: a caller behind a second
build tag (section 4.3). The defect class and the message speak of reaching, not of calling: where
the only call of a function is from dead code, the author sees a call in the source, and "called by
nothing" would contradict it (Run, judge, T6).

The reason and the fix come from the ledger row (section 7.1); the position and the message from the
check. The message is the same for a function of a `main` package, where "exported API" is never
the caller.

### 5.3 The suppression

The one form of the 0.1 design's section 7, rule 6, with the name `deadexport`, at the end of the
line the finding stands on:

```go
func Farewell(name string) string { //nolint:deadexport // printed by the exit hook of the next release
```

- gofloor's scan of suppressions accepts the name `deadexport` while the ledger holds the row, as it
  accepts `crap` (Read, `internal/suppress/judge.go:58-60`), and refuses it as it does today when
  the row is off. Today's floor reports `//nolint:deadexport` as a name that "is not a lint rule of
  this floor", and lists it in the count (Run, trial 23). Every other rule of the one form applies
  unchanged.
- golangci-lint v2.15.0 reports no issue for the name. When the file has another issue, it
  logs `Found unknown linters in //nolint directives: deadexport` as a warning on standard
  error (Run, trial 23, with one errcheck issue; Run, reader, for `deadcode` and `uncalled`; the
  crap design's trial 11 for `crap`), and when the file has no other issue it logs nothing
  (Run, trial 12, for `uncalled` and `deadcode`). `lint` does not read the warning.
- A suppression silences the finding at its line in every tag set.
- The check `deadexport` reports a suppression of `deadexport` that silences nothing, as a finding
  of the row `nolintlint` printed under the check `deadexport`, with golangci-lint's form of
  message, `` directive `<the comment>` is unused for linter "deadexport" ``, as `crap` does (the
  crap design, section 5.3). It silences nothing when no kept finding stands at its line: at a
  function that is called, at a line with no judged function, in a file that no tag set compiles, or
  at a function that some set that compiles its file does not report (section 4.3). Unlike `crap`'s,
  the answer does not depend on the host, so every unused suppression is reported. A suppression in
  a file that a set which could not run compiles is not judged on that run.
- It is not reported in a generated file, where no suppression is judged today, nor with the row
  `nolintlint` switched off; and not when `deadexport` is `not run` or an `error`.
- The count under "Suppressions in this repo" lists `deadexport` by name with no change (Run, trial
  23).

There is no exemption object in `floor.json`: no adopter needs one (section 8), and the 0.1 design
adds a setting only when a real adopter needs it (its section 2, point 8).

### 5.4 When it runs

- `deadexport` runs after `lint` and lists `build` as the check that stops it: it loads every
  package with its syntax and types, which a module that does not compile cannot give. When `build`
  failed, `deadexport` is `not run: the build failed`; when `build` was `not run`, `deadexport` is
  `not run` with its note, by the runner's rule of the crap design's section 5.5.
- It needs packages and dependencies, as `lint` does: in a module with no packages it is
  `not run: no packages`, and in a module whose dependencies could not be fetched it is `error`.
- A failed `compromised` does not stop it. It loads and reads the dependencies' code and runs none
  of it, as `build` and `lint` do (0.1 design, section 5, rule 12).
- `go tool floor check deadexport` runs `build` before it.
- The scheduled scan, `check vulnerabilities compromised`, does not run it: its answer does not
  change while the code and the toolchain do not. Two runs of the prototype on each module gave the
  same findings (Run, trial 4).
- `fix` repairs nothing for it. A fixer that deletes code is out (section 11).

### 5.5 Outcomes

The first row that applies decides:

| Case | `deadexport` is |
|---|---|
| `build` failed or was not run | `not run` |
| The module's dependencies could not be fetched; the program could not be had; the suppressions could not be read; a finding names a file outside the module; or a run could not run, exited with a code other than 0, or printed what gofloor cannot read, and no kept finding is left that no suppression silences | `error` |
| A finding that no suppression silences, or a suppression reported as unused | `FAIL` |
| Otherwise | `ok` |

A finding is kept only when every set that compiles its file ran and reported it, as `keepUnused`
keeps a suppression today. A run of one tag set that could not run, beside a kept finding that no
suppression silences, is shown beside the findings and the check fails, as for `lint` (0.1 design,
section 5, rule 10); with no kept finding that no suppression silences, the check is `error`, even
when a suppression silences a kept finding. The check has no gap (section 4.4). An `error` is exit
code 2.

A package that no program, no test and no API of its module reaches, in a module that has some of
them, has each of its judged functions reported: that is the rule, since nothing calls them, and an
internal package written before its first caller is the common case (Run, trial 1: `Dead`).

A module that nothing can call into is one in which no tag set has a root of section 4.2. It has two
causes. Either the module has no program, no test, no package outside `internal/`, no internal
package that another module imports, and no function that a `//go:linkname` directive or an assembly
file names, other than generic code (section 4.2, item 5); or its only program is in a file that the
floor does not build, such as a program for another system, a `main` that imports `"C"`, or a script
behind `ignore`. In the judge's fixture the
module's only program is `cmd/tool/main_windows.go`, which calls `svc.Start` and `svc.Stop`; the
prototype finds no root, and today's `build` reads `ok` with `1 file not compiled for linux/amd64`
(Run, judge, T7). Every judged function is then a finding, and the check is `FAIL` with the note of
section 5.1 (D7). In the second cause each finding is D8's case: the caller is in a build that the
floor does not make. No code that gofloor checks can call such a module's code: only a module that
gofloor does not see, whose path is below this one's or the root's, can import its internal
packages (section 4.6). So, in the first cause, the findings are true unless such a module exists,
and the fix is the one the row gives. The alternative, `not run`, would pass in silence a module
that no code reaches. In the prototype such a module has no root at all (Run, the fixture `nomain`
of trial 1); the `FAIL` with each function is not built (section 15).

### 5.6 Profiles

`standard` and `strict` are the same for `deadexport`. The rule set is fixed, and the profiles' two
dials are the vulnerabilities' (0.1 design, section 6.1).

## 6. Inside the tool

### 6.1 The analysis program

Decision D3 is between five forms; section 14 weighs them. The maintainer accepted C2 (D3). It was
C1 in the first draft; the reader showed that C1 cannot be released in one step (I5, section 12),
and C2 has no such step.

- **gofloor's own program, on golang.org/x/tools v0.53.0.** One `package main` with its own module
  file, which requires `golang.org/x/tools` v0.53.0 and, through it, `golang.org/x/mod` and
  `golang.org/x/sync`, and whose `go` line names the older supported release, `go 1.26.0`, which is
  x/tools v0.53.0's own (Read, its `go.mod`). It holds the whole rule: the loading of one tag set,
  the roots of section 4.2, RTA, and the filter of section 4.1. It writes nothing, has no telemetry
  and asks no server of its own; the Go command it starts through `go/packages` should need no
  download, since the dependencies are fetched before the first check (0.1 design, section 8,
  mechanic 2), as for golangci-lint, which loads the same way (not tried for the program; section
  15).
- **Its source is data of gofloor's module.** It lives in a folder under `testdata` of a gofloor
  package, with its module files named `go.mod.txt` and `go.sum.txt`, and gofloor embeds the
  folder. The Go command compiles no file under `testdata`, so gofloor's own module stays on the
  standard library (0.1 design, section 4.1): `go build` and `go vet` of the parent module pass
  although the program imports x/tools (Run, trial 20). The names matter twice. A folder that holds
  a file named `go.mod` cannot be embedded (Run, trials 15 and 20), and a module zip leaves such a
  folder out, so an adopter would never receive it; with the renamed files the folder is in the zip
  (Run, trial 21).
- **Built where the other tools are built.** On first need, gofloor writes the folder into a folder
  of its own in gofloor's cache folder, with `go.mod` and `go.sum` under their own names, and runs
  `go build` there, with `-mod=readonly`, under the newer of the module's toolchain and the
  program's `go` line, with the environment of a tool's build and the rename into place of the 0.1
  design's section 8, mechanics 1 and 2. The folder's name holds a hash of the embedded files, the
  build toolchain and the host's system and architecture, so that a changed program is built
  again. The cache folder's rules apply: a folder or a file there that is not gofloor's own is
  refused (Read, `internal/tools/pinned.go:110-116, 194-216`). The Go command fetches x/tools
  through the machine's settings, as it fetches golangci-lint's modules (0.1 design, section 12,
  use 1). The prototype, copied into a folder with its module files renamed back, built so with
  go1.26.0, `-mod=readonly` and no proxy (Run, trial 22). The write and the build from gofloor's
  own code are not built (section 15).
- **Run as the other tools are**, with what a tool's run gets, the target's `GOOS=linux`,
  `GOARCH=amd64`, `GOAMD64=v1` and `CGO_ENABLED=0` among them (Read, `internal/tools/pinned.go:73`).
  The prototype was built here with go1.26.0 (trials 16, 17 and 22) and with go1.27.4 (`trials.md`,
  "Tools made for the trials"); a cold build took 2.4 s of wall time and 14.5 s of CPU time, the
  standard library included, where golangci-lint's took 105 CPU-seconds (Run, trial 17; 0.1 design,
  section 3).
- **Versioned with gofloor.** The embedded files, and through their `go.sum` the x/tools they build
  with, are fixed by the gofloor version an adopter pins (0.1 design, section 11, point 1). The
  shipped `go.sum` holds the hashes of x/tools, x/mod and x/sync, and gofloor's own hash is in the
  adopter's `go.sum`, so a changed hash stops the build: with one character of x/tools's hash
  changed, `go build -mod=readonly` printed `checksum mismatch` and `SECURITY ERROR` and exited 1
  (Run, judge, T10). Under A and C1 the build does not read the `go.sum` that the program's
  module ships: `go install <module>@<version>` of a module whose `go.sum` held a wrong hash of
  x/mod built with `GOSUMDB=off`, where a build of the same files with `-mod=readonly` stopped
  (Run, reader), so the checksum database is its one check (that part Go's documented behaviour,
  not run). There is no tag of the program's own. gofloor's own job `floor`, which runs the working
  tree's ledger through the `tool` line of gofloor's own `go.mod` (0.1 design, section 9.4), builds
  the program from the working tree, as each adopter builds it from its pinned version, and one pull
  request changes the program, the check and their proofs together. The row names `gofloor` as its
  tool, as the rows `compromised` and `crap` do; the table of tools does not list the program, and
  `docs/ledger.md` names the x/tools version it builds with. The ledger records the x/tools
  version and the program's `go` line as read from `go.mod.txt`, a test holds the two equal to
  that file, and the evidence pack counts the program's upkeep beside each pinned tool's.
- **Held under the floor, by a test (D11).** gofloor's own floor does not search `testdata` (0.1
  design, section 5, rule 7), so without more no check of the floor would reach the program: not
  `tidy` for its module files, not the lint rows, `crap` or `deadexport` for its code, and not
  `compromised` or `vulnerabilities` for x/tools, x/mod and x/sync. The judge made it a condition of
  C2 that the program pass the floor by a test. The way the maintainer chose, D11 (b): the program
  lives as a real nested module of gofloor's repository, which gofloor's own floor checks as every
  module, daily scan included; the copy under `testdata` is written from it by a test's `-update`
  and held equal to it by the same test, as `docs/ledger.md` is held to the ledger (0.1 design,
  section 9.2). A module zip leaves the nested module's folder out and keeps the copy (Run, trial
  21), so the adopter receives the copy alone. The way turned down, D11 (a), had a test write the
  copy out and run `check` on it. A test of gofloor's suite also builds the copy, runs `go vet` and
  runs the program's own tests. Neither way was tried (section 15).
- **Its upkeep:** x/tools tags new versions often (not counted; section 15). A new x/tools is a
  change of the program's module files, made by hand, since Dependabot reads no `go.mod.txt` and
  gofloor's `.github/dependabot.yml`, held equal to the text `init` writes, names the folder `/`
  only, also under D11 (b); the same holds for golangci-lint's pin today. For a new Go release,
  gofloor must wait for an x/tools release whose `go/types` and `go/ssa` read the new language, as
  it waits for golangci-lint today: a Go release is supported only when every pinned tool passes the
  proofs with it, and the program is held to the same (0.1 design, section 2, the ruling on point
  12).


### 6.2 The program's interface

One run judges one tag set of one module:

```
deadexport -tags=<the set, comma-separated> -root=<the root module's path> [-api=<import path>]... ./...
```

`-root` gives the path of the root module (0.1 design, section 4.2), which the internal test of
section 4.1 needs: the program reads the module's own path from the load and cannot know the
root's, and for an element `internal` in the module's own path the root's path decides. `-api`
names an internal package that another module imports (section 4.2, item 4), once for each. The run
is made in the module's folder. On standard output it prints one JSON document:

```json
{"judged": [{"file": "/abs/internal/greet/greet.go", "line": 5, "col": 6}, {"file": "/abs/internal/greet/greet.go", "line": 11, "col": 6}], "roots": 4, "findings": [{"file": "/abs/internal/greet/greet.go", "line": 11, "col": 6, "name": "Farewell"}]}
```

`judged` lists the position (file, line, column) of each function of section 4.1 in the set, so that
gofloor counts each function once over all sets; `roots` counts the roots of section 4.2 in the set.
gofloor prints the note of section 5.1 for the case of section 5.5 when `roots` is zero in every
set; each finding gives the absolute file, the line and the column of the function's name, and its
name as section 5.2 prints it. Exit code 0 means the document was printed. Exit code 1 means the
packages did not load, with the Go command's or the type checker's lines on standard error, which
gofloor shows. Exit code 1, any other exit, or a document gofloor cannot read, is a run that could
not run (section 5.5). Section 14 weighs this interface against two others.

### 6.3 The check

The check `deadexport`, in `internal/checks`, is declared as `lint` is:

```go
var DeadExport = Check{Name: "deadexport", NeedsPackages: true, NeedsDependencies: true, After: []string{"build"}, Run: deadExport}
```

Its run:

1. It has the program, built from its embedded source (section 6.1); when the build fails it is
   `error` with the build's error, as `lint` is when golangci-lint could not be had (Read,
   `internal/checks/lint.go:71-92`).
2. It asks `suppress.Places(in.Module, "deadexport")` for the places of the suppressions that name
   the rule (Read, `internal/suppress/places.go:20-44`).
3. It runs the program once for each set of `in.Tags.Sets`, with the root module's path as
   `-root` and the packages that other modules import as `-api`.
4. It keeps a finding when every set that compiles its file reported it, from `in.Tags.Compiles`.
   This is the test that `keepUnused` makes today; the build moves it into one function that both
   call (section 6.4).
5. It holds the suppressions against the kept findings: a finding at a suppression's line is
   silenced, and a suppression with no kept finding at its line is reported when every set that
   compiles its file ran (section 5.3).
6. It gives the result by the table of section 5.5, the note of section 5.1, and the group
   `deadexport` and, while the ledger holds the row `nolintlint`, the group `nolintlint`, each in
   the order of file, line and column.

The internal packages that other modules import are found once per run, before the checks, by the
command, which already reads every Go file of every module for the count of suppressions (0.1
design, section 7, rule 7). It reads each file's import block, and for each module keeps the import
paths of its own packages (those under its path and under no nested module's path) that are
internal by the test of section 4.1 and that a file of another module imports. A file whose import
block does not parse is skipped. Skipping can only leave out an importer, so it can only add
findings and never passes a module wrongly; where a tag set compiles the file, its module's `build`
also fails on it. The list and the root module's path reach the check through two new fields of
`checks.Shared`; section 14 weighs two other ways for the list.

### 6.4 Effect on the existing code

- `checks`: the check `DeadExport`; `All` gains it after `Lint` (Read,
  `internal/checks/registry.go: 12-14`); the test that every set that compiles a file agrees moves
  from `keepUnused` into one function that `lint` and `deadexport` call; `Shared` gains the two
  fields of section 6.3.
- `ledger`: the row `deadexport`, which holds findings, a run time and a read sample, as `crap`'s
  does, and names `gofloor` as its tool; the eighth check name. `docs/ledger.md` is generated from
  it and names the x/tools version the program builds with.
- `suppress`: the name `deadexport` while the row is on, beside `crap` (Read,
  `internal/suppress/judge.go:58-60`).
- `repo` or `cmd/floor`: the read of the import blocks of section 6.3.
- `tools`: one operation beside `Build` that writes the embedded program into the cache folder and
  builds it there, with the same folder rules and the same rename into place (section 6.1).
- `report`: nothing; the group and the note are a check's result.
- `runner`: nothing new; the rule of the crap design's section 5.5 already makes a check `not run`
  when a check it lists was.
- `cmd/floor`: the evidence tests, which know the seven check names and the summary line of each
  (`checkSummaryLine`; the crap design, section 6.4), gain the eighth, and the tests that hold the
  number of checks change with the row.
- Under D11 (b), the nested module `deadexport/` with the program and its own tests, which gofloor's
  floor checks; the copy under `testdata`; and the test of gofloor that writes the copy from the
  module, holds the two equal, builds the copy, vets it and runs its tests. The proofs' workflow does
  not change under D11 (b): the tests are part of gofloor's suite.

## 7. The ledger row and how the check proves itself

### 7.1 The row

| Field | Value |
|---|---|
| Rule and check | `deadexport` |
| Tool | `gofloor` (the program of section 6.1) |
| Defect class | an exported function or method that only this module can call is reached by none of its programs, tests or exported API |
| Reason | dead code misleads the reader and can hide a call that was forgotten. |
| Fix | delete it, or call it where it was meant to be called; if only a build this floor does not make calls it, such as a file for another system or architecture, one that imports "C", one behind //go:build ignore or tools, or one behind a second build tag, suppress with //nolint:deadexport // \<reason\> |
| Fixture | `testdata/fixtures/deadexport` |
| Expect | `greet.go:11:6  Farewell is dead: no program, test or exported API of this module reaches it` |

The row comes after the rows of `lint`. Its evidence holds, as `crap`'s does (the crap design,
section 7.1), its findings and a read sample, as a lint row's, and its run time, as the row of
another check's. The numbers known today, from the prototype and the spike, are below; gofloor's
evidence tests measure the real ones in the build, the time as the median of five runs.

| | rollproof (root module and `proofs`) | the canary |
|---|---|---|
| Commit | `1f30fae` | `90ae563` |
| Findings | 0 + 0 (Run, trial 4) | 7 (Run, trial 4; the spike's count) |
| Read sample | 0/0 | 7/7 (Run, spike: A read each, the spike's judge searched each name) |
| Time | 19.9 s + 5.1 s, four and two tag sets (Run, trial 7, under load, median of 3) | 0.8 s, one set (Run, trial 7) |
| Date | 2026-12-09 | 2026-12-09 |

gofloor itself: 0 findings, 2.2 s for three sets (Run, trials 4 and 7). The canary's findings are
published as a count only, as for every row (0.1 design, section 14, point 4).

The row is a candidate, as `crap`'s was: a rule that cannot produce a fixture it alone rejects is
dropped and reported to the maintainer, and the maintainer decides on the row from its numbers (0.1
design, section 9.1).

### 7.2 The three proofs

The fixture is A's `dead-export`: a module whose program calls `greet.Greeting`, whose package
`internal/greet` also declares `Farewell`, which nothing calls, and whose test calls `Greeting`
only. It is copied, as it is, to `testdata/fixtures/deadexport`, the fixture of the row.

1. `check` exits with 1 and names `deadexport` at `greet.go:11:6` with the row's reason and fix and
   the message of section 5.2, and expects exactly one finding, `deadexport (1):`. The prototype
   finds exactly that one (Run, trial 13).
2. With the row switched off the same module passes, with `deadexport` absent from the summary.
   Today's floor, which has no such row, gives `Result: PASS` with every check `ok` (Run, trial 13;
   Run, spike).
3. The shared clean module passes with the row on: the prototype finds nothing in `clean` (Run,
   trial 11).

### 7.3 More fixtures

Each is proven by the outcome it states, on every job, since the analysis is the target's on every
host (section 4.4). Each finding is counted exactly, so that a check that finds too much fails.

- The library of trial 1: an internal package that the API reaches by a call, a method of an
  exported type, a generic function, a value returned as an interface, a concrete type returned, and
  a callback: `FAIL` with exactly the two findings of the rule, `Dead` and `Impl2.Method`. The same
  module with no test and no program: the same two.
- A fixture for the two paths of section 4.2, item 3 that the judge added: a public package that
  hands out internal types by an exported constant, by `iter.Seq[greet.Item]` and by
  `*atomic.Pointer[greet.Cfg]`, with the methods that another module calls on them: `FAIL` with
  exactly the true `Dead` and `hidden.Orphan`, an exported method of an unexported type that
  nothing calls (the judge's T1 to T3 as a fixture).
- A public package whose functions fill a `*Report` and send an `Event` on a channel that the
  caller supplies, each with a field of an internal type, and return the package's own
  `Handle[T]` of an internal type that a generic function reads: `FAIL` with exactly the true
  `Dead` (section 4.2, item 3, as amended on 2026-12-12).
- A generic function of a public package that returns an internal generic type with the caller's
  type arguments, and a generic alias of an internal generic type, each with a method that only
  another module calls: `ok`.
- A public type with a method that has type parameters and is the only caller of an internal
  function, and an internal type handed out with such a method that nothing in the module calls:
  `FAIL` with exactly the true `Dead`. A method with type parameters that nothing calls, of a type
  converted to an interface in live code: one finding. How the jobs hold this fixture is below.
- Methods with type parameters whose bodies convert a slice of a type parameter to an interface and
  call an internal function: on a public type, on a public generic type, on an internal type that
  the API hands out, and promoted to a handed-out type from an embedded `Sub[string]`, with a
  constraint that names the receiver's type parameter: `FAIL` with exactly the true `Dead`, and
  never `could not run` (section 4.2, item 3; D16; the spike's `n07` and `n22`). Its module names
  `go 1.27.0`, as the fixture above does.
- A public generic function and a public generic type whose bodies convert a slice of their type
  parameter to an interface and call an internal function; a public generic function whose
  constraint has an unexported method, satisfied by a public type that only another module would
  pass; a public sealed interface with an unexported method, whose implementation on a public type
  calls an internal function, with a public function that takes the interface and no conversion to
  it in the module; a public generic type that an internal dead function alone instantiates with an
  internal type; and two `//go:linkname` pulls that are never called, of a method of a generic type
  and of a method promoted into one: `FAIL` with exactly the true `Dead`, the internal type's
  method, and the method the pulls name, and never `could not run` (section 4.2, items 3 and 5; the
  spike's `n01`, `n04a`, `n04b`, `n13`, `p13`, `p14`). The internal function that the sealed
  interface's method calls is not reported.
- A module whose own path has an element `internal`, with a public package of which another
  module calls one method that the module itself does not: `ok` (section 4.1).
- A nested module whose path is the root's followed by `/internal/x`, with a package whose test
  calls one exported function while nothing calls another, and a package `shared` whose one
  function only the root module's program calls: the nested module's line `FAIL` with exactly the
  function that nothing calls, and its note counts one internal package another module imports;
  the root's line `ok` (the exact test of section 4.1; Run, the fold-in, with the prototype).
- A function whose only caller is a dead exported method of an unexported type: two findings, the
  method and the function (D6; the judge's T6).
- A module whose only program is in a file for Windows: `FAIL` with the functions it calls, and the
  note of section 5.1 with `1 file not compiled for linux/amd64` (D7; the judge's T7).
- A function in a file behind one tag whose only caller is behind another: one finding; the same
  with a suppression: `ok` (D5, D8; the judge's T8).
- A dead exported function of 5 branches under `internal/`, with no test: one finding of
  `deadexport` and one of `crap`, `deadexport`'s first in the output (D2, D12; the judge's T9).
- A root module whose internal package only a nested module calls (trial 2): the root's line is
  `ok`, and its note counts one internal package another module imports.
- The tag sets of trial 3: exactly the function called by nothing and the dead function in the file
  behind the tag.
- A function reached only through `//go:linkname`, in the push form and in the pull-only form, and
  one called only from an amd64 assembly file: `ok`. The assembly file is for the target, so the
  fixture holds on every job.
- Reflection, a method called through an interface, a type converted to an interface in live code:
  `ok`. A method needed only by `var _ I = T{}`: one finding.
- A function called only from a file for another system, only from a file that imports `"C"`, and
  only by a generator behind `//go:build ignore`: three findings; the same with a suppression on
  each: `ok`.
- An example with no output line: one finding, at the function it calls, and none at the example.
  A benchmark, a fuzz test and an example with an output line: `ok`.
- An exported method of an unexported type that nothing calls: one finding (D6).
- A function in a generated file, and one in a `testdata` package that a test imports: `ok`.
- A module with only internal packages, no program and no test: `FAIL`, with each judged function,
  and the note of section 5.1 without a count of files (D7).
- A suppression at a function that is called, one at a line with no function, and one at a function
  that only some tag sets report: each a finding of `nolintlint` under `deadexport`. A suppression
  of `deadexport` with no reason: it silences, and `lint` reports its form.
- A module whose build fails: `deadexport` is `not run: the build failed`.

A run that could not run, and a document gofloor cannot read, are tested with recorded outputs, as
`lint`'s are; no fixture can cause them without breaking the job.

The two fixtures with methods that have type parameters, `deadexport-generic-methods` and
`deadexport-generic-method-bodies`, are an exception to the 0.1 design's section 9.4, which gives
each fixture's `go` line the older supported release. A module with such a method must name
`go 1.27.0`: with `go 1.26.0`, go1.27.4 refuses the method,
`generic method requires go1.27 or later` (Run, the fold-in). Every proofs job holds both, the jobs
of the 1.26 release included, under the 1.27 release that the fixtures name: their tests name the
1.27 toolchain of the proofs' matrix, go1.27.4 today, as gofloor's own tests already name releases
(`crapReleases`, Read, `internal/checks/crap_test.go:26-28`). The step
`Put both toolchains in the module cache` puts that toolchain in every job's module cache (Read,
`.github/workflows/proofs.yml`), and the harness writes it as the `toolchain` line of each fixture's
copy and puts it first on the `PATH` (Read, `internal/floortest/floortest.go:88-132`;
`internal/floortest/modproxy.go:55-62, 84-94`), as `TestTheToolchainLinkRuns` does on every job
today. So neither fixture skips: the workflow fails a job on a skip that its system's file in
`.github/skips` does not list (Read, `.github/workflows/proofs.yml`, the step `Audit the skips`),
and the files gain no name for them. Each is proven by `check deadexport`, which runs `build` before
it (section 5.4), and not by a whole `check`. On a job of the 1.26 release, gofloor's tests are
built by that release,
whose `go/parser` refuses the method. `crap` parses each file with it: today's floor built by
go1.26.7 gives such a module `build` and `test` `ok` under go1.27.4, and `crap` `error`,
`method must have no type parameters`; built by go1.27.4 it passes (Run, the fold-in). Since the
newer-go design (`docs/specs/2026-12-29-newer-go-design.md`), `go tool floor` runs itself again
under go1.27.4 where such a module is nested in a repository whose root module is of the 1.26
release, and a Go of that release built floor; the tests of these two fixtures, which run floor in
their own process, do not. `deadexport` reads no declaration with gofloor's own parser: its
suppressions are read by `go/scanner` after the package clause (Read,
`internal/suppress/places.go:25-45`), and the scan of section 6.3 parses the import block alone;
go1.26.7 reads such a file in these three ways with no error (Run, the fold-in). The code itself is
read by the program and by `build`, both under go1.27.4.

### 7.4 The existing fixtures

Proof 2 of every other row needs the check of every row on to read `ok` or `gap` (0.1 design,
section 9.3). Of the 72 folders of `testdata/fixtures`, the prototype loaded 68 and found nothing in
any (Run, trial 11, with A's filter for receivers; with methods of unexported types judged and the
link roots, the reader's rerun gave the same 68 and 0: Run, reader). Of the other four,
`build-compile` does not compile, so `deadexport` is `not run` there; `many-tags` is refused by tag
discovery before any check; and `compromised` and `vulnerabilities` need a dependency that the
trial's module cache did not hold, which their proofs serve from a proxy folder, and they are not
tried (section 15). With deadcode's roots, 36 of the 72 end "no main packages", since they hold one
public package and no test (Run, trial 11).

## 8. Versions, adopters and gofloor itself

- **A minor.** A new rule adds findings (0.1 design, section 11, point 2). Nothing an adopter
  touches changes: no new object of `floor.json`, no new command. The maintainer chooses the
  number, as for `crap`; the roadmap of 2026-11-30 gives 0.3 to the template for new projects (0.1
  design, end of section 2).
- **rollproof** has no finding at `1f30fae` (Run, trial 4; Run, judge, T4, with the closed list of
  section 4.2 and in the wide form). Its upgrade is the version line alone, unless the second half
  of G1 ships in the same minor (D10); an upgrade that is the version line alone counts toward the
  0.1 design's section 13.4 ("without hand repair"), whatever the release's number, and the evidence
  pack records that it had no finding (D14). The release does not wait for rollproof's adoption; its
  evidence pack and the maintainer's approval gate it, as for any minor (D10). One run of
  rollproof's workflow on a pre-release would show the program built on a hosted runner, which no
  adopter has done; it need not gate the tag (D10).
- **The canary** has 7, read 7/7; it is measured and never changed.
- **gofloor** has no finding (Run, trial 4), and must pass its own `check` with the row on. Its own
  floor does not search the program's folder under `testdata`; under D11 (b) the program is a nested
  module that gofloor's own floor checks, and a test holds the embedded copy equal to it (section
  6.1).
- **What an adopter meets:** the program to build on the first run, which needs the network for
  x/tools through the Go command (0.1 design, section 12, use 1), and the check's time on every run:
  about 21 s on rollproof at low load (Run, judge, T4: 16.4 s and 4.4 s, one run) and 25 s under
  load (trial 7), beside the ledger's times on rollproof for `tidy` (0 s), `compromised` (0.2 s),
  `build` (7.0 s), `vulnerabilities` (37.1 s) and `test` (45.2 s) of 2026-11-27 and `crap` (39.8 s)
  of 2026-11-30 (Run, trial 7; the ledger). On rollproof that is 16 to 19% of the sum of the
  ledger's other times there (129.3 s, `lint` not counted), a share that the 0.1 design's section
  9.6, with its line of 20%, does not measure, since that line compares each number with the
  previous release's and this check has none (D13). Each set loads the whole program, rollproof's
  Kubernetes clients included; single sets took 4.8 to 6.4 s in one earlier run (trial 7); how the
  time divides between loading, SSA and RTA was not measured (section 15). The evidence pack states
  the time as any check's (0.1 design, section 9.6).

## 9. What this changes in other documents

The 0.1 design is edited in the build, each changed point with a dated paragraph at the end of its
section 2, as the crap design did. The places:

- **Section 2.** A dated paragraph: the check `deadexport`, the program built from embedded source,
  and the decisions of this document as the maintainer gives them.
- **Section 2, point 15, and section 13.3**, when the maintainer gives this release a number
  (section 8).
- **Section 4.1.** "With the two tools of 0.1 it does not arise": the program's `go` line, 1.26.0,
  keeps it so.
- **Section 4.2.** A named `deadexport` runs `build` before it.
- **Section 4.4.** Exit code 2 also covers every `error` of `deadexport`.
- **Section 5.** Eight checks; the table gains `deadexport` after `lint`, with its run. Rule 2: a
  broken build stops `deadexport` too. Rule 3: the sentence "a finding that several tag sets show is
  printed once" gains that a finding of `deadexport` (of every rule, if G1 is taken) is kept only
  when every set that compiles its file reports it. Rule 5: `deadexport` analyses for the target
  too. Rule 10: its runs are judged as a tool's. A new rule states sections 4.2 and 4.3.
- **Section 7.** The examples gain a `deadexport` line. Rule 1, which says what the `crap` line
  counts, says what the `deadexport` line counts (section 5.1). Rule 5: `deadexport` is a check that
  is not a lint rule, with its reason and fix from its row and its position and message from the
  tool. Rule 6: the name `deadexport` while its row is on, and the suppression of it that
  `deadexport` reports. Rule 8: `deadexport` can be suppressed in the code.
- **Section 8.** The part `tools` also builds the program from its embedded source; mechanic 1 says
  "In 0.1 the tools are two"; mechanic 2 says "Both tools of 0.1 name `go 1.26.0`", which the
  program does too; mechanic 3 says the checks are seven; "Where gofloor writes" gains the
  program's source and build in the cache folder.
- **Sections 9.1 and 9.2.** The row `deadexport` holds findings, a run time and a read sample, as
  `crap`'s does; the row names `gofloor` as its tool, and the ledger names the x/tools version
  the program builds with; the rows of the checks that are not lint rules are seven.
- **Section 9.6.** The upkeep line counts the program beside each pinned tool.
- **Section 9.4.** "Each job builds the two tools": each job also builds the program. "Each
  fixture's `go` line names the older supported release" gains its exception: the two fixtures with
  methods that have type parameters, `deadexport-generic-methods` and
  `deadexport-generic-method-bodies`, name `go 1.27.0`, and every job holds them under the 1.27
  toolchain of the matrix (section 7.3).
- **Section 12.** The first run builds the program too.
- **Section 14, point 22.** The program is built with the same settings as the two tools.
- **Section 15.** Unused exported types, constants and variables join what is not in this version.

The README says eight checks, gains `deadexport` in its table and one sentence on its suppression,
and its section "The network" names the program as a third thing the first run builds. Its sentence
on telemetry does not change, since the program of C2 writes none (D3).
The evidence template, `docs/evidence/template.md`, which has a section for the row `crap` and none
for a row that holds findings, a read sample and a time, gains one for `deadexport`. The instruction
file does not change (D9). The crap design does not change: `crap` judges every function as today,
with no hand-off from `deadexport` (D12). The hand-back papers do not change.

## 10. Trials

All by the drafter, on linux/amd64, on 2026-12-09 but trial 23, on 2026-12-11; `trials.md` beside
the brief has each command and record. The tools: `dx`, the prototype program (x/tools v0.53.0,
built with go1.27.4), and `dxcombine`, the driver built in a copy of gofloor's snapshot; and A's
`deadcode`, `golangci-lint` v2.15.0 and `floor` built from `8995ba6`. GOOS was set only for builds,
`go vet`, `go list` and the host-built analysis binaries, never for `go run` or `go test`.

1. **The library case.** deadcode reported nine functions of `internal/greet`, seven reached through
   the API; `dx` with the roots of section 4.2 reported `Dead` and `Impl2.Method`. `dx` with
   deadcode's roots printed exactly deadcode's nine. Without the test file: deadcode
   `no main packages`, exit 1; `dx` the same two. A module with internal packages only (`nomain`):
   deadcode `no main packages`; `dx` no root.
2. **A nested module.** deadcode on the root reported the function that only the nested module's
   program calls; `dx` with that package as API reported nothing.
3. **Tag sets.** Two sets; G1's form kept 2 true, the union 5, every set 1.
4. **The four modules.** One run per tag set, with deadcode and with `dx`: 0 / 0 / 7 / 0 in every
   form, with the link roots and with methods of unexported types. The prototype ran twice on each
   module with the same findings. No snapshot file changed.
5. **The wider form of API roots.** The canary kept 5 of 7. The record was overwritten by trial 4's
   rerun; the numbers are from the session's output, and the reader did not rebuild the form.
6. **A coarse filter.** The canary's two public packages import 14 of its internal packages, among
   them the two that hold 6 of its 7 findings.
7. **Times.** Three runs of each form per module, under load average 6 to 12 (section 7.1); only the
   totals were kept for them. The program's per-set times on rollproof, 4.8 to 6.4 s, are from one
   earlier run, under the load of the fixture scan (`trials.md`, trial 7; trial 4's record).
8. **The classes fixture.** As section 4.5's table; with cgo on, deadcode also reported the
   `//export` function.
9. **The wrong fixes.** As section 4.5's table; today's floor on the assembly case gave
   `build error`, exit 2, and on the other-system case `Result: PASS`, exit 0; the Windows build of
   the latter failed. For the generator and the pull-only form only the Go command was run.
10. **Test functions.** Benchmarks, fuzz tests and examples with an output line call; an example
    with none does not, and is itself reported.
11. **gofloor's fixtures.** 68 of 72 loaded, 0 findings, with A's filter for receivers; with
    deadcode 36 have no main package.
12. **The names.** golangci-lint, on a file with no other issue: no issue, nothing on standard
    error; today's floor: `nolintlint` for `uncalled` and `deadcode`; 7 files of the module cache
    name `deadcode` in a `//nolint`.
13. **The broken fixture.** Today's floor: `Result: PASS`; `dx`: `Farewell`, at `greet.go:11:6`,
    the column of its name.
14. **x/tools in a tool's own module.** The adopter gained three indirect requirements, and its
    `go get golang.org/x/tools@v0.53.0` changed the x/tools that the tool was built with.
15. **Embedding a nested module's folder:** refused.
16. **Hosts.** `dx` and deadcode built for darwin/arm64, darwin/amd64 and windows/amd64 with
    go1.26.0 and cgo off; none was run.
17. **Cold builds.** `dx` 2.4 s wall, 14.5 s CPU; deadcode 3.9 s, 26.3 s.
18. **`unused` and another system's file.** The same false finding as deadcode's.
19. **Telemetry.** deadcode's counter files are in the telemetry folder; the mode is `local`.
20. **Embedding the program's source from `testdata`.** A folder under `testdata` that holds a file
    named `go.mod`: `cannot embed directory testdata/program: in different module`. The same folder
    with the file named `go.mod.txt` embeds, and `go build ./...` and `go vet ./...` of the parent
    module pass, although its `.go` file imports x/tools.
21. **The module zip.** `golang.org/x/mod/zip.CreateFromDir` (v0.43.0) on the parent module: with
    `go.mod.txt` the folder's files are in the zip; with `go.mod` the folder is left out.
22. **A build from a written copy.** The prototype's `main.go`, `go.mod` and `go.sum`, copied as
    `.txt` files and copied back under their names into another folder, built with go1.26.0,
    `GOFLAGS=-mod=readonly`, `GOPROXY=off` and cgo off: exit 0.
23. **The name `deadexport`** (2026-12-11). golangci-lint v2.15.0 with gofloor's lint configuration,
    on a file with one errcheck issue and `//nolint:deadexport // ...`: the errcheck issue alone,
    and on standard error `Found unknown linters in //nolint directives: deadexport`. Today's floor,
    `check lint`: `nolintlint` "names deadexport, which is not a lint rule of this floor", and the
    count lists `deadexport 1`.

The independent reader's runs (**Run, reader**; `reader-findings.md`): a module outside
`example.com/lib` that calls `zero(lib.Take).Method()` compiled and ran (I2); deadcode did not
report methods called by `fmt.Println`, `json.Marshal` and a `text/template` (M3); today's floor on
the pull-only `//go:linkname` deletion gave `build error`, exit 2 (M4); golangci-lint with one
errcheck issue in the file logged `Found unknown linters in //nolint directives: deadcode, uncalled`
(M7; the names then were `deadcode` and `uncalled`); rollproof's root module at `1f30fae` has 41
files behind `//go:build linux`, 16 of them tests (M9); the fixture scan with methods of unexported
types judged and the link roots gave 68 loaded and 0 findings (M24); and trials 2, 10 and the count
of trial 12 again, with the same results.

The independent judge's runs (**Run, judge**; the judge's review, beside the brief), on 2026-12-11,
at load average about 2, with a copy of the prototype that adds methods of unexported types, the
two hand-out paths of section 4.2, item 3, and the wide form as flags:

- T1, T2: a public package hands out internal types by an exported constant, by
  `iter.Seq[greet.Item]` and by `*atomic.Pointer[greet.Cfg]`; the first prototype reports
  `Mode.String`, `Item.Name` and `Cfg.Value` beside the true `Dead`, and another module that calls
  all three compiles and runs. T3: with the two paths, or in the wide form, 2 findings, both true:
  `Dead` and `hidden.Orphan`, an exported method of an unexported type.
- T4: through the drafter's driver on copies of the four snapshots, with the two paths: 0 / 0 / 7 /
  0; in the wide form 0 / 0 / 5 / 0. Times, one run: rollproof 16.4 s, `proofs` 4.4 s, the canary
  0.8 s, gofloor 2.0 s.
- T5: golangci-lint's `unused` does not report an exported method of an unexported type that nothing
  calls. T6: a function whose only caller is such a method is reported alone under A's rule, and
  both are with any receiver type; `unused` reports nothing.
- T7: a module whose only program is `cmd/tool/main_windows.go`: the prototype finds no root;
  today's `build` reads `ok`, `1 file not compiled for linux/amd64`.
- T8: a function in a file behind `e2e` whose only caller is behind `cluster`: G1's form keeps 1,
  the union 2, every set 0.
- T9: a dead exported function of 5 branches under `internal/`: today's `crap` refuses it with "add
  tests"; after one test that calls it, `crap` reads `ok`, the run passes, and the prototype reports
  nothing.
- T10: the prototype built from a written copy, then with one character of x/tools's hash changed in
  `go.sum`: `checksum mismatch`, `SECURITY ERROR`, exit 1.
- T11: `github.com/stevenh/go-uncalled` exists, v0.1.0 to v0.8.1, with the analyzer name
  `uncalled`; golangci-lint's pull request 3348, "feat: add uncalled linter", is open, labelled
  `linter: new` and `blocked`. Run, reader, 2026-12-11: still open, with the same labels, last
  updated 2025-05-20.
- T12: golangci-lint v2.15.0 names neither `uncalled` nor `deadexport`, and no Go file of this
  machine's module cache, go-uncalled's own apart, has a `//nolint` that names either.
- T13: rollproof's module `proofs` imports none of the root module's internal packages; its path,
  `rollproof-proofs`, is not below the root's.

The review's runs (**Run, the review of 2026-12-12**; `fable-spec-review.md`, beside the brief), at
load average about 17, with copies of the judge's prototype: as it was, with item 3 read to the
letter, with a generic type's methods rooted through the type's origin and a method that has no
method value rooted through `prog.FuncValue`, and with a type argument of the module's own generic
type counted as handed out:

- F1: `corp.example/payments` imports `corp.example/internal/billing/client` and calls `Refund`,
  which the module `corp.example/internal/billing` does not call; it compiles and runs, and the
  prototype reports `Client.Refund`.
- F2 (`go 1.27`, under go1.27.4 and go1.27.5): a method with type parameters of a public type, the
  only caller of an internal function, and one of an internal type handed out, both called by
  another module; the prototype reports both beside the true `Dead`, and with the method rooted
  through `prog.FuncValue` it reports `Dead` alone. Such a method that nothing calls, of a type
  converted to an interface in live code, is reported.
- F3: a `*Report` that the API fills, an `Event` sent on the caller's channel and the module's own
  `Handle[T]` read by a generic function: item 3 to the letter gives 3 false findings, the
  prototype 1, the amended walk none. The canary's one set and the others' set with no tags give
  the same counts under all three.
- F4: a function handed out as a value, in a module with no test and no `reflect`, is reported; one
  test file removes it. F5: the prototype reports the methods of an internal generic type that a
  generic function returns with the caller's type arguments, and of a generic alias; rooted
  through the type's origin, neither is.
- `TestMain` and an example with `// Unordered output:` are roots. A method called only through a
  type parameter's constraint is not reported, nor a function called only behind
  `runtime.GOOS == "windows"` or a constant `false`; a method needed only by `var _ I = T{}` is.
- With a stand-in module served from a proxy folder, under go1.26.7: `go get -tool` adds the
  `tool` line and one `require` line and no x/tools; the stand-in writes its embedded folder with
  `go.mod` and `go.sum` under their own names, builds it with `-mod=readonly` and reports the dead
  function, also after `go mod vendor`. The layout of D11 (b), a nested module beside the embedded
  copy, passes the parent's `go build`, `go vet` and `go mod tidy -diff`, and the module zip holds
  the copy and leaves the nested module out. T10 again gives `checksum mismatch`.
- The canary under go1.26.7 gives 7 findings; gofloor, rollproof and `proofs` with no tags give 0.

The fold-in's runs (**Run, the fold-in**; `fable-review-fold-in.md`, beside the brief), on
2026-12-12, at load average 12 to 16, under go1.27.4 unless another is named:

- Go's rule for `internal` across modules: the root module `example.com/root` imports
  `example.com/root/internal/x/shared` from its nested module `example.com/root/internal/x`, and a
  module `example.com/root/tools` outside its folder does too; `example.com/other` gets `use of
  internal package example.com/root/internal/x/shared not allowed`, and `example.org/payments` the
  same for `corp.example/internal/billing/client`, which `corp.example/payments` imports.
- The review's unchanged copy of the judge's prototype, in that nested module: `Used` of `shared`
  and `Dead`; with `shared` as API by section 4.2, item 4, `Dead` alone.
- A module with a method that has type parameters builds with `go 1.27` and is refused with
  `go 1.26.0`. go1.26.7's `go/parser` refuses its files, `method must have no type parameters`, and
  reads their import blocks and package clauses with no error, as `go/scanner` reads their tokens;
  go1.27.4's reads them whole.
- Today's floor at `b847fa4`, built by go1.26.7, on such a module naming `go 1.27.0` and
  `toolchain go1.27.4`: `check crap` gives `build` and `test` `ok` and `crap` `error`, exit 2. Built
  by go1.27.4: `Result: PASS`.

Not tried: macOS and Windows runs; the program of section 6.1 itself, and gofloor's write and build
of it; the two ways of D11; a plugin; the timings as medians of five.

## 11. Not in this design

- **Unused exported types, constants, variables and fields.** deadcode reports functions only (Read,
  `doc.go:10-13`). The spike's judge ranked them a later layer, after this row settles the target,
  the tags and the suppression (`judge.md`, rank 6).
- **A fixer that deletes code.** A dead function can be a planned call, and `fix` applies no lint
  rule's own fix (README; `judge.md`).
- **A trace of why a function is live** (`deadcode -whylive`). A finding has no path to show, and
  with `-test` the path runs through the test main and misleads (Run, spike; `judge.md`).
- **A run for each target system** (section 12).
- **A folder exemption** like `crap.exempt`: no adopter needs one.
- **Exported functions of packages outside `internal/`**, which are API by their path (section 4.6).
- **Naming, in a finding, a file outside the floor's build that mentions the function.** The judge
  named it as a second addition to D8: gofloor knows which files no tag set compiles, so the silent
  case of section 4.4 could be told at the finding. Not designed, not tried, and not needed for the
  row.
- **Whole-module duplication and the wording of `crap`'s fix line:** deferred by the brief.

## 12. Approaches turned down

- **Pinning `cmd/deadcode`** (D3, option A). It is upstream's, small to build and pinned like the
  other tools. Its roots cannot be widened, so the library and nested-module classes stay as false
  findings; the coarse filter, dropping every finding in a package that a public package imports,
  drops 6 of the canary's 7 (trial 6); a library with no test ends "no main packages" with exit 1,
  which 36 of gofloor's fixture folders do (trial 11) and which is neither a host gap nor a defect
  of the code; telling that exit from "packages contain errors" means reading its standard error;
  and it writes Go telemetry and, with `ReportCrashes`, starts a child process in mode `local` (Run,
  trial 19; Read, `golang.org/x/telemetry` `start.go:144-176`), as govulncheck v1.10.0 already does
  (Read, its `cmd/govulncheck/main.go:18`): one more tool of a kind the README names, not a new
  kind of cost.
- **The program as a nested module, pinned as a tool** (D3, option C1; the first draft's
  recommendation). It reuses mechanic 1 as it is and keeps the program under gofloor's own floor.
  But each tool is built with `go install <package>@<version>` (Read,
  `internal/tools/pinned.go:153`), and gofloor's own job `floor` runs the working tree's ledger
  through the network (0.1 design, section 9.4). Until the tag `deadexport/vX.Y.Z` exists, that job
  cannot have the pinned version: its `deadexport` is then `error`, and so is the test that resolves
  each tool's module file (Read, `internal/tools/real_test.go:61-70`). So either the program's tag
  comes first, on a commit of its own, and a later pull request pins it, for every change of the
  program; or that job builds the program from the working tree, and then gofloor's own floor runs
  what no adopter runs. Neither was tried. C2 has neither step (the reader's I5).
- **x/tools as a library of gofloor** (D3, option B). Every adopter's `go.mod` would gain
  `golang.org/x/mod`, `golang.org/x/sync` and `golang.org/x/tools` (trial 14), against the 0.1
  design's section 4.1. Worse, a tool shares its adopter's module graph: the adopter's own
  `go get golang.org/x/tools@<version>` changed the x/tools that the tool was built with (trial 14),
  so the analysis would no longer be fixed by gofloor's version (0.1 design, section 11, points 1
  and 4), and Dependabot in each adopter would propose x/tools, since `init` writes
  `dependency-type: all`.
- **Programs and tests as the only roots** (A's rule). False findings in a library and through a
  nested module (trials 1, 2).
- **API roots in the wide form, "every type the API names",** turned down by the maintainer's word
  on D4: on the canary it drops the two methods that only a zero value could reach (trial 5; Run,
  judge, T4) (section 4.2).
- **The union of tag sets; every tag set** (trial 3).
- **`crap` not judging a function that `deadexport` reports** (D12, the judge's lean). The
  maintainer does not want to build and keep a hand-off between checks; D2's order is the only
  help, and `crap`'s fix, a test, clears both findings (Run, judge, T9).
- **A run for each target system, intersected.** The main session's trial: rollproof does not
  build for darwin and windows, so those runs died, and a module would have to declare its targets
  (Run, spike, `main-trials.md`). The 0.1 design has no setting for targets (its section 15).
- **A named gap for a module with no program and no test.** A gap is a host's cause (0.1 design,
  section 5.1); this is not one, and with API roots it arises only for a module nothing can call
  into (section 5.5).
- **Reporting the example function** with no output line: an example is documentation that `go test`
  runs by name.

## 13. Sources

- `golang.org/x/tools` v0.53.0 in this machine's module cache: `cmd/deadcode/doc.go` and
  `deadcode.go`, `go/callgraph/rta/rta.go`, `go.mod`. Read on 2026-12-09.
- `golang.org/x/telemetry` at `v0.0.0-20261116191925-e77a43154acb`, `start.go`. Read on 2026-12-09.
- golangci-lint v2.15.0: `pkg/golinters/unused/unused.go:92`,
  `pkg/commands/internal/migrate/migrate_linter_names.go:832` (D1). Read on 2026-12-09.
- The spike: `judge.md`, `a-deadcode.md` and `main-trials.md`.
- The hand-back draft, item G1 (line 503).
- The 0.1 design, the crap design, the README, `docs/ledger.md` and `AGENTS.md` at `8995ba6`; the
  code at `8995ba6`, at the places cited.
- The drafter's trials and records (section 10; `trials.md`).
- The review of 2026-12-12, `fable-spec-review.md`, and the notes of its fold-in,
  `fable-review-fold-in.md`, beside the brief. The fold-in read `rta.go:443-448` on 2026-12-12, and
  gofloor's code at `b847fa4`: `internal/checks/crap_test.go`, `internal/crap/crap.go`,
  `internal/floortest/`, `internal/suppress/` and `.github/workflows/proofs.yml`, at the places
  cited.

## 14. Alternatives considered

### The tool

Common case: the check has a module and one tag set, and wants the exported functions under
`internal/` or in `main` that nothing in the repository can call.

**A. Pin `cmd/deadcode`**

- a third row of the table of tools: `golang.org/x/tools/cmd/deadcode` v0.53.0, toolchain go1.26.0
- `deadcode -test -json -tags=<set> ./...`; gofloor filters the JSON by section 4.1, and drops what
  section 4.2's items 3 to 5 would reach by a coarse filter of packages

```go
out, err := in.Tools.Run(ctx, in.Go, deadcode, "-test", "-json", "-tags="+set, "./...")
// exit 1 with "deadcode: no main packages" on standard error: a library with no test
```

**B. x/tools in gofloor's own module**

- `require golang.org/x/tools v0.53.0` in gofloor's `go.mod`; a package `internal/deadexport` that
  loads, builds SSA and runs RTA in gofloor's own process

```go
findings, err := deadexport.Judge(in.Module, set, root, api) // in the check; no tool to build
```

**C1. gofloor's own program, a nested module pinned as a tool** (the first draft's pick)

- the nested module `deadexport/`, pinned in the table of tools; the interface of section 6.2

```go
out, err := in.Tools.Run(ctx, in.Go, program, append([]string{"-tags=" + set, "-root=" + root}, apiFlags...)...)
```

**C2. The same program embedded in gofloor and built from the cache folder** (chosen, D3)

- its source is a folder under `testdata` of a gofloor package, with `go.mod.txt` and `go.sum.txt`,
  embedded (trials 20 and 21); gofloor writes it into its cache folder and runs `go build` there
  (trial 22); the interface of section 6.2

```go
file, err := tools.BuildEmbedded(ctx, in.Go, in.Tools.Dir, program) // in the check; then run it as any tool
```

**D. An analysis of gofloor's own on the standard library**

- `go list -json -deps -test`, `go/types` with an importer of its own, and a call graph over the
  syntax trees

| Criterion | A | B | C1 | C2 | D |
|---|---|---|---|---|---|
| Roots of section 4.2 | No: fixed to programs and tests | Yes | Yes | Yes | Yes |
| gofloor's module stays on the standard library (0.1 design, 4.1) | Yes | No | Yes | Yes | Yes |
| The analysis is fixed by gofloor's version | Yes | No: the adopter's graph chooses x/tools (trial 14) | Yes | Yes | Yes |
| Build path | mechanic 1, as is | none | mechanic 1, as is | a new one: write, then `go build` (trials 20 to 22) | none |
| gofloor's own job `floor` runs what an adopter runs | Yes | Yes | Yes once the program's tag exists; before it, `deadexport` is `error`; a build from the working tree instead runs what no adopter runs (section 12) | Yes | Yes |
| A change of the rule | upstream's | one pull request | a tag of the program on its own commit, then a pull request that pins it | one pull request | one pull request |
| Telemetry and a child process | Yes, as govulncheck already (telemetry: trial 19; the child: Read) | No | No | No | No |
| The program's code under gofloor's own floor | - | Yes | Yes | By a test (D11): under (b) the nested module is checked, under (a) a test runs `check` on the copy | Yes |
| The program's dependencies under `compromised` and `vulnerabilities` | No, as golangci-lint's | Yes, as gofloor's own | Yes, in gofloor's own floor | Under D11 (b) yes, in gofloor's own floor; under (a) against fixed data only | - |
| A changed hash of a dependency stops the build | the checksum database alone (the module's own `go.sum` is not read: Run, reader) | the adopter's `go.sum` | the checksum database alone (the module's own `go.sum` is not read: Run, reader) | Yes: the shipped `go.sum` (Run, judge, T10) | - |
| Code to write and keep | a filter | a package | a module | a module kept as data, and a build path | a loader and a call graph |
| Cold build | 26 CPU-s (trial 17) | in gofloor's own build | 14.5 CPU-s (trial 17) | 14.5 CPU-s | none |

Pick: C2.

Losers: A, because it exists only with D4's "programs and tests only", and its fixed roots leave
false findings that only a filter can remove, and the filter removes the true ones too (trial 6). B,
because the adopter's module graph would choose the x/tools that gofloor runs (trial 14). C1,
because gofloor's own job cannot have a pinned version before its tag exists, so every change of the
program needs a tagged commit of its own first, or that job must run what no adopter runs (section
12); it is the runner-up, and the better choice if keeping mechanic 1 unchanged and the program
under gofloor's own floor matter more than one pull request per change. D, because it rebuilds what
x/tools already gives, with the most risk.

### The program's interface

Common case: the check runs the program once per tag set and keeps what every compiling set
reports.

**A. deadcode's JSON, filtered by gofloor**

- the program prints every unreachable function of the module in deadcode's schema; gofloor applies
  section 4.1, from the package name, the path and the receiver

**B. The whole rule in the program, one tag set per run** (recommended; section 6.2)

- the program prints only the judged findings, with `judged` and `roots`; gofloor combines the sets
  and holds the suppressions

**C. The program runs every set and combines them**

- the program takes every set, sees which files each set compiled, and prints the kept findings

| Criterion | A | B | C |
|---|---|---|---|
| Where the rule lives | split: the roots in the program, the filter in gofloor | the program | the program |
| Combination of tag sets | gofloor | gofloor, in the function `lint` shares | the program, a second copy of G1's form |
| The suppression's judgement | gofloor | gofloor | gofloor, after the program |
| Data gofloor must read | every unreachable function, with its receiver | the findings | the findings |

Pick: B.

Losers: A, because what is judged would be decided in two places. C, because the form of G1 would
then be written twice, once for `lint` and once in the program.

### How the check learns what other modules import

**A. A field of `checks.Shared`, filled once by the command** (recommended; section 6.3)

**B. `checks.Shared` holds the repository, and the check reads the other modules' files**

**C. The program is given the other modules' folders and reads them itself**

| Criterion | A | B | C |
|---|---|---|---|
| Reads of the files | once per run, beside the count of suppressions | once per module's check | once per tag set's run |
| What the check knows | a list of import paths | every module | nothing |
| New interface | one field | one field and a reader in the check | a flag of the program |

The root module's path, which the program needs as `-root` (section 6.2), takes the same way as the
list.

Pick: A.

Losers: B, because it reads the same files once per module. C, because it reads them once per tag
set and puts the repository's layout into the program.

### How the program is held under the floor (D11)

Common case: a pull request changes the program, and its code and its dependencies must meet the
floor as every module of gofloor's repository does.

**A. A test writes the embedded copy out and runs `check` on it**, as the harness runs a fixture.

**B. A real nested module, with the embedded copy held equal to it by a test** (chosen, D11), as
`docs/ledger.md` is held equal to the ledger.

| Criterion | A | B |
|---|---|---|
| Copies of the program in the repository | one | two, held equal by a test |
| Its code under `tidy`, `build`, the lint rows, `deadexport`, `test` and `crap` | Yes, in each of the six proof jobs | Yes, in gofloor's own job `floor` |
| x/tools, x/mod and x/sync under `vulnerabilities` and `compromised` | against the harness's fixed data only | against the live sources, daily, in gofloor's own scan |
| Cost per pull request | a whole `check` in each proof job | none beyond gofloor's own `check` |
| Tried | No | No |

Pick: B.

Losers: A, because x/tools would never be scanned against the live sources, and each proof job would
pay a whole `check`.

### Where the rule runs

**A. A rule inside `lint`.** **B. An eighth check after `lint`** (chosen, D2). **C. An eighth check
after `crap`.**

| Criterion | A | B | C |
|---|---|---|---|
| Fits the lint configuration | No: it is golangci-lint's, built from the rows | - | - |
| `check lint` alone | slower by the whole-program runs | unchanged | unchanged |
| Summary lines that move | none | the three after `lint` | none |
| The static checks together | Yes | Yes | No |
| `deadexport`'s "delete it" read before `crap`'s "add tests" (Run, judge, T9) | Yes | Yes | No |

Pick: B.

Losers: A, because the lint configuration is assembled for golangci-lint from the rows (0.1 design,
section 8, mechanic 3) and a whole-program run is not one of its linters. C, because it would put a
static check among the test runs and `crap`'s fix before this check's; it is the choice if no line
should move.

Design delta: better, because the floor gains the dead exported code that `unused` cannot see, with
gofloor's own roots, and gofloor's module stays on the standard library; against that, gofloor gains
a program kept as data with a build path of its own, held under its own floor only by a test (D11),
a third thing to build on every host, and about 21 to 25 s per run on rollproof.

## 15. Unverified

Fail closed: nothing below counts as a pass. **V** marks an item that could change the design.

- **V** The program of section 6.1 is built on the branch `deadexport`, and the proofs of pull
  request 15 passed at `fc6ac5d`, before D16 (Read, that run's result). On the canary it gives the 7
  findings, and on rollproof and its module `proofs` none (Run, the review of 2026-12-14; Run, the
  implementation of 2026-12-14). No proofs job has run it with D16's general instance.
- **V** C2's build path is tried in parts only: the embedding (trial 20), the module zip (trial 21)
  and a build from a written copy with `-mod=readonly` and no proxy (trial 22). gofloor's own write
  of the folder into the cache folder, its name by hash, the rename into place, the folder rules,
  and a build through a proxy on a clean machine are not tried. An adopter's `go get -tool` and
  the build from the written folder, also after `go mod vendor`, were run with a stand-in module,
  not with a gofloor version that holds the folder (Run, the review of 2026-12-12).
- **V** macOS and Windows: the prototype and deadcode were built for both (trial 16) and never run.
  That the analysis for linux/amd64 gives the same findings on those hosts is expected, as for
  golangci-lint, and not verified.
- **V** The time: medians of three under load average 6 to 12, and the judge's single runs at load
  average about 2, not medians of five on a quiet machine; about 21 to 25 s on rollproof, 16 to 19%
  of the ledger's other times there, which is not what the 0.1 design's section 9.6 measures (D13).
  How it divides between loading, SSA and RTA was not measured. One way to cut it is named and not
  tried: load the dependencies from their export data instead of their source, and count as called
  every function whose value is taken, since without the dependencies' bodies a function handed to a
  dependency as a callback would read as dead (a method that a dependency calls through an interface
  stays live by the runtime-type rule). It trades precision for time, and a trial would have to
  count what it loses.
- **V** The outcome `FAIL` for a module that nothing can call into (D7) is built and tested by the
  fixtures `deadexport-windows-only` and `deadexport-internal-only` (passed proofs at `fc6ac5d`,
  Read, that run's result); it has not yet run on a proofs job with D16.
- **V** D11: neither way of holding the program under the floor was tried: not the nested module
  with its copy held equal, and not a test that runs `check` on the copy. Only the layout of (b)
  was: the parent's `go build`, `go vet` and `go mod tidy -diff` pass with the nested module beside
  the embedded copy, and the module zip leaves the nested module out (Run, the review of
  2026-12-12).
- **V** D1: whether golangci-lint's pull request 3348 is merged (still open on 2026-12-12, Run, the
  review of 2026-12-12), and why it is blocked beyond its last comments. A close without a merge
  removes the judge's first reason for `deadexport`; the others stand.
- **V** D9 and D12: how an agent acts on the two findings of T9, with an instruction item and
  without one.
- **V** D4: other hand-out paths than the four that T1 and the review of 2026-12-12 found. The
  judge read the prototype's walk for results, variables, fields, embedded types, aliases,
  callbacks, interfaces, slices, maps, channels and pointers; that read is not a proof that the
  list is now closed.
- The internal test of section 4.1 is built in both `internal/repo` and `deadexport` (from `-root`),
  and passed the proofs at `fc6ac5d` (Read, that run's result). Still unverified: a real nested
  module whose own path holds an element `internal` and does not begin with the root's, a module in
  a folder that gofloor does not search (section 4.6), and whether real adopters' module paths hold
  an element `internal`.
- **V** The two fixtures of section 7.3 with methods that have type parameters, on the jobs of the
  1.26 release. The proofs of pull request 15 passed at `fc6ac5d` with the first,
  `deadexport-generic-methods` (Read, that run's result). No proofs job has run the second,
  `deadexport-generic-method-bodies`; its test ran and passed here under go1.27.5 and with gofloor's
  tests built by go1.26.0 (Run, the implementation of 2026-12-14).
- The read sample 7/7 on the canary is the spike's (A read each, the spike's judge searched each
  name); neither the drafter nor the independent judge read the seven again. Trial 5's record was
  overwritten; the judge repeated the wide form with its own implementation and got the same 5 of 7
  (Run, judge, T4), and the drafter's own code of that form is not kept.
- Whether code that makes a zero value of a type the API only accepts exists in real modules: a
  method that the narrow form reports although another module can reach it (D4) was shown on a
  fixture (Run, reader) and not sought elsewhere.
- The four fixtures not loaded in trial 11, `compromised` and `vulnerabilities` among them: what
  `deadexport` says there is not tried. Each of those two holds one package that is neither `main`
  nor internal, so nothing in them is judged (Read, the review of 2026-12-12).
- The generator case: the floor itself was not run on the deletion (trial 9 ran the Go command
  only).
- A plugin's exported functions, looked up by name through `plugin.Lookup`; `//go:linkname` to a
  variable; an assembly reference from another module's package.
- A function whose value the API hands out, in a module with no test and no `reflect` (section
  4.6): whether real modules have one was not sought, nor whether real code uses the paths that
  the review of 2026-12-12 added to section 4.2, item 3.
- That the scan of import blocks of section 6.3 finds every importer: only the prototype's `-api`
  flag was tried (trial 2), not a scan.
- That the findings never change between runs of the same code: two runs agreed (trial 4); the
  source was not read for it.
- That a CI runner has a C compiler, so that `test` catches the wrong fix of the `"C"` case: tried
  on this host only (trial 9).
- That x/tools keeps releasing versions whose `go` line is the older supported Go release: read in
  v0.53.0's `go.mod` only, not in any policy of x/tools. How often x/tools tags a version was not
  counted.
- deadcode's telemetry child process: read in the source; none was seen after one run (trial 19).
- That the checksum database catches a changed hash under `go install <package>@<version>`: Go's
  documented behaviour, not run; that the module's own `go.sum` is not read was run by the reader
  (D3).
- The time to a passing check on a clean machine, and the duration of the proofs on each host, with
  the program: the numbers that the 0.1 design's section 9.6 compares between releases; not measured
  (D13).
- Whether any of the canary's 7 findings is also a finding of `crap` there (D12).
- rollproof's `main` today against the snapshot `1f30fae`: not compared.
- The judge's addition 2 to D8, naming in a finding a file outside the build that mentions the
  function: not tried (section 11).
- The size of the spike's evidence: all 7 true findings are in one repository; rollproof and gofloor
  hold none, which shows no false finding on code held under the floor and is no second read sample
  (the spike's judge's words).
- That the program's loads need no download once gofloor's fetch has run: true of golangci-lint,
  which loads the same way, and not tried for the program.
- That golangci-lint logs nothing for `//nolint:deadexport` in a file with no other issue: run for
  `uncalled` and `deadcode` only (trial 12).
