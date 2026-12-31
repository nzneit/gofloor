# gofloor: design

Date: 2026-11-18.

Status: the design below was agreed in conversation on 2026-11-18, in two passes. First the
maintainer answered eighteen questions about goals and constraints, one at a time (section 2).
Then the design was presented in eight parts, each approved in turn (sections 4 to 13 here). The
same day it was reviewed by eight automated first-pass reviewers and one validating reviewer. The
maintainer then ruled on the points that changed an approved decision. Four beliefs that the text
still rested on were then tried by experiment or checked against sources. Three were false in
part, and the text is corrected (sections 6.2, 6.4 and 8, with the trials in section 16). After
those changes one more reader checked the text against itself, another checked its new
statements of fact against the trials' records, and a further round of trials tried most of the
statements that had no evidence; the others were reworded or are marked as not tried. A last
check of those corrections followed. A third round of trials then tried the fetch, a toolchain
download and osv-scanner's other exit codes. A fourth round tried git over HTTPS and SSH, crafted
module zips, more toolchain cases and osv-scanner's reading of the archive; after it the
maintainer chose that gofloor reads the `MAL-` reports itself, without osv-scanner (section 6.4).
Mercurial, Subversion and Fossil with the tool installed, Git LFS, a hostile git server at the
protocol level, crafted module zips served by a proxy over HTTP, an organization's own proxy,
macOS and Windows remain not tried. The text below states the design as ruled, and the end of
section 2 records the rulings that amend its points. On 2026-11-19, after further readers checked
the text against itself, the maintainer approved the written design (section 2). No other person
has reviewed it. On 2026-11-19 the core and the checks `tidy`, `build` and `test` were built. The
build needed decisions that the text did not hold; the maintainer confirmed all but one of them on
2026-11-20, and the text states those (end of section 2). The maintainer chose the one left, how
tests that the race detector or cgo leave out are treated, on 2026-11-20 too, with the parts that
go with it (end of section 2), and that was built the same day; its tests have run on linux/amd64
only. On 2026-11-20 the check `compromised` was built too. Its build needed decisions that the text
did not hold; the maintainer confirmed them that day, and the text states them (end of section 2).
Its tests have run on linux/amd64, under go1.27.3 and go1.26.0, and not on macOS, Windows or an
arm64 host; on 2026-11-27 the job `floor` of gofloor's own workflow reached the real database, the
real archive and its server, and the job `live` the public archive. On 2026-11-22 the escape of
section 7, rule 11 was built into the one place that writes every line, as the maintainer chose on
2026-11-21 (end of section 2); its tests have run on linux/amd64 under go1.27.3 and go1.26.0. On
2026-11-22 and 2026-11-23 the pinned tools, the checks `lint` and `vulnerabilities`, the
suppressions with their count, and the command `fix` were built. The build needed decisions that the
text did not hold; the maintainer confirmed them on 2026-11-22, and two variables of a tool's run on
2026-11-24, and the text states them (end of section 2). Their tests have run on linux/amd64 under
go1.27.3 and go1.26.0, with the two tools built from the machine's module cache and no network, and
not on macOS, Windows or an arm64 host; on 2026-11-27 two tests behind the tag `evidence` reached
the real database and the public archive, and the two behind `live` the public archive and the
module proxy. On 2026-11-27 the cap on a build line's tags, `init`, a row's evidence and the
readable ledger document (section 9.2) were built, as the maintainer confirmed the decisions the
text did not hold, and the text states them (end of section 2). Their tests have run on linux/amd64,
darwin/arm64 and windows/amd64. The release is not built, and the repository is not public. On
2026-11-29 0.1 was released at the tag `v0.1.0`, where this text as released stays readable. On
2026-11-30 the check `crap` was built, as `docs/specs/2026-11-29-crap-check-design.md` designs it,
amending this text at the places its section 9 lists (end of section 2); its tests have run on
linux/amd64 only, and its release waits for rollproof's adoption and the maintainer's decision
(that design, section 8). Later that day the maintainer made two decisions, which the end of section
2 records. The maintainer gave that release the number 0.2, which moved the versions of the roadmap
by one. The maintainer also confirmed one more variable of every Go command gofloor runs, `PWD`, set
to the folder the command runs in. After that, the job `proofs` ran the whole suite, the tests of
`crap` among it, on linux/amd64, darwin/arm64 and windows/amd64, under go1.26.11 and go1.27.4, and
the job `floor` passed, with `crap` among gofloor's own checks. On 2026-12-01 gofloor's adoption of
itself was built, as `docs/specs/2026-11-30-own-adoption-design.md` designs it, amending this text
at the places its section 8 lists (end of section 2). The release that holds `crap` had been tagged
`v0.2.0` on 2026-11-30 at the maintainer's word, before rollproof's adoption and with no evidence
pack before it; rollproof adopted it on 2026-12-01. On 2026-12-13 the check `deadexport` was built,
as `docs/specs/2026-12-09-dead-exports-design.md` designs it, amending this text at the places its
section 9 lists (end of section 2); its tests have run on linux/amd64, darwin/arm64 and
windows/amd64, under go1.26.11 and go1.27.4, and its release, a minor, waits for its evidence pack
and the maintainer's approval (that design, section 8). On 2026-12-29 the maintainer agreed texts
for section 13 that rollproof's adoption called for, decided from rollproof's numbers that the row
`crap` stays, and had `test` named as one more check whose answer can change while the code does not
(end of section 2). The same day `check` was made to run again under a newer Go, as
`docs/specs/2026-12-29-newer-go-design.md` designs it, amending this text at the places its section
8 lists (end of section 2). On 2026-12-30 the maintainer gave the release that holds both the number
0.3, which moved the roadmap by one again: version 0.4 is the template for new projects, and version
0.5 is the first real upgrade. On 2026-12-31 the maintainer counted rollproof's move to `v0.3.0` as
the first of its two upgrades of section 13.4, and 0.5 is now called the first upgrade that brings
findings (end of section 2).

`gofloor` is a working name for the repository and the module. `floor` is the working name of the
command. Until version 1 only the maintainer's own projects pin it, so a rename stays cheap.

Every measurement in this document was made on 2026-11-18 on one Linux machine with 16 cores, with
the tool versions that section 3 names, and, for the trials recorded in sections 14 and 16, on the
dates and with the Go toolchains named there. The raw outputs were in a session scratch folder and
are not kept. Measure again before relying on one.

## 1. Purpose

gofloor is a quality floor for Go projects: one command that a person, a coding agent and CI all
run, which accepts a commit or refuses it, and says in plain text what to change.

The goal is a mechanical floor under code that agents write. A change that breaks a rule the
tools can check is refused before a reviewer spends attention on it. Two things follow from that
goal and are not goals of their own: a new project starts with build, test and quality checks
already in place, and every project that uses gofloor is checked in the same way.

gofloor is not a supported product. The repository will be public and readable, with no promise of
support to anyone. At version 1 it may become the maintainer's organization's template for new Go
codebases; nothing in this design may rule that out, and nothing organization-specific is ever put
in this repository.

Three words are used with one meaning each throughout:

- **Adopter**: a repository that pins a gofloor version and runs it.
- **Author**: whoever writes a change in an adopter, a person or a coding agent.
- **Maintainer**: the person who owns gofloor and decides what is in it.

## 2. Decisions that shaped the design

Each point is the maintainer's answer to one question, in the order asked. The wording is the
design's; the decisions are the maintainer's.

1. **Goal.** A mechanical floor under code that agents write. Fast bootstrap and consistency are
   consequences. A supported public product is not a goal.
2. **Authors served, in order.** First the literal author: a coding agent, or a junior engineer
   who follows instructions without knowing the reasons. That author gets one command with a
   deterministic result, and every failure names the file and line, the rule, the reason and the
   fix. Second the author under pressure, who looks for the shortest way past a check: every
   bypass must show in the diff with a written reason, and nothing is skipped silently. The
   senior engineer who wants to tune the rule set to taste is left out for now.
3. **Adopters and scale.** Three rings. Now: rollproof and one new project, both the
   maintainer's. Next: every new Go project the maintainer starts. At version 1: tens of
   organization repositories owned by teams the maintainer cannot reach into (hundreds only after
   several years). Updating adopters by hand is ruled out from the start, because the outer ring
   cannot work that way. `github/gh-actions-lock` is a canary: gofloor is run against it to
   measure noise, and it is never changed. Version 1 is declared on evidence: rollproof and one
   new project have each taken two gofloor upgrades without hand repair.
4. **Upkeep.** About two hours a month of the maintainer's attention. An agent prepares each
   upgrade with its evidence, and the maintainer approves or rejects. Upgrades are pulled by the
   adopter, never pushed. gofloor moves at most once a quarter, plus when a Go release or a tool
   fix requires it. Three months without attention must break nothing: every adopter keeps
   passing at its pinned version. What a tool costs to keep is recorded, and a tool that costs
   more than its share twice in a row is reviewed for removal.
5. **Onboarding a new project.** The prerequisites are Go and git and nothing else: no Make, no
   container engine, no other language runtime, no account, no administrator rights. Hosts vary
   (macOS and Linux machines with sudo, Windows machines with and without administrator rights),
   so the design serves the least privileged one. Three steps lead to a passing check, within
   five minutes on a fresh machine. Onboarding asks for no decisions. One README page and one
   instruction file are all there is to read. The workflow comes with it.
6. **Bringing in an existing project.** The check always covers the whole repository; there is no
   mode that checks only changed lines. A project comes in by clearing its findings: one
   mechanical commit of what the tools fix themselves, then fixes by hand or suppressions with a
   written reason. A file that lists exempted old findings is not built until an upgrade shows it
   is needed.
7. **Vulnerabilities.** A check whose answer changes while the code does not is allowed to turn a
   repository red, as the one exception to point 4. How fast and how wide depends on the
   environment (point 8). A vulnerability with no published fix does not block. A dependency that
   is known to be malicious is a different case: such a build must not be promoted, so it fails
   at once. A scheduled run on the default branch tells a quiet repository about a new advisory.
8. **Tuning.** Policy values (how fast, how wide, how often) are tunable through named profiles.
   The rule set is not tunable. A value looser than its profile needs a written reason. A dial is
   added only when a real adopter needs a different value. Severity waits, because the Go
   vulnerability database carries none. An organization-wide profile comes later, and the
   settings must not prevent it.
9. **Scope of the first version.** gofloor gives a verdict for a commit. In: Go code quality,
   "it compiles", and the few files those need. Out: release and promotion, files that are not
   Go, conventions for layout and logging, coverage thresholds, and linting of workflows the
   adopter writes. Mutation testing and fuzzing are opt-ins for later.
10. **How a tool gets in and stays.** Section 9 holds the rule. The maintainer decides on the
    evidence. nilaway and gosec stay candidates; the survey's verdict on them rested on too small
    a sample.
11. **Outcomes.** Pass, fail, or a named gap (a check that this host cannot run in full). There is
    no advisory tier. The one warning is a vulnerability inside its grace period, printed with
    the day it becomes a failure.
12. **Versions.** One number covers everything. Section 11 holds the promises. No backports. The
    two most recent Go releases are supported. Before version 1 the number is 0.x and anything
    may change.
13. **Home.** A separate public repository under the maintainer's account, licensed Apache-2.0.
    Publishing it needs the maintainer's explicit word.
14. **Hosts.** Authors work on Linux, macOS and Windows. Adopters' CI is always Linux. gofloor's
    own repository tests itself on all three. A run on a Windows machine without administrator
    rights waits until every other condition for version 1 is met.
15. **Order.** Version 0.1 is the floor on rollproof, with both profiles. The opt-ins wait.
    Version 0.2 is the template for new projects. Version 0.3 is the first real upgrade.
16. **Where the check is enforced.** An instruction file for the author and CI for everyone. No
    git hook in 0.1. One plain-text output.
17. **Layers.** An organization or a platform may later add rules and checks on top of the floor,
    and may never remove or loosen one. Layers live outside this repository. They are not built
    in 0.1, and 0.1 must not close them off.
18. **Network.** What gofloor builds and runs is fetched by the Go command with the machine's own
    Go settings. No release binaries are downloaded. gofloor has no telemetry and sends nothing
    of its own. How the organization's machines reach Go modules is unknown for now.

Later decisions amend these points. During the design the maintainer accepted one more place the
tool writes, the user's cache folder (section 8). After the review the maintainer ruled on three
points:

- **Point 8.** The third dial, how often the scan runs, moved out of the tool and into the
  schedule line of the adopter's workflow (sections 6.1 and 10), so that the reason rule of
  point 8 covers the two dials the tool applies.
- **Point 12.** The supported Go releases are the two most recent that every pinned tool passes
  the proofs with. Support for a new Go release starts when that is so; until then the two
  releases before it stay supported (section 11).
- **Point 18.** Its first record did not count govulncheck's own read of the Go vulnerability
  database, which does not go through the Go command. The maintainer accepted that read, and one
  more download, of a public advisory archive, so that the check for malicious modules can run
  without sending the dependency list to a public service (section 6). So two things are read
  outside the Go command, and section 12 lists what each reveals. After the ruling on toolchains
  (section 8, mechanic 2) gofloor sets `GOTOOLCHAIN` itself, so the machine's settings it
  honours are those for fetching: the proxy, the checksum database and the private-module
  settings (section 8 says what gofloor sets itself and what passes through). For a toolchain
  those settings do not switch the checksum database off unless `GOPROXY` is one `file://` folder
  (apart from one exception for the proxy's own use, section 12): otherwise, with `GOSUMDB=off`,
  the Go command refused every toolchain but the host's own (section 12). Go toolchains are
  downloaded by the Go command; no release binary of a tool is.

After the trials of section 16 the maintainer added one rule to point 7: a dependency that is
known to be malicious also stops the tests, so that the check does not run its code on the
author's machine or on the CI runner (section 5, rule 12).

After a fourth round of trials the maintainer chose that gofloor reads the `MAL-` reports
itself, from the public archive, with the standard library only, and dropped osv-scanner.
osv-scanner skipped, with no message, a record that its schema binding did not accept, so a
`MAL-` report in such a record passed; and the earlier trials had already needed several
workarounds (section 16). So the only file that gofloor asks for itself is that public file
(section 12). This amends point 18: gofloor now makes requests of its own, for that public file
only, and still has no telemetry. Then the maintainer chose to check that each record is valid
JSON when gofloor matches and not in the reading, so that a bad record shows on every run, as
exit code 2 when no dependency fails, instead of keeping an old archive in use (section 6.4):
tentatively on 2026-11-18, and as final on 2026-11-19.

The maintainer then accepted which records that gofloor cannot read concern every module, and that a
member of the archive whose name does not end in `.json` is read like any other record
(section 6.4): "for now" on 2026-11-18, and without that limit on 2026-11-19. Failing closed lets
one bad record upstream give exit code 2 to every adopter on the same day, so the maintainer also
chose a way out: a setting in `floor.json`, with a written reason, under which two causes that keep
`compromised` from a verdict make it `unverified` on every run. One is that gofloor has no archive
and a refresh did not give it one; the other is a record that gofloor cannot read, or a value that
it does not know, that concerns the module. For the run's exit code the check then counts as a pass;
another check can still give 1 or 2. A dependency that a record gofloor can read covers still fails
(sections 6.3 and 6.4). Every message for such a cause names that setting. This amends point 11: a
passing run can also show a check that the adopter let go unverified. The setting is added before
any adopter needed it, unlike a dial under point 8, because this need reaches every adopter at once
and cannot wait for a release. A flag for one run was weighed and turned down. The exit code of a
local run decides nothing, since there is no git hook. In CI a flag needs a commit to the workflow,
as the setting needs one to `floor.json`, but it carries no reason. And the author under pressure
would be the one most likely to type it.

On 2026-11-19 the maintainer accepted the 24 choices put to the maintainer that day, among them:
each tool built under one exact toolchain, and each module's toolchain probed before the first check
(section 8); a failed refresh of the OSV archive leaving the archive on disk in use (section 6.4);
the clock for a standard-library finding (section 6.2); rule 12 as written, with one more line in
the message for code that already ran (sections 5 and 6.4); the toolchains of the proofs (section
9.4), and a release refused by its minor line only (section 14, point 11); cgo in the test run, and
`build` never starting a test binary (section 5); the skipped folders that the output lists (section
5, rule 7); the instruction file's line for a run with no `Result:` line (section 10); a refresh at
most once a day (section 14, point 8); naming the canary and publishing its counts (section 14,
point 4); the reading and matching choices, the note for a state file that cannot be written, and no
lock (sections 6.4 and 14, point 13); and the scope of the archive's way out, with no end date and
an empty `reason` in the lines to copy (section 6.4). Later that day the maintainer accepted eight
more choices: valid JSON checked at matching; the readings of which records gofloor cannot read
concern every module and of members whose names do not end in `.json`, as one choice; no bound on
how old the archive may grow (section 14, point 8); points 6, 9 and 10 of section 14; that both the
`go` line and the toolchain gofloor sets are judged (section 14, point 11); and that the canary's
size, run times and memory are published (section 14, point 4). The maintainer then approved the
written design. A last reader found that golangci-lint and gofloor could take different Go versions
from one `go.mod`, and the maintainer chose to refuse such a module (section 8, mechanic 2).

On 2026-11-20, after the core and the checks `tidy`, `build` and `test` were built, the maintainer
confirmed the decisions that the build had needed and the text did not hold: the Go environment
that gofloor sets (section 8); the fetch of the dependencies before the first check (sections 4.4
and 8, mechanic 2); the host gap for a run in which some packages build (sections 5, rule 6, and
5.1); the second refusal of section 8, mechanic 2, addressed to the repository's owners; the tags
left out of discovery (section 5, rule 3, and section 14, point 5); "no packages" decided per tag
set (section 5, rule 7); what counts as a finding of `build`, `tidy` and `test` (section 5, rule
10); and exit code 2 for a `go.mod` that cannot be read (section 4.4). The smaller rulings of the
build are written in where they apply.

Later on 2026-11-20 the maintainer chose how tests that the test run leaves out are treated, by
taking, on each of seven questions, the recommendation given with it. A second test run, without the
race detector and cgo, tests the packages where files differ (section 5, rule 13). Its trigger is
any file that the first run leaves out, not test files only (the same rule). The test run pins the
CPU level (section 8). Off the target, a single test file that does not build for the host counts in
the host gap (section 5, rule 6, and 5.1). The `test` line counts skipped tests (section 7, rule 9).
A test file behind `cgo && !race` is left as it is, with no third run (section 5, rule 13). The note
of section 5, rule 4 no longer names a tag that a test file only negates. The gap that the first
build gave packages that the race detector or cgo leave out, a named gap of its own (E20 in
`docs/plans/2026-11-19-plan-1-core/README.md`), is withdrawn. Tests that need cgo on a macOS host
with no C compiler are a named gap (5.1). The maintainer was shown this gap for a macOS host only,
for tests that need cgo; it is written as one rule for every host, so that the output does not
depend on the system's name. The maintainer was told of that widening and approved the plan that
carries it, `docs/plans/2026-11-20-plan-1b-left-out-tests.md`, on 2026-11-20.

Later on 2026-11-20, after the check `compromised` was built, the maintainer confirmed the
decisions that its build had needed and the text did not hold: a part of its own, `osv`, for the
OSV archive (section 8); the daily refresh counted from the last successful one, and nothing kept
between runs but that time (section 6.4, and section 14, points 8 and 13); a refresh, and no other
retry, for an archive that cannot be opened (section 6.4); the reading's own check of a stated
CRC-32 of 0, of an archive with no member and of its limits (section 6.4); the readings of a
record that the text did not fix, of a key given more than once, of an entry whose `ranges` and
`versions` are empty, and of an unknown value in the same record as an entry that covers the
dependency (section 6.4, Failing closed); a version in `go.mod` that is not SemVer 2.0.0 (section
6.4, The matching); the text of what a report covers, and the advice for a replacement (section
6.4, Message); an archive that fails the reading while the server holds the same file, the
message for an archive that cannot be opened or fails the reading, which does not name the
setting, and the way out under the check of each module (section 6.4); the proxy printed as its
scheme, host and port (section 6.4, The requests); the line of `go.mod` that a finding points at,
and one more line for an indirect requirement (section 7, rule 5); text from outside gofloor printed
escaped (section 7, rule 11); what a `reason` must hold (section 6.3); a cache folder that is
absolute and private (section 8); which `replace` applies (section 14, point 20); and when a proof
that resolves the fixture's dependency skips (section 9.3). At the maintainer's choice the way out's
sentence on the tests was changed (section 7, the third example), because the old one, that the
tests ran anyway, was not true in a run that did not run the tests. On 2026-11-21 the maintainer
confirmed that the shuffle seed's error and the fetch's own error are escaped too. The smaller
rulings of the build are written in where they apply. On 2026-11-21 the maintainer also chose one
escape for every line of the output, where `report` writes it, with a tab kept and Go's
`strconv.IsPrint` as the rule, and accepted its cost, that characters of other scripts which
`IsPrint` refuses print escaped (section 7, rule 11); it was built on 2026-11-22. On 2026-11-22 the
maintainer answered three more points: what a tool's build takes from the environment (section 14,
point 22); the limits of the archive's requests, accepted "for now" (section 6.4, The requests); and
the correction of older wording.

Later on 2026-11-22 the maintainer confirmed the decisions that the build of the pinned tools, the
checks `lint` and `vulnerabilities`, the suppressions and their count, and the command `fix` needed
and the text did not hold: a table of tools, and a row that names its tool (section 9.2); where a
tool lives, and its build beside its final name, renamed into
place with no lock (section 8, mechanic 1, and section 14, point 13); the environment of a tool's
build and of its run (section 8); `nolintlint` at its defaults for a suppression that matches
nothing (section 9.5), and the texts of the 33 rows the build added, held in the ledger file
(section 9.2) as section 9.1, point 5 asks; a part of its own, `suppress`, for the comments that
silence a rule (section 8); the one form of a suppression, what a suppression is, a suppression on a
line of its own, a suppression that reaches the next line, the comments that silence a rule, and
what a suppression under several tag sets matches (section 7, rules 6 and 7, and section 14, point
6); generated files left out of `lint` and counted on its line (section 7, rule 1, and section 14,
point 18); golangci-lint's path mode (section 14, point 7); the count on every run, which a file it
cannot read stops (section 7, rule 7); the Go database's gap told by its address and its message, an
advisory whose publication date gofloor cannot read, advisories against the Go command, the call
that only a test file of the package itself makes, and no time limit on govulncheck (section 6.2); a
standard-library fix that is not a stable release (section 6.2, rules 2 and 4); the failing
advisories as one group of the row `vulnerabilities`, and that row's location line (section 7, rules
5 and 11); the gap provoked with the database's real address made unreachable through a local proxy
(section 9.3); a run with no cache folder, and where the configuration and golangci-lint's cache are
written (sections 4.4 and 8); the rows that report almost the same case as another, each alone on a
narrow one (section 9.1, point 3); the tool's build without `-trimpath` (section 8, mechanic 2); and
`fix`'s repair, which is a tidy module file and formatting and no lint rule's own fix, and its
output (section 4.2; section 10 gives the instruction file's sentence). The smaller rulings of the
build are written in where they apply. On 2026-11-24 the maintainer confirmed two more variables of
a tool's run, `GOROOT`, set to the module's toolchain's folder, and `PWD`, set to the module's
folder; section 8 is the place that states them.

On 2026-11-27 the maintainer confirmed the decisions that the build of the cap on a build line's
tags, `init` and its files, gofloor's workflows, a row's evidence and its document, the evidence
tests, the README and the licence file needed and the text did not hold: that a build line names at
most 16 discovered tags, and that a longer line is an error of the module's discovery and the run
gives exit code 2 (section 5, rule 3); that gofloor's `go.mod` names `toolchain go1.27.4`
(section 8, mechanic 2, and section 9.4); that the findings that `fix` leaves are fixed by hand,
with two suppressions and no loosened setting (section 9.4, and section 2, point 8); that the
repository carries the `floor.json` of profile `strict` at its root (section 9.4, and section 5,
rule 7); that a test serves gofloor's own tree from a proxy folder and pins it with `go get -tool`
(section 4.1; section 13.2, step 1; section 9.2); that the workflow's text is as section 10 gives it
(section 10; section 6.1; section 8); that the last line before the result names the setting that
makes the job `floor` required (section 10); that a row's evidence, its document and the two tests
that hold them are built (section 9.2; section 9.1, point 4); that gofloor's
`.github/dependabot.yml` is the text `init` writes, and that a test holds it, `.gitattributes` and
`floor.json` equal to the texts `init` writes (section 14, points 1 and 2; section 4.5); that the
runners are pinned to `ubuntu-24.04`, `macos-15` and `windows-2022`, the three systems of
section 9.4; that gofloor's own check runs on Linux only, and the proofs run the suite on the three
systems (section 9.4; section 9.3); that two tests behind the tag `live` reach the real sources in a
job of their own, and that the job `floor`'s own check reaches the real database and the real
archive (section 6.4, Fixture; section 9.3; section 14, point 10); that a short temporary folder
holds the socket subtest, that the name `CI` is read without case on Windows, and that a test runs a
toolchain by the name of a link (section 5, rule 6; section 4.4; section 9.4); that the README and
the licence file are written with the first code (section 14, point 17; section 8; section 13.3);
that five tests behind the tag `evidence` print the numbers of a release and change no file
(section 9.6; section 9.1, point 4; section 11, point 3); that the evidence tests measure the canary
on the maintainer's machine, from a local copy at a pinned commit, and copy nothing of it
(section 14, point 4); that the sentences the build needed are written in their places (the places
its seventeen sentences name); and that the ledger and its document name the first adopter and the
canary, `rollproof` and `github/gh-actions-lock`, by those names (section 9.1, point 4; section 14,
point 4). The smaller rulings of the build are written in where they apply.

On 2026-11-30 the check `crap` was built, as `docs/specs/2026-11-29-crap-check-design.md` designs it
(called the crap design here), which the maintainer approved on 2026-11-29. It amends six points.
Points 2 and 7: `crap` is one more check whose answer can change while the code does not, since a
function whose path depends on map order, scheduling, the time or randomness can run a different
number of statements on each run (the crap design, section 4.6 and trial 24); the maintainer
accepted that (its section 2, ruling 5). Point 6, where it says the whole repository is always
covered: the check still covers every module, but `floor.json` can exempt a folder from `crap`; that
is looser than the file of exempted old findings, which freezes old findings, where an exempt folder
also takes in every new function (its section 5.4). Point 8, where it says the rule set is not
tunable: `crap.exempt` is a setting with a reason that moves what one rule judges, added because the
first adopter needs it; the limit of 30 is not a dial. Point 9: a coverage threshold for a project
stays out, and a function's own score, which rests on its coverage, now gates. Point 11: a passing
run can also list the folders that `floor.json` exempts from `crap`.

On 2026-11-30 the maintainer gave the release that holds the check `crap` the number 0.2. It amends
point 15: version 0.2 is that release, version 0.3 is the template for new projects, and version 0.4
is the first real upgrade.

On 2026-11-30 the maintainer confirmed one more variable of every Go command gofloor runs, `PWD`,
set to the folder the command runs in; section 8 is the place that states it.

On 2026-12-01 gofloor's adoption of itself was built, as
`docs/specs/2026-11-30-own-adoption-design.md` designs it (called the own adoption design here); the
maintainer agreed that design in conversation on 2026-11-30 and on 2026-12-01 ruled on the ten
points that its writing decided. gofloor's `go.mod` names `floor` as a tool, its repository holds
`AGENTS.md` and the `CLAUDE.md` that imports it, and its `floor.yml` is the workflow that
`init --profile strict` writes, byte for byte, with the job `live` in a `live.yml` of its own
(sections 9.4 and 10). It amends the decision of 2026-11-27 that the runners are pinned: the job
`floor` runs on `ubuntu-latest`, as the workflow `init` writes, and the proofs and the job `live`
stay on the pinned systems. gofloor pins no version of itself, so it is still no adopter in the
sense of section 1.

On 2026-12-13 the check `deadexport` was built, as `docs/specs/2026-12-09-dead-exports-design.md`
designs it (called the deadexport design here), which the maintainer approved on 2026-12-12. It
refuses an exported function or method that only its module can call and that none of that module's
programs, tests or exported API reaches (the deadexport design, section 1). Its
analysis is a program of gofloor's own on golang.org/x/tools v0.53.0, whose source gofloor's module
embeds as data under `testdata`; gofloor writes that source into its cache folder and builds it
there with the Go command, so gofloor's own module stays on the standard library (section 4.1).
Point 18 holds: the program is no release binary, the Go command fetches its modules, and it has no
telemetry (the deadexport design, section 6.1).

The maintainer accepted D1 to D10 of that design on 2026-12-11 as the judge recommended them,
amended, and D11, D13, D14 and D15 the same day as the design recommended them; for D12 the
maintainer chose the alternative. D1: the rule, its check and its suppression are one word,
`deadexport`, suppressed with `//nolint:deadexport // <reason>` (the deadexport design, section
5.3). D2: it is an eighth check of its own, right after `lint` and so before `crap`, so that the
author meets "delete it" first (its section 5.4). D3: the tool is gofloor's own program on
golang.org/x/tools v0.53.0, its source kept in gofloor's module as embedded data under `testdata`
with its module files named `go.mod.txt` and `go.sum.txt`, on the judge's condition that the program
pass the floor by a test (its section 6.1). D4: a caller is a program; a test, benchmark, fuzz test
or example with an output line; the exported API of each package that is neither `main` nor
internal, in the narrow form, which counts the exported methods of the module's types whose values
that API hands out by a closed list of paths; an internal package that another module of the
repository imports; and a function that a `//go:linkname` directive or an assembly file names (its
section 4.2). On 2026-12-12 the maintainer amended D4: every exported type name of an API package,
an alias included, and a type argument of a generic type of the module, count as handed out. D5: the
analysis runs once for each tag set, and a finding is kept only when every set that compiles its
file reports it; D5 does not decide the rollproof hand-back's item G1 (its section 4.3). D6:
exported functions, and exported methods of any receiver type, are judged in a package under
`internal/` or named `main`, not in `testdata`, not in a generated file, and never a test,
benchmark, fuzz test or example function; on 2026-12-12 the maintainer ruled that "under
`internal/`" is the internal test of the deadexport design's section 4.1. D7: a module that nothing
can call into, in which no tag set has a root, is `FAIL`, with each judged function as a finding and
a note that says so (its section 5.5); on 2026-12-12 the words of its aside were aligned with the
deadexport design's section 4.6, the choice unchanged. D8: the Fix line says when to suppress
instead of deleting: when only a build that this floor does not make calls the function (its section
5.2). D9: the instruction file that `init` writes gains no item (its section 9). D10: the release
that holds the check is a minor that does not wait for rollproof's adoption; its evidence pack and
the maintainer's approval gate it, as for any minor (its section 8). D11: the program is held under
the floor as a real nested module of gofloor's repository, `deadexport/`, which gofloor's own floor
checks, and a test holds the copy that gofloor embeds equal to it (its section 6.1). D12: `crap`
judges every function as before, with no hand-off from `deadexport`, since the maintainer does not
want to build and keep a hand-off between checks (its section 4.6). D13: the check's run time is
accepted and stated in the evidence pack as any check's (its section 8). D14: an upgrade with no
finding counts toward section 13.4, whatever the release's number, a release numbered before 0.4
included, and the evidence pack records that it had no finding; the maintainer confirmed this the
same day (its section 8). D15: an internal package that another module of the repository imports is
API as a whole (its section 4.2, item 4).

On 2026-12-29 the maintainer agreed texts for section 13, from those that rollproof's adoption
called for. rollproof moved to a repository of its own on 2026-11-27, so 13.1 no longer counts a
module below its git root among its needs, 13.2 says that `init` writes or skips rollproof's files
at its root and that the plan for the adoption is rollproof's own, and row 4 of 13.3 names the word
that the adoption needed. By 13.2 a rule that mostly earned suppressions on rollproof is now weighed
at each release by section 9.1, and no longer before 0.1 ships, since 0.1 was released on
2026-11-29, before rollproof adopted; rows 4 and 5 of 13.3 keep the order that was planned.

The release that holds the check `crap` was tagged `v0.2.0` on 2026-11-30, at the maintainer's word,
before rollproof adopted it, where the crap design's section 2, ruling 6 had the release wait for
rollproof; rollproof adopted it on 2026-12-01, in its pull request 5, merged as `b99fdba`. No
evidence pack came before that tag, where section 9.6 makes a release an evidence pack that the
maintainer approves, and section 11, point 3 has every minor ship its numbers. The pack,
`docs/evidence/0.2.md`, was written on 2026-12-29 from the numbers that existed then, those of
rollproof's adoption among them. The evidence tests are to run at `v0.2.0` in the sitting that
measures the next release: that fills the cells that wait for those tests, not those that wait for
the maintainer's time or for a clean machine, and gives the next pack the numbers of a previous
release. The maintainer ruled that an approval of the 0.2 pack, given after its tag, accepts its
record and does not reopen the tag. From the next release on the pack comes before the tag, as
section 9.6 and D10 of the deadexport design have it. From rollproof's numbers the maintainer
decided on 2026-12-29 that the row `crap` stays as it is.

The same day the maintainer weighed the three rules that mostly earned suppressions on rollproof,
`unused`, `nilerr` and `errcheck`, and removed none. The findings of `unused` there all came from a
tag set that does not compile the caller, which is a fault of how the findings of the tag sets are
joined (section 5, rule 3) and not of the rule. For `errcheck`, two exclusions are to be measured
for the evidence pack of the next release: prints to any writer, and clean-up calls. An error
assigned to the blank name (`_ =`) stays unreported by `errcheck`, as today. The maintainer agreed
three candidates, each to get a design of its own: that `unused` reports only what every tag set
that compiles the file reports, as `deadexport` does; that gofloor gives gofumpt the module's own
path; and that `crap` prints Go's own output for a test that failed in its measuring run. The first,
with any change to how a `//nolint:unused` is judged, is not for the next release, so that release
does not hold the second half of G1, which D10 of the deadexport design names as what would make
rollproof's upgrade more than the version line.

Naming `test` in section 5, rule 11, in section 10 and in section 11, point 4, also on 2026-12-29,
amends points 2 and 7 once more, as the paragraph of 2026-11-30 did for `crap`: the seed of rule 11
fixes the order of the tests and not their outcome, so a test with a data race, or one whose result
depends on scheduling or the time, can fail on one run of the same code and pass on the next, as
rollproof's adoption measured on 2026-11-29
(`docs/plans/2026-11-29-gofloor-adoption/measurements.md` in its repository, "The race").

On 2026-12-29 the maintainer ruled on issue 14, a floor that an older Go built and that cannot read
a module of a newer release: the full fix, in the next minor release, with an edit of the crap
design where it needs one. gofloor compares the Go that built it with the toolchain of each module.
For a module of a newer release it has the Go command build it again, and that build does the whole
run of `check` (section 8, mechanic 7). The maintainer's word on the decisions stands in
`docs/specs/2026-12-29-newer-go-design.md` (called the newer-go design here), which amends this text
at the places its section 8 lists.

On 2026-12-30 the maintainer gave the release that holds the check `deadexport` and the second build
of gofloor (section 8, mechanic 7) the number 0.3. It amends point 15 once more, as the number 0.2
did: version 0.3 is that release, version 0.4 is the template for new projects, and version 0.5 is
the first real upgrade. Its evidence pack, `docs/evidence/0.3.md`, comes before its tag. The same
sitting measured `v0.2.0`, which fills the cells of `docs/evidence/0.2.md` that waited for the
evidence tests.

On 2026-12-31 the maintainer counted rollproof's move from `v0.2.0` to `v0.3.0` as the first of its
two upgrades under section 13.4. It is rollproof's pull request 61, merged as `fce9cc3` on
2026-12-31 at 04:30 UTC. It changed the version line in `go.mod` and gofloor's two checksums in
`go.sum`, all written by `go get -tool` and `go tool floor fix`, and nothing by hand. It had no
finding, so it counts by D14 of the deadexport design and tested little of "without hand repair". It
did test the first build of the analysis program on an adopter's hosted runner
(`docs/evidence/0.3.md`, "Version changes"). Since an upgrade has counted before 0.5, version 0.5 is
now called the first upgrade that brings findings, which is what section 11 has it for. That amends
point 15 once more.

A limit stated plainly: "loosening needs a written reason" makes a bypass visible, not
impossible. An agent can always write a reason. Judging the reason stays with review.

## 3. Background

On 2026-11-18 thirteen candidate tools were run against a snapshot of rollproof at commit
`75570bb`, a Go command-line tool of about 27,700 lines in two modules. Its CI then ran `go vet`,
`go test` and a check that the binary is static. Versions used: Go 1.27.3, golangci-lint 2.15.0,
govulncheck 1.10.0. osv-scanner 2.7.1 was tried later the same day for the `compromised` check,
is not one of the thirteen, and was then dropped for gofloor's own reading (section 6.4).

What the survey found:

- **CI compiled less than it seemed.** Seven files behind the build tags `cluster` and `e2e` were
  never compiled on a pull request, and the second module had no pull-request check.
- **The vulnerability scan had real findings.** Seven reachable vulnerabilities: five in
  `golang.org/x/net` v0.57.0 whose advisories were 40 days old, one in `klauspost/compress`
  (12 days), one in the standard library (7 days). The module file was written that week, so a
  version known to be vulnerable for a month had just been pinned.
- **The linter found no live defect.** With golangci-lint's five default rule sets, 27 more and
  two formatters, it reported 265 findings, 111 of which it can fix itself, in 5 seconds. The
  bug-class findings were read: one harmless dead store, the rest deliberate. Its value on
  careful code is as a gate on what is written next.
- **Every rule set switched on is not usable.** 6,839 findings, 84% of them from eight layout and
  style rule sets.
- **Tests were clean** with the race detector (30 s against 28 s) and with shuffled order.
- **nilaway** gave 25 reports; the four that were read were invariants or false positives.
  **gosec** gave 102, all of a shape expected of a tool that starts processes and opens files.
  Neither sample was large enough for a verdict (section 2, point 10).
- **Clean or without true findings:** deadcode, actionlint, zizmor, typos, codespell.
- **go-licenses** found only permissive licences. **gocyclo** and **gocognit** were run and are
  not candidates: a complexity score is a convention, which is out of scope (section 2, point 9).
  gocyclo and gocognit stay out as tools. The ruling that a complexity score is a convention is
  amended: from 30 branches the check `crap` refuses a function whatever its tests, by the
  published CRAP formula and the maintainer's choice (the crap design, section 2, decision 1 and
  ruling 2).
- **Mutation testing** (gremlins) on the package that decides the verdict killed 72 mutants and
  left 5 alive. Three of the five were real gaps in the tests, and one was equivalent to the
  original code.

The same lint set on the canary, 51,856 lines written by others, gave 332 findings, 95 of them
fixable by the tool, in 3 seconds.

Costs measured the same day: building golangci-lint from source with an empty build cache took
105 CPU-seconds (10 s on that machine); govulncheck 5 more. A tool pinned through Go starts in
14 ms once built.

## 4. What the adopter touches

The common case: an author at the root of the module runs the check before committing and reads
what failed.

### 4.1 The pin

The adopter records the gofloor version in its own `go.mod`, as a tool:

```
go get -tool github.com/nzneit/gofloor/cmd/floor@v0.1.0
```

This adds two lines to `go.mod` (a `tool` line and one `require` line) and nothing else, which
holds only while gofloor has no dependencies of its own. That gives two rules for gofloor's
module:

- **It uses the standard library only.** Any dependency of gofloor would join the module graph of
  every adopter (tried with two HTTP client libraries, section 16).
- **Its module file names the older of the two supported Go releases.** When a stand-in tool
  declared Go 1.27, pinning it raised an adopter's `go 1.26` line to 1.27.

A tool that gofloor runs may need a newer Go than the adopter names, as its own module file
says. The Go command then downloads that toolchain to build the tool (section 8, mechanic 2).
The adopter's `go.mod` is not changed by this. With the two tools of 0.1 it does not arise for a
module of a supported release: golangci-lint 2.15.0 and govulncheck 1.10.0 declare `go 1.26.0`
(section 16). The analysis program of `deadexport`, which gofloor builds from its own embedded
source, names `go 1.26.0` too, which keeps it so (the deadexport design, section 6.1).

An upgrade is the same command with a newer version, or a change to the `require` line, which a
dependency bot is expected to propose (section 14, point 1). There is no second step.

### 4.2 The commands

```
go tool floor check [check ...]
go tool floor fix
go tool floor init [--profile strict]
```

- `check` runs the floor (section 5). With names of checks it runs only those, in the order of
  section 5 whatever order they are named in. A named check that needs compiled code (`lint`,
  `vulnerabilities`, `test`) runs `build` before it. A named `test` also runs `compromised`
  before it, so that naming one check does not run a compromised dependency's code (section 5,
  rule 12). A named `crap` runs `compromised`, `build` and `test` before it (the crap design,
  section 5.5). A named `deadexport` runs `build` before it (the deadexport design, section 5.4).
  An unknown check name or flag is exit code 2 and prints the valid names and
  `Result: ERROR (<the cause>)`, with the unknown word quoted and escaped as Go quotes a string,
  so that an argument cannot forge a `Result:` line.
- `fix` applies what is safe to apply: a tidy module file and formatting. It applies no lint
  rule's own fix. It works in every module of section 5, rule 7. It exits 0 when every fix ran
  and 2 when one could not; what remains is for `check`. Its output is the header, one summary
  line for each module and check that has a fix, what each fix printed, the skipped folders, and
  `Result: DONE` when every fix ran, or `Result: ERROR (<checks>)` when one could not.
- `init` writes the starting files once (section 10). It writes each file only when no file and no
  link is at its path, and skips the file that is there with a line that says so; a folder at the
  path is a file it could not write, which is one line and exit code 2 while the other files are
  written. It prints what it skipped and what to add by hand. It takes no argument but
  `--profile strict`.

The root module is the module that holds the directory the command is run in. The command works
from that module's root, so it gives the same result from any folder of the module. From a
folder of a nested module the Go command does not find the tool, because the pin lives only in
the root module. The command needs no git repository.

### 4.3 The settings file

`floor.json` at the module root is optional. With no file the profile is `standard`. Section 6
gives its content.

### 4.4 Exit codes

| Code | Meaning |
|---|---|
| 0 | Pass. On a run outside CI this includes named gaps, which the output lists. On every run it includes a check that `floor.json` lets go `unverified` (section 6.4), which the output also lists. Output with no `Result:` line did not come from gofloor (see below). |
| 1 | The code does not meet the floor. Output with no `Result:` line came from the Go command, or from a file that ran in its place, and not from gofloor (see below). |
| 2 | The check itself could not run: a tool crashed, a toolchain or a tool could not be had (with no cache folder, `lint`, `deadexport` and `vulnerabilities` could not run), a module's dependencies could not be fetched (section 8, mechanic 2), a module's `go.mod` cannot be read, the settings are invalid, a check name or flag is unknown, a tool printed something gofloor cannot read, the vulnerability database answered with an error or with data gofloor cannot read (section 6.2), the OSV archive in use cannot be opened or fails the reading, a record in it cannot be read or holds a value gofloor does not know in an entry that concerns the module while no dependency fails, a module's `go` line is below 1.17 or missing (section 6.4), a module's `go` line or toolchain is of a Go release this version was not proven with (section 14, point 11), a module's `toolchain` line is older than its `go` line or reads `default` (section 8, mechanic 2), a module is of a newer Go release than the Go that built gofloor, and gofloor could not run itself again under that release (section 8, mechanic 7), any `error` of `crap` (the crap design, section 5.6), any `error` of `deadexport` (the deadexport design, section 5.5), an entry of `crap.exempt` that is not accepted, on `check` and on `fix` (the crap design, section 5.4), or, in CI, a named gap. A failed refresh of the OSV archive is not one of these: the archive on disk stays in use, and with none it is a named gap (section 6.4). The author must not change code to fix this. A `go.mod` that cannot be read because its text is broken is the exception: what is wrong is in that file, and the output gives the place. When `floor.json` sets `compromised.allow_unverified` to `true`, two causes give `unverified` instead, on every run: gofloor has no archive and a refresh did not give it one, or a record that gofloor cannot read, or a value that it does not know, concerns the module (section 6.4). |

When outcomes differ within one run, the code is 1 if any check failed on the code; otherwise 2 if
any check could not run, or if, in CI, any check is a named gap; otherwise 0. A named gap outside CI
leaves the code at 0, and so does an `unverified` check, in CI too. So, that `go.mod` apart, code 2
is given only when nothing is known to be wrong with the code, and its instruction, do not change
code, is then true. A run with code 1 still lists the gaps, the `unverified` checks and the checks
that could not run, and the run after the fix gives code 2 while a check that could not run
remains, or, in CI, a gap. A `compromised` that fails while a record could not be read is listed
under `FAIL` only; the record is printed under the check, and the run after the fix gives code 2
while it remains, unless `floor.json` makes it `unverified` (section 6.4). A check that a failed
build stopped is part of the build's failure, and a `test` that a compromised dependency stopped is
part of that failure (section 5, rules 2 and 12). A `crap` that a failed `test` stopped is part of
that failure too (section 5, rule 14). Each is `not run`, and it never makes the code 2.

In CI a named gap gives exit code 2, because the remedy is in the runner and not in the code. The
exception is the archive's gap when `floor.json` makes it `unverified` (section 6.4). A run is in
CI when the environment variable `CI` is `true`, which GitHub Actions sets. The README says that a
CI system which does not set `CI` must set it for the check.

Some exit codes are not gofloor's. When the root module names a toolchain newer than the Go that
runs `go tool`, and the Go command cannot get it, the Go command exits with 1 before it starts
gofloor (section 8, mechanic 2). Its output then has no `Result:` line, which every run of
`check` prints (section 7, rule 2). The instruction file tells the author not to change code then
(section 10). A root module whose `go.mod` the Go command cannot parse stops the same way, with
the Go command's own message, exit code 1 and no `Result:` line (tried on 2026-11-20 with go1.27.3
on Linux; section 16); the message names the line of `go.mod` to repair. So through `go tool`,
gofloor's own report of a `go.mod` that cannot be read concerns nested modules. A limit: a file on
the `PATH` named after the root module's toolchain runs in its place, before the cache and before a
download, and the Go command checks nothing about it. Such a file runs instead of gofloor, and its
exit code is the run's, so a run can end with 0 and no `Result:` line (section 16). A machine whose
`PATH` holds a false Go binary is outside what gofloor can guard.

### 4.5 Nothing is owned

gofloor owns no file in the adopter's repository. The lint configuration, the tool versions and
the values of each profile's two dials stay inside the tool and move with its version. The files
that `init` writes belong to the adopter from then on. So there is nothing to drift and no step
that brings files back in line after an upgrade.

## 5. What `check` runs

Eight checks, in this order.

| Check | What it verifies | Runs |
|---|---|---|
| `tidy` | `go.mod` and `go.sum` hold exactly what the code needs | `go mod tidy -diff` |
| `compromised` | No dependency is a known malicious module | `go mod edit -json`, then gofloor's own reading of the OSV archive for Go |
| `build` | Every package and every test compiles | `go build` and `go vet` |
| `lint` | Formatting and the fixed rule set | golangci-lint, with a configuration the tool assembles |
| `deadexport` | Every exported function or method that only this module can call is reached by one of its programs, its tests or its exported API (rule 15; the deadexport design, section 4) | gofloor's analysis program, once for each tag set (the deadexport design, sections 6.1 and 6.3) |
| `vulnerabilities` | The rules of section 6 | govulncheck, then the profile is applied to its output |
| `test` | The tests pass with the race detector, and without it and cgo where files differ (rule 13), in a shuffled order that is the same on every run of the same code | `go test -race -shuffle=<seed>`, then, where files differ, again without the race detector and cgo (rule 13) |
| `crap` | No function is refused by the CRAP formula at 30 or higher (the crap design, section 4) | One measuring run of its own, `go test -json -shuffle=<seed> -coverpkg=./... -coverprofile=<file> ./...` with cgo off (rule 14; the crap design, section 6.1) |

Rules across the checks:

1. **A failed check does not stop the ones after it**, apart from rules 2, 12 and 14, so the author
   sees every failure in one pass.
2. **A broken build stops the checks that need compiled code:** `lint`, `vulnerabilities` and
   `test`. They are reported as "not run: the build failed", so that one compile error does not
   become five reports. `crap` is then "not run: the build failed" too, through `test` (rule 14).
   `deadexport`, which loads every package with its syntax and types, is "not run: the build
   failed" too (the deadexport design, section 5.4).
   `compromised` reads only `go.mod`, so a broken build does not stop it.
3. **Build tags are discovered, not configured.** The tool reads the `//go:build` lines and takes
   the tags that are not a system, an architecture or a Go release, and not another tag that the
   Go command sets itself (section 14, point 5). A tag set is a choice of those tags. The code is
   always analysed with none of them. Then, for each distinct constraint that names one, it is
   analysed with the smallest tag set that satisfies the constraint (the first in sorted order
   when several are equally small), with the system, architecture, release and cgo terms, and the
   other tags the Go command sets, judged for the target; equal tag sets are merged. A build line
   that names more than 16 discovered tags is an error of the module's discovery: the run gives
   exit code 2, and the line names the file and the count. So every file that the target allows
   is compiled at least once, and two tags are switched on
   together only when one constraint asks for both. `build`, `lint` and `vulnerabilities` run
   once for each tag set, and a finding that several tag sets show is printed once. `deadexport`
   runs once for each tag set too, and keeps a finding only when every tag set that compiles its
   file reports it (rule 15; the deadexport design, section 4.3). The `build`
   line gives the number of files that no tag set compiles for the target; a count of zero is not
   printed. The tags `ignore` and `tools`, which by custom mean "never build this file", are not
   discovered; a file behind either is judged false and counted on the `build` line (section 14,
   point 5).
4. **Tests behind a discovered tag are compiled and linted and not run.** They need
   infrastructure the floor does not have. The output says so in one line, which names a tag only
   when a test file needs it: when the smallest tag set (rule 3) for some test file's build line
   holds the tag. So a test file behind `//go:build !integration` adds no tag to the line. A test
   file behind the tags `live` or `evidence` is compiled by `build` and `lint` and runs only where
   its tag is set.
5. **Analysis targets linux/amd64, with cgo off.** `build`, `lint`, `deadexport` and
   `vulnerabilities` run with the system and the architecture set and with `CGO_ENABLED=0`,
   whatever the host and whatever the environment says (for `deadexport`, the deadexport design,
   section 4.4). A host cannot analyse cgo code for another system without a C
   compiler for that system, so cgo is off on every host, CI included, and every host analyses
   the same files. A file that imports `"C"` is therefore not analysed; it is counted on the
   `build` line (rule 3). Analysis of cgo code is to be taken up again after 0.1 (section 15).
   A setting for more targets is added when an adopter needs it.
6. **Tests run on the host for the packages that build there.** The packages that build for the
   target and not for the host are a named gap, and so is a package of the module that fails to
   build on a host that is not the target, unless what failed is the build of a package outside
   the module (rule 10). On a host that is not the target, a single test file that `build`
   compiled for the target with none of the discovered tags, and that no run on the host compiles
   (rule 13), counts in that gap too, unless no run on the host compiles any file of its package,
   so that the gap names the package already. A test file that no run on the host compiles, and
   that the first run would compile if a C compiler worked, needs the race detector or cgo: it is
   a named gap of its own (section 5.1), and it does not count in the host gap as well. A test
   file behind `cgo && !race` is such a file only on a host with no race detector. When no package
   builds on the host with none of the discovered tags, in either run of rule 13, and the host gap
   names no package, `test` is `not run`, with the note `no packages`, as for a module with no
   packages (rule 7). The `test` line names the host the tests ran on. For the test run the tool
   sets `CGO_ENABLED` itself and does not take it from the environment: to `1` when it finds a
   working C compiler, and otherwise to `0`. It also pins the CPU level (section 8). Where the race
   detector needs cgo and there is no compiler, that is the race gap of section 5.1.
7. **Every module at or below the root module's folder is checked; nothing outside it is**
   (section 4.2 says which module is the root module). For an adopter whose root module is at
   the root of its repository, that is the whole repository (section 2, point 6). The tool finds
   nested modules and runs each check in each. Folders named `testdata` or `vendor`, folders
   whose name begins with a dot or an underscore, and folders that a `go.mod` `ignore` directive
   names are not searched, so that gofloor skips what `./...` skips. Each nested module skipped
   this way is listed in one line, and so is each folder that an `ignore` directive names or
   whose name begins with a dot or an underscore, when its tree holds a Go file outside a nested
   module: such a skip takes one line or one rename, and it must not be silent (section 14, point
   18). A folder that gofloor searches and cannot read stops the run with exit code 2. A folder
   that is not searched, or one inside it, that cannot be read is listed as a skip of its own and
   does not stop the run. A module with no Go packages, one in which no tag set compiles any of
   its files for the target, gets `tidy` and `compromised` only; its other checks are `not run`,
   with the note `no packages`. So in 0.1 a module whose files all import `"C"` has no packages
   for the target, and its tests do not run either (rule 5). The pin lives only in the root
   module. Only the root module's `floor.json` is read; one in a nested module that gofloor
   checks is exit code 2; one in a folder that this rule does not search is not read.
8. **`go vet` is the Go toolchain's own**, and the copy inside golangci-lint is switched off, so
   that each finding is reported once. A vet finding cannot be suppressed.
9. **Formatting is part of `lint`.** The output labels formatting findings and points at `fix`.
   The `lint` line counts the findings that `fix` repairs (formatting) and the generated files
   that are not linted.
10. **A tool that crashes or prints something unreadable is never a pass.** It counts as a check
    that could not run (section 4.4), with the tool's own output shown. The analysis program of
    `deadexport` is judged as a tool: a run of it that exits with a code other than 0, or prints
    what gofloor cannot read, could not run (the deadexport design, sections 5.5 and 6.2).
    A failure of `build` is a
    finding when the Go command prints it at a file position, as a malformed build line, as an
    import cycle or as two packages in one folder; any other output of a failed build is a check
    that could not run, unless another tag set gave a finding; that output is then shown beside
    the findings. An import cycle that a test file closes is one of those findings. So for `lint`
    and `vulnerabilities`: a run of one tag set that could not run, beside a finding of another,
    is shown beside the findings, and the check fails. For `deadexport` that holds beside a kept
    finding that no suppression silences; with none, the check could not run (the deadexport
    design, section 5.5). A position line that reports an internal
    compiler error, or that says only that there were too many errors, is not a finding. `tidy`
    fails only when the Go command exits with 1 and prints a diff of `go.mod` or of `go.sum`.
    `test` fails only for a failure that the Go command names: a test,
    a package, or, on the target, a build of one of the module's own packages; rule 6 says what
    such a build is on another host. When the Go command cannot build a package whose import path
    is neither the module's nor below it, such as the standard library's cgo support with a C
    compiler that does not work, the test run could not run, on every host, even when a test
    failed as well. In the measuring run of `crap` (rule 14), a failed test, or a package that
    failed with no failed test and no failed build, is named and is not a failure (the crap
    design, sections 4.6 and 6.1).
11. **The test order is shuffled with a seed worked out from the code.** The seed is the first 63
    bits of a SHA-256 hash over the module's `go.mod`, `go.sum` and `.go` files: each file's
    path, with forward slashes, and its content, in sorted path order. Nested modules and the
    folders that rule 7 skips are left out. The same code gives the same order on every machine,
    so running the check again cannot turn a failure into a pass. Any change to those files
    changes the order. The seed covers `go.mod` as checked, so a toolchain line written by the
    test harness (section 9.4) changes it. The `test` line prints the seed. When a file cannot be
    read for the seed, `test` could not run. The verdict of `crap` is the exception to the
    sentence on running the check again: a function whose path depends on map order, scheduling,
    the time or randomness can run a different number of statements on each run, so `crap` can
    refuse it on one run of the same code and pass it on another (the crap design, section 4.6
    and trial 24). The verdict of `test` is not held by that sentence either: the seed fixes the
    order of the tests and not their outcome, so a test with a data race, or one whose result
    depends on scheduling or the time, can fail on one run and pass on the next, as a race on
    rollproof did under the seed of the check that found it (end of section 2).
12. **A compromised dependency stops the tests.** When `compromised` fails for a module, that
    module's `test` is reported as "not run: a compromised dependency", and so is its `crap`,
    through `test` (rule 14). A test run executes the
    code of the module's dependencies, on the author's machine or on the CI runner. The other
    checks fetch, compile and read that code and do not run it, so they still run. That fetching
    and building never run the code is a design goal of the Go command (section 16). With cgo
    off, as rule 5 sets it, a trial showed that `tidy`, `build`, `lint` and `vulnerabilities`
    did not run it; `compromised` reads only `go.mod`. A later trial fetched the dependency from
    empty caches, through a module proxy and straight from a git repository, and its code did
    not run then either. Over git, the fetch did make git run programs that the author's own git
    configuration defines: a filter that the dependency's `.gitattributes` named, once for each
    of its files, and a git hook. Through the proxy no git ran. Two more trials fetched it over
    HTTPS, found through a `go-import` tag, and over SSH, and served crafted zips through a
    module proxy. Neither the dependency's code nor a crafted zip's content ran under the fetch
    or the checks. Outside them, a `go build` run inside the module's cache folder made git run
    a command that a zip's `.git/config` named (section 16). Git again ran programs from the
    author's own setup: a credential helper, an ssh command and an ssh `ProxyCommand`. A hostile
    tag did more (section 16). A tag of the form `<name>::https://...` made git start
    `git-remote-<name>` from the author's `PATH`. With `ext` allowed in the author's git
    configuration, a tag's `ext::` command ran; by default git refused it. A tag made the Go
    command fetch over plain HTTP without `GOINSECURE`, and the download still matched `go.sum`;
    it followed a redirect to another port, and a `mod` tag made it fetch from another proxy.
    gofloor does not set `GIT_PROTOCOL_FROM_USER=0` or change the author's git or ssh settings,
    so it blocks none of this. The author's own `go get` usually fetches a dependency before
    gofloor sees it, so a block would protect little, and private modules rely on those
    settings (URL rewrites, credential helpers) and may be served through a remote helper.
    Mercurial, Subversion and Fossil with the tool installed, Git LFS, a hostile git server at
    the protocol level, crafted module zips served by a proxy over HTTP, an organization's own
    proxy, macOS and Windows were not tried (section 16). With cgo on, flaws of the Go command
    have let a build run code. `build` therefore checks the tests with `go vet` and never by
    starting a test binary: `go test -run '^$'`, which selects no test, ran a dependency's code
    in the trial with cgo off. Only a failure stops the tests; a gap, an error or an
    `unverified` of `compromised` does not (section 6.4).
13. **What the race detector or cgo leaves out is tested without them.** The first run is the
    test run of rule 6. The plain form is the host's system and architecture with cgo off, no
    `race` tag and none of the discovered tags. The second run tests a package folder when the
    plain form compiles a file of it, test or not, that the first run's settings leave out, and
    also compiles a test file of it. The second run is `go test -json -shuffle=<seed> <packages>`
    for those packages, with `CGO_ENABLED=0`, no `-race`, the first run's seed and the first run's
    environment otherwise (section 8). gofloor works the list out from the files, before any
    command. It is empty when the first run has neither the race detector nor cgo, and for every
    module with no such file; there is then no second run. When the first run's settings compile
    no file of the module, there is no first run, and every folder that the plain form compiles is
    tested once, in the plain form. Each run is judged alone, as rule 10 judges one run. When
    either run finds a failure, `test` is `FAIL`; each failed test, and each package that failed
    or failed to build, is counted once over both runs. When the first run could not run, `test`
    could not run, and the second run does not start. When the second run could not run, `test`
    is `FAIL` if the first run found a failure, with the second run's output shown beside the
    findings as for a tag set (rule 10), since code 2 is given only when nothing is known to be
    wrong with the code (section 4.4); otherwise `test` could not run. The output names the second
    run `go test -json (without the race detector and cgo)`, and the `test` line gains the note
    `<n> package tested without the race detector and cgo` (`packages` for more than one), where
    `<n>` is the number of packages of the second run, or of the one plain run when there is no
    first run. No setting turns the second run off.
    On linux/amd64 the plain form is the form that `build` analysed (rule 5), so the second run
    tests what `build` passed. Were these tests a named gap instead, its remedy would be in
    neither the host nor the runner, so a repository with a `!race` test could never pass in CI.
    Two limits remain. A package with no such file of its own, whose behaviour differs through
    another package (a shared constant behind `race`, a dependency's variant without cgo, the
    standard library's `net` with and without cgo), is tested once. A test file behind
    `cgo && !race` runs only on a host with a C compiler and no race detector.
14. **`crap` runs after `test`.** When `test` failed, `crap` is `not run: the tests failed`; when
    `test` was `not run`, `crap` is `not run` with `test`'s note; a `test` that could not run or
    is a gap does not stop it. With the row `test` switched off, which only the test harness
    does, `crap` runs. When it runs, it makes one measuring run of its own, unless no file of the
    module compiles on the host with cgo off and none of the discovered tags:
    `go test -json -shuffle=<seed> -coverpkg=./... -coverprofile=<file> ./...`, with `test`'s
    seed, cgo off, no race detector and none of the discovered tags, and judges the coverage that
    the run wrote. With no run, off linux/amd64 each judged function of 5 branches or more is
    named in the gap of section 5.1, and on linux/amd64 no file is judged. `fix` repairs nothing
    for it (the crap design, sections 5.5 and 6.1).
15. **`deadexport` counts what reaches a function.** It judges each exported function, and each
    exported method whatever its receiver, in a package of the module that is internal, by the
    test of the deadexport design's section 4.1, or named `main`; not in `testdata`, not in a
    generated file, and never a function that `go test` runs by its name. A judged function is a
    finding when nothing of these reaches it: a program's `init` and `main`; a test binary, with
    its tests, benchmarks, fuzz tests and examples with an output line; the exported API of each
    package that is neither `main` nor internal, with the exported methods of each type of the
    module whose values that API hands to another module, by the closed list of paths of the
    deadexport design's section 4.2, item 3, every exported type name of such a package counting as
    handed out; each internal package that a Go file of another module of the repository imports,
    as a whole; and each function that a `//go:linkname` directive or an assembly file of the
    module names (the deadexport design, section 4.2). The analysis runs once for each tag set of
    rule 3, and a finding is kept only when every set that compiles its file reports it; so a
    function whose only caller is behind another tag than its own is kept, and the Fix line says
    when to suppress it (the deadexport design, section 4.3).

### 5.1 Named gaps

A named gap is a check that this host cannot run in full, for a reason that belongs to the host.
The list is fixed:

- The race detector cannot run on this host (no working C compiler where it needs one, or a
  platform without race support), so the tests ran without it. The tool decides this before the
  tests run, and the `test` line reads `gap` with the reason.
- The advisory data could not be had: the Go database for `vulnerabilities` when it could not be
  reached (section 6.2, rule 6), and the archive for `compromised` when gofloor has no archive and
  a refresh did not give it one, whatever the refresh's cause of failure (sections 6.4 and 12).
- Some packages, or all, or single test files that `build` compiled with none of the discovered
  tags, do not build for this host and the host is not a target, so their tests did not run
  (section 5, rule 6).
- Some test files need the race detector or cgo, which the test run on this host does not have,
  so their tests did not run (section 5, rule 6). It cannot occur where a C compiler works and
  the platform has race support, and off macOS it occurs only where the race detector cannot run
  either.
- A function of 5 branches or more that the measuring run of `crap` could not measure, on a host
  that is not linux/amd64 (the crap design, sections 4.5 and 5.6).

Outside CI a run with gaps still passes and lists each gap under "Not verified on this host". In CI
a gap gives exit code 2 (section 4.4). When `floor.json` allows it, the archive's gap is instead
`unverified` on every run, in CI and outside it, and is listed under "Not verified, allowed by
floor.json", not under "Not verified on this host" (section 6.4). Anything else that stops a
check, apart from the four causes of `not run` (section 7, rule 1) and the causes that section
6.4 lets `floor.json` make `unverified`, counts as a check that could not run, on every run.

## 6. Vulnerability rules, profiles and settings

### 6.1 The profiles

| Dial | `standard` | `strict` |
|---|---|---|
| Grace period | 14 days | none |
| What counts | vulnerable code that is called | any vulnerable module the build requires |
| Scheduled scan, as `init` writes it (section 10) | weekly | daily |

The tool applies the first two dials on every run. The third is the schedule line of the workflow
that `init` writes; the tool never reads it.

"What counts" has three values, from narrow to wide: `called` (the vulnerable code is reached
from the adopter's code), `imported` (its package is imported), `required` (its module is in the
build). These are the three levels at which govulncheck reports.

### 6.2 How a vulnerability is judged

1. **A finding that counts fails once its grace period is over.** Inside the period it is a
   warning, printed with its fix and the day it becomes a failure.
2. **The clock starts at the later of two dates:** the advisory's first publication, and the date of
   the fixed version that govulncheck names for the finding. The second date is the Go command's
   time for that module version (`go list -m -json <module>@<version>`), which is network use 1 of
   section 12. It is the time of the version's commit, so the clock can start a little before the
   fix could be taken and never after. The advisory's modification date is not used, so an edit that
   adds no fix does not move the clock. A fix that arrives late still gets the period, counted from
   the fixed version's date. When the fixed version's date cannot be read, or lies after the run's
   clock, the clock starts at the advisory's publication, and the finding's line says so. For the
   standard library and the Go command the fixed version is a toolchain, and its date is read the
   same way from that toolchain's module (`golang.org/toolchain@v0.0.1-go1.x.y.linux-amd64`, the
   same name on every host). That time is when the build of the toolchain started. For the 68
   toolchains tried, from go1.21.0 to go1.27.4, it lay 0.1 to 10.9 days before the toolchain was
   published and never after (section 16). The second date is needed here too: an advisory can gain
   a standard-library fix long after its publication, 83 days after in one case of 2026 (section
   16). Advisories for the Go command are not reported when source is scanned, so only the standard
   library's case arises, and an advisory against the Go command itself, such as those of section 16
   fixed in go1.27.4, is not reported. The date is read only for a fixed version that is a stable
   toolchain. For any other, such as a release candidate or `1.21.0-0`, the rule above for a date
   that cannot be read applies; `1.21.0-0` has no toolchain module (section 16). Days are counted in
   UTC: a finding fails from 00:00 UTC on the clock's start date plus the grace days. An advisory
   with a fixed version and no publication date that gofloor can read makes the check one that could
   not run, unless another advisory fails.
3. **No published fix, no failure, in both profiles.** The finding is printed on every run. A fix
   that exists only under another major version's module path is not a published fix for this
   path.
4. **A fix in the standard library is a change to `go.mod`.** The message names the command that
   raises the toolchain line, `go get toolchain@go1.x.y`. The Go command then downloads that
   toolchain itself, and every run, local and in CI, follows that line (section 8, mechanic 2).
   For a fixed version that is not a stable toolchain the message names no command: it says that
   the toolchain line is to be raised to a stable Go release that holds the fix.
5. **Test code is scanned too, but not the test files of a package itself** (`package x`, not
   `package x_test`), which govulncheck does not read: a call made only there is not seen, and a
   module that only such a file imports is not reported at any level (section 16).
6. **When the vulnerability database cannot be reached, the check is a named gap**, which in CI
   gives exit code 2. The database counts as not reached when govulncheck, given the address
   `https://vuln.go.dev`, reports that its request got no answer: a line of its standard error holds
   `govulncheck: fetching vulnerabilities: Get "`. No time limit is set on govulncheck. A database
   that answers with an error, or with data the tool cannot read, is not a gap; it is a check that
   could not run (section 4.4).

Not built yet: an exception for one advisory, with a reason and an end date. It is the precise
tool for a fix that cannot be taken. Until it exists, the only relief is a longer grace period
for everything. It is added when a real case appears.

### 6.3 The settings file

```json
{
  "profile": "strict",
  "vulnerabilities": {
    "grace_days": 7,
    "reason": "Policy allows seven days for a fix that needs a regression run."
  }
}
```

- `profile` is `standard` or `strict`. Changing or removing `profile` is outside the reason rule
  below; it shows in the diff and is judged in review.
- `vulnerabilities.grace_days` and `vulnerabilities.counts` override the two dials the tool
  applies. `grace_days` is a whole number from 0; `counts` is `called`, `imported` or
  `required`. The schedule is not a setting (section 6.1).
- A value looser than its profile needs a `reason` in the same object. Without one the tool
  exits with code 2. A tighter value needs none. A `reason` has at least one character that can
  be seen: a letter, a number, a punctuation mark or a symbol, other than the ones gofloor knows
  to print blank. A `reason` beside no looser value is exit code 2.
- `compromised.allow_unverified` is `true` or `false`, and `false` in both profiles. It is not a
  dial of section 6.1; it exists for the day the public archive breaks. `true` makes `compromised`
  `unverified`, on every run, in CI and outside it, for two causes of section 6.4: gofloor has no
  archive and a refresh did not give it one, or a record that gofloor cannot read, or a value that
  it does not know, concerns the module. Without it the first is a gap and the second an error. So
  `true` is looser and needs a `reason`:

  ```json
  {
    "compromised": {
      "allow_unverified": true,
      "reason": "MAL-2026-0000.json in the OSV archive is not valid JSON; reported upstream."
    }
  }
  ```

- The object `crap` has `exempt`, a list of folders, each a path from the root module's folder,
  whose functions `crap` does not judge, and the `reason` that a list with an entry needs. Each
  entry is checked against the files found on every run of `check` and of `fix`, before the
  checks (the crap design, section 5.4).
- A key the tool does not know is exit code 2, so that a typing error is not read as "default".
  So is a `floor.json` that cannot be read, one that is a symbolic link to a missing file
  included; it is never read as no settings file.
- Who may change `floor.json` is the adopter's own decision; the instruction file tells authors
  not to (section 10).

### 6.4 The `compromised` check

The Go vulnerability database lists at least one malicious module, as `GO-2025-3451`, with no
structured field that marks it malicious (only a free-text description), and no fixed version.
Under the rules of 6.2 it would pass. So malicious modules get a check of their own.

- **Data.** The OpenSSF malicious-packages reports, which use identifiers that begin `MAL-` and
  cover Go. They reach gofloor in the OSV archive for Go, the public file
  `https://osv-vulnerabilities.storage.googleapis.com/Go/all.zip` that osv-scanner also used.
  At 17:28 on 2026-11-18 it held 9,962 records, 20 of them `MAL-` (section 16).
- **Who reads it.** gofloor itself, with the standard library only; apart from the Go command,
  no tool is built or run for this check. Matching is local, so this check sends no part of the
  dependency list. osv-scanner 2.7.1 was tried for this check and dropped (section 16). It
  skipped, with no message, a record that was valid JSON but held a field, a range type or a
  time format that its schema binding did not know, so a `MAL-` report in such a record passed.
  The earlier trials had already needed several workarounds around it (section 16).
- **The archive.** gofloor keeps the archive in its cache folder. A refresh (at most once a day
  after a successful one, section 14, point 8) asks whether the archive changed, as osv-scanner did:
  one `HEAD` request, whose answer carries the archive's CRC-32C in the `x-goog-hash` header,
  compared with the CRC-32C of the local file (section 16). It downloads the archive whole
  (about 13 MB) when it changed, when there is none, or when the answer carries no CRC-32C
  that gofloor can use. The download goes to a temporary file in the cache folder. Its
  CRC-32C must equal the one in the answer to the `GET`, when that answer carries one, since
  the archive can change between the two requests. gofloor closes the file and renames it over
  the archive only after the reading below passes. It then writes the state file, also
  through a temporary file and a rename, so that the time of a successful refresh is written
  only once its archive is in place (section 14, point 13). A refresh fails when either
  request fails or answers with a status other than 200; when the body is cut short, is larger
  than the size limit, comes with a `Content-Encoding` other than `identity`, or has a
  CRC-32C other than its header's; or when the downloaded archive fails the reading below. A
  failed refresh replaces nothing, and the archive on disk stays in use. On Windows a rename
  over an archive that another run holds open can fail (read in the source, not tried); that
  too is a failed refresh. At its start a refresh removes the temporary files of the archive
  and of the state file that are older than the refresh's time limit (below), so that a
  refresh that was killed does not leave its file for long. With no archive the check is the
  named gap of section 5.1, never `ok`; `floor.json` can make it `unverified` (When the archive
  breaks, below). A run that cannot open the archive it has refreshes it whatever the time, as for
  one that fails the reading. When that refresh does not replace it, the run reads it once more
  and uses it when that reading succeeds; when it does not, the check could not run, or, if
  another process removed the archive by then, the run has the archive's gap. There is no other
  retry.
- **The requests.** gofloor makes them with Go's standard library and sets what Go's default client
  lacks (section 16). Two client libraries, Resty and Req, were weighed and turned down: each still
  left most of these settings to gofloor, each changed the body's bytes by default in some case,
  and each added modules to every adopter's `go.mod` (sections 4.1 and 16). The client honours
  the machine's proxy settings (`HTTPS_PROXY` and `NO_PROXY`, and their lowercase forms; the
  uppercase form wins when both are set), follows no redirect and asks for no compression. It
  reads every `x-goog-hash` field and every comma-separated part of each. It uses a CRC-32C only
  when the `crc32c=` parts are standard base64 that decodes to 4 bytes and all agree. One that it
  cannot use makes a `HEAD` answer one with no CRC-32C, and fails the refresh when it comes with
  the `GET`. The client gives up when an answer's headers take longer than a limit, when the body
  sends nothing for a limit, or when the whole refresh takes longer than its time limit. A proxy
  that does not answer the `CONNECT` request is given up after 1 minute, Go's own limit. The limits
  are 30 s for an answer's headers, 30 s for a body that sends nothing and 5 minutes for the whole
  refresh, and the size limit of the body is 256 MiB; the archive is about 13 MB. The `User-Agent`,
  also on the `CONNECT` request, is `gofloor/<version>`, with the version from the tool's build
  information, which names nothing of the adopter (section 16). When a refresh fails, the run says
  which proxy the request used, as its scheme, host and port, or that it used none: Go ignores some
  proxy values that it cannot parse and reads others as a proxy of another name (section 16); in
  both cases the run names the proxy the request used, or none.
- **The reading.** Before gofloor uses an archive, it reads every record in it and checks what Go's
  `archive/zip` checks while reading (that the file is a zip archive, and each record's size, read
  in the source, and checksum), and that the archive holds at least one member; a member, or the
  members together, larger than gofloor's limits fails the reading. `archive/zip` does not check a
  record that states a CRC-32 of 0 and has no data descriptor (section 16); after reading each
  record to its end gofloor compares its CRC-32 with the stated one, so a record that states 0 and
  has no data descriptor is checked too. A record whose bytes fail the reading makes the whole
  archive fail it, which `compromised.allow_unverified` does not cover (When the archive breaks,
  below). gofloor checks that a record is valid JSON when it matches, not here (Failing closed,
  below). Each run in which `compromised` reaches the archive reads every record of the archive;
  nothing is kept between runs but the time of the last successful refresh, in a state file of
  gofloor's own in its cache folder (section 8). A refresh reads a downloaded archive through the
  one open temporary file before it renames it into place. A state file that gofloor cannot read
  counts as absent, and so does a refresh time later than the present time. A run that cannot write
  the state file says so; its result stands, and a later run may refresh again before a day has
  passed. An archive on disk that fails this reading starts a refresh whatever the time (section 14,
  point 8); while it stays in use, the check could not run (section 4.4). When a refresh finds the
  server's file equal to an archive that fails the reading, the check could not run and says so. A
  downloaded archive that fails it is a failed refresh (above). On one linux/amd64 machine, with the
  file in memory, a reading that also ran `json.Valid` on each record took 158 ms for 9,962 records
  (section 16). Each run in which `compromised` reaches the archive reports each record that gofloor
  cannot read. A member whose name does not end in `.json` is read like any other record, so one
  that is not valid JSON is a record that gofloor cannot read (Failing closed, below); osv-scanner
  skipped such members unread (section 16). On 2026-11-18 every one of the 9,962 members ended in
  `.json` (counted by script in the 17:28 copy).
- **Which records count.** A record counts when its `id` or an entry of its `aliases` begins
  with `MAL-`. A `MAL-` identifier that appears only under `related` does not count: `related`
  names a different record. `GO-2025-3451` names `MAL-2025-49377` there, a record that the
  archive does not hold; that module fails anyway through its own `MAL-2025-2545` (section 16).
  A record that counts and has `withdrawn` set does not count. This follows from the rule below:
  withdrawal is the correction at the source that the rule waits for.
- **Failing closed.** gofloor makes these checks when it matches, on every run, and not in the
  reading.
  - *Unknown values.* In a record that counts, gofloor looks at each entry for the Go ecosystem
    whose module the checked module requires (for a `replace`, also its replacement, section 14,
    point 20). A field of such an entry that decides which versions it covers may hold a value that
    gofloor does not know: a range type other than `SEMVER` or `ECOSYSTEM`; an event other than
    `introduced`, `fixed`, `last_affected` or `limit`, or one that does not hold exactly one of
    them; a version it cannot parse; a range with no `introduced` event, with both `fixed` and
    `last_affected`, or with events of two kinds at one version, whose outcome the pseudo-code
    leaves to the order of its sort; or an entry whose `ranges` and `versions` are each absent,
    `null` or empty, which by the pseudo-code covers no version (section 16). Such a value in an
    entry for another module cannot change the outcome for this module, so it is ignored; so are
    entries for other ecosystems (but for a key given more than once, below) and fields that gofloor
    does not use. A `type` or `events` key given more than once inside a range makes that range one
    gofloor cannot decode (below), and one given more than once inside an event makes it an event
    that does not hold exactly one of the four.
  - *Records gofloor cannot read.* gofloor uses these fields: a record's `id`, `aliases` and
    `withdrawn`; each entry's ecosystem; and, in each entry for the Go ecosystem, its module,
    `ranges` and `versions`. A record that counts, in which gofloor cannot tell which modules its
    Go entries name (for example an `affected` that is not a list, or an entry's ecosystem or
    module that is not a string), concerns every module: gofloor cannot tell which modules it
    covers. A record whose `id` or `aliases` cannot be decoded, or that is not valid JSON,
    concerns every module: gofloor cannot tell whether it counts. An absent or `null` `id` cannot
    be decoded; an absent or `null` `aliases` is none. A `withdrawn` that is neither absent,
    `null` nor an RFC 3339 time is a record gofloor cannot read; a withdrawal dated later than the
    present withdraws the record. An absent, `null` or empty `affected` names no module; an entry
    with no `package`, or with a `null` one, is ignored, and an entry that is not an object, `null`
    included, is a record gofloor cannot read. An `ecosystem`, or a Go entry's `name`, that is
    `null` is not a string. A key is matched to a field as `encoding/json` matches it, in any ASCII
    case and through U+017F and U+212A, except `withdrawn`: a key that matches it only in another
    case is not read as `withdrawn`, and the record counts as if it had none; a field that gofloor
    reads and that more than one key of the record matches as `encoding/json` matches them,
    `withdrawn` included, makes the record one gofloor cannot read. In a record that counts, so does
    a key given more than once for the `package`, `ranges` or `versions` of any entry, or for the
    `ecosystem` or `name` of any package, whatever its ecosystem, also in an entry that is otherwise
    ignored. A Go entry whose module gofloor can read, but whose `ranges` or `versions` it cannot
    decode, is treated as an entry with an unknown value (the bullet above): it makes the check one
    that could not run only when its module is one the checked module requires (or a replacement, as
    section 14, point 20 says), and it is ignored otherwise.
  - *A failure wins.* A dependency fails when a range of its entry whose values gofloor all
    knows, or the entry's `versions` list, covers the version that `go.mod` requires, or for a
    `replace` the replacement's version. An unknown value or a record that gofloor cannot read,
    in that record or in another, does not take that failure away: the check reads `FAIL`, the
    module's tests are not run (section 5, rule 12), and the output also names each record that
    could not be read or that holds a value gofloor does not know; an unknown value for the
    dependency in the same record as an entry that covers it is not named. Only when no dependency
    fails does an unknown value or such a record make the check one that could not run
    (exit code 2), or `unverified` when `floor.json` allows it (When the archive breaks, below).
    Then, as with any error of `compromised`, the tests still run (section 5, rule 12).
  - *Why at matching.* A new archive that passes the reading always replaces the old one, so a
    bad record in it shows on every run, as exit code 2 when no dependency fails, instead of
    leaving an old archive in use while runs pass: close to the loss for which osv-scanner was
    dropped. The setting below (When the archive breaks) lets such runs pass again, but only
    with a written reason and an entry in every run's output. One risk remains: a download
    that keeps failing the reading is still a failed refresh, so the old archive stays in use;
    the run says when a refresh last succeeded and why this one failed. The maintainer chose no
    bound on how old the archive may grow (section 14, point 8).
- **When the archive breaks.** Four causes keep `compromised` from a verdict because of the
  archive and not because of the adopter's code: gofloor has no archive and a refresh did not
  give it one (the archive's gap, the named gap of section 5.1); the archive in use cannot be
  opened; it fails the reading; or a record that gofloor cannot read, or a value that it does not
  know, concerns the module (Failing closed, above). The first comes from the download: the
  server, or this machine's way to it or its cache folder. The last comes from the archive as
  published: a copy in use passed the reading, so such a record is in the archive as the server
  gave it. When the public archive breaks, either can reach every adopter on the same day and
  last until the archive is corrected at its source or a gofloor release reads it. So
  `floor.json` may set `compromised.allow_unverified` to `true`, with a `reason` (section 6.3).
  Each of these two causes then makes the check `unverified` on every run, in CI and outside it,
  instead of a gap or an error. For the run's exit code the check then counts as a pass; another
  check can still give 1 or 2 (section 4.4). The tests run, as they do after any gap or error of
  `compromised` (section 5, rule 12). The setting changes no match: a dependency that a record
  gofloor can read covers still fails and still stops its module's tests. The second and the
  third causes concern the local copy, so the setting does not cover them: with or without it,
  each is a check that could not run (exit code 2). Their message names the file and the error,
  and says that removing the file makes the next run download the archive again; if that refresh
  fails, the run has the archive's gap. That message does not name the setting. Nothing else is
  covered either: a module whose `go` line is below 1.17 or missing, a module whose `go` line or
  toolchain is of a Go release this version was not proven with (section 14, point 11), and invalid
  settings stay exit code 2.
  A report that names a module by mistake is a failure, which the setting does not touch; the
  tool for that case is an exception for one record, with a reason, which is added when a real
  case appears, like the exception for one advisory (sections 6.2 and 15).
- **The way out, in the message.** Without the setting, the output for each of the two causes
  that the setting covers says, under the check of each module, in plain words:
  - what the cause is, and that the code must not be changed to fix it. For a record, it names
    each record that gofloor could not read or that holds a value it does not know, by its member
    name, with the archive's address. For a record it could not read, it says that the cause lies
    in the public archive and not in the code; for a value it does not know, it says that the
    record may be valid and this gofloor version may not read it. For the gap, it says that
    gofloor has no copy of the archive and the refresh failed, gives the refresh's cause and the
    proxy it used (The requests, above), and says that the cause may be the server, or this
    machine's network, proxy or cache folder;
  - for a record, that every record gofloor could read was still matched, and that none covers a
    dependency of the module;
  - that until the cause is gone, the setting may be added: for a record gofloor could not read,
    until the archive is corrected at its source; for a value it does not know, until then or
    until a gofloor release reads it; for the gap, until a download succeeds, and the setting is
    meant for the case where the server is at fault. The message shows the lines to write, as a
    whole file when there is no `floor.json` and as the object to add when there is one, with an
    empty `reason` to fill in, so that lines copied unchanged are refused (section 6.3) rather
    than taken without a reason. It says that they go
    in the root module's folder, the only place where `floor.json` is read (section 5, rule 7),
    also under a nested module's block;
  - what the setting changes and what it leaves unchecked. The tests run with or without it,
    since a gap or an error of `compromised` never stops them (section 5, rule 12); with it these
    causes no longer give exit code 2, so they no longer turn CI red. While it is on, a malicious
    module named in a record that gofloor cannot read, or any malicious module while gofloor has
    no archive, goes unnoticed apart from the check's entry in every run's output, and a CI run
    with it passes;
  - that this is the adopter's decision, not the author's, so that an author who follows the
    instruction file reports the output and does not edit `floor.json` (section 10).

  When the check could not run, or is a gap in CI, because of any of the four causes, and the
  setting does not make it `unverified`, a line before the `Result:` line points back to the text
  of the cause (section 7, rule 2), because a CI log is read from its end. With the setting on,
  each of the two causes is still printed under the check, where an error's text goes; that text
  gives the cause and names the records, as the first bullet above does, and leaves out the other
  bullets. The run prints the heading "Not verified, allowed by floor.json" when `compromised` is
  `unverified` in at least one module, after "Not verified on this host" when both appear and
  before the `Suppressions` line. Under it is one entry for each module and check that is
  `unverified`, which gives the cause, the reason that `floor.json` gives and what is left
  unchecked. When the run checks more than one module, each entry begins with the module's path
  from the root module's folder (section 7, rule 3). The heading is printed also on every run of
  `check` that reaches the checks with the row `crap` on and a folder in `crap.exempt`, whether or
  not a check is `unverified`: it then gives one entry for each folder, with the functions at or
  below it summed over the modules and no module path (the crap design, section 5.4). A check
  that fails is not changed by the setting: it is listed under `FAIL` only (section 4.4), each
  record that could not be read is still named under it, and it gets no entry under that heading.
  One line says that the setting was not needed on that run, that the whole `compromised` object can
  be removed, since a `reason` left without a looser value is exit code 2 (section 6.3), and that
  the change is for this repository's owners, as the message of the way out says. That line is
  printed once for the run, before the `Suppressions` line, and only when the setting is on and
  `compromised` is `ok` in every module. While the setting is on, the scheduled scan (section 10)
  stays green through a breakage of the archive; the line that says the setting was not needed
  comes, unless another check fails, could not run or is a gap in CI, only in green runs, which send
  no notice; and the setting has no end date. An end date was not added: once passed, it would turn
  a quiet repository red, against section 2, point 4 (three months without attention must break
  nothing). The README describes the setting too (section 14, point 17).
- **The requirements.** gofloor reads each module's requirements with `go mod edit -json`, under
  the module's toolchain: every `Require`, direct and indirect. By its help text it reads only
  `go.mod` and looks up nothing (section 16; not tried). From go 1.17 a module's `go.mod` is
  expected to list every module that provides a package its packages import, directly or not,
  and `tidy` holds it to that (section 16). A module whose `go` line is below 1.17, or that has
  none, is one that `compromised` could not check (exit code 2). Section 14, point 11 refuses
  such a module before any check; `compromised` refuses it too, should one reach it. For a
  `replace`, gofloor matches both the required version and the replacement's module version, so
  that either can fail (section 14, point 20).
- **The matching.** By the OSV schema a version is affected when it lies within any range or
  is listed in `versions` (section 16). gofloor reads each version as SemVer 2.0.0 without a
  `v`: the version in `go.mod` without its `v`, and each version of a Go entry as it stands,
  in `SEMVER` and `ECOSYSTEM` ranges alike. A version of a Go entry that begins with `v`, or
  that is not SemVer 2.0.0, is a version gofloor cannot parse (Failing closed). A requirement or
  a replacement whose version is not `v` followed by SemVer 2.0.0 makes the output of
  `go mod edit -json` one that `compromised` cannot read, and the check could not run; the Go
  command itself refuses such a version in `go.mod`, or writes it in full (`v1.2` as `v1.2.0`,
  section 16), and when it refuses one the check could not run too. On 2026-11-18 no version of a Go
  entry began with `v`, and every value of a `SEMVER` range was SemVer; each of the 59 `ECOSYSTEM`
  ranges, all in `GHSA-` records, held one that was not (section 16). Versions are ordered by SemVer
  precedence, which ignores build metadata, so `v2.0.0+incompatible` equals `2.0.0`. The Go command
  orders module versions by the same precedence, so pseudo-versions and `+incompatible` versions
  need no rule of their own (section 16). A range is evaluated as the schema's pseudo-code does
  (section 16): `introduced` and `last_affected` include their version and `fixed` does not, as
  osv-scanner also did in a trial with a made-up archive (section 16). A range that has `limit`
  events covers only a version below at least one of them; they do not apply to the entry's other
  ranges. `0` in `introduced` is the schema's special value for a version that sorts before any
  other version, and a `limit` that contains `*` is infinity (section 16); neither is a version that
  gofloor cannot parse. Read as `golang.org/x/mod/semver` reads it, `0` would be `v0.0.0`, which
  every `v0.0.0` pseudo-version sorts below, so the placeholder `v0.0.0-00010101000000-000000000000`
  would pass (section 16). A value of `versions` matches a version of equal precedence, as in a
  range. gofloor compares versions with code of its own on the standard library; its tests compare
  that code with a copy of `golang.org/x/mod/semver` (three-clause BSD licence, whose notice the
  copy keeps) in the test data. The 15 `go.mod` files and the made-up archive of that trial, and the
  hand-made ranges of a later trial (section 16), become the matching's test cases.
- **Rule.** A dependency fails at once when a record that counts covers the version of it that
  the checked module's `go.mod` requires or, for a `replace`, the replacement's module version
  (The requirements, above). There is no grace period, no reachability test and no suppression
  in 0.1; an exception for one record is for later (section 15). Only the records that count are
  used from the archive; the other reports are govulncheck's. A report made by mistake is
  corrected at its source; until then the dependency fails. That is deliberate. A failure also
  stops the module's tests, which would run the dependency's code (section 5, rule 12).
- **Message.** A report names the versions it covers. The message gives the module, the version
  in `go.mod`, and the versions the report covers, which gofloor takes from the record itself.
  The versions the report covers are its ranges' events and listed versions as the record gives
  them, or "every version" for a range from `0` with no bound. A replacement's message advises
  only on its `replace` line. When the covered version is a replacement's, the message gives the
  `replace` line in place of the require line, and says to change or remove that `replace` line.
  When the covered version is the required one and a `replace` applies to the module, the message
  gives both lines. When the report covers every version, the message for a required version says to
  remove the dependency; all 20 `MAL-` reports for Go did so on 2026-11-18 (section 16). When it
  covers only some versions, the message says to move to a version the report does not cover, or to
  remove the dependency. That case is meant for an attack on some versions of a real module; no
  `MAL-` report for Go was of that kind that day. The message does not call any version safe,
  because gofloor knows only what is reported. In both cases it says not to run the tests or the
  program before that. It also says that if this code already ran on a machine, the secrets that
  machine could reach may be exposed, and that whoever handles security for the repository should be
  told. It gives no procedure for that.
- **Fixture.** A small module that uses a harmless dependency kept in gofloor's test data. The fixed
  local archive of section 9.3 holds a made-up `MAL-` report for that dependency, so the fixture
  fails `compromised` alone: its `test` and, through it, its `crap` are `not run` for that reason,
  and its other checks pass. The fixture also proves rule 12 of section 5: a marker that its test
  leaves is absent after the run, and present when the row is switched off (proof 2 of section
  9.3). Copies of the fixed archive
  prove the reading and which records count. Each copy holds, in place of the made-up report, the
  record that its sentence names, unless the sentence says that it holds the made-up report. One
  with a damaged record, and one with a record that counts and has an unknown range type for the
  fixture's dependency, each make the check exit with 2. One with a record that counts and has an
  unknown range type, or a Go entry whose `ranges` is not a list, for a module that the fixture does
  not require passes. One with a record that is not valid JSON also makes the check exit with 2. One
  with a record that counts and whose `affected` is not a list also makes the check exit with 2. One
  that holds the made-up report and also a record that is not valid JSON, or a record that counts
  and whose `affected` is not a list, fails the dependency; the fixture's `test` is `not run`, and
  the output names the record that could not be read. A `GO-` record whose `aliases` name a `MAL-`
  identifier fails the dependency it covers; one that names the identifier only under `related`
  passes, and so does a withdrawn `MAL-` record. The made-up report's range begins at `0` and has a
  `fixed` event. It covers one version of that dependency and not a later one, so the fixture proves
  the message for a report that covers some versions, and that the later version passes; the real
  typosquat below proves the message for a report that covers every version. With a `floor.json`
  that sets `compromised.allow_unverified` to `true`, the copy with a record that is not valid JSON
  makes the check `unverified` and the run exit with 0, also with `CI=true`, and its output names
  the record, the reason and what is left unchecked. A copy with a record that counts and has an
  unknown range type for the fixture's dependency also makes the check `unverified`. The copy that
  also holds the made-up report still fails the dependency, and the fixture's `test` is `not run`;
  its output has no entry under "Not verified, allowed by floor.json" and no line that says the
  setting was not needed. With that setting, the copy with the withdrawn `MAL-` record passes, and
  the output says that the setting was not needed. A run with no archive whose refresh cannot reach
  its server, with `CI=true`, is `unverified` and exits with 0; in the test the server's address is
  a local one that refuses the connection. The same run without `CI` lists the check under "Not
  verified, allowed by floor.json" and not under "Not verified on this host", and exits with 0. A
  run with a damaged copy of the archive in the cache folder, whose refresh fails, still gives exit
  code 2, and so does a module whose `go` line is below 1.17, which section 14, point 11 refuses
  before any check. With or without an archive, a `floor.json` whose `allow_unverified` is `true`
  and whose `reason` is empty is exit code 2, and so is one whose `allow_unverified` is `false` and
  that has a `reason`. Without the setting, the output for the record that is not valid JSON holds
  every part of the way out (above). How the fixture's dependency is resolved without a network is
  settled in section 14, point 9. The real typosquat, `github.com/boltdb-go/bolt`, is never
  downloaded. It appears only in the job against the live sources, as a hand-written `go.mod` with
  no package, run through `compromised` alone; in a trial osv-scanner reported `MAL-2025-2545` for
  it (section 16).

## 7. Output

One plain-text format, read by people, agents and CI logs.

```
floor v0.1.0 · profile standard · go1.27.3 · target linux/amd64

tidy              ok      0.1 s
compromised       ok      0.2 s
build             ok      3.2 s   tag sets: none; cluster; e2e
lint              FAIL    5.1 s   265 findings, 60 fixable with: go tool floor fix
deadexport        ok     26.6 s   273 functions judged
vulnerabilities   FAIL    6.0 s   5 past grace, 2 inside it
test              ok     30.4 s   host linux/amd64, seed 1846304985172261937; tests behind tags cluster, e2e compiled, not run
crap              FAIL   39.4 s   3 findings; 655 functions judged, 354 exempt

lint
  errcheck (62): an error result is dropped
    Why: a dropped error hides a failed write or close.
    Fix: handle the error, or suppress with //nolint:errcheck // <reason>
    internal/cluster/registry.go:40:16  Error return value of `ln.Close` is not checked
    ...

vulnerabilities
  vulnerabilities (5): a dependency or the standard library has a known vulnerability whose fix is published
    Why: a published vulnerability is the first thing an attacker tries, and its fix is there to take.
    GO-2026-6603  golang.org/x/net v0.57.0  FAIL  past grace since 2026-10-22
      Called from internal/cluster/cluster.go:407
      Fix: go get golang.org/x/net@v0.60.0
    ...
  GO-2026-6865  github.com/klauspost/compress v1.19.2  warning  fails from 2026-11-19
    Fix: go get github.com/klauspost/compress@v1.20.2
  ...

crap
  crap (3): a function has many branches and tests run too few of its statements, or it has 30 branches or more
    Why: branchy code that tests do not run, or that is too large to test whole, breaks unseen at the next change.
    Fix: add tests that run more of the function's statements, or split it; from 30 branches only a split clears it
    internal/images/images.go:39:6  Store has 9 branches; tests run 0 of its 27 statements and must run at least 10
    internal/run/run.go:296:20  setUp has 25 branches; tests run 52 of its 65 statements and must run at least 53
    internal/config/validate.go:109:6  validate has 36 branches; from 30 branches no test clears it: split it

Not verified, allowed by floor.json
  crap: 354 functions in proofs are exempt
    Reason: Programs run by hand against a cluster.
    Left unchecked: whether tests run the branches of those functions.

Suppressions in this repo: 0
Result: FAIL (lint, vulnerabilities, crap)
Rerun one check: go tool floor check lint
```

The example uses the findings of section 3, whose lint totals count one rule set that is not a
candidate (section 9.5). Its fixable count is that of gofumpt's findings (section 9.5), because
`fix` applies formatting only (section 4.2); golangci-lint itself could fix 111 (section 3). Its two
dates are worked from the advisories' publication dates alone; the dates of the fixed versions were
not read, so a real run would print each advisory's clock line (section 6.2, rule 2), which the
example leaves out. Its seed is made up, and its `build` line leaves out the number of files that no
tag set compiles, which was not measured. Its `compromised` time is the check's own, measured on
the first adopter against the real OSV archive on 2026-11-27 (section 9.2). The call site of its
second advisory was not kept, so that line is missing too. It is drawn as one block, as for a
single module; with rollproof's two modules the summary would have two (rule 3). Its `test` line
also leaves out the skipped tests and the packages tested without the race detector and cgo
(section 5, rule 13), which were not checked on rollproof. Its `crap` line, its section `crap` and
its entry under "Not verified, allowed by floor.json" are the crap design's examples (its sections
5.1, 5.2 and 5.4), with rollproof's folder `proofs` exempt: the three findings are real functions
of rollproof at `f4fdd61` (its section 5.2), where the rule refuses 13 in the root module (its
section 3), and the `crap` line's time is made up. The three findings stand in the order of the crap
design's example; gofloor prints findings in the order of their file path, line and column. Its
`deadexport` line is that of rollproof's root module at `1f30fae`, measured on 2026-12-13 for the
row's evidence: the outcome and the note of one run, and the time as the median of five runs, on a
machine under heavy load (the deadexport design, section 7.1).

A second example, made up to show the other outcomes: a run outside CI on a Windows host with no
C compiler, with one finding that has no published fix. It exits with code 0.

```
floor v0.1.0 · profile standard · go1.27.3 · target linux/amd64

tidy              ok      0.1 s
compromised       ok      0.3 s
build             ok      1.8 s   tag sets: none
lint              ok      2.6 s
deadexport        ok      0.8 s   2 functions judged
vulnerabilities   ok      3.4 s   1 with no published fix
test              gap     9.2 s   host windows/amd64, seed 6094128875533106407; without the race detector: no working C compiler
crap              ok      6.1 s   38 functions judged

vulnerabilities
  GO-2026-0000  example.com/parser v1.4.0  no published fix
    Called from internal/load/load.go:31

Not verified on this host
  test: the race detector cannot run (no working C compiler), so the tests ran without it

Suppressions in this repo: 0
Result: PASS with gaps (test)
```

A third example, made up to show the way out of section 6.4: a run in CI on a day when a member
of the OSV archive is not valid JSON, in a module with no `floor.json` and no failure. Its seed is
made up too. It exits with code 2.

```
floor v0.1.0 · profile standard · go1.27.3 · target linux/amd64

tidy              ok      0.1 s
compromised       error   0.4 s   a record in the public OSV archive cannot be read
build             ok      3.2 s   tag sets: none
lint              ok      4.8 s
deadexport        ok      0.8 s   2 functions judged
vulnerabilities   ok      5.9 s
test              ok     30.1 s   host linux/amd64, seed 5237718940261535804
crap              ok     27.9 s   38 functions judged

compromised
  The record MAL-2026-0000.json in the public OSV archive is not valid JSON.
    Archive: https://osv-vulnerabilities.storage.googleapis.com/Go/all.zip
  The problem is in the archive, not in this code. Do not change code to fix it.
  Every other record was read and matched; none covers a dependency of this module.
  Until the archive is corrected, this repository's owners can let this check pass
  as unverified by writing this floor.json in the root module's folder:
    {
      "compromised": {
        "allow_unverified": true,
        "reason": ""
      }
    }
  Write why between the quotes of "reason"; an empty reason is refused.
  A dependency that a readable report covers still fails. The tests run with or
  without the setting, since only a failure of this check stops them. While the
  setting is on, a malicious module named in a record that cannot be read, or any
  malicious module while gofloor has no copy of the archive, goes unnoticed apart from
  a line in every run's output, and a CI run with it passes.
  This is a decision for this repository's owners: an author reports this output and
  does not edit floor.json.

Suppressions in this repo: 0
compromised: held up by the OSV archive or its download, not by this code; see above.
Result: ERROR (compromised)
```

With the setting on, the same run ends as below and exits with code 0; the first line is its
summary line for `compromised`, and `...` stands for the other summary lines.

```
compromised       unverified  0.4 s   a record in the public OSV archive cannot be read
...

compromised
  The record MAL-2026-0000.json in the public OSV archive is not valid JSON.
    Archive: https://osv-vulnerabilities.storage.googleapis.com/Go/all.zip
  The problem is in the archive, not in this code. Do not change code to fix it.

Not verified, allowed by floor.json
  compromised: the record MAL-2026-0000.json in the public OSV archive is not valid JSON
    Reason: MAL-2026-0000.json in the OSV archive is not valid JSON; reported upstream.
    Left unchecked: whether that record names a dependency of this module.

Suppressions in this repo: 0
Result: PASS; unverified: compromised
```

Rules:

1. **A summary first**, one line for each check with its outcome and its duration. The outcome
   is `ok`, `FAIL`, `gap`, `not run`, `error` or `unverified`. A check that did not run shows
   `0.0 s`. A check with only warnings, or only findings with no published fix, is `ok`, and its
   line counts them. The `lint` line counts the findings that `fix` repairs (formatting) and the
   generated files that are not linted. In CI a gap keeps the word `gap`. Only `compromised` can be
   `unverified`, and only as section 6.4 allows.
   `not run` has four causes, and the line names the one that applies: the build failed, a
   dependency is compromised (`test`, and `crap` through it), the module has no packages, or the
   tests failed (`crap` only). When more than one cause applies, the line names the first of
   these: the module has no packages; a dependency is compromised; the build failed; the tests
   failed. A `test` or a `crap` that one of them stopped is `not run`, never a gap. It
   never changes the exit code: either the failure that caused it decides the code, or there is
   nothing in the module to check. The `crap` line counts its findings, the functions judged,
   those exempt, in generated files, in files a line directive touches, outside the target's
   build or not measured on this host, and the tests and packages that failed in its measuring
   run (the crap design, section 5.1). The `deadexport` line counts its findings, the functions
   judged and the internal packages that another module imports, and says so when nothing that
   this floor builds calls into the module, with the count of files not compiled for linux/amd64
   when there are some (the deadexport design, section 5.1). Its time is the
   whole check's, as on every line: on a first run it holds the build of the analysis program, as
   the `lint` line holds golangci-lint's, and after that the runs, one for each tag set, with the
   hash of the program's source and the read of the suppressions.
2. **The result last.** The last lines are one of:
   - `Result: PASS`;
   - `Result: PASS with gaps (<checks>)`, outside CI only;
   - `Result: FAIL (<checks>)`, followed where they apply by `; gaps: <checks>` and
     `; could not run: <checks>`;
   - `Result: ERROR (<checks, or the cause>)`, which a gap in CI also gives;
   - `Result: DONE`, at the end of `fix` when every fix ran, and at the end of `init` when every
     file was written or skipped.

   Each of the first four ends with `; unverified: <checks>` when a check is `unverified`. With
   several modules, the `Result:` line names each check once. When a check failed, `Rerun one
   check:` follows and names the first one. When `compromised` could not run, or is a gap in CI,
   because of the OSV archive (any of the four causes of section 6.4), and `floor.json` does not
   make it `unverified`, the line before the `Result:` line is
   `compromised: held up by the OSV archive or its download, not by this code; see above.`
   Invalid settings print only the header, without the profile, and
   `Result: ERROR (<the cause>)`. A crashed tool's output is printed under its check.
3. **With more than one module**, the summary has one block for each module, headed by the
   module's path from the root module's folder. Every finding's path is relative to the
   directory the command was run in. Module headings and the paths of skipped folders print with
   forward slashes on every host; a finding's path and the folder in the command that reproduces
   a failed test use the host's separator. That folder is put in single quotes when it holds
   other characters than letters, digits, `/`, `.`, `_` and `-`. Each check's section after the
   summary is then headed by the check and the same path, `<check> · <path>`, and those of the
   root module `<check> · .`. One `Result:` line covers the whole run.
4. **Findings are grouped by rule.** The rule's reason and fix are printed once, then its
   findings, one to a line; a finding with a position prints as `file:line:col  message`, so that
   editors and scripts can read them.
5. **The reason and the fix come from the rule's ledger row** (section 9). A rule with no row has
   no message and cannot ship. For the seven checks that are not lint rules the row supplies the
   reason, and for `tidy`, `crap` and `deadexport` the fix too; the location and the other fixes
   come from the tool:
   - `tidy` prints its diff and `Fix: go tool floor fix`;
   - `compromised` prints, for each dependency, at the line of `go.mod` that requires it, or that
     replaces it when the covered version is a replacement's (the file alone when that line is not
     found), the `MAL-` identifier (the record's `id`, or the entry of its `aliases` that begins
     with `MAL-`), the `go.mod` require line, or the `replace` line when the covered version is a
     replacement's, or both when a `replace` applies to a covered required version, and the
     versions the report covers, and says what to do before the tests or the program are run, and
     whom to tell if the code already ran (section 6.4); when the covered version is an indirect
     requirement's, one more line names `go mod why -m`; two records that count and name one
     `MAL-` identifier are printed once, with the versions that each of them covers; it also names
     each record that could not be read or that holds a value it does not know, whatever the
     outcome, but for an unknown value for a dependency that the same record covers (section 6.4);
     when the archive keeps it from a verdict, it prints the text that section 6.4 gives for that
     case, with or without the setting;
   - `build` prints the compiler's or vet's position and message, an import cycle and two packages
     in one folder as the Go command's own lines, and a malformed build line as the file and the
     message;
   - `vulnerabilities` prints, for each advisory, the module and version, its status, the call site
     when it is `called` and has one or, for a module that is not the standard library, the `go.mod`
     require line, and the `Fix:` line, `go get <module>@<fixed>` or, for the standard library, the
     fix of section 6.2, rule 4; the advisories past grace as one group of the row
     `vulnerabilities`, the warnings and those with no published fix after it;
   - `test` follows rule 9;
   - `crap` takes its reason and its fix from its row, and its position and message from the
     tool (the crap design, section 5.2);
   - `deadexport` takes its reason and its fix from its row, and its position and message from the
     tool (the deadexport design, section 5.2).
6. **One form of suppression:** `//nolint:<rule>[,<rule>...] // <reason>` at the end of the line
   it is for. Each rule is a lint rule of this floor, in lower case, other than nolintlint, or
   `crap` or `deadexport` while its row is on; the reason has a character one can see.
   Every other suppression
   outside a generated file is a finding of nolintlint. So is a suppression that golangci-lint
   would also apply to the next line, because code or a comment there starts in the column where the
   suppression's comment group begins; an empty line after the suppressed line ends that. So is a
   suppression that matches nothing in every tag set that compiles its file, and a comment that
   silences a rule outside `//nolint`: a linter's own directive, a `//line` or `/*line` comment, and
   a generated-code line outside a comment before the package clause. The check `crap` reports a
   suppression of `crap` that can never suppress anything as a finding of nolintlint (the crap
   design, section 5.3). The check `deadexport` reports a suppression of `deadexport` that silences
   nothing as a finding of nolintlint, printed under the check `deadexport` (the deadexport design,
   section 5.3).
7. **Every run that reaches the checks prints the number of suppressions for each name**, as
   `Suppressions in this repo: <total>`, then `  <name> <count>` for each name with one or more:
   each suppression outside a generated file counts once for each name, as golangci-lint reads
   it, and once under `all` when it suppresses every rule. A Go file of a module that the Go
   command may build, and that cannot be read, stops the run with exit code 2 before the checks.
8. **What cannot be suppressed in the code:** `tidy`, `compromised`, `build` and `test`.
   `vulnerabilities` is relaxed only through the settings file. So is `compromised`, and only
   for the two causes of section 6.4 that the setting covers. `crap` can be suppressed in the
   code, and a folder can be exempted from it in the settings file (the crap design, sections 5.3
   and 5.4). `deadexport` can be suppressed in the code (the deadexport design, section 5.3).
9. **A failed test shows Go's own output for the failing tests**, the shuffle seed, and the
   command that reproduces the failure, on a line that begins `Reproduce:`, in one block for each
   run of section 5, rule 13 that found a failure, the first run's block first. The second run's
   command sets `CGO_ENABLED=0`, has no `-race` and names the packages that failed in that run. A
   test that fails in both runs prints under both. When a test binary dies, the output of each
   test that was still running is printed under the failed package. The `test` line counts the
   tests that skipped themselves and that no run passed or failed, as `1 test skipped` or
   `<n> tests skipped`; the count changes no outcome. `crap` names the tests and the packages
   that failed in its measuring run, with the seed and their `Reproduce:` line, whose command is
   the measuring run's without `-json`, with `-cover` in place of `-coverprofile=<file>`, for the
   packages that failed (the crap design, section 5.2).
10. **Not in 0.1:** colour, flags for more or less output, and GitHub annotations.
11. **Every line of the output is escaped.** Every line passes through one escape as it is written,
    whichever check gave it, a check to come included, and so do the lines of `fix`, of a run that
    stops and of the usage. Each character that Go's `strconv.IsPrint` does not call printable, a
    tab apart, and each byte that is not valid UTF-8, is written escaped as Go quotes it; a quote
    and a backslash are printed as they are. Text that is already escaped is not changed by a second
    pass (section 16). A tab is kept because the Go command's own output uses it, in a diff of
    `go.mod`, a stack trace and a table that a test prints (section 16). A line break inside one
    line that a check gave is written as `\n` and starts no new line; a finding's message of several
    lines is still printed as several indented lines. What a reader of the output meets: colour
    codes that a test writes through `t.Error` or `t.Log` show as text, a carriage return shows as
    `\r`, and characters of other scripts that `IsPrint` refuses print escaped, a cost that the
    maintainer accepted on 2026-11-21: every space but the ASCII one (the no-break space U+00A0, the
    narrow no-break space U+202F, the ideographic space U+3000), the soft hyphen U+00AD, and the
    zero width non-joiner and joiner (U+200C, U+200D), which Persian, the scripts of India and emoji
    sequences use. Tried on 2026-11-22 with go1.27.3, `strconv.IsPrint` is false for each of U+00A0,
    U+00AD, U+200B, U+200C, U+200D, U+202F, U+2028, U+3000 and U+FEFF, and true for U+0020, U+00B7,
    U+00E9, U+6F22, U+1F389 and U+FFFD (section 16). A kinder rule was named and not chosen. The
    texts that gofloor builds from values of the repository or the machine are, as before, also
    escaped where they are built, and there a tab is escaped too: the `reason` of `floor.json`,
    that of `crap` among them, each folder of `crap.exempt` that the listing prints, every module
    path, skipped folder and finding path that the report writes itself, a skipped
    folder's reason, the text of a `go.mod` that cannot be read, the errors that stop a run, the
    `Reproduce:` line, a toolchain's refusal, the cause and the remedy of a gofloor that could not
    run itself again (section 8, mechanic 7), the shuffle seed's error, the fetch's own error, the
    comment of a suppression finding and the name it gives, the paths of a call site and of a
    require line, the lines of `init`, a pinned tool's folder, the errors of the lint configuration
    and of the count of suppressions, the name of each suppression in the count, and the system's
    error when a fix cannot examine or read a file. A path that `init` prints and the system's error
    of a file that `init` cannot write are escaped where they are built. Three forms differ: in the
    lines that `go mod edit -json` printed, in the fetch's own error, in the cause of a gofloor that
    could not run itself again, in the lines of a pinned tool's run that `lint` and
    `vulnerabilities` print when the run could not run, be read or reach
    the vulnerability database, in the error of a call that was to run a pinned tool and could not
    be had, and in the warnings that `fix` prints of the calls of `lint`'s fix, each tab at the
    start of a line, after the two spaces that indent it, is printed as two spaces before the line
    is escaped; and the unknown word of section 4.2 is quoted as Go quotes a string, so its quote
    and backslash are escaped too. The lines a call of `lint`'s fix printed when the call could not
    run are not so printed: they keep a tab, as every line does that is not named here. For a folder
    or a package whose name holds a character that `IsPrint` refuses, the `Reproduce:` command does
    not run as printed. Limits: what the Go runtime prints when gofloor itself panics goes to
    standard error and does not pass through the escape (not tried with a control character); the
    text of gofloor's own panic for a result with no reason or no entry holds the module's path
    escaped where it is built; how a terminal, an editor or a log viewer draws a kept tab or the
    escaped forms was not tried; and of the other characters that move the cursor or the line, the
    vertical tab, the form feed, U+0085 and the backspace, none was tried as a test's output.

## 8. Inside the tool

| Part | Its one job |
|---|---|
| `settings` | Read `floor.json` and resolve the profile and overrides into one policy value, and check each folder that `crap.exempt` names against the files found (the crap design, sections 5.4 and 6.4) |
| `repo` | Find the modules, the build tags and the targets, and what this host can run |
| `tools` | Build each pinned tool when it is first needed and run it, and build the analysis program of `deadexport` from its embedded source the same way (the deadexport design, section 6.1); tell "ran and found things" from "could not run" |
| `checks` | One unit for each check; each takes the repository and the policy, returns its outcome and findings, decides whether it is a gap, and, for `tidy` and `lint`, applies its repair for `fix`: a tidy module file, or formatting (section 4.2); `compromised` asks the part `osv`, which refreshes, reads and matches the OSV archive (section 6.4) |
| `suppress` | Read the comments of a module's Go files: count the suppressions, judge them against the one form of section 7, rule 6, and find the other comments that silence a rule |
| `osv` | The OSV archive for Go: its refresh, its reading and the matching of a module's dependencies |
| `crap` | Judge a module's functions from its files and the profile of the measuring run of the check `crap`, and count those in exempt folders (the crap design, section 6.2) |
| `ledger` | The embedded rule table: tool versions, and each rule's defect class, reason and fix |
| `report` | Produce the text of section 7 and the exit code |
| `scaffold` | `init`: write the starting files once, and say what was written, skipped or to add |

Mechanics:

1. **A tool is built for the host and only then run with the target in its environment.** Each
   tool is built once for each version, build toolchain, system and architecture, into a folder
   of its own in gofloor's cache folder, beside its final name, and takes that name by a rename.
   It is built with `go install <package>@<version>` and `GOBIN` set to a folder of its own inside
   that folder. Setting the target system while building produces a binary for that system,
   which the host cannot run. A host-built golangci-lint analysed a package for Windows
   correctly. In 0.1 the tools are two, golangci-lint and govulncheck; `compromised` needs none
   (section 6.4). `deadexport` needs a program of gofloor's own, which is not pinned: gofloor
   writes its source, embedded in gofloor's module, into a folder of its own in the cache folder,
   whose path names a hash of that source, the build toolchain and the host's system and
   architecture, builds it there with `go build -mod=readonly`, puts it in place by the same rename,
   and runs it as a tool (the deadexport design, section 6.1).
2. **The adopter's code is checked under the Go toolchain its own `go.mod` names.** For each module
   gofloor takes the newer of the `toolchain` line and the `go` line (a `go` line without a patch
   number means that release's first version), as the Go command itself chooses (read in its source,
   section 16). It sets `GOTOOLCHAIN` to that toolchain for every Go command and every tool that
   reads that module's code, whatever Go the host has. So a local run and CI use the same compiler,
   the same `go vet` and the same standard library. Before it sets `GOTOOLCHAIN`, gofloor refuses
   two kinds of module. One is a module whose `go` line or toolchain is of a Go release this version
   was not proven with (section 14, point 11). The other is a module whose `toolchain` line names a
   toolchain older than its `go` line, or reads `default`: golangci-lint takes the `toolchain` line
   as its target Go version when there is one, and for `default` its own fallback, Go 1.22 (read in
   its source, section 16), so its target would differ from the toolchain gofloor sets. `go mod
   tidy` keeps an older `toolchain` line and removes `toolchain default` (section 16). The
   maintainer chose this refusal on 2026-11-19, over setting golangci-lint's own Go version for each
   module, which was not tried. Every check of a refused module, even one with no packages, is
   `error`, as when its toolchain cannot be had, and the cause is printed once under its first
   check: the supported releases for the first kind, and for the second, addressed to the
   repository's owners, that the `toolchain` line is to be removed or raised. When the `go` line is
   missing or cannot be read, the `toolchain` line is still judged, so that the owners see every
   cause in one run; a line that reads `default` is then to be removed, since there is no version to
   raise it to. Both refusals give exit code 2. A tool is built under exactly one toolchain, named
   in `GOTOOLCHAIN` without `+auto`: the newer of the module's toolchain and the toolchain that the
   tool's own module file names in its `go` line, which the ledger's entry for the tool records
   (section 9.2). So one tool version and one module toolchain give the same build on every machine
   and on every day. The bytes of that build also hold the paths of the module cache and of the
   toolchain, so two machines give the same bytes only where those paths are the same. With `+auto`
   the Go command chose a newer toolchain than the tool's module names, from a list it read from the
   network (section 16). The build takes the newer of the two because a tool built by a Go of an
   older release than the toolchain it runs under cannot load the code: a govulncheck built by
   go1.26.0 refused the toolchain go1.27.3 (section 16). golangci-lint refuses such a case by its
   own check: one built by go1.26.0 refused a module that named go1.27.4, with exit code 3 and
   `can't load config`, and gofloor reads that exit code 3 as a check that could not run.
   golangci-lint takes its target Go version from the `go.mod` lines, not from `GOTOOLCHAIN` (read
   in its source). Where the two disagreed, it reported a type error in a file of the toolchain,
   exited with 1 and missed the finding in the code (section 16). So a test checks that, for every
   module gofloor does not refuse, the `GOTOOLCHAIN` it sets equals both the toolchain that the Go
   command chooses from the module's `go.mod` lines and the target that golangci-lint takes from
   them. Both tools of 0.1 name `go 1.26.0`, so for a module of a supported release their build
   toolchain is the module's own. The analysis program of `deadexport` names `go 1.26.0` too, is
   built under one toolchain in the same way, and the ledger records its `go` line (the deadexport
   design, section 6.1). A toolchain the machine lacks is downloaded by the Go command
   (network use 1 of section 12). When a module's toolchain cannot be had, none of that module's
   checks can run (section 4.4). The Go command itself exits with 1 for that, as it does for code
   that does not build (section 16), so gofloor runs `go version` under the toolchain of each module
   that it did not refuse, before the first check. For the toolchain it set and the host's system
   and architecture, it compares the line that `go version` prints with `go version go1.x.y
   <goos>/<goarch>`; anything else means that the module's toolchain could not be had. A host Go
   whose version line carries more than `go1.x.y` (an `X:` field, for example) is not the toolchain
   of that name; the Go command then switches to the toolchain of that name, as for any toolchain
   the host is not (section 16; read, not tried). A limit: a file on the `PATH` named after a
   toolchain runs in its place, before the cache and before a download, and the Go command checks
   nothing about it; a comment in its source names toolchains installed through `golang.org/dl` as
   one use (section 16). The probe catches such a file only when it prints something else. A machine
   whose `PATH` holds a false Go binary is outside what gofloor can guard. When a tool that is not
   built yet needs a build toolchain that cannot be had, the checks that use that tool could not
   run. One case is outside gofloor: when the root module's `go.mod` names a toolchain newer than
   the Go that runs `go tool`, and the Go command cannot get it, the Go command fails before it
   starts gofloor, with its own message and exit code 1 (sections 4.4 and 16). A file on the `PATH`
   named after that toolchain runs instead of gofloor, and its exit code is the run's (section 4.4).
   A root module that names an older toolchain is probed like any other. The header prints the root
   module's toolchain, and a nested module that names another prints it in its own heading. When the
   modules name more than one release, the header of `check` ends with the Go that read the code, as
   in `read by go1.27.5` (mechanic 7).

   Before the first check, when a check of the run needs a module's dependencies, gofloor fetches
   them with `go mod download`, reading a copy of `go.mod` and `go.sum` in a temporary folder so
   that the module's own `go.mod` and `go.sum` are not written. When the fetch fails, the checks
   that need the dependencies, `tidy`, `build` and `test` among them, could not run, also in a
   module with no packages; `compromised`, which reads only `go.mod`, runs.
3. **The lint configuration is assembled on every run from the ledger rows** and written outside
   the repository, as JSON. It sets golangci-lint's path mode to absolute paths, which gofloor
   prints relative to the directory the command runs in (section 14, point 7). A layer (section 2,
   point 17) will supply more rows. Rows are the extension point for rules, and they are the
   reason the configuration is never a hand-edited file. How a layer adds a check is designed
   with layers; 0.1 assumes nowhere that the eight checks are the only ones.
4. **The clock is passed in, and so is the lookup of a module version's date**, so that grace
   periods are tested with fixed dates.
5. **Checks run one after another** in 0.1.
6. **Deliberately absent:** plug-ins, checks defined by the adopter, and merging of
   configurations.
7. **gofloor reads a module's code with a Go that is not of an older release than the module's
   toolchain.** It parses files itself, with the parser of the Go that built it. When a module's
   toolchain is of a newer release, `check` has the Go command build gofloor again under the newest
   such toolchain that can be had, by `go tool -n`, in the folder and with the environment it was
   started with, but for `GOTOOLCHAIN`, `GOROOT` and `PWD`. It starts that file in its own place (on
   Windows, as its child) when the file's build record says that it is the same gofloor, built by a
   Go of that release or later, and the file is as long as its own headers say. Where that cannot be
   done, each check of such a module is `error`, with the cause and the remedy under the first, as
   when its toolchain cannot be had. `fix` needs none of this (the newer-go design).

Every Go command gofloor runs, but the one that builds gofloor again (mechanic 7), which gets
`GOTOOLCHAIN`, an empty `GOROOT` and `PWD` alone, gets `GOTOOLCHAIN`, `GOWORK=off`,
`GOFLAGS=-buildvcs=false`, `GOEXPERIMENT=,`, `GOFIPS140=off` and `PWD`, set to the folder it runs
in, in place of the environment's values, so that the Go command names the module's folder as
gofloor does, a link's spelling included; analysis also gets
`GOOS=linux`, `GOARCH=amd64`, `GOAMD64=v1` and `CGO_ENABLED=0`, and the test run, both its runs and
its C compiler probe, the host's `GOOS` and `GOARCH`, `GOAMD64=v1`, `GOARM64=v8.0` and its own
`CGO_ENABLED`, and the measuring run of `crap` the host's `GOOS` and `GOARCH`, `GOAMD64=v1`,
`GOARM64=v8.0` and `CGO_ENABLED=0` (the crap design, section 6.1). A tool's build gets the
variables every Go command gets, with `GOTOOLCHAIN` set to the build toolchain, and the host's
`GOOS` and `GOARCH`, `CGO_ENABLED=0`, `GOAMD64=v1`, `GOARM64=v8.0` and `GOBIN` in place of the
environment's values. A tool's run gets what analysis gets, with `GOTOOLCHAIN` set to the module's
toolchain, and also `GOROOT` set to that toolchain's folder, its `bin` folder first on `PATH`, `PWD`
set to the module's folder, `GOPACKAGESDRIVER=off` and no `GOVERSION`; golangci-lint also gets
`GOLANGCI_LINT_CACHE`, a folder beside the tool's file, and neither `GOLANGCI_DIFF_PROCESSOR_PATCH`
nor `GOLANGCI_LINT_CACHEPROG`. Every other variable of the environment passes through unchanged; of
the machine's settings, those that gofloor relies on are the ones for fetching: the proxy, the
checksum database and the private-module settings. So, the second build of gofloor apart, a
workspace file (`go.work`) is not used and each module is checked alone, the author's `GOFLAGS` is
ignored whole, and code that builds only with an experiment set does not pass `build`. A machine's
`GOAMD64` or `GOARM64` is ignored too, so a test file behind `amd64.v2` or higher, or `arm64.v8.1`
or higher, never runs; on other architectures their own level variables, such as `GORISCV64`, pass
through, and those hosts are expected to work, not verified (section 9.4).

Where gofloor writes: into the repository only through `fix`, through `init`, the starting files at
the module's folder and the git root, each only when no file and no link is at its path, and
through the fetch's temporary folder, and the folder of a measuring run of `crap`, when the
system's temporary folder lies inside the repository; into Go's own caches; into the user's cache
folder (built tools, with the folders of their builds and golangci-lint's own cache; the analysis
program of `deadexport`, with the folder into which its embedded source is written for its build;
the OSV archive with the temporary file of a refresh and its state file; and the assembled lint
configuration, named by its content); and into a temporary folder for each module's fetch, in the
system's temporary folder, removed after it. For each measuring run of `crap` it writes a folder
that `os.MkdirTemp` makes in the system's temporary folder, with mode 0700, which holds the run's
profile and is removed when the check returns; a run that is killed can leave it (the crap
design, section 6.3). The analysis program of `deadexport` writes nothing (the deadexport design,
section 6.1). None needs administrator rights.
Every folder that gofloor makes in its cache folder has mode 0700. The Go command and govulncheck
also write Go's telemetry counters under the user's configuration folder. A cache folder that is not
an absolute path is not used, so that nothing is written inside the folder the run is in; with no
cache folder, `lint`, `deadexport` and `vulnerabilities` could not run, and `compromised` then
has the archive's
gap (section 6.4), whose text gives that cause where a refresh's cause would be.

The size is estimated at about 1,500 lines with tests besides. The estimate predates gofloor's
own reading of the OSV archive (section 6.4).

## 9. The ledger and how the tool proves itself

### 9.1 The rule for a tool or a rule set

To get in, it needs a row with all of these:

1. A defect class in one sentence, something an agent or a junior plausibly writes.
2. A broken fixture that it rejects for the stated reason.
3. No overlap: nothing already admitted rejects that fixture, though in real code two rows may
   report almost every case of each other, each alone only on a narrow case (section 9.5).
4. Numbers from real code: for a lint row its findings on each of rollproof and the canary, for a
   row of another check its run time on each, and for a lint row a read sample that says how many
   findings would be fixed (from 0.4 also on the template's sample program). The rows `crap` and
   `deadexport` hold all three: their findings, their run time and a read sample (the crap design,
   section 7.1; the deadexport design, section 7.1).
5. A failure message the literal author can act on.
6. It is built through Go and runs on all three hosts, or the row says it runs in CI only and
   why that is worth it.

It stays while all of these hold, checked at every release:

- Its fixture is still rejected, and by it alone.
- Suppressions stay low. Each names its rule, so noise is counted for each rule across the
  adopters the maintainer can read; how counts arrive from other adopters is decided before
  version 1 (section 13.4).
- Its upkeep stayed within its share.
- Upstream supports code of both Go releases gofloor supports. A newer Go that the tool needs
  for its own build is fetched by the Go command (section 4.1) and does not break this.

A gate that works leaves little trace, so "it stopped finding anything" is not a test for
removal. The maintainer decides on the row; an agent gathers the evidence. Each rule set inside
golangci-lint gets its own row and its own fixture.

### 9.2 The ledger file

One file, embedded in gofloor. Each row holds the rule's name and its check; the tool that finds it,
by name; the defect class, the reason and the fix; the rule's own settings; the fixture's path and
the text expected in the output; and the evidence (findings, run time, read sample, date). The
evidence holds the day of the measurement; the commit measured and the toolchain line written
beside it; for each of the two repositories of section 9.1, point 4, a lint row's findings as the
sum over its modules, and, for a row of another check, its run time as the sum over its modules of
the median duration that the summary prints; for a lint row the read sample as two numbers, those
read and those that a fix would repair; and, for a number not measured, a sentence that says why.
The rows `crap` and `deadexport` hold their findings, their run time and their read sample together,
in those forms (the crap design, section 7.1; the deadexport design, section 7.1). The ledger also
holds a table of the tools built through Go, each with its pinned version and the toolchain its
module file names, and only those are compared with the tool's module file. Beside it the ledger
names the analysis program of `deadexport`, with the version of golang.org/x/tools it builds with
and the `go` line of its module file, and a test holds the two equal to that file, `go.mod.txt` (the
deadexport design, section 6.1). A row's fixture is its proof-2 fixture (section 9.3); the row's
other fixtures are proven by proof 1. The rows of the seven checks that are not lint rules hold a
reason, and those of `tidy`, `crap` and `deadexport` a fix too; the location and the other fixes
come from the tool (section 7, rule 5). The rows of `tidy`, `build` and `test` name the Go command,
and the rows `compromised`, `crap` and `deadexport` name gofloor itself. The readable ledger
document is generated from this file as `docs/ledger.md`, by
`go test ./internal/ledger -run TestTheDocumentMatchesTheLedger -update`, and a test fails when the
two differ. Another test fails when a pinned tool's toolchain differs from the `go` line of its own
module file (section 8, mechanic 2).

### 9.3 Three proofs for every row

1. **It rejects its fixture.** A small module with the defect must fail with exit code 1, naming
   this rule at the expected line with the row's message.
2. **It alone rejects it.** With this row switched off, the same fixture must pass: the run's
   last line begins `Result: PASS`, and the check of every other row has an `ok` or `gap` line,
   so that a check that did not run does not count as a pass. "Switched off" means the test
   harness's ledger without that row. For `build` the fixture is a `go vet` defect; a compile
   error is proven by proof 1 alone.
3. **The clean module still passes.** One shared module without defects stays green with every
   row on, and its `test` line reads `ok` or `gap`. In 0.4 it becomes the template's sample
   program.

Proof 2 accepts `ok` or `gap` for the check of every other row, and proof 3 for the `test` line;
but a fixture of the crap design's section 7 that is proven as a passing run must read `crap ok`,
where a gap does not count as a pass (its section 7.2).

The fixtures sit under `testdata`, so that neither the Go command nor gofloor's own check treats
them as part of gofloor.

Checks that depend on dates and on outside data run against fixed data: a small local advisory
database with fixed dates, which govulncheck reads through `-db file://<dir>` (section 16); fixed
dates for the fixed versions; a fixed clock; and a small local archive that holds a made-up `MAL-`
report for the harmless dependency of the `compromised` fixture, with the copies of it that prove
the reading and which records count (section 6.4). The test harness gives gofloor a cache folder of
its own, which holds the fixed archive and a state file that sets the time of the last successful
refresh, so that a refresh happens only where a proof needs one. A run whose archive fails the
reading refreshes whatever that time (section 14, point 8), so the proof with a damaged record runs,
for example, with the network cut off, as the proofs of the advisory data's gap do: the refresh
fails, the damaged archive stays in use, and the check exits with 2 (section 6.4). The archive is
`all.zip` and the state file `state.json`, in the folder `osv` of gofloor's cache folder, which is
`gofloor` in the user's cache folder and, in the tests, the harness's own. A proof that resolves the
`compromised` fixture's dependency skips, and says why, where the toolchain under test cannot be
reached from a module cache of the test's own, which holds no toolchain: where it is neither the Go
that runs the tests nor in the machine's module cache, or where the system refuses the symbolic link
that puts it on the `PATH`. One job also runs `vulnerabilities` and `compromised` against the live
sources, with the real typosquat for `compromised`. The named gaps are tested by provoking them: the
Go database's gap with its real address made unreachable through a local proxy address that refuses;
the advisory data with the network cut off after Go's caches are warm and the tools are built
(without a module's toolchain none of its checks run), once with no OSV archive, which is the gap,
and once with one, which proves that a failed refresh keeps the archive on disk in use (section
6.4); the race detector with the C compiler disabled, on the Linux and Windows jobs; the gap for
test files that need the race detector or cgo, with the C compiler disabled too, on those jobs and
on the macOS job; and the host gap with a fixture that builds only for Linux, and with one that
holds a Linux-only test file beside other code, on the macOS and Windows jobs; and the gap of
`crap` with a fixture whose function of 5 branches lies in a file for Linux alone, on the macOS
and Windows jobs too (the crap design, section 7.3). On macOS the race
detector needs no C compiler, so its gap cannot be provoked there. The provoked race gap proves that
gofloor decides before the tests run: with no C compiler, Go's own exit code reads like a failing
test (section 16). The second run of section 5, rule 13 is proven by two fixtures that must fail the
check: one whose failing test sits in a test file behind `!race` beside other code, and one whose
failing test is in a package that the first run leaves out whole.

Four proofs are of the systems and not of a row, and they need the jobs of section 9.4, for what
this host does not give. The subtest that needs a socket at a Go file's path makes its module in a
short temporary folder, so that the socket's path fits on every system, and it skips, saying why,
where the socket is refused still. A module folder reached through a symbolic link is a proof of its
own: the run is made in the link's folder, with `PWD` the link, and the finding's path is relative
to the link, with no path that names its target; it skips where the system refuses the link. A test
writes the name `CI` in lower case and wants the run in CI on Windows, where the environment has no
case, and not in CI on another system. The test of a toolchain's link runs a toolchain by the name
that a link on the `PATH` gives it, `.exe` on Windows.

### 9.4 Where the proofs run

On every pull request to gofloor: Linux, macOS and Windows, each with the two supported Go releases,
six jobs. A job's toolchain is the one its fixtures' module files name, because a module is checked
under the toolchain its own `go.mod` names (section 8, mechanic 2); the test harness writes it as
the `toolchain` line of a copy of each fixture, unless it equals the fixture's `go` line, which
`go mod tidy` removes. It is the newest toolchain of the job's Go release when the gofloor version
is prepared, and the evidence pack names it. Each fixture's `go` line names the older supported
release, so that both jobs judge it supported (section 14, point 11); a fixture that proves a
refusal of section 14, point 11 or of section 8, mechanic 2 keeps its own lines. Three more fixtures
are the exception: `testdata/fixtures/deadexport-generic-methods`,
`testdata/fixtures/deadexport-generic-method-bodies` and `testdata/fixtures/crap-generic-method`,
with methods that have type parameters, name `go 1.27.0`, which such a method needs, and every job
holds them, those of the 1.26 release included, under the 1.27 toolchain of the matrix, go1.27.4
today, which their tests name (the deadexport design, section 7.3; the crap design, section 7.3). On
a public repository these runners are free. Each job builds the two tools under its own toolchain,
because both name `go 1.26.0` (section 8, mechanic 2), and also builds the analysis program of
`deadexport`, which names it too (the deadexport design, section 6.1). gofloor must also pass its
own `check` under `strict`: its `go.mod` names `toolchain go1.27.5`, and its repository carries the
`floor.json` of profile `strict`.

gofloor's own workflows are `floor.yml`, `live.yml` and `proofs.yml`, and its Dependabot
configuration is `.github/dependabot.yml`. `floor.yml` is the workflow that `init --profile strict`
writes (section 10), byte for byte, and a test holds the two equal: its job `floor` runs gofloor's
own `check` under `strict` on Linux only, through the `tool` line of gofloor's own `go.mod`, and its
schedule runs the scan each day (the own adoption design). `live.yml` and `proofs.yml` run on a pull
request, on a push to the default branch and on a manual dispatch, with permission to read the
repository only, and each has a concurrency group that cancels an earlier run of the same pull
request. `live.yml` holds the job `live`, which runs the two tests against the live sources (section
9.3), with a timeout of 10 minutes. `proofs.yml` holds two jobs. The first, `proofs`, is run once
for each of the three systems and each of the two releases, which are the six above, with a timeout
of 30 minutes, of which the tests of one package may take 20. The job `proofs` sets `GOTOOLCHAIN` to
the toolchain of its matrix in the job's environment (section 8, mechanic 2), so that the run of the
older release is under that release and not under the one gofloor's `go.mod` names. Its steps fail
on a file that `gofmt -l` prints, on `go vet`, and on a failing test. The step after the tests
writes the time of each package and of the 20 slowest top-level tests to the log and to the job's
summary, also when a test failed. It holds no limit and never fails the job, since the same tree
took 588 s in one run and 794 s in another on the Windows job of 1.26. The last step compares the
tests that skipped, one name to a line in byte order, with `.github/skips/Linux.txt`,
`.github/skips/macOS.txt` or `.github/skips/Windows.txt`, the file of the runner's own system: a
skip that its file does not hold fails the job, and so does a line of the file that no test skipped.
The crap design's section 7.4 has each proof that holds on some jobs only skip on the others and
join that system's file; the build instead wrote each proof of the row `crap` to assert the outcome
of the host it runs on, so none skips and these files gain no name for it.

The second job of `proofs.yml`, `proofs-passed`, is the one name that a rule on `main` can require
for all six: the names of the six hold the toolchains and change with each new one. It needs
`proofs`, runs also when a job of it failed or was cancelled, and fails unless the result of
`proofs` is `success`. A test holds these three. The job must run then, because GitHub's
documentation says that a skipped job reports success (Read, section 16); the trials there, where a
failing job of the same name stood beside the skipped one, do not cover this case. The maintainer
approved on 2026-12-30 to require it on `main` beside `floor`.

"Supported" means these jobs pass on that system. Anything else is written as "expected to work,
not verified": at the start, processor architectures other than the one each runner offers, and
Windows without administrator rights (section 12).

### 9.5 The candidate rows for 0.1

The rows are proposed here and earned in the build. A rule that cannot produce a fixture it alone
rejects is dropped and reported to the maintainer.

Checks that are not lint rules: `tidy`, `compromised`, `build` (compile, and `go vet`),
`vulnerabilities`, `test` (pass, race, shuffle).

Rule sets of golangci-lint 2.15.0, with the findings of 2026-11-18 on rollproof and on the canary
(errcheck not counting console prints; exhaustive taking a `default` case as exhaustive):

| Rule set | rollproof | canary |
|---|---|---|
| errcheck | 62 | 31 |
| gofumpt (formatter) | 60 | 12 |
| modernize | 38 | 51 |
| noctx | 22 | 13 |
| thelper | 21 | 28 |
| forcetypeassert | 16 | 60 |
| predeclared | 14 | 18 |
| unparam | 7 | 9 |
| staticcheck | 6 | 13 |
| errorlint | 4 | 4 |
| musttag | 4 | 0 |
| exhaustive | 3 | 12 |
| dupword | 1 | 0 |
| errchkjson | 1 | 3 |
| gocritic | 1 | 6 |
| ineffassign | 1 | 0 |
| nilerr | 1 | 6 |
| bodyclose | 0 | 42 |
| makezero | 0 | 4 |
| unused | 0 | 4 |
| wastedassign | 0 | 2 |
| recvcheck | 0 | 1 |

With no finding on either: copyloopvar, durationcheck, gocheckcompilerdirectives, goimports
(formatter), misspell, nilnesserr, nolintlint, reassign, unconvert, usetesting. These enter on
their fixture alone or not at all. nolintlint is needed for rule 6 of section 7 whatever it
finds. It runs at its defaults: golangci-lint reports a suppression that matches nothing, and its
other reports are printed as they come, so a space after `//` is reported twice, by the scan and
by nolintlint.

That is 32 candidate rule sets of golangci-lint: its five defaults less `govet` (section 5, rule
8), 26 more, and two formatters. `intrange` was in the measured set, with 3 findings on rollproof
and 13 on the canary, and is not a candidate: `modernize` reports the same loop (section 16), so
no fixture could be its alone. The totals of section 3 include it. `errchkjson`'s fixture is a
`json.Marshal` whose error is assigned to the blank name, which `errcheck` does not report.

Still to evaluate, each as a task of its own with a proper read sample and a tuned
configuration: nilaway and gosec.

One row carries a known risk. golangci-lint's maintainers recommend their released binaries and
say that installs from source "aren't guaranteed to work" (section 16). gofloor builds it from
source at one exact version, because nothing else passes through a network that allows only a Go
module proxy. The proofs of 9.3, on three systems and two Go releases, are the test that the
maintainers say such a build lacks. If a release of golangci-lint does not build this way,
gofloor does not move to it. Support for a new Go release starts when every pinned tool passes
the proofs with it; until then the two releases before it stay supported (section 11, point 6).

### 9.6 A release is an evidence pack

An agent prepares it, and the maintainer approves or rejects it:

- The version changes.
- The proofs green on all six jobs.
- Findings before and after on rollproof and the canary (from 0.4 also on the template's sample
  program), and how many the tools fix themselves.
- Suppressions for each rule in the adopters.
- Upkeep: the maintainer's time spent on each tool since the previous release, against the
  tool's share, which the maintainer sets in the first pack. The analysis program of `deadexport`
  is counted beside each pinned tool (the deadexport design, section 6.1).
- Performance:
  - for each check, wall time and CPU time, the median of five runs with warm caches, on the
    same repositories;
  - for each lint rule, its cost on rollproof, measured by switching each off in turn, with an
    empty golangci-lint cache for each run; a rule whose difference lies inside the band of the
    full runs is reported as inside the noise;
  - a first run on a clean machine: build time for each tool and for the second build of gofloor
    (section 8, mechanic 7), download size, disk use, and the time to a passing check against the
    five minutes of section 2, point 5;
  - peak memory for each check, where the system reports it;
  - for each host system, the duration of the proofs;
  - every number beside the previous release's, with the change in percent. A slowdown above 20%
    is explained in the notes, and the maintainer decides whether it ships.

## 10. `init` and the starting files

`init` writes each file once and never overwrites one. It prints what it skipped and what to add
by hand.

| File | Content |
|---|---|
| `.github/workflows/floor.yml` | One job named `floor`: checkout, set up Go from `go.mod`, run the check |
| `AGENTS.md`, and a one-line `CLAUDE.md` that imports it | The instructions below |
| `.gitattributes` | Line endings fixed to LF, so that a Windows checkout does not fail formatting |
| `.github/dependabot.yml` | Proposes updates for Go modules, indirect ones included, and for the workflow's actions |
| `floor.json` | Only with `init --profile strict` |

The workflow:

- **Triggers:** pull requests, pushes to the default branch, a schedule, and manual runs.
- **Actions are pinned by commit**, at the commits gofloor's own workflows pin them at, and a
  test holds the two equal. The workflow's permissions are read-only.
- **Pull requests and pushes run `go tool floor check`.** The schedule and a manual run execute
  the scan, `go tool floor check vulnerabilities compromised`: the two checks whose answer can
  change without a commit. `build` runs before `vulnerabilities`, which needs compiled code.
  `crap` is a third check whose answer can change while the code does not, since a function whose
  path depends on map order, scheduling, the time or randomness can run a different number of
  statements on each run (the crap design, section 4.6 and trial 24); the scan does not run it
  (its section 5.5). `test` is a fourth, for a test with a data race or one whose result depends
  on scheduling or the time (section 5, rule 11); the scan does not run it either.
- **The schedule line is the third dial.** `init` writes a weekly schedule (Mondays, UTC) and,
  with `--profile strict`, a daily one, at a minute that is not the start of an hour. The tool
  never reads the workflow. An adopter who wants another frequency edits that one line, and an
  adopter who changes the profile later changes it too; the README says so. A looser schedule
  shows in the workflow's diff and is judged in review, because the reason rule of section 6.3
  cannot cover a file the tool does not read.
- **A red scheduled run is the notice.** GitHub's own notification for a failed run is the only
  channel in 0.1, and it goes to one person: whoever created the workflow or last changed its
  schedule line (section 16).
- **`floor` is the job to require** before a merge. That is a setting of the repository, which
  gofloor cannot make; the README names it.

The workflow's text gives these lines. A job-level `if` holds a push to the default branch: the
event's name is not `push`, or its `ref` is the format `refs/heads/{0}` with the repository's
default branch, because the `github` context is documented for `on` only under `on.workflow_call`
(section 16). The two schedule lines are `- cron: '23 6 * * 1'` and, with `--profile strict`,
`- cron: '23 6 * * *'`. The job has `timeout-minutes: 30`, so that a hung check costs half an hour
of a billed runner and not the 360 minutes of the default, and its checkout carries
`persist-credentials: false`, so that the token is not left in the checkout.

The instruction file:

```
## Quality floor
Before every commit, run `go tool floor check` and make it pass.
- Run `go tool floor fix` first. It tidies `go.mod` and `go.sum` and formats the code.
- Never weaken the floor to get to green. Do not edit `floor.json` or delete a test.
- A suppression is `//nolint:<rule> // <reason>` on the one line it is for.
  The reason says why the rule is wrong here.
- Exit code 2 means the check could not run. Do not change code to fix it.
  Report the output.
- If `go tool floor check` prints no `Result:` line, it did not start. Do not change
  code to fix it. Report the output.
- `crap` names a function with too many branches for the share of it that tests
  run. Add tests that run those branches and check their results, or split the
  function. From 30 branches, split it.
```

It is a plain file, so that any coding agent can use it. `init` never overwrites a file, so an
adopter of 0.1 lacks its last item, on `crap`, and the finding's own `Fix:` line has to be enough,
and is written to be. gofloor's own repository holds the file as `init` writes it, and a test holds
the two equal, so its copy changes in the commit that changes the text (the own adoption design,
section 6).

An existing project comes in with four commands:

```
go get -tool github.com/nzneit/gofloor/cmd/floor@v0.1.0
go tool floor init
go tool floor fix
go tool floor check
```

`init` finds the git root by walking up from the module for `.git`; with none, the module root
counts as the git root. When the module is not at the git root, `init` does not write the
workflow. It prints the file to place at the git root, with the working directory set. In that
case it also prints `.github/dependabot.yml` for the git root, with the `directory` of the Go
modules entry set to the module's path and that of the actions entry set to `/`, and does not
write it at the module root (section 14, point 2). `init` exits 0, also when it skipped files,
and 2 when it could not write a file.

The Dependabot file's text holds `version: 2` and two entries, `gomod` and `github-actions`, each
with `directory: "/"` and `schedule:` with `interval: weekly`; the `gomod` entry also holds
`allow:` with `- dependency-type: all`, which reaches the dependencies of direct dependencies
(section 14, point 1). A file that is printed is not written: each comes after a line
`--- <path> ---`, with its whole text and an empty line after it, the workflow's with the working
directory set to the module's path, and the `gomod` entry's `directory` a `/` and then the
module's path. The last line before `Result:` says that to make the job `floor` required before a
merge is a setting of the repository, which gofloor cannot make.

Two limits:

- GitHub switches off scheduled workflows in a public repository after 60 days without activity
  (section 16). The quietest repositories lose the scheduled scan. Nothing in the tool can fix
  that; the README says so. A report in GitHub's community forum says the rule stops the whole
  workflow, its pull-request job included; it is not verified (section 16).
- GitHub may delay a scheduled run under load and may drop it (section 16). A dropped weekly run
  means a week without a scan. `init` writes a minute away from the start of the hour for that
  reason.

## 11. Versions and releases

1. **One number covers everything:** tool versions, rules and profile values. An adopter records
   one gofloor version in one place.
2. **The number says whether new failures are possible.**
   - Patch: code that passed still passes.
   - Minor: may add findings, through a new or changed rule or a newer tool.
   - Major: changes what the adopter touches, such as the settings, a command or what a profile
     means. A new object of `floor.json` that is optional, as `crap` is, comes in a minor, since
     nothing the adopter already touches changes (the crap design, section 8).
3. **Every minor ships its numbers** (section 9.6).
4. **New failures arrive only by choice.** Code that passes at a pinned version passes at that
   version for good, because every run uses the toolchain that the adopter's `go.mod` names
   (section 8, mechanic 2). The exception is section 6: advisories are live data and not part of
   a release. `crap` is one more check whose answer can change while the code does not: a
   function whose path depends on map order, scheduling, the time or randomness can run a
   different number of statements on each run (the crap design, section 4.6 and trial 24).
   `test` is another: a test with a data race, or one whose result depends on scheduling or the
   time, can fail on one run of the same code and pass on another (section 5, rule 11). So can
   `lint`, and the counts of `crap` can differ, on a file that only a newer Go release than its
   module's toolchain compiles: gofloor reads it with the parser of the Go that built it, which can
   differ between two machines (section 8, mechanic 7).
5. **No backports.** Only the newest release gets fixes. Old versions keep working, and an
   adopter may skip versions.
6. **Go:** the two most recent releases that every pinned tool passes the proofs with. Support
   for a new Go release starts when that is so; until then the two releases before it stay
   supported. In this document a Go release is a minor line, such as 1.27, and a toolchain is one
   patch of it, such as go1.27.3. A module whose `go` line or toolchain is of a Go release this
   version was not proven with gives exit code 2 (section 14, point 11).
7. **Before version 1 the number is 0.x**, anything may change, and only the maintainer's own
   projects adopt.

An upgrade that adds findings carries its own fixes in the same change. Whether that makes
adopters put upgrades off is what 0.5 is for; if it does, the file of exempted old findings
(section 2, point 6) is designed then. The folder exemption of `crap` is not that file, and is
looser: it takes in every new function, where that file freezes old findings (the crap design,
section 5.4).

## 12. Hosts and network

**Hosts.** Authors work on Linux, macOS and Windows. Adopters' CI is Linux. A Windows author who
uses WSL is a Linux host; WSL is not required.

Windows without administrator rights cannot be reproduced on a hosted runner, which runs with
them. It is held by construction: gofloor never asks for more rights and writes only where
section 8 says. It stays "not verified" until the maintainer runs it on a machine set up that
way, which is a condition for version 1.

**Network.** Three uses and no others:

1. Modules and Go toolchains, fetched by the Go command with the machine's own settings (proxy,
   checksum database, private-module settings), on a first run, on an upgrade, and when a module
   names a toolchain that the tools are not built for yet. The second build of gofloor (section 8,
   mechanic 7) asks for nothing more: its toolchain is a module's own, and its source is what the
   first build used. The first run also builds the analysis program of `deadexport`, so it fetches
   golang.org/x/tools, golang.org/x/mod and golang.org/x/sync, which the program builds with (the
   deadexport design, sections 6.1 and 8). The dates of fixed versions
   (section 6.2) are read the same way. With the default settings, a lookup that the proxy
   cannot answer goes to the module's own origin. The Go command checks every toolchain
   download against the checksum database. `GONOSUMDB` did not exempt a toolchain, so
   `GOPRIVATE` does not either (not tried). With `GOSUMDB=off` it refused every toolchain but
   the host's own, also one already in the cache, under an exact name and under `auto`. Only a
   `GOPROXY` that is one `file://` folder changes that, apart from an exception in the source
   for the proxy's own use (`GIT_HTTP_USER_AGENT` naming `proxy.golang.org`; not tried): then
   `GOSUMDB=off` or `GONOSUMDB=golang.org/toolchain` let a toolchain in, also with no network,
   and a second entry after the folder, even `off`, took that away. So a machine that needs
   `GOSUMDB=off` gets toolchains only from one local folder (apart from the exception above),
   which must then hold every module that gofloor, its tools and the adopter's code need and the
   module cache lacks (inferred, not tried). A folder that also holds the checksum database's
   files let a toolchain in with the default `GOSUMDB` and no network (section 16). With
   `GOSUMDB=off` and any other `GOPROXY`, an adopter gets exit code 2 for every module that
   names a toolchain other than the host's (inferred, not run). When that module is the root
   module and its toolchain is newer, `go tool` exited with 1 and did not start the tool; for an
   adopter that tool is gofloor (sections 4.4 and 16).
2. The Go vulnerability database, read by govulncheck itself and not through the Go command, on
   every vulnerability check.
3. The OSV archive for Go, downloaded by gofloor itself for the `compromised` check, through
   the proxy that `HTTPS_PROXY` names unless `NO_PROXY` excludes the host, with the root
   certificates that Go's standard library finds on the host (sections 6.4 and 16).

The only file that gofloor asks for itself is that public file, which names nothing about the
adopter; there is no telemetry. No release binary of a tool is downloaded; Go toolchains come
through the Go command.

What its own requests and the tools it runs reveal:

- The Go command names each module's path and version to the proxy and the checksum database
  that the machine's settings choose.
- With the default proxy, a toolchain archive came from `storage.googleapis.com` after a
  redirect from `proxy.golang.org`, and the Go command then asked `sum.golang.org` for its
  checksum. The toolchain's name and platform go to those hosts (section 16).
- govulncheck downloads the database's index and then asks for each advisory that matches the
  adopter's dependencies, by its ID. The database's server therefore learns which advisories
  apply.
- gofloor asks for one file, the OSV archive for Go. On a refresh that is a whole download when
  it has none; otherwise one `HEAD` request that asks whether it has changed, and a whole
  download when it has or when the answer does not say (section 6.4). The requests name the
  ecosystem and nothing about the adopter, and matching is local, so `compromised` reveals
  nothing about the adopter's modules. The refresh makes the same requests as osv-scanner 2.7.1,
  which a trace showed (section 16), apart from the `User-Agent`, which names gofloor and its
  version, and the `Accept-Encoding: gzip` header of osv-scanner's `GET`, which gofloor does not
  send. Through a proxy, each connection begins with a `CONNECT` request that names the host and
  port. The same requests, made by a trial program on 2026-11-18, were tried against the server
  and through a local proxy (section 16).

Reading the Go database from a whole local copy would make that matching local too. It works
(section 16) and is added when an adopter needs it, together with a setting for the address of a
mirror of either database.

Without a network and with warm caches, every check runs except `vulnerabilities`, and
`compromised` when gofloor has no archive. Each of those is a named gap (section 5.1); for
`compromised`, `floor.json` can make it `unverified` instead, on every run (section 6.4). Warm
caches include, for each toolchain, its checksum lookup in the module cache: a toolchain that
came in with `GOSUMDB=off` from a folder had none, and with the default settings and no network
the Go command later refused it (section 16). A tool that is not built yet could not be built
with the module proxy switched off, also when its modules were cached (section 16), and it was the
same without a network (section 16); the checks that use it then could not run. A source that
answers with an error, or with data gofloor cannot read, is not a gap; it is a check that could
not run (section 4.4). Two fallbacks of section 6 come first. A fixed version whose date cannot
be read starts the clock at the advisory's publication (6.2, rule 2). A refresh of the OSV
archive that fails, whatever its cause, leaves the archive on disk in use (6.4); with no
archive, the failed refresh is the named gap of section 5.1.

## 13. rollproof's adoption and the order of work

### 13.1 What rollproof requires of 0.1

- Two modules (section 5, rule 7). The second showed 60 findings.
- Build tags and Linux-only files: 7 tagged files and 24 files tagged `linux` (section 5,
  rules 3 to 6).

rollproof moved to a repository of its own on 2026-11-27; the nested form of section 10 stays for
the next adopter.

### 13.2 The adoption

It starts after rollproof's current work is merged, so that the two do not meet in one branch.

1. Pin gofloor and run `go tool floor init`.
2. Raise the dependencies that carry vulnerabilities, and the toolchain line.
3. One mechanical commit from `fix`.
4. The remaining findings, fixed or suppressed with a reason.
5. Replace the steps of rollproof's pull-request workflow with `go tool floor check`, using the
   workflow that `init` writes.

Measured while doing it: agent time to reach green (the bar is about a day; more means the floor
is too strict); suppressions for each rule (a rule that mostly earned suppressions is a candidate
for removal, weighed at each release by the rule of section 9.1 that suppressions stay low).
`strict` is run for evidence and not adopted; rollproof stays on `standard`.

rollproof has a repository of its own since 2026-11-27, so step 1 writes or skips every file at
its root, with the weekly schedule of section 10, and step 5 changes only its own workflow folder.
The plan for the adoption is rollproof's own: `docs/plans/2026-11-29-gofloor-adoption/` in its
repository.

### 13.3 The order

| Step | Content | Needs the maintainer's word |
|---|---|---|
| 1 | This spec, then a plan, in the local repository | Review of this file |
| 2 | Build 0.1 with its ledger and fixtures | |
| 3 | Publish the repository and tag a release candidate | Yes: it becomes public |
| 4 | rollproof adopts | The word to push its branch and open its pull request (its plan, 13.2) |
| 5 | Release 0.1 with its evidence pack | Approval of the pack |
| 6 | 0.2, the check `crap`; 0.3, the check `deadexport` and the second build of gofloor; 0.4, the template for new projects; 0.5, the first upgrade that brings findings | Approval of each release's pack (9.6) |

### 13.4 Conditions for version 1

- rollproof and one new project have each taken two upgrades without hand repair. The new
  project is the first real Go project the maintainer starts after 0.4. An upgrade is a move to
  a newer minor release. Hand repair is any change in the adopter beyond the version line and
  what `go tool floor fix` writes. rollproof took its first upgrade, to `v0.3.0`, on 2026-12-31 (end
  of section 2).
- The run on a Windows machine without administrator rights.
- How the organization's machines reach Go modules, Go toolchains and the two databases is known.
  Unless `GOPROXY` is one local folder that holds every module a run needs (section 12),
  `GOSUMDB=off` blocks every Go toolchain but the host's own (apart from one exception for the
  proxy's own use, section 12).
- How suppression counts arrive from adopters the maintainer cannot read is decided.
- The decision on the file of exempted old findings, from what 0.5 showed. The folder exemption
  of `crap` is not that file, and is looser: it takes in every new function, where that file
  freezes old findings (the crap design, section 5.4).

## 14. Open points for the plan

1. **Whether Dependabot proposes a change to a tool's `require` line.** `go get -tool` marks it
   `// indirect`. GitHub documents `allow` with `dependency-type: all`, which for Go modules
   includes indirect dependencies (section 16); `init` writes that. It is proven only when
   Dependabot proposes such an upgrade; it did not propose rollproof's first, to `v0.3.0`.
2. **Whether Dependabot reads a `dependabot.yml` below the root of the repository.** Settled for
   the design and kept as a record. No GitHub documentation that was found says in so many words
   that it does not. GitHub's pages name one place, the `.github` directory of the repository,
   as one path, and the public reader in dependabot-core looks only there (section 16). In the
   nested case `init` prints the file for the git root (section 10), which is right under either
   answer, so the plan owes nothing here.
3. **Scheduled workflows in a private repository.** GitHub's page states the 60-day rule for
   public repositories and says nothing of private ones.
4. **The canary in CI.** `github/gh-actions-lock` is public, and its licence is the MIT licence,
   tracked since its first public release. gofloor reads it at a pinned commit and copies nothing
   from it. If that is not acceptable its numbers are gathered on the maintainer's machine. The
   maintainer accepted on 2026-11-19 that gofloor's public repository names it, and that of its
   findings it publishes only their counts, copying none of its code. Confirmed by the maintainer
   on 2026-11-19: sections 3 and 9 also publish its size in lines, its run times and its memory,
   which copy nothing from it.
5. **The tags left out of discovery** (section 5, rule 3): a tag such as `ignore`, which by
   custom means "never build this file". `cgo` and `unix` are not discovered tags; the Go
   command decides them, and they are judged for the target. Confirmed by the maintainer on
   2026-11-20: the tags `ignore` and `tools` are not discovered; a file behind either is judged
   false and counted on the `build` line (section 5, rule 3). Nor are the tags the Go command sets
   (`<arch>.<feature>`, `gc`, `gccgo`, `race`, `msan`, `asan`, `goexperiment.*`, `boringcrypto`);
   for the target, `gc`, `amd64.v1` and the tag of each default experiment of the toolchain's
   release hold, and the others do not.
6. **A suppression under several tag sets.** Built: a suppression matches nothing only when every
   tag set that compiles its file reports it unused (section 7, rule 6).
7. **Lint paths.** Built: golangci-lint's path mode is set to absolute paths, which gofloor prints
   relative to the folder the command ran in. Tried on 2026-11-22 on linux/amd64 with go1.27.3 and
   go1.26.0: with that mode every file name golangci-lint reports is absolute, whatever the folder
   it runs in.
8. **How often the OSV archive is refreshed.** Accepted on 2026-11-19: at most once a day, from a
   time that gofloor keeps in the state file of section 6.4. Confirmed by the maintainer on
   2026-11-20: at most once a day, counted from the last successful refresh, the one time the state
   file keeps. So after a failed refresh the next run refreshes again: with no network and an
   archive on disk, every run makes one request that fails, and says so. A run with no archive, or
   with one that cannot be opened or fails the reading, refreshes whatever that time. The age of the
   archive file does not serve: gofloor rewrites the file only when the archive has changed, which
   on 2026-11-18 happened within an hour (section 16), so the file's age does not show when gofloor
   last asked. A run whose refresh fails uses the archive it has (section 6.4) and says when a
   refresh last succeeded, the time the state file keeps. It also says why the refresh failed. The
   maintainer chose to check that records are valid JSON when gofloor matches and not in the
   reading, so that a bad record shows on every run (section 6.4), and no bound on how old the
   archive may grow while refreshes keep failing their checksum, as for refreshes that fail for any
   other cause (section 12): both tentatively on 2026-11-18, and as final on 2026-11-19. A bound
   would add a threshold and a new cause of exit code 2 for a failure that the next refresh may
   repair, and the run already says when a refresh last succeeded and why this one failed. A run
   makes at most one refresh, so a refresh that keeps failing is never retried in a loop. A refresh
   replaces the archive only by a rename, after the reading of every record passed (section 6.4), so
   a refresh that is cut short leaves the archive as it was.
9. **The `compromised` fixture without a network.** How the fixture's harmless dependency is
   resolved without a network (accepted on 2026-11-19: a module proxy folder in the test data, named
   through `GOPROXY`). `compromised` reads `go.mod` with `go mod edit -json`, which by its help text
   looks up nothing (not tried), and needs no resolved dependency (section 6.4); the other checks
   do.
10. **Standard-library advisories.** The belief that an advisory for the standard library is never
    published before the toolchain that fixes it was tried on 2026-11-18 and is false (section 16),
    so section 6.2 reads the fixing toolchain's date from its module. That date is when the build of
    the toolchain started, up to eleven days before the toolchain was published, and nothing
    promises that it stays so; a toolchain whose build is started again could carry a later time.
    Accepted on 2026-11-19: the job against the live sources (section 9.3) reads the date of one
    known toolchain and fails when it lies after the day that toolchain was published.
11. **A Go release this gofloor version was not proven with.** What a run does when a module's
    `go.mod` names one. Accepted on 2026-11-19: exit code 2, naming the supported releases. A
    release is judged by its minor line: any toolchain of a supported release is accepted, so that
    raising the toolchain to a fixing patch (section 6.2, rule 4) never gives this. A `go.mod` with
    no `go` line counts as go 1.16, as the Go command reads it, and so as a release not proven.
    Under this rule such a module, like one whose `go` line is below 1.17, never reaches
    `compromised`, whose reading of `go.mod` relies on module graph pruning since go 1.17;
    `compromised` refuses both with exit code 2 too (section 6.4). Read from the rule accepted on
    2026-11-19 above, that a module whose `go.mod` names such a release gives exit code 2, and
    confirmed by the maintainer on 2026-11-19: both the `go` line and the toolchain that gofloor
    sets (section 8, mechanic 2) are judged, because the `go` line sets the language version that
    the tools read and the toolchain runs them, and section 9.4 proves the tools only under
    toolchains of the supported releases and names no proof with an older `go` line. The refusal
    comes before the toolchain probe of section 8, mechanic 2, so gofloor downloads no toolchain for
    such a module; for the root module, the Go command may already have fetched one before gofloor
    started (section 4.4). Confirmed by the maintainer on 2026-11-20: a `go` line other than `1.N`
    or `1.N.P`, and a `toolchain` line other than `go1.N.P` or `default`, are refused as a release
    not proven.
12. **The settings' shape when two values in one object need different reasons.**
13. **Two runs that build the same tool at the same time.** Built: a tool is built into a folder of
    its own beside its final name and then renamed into place; there is no lock. Tried on 2026-11-22
    on linux/amd64 with go1.27.3: in 160 installs, eight at a time, and in 104 kills of a build, no
    partial file was ever seen under the final name. Two runs that refresh or read the OSV archive
    at the same time were tried on 2026-11-18 with a prototype of the steps of an earlier form of
    section 6.4, which kept the archive's hash, on linux/amd64, in a folder on tmpfs (section 16).
    The rename kept the archive whole: no partial archive was seen under its name, and every archive
    left was one that the server had served. A state file written through a rename was never seen
    torn; one written in place was. Either order of the archive rename and the state write could
    leave a hash that differed from the archive, and the next run then read every record again. With
    the state written first, a kill between the two writes left the time of a refresh whose archive
    never arrived, and the next run did not refresh. A run that hashed one archive and read another
    stored a wrong pair, which a later run trusted. Section 6.4 follows from these results; keeping
    no hash, only the time of the last successful refresh, it lets no run trust a wrong pair. Two
    limits are accepted, so that the refresh needs no lock. Each of several runs that refresh at
    once downloads the archive, and the last rename wins: when the archive changed during their
    downloads, the one that was current when the earlier download began can stay in use until the
    next refresh. A run that loaded the state file before another run's refresh, and wrote it after,
    puts back the older refresh time, which costs one more `HEAD`. In the trial a lock around the
    refresh made one download instead of eight; the standard library has no public file lock on
    Windows (read in the source). Not tried: Windows, macOS, file systems other than tmpfs, and a
    power loss.

14. **Peak memory.** It is read from `syscall.Wait4` on Linux and macOS, with the unit measured and
    not assumed, and is not reported on Windows.
15. **The template's step that renames the module**, for 0.4.
16. **The first evidence pack has no previous release** to compare with.
17. **The README and the licence file**, written with the first code. The README says that
    `GOSUMDB=off` blocks every Go toolchain but the host's own, unless `GOPROXY` is one
    `file://` folder (apart from one exception for the proxy's own use, section 12). It says
    that every module that names another then gets exit code 2 (inferred, not run), and that a
    root module that names a newer one makes `go tool` exit with 1 before gofloor starts. It
    names the forms that worked with no network: one folder with `GOSUMDB=off` or
    `GONOSUMDB=golang.org/toolchain`, and one folder that also holds the checksum database's files.
    It says that behind a proxy that intercepts TLS, the proxy's certificate authority must be among
    the host's root certificates, or in the file or folders that `SSL_CERT_FILE` or `SSL_CERT_DIR`
    names; and that on macOS and Windows, since Go 1.27, setting either variable replaces the
    system's verifier when the adopter's `go` line is 1.27 or later (read in the source,
    section 16). It has a section on the day the public OSV archive breaks: the setting
    `compromised.allow_unverified` with its reason, the two causes that it covers, what it
    changes and what it leaves unchecked, and that the run says when the setting is no longer
    needed (section 6.4).
18. **Folders the Go command skips.** A folder that a `go.mod` `ignore` line names, or one renamed
    to begin with `_` or `.`, leaves `build`, `lint`, `vulnerabilities` and `test`, as it leaves
    `./...`. A file that Go's `ast.IsGenerated` marks generated leaves `lint` the same way, and the
    `lint` line counts such files (section 7, rule 1). In 0.1 the output lists nested modules and
    every skipped folder that holds Go files, apart from `testdata` and `vendor` (section 5, rule
    7). Whether such a skip needs a written reason is not decided. Confirmed by the maintainer on
    2026-11-20: the output also lists a folder that is not searched, or one inside it, that cannot
    be read, `testdata` and `vendor` included (section 5, rule 7).

19. **The toolchain for a tool's build.** Settled for the design and kept as a record. Tried on
    2026-11-18 on linux/amd64 (section 16): an exact toolchain name built osv-scanner with the
    host's own go1.27.3, and govulncheck with go1.26.0 and with go1.27.4 from the cache, each by
    exactly that toolchain; and a govulncheck built by go1.27.3 read a module under go1.26.0.
    Under an exact name the Go command also downloaded a toolchain into an empty cache, built
    and vetted a module and built govulncheck with exactly that toolchain, and ran it again with
    no network. A file on the `PATH` with the toolchain's name ran in its place. The probe of
    section 8, mechanic 2 compares the line that `go version` prints, because a file on the
    `PATH` that printed nothing made `go version` exit with 0. The probe catches such a file
    only when it prints something else; a machine whose `PATH` holds a false Go binary is
    outside what gofloor can guard (section 4.4). A `toolchain` line in a tool's module did not
    change the toolchain that built it, and neither tool of 0.1 has one. A golangci-lint built
    by go1.27.3 ran under go1.26.0 and read go1.26.0's standard library. Not tried: macOS and
    Windows, and an organization's own proxy. The proofs of section 9.4 cover the three systems.
20. **A `replace` in the `compromised` check.** Settled: the maintainer accepted on 2026-11-18
    that the required version and the replacement's module version are both matched against the
    records that count, so that either can fail (section 6.4). A replacement by a local folder
    names no module version (by `go help mod edit`; not tried), so then only the required version
    is matched. A `replace` whose left side names a version is matched only when that version is
    the one required (by `go help mod edit`; not tried). Confirmed by the maintainer on
    2026-11-20: when a `replace` with the required version and one with no version both name the
    module, only the one with the version applies, as for the Go command.
21. **A test file that only the host compiles.** Off the target, a package of the module that
    fails to build in the test run counts in the host gap (section 5, rules 6 and 10), on the
    ground that `build` passed for the target. `build` never compiled a file that exists only for
    the host's system, such as `x_darwin_test.go`, so a compile error in one reads as a gap on that
    host and no run reports it as a failure. Found on 2026-11-20; not decided.
22. **What a tool's build takes from the environment.** The two tools are built with the settings
    below, which section 8 gives. The analysis program of `deadexport` is built with the same
    settings (the deadexport design, section 6.1).
    Section 8 said that a tool is built for the host (mechanic 1) and
    that one tool version and one module toolchain gave the same build on every machine and on every
    day (mechanic 2), but its paragraph on the environment gave a tool's build no `GOOS`, `GOARCH`,
    `CGO_ENABLED` or CPU level of its own and passed every other variable through unchanged, so the
    machine's values of these reached the build. On 2026-11-22 the maintainer chose that a tool's
    build gets the host's system and architecture, `CGO_ENABLED=0`, `GOAMD64=v1` and `GOARM64=v8.0`
    in place of the environment's values, which is what the test run gets but for cgo (section 8).
    Tried on 2026-11-22 on linux/amd64 with go1.27.3 and go1.26.0: both tools build with these
    settings and no network, are statically linked, and run. The choice is written into section 8.
    With `GOBIN` set and `GOARCH=arm64`, `go install .` of a small local module was refused with
    `go: cannot install cross-compiled binaries when GOBIN is set`, exit code 1 and nothing written;
    without `GOARCH` it installed (tried on 2026-11-21 on linux/amd64 with go1.27.3 and go1.26.0,
    not with `go install <package>@<version>`; section 16). `go tool` builds a tool that a module
    names for the environment's `GOOS` and `GOARCH` and runs the result as `go run` does, so with
    another system or architecture in the environment `go tool floor` runs a gofloor built for them,
    which the host may not be able to start, and no setting of gofloor reaches that case (read in
    the source of go1.27.3 and go1.26.0, not tried; section 16). A small program that imports `net`,
    built with a C compiler present, was dynamically linked against the machine's C library with
    `CGO_ENABLED=1` and statically linked with `CGO_ENABLED=0` (tried on 2026-11-22 on linux/amd64
    with go1.27.3, not on golangci-lint or govulncheck; section 16). golangci-lint's release builds
    set `CGO_ENABLED=0` (read on 2026-11-22 in its release configuration; section 16); govulncheck
    built with `CGO_ENABLED=0` scanned small modules against a local database (tried on 2026-11-22
    on linux/amd64 with go1.27.3 and go1.26.0; section 16). Not tried: that a cached tool linked
    against one C library fails to start on a system with another, and a tool built with a higher
    `GOAMD64` on an older processor. The maintainer was told two costs. On Linux a tool built
    without cgo looks up host names with Go's own resolver, not the C library's (tried on 2026-11-22
    on linux/amd64 with go1.27.3 and go1.26.0: the built govulncheck says that it uses Go's own
    resolver and that it was compiled without the C library's; section 16), and govulncheck reads
    its database itself (section 12), so on a machine whose name lookup needs something that Go's
    resolver does not implement, the database may not be reached, which is the advisory data's gap
    (section 5.1). And a later tool that needs cgo could not be built this way. The choice takes a
    control from the adopter, and the maintainer suspects that it may have to be taken back later.
    Not chosen: passing the environment through and weakening the two claims of section 8; refusing
    to run when one of the variables is set.

## 15. Not in the first release

- Mutation testing and fuzzing, as opt-ins on packages the adopter names. Mutation testing will
  report and never gate, because some surviving mutants are equivalent to the original code.
  Fuzzing will run on a schedule for a fixed time; a crash fails that run, and the saved input
  then fails the ordinary tests.
- The template for new projects (0.4).
- Layers.
- A git hook.
- Severity as a dial. The Go vulnerability database assigns none.
- An exception for one advisory.
- An exception for one malware record, for a report that names a module by mistake (section
  6.4).
- Reading the Go vulnerability database from a whole local copy.
- The file of exempted old findings.
- Targets other than linux/amd64 as a setting.
- Analysis of cgo code: files that import `"C"` are compiled by the tests where the test run has
  cgo on (section 5, rule 6), apart from a module whose files all import `"C"`, which has no
  packages (section 5, rule 7), and are not vetted, linted or scanned. The maintainer accepted this
  for 0.1 on 2026-11-18 and expects to return to it afterwards (section 5, rule 5). The variant of
  such a package without cgo is tested where the second run tests the package (section 5, rule
  13).
- GitHub annotations, colour, and a second output format.
- Release, signing, software bills of materials, container images.
- Checks of files that are not Go.
- Unused exported types, constants and variables: `deadexport` judges functions and methods only
  (the deadexport design, section 11).

## 16. Sources

The trials, sources and alternatives of `crap` are sections 10, 13 and 14 of the crap design.

Pages read on 2026-11-18, with the sentence each point rests on.

- golangci-lint, "Install", local installation, `https://golangci-lint.run/docs/welcome/install/local/`:
  "Using `go install`/`go get`, "tools pattern", and `tool` command/directives installations
  aren't guaranteed to work. We recommend using binary installation." and "We don't recommend
  using `go tool`." Its reasons: the build uses the local Go version; `go get -u` upgrades
  dependencies; tool dependencies can change the project's own; module hash problems when a
  dependency's tag is recreated; `replace` directives do not apply transitively; an install from
  the main branch is not stable; it is slower.
- Go, "Go Vulnerability Management", `https://go.dev/security/vuln/`, on severity: "For several
  reasons, however, Go avoids using such labels."
- Go, "Go Vulnerability Database", `https://go.dev/doc/security/vuln/database`: the reasons for
  an excluded report are NOT_GO_CODE, NOT_IMPORTABLE, EFFECTIVELY_PRIVATE, DEPENDENT_VULNERABILITY,
  NOT_A_VULNERABILITY and WITHDRAWN. Malicious modules are not mentioned.
- The Go vulnerability database's entry `https://vuln.go.dev/ID/GO-2025-3451.json`: "This module
  is a malicious typosquat, attempting to take advantage of confusion with the
  github.com/boltdb/bolt module." It has no aliases and no fixed version.
- OpenSSF, `https://github.com/ossf/malicious-packages`, the folder `osv/malicious/go` and the
  report `MAL-2025-2545` for `github.com/boltdb-go/bolt`, whose ecosystem is "Go".
- osv-scanner, "Installation", `https://google.github.io/osv-scanner/installation/`:
  "go install github.com/google/osv-scanner/v2/cmd/osv-scanner@latest" and "This requires Go
  1.26.2+ to be installed." Its own module file at 2.7.1 declares `go 1.27.3`; those of
  golangci-lint 2.15.0 and govulncheck 1.10.0 declare `go 1.26.0`; none of the three has a
  `toolchain` line (read in the module cache on 2026-11-18).
- osv-scanner, "Offline mode", `https://google.github.io/osv-scanner/usage/offline-mode/`:
  "Offline scanning checks your project against a local database instead of calling the OSV.dev
  API."
- govulncheck, `https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck`: "Use the -db flag to
  specify a different database, which must implement the specification at
  https://go.dev/security/vuln/database."
- The Go Blog, "How Go Mitigates Supply Chain Attacks" (Filippo Valsorda, 31 March 2022),
  `https://go.dev/blog/supply-chain`: "If a module gets compromised and a new malicious version
  is published, no one will be affected until they explicitly update that dependency". Also:
  "It is an explicit security design goal of the Go toolchain that neither fetching nor building
  code will let that code execute, even if it is untrusted and malicious." And: "There is no
  security boundary within a build: any package that contributes to a build can define an
  `init` function."
- GitHub, "Disabling and enabling a workflow",
  `https://docs.github.com/en/actions/how-tos/manage-workflow-runs/disable-and-enable-workflows`:
  "In a public repository, scheduled workflows are automatically disabled when no repository
  activity has occurred in 60 days."
- GitHub community discussion 66834, "Bug: automatically disabled GitHub Action should not
  affect on:push or on:pull_request", `https://github.com/orgs/community/discussions/66834`,
  read on 2026-11-30 through a web search and not on the page itself: the automatic disabling
  "disables that action for all types of invocation, including (problematically) on:push and
  on:pull_request". It is a user's report, and it is not verified; the search also gave a later
  reply in the thread, on continuous integration that did not run from `on:pull_request`.
- GitHub, "Events that trigger workflows", the `schedule` section,
  `https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows`:
  "The `schedule` event can be delayed during periods of high loads of GitHub Actions workflow
  runs. High load times include the start of every hour.", "If the load is sufficiently high
  enough, some queued jobs may be dropped." and "Scheduled workflows will only run on the
  default branch." On who is notified, it names "the user who last modified the cron syntax in
  the workflow file".
- GitHub, "Notifications for workflow runs",
  `https://docs.github.com/en/actions/concepts/workflows-and-actions/notifications-for-workflow-runs`:
  "Notifications for scheduled workflows are sent to the user who initially created the
  workflow." and "If a different user updates the cron syntax, in the `schedule` event in the
  workflow file, subsequent notifications will be sent to that user instead." The two pages
  differ on who is notified before anyone changes the schedule.
- GitHub, "Configuring Dependabot version updates",
  `https://docs.github.com/en/code-security/dependabot/dependabot-version-updates/configuring-dependabot-version-updates`:
  "Check the `dependabot.yml` configuration file in to the `.github` directory of the
  repository." Neither this page nor the options reference says whether a `.github` folder below
  the root is read.
- GitHub, "About the dependabot.yml file",
  `https://docs.github.com/en/code-security/concepts/supply-chain-security/about-the-dependabot-yml-file`:
  "You must store this file in the `.github` directory of your repository in the default branch
  (typically `main`), at `.github/dependabot.yml` or `.github/dependabot.yaml`."
- dependabot-core, `common/lib/dependabot/config/file_fetcher.rb`, read on 2026-11-18: the
  configuration paths are `.github/dependabot.yml` and `.github/dependabot.yaml`, taken from the
  root of the repository whatever an entry's `directory` is. Only a development script uses
  this reader; no public source was found for the reader of the service on GitHub, so this is
  indirect evidence of what GitHub does.
- GitHub, "Dependabot options reference",
  `https://docs.github.com/en/code-security/dependabot/working-with-dependabot/dependabot-options-reference`:
  under `allow`, `dependency-type: all` is "All explicitly defined dependencies. For `bundler`,
  `pip`, `composer`, `cargo`, `gomod`, `uv`, also the dependencies of direct dependencies." Of
  `directory`: "Define directories relative to the root of the repository for most package
  managers."
- "Open Source Vulnerability format", version 1.9.2, `https://ossf.github.io/osv-schema/`: "A
  version is considered affected if it lies within any one of the ranges or is listed in the
  versions list." On special values: "introduced allows a version of the value "0" to represent a
  version that sorts before any other version." and "limit allows versions containing the string
  "*" to represent "infinity"." On `SEMVER`: "The relation u < v denotes the precedence order
  defined in section 11 of SemVer 2.0." On `limit`: "Sets an upper limit on the range being
  described" and "limit events are typically not necessary for describing numbered (linear) version
  ranges and should not be used." Its pseudo-code admits a range only when `v < evt.limit` for one
  of its `limit` events, or when it has none, and then walks the sorted events: `introduced` when
  `v >= evt.introduced`, `fixed` when `v >= evt.fixed`, `last_affected` when
  `v > evt.last_affected`. "There must be at least one introduced object in the events array."
  "Entries in the events array may be “last_affected” or “fixed” events, but not both."
- The Go module reference, `https://go.dev/ref/mod` (checked word for word against the page fetched
  on 2026-11-18): "The build metadata suffix is ignored for the purpose of comparing versions." Of
  pseudo-versions: "These forms ensure that a pseudo-version compares higher than its base version,
  but lower than the next tagged version." and "Pseudo-versions with the same base version prefix
  sort chronologically." The `go` command "will also remove build metadata suffixes (except for
  `+incompatible`)".
- Read in the Go 1.27.3 source: the Go command orders the versions of every module but `go` and
  `toolchain` with `golang.org/x/mod/semver.Compare` (`gover.ModCompare`, which minimal version
  selection uses). Its vendored copy of that file equals the one in x/mod v0.43.0. That package
  "recognizes vMAJOR and vMAJOR.MINOR (with no prerelease or build suffixes) as shorthands", so
  `v0` is `v0.0.0`, and it orders invalid strings below valid ones. For a module whose only
  replacement has no version, the Go command writes the placeholder
  `v0.0.0-00010101000000-000000000000` (`vN.0.0-...` on a `/vN` path), with "a timestamp below
  any real timestamp".
- Read in the source of govulncheck 1.10.0: it evaluates only `SEMVER` ranges and only
  `introduced` and `fixed`; it drops `last_affected` and `limit` when it decodes a record, does
  not read `versions`, and takes an entry with no `SEMVER` range to cover every version.
- `go mod edit -json` (go1.27.3) on hand-written `go.mod` files gave each version in full and
  without build metadata other than `+incompatible`: `v1.2` as `v1.2.0`, `v1.2.3+meta` as
  `v1.2.3`. It kept `+incompatible` and the placeholder. A replacement by a folder had no
  version. It exited with 1 for `v2.0.0` on a path with no `/v2`, and for `v01.0.0`, `1.0.0`,
  `master` and `v1.0.0-01`.
- Code of 77 lines, standard library only, read SemVer 2.0.0 with no `v` and ordered by precedence.
  On 255,318 strings it accepted exactly what semver.org's regular expression accepts, and differed
  from a copy of `golang.org/x/mod/semver` only on that package's shorthands. On 20,757,136 ordered
  pairs of 4,556 valid versions (the archive's, pseudo-versions of the three forms, `+incompatible`,
  prereleases, build metadata), on 2,000,000 random pairs and in a 90-second fuzz run it ordered
  them as that package does. Given to that package as `v0`, `introduced: "0"` missed
  `v0.0.0-00010101000000-000000000000` and every other `v0.0.0` pseudo-version.
- A range evaluation of 126 lines, standard library only, gave the answer of the schema's
  pseudo-code, transcribed separately and ordered by that package, on 107 hand-made ranges and
  on 208,828 probe versions against the archive's 15,238 Go entries. It departed from it only to
  read as unknown a range that the schema forbids or whose outcome depends on the sort's order of
  a tie, and to match a list by precedence. On the 15 `go.mod` files of the made-up archive's
  trial it gave osv-scanner's answer; `go mod edit -json` refused the sixteenth, which
  osv-scanner could not read.
- Counted by script in the 17:28 copy on 2026-11-18: of 15,212 ranges in Go entries, 15,153 were
  `SEMVER` and 59 `ECOSYSTEM`, all 59 in `GHSA-` records, each holding a value that is not SemVer
  2.0.0 (such as `0.46` or `19.03.9`). No entry of any ecosystem had a `limit` event. 776 events
  were `last_affected`, all in `GHSA-` records. Event versions included 1,843 pseudo-versions,
  1,527 with `+incompatible` (all in `GO-` records), 3,330 prereleases and 3 with other build
  metadata. Every value of a `SEMVER` range was valid SemVer 2.0.0. 55 of the 200 list values
  were versions of major 2 or more on a path with no `/vN`, written without `+incompatible`. One
  Go entry had neither `ranges` nor `versions`. Each of the 20 `MAL-` records had one range with
  the single event `introduced: "0"`.

Tried on 2026-11-18 on the machine of section 3:

- `go get -tool` with a tool that has no dependencies adds a `tool` line and one `require` line
  marked `// indirect`. A tool whose module declares a newer Go release raises the adopter's
  `go` line.
- golangci-lint 2.15.0 accepts a JSON configuration that lies outside the repository. With no
  path mode set, it then prints the paths of findings relative to the configuration's folder.
- A golangci-lint built for the host analyses a package for another system when that system is
  set in its environment.
- osv-scanner 2.7.1, in its default mode and with
  `--offline-vulnerabilities --download-offline-databases`, reports `MAL-2025-2545` for a
  hand-written `go.mod`.

Tried later the same day on the same machine, or read in the Go 1.27.3 source and help text and
in the tools' sources:

- govulncheck 1.10.0 reads a local database named with `-db file://<dir>`. With JSON output it
  reports findings at all three levels; its text output crashed on an incomplete entry.
- In a module with no packages, `go mod tidy -diff` and `go build` exit 0, `go vet` and
  `go test` 1, golangci-lint 5 and govulncheck 2.
- A requirement that no package imports makes `go mod tidy -diff` exit 1; `go build` and
  `go vet` exit 0.
- `go test -race` exits 2 with `CGO_ENABLED=0`. With cgo on and no C compiler it exits 1 with
  `[build failed]`, as a failing test does.
- golangci-lint 2.15.0: `intrange` and `modernize` report the same loop. Of `errcheck` and
  `errchkjson`, only `errchkjson` reports `b, _ := json.Marshal(v)`.
- osv-scanner 2.7.1, by its help text: `--offline` disables every feature that needs the
  network, `--offline-vulnerabilities` uses databases already cached,
  `--download-offline-databases` downloads them. The trace below shows one exception, Go call
  analysis.
- osv-scanner 2.7.1 with `--offline --download-offline-databases` and an empty cache downloads
  the archive (12.9 MB) and reports `MAL-2025-2545` for the hand-written `go.mod`. With
  `--offline` alone it uses the cached archive; with none it exits with code 127, and its text
  reports no vulnerabilities.
- osv-scanner 2.7.1, traced behind a logging proxy that saw every request made through the proxy
  settings, with a stand-in for the Go command. Two of the runs, one with an empty cache and one
  with a `go.mod` that names invented private paths, ran in a network namespace whose only way
  out was that proxy. A connection that was tried outside the proxy and failed could not be
  seen; the source names no such client. With `--offline --download-offline-databases` and an
  empty cache its only request is a `GET` for
  `https://osv-vulnerabilities.storage.googleapis.com/Go/all.zip` (12.9 MB), with no body and
  the headers `User-Agent: osv-scanner_scan-source/2.7.1` and `Accept-Encoding: gzip` (the
  proxy's log). With a cached archive it sends one `HEAD` for the same address and downloads
  again only when the archive has changed (by its source it compares a checksum from the
  answer); an archive fetched at 11:28 local time had changed by 13:01, and the server's copy
  was dated 12:18. Without a network the run with the refresh flag exits with code 127 and does
  not use the cached archive. With `--no-call-analysis=go` added and a cached archive it sent
  the one `HEAD` and started no Go command. With `--offline` alone it makes no request.
- `--offline` leaves osv-scanner's Go call analysis on. When a dependency has a report (tried
  with `GO-` reports alone and with `GO-` and `MAL-` reports together), osv-scanner then runs
  the Go command in the scanned module (`go version`, `go env GOMOD`, `go list -deps ./...`). In
  a trial that Go command asked the module proxy for two invented module paths. With
  `--no-call-analysis=go` osv-scanner starts no Go command.
- osv-scanner 2.7.1 with `--offline --no-call-analysis=go`, a cached archive, no network and a
  stand-in for the Go command: exit code 1, `MAL-2025-2545` and `GO-2025-3451` reported, no call
  of the Go command, no name looked up.
- osv-scanner's exit code 1 means a report of any kind, `GO-` reports included.
- In a copy of the OSV archive for Go taken earlier on 2026-11-18, of 9,959 records, each of the
  20 `MAL-` reports covers every version of its module: one range that begins at 0 and has no
  end. Other reports in that copy have a range with an end (8,648 with `fixed`, 660 with
  `last_affected`) or a list of versions (205). One report that is not `MAL-`, `GO-2025-3451`,
  names `MAL-2025-49377` under `related` and has no `aliases`; the archive holds no record of
  that name, and its `MAL-` record for the same module is `MAL-2025-2545`.
- osv-scanner 2.7.1 with the same two flags and no network, against a made-up archive of four
  `MAL-` reports: of 15 hand-written `go.mod` files it reported exactly those whose version the
  report covers. `introduced` and `last_affected` include their version, `fixed` does not, and
  a list of versions matches exactly. A covered version exits with 1 and any other with 0.
  With `--format json` the output carries the whole report, its ranges or versions included,
  in `results[].packages[].vulnerabilities[]`, with the identifier in `id`, and gives the
  dependency's version without its `v`. A `go.mod` that osv-scanner cannot read exits with
  127 and no report.
- osv-scanner 2.7.1 with `--offline --no-call-analysis=go --format json` and no network, in a
  second trial: stdout held one JSON document and the progress lines went to stderr. A run
  with no report exited with 0 and printed `"results": []`. A `go.mod` with a `go` line and no
  `require`, with only `// indirect` lines or with only a `tool` line exited with 0. The `go`
  line gave no report, also against a made-up `stdlib` report that covered it. A `go.mod` with
  neither a `go` line nor a `require` line exited with 128 and printed nothing on stdout; with
  `--allow-no-lockfiles` it exited with 0.
- In the same trial, with no archive, with a truncated or empty archive, and with the refresh
  flag and no network, osv-scanner exited with 127 and printed the same JSON as a run with no
  report. The refresh without a network left the archive unchanged. A refresh through a
  `go.mod` with no `go` line and no `require` tried no download. osv-scanner created the
  folder `osv-scalibr` in its cache folder also when it had no archive.
- In the same trial, a `go.mod` with a syntax error, without read permission or at a path
  that did not exist exited with 127 and printed nothing on stdout. So did a path with a
  colon given as `-L <path>`; given as `-L go.mod:<path>` it was read. An unknown flag exited
  with 127 and printed help text on stdout.
- In the same trial, an archive in which one record was damaged or was not JSON gave exit 0
  and no report, although that record covered the dependency. An `osv-scanner.toml` beside
  `go.mod` that ignored the report or the package gave exit 0 and no report; an invalid one
  gave exit 130 with the report in the JSON. With `--config` naming an empty file all three
  exited with 1 and reported it. For a `go.mod` whose `go` line is below 1.17, osv-scanner
  also read `go.sum` and reported a dependency named only there.
- Read in the source of osv-scanner 2.7.1: an invalid config file gives 130 before any other
  code; then a report gives 1, even when an error was logged; no packages gives 128; any
  logged error gives 127. Code 129 is defined and never returned.
- Read in the source of osv-scanner 2.7.1: it writes a downloaded archive in place, not through
  a temporary file, and it sends no telemetry and makes no version check; it ignores an error of
  that write.
- osv-scanner 2.7.1 with the command that an earlier form of section 6.4 named (`--offline`,
  `--no-call-analysis=go`, `--format json`, `--config` naming an empty file, `-L go.mod:<path>`) and
  `--download-offline-databases`, in a network namespace whose only way out was a logging proxy, on
  a `go.mod` with a `go` line and one dependency with no report. With an empty cache folder its only
  request was a `GET` for the archive (12,954,203 bytes). It exited with 0 and printed one JSON
  document with no report, and the file's MD5 equalled the server's. Run again with the archive in
  place, its only request was a `HEAD` with no conditional header. The answer's `x-goog-hash` header
  carried a CRC-32C equal to that of the file, and by its source osv-scanner compares the two. It
  downloaded nothing, exited with 0 and left the file's hash and modification time unchanged. A
  refresh on a `go.mod` that requires `golang.org/x/text v0.3.0` sent one `HEAD`, exited with 1 and
  listed five `GO-` and three `GHSA-` reports, with no `MAL-` identifier under `id` or `aliases`. No
  run looked up a name or started a Go command. At 17:28 the archive held 9,962 records, 20 of them
  `MAL-`.
- A Go program that used only the standard library (go1.27.3, linux/amd64) made the refresh of
  section 6.4 against the server on 2026-11-18 between 20:52 and 21:06 local time, with
  `User-Agent: gofloor-trial/0`. With no archive it sent one `GET` over HTTP/2. The answer was 200,
  with 12,956,844 bytes, no `Content-Encoding`, `x-goog-stored-content-encoding: identity` and two
  `x-goog-hash` fields, `crc32c=iskPoA==` and `md5=MfFOSP/yaezRHngoAOrqSA==`. The body's CRC-32C
  (`hash/crc32`, Castagnoli table, its 4 bytes big-endian in standard base64) equalled the `crc32c=`
  value, and its MD5 equalled the `md5=` value and the ETag. Go had asked for gzip, its default for
  a `GET`, and the body came uncompressed. The reading passed 9,963 records. With the archive in
  place, three refreshes each sent one `HEAD`, whose answer had the same two fields, and no `GET`;
  one of them went through a local proxy. A fourth `HEAD`, over HTTP/1.1, got the two as two
  `x-goog-hash` lines, `crc32c` first. The server's copy did not change during the trial, so a
  refresh that found it changed was tried only against a local server. Every answer carried
  `Cache-Control: public, max-age=3600`.
- Go's client sent `Host`, `User-Agent: Go-http-client/1.1` (`Go-http-client/2.0` over HTTP/2) and,
  on a `GET` only, `Accept-Encoding: gzip`, and nothing else (logged byte for byte by a local
  server). A `User-Agent` set on the request replaced the default in that request, but the `CONNECT`
  request to a proxy still named `Go-http-client/1.1` until the transport's `ProxyConnectHeader` set
  it. When the transport had asked for gzip and a local server answered with
  `Content-Encoding: gzip`, Go decompressed the body and removed that header, and the body's CRC-32C
  no longer equalled a header computed over the stored bytes. With compression disabled, the body
  came as sent.
- Through a local proxy, `HTTPS_PROXY` and `https_proxy` each sent the request as a `CONNECT` to
  `osv-vulnerabilities.storage.googleapis.com:443`, also against the server itself; a value with no
  scheme did too. When both forms were set, the uppercase one was used. `NO_PROXY` or `no_proxy`
  naming the host, `googleapis.com`, `.googleapis.com`, `*.googleapis.com`,
  `storage.googleapis.com`, `*` or `googleapis.com:443` made the client connect directly; `apis.com`
  and `googleapis.com:8443` did not. `HTTP_PROXY` alone was not used. A proxy that was down, or
  answered 403 or 407, failed the request, with no direct attempt. A proxy that never answered the
  `CONNECT` held the request for 60 s. A value that Go could not parse
  (`http://127.0.0.1:<port>%zz`) was ignored with no error, and the request went direct. Loopback
  addresses never used the proxy. Read in the source: the variables are read once per process, and
  an empty value counts as unset.
- Against a local HTTPS server, over HTTP/2 and HTTP/1.1, Go's client returned a 404 or a 500 with
  no error; only a check of the status refused it. A body shorter than its `Content-Length` gave
  `unexpected EOF`. A server that stalled before its headers, or halfway through the body, held Go's
  default client for 150 s, when the trial stopped it; by its source the default client has no limit
  for either. With `ResponseHeaderTimeout` and a watchdog on the body, each stall failed after the
  5 s the trial set. A server that accepted the connection and never began TLS failed after 10 s,
  the default handshake limit. Go's default client followed a redirect from HTTPS to plain HTTP. The
  settings of section 6.4 refused it. A run that was killed left its temporary file in the cache
  folder. Without a comparison of the `GET` body's CRC-32C with the `GET` answer's, a valid archive
  under a header that described another archive was installed.
- Read in the source, not tried: on Linux, Go reads root certificates from the file that
  `SSL_CERT_FILE` names, in place of six bundle paths, and from the directories that `SSL_CERT_DIR`
  names, in place of `/etc/ssl/certs` and `/etc/pki/tls/certs`. On macOS and Windows it asks the
  platform verifier. Since Go 1.27, `SSL_CERT_FILE` or `SSL_CERT_DIR` set on macOS or Windows
  replaces the platform verifier, unless `GODEBUG=x509sslcertoverrideplatform=0`, which is the
  default when the main module's `go` line is below 1.27. Under `go tool floor` in a made-up module,
  the adopter's `go` line set that default (tried on Linux, through the build information);
  `debug.ReadBuildInfo` named the tool's module and version, not the adopter's.
- Two HTTP client libraries, Resty v2.17.2 and Req v3.61.0, were weighed against `net/http` for
  the refresh on 2026-11-18: their source was read at those tags, and small programs ran against
  a local server with no route out. Each left most of the settings of section 6.4 to gofloor: the
  limits on the headers, the body and the whole refresh, the status check, the `User-Agent` on the
  proxy's `CONNECT` request and the reading of `x-goog-hash`. Each changed the body's bytes by
  default in some case. Resty, when it read a body into memory, decompressed gzip itself even with
  compression turned off on the transport, and kept the `Content-Encoding: gzip` header; only its
  output to a file kept the bytes as sent. Req converted a body whose `Content-Type` named text
  and another charset to UTF-8: a 256-byte ISO-8859-1 body came back as 406 bytes. The archive is
  sent as `application/zip`, which Req leaves alone. A stand-in tool built on each, served from a
  local module proxy and added with `go get -tool`, added 2 lines to an adopter's `go.mod` when
  built on the standard library only, 4 on Resty and 14 on Req. After `go mod tidy`, the adopter's
  `go.sum` held 2, 8 and 45 lines and its module graph 1, 8 and 30 modules. The stand-in on Req
  raised the adopter's own `golang.org/x/text` from v0.28.0 to v0.41.0. The Go documentation says
  that tool requirements "behave like any other requirements in your module graph". Req carries
  its own copy of Go's HTTP/1 and HTTP/2 client. A local server that sent `SETTINGS_MAX_FRAME_SIZE`
  0 got 19,326,417 empty `CONTINUATION` frames from Req in 3 s, while `net/http` and Resty dropped
  the connection; Go's own copy carries the fix for GO-2026-4918. Read in the source, not tried:
  Req's HTTP/2 transport can dial the server without the configured proxy. Not tried: either
  library through a proxy, on macOS or on Windows.
- A Go program that uses only the standard library read every record of the 17:28 archive with
  `archive/zip`, which checks each record's CRC-32 at its end unless the record states 0 and has
  no data descriptor (read in the source), and checked each with `json.Valid`. The archive held
  9,962 records, 28.6 MB unpacked; every name ended in `.json` and each held one record. On one
  linux/amd64 machine, with the file in memory, the reading took 158 ms (median of seven runs)
  and the archive's SHA-256 took 6 ms. One run of osv-scanner on the same archive without the
  refresh took 328 ms. The program rejected the four damaged archives of the earlier trial: one
  with a changed byte inside a record (`zip: checksum error`), one with a record that was not
  JSON, and a truncated and an empty file (`zip: not a valid zip file`).
- Read in the source of osv-scanner 2.7.1: it reads only members whose name ends in `.json`. It
  parses each with `protojson.Unmarshal` into the OSV schema's Go binding, which refuses unknown
  fields and unknown enum values. It skips a member that it cannot open, read or parse, with no
  message and no error. Tried with made-up records, each valid JSON and covering a dependency:
  a record with an unknown field, one with an unknown range type and one with a time that is
  not RFC 3339 each gave exit 0 and no report. The `json.Valid` reading passed all three. The
  same parse as osv-scanner's, run alone, rejected those three and accepted all 9,962 records
  of that day's archive, in 316 ms.
- In that archive no record other than a `MAL-` record named a `MAL-` identifier under
  `aliases`; one, `GO-2025-3451`, named one under `related`. No `MAL-` record had `aliases`,
  none was withdrawn, and all 20 still covered every version. No version in an entry for the Go
  ecosystem, in a range or in a list, began with `v`; the 478 values that did were in the
  Packagist entries of nine `GHSA-` records (counted by script in the 17:28 copy on 2026-11-18).
- A prototype of the refresh and the reading of an earlier form of section 6.4, which kept the
  archive's hash, standard library only, ran on 2026-11-18 on linux/amd64 (Go 1.27.3), in a folder
  on tmpfs, against a local HTTP server that served a copy of the 17:28 archive and a copy with one
  made-up `MAL-` record. Of 420 refresh processes in 60 rounds of 2 or 8 at once, none left an
  archive that was not one of the served versions; a separate process polled the name 39.3 million
  times and saw no other size. Each of 50 failed refreshes (bodies cut short, truncated or damaged)
  removed its temporary file. Hashing and reading through one open file gave a consistent pair 60
  times of 60 while another process renamed archives in 9,036 times; opening the file twice by name
  gave a wrong pair 33 and 24 times of 60, and a later run trusted the wrong records. When the
  server changed the archive between two downloads, the earlier one could rename last. SIGKILL at
  300 moments near the two renames left a valid archive and a readable state file every time; kills
  during the download left temporary files (34 of 40 kills, 440 MB), which a removal by age removed
  while it kept a live download's file. Two writers of the state file through a rename gave no torn
  read in 2,610 reads; written in place, 235 of 2,628 were empty, cut short or mixed. A damaged
  state file was treated as absent and rewritten; a refresh time in the future stopped refreshes
  until that time. Eight runs with `flock` around the refresh made one download instead of eight.
  Read in the source of Go 1.27.3: on Windows `os.Rename` calls `MoveFileEx` with
  `MOVEFILE_REPLACE_EXISTING`, `os.Open` does not share a file for deletion, and the Go command
  retries a rename for up to two seconds because it can fail "if the file is concurrently read or
  overwritten"; the public `syscall` package has no Windows file lock.
- `go help mod edit` (go1.27.3): "It reads only go.mod; it does not look up information about
  the modules involved." Read in the Go command's source (`gover.ExplicitIndirectVersion`): from
  go 1.17 a module's `go.mod` "is expected to list explicit requirements on every module that
  provides any package transitively imported by that module". `go mod tidy` keeps it so (by
  `go help mod tidy`, which says it adds any missing modules necessary to build the module's
  packages and dependencies; read, not tried), and `tidy` is the first check (section 5).
- `go help mod edit` (go1.27.3), on its `-replace` flag: a replacement "without a version on the
  left side [...] applies to all versions of the old module path", and "If the @v in new@v is
  omitted, the new path should be a local module root directory, not a module path."
- The osv-scanner 2.7.1 binary of these trials was 83,020,444 bytes, and `go version -m` named
  189 modules besides its own.
- After these trials, on 2026-11-18, the maintainer chose to read the `MAL-` reports in gofloor
  and to drop osv-scanner (section 6.4).
- Under `GOTOOLCHAIN=auto` the Go command switches toolchain only when `go.mod` asks for a newer
  Go than the local one.
- In the Go command's source at go1.27.4 (`cmd/go/internal/toolchain/select.go`, read on
  2026-11-19, not run), the toolchain chosen from `go.mod` is the newer of the `toolchain` line
  and the `go` line; a `go` line without a patch number from 1.21 on names that release's `.0`
  toolchain; and `toolchain default` means "only ever use the toolchain configured by the user":
  the `go` line then switches nothing, and one newer than that toolchain is an error.
- In golangci-lint 2.15.0's source (`pkg/config/config.go`, lines 111-148, read on 2026-11-19 in
  the module cache, not run), its target Go version is the `toolchain` line when there is one,
  else the `go` line, else `GOVERSION`, else 1.22; `toolchain default` parses to nothing, so the
  target is 1.22. Its comment says that `go mod tidy` removes a `toolchain` line not newer than
  the `go` line.
- On 2026-11-19, on linux/amd64 with go1.27.3, `GOTOOLCHAIN=local` and `GOPROXY=off`, in a module
  with no dependencies and `go 1.27.0`, `go mod tidy -diff` exited with 0 and kept
  `toolchain go1.26.5`, and exited with 1, removing the line, for `toolchain default` and for
  `toolchain go1.27.0`. So the comment above holds for an equal line and not for an older one.
- Under `GOTOOLCHAIN=go1.26.0+auto`, `go install` of osv-scanner 2.7.1, whose module file says
  `go 1.27.3`, printed `switching to go1.27.4` and built with go1.27.4, the newest toolchain
  that day. By its source the Go command reads the list of toolchains from the network for
  this; with the proxy switched off the build failed although both toolchains were cached.
  Under `GOTOOLCHAIN=go1.27.3` the same command built with go1.27.3. Under `GOTOOLCHAIN=go1.26.0`
  it refused with exit code 1. Under `GOTOOLCHAIN=go1.27.4` and under `GOTOOLCHAIN=go1.26.0`,
  both taken from the cache, govulncheck 1.10.0 was built by exactly that toolchain.
- `GOTOOLCHAIN=go1.26` is refused as "a language version but not a toolchain version";
  `go1.26.0` runs.
- For a toolchain that cannot be had the Go command prints
  `download go1.25.0 for linux/amd64: toolchain not available` and exits with 1, with
  `GOPROXY=off` and also for a toolchain that does not exist; the message is the same in both
  cases. With the network itself cut it also exits with 1, and its message names the network
  error. `go build` and `go vet` exit with 1 for code that does not build.
- A govulncheck built by go1.27.3 and run with `GOTOOLCHAIN=go1.26.0` scans against the standard
  library of go1.26.0. One built by go1.26.0 could not load packages under go1.27.3.
- `go install <package>@<version>` with `GOPROXY=off` fails although the tool's modules are
  cached: it asks whether the module is deprecated.
- In a module whose `go.mod` says `go 1.27.99`, a toolchain that does not exist and is newer
  than the local go1.27.3, `go version` and `go tool vet` each printed
  `download go1.27.99 for linux/amd64: toolchain not available` and exited with 1. By its source
  the Go command chooses the toolchain before it runs any subcommand, apart from four forms of
  `go env`.
- Under `GOTOOLCHAIN=go1.26.11`, in a module whose `go.mod` names that toolchain, with an empty
  module cache, `go version` downloaded the toolchain and ran it: exit code 0,
  `go version go1.26.11 linux/amd64` on standard output and
  `go: downloading go1.26.11 (linux/amd64)` on standard error, in 4.5 seconds. The archive,
  71.8 MB, came from `storage.googleapis.com`, to which `proxy.golang.org` redirected; the Go
  command then asked `sum.golang.org` for its checksum. The toolchain took 235 MB in the module
  cache, read-only although `GOFLAGS` held `-modcacherw`. Under the same name `go build`,
  `go vet` and `go install` of govulncheck 1.10.0 used exactly that toolchain. With no network
  it ran again, with `GOPROXY=off` and without the file that `GOPATH` keeps for the checksum
  database.
- An archive that did not match the checksum database was refused with `SECURITY ERROR` and
  exit code 1, also with `GONOSUMDB=golang.org/toolchain`. With `GOSUMDB=off` the Go command
  downloaded the whole archive and then refused it: `checksum database disabled by GOSUMDB=off`,
  exit code 1. It refused a toolchain already in the cache the same way. By its source
  (`cmd/go/internal/modfetch/sumdb.go`) `GOSUMDB` and `GONOSUMDB` apply to a toolchain only
  when `GOPROXY` is a single `file://` address, or when `GIT_HTTP_USER_AGENT` contains
  `proxy.golang.org`, an exception for the proxy's own use: "the Go proxy+checksum database
  cannot check itself while doing the initial download". That second exception was not tried.
- A download cut short by the server left only an empty lock file; the Go command exited with
  1 and `unexpected EOF`. A Go command killed during the download left the part it had as a
  `.tmp` file; the next run with the network removed it and downloaded the archive again. One
  killed while it unpacked left a `.partial` file beside the archive; the next run, with no
  network, unpacked the archive again.
- A file named `go1.26.10` first on the `PATH` ran in place of a download, and one named
  `go1.26.11` in place of the copy in the module cache. The Go command passed its own
  arguments (`go version`) with `GOTOOLCHAIN` unchanged and `GOROOT` unset. A script that
  printed nothing made `go version` exit with 0 and print nothing, and no request was made.
  The host's go1.27.3 under the name `go1.26.10` refused with
  `toolchain go1.27.3 invoked to provide go1.26.10` and exit code 1; by its source the Go
  command checks nothing else of a file on the `PATH`, and a comment there names toolchains
  installed through `golang.org/dl` as one use. With `GOTOOLCHAIN` at `auto` and the root
  module naming go1.27.4, `go tool floor check` ran a file named `go1.27.4` and exited with its
  code, 0.
- Read in the Go command's source at go1.27.3 (not tried): `cmd/go/internal/toolchain/select.go`
  lets the running binary handle the command only when `GOTOOLCHAIN` equals
  `gover.LocalToolchain()`, which `cmd/go/internal/gover/local.go` takes whole from
  `runtime.Version()`. By `runtime/extern.go` that version includes `X:<GOEXPERIMENT>` when an
  experiment is set to a value that is not its default. So under `GOTOOLCHAIN=go1.x.y` a host Go
  whose version carries more than `go1.x.y` is not used, and the Go command switches to the
  toolchain of that name; the official one prints the line that the probe of section 8, mechanic
  2 accepts.
- Under `GOTOOLCHAIN=auto`, in a module whose `go.mod` named go1.27.4 in its `toolchain` line or
  in its `go` line, with go1.27.4 and its checksum already in the module cache and no network,
  `GOSUMDB=off` made `go version` refuse the toolchain:
  `verifying module: checksum database disabled by GOSUMDB=off`, exit code 1. It was the same
  with `GOPROXY=off` and with `GOTOOLCHAIN` unset. In a root module with a `tool` line, `go tool`
  failed the same way and the tool did not start. Without `GOSUMDB=off` both ran go1.27.4.
- With `GOPROXY` set to one `file://` folder that held a copy of the go1.27.4 archive, and an
  empty module cache, the toolchain ran. With the default `GOSUMDB` the Go command asked
  `sum.golang.org` for its checksum and asked nothing of `proxy.golang.org`; with no network it
  refused, naming the network error. With `GOSUMDB=off` it ran and asked nothing, and `go tool`
  started a tool in a root module that named go1.27.4. With `GOSUMDB=off`, and with
  `GONOSUMDB=golang.org/toolchain`, it also ran with no network. With a second entry after the
  folder, `https://proxy.golang.org` or `off`, the Go command under `GOSUMDB=off` printed
  `go: downloading go1.27.4` and then refused the toolchain. By its source it applies `GOSUMDB`
  and `GONOSUMDB` to a toolchain only when `GOPROXY` is one `file://` address, apart from the
  exception for the proxy's own use above.
- A folder that also held the checksum database's files for that toolchain and a
  `sumdb/sum.golang.org/supported` file let it in with the default `GOSUMDB` and no network. A
  toolchain that came in with `GOSUMDB=off` had no checksum in the module cache; with the
  default settings, or with `GOPROXY=off`, and no network, the Go command later refused it,
  naming the network error.
- `go install` built a made-up tool whose module file said `go 1.26.0` and `toolchain go1.27.4`
  with go1.26.0 under `GOTOOLCHAIN=go1.26.0`, and with the host's go1.27.3 under
  `GOTOOLCHAIN=go1.27.3` and under `auto`, although go1.27.4 was in the cache. The `toolchain`
  line caused no switch, no download and no message.
- A golangci-lint 2.15.0 built by go1.27.3 ran under `GOTOOLCHAIN=go1.26.0` on a module that
  named go1.26.0: it read go1.26.0's standard library and reported the same finding as under
  go1.27.3. One built by go1.26.0 refused a module that named go1.27.4 in its `go` line or in
  its `toolchain` line, with exit code 3: `can't load config: the Go language version (go1.26)
  used to build golangci-lint is lower than the targeted Go version (1.27.4)`. By its source it
  reads those lines and not `GOTOOLCHAIN`. Run under `GOTOOLCHAIN=go1.27.4` on a module that
  named go1.26.0, it did not refuse: it reported a type error in a file of the go1.27.4
  toolchain, exited with 1, and did not report the finding in the module's code.
- Under go1.26.0, `go list -m` gave an empty `GoVersion` for osv-scanner 2.7.1, whose `go`
  line is newer; the module file that the same command names has the line.
- The Go vulnerability database of 2026-11-18 (`https://vuln.go.dev/vulndb.zip`) against the
  release dates of `https://go.dev/doc/devel/release`: of 227 advisories for `stdlib` or
  `toolchain`, 3 were published before a toolchain that they now name as the fix
  (GO-2023-2185 by 27 days, GO-2026-5942 by 30, GO-2026-5026 by 83). In each the fix was added
  to an advisory that was already published. The others were published on the day of the
  fixing toolchain, or of the release candidate that was their only fix, or later, apart from
  GO-2024-2962, whose only fix, `1.21.0-0`, has no date; since 2024 the latest came 274 days after
  it (GO-2026-4403).
- `go list -m -json golang.org/toolchain@v0.0.1-go<version>.linux-amd64` answered for all 68
  toolchains tried from go1.21.0 to go1.27.4 and downloaded no toolchain: its module cache held
  no toolchain archive afterwards. Its `Time` equalled the `time` line of the `VERSION` file in
  the three toolchains compared; the release workflow writes that line when it starts (read in
  its source). `Time` lay 0.13 to 10.90 days before the toolchain's source archive was uploaded
  (median 5.05) and never after. It was the same for `darwin-arm64` in the one toolchain
  compared. The fixed version `1.21.0-0` has no such module: the lookup went on from the proxy
  to `go.dev`, the module's own origin, which answered 404.
- With cgo off, a dependency's `init` function did not run under `go mod tidy -diff`,
  `go build`, `go vet`, golangci-lint, govulncheck or `go test -c`. It ran under `go test`,
  also with `-run '^$'`, which selects no test. A `//go:generate` line of the dependency ran
  under none of them. A trial of the third round fetched the dependency from empty caches, from a
  `file://` module proxy and with `GOPROXY=direct` from a local `git daemon`. Its `init`
  functions, its test `init` and `TestMain`, its `//go:generate` line, a C constructor in a cgo
  file, hook scripts in its tree and a command in its `.gitmodules` did not run under
  `go mod download`, or under the checks that followed `go mod tidy -diff`. The Go command used
  a bare repository with no working tree and did not fetch the submodule. When the author's git
  configuration defined the filter that the dependency's `.gitattributes` named, `git archive`
  ran that filter once for each file, under `go mod download` and under `go mod tidy -diff`;
  `git init` and `git fetch` ran the author's `reference-transaction` hook. Through the proxy
  no git ran. With cgo on, `go build` compiled the C file and linked a program, and the
  constructor did not run. This was Linux, go1.27.3 and git 2.56.0 over `git://`. The two
  bullets below tried HTTPS, SSH and crafted zips.
- A trial of the fourth round fetched the dependency with `GOPROXY=direct` from local servers in
  a network namespace: over HTTPS, found through a `go-import` tag and served by `git http-backend`,
  and over SSH from `sshd`. Its code did not run under `go mod download`, or under
  `go mod tidy -diff`, `go build`, `go vet`, golangci-lint and govulncheck after it; `go test`
  ran it. With no git configuration, the HTTPS fetch started only git, `git-remote-https` and
  git's own subcommands, and the SSH fetch only git and `ssh`. Of git's settings, the Go command
  set only `GIT_TERMINAL_PROMPT=0`, `GCM_INTERACTIVE=never` and `GIT_DIR`. Git ran the author's
  credential helper when the server asked for a password, also under `go build` after
  `go mod tidy -diff`; with no helper the fetch failed. It ran the author's `GIT_SSH_COMMAND`,
  `core.sshCommand`, and a `ProxyCommand` from the author's ssh configuration. Against a hostile
  tag, the Go command refused a `file://` URL and a repository or subdirectory that began with
  `-`, and git refused `ext::` and an ssh host that began with `-`. Git did run a
  `git-remote-<name>` program on the author's path when the tag named `<name>::`; with
  `GIT_PROTOCOL_FROM_USER=0` it refused that helper. Git ran the tag's `ext::` command when the
  author's configuration allowed `ext`. The Go command followed a redirect of the tag's page to
  another port, refused one to plain HTTP, and fetched over plain HTTP from a repository that
  the tag named, without `GOINSECURE`; the download still matched `go.sum`. A `mod` tag made it
  fetch from the proxy that the tag named. For `hg` it failed with
  `exec: "hg": executable file not found in $PATH`; `GOVCS` refused `svn` for a public path;
  `bzr` was an unknown version control system. This was Linux, go1.27.3, git 2.56.0 and OpenSSH
  10.6p1. Mercurial, Subversion and Fossil were not installed, and Git LFS and a hostile git
  server at the protocol level were not tried.
- Another trial of the fourth round served 36 crafted module zips from a `file://` module proxy,
  with `GOSUMDB=off` and `go.sum` lines computed from each crafted zip. `go mod download` refused
  names that climbed out with `..`, were absolute, held a backslash or a combining accent, named
  another module or version, came twice, differed from another only in case, or named `aux`.
  It refused a name that was both a file and a folder, a nested `go.mod`, a `go.mod` or
  `LICENSE` over 16 MiB, contents over 500 MiB in all, a wrong CRC and a size smaller than the
  content. It wrote every file it accepted as a plain file with mode 0444: symbolic links,
  executable and setuid bits were not kept, and nothing was written outside the module's
  folder. A zip of 490,738 bytes unpacked to 480 MiB. A `.git` folder, a `.hg` folder,
  `go.work`, `vendor/` and `.golangci.yml` in the zip were unpacked; the checks did not read
  them and started no version control command. The Go command took the module graph from the
  `.mod` file that the proxy served. A newer `go` line in the zip's `go.mod` alone made `tidy`,
  `build` and `vet` fail under `GOTOOLCHAIN=go1.27.3`. With cgo off, nothing from an accepted
  zip ran under `go mod download` or under the checks that followed `go mod tidy -diff`. Run
  inside the module's cache folder, `go build` ran git there, and git ran a command that the
  zip's `.git/config` named. This was Linux and go1.27.3; a proxy over HTTP was not tried.
- The OSV archive of that day lists flaws of the Go command that let a build run code through
  cgo or the external linker. Seven of them are fixed in go1.27.4 and go1.26.11 (GO-2026-6848
  and GO-2026-6853 to GO-2026-6858).
- The race detector runs on linux (amd64, arm64, loong64, ppc64le, riscv64, s390x), darwin
  (amd64, arm64), and freebsd, netbsd and windows on amd64. On macOS it needs no cgo.
- `-shuffle=on` seeds the order from the system clock.
- `go install` writes executables to `GOBIN`, by default `$GOPATH/bin`.
- `./...` skips `vendor`, `testdata`, names that begin with `_` or `.`, and folders that a
  `go.mod` `ignore` directive names.
- govulncheck downloads the database's index and then asks for each matching advisory by its ID
  over HTTP.

Tried on 2026-11-20 on linux/amd64, with go1.27.3 where an item names no other toolchain:

- The second run's command of section 5, rule 13, without `-json`
  (`CGO_ENABLED=0 go test -shuffle=<seed> <package>`), run by hand on five small probe modules,
  failed on each broken test that the first run left out.
- `go test` accepts `GOAMD64=v1` and `GOARM64=v8.0` together.
- A test that skips itself is a `skip` event in the stream of `go test -json`.
- These three trials were not made on macOS, on Windows, on an arm64 host or with go1.26.
- A root module whose `go.mod` the Go command could not parse stopped `go tool` with the Go
  command's own message, exit code 1 and no `Result:` line; the message named the line of `go.mod`
  to repair (section 4.4).
- What the maintainer chose on 2026-11-20 for the test run was then built (end of section 2). Its
  tests pass on linux/amd64 under go1.27.3 and go1.26.0. Nothing of it has run on macOS, on
  Windows or on an arm64 host, and the proof of the host gap (9.3) skips on Linux, so the gap for
  a test file that does not build for the host has been provoked on no host.
- The check `compromised` was then built, with the decisions that the maintainer confirmed on
  2026-11-20 (end of section 2). Its tests pass on linux/amd64 under go1.27.3 and go1.26.0; they
  read only archives that they write themselves, from a cache folder of their own or a local
  server of their own. Nothing of it has run on macOS, on Windows or on an arm64 host, and no test
  and no run has reached the real archive or its server. Its tests also showed, under both
  toolchains, that Go reads some proxy values that it cannot parse as a proxy of another name:
  `HTTPS_PROXY=http://[::1` as a proxy whose host is `http`.

Tried or read on 2026-11-21 and 2026-11-22 on linux/amd64, for section 7, rule 11 and section 14,
point 22, with the Go that each item names:

- Read on 2026-11-21 in gofloor's code, and found by a search of its code that is not tests: one
  function of `report` writes every line of the output, those of a run that stops and of the usage
  included, and no other code writes to standard output or standard error. A panic of gofloor itself
  goes to standard error through the Go runtime, outside that function.
- Tried on 2026-11-21 with go1.27.3 and a C compiler present, on small made-up repositories and on
  gofloor's own tests, with every line passed through the escape in that function. With a tab
  escaped too, the diff of `go.mod` that `tidy` printed, the file lines of a stack trace and a table
  that a test printed came out with `\t` in place of each tab, and one test of gofloor's suite
  failed. With a tab kept, the suite passed.
- In the same trial a second pass of the escape changed none of 18 fixed strings and none of
  1,000,000 random ones.
- In the same trial, with go1.27.3 only, `go test -json` changed a test's output before gofloor saw
  it: an ESC that a test printed through `fmt` was removed by test2json, one that a test wrote
  through `t.Error` arrived, and bytes that are not valid UTF-8 arrived as U+FFFD.
- Tried on 2026-11-22 with go1.27.3: `strconv.IsPrint` is false for each of U+00A0, U+00AD, U+200B,
  U+200C, U+200D, U+202F, U+2028, U+3000 and U+FEFF, and true for U+0020, U+00B7, U+00E9, U+6F22,
  U+1F389 and U+FFFD.
- Not tried: what the Go runtime prints when gofloor panics with a control character in the message;
  how a terminal, an editor or a log viewer draws a kept tab or the escaped forms; and the vertical
  tab, the form feed, U+0085 or the backspace as a test's output.
- Tried on 2026-11-21 with go1.27.3 and go1.26.0, with `go install .` of a small local module (not
  with `go install <package>@<version>`): with `GOBIN` set and `GOARCH=arm64` the Go command
  refused, `go: cannot install cross-compiled binaries when GOBIN is set`, exited with 1 and wrote
  nothing; without `GOARCH` it installed.
- Read on 2026-11-21 and again on 2026-11-22 in the source of go1.27.3 and go1.26.0
  (`cmd/go/internal/tool` and `cmd/go/internal/work`), not tried: `go tool` builds a tool that a
  module names for the environment's `GOOS` and `GOARCH` and runs the result as `go run` does,
  through a program named `go_<GOOS>_<GOARCH>_exec` when these differ from the host's and one is on
  the `PATH`, and otherwise directly; the built-in tools are built for the host instead. So with
  another system or architecture in the environment `go tool floor` runs a gofloor built for them,
  which the host may not be able to start, and no setting of gofloor reaches that case.
- Read on 2026-11-22 in the documentation of Go's `net` package in go1.27.3, its part on name
  resolution, not tried: on Unix a program built without cgo has only Go's own resolver; with cgo
  the C library's resolver is used under some conditions, among them when `/etc/resolv.conf` or
  `/etc/nsswitch.conf` ask for something that Go's resolver does not implement.
- Tried on 2026-11-22 with go1.27.3 and a C compiler present, on one small program that imports
  `net` (not on golangci-lint or govulncheck): built with `CGO_ENABLED=1` it was dynamically linked
  against the machine's C library, and with `CGO_ENABLED=0` statically linked.
- Read on 2026-11-22 in golangci-lint's release configuration (`.goreleaser.yml` on its main
  branch): its release builds set `CGO_ENABLED=0`.
- Not tried: that a cached tool linked against one C library fails to start on a system with
  another; a tool built with a higher `GOAMD64` on an older processor.

Tried on 2026-11-22 on linux/amd64, for sections 6.2, 8, 12 and 14, with the Go that each item
names:

- Tried on 2026-11-22 on linux/amd64 with go1.27.3 and go1.26.0: govulncheck built with
  `CGO_ENABLED=0` scanned small modules against a local database.
- Tried on 2026-11-22 on linux/amd64 with go1.27.3 and go1.26.0: the built govulncheck says that it
  uses Go's own resolver and that it was compiled without the C library's.
- On 2026-11-22 on linux/amd64 with go1.27.3, with every module of the two tools in the module cache
  and no network, `go install` of a tool that is not built failed with the default settings.
- On 2026-11-22 on linux/amd64 with go1.27.3 and go1.26.0, govulncheck 1.10.0 with `-test` found a
  call made in an external test package; a call made only in a test file of the package itself was
  not found, and the module it called was not in govulncheck's list of the build's modules.

Tried on 2026-11-22 and 2026-11-23 on linux/amd64, for sections 4.2, 5, 6.2, 7, 8 and 9:

- The pinned tools, the checks `lint` and `vulnerabilities`, the suppressions and their count, and
  the command `fix` were built, with the decisions that the maintainer confirmed on 2026-11-22
  (end of section 2). Their tests pass on linux/amd64 under go1.27.3 and go1.26.0, with the two
  tools built from the machine's module cache and no network. Nothing of them has run on macOS,
  Windows or an arm64 host, and no test reaches the real archive or the real database.
- Not tried: the two commands the test harness names when the tools cannot be built, which fill the
  machine's module cache with the tools' modules and need the network; `-trimpath` at a tool's
  build; macOS, Windows and arm64; the removal of the folder of a killed build when it cannot be
  removed; and the writing of the lint configuration by a rename that fails while the file is there.
- Tried on 2026-11-24 on linux/amd64 with go1.27.3, with golangci-lint 2.15.0 built by gofloor: 18
  shapes, 36 formatted modules; every suppression that silenced a finding on a later line was itself
  reported (section 7, rule 6), because a suppression that is a trailing comment is always the last
  comment of its group, so the line the scan tests is the line the tool stretches from. Not tried:
  the same shapes under go1.26.0.
- Not built: the findings for seven ways in which a hand-written file can make one of
  golangci-lint's linters skip a rule (section 7, rule 6). Six are read from a comment, and the scan
  reports such a comment by the patterns its row carries; no row carries a pattern for any of the
  seven, and the seventh, a function declared again in a file that no tag set compiles, no comment
  pattern can report. Each is accepted for now, with a visible line and no written reason, and the
  plan's README (`docs/plans/2026-11-22-plan-3-tools/README.md`) lists the seven beside its decision
  W15.

Tried on 2026-11-25 on linux/amd64, for sections 7, 8 and 9.4: gofloor's own check under profile
`strict`, on a copy of its tree at a commit, with `go.mod` as it is and again with
`toolchain go1.27.4` after the `go` line, with no network and a cache folder of the trial's own.

- The check ended `FAIL (lint)`: 154 findings with the first `go.mod` and 153 with the second, and
  `compromised` and `vulnerabilities` were gaps, the trial having no archive and no database. It
  took 84 s with `go run` included; `fix` formatted 35 files, and the `lint` run after it found
  118 findings. `test` was `ok` with `2 tests skipped`, and the count read
  `Suppressions in this repo: 1`.
- With `toolchain go1.27.4` the Go command downloaded go1.27.4 before it built gofloor (section 8,
  mechanic 2).
- Not tried: `compromised` and `vulnerabilities` against the real sources; the advisories of the
  standard library; macOS, Windows and an arm64 host.

Tried on 2026-11-25 on linux/amd64, for section 9.4: the commands of gofloor's Linux jobs, on a copy
of its tree, one pass for each of go1.26.0 and go1.27.4, with no network.

- `gofmt -l cmd internal` printed nothing, `go vet ./...` exited 0, and
  `go test -json -count=1 ./...` passed in 55 s under both toolchains; a pass was about 60 s of
  work on 16 cores.
- Two tests skipped. One is the known skip of a host that is the target. The other is the subtest
  that needs a socket at a Go file's path: the trial's temporary folder gave a path of 118 bytes,
  over the limit of a socket's path on Linux.
- Not tried: a hosted runner, its cores, its cold caches and its network; macOS and Windows; the two
  commands that fetch the tools' modules, with a real proxy.

Tried on 2026-11-25 on linux/amd64, for sections 10 and 14, points 1 and 2, with git 2.56.0: the
facts of git that `init` rests on, on made-up repositories and read from repositories on the
machine.

- With `.gitattributes` holding `* text=auto eol=lf`, a clone made with `core.autocrlf=true` gave
  a `.go` file with no carriage return and `gofmt -l` printed nothing; without the file, the two
  `.go` files held eight and six bytes of carriage return and both were reported. A file with
  mixed ends is left as committed without the `eol=lf` attribute, which normalizes it; a `.bat`
  file is forced to LF too, which is the cost.
- Walking up for `.git` agreed with `git rev-parse --show-toplevel` in six layouts, from a plain
  repository to a module in a subfolder of one, and disagreed only where `GIT_DIR` or
  `core.worktree` moves the worktree, which `init` does not follow; with none above it, a module
  root counts as the git root (section 10).
- The repository that hosts the first adopter carries `* text=auto eol=lf` at its root, and holds
  no `.github/dependabot.yml` and no `floor.json`.
- Not tried: anything fetched, so each tag-to-commit mapping is read from a local lock file; a
  Windows machine, whose Git the trial imitated on Linux; `init` itself, which was not built;
  go1.26.0 and go1.27.4; a submodule from a network URL; `eol=crlf` on a `.go` file; a
  `core.worktree` other than an absolute one; Dependabot files below the fifth level.

Tried on 2026-11-25 on linux/amd64, for section 4.1 and section 13.2, step 1: gofloor pinned by an
adopter with `go get -tool`, from a proxy folder of the trial's own, with gofloor's `go.mod` as it
is and with `toolchain go1.27.4`.

- A module zip made with every file of the tree was refused, four times, for the 57 `go.mod` files
  under `testdata`; a zip made as the ecosystem makes it, which leaves a submodule's folder out, was
  accepted, and held 195 files.
- `go get -tool` added the `tool` line and one `require` line marked `// indirect`, and changed
  neither the adopter's `go` line nor a `toolchain` line. The tool was built by the Go that ran
  `go tool`, not by the toolchain gofloor's own module names; `go mod tidy -diff` kept both lines,
  and the adopter's check passed.
- Not tried: the real proxy and the checksum database; an adopter whose `go` line is below 1.26;
  `go work` and a `replace` of gofloor in the adopter.

Tried on 2026-11-25 on linux/amd64, for sections 9.1, 9.2 and 9.6: the numbers of the ledger's
rows, on a copy of rollproof at a commit with `toolchain go1.27.3` written into both `go.mod`
files, and on a copy of the canary, with no network.

- rollproof: 768 findings, 666 in the root module and 102 in `proofs`, 107 of them fixed by `fix`;
  run times `tidy` 0.0 s, `build` 7.4 s, `lint` 2.3 s, `test` 45.3 s and `compromised` 0.1 s,
  each the sum of its modules' medians as section 9.2 says, the last against a made-up archive of
  the real size; `Suppressions in this repo: 0`. The run's median was 60.2 s.
- The canary carries an MIT licence, tracked in the commit the trial copied, where section 14,
  point 4 said that it carried none.
- Not tried: the canary's findings, run times and tag sets, because `github.com/mattn/go-isatty`
  at one version is not in the machine's module cache; the `vulnerabilities` numbers, the database
  being out of reach; `compromised` against the real archive; a per-rule cost below the noise of a
  loaded machine; any number on macOS, on Windows or on an arm64 host.

Tried or read on 2026-11-25 on linux/amd64, with go1.27.3, for sections 5, 7, 9.3, 9.4 and 14,
point 14: macOS and Windows risks, the second run's command line, and the peak memory of each
check.

- `GOOS=windows GOARCH=amd64 go vet ./...` and `GOOS=darwin GOARCH=arm64 go vet ./...` exited 0. A
  socket path of 107 bytes was accepted on Linux and one of 108 refused; at a mean path of 20
  characters, the second run's command line passes 32,767 characters at 1,423 packages, and that
  limit is read and was not measured; the peak memory of a waited child is in kilobytes on Linux.
- Not tried: anything on macOS or on Windows; the runners' `TMPDIR` and `TEMP` lengths, which the
  conclusions about their skips rest on; whether a runner has a C compiler on its `PATH`; the unit
  of the peak memory on darwin, whose source says nothing; a cold build of the two tools;
  `check lint` with an empty golangci-lint cache and the tool already built; the second run at
  1,500 packages; two runs at once on Windows; `compromised` and `vulnerabilities` against the live
  sources; the 32,767-character limit itself; go1.26.0 and go1.27.4.

Tried on 2026-11-25 on linux/amd64, for section 9.2: what the ledger's texts mean for the readable
document, read by a script from the embedded ledger.

- 37 rows, 32 of `lint` and one of each of the other checks; the longest text is 122 characters;
  no text holds a pipe, a line break, a tab or a backslash; and 15 texts hold a character that
  Markdown reads, so their cells are written in inline code or with the character escaped.
- Not tried: how GitHub renders a cell of 120 characters in inline code.

Tried on 2026-11-25 on linux/amd64, for section 5, rule 3, under go1.27.3 and go1.26.0: the time of
the smallest tag set for a build line that names many tags.

- The time doubles with each tag: 40 ms for a line of 16 tags, 87 ms for 17, 0.93 s for 20 and
  4.43 s for 22, the two toolchains agreeing within a tenth. By extrapolation 25 tags take about
  35 s a line and 30 about 18 minutes. A module whose 10 files each name 16 tags took 392 ms to
  discover, and 100 such files took 4.0 s.
- Not tried: 23 tags and more, which the trial did not run; a module with thousands of lines of 16
  tags.

Read on 2026-11-25, for sections 9.3, 9.4, 10 and 14, from a checkout of GitHub's documentation of
2026-11-13: the contexts of `on:`, the `schedule` event, notifications, `workflow_dispatch`,
Dependabot, the hosted runners and their prices, time limits, the token's permissions, required
checks, pull requests from forks, and shells.

- The job-level `if` is the only way the documentation shows to hold a push to one branch, since
  the `github` context is documented for `on` only under `on.workflow_call`; a skipped job reports
  success and cannot block a required check; `timeout-minutes` defaults to 360; `dependabot.yml` is
  read from `.github` at the root of the repository; and a standard runner for a private repository
  has 2 cores on Linux and on Windows and 3 on macOS arm64, at $0.006, $0.010 and $0.062 a minute.
- Not tried: any reading of github.com itself; every answer is read from the checkout, and four of
  its sentences were checked again by another trial of the same day.

Tried on 2026-11-25 on linux/amd64, for section 14, point 17: the Apache-2.0 licence text, read from
the 289 copies on the machine that hold its words.

- 161 copies hold the generic appendix, in 12 byte forms; the most common is 11,358 bytes in 203
  lines, with LF ends and no byte-order mark, of SHA-256
  `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30`, and 95 copies in 34 module
  roots are byte for byte the same. The licence file can be written from one of them and checked by
  its hash.
- Not tried: the text at apache.org, so the copies' agreement is with one another and not with the
  source.

Tried on 2026-11-25 on linux/amd64: four facts that the design's sentences rest on, each first read
in a trial's report.

- `.gitattributes` with `* text=auto eol=lf` gave a clone with no carriage return and a clean
  `gofmt -l`; a socket path of 108 bytes was refused on Linux and one of 107 was not; the first
  adopter's rule lines and summary lines were as a trial's file recorded them; and four sentences
  of GitHub's documentation were as quoted: `timeout-minutes` "Default: 360", a skipped job's
  success, the two runners' prices, and the only `on` rows of the contexts table.
- Not tried: nothing beyond those four facts; the trial names nothing else.

Tried on 2026-11-25 on linux/amd64, for sections 4.1 and 9.2: the environment of the test that pins
the module, three times, with go1.26.0, go1.27.4 and go1.27.3 as the toolchain under test.

- `go get -tool` exited 0 each time, and the adopter's `go.mod` held the `tool` line and one
  `require` line of `v0.0.0`; `go tool floor` printed the usage and `Result: ERROR (no command)`
  with exit 2; and the tool was built by the toolchain under test. The first two runs took 62 ms
  and 64 ms, and the third was not timed.
- A second run could not remove the module cache of the first, which the Go command leaves
  read-only; the test needs that cleanup.
- Not tried: a cold build cache, the first compile of gofloor in a new module cache; Windows and
  macOS.

Tried on 2026-11-25 on linux/amd64, for section 9.6, under go1.27.3 and go1.26.0: the two methods
that the evidence tests rest on.

- With an empty build cache, golangci-lint built in 10.5 s and govulncheck in 3.7 s under
  go1.27.3, and in 10.1 s and 3.6 s under go1.26.0; their files are 57.7 MB and 15.9 MB, and
  57.3 MB and 15.0 MB.
- A fresh tools folder that holds a hard link to a built tool's file is taken by the build in 4 to
  5 microseconds, and the tool then runs, so every run can have an empty golangci-lint cache at the
  cost of one link.
- Not tried: Windows, where no hard link was tried; macOS; the bytes of the modules' zips, which is
  the download size.

Tried on 2026-11-25 on linux/amd64, for sections 4.1 and 11, point 4: the suite's three forms in a
module whose `go.mod` names `toolchain go1.27.4` and whose `floor.json` is of profile `strict`.

- The three forms passed: the first switched to go1.27.4 as `go.mod` names, the second ran the
  suite under go1.27.4 and the fixtures under go1.26.0, and the third under go1.26.0; 57 s, 66 s
  and 70 s.
- The second form fails where `GOSUMDB=off` is exported, as the trial's own environment has it:
  the Go command then refuses a toolchain that is not the host's own, unless `GOPROXY` is one
  `file://` folder (section 12).
- Not tried: the own floor alone in such a module; the trial of gofloor's own check ran the whole
  check with the line.

Tried on 2026-12-01 on GitHub, for section 10: whether the run that a push to a branch starts,
whose job `floor` the job's `if` skips, lets a required `floor` pass while the pull request's own
run fails. The trial used a public scratch repository, `nzneit/required-check-probe`, with a
ruleset that required `floor` and had no bypass actors, and a workflow of `init`'s shape whose one
step failed while a file `FAIL` was present.

- A failing pull-request run alone blocked the merge. With the skipped push run created first and
  the failing pull-request run second, the merge was blocked and `gh pr merge` was refused ("the
  base branch policy prohibits the merge"); so it was after six more pushes, each with the push
  run created 1 to 7 s first, and after the skipped run was run again, so that it was the newest.
  A passing pull-request run beside the skipped one left the pull request `CLEAN`. So the reading
  of 2026-11-25 above, that "a skipped job reports success and cannot block a required check",
  does not make the skipped run satisfy the check while a pull request's run of the same name
  fails.
- The record is a summary in the own adoption's working notes, which are not in the repository,
  and in the body of gofloor's pull request 11, which counts seven more pushes where the notes,
  and the commits of a local clone outside the repository, count six. No run id was kept, and the
  scratch repository was deleted afterwards, so the runs cannot be read again.
- Not tried: a pull-request run created before the push run, never seen in eight pushes; a ruleset
  that ties the check to an app, which the next entry tries; branch protection instead of a
  ruleset; a pull request from a fork; that the passing pull request was merged.

Tried on 2026-12-29 on GitHub, for section 10: the same question in gofloor's own repository, in its
pull request 16, where the runs can be read again. The ruleset of `main` requires `floor` alone,
ties it to the app GitHub Actions and has no bypass actors.

- At `c1b4bd0`, a commit that does not compile, on purpose, the push run 52534449490 was created
  first and its job `floor` was skipped; the pull request's run 52534457644 was created 3 s later
  and its job `floor` failed. GitHub's API then gave the pull request the merge state `blocked`,
  with no conflict (`mergeable` was true). So the skipped job did not satisfy the required check
  while the pull request's own job had failed.
- At `907c884`, the revert of that commit, with the skipped job of the push run 52534972412 beside
  the passing job of the pull request's run 52534981730, the merge state was `clean`.
- Not tried: a merge while the state was `blocked`; a skipped run that is run again, so that it is
  the newest; the cases that the entry above leaves.

## 17. Alternatives considered

The trials, sources and alternatives of `crap` are sections 10, 13 and 14 of the crap design.

### cmd/floor

Common case: an author at the root of the module runs the check before committing and reads what failed.

**A. Pinned in the adopter's go.mod, nothing owned**

- `tool` and `require` lines in the adopter's `go.mod`
- `check [check ...]`, `fix`, `init [--profile strict]`
- optional `floor.json`

```
go tool floor check

go tool floor fix

go get -tool github.com/nzneit/gofloor/cmd/floor@v0.4.0
```

**B. A separate module file, owned files and a sync step**

- `floor.mod` and `floor.sum` at the root
- `check`, `fix`, `init`, `sync`
- the lint configuration, the workflow, `.gitattributes` and a section of `AGENTS.md` owned by the tool, with a failure when one differs

```
go tool -modfile=floor.mod floor check

go get -tool -modfile=floor.mod github.com/nzneit/gofloor/cmd/floor@v0.4.0

go tool -modfile=floor.mod floor sync
```

**C. No pin; the version rides in the command** (expected to lose)

- the version written in `floor.json`, in `AGENTS.md` and in the workflow
- `check`, `fix`, `init`, `upgrade`
- the tool refuses to run when its own version differs from the one in `floor.json`

```
go run github.com/nzneit/gofloor/cmd/floor@v0.3.1 check

go run github.com/nzneit/gofloor/cmd/floor@v0.4.0 upgrade
```

Third design: not needed; option A already removes the long command and the second upgrade step.

| Criterion | A | B | C |
|---|---|---|---|
| Ease of use for the common caller | Shortest command, the same on every host | A long command to copy exactly | A long command that carries a version |
| Interface size | 3 commands, 2 lines in `go.mod`, 1 optional file | 4 commands, 2 module files, 4 owned files | 4 commands, the version in 3 or more files |
| Generality | One upgrade step, which a dependency bot is expected to propose (section 14, point 1) | Two upgrade steps; a bot does not read a module file with another name | One upgrade step, typed by hand |
| Information hidden | Lint configuration, tool versions and each profile's two dials stay in the tool | The lint configuration sits in the repository and must be guarded | As A, but the version leaks into prose |
| Implementation simplicity | No code for drift or sync; standard library only | Drift detection, sync, editing a section of a file | A check of its own version, rewriting of text |
| Efficiency | 14 ms to start once built | The same | The same |

Pick: A.

Losers: B, because every upgrade needs a second step and the owned files exist mainly to be policed.
Losers: C, because the literal author must copy a versioned command exactly and nothing can propose an upgrade.

### internal/report

Common case: an agent reads the output of a failed run and must change the right lines with no other source.

**A. Grouped by rule**

- a summary line for each check
- for each rule: its name and count, `Why:`, `Fix:`, then findings as `file:line:col  message`
- `Result:` and `Rerun one check:` lines at the end

```
go tool floor check

go tool floor check lint
```

**B. Flat lines and an explain command** (expected to lose)

- one line for each finding: `file:line:col: message (rule)`
- `explain <rule>` prints the reason and the fix

```
go tool floor check

go tool floor explain errcheck
```

Third design: not needed; option A asks nothing more of the caller.

| Criterion | A | B |
|---|---|---|
| Ease of use for the common caller | Everything needed is in one output | A second command for each rule |
| Interface size | One format | One format and one more command |
| Generality | The same text for a person, an agent and a CI log | The same |
| Information hidden | Tool names stay behind check names | The same |
| Implementation simplicity | Group the findings and attach the ledger text | Simpler |
| Efficiency | The reason is printed once for each rule | The shortest output |

Pick: A.

Losers: B, because the literal author would need a second step to learn why.
