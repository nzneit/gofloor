# gofloor: design

Date: 2026-11-18.

Status: the design below was agreed in conversation on 2026-11-18, in two passes. First the
maintainer answered eighteen questions about goals and constraints, one at a time (section 2).
Then eight design sections were presented and approved one by one (sections 4 to 13). Nobody else
has reviewed it. Nothing is built, and the repository is local only.

`gofloor` is a working name for the repository and the module. `floor` is the working name of the
command. Until version 1 only the maintainer's own projects pin it, so a rename stays cheap.

Every number in this document was measured on 2026-11-18 on one Linux machine with 16 cores, with
the tool versions that section 3 names. The raw outputs were in a session scratch folder and are
not kept. Measure again before relying on a number.

## 1. Purpose

gofloor is a quality floor for Go projects: one command that a person, a coding agent and CI all
run, which accepts a commit or refuses it, and says in plain text what to change.

The goal is a mechanical floor under code that agents write. A change that breaks a rule the
tools can check is refused before a reviewer spends attention on it. Two things follow from that
goal and are not goals of their own: a new project starts with build, test and quality checks
already in place, and every project that uses gofloor is checked in the same way.

gofloor is not a supported product. The repository is public and readable, with no promise of
support to anyone. At version 1 it may become the maintainer's organization's template for new Go
codebases; nothing in this design may rule that out, and nothing organization-specific is ever
put in this repository.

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
11. **Outcomes.** Pass, fail, or a named gap (a check that could not run on this host). There is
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
18. **Network.** Everything is fetched by the Go command with the machine's own Go settings. No
    release binaries are downloaded. Nothing is ever sent anywhere. How the organization's
    machines reach Go modules is unknown for now.

Two later decisions amend these. The maintainer accepted one more download, of a public advisory
database, so that the check for malicious modules can run without sending the dependency list to
a public service (section 6). The maintainer accepted one more place the tool writes, the user's
cache folder (section 8).

A limit stated plainly: "loosening needs a written reason" makes a bypass visible, not
impossible. An agent can always write a reason. Judging the reason stays with review.

## 3. Background

On 2026-11-18 thirteen candidate tools were run against a snapshot of rollproof at commit
`75570bb`, a Go command-line tool of about 27,700 lines in two modules. Its CI then ran `go vet`,
`go test` and a check that the binary is static. Versions used: Go 1.27.3, golangci-lint 2.15.0,
govulncheck 1.10.0, osv-scanner 2.7.1.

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
  every adopter.
- **Its module file names the older of the two supported Go releases.** When a stand-in tool
  declared Go 1.27, pinning it raised an adopter's `go 1.26` line to 1.27.

An upgrade is the same command with a newer version, or a dependency bot's change to the
`require` line. There is no second step.

### 4.2 The commands

```
go tool floor check [check ...] [--scheduled]
go tool floor fix
go tool floor init [--profile strict]
```

- `check` runs the floor (section 5). With names of checks it runs only those. With
  `--scheduled` it runs only the checks whose answer can change without a commit, and only when
  the profile says a scan is due (section 10).
- `fix` applies what the tools can fix themselves: formatting, the lint fixes that are safe to
  apply, and a tidy module file.
- `init` writes the starting files once (section 10).

The command is run from the root of the adopter's root module. It needs no git repository.

### 4.3 The settings file

`floor.json` at the module root is optional. With no file the profile is `standard`. Section 6
gives its content.

### 4.4 Exit codes

| Code | Meaning |
|---|---|
| 0 | Pass. On a run outside CI this includes named gaps, which the output lists. |
| 1 | The code does not meet the floor. |
| 2 | The check itself could not run: a tool crashed, the settings are invalid, a tool printed something the tool cannot read, or, in CI, a named gap. The author must not change code to fix this. |

In CI a named gap is a failure, with exit code 2, because the remedy is in the runner and not in
the code. How a CI run is recognised is an open point (section 14, point 1).

### 4.5 Nothing is owned

gofloor owns no file in the adopter's repository. The lint configuration, the tool versions and
the profile values stay inside the tool and move with its version. The files that `init` writes
belong to the adopter from then on. So there is nothing to drift and no step that brings files
back in line after an upgrade.

## 5. What `check` runs

Six checks, in this order, cheapest first.

| Check | What it verifies | Runs |
|---|---|---|
| `tidy` | `go.mod` and `go.sum` hold exactly what the code needs | `go mod tidy -diff` |
| `build` | Every package and every test compiles | `go build` and `go vet` |
| `lint` | Formatting and the fixed rule set | golangci-lint, with a configuration the tool assembles |
| `vulnerabilities` | The rules of section 6 | govulncheck, then the profile is applied to its output |
| `compromised` | No dependency is a known malicious module | osv-scanner in offline mode |
| `test` | The tests pass with the race detector and in shuffled order | `go test -race -shuffle=on` |

Rules across the checks:

1. **Every check after `build` runs even when another fails**, so the author sees every failure
   in one pass.
2. **A broken build stops the checks that need compiled code:** `lint`, `vulnerabilities` and
   `test`. They are reported as "not run: the build failed", so that one compile error does not
   become four reports.
3. **Build tags are discovered, not configured.** The tool reads the `//go:build` lines, takes
   the tags that are not a system, an architecture or a Go release, and analyses the code twice:
   with none of them and with all of them. Which tags are left out because they mean "never
   build this file" is an open point (section 14, point 6).
4. **Tests behind a discovered tag are compiled and linted and not run.** They need
   infrastructure the floor does not have. The output says so in one line.
5. **Analysis targets Linux by default.** `build`, `lint` and `vulnerabilities` run for Linux
   whatever the host, because that is what CI will see. A setting for more targets is added when an adopter needs
   it.
6. **Tests run on the host when the code builds there.** When it does not and the host is not a
   target, that is a named gap.
7. **Every module in the repository is checked.** The tool finds nested modules and runs each
   check in each. Folders named `testdata` or `vendor`, and folders whose name begins with a dot
   or an underscore, are not searched. The pin lives only in the root module.
8. **`go vet` is the Go toolchain's own**, and the copy inside golangci-lint is switched off, so
   that each finding is reported once. A vet finding cannot be suppressed.
9. **Formatting is part of `lint`.** The output labels formatting findings and points at `fix`.
10. **A tool that crashes or prints something unreadable is never a pass.** It is exit code 2,
    with the tool's own output shown.

### 5.1 Named gaps

A named gap is a check that could not run for a reason that belongs to the host. The list is
fixed:

- No C compiler, so the tests ran without the race detector.
- No network, so there is no vulnerability data.
- The code does not build for this host and the host is not a target, so no tests ran.

Outside CI a run with gaps still passes and lists each gap under "Not verified on this host". In
CI each gap is a failure, with exit code 2. Anything else that stops a check is exit code 2 on
every run.

## 6. Vulnerability rules, profiles and settings

### 6.1 The profiles

| Dial | `standard` | `strict` |
|---|---|---|
| Grace period | 14 days | none |
| What counts | vulnerable code that is called | any vulnerable module the build requires |
| Scheduled scan | weekly | nightly |

"What counts" has three values, from narrow to wide: `called` (the vulnerable code is reached
from the adopter's code), `imported` (its package is imported), `required` (its module is in the
build). These are the three levels at which govulncheck reports.

### 6.2 How a vulnerability is judged

1. **A finding that counts fails once its grace period is over.** Inside the period it is a
   warning, printed with its fix and the day it becomes a failure.
2. **The clock starts at the advisory's latest change**, not at its first publication. A fix that
   arrives late still gets the full period. Days are counted in UTC.
3. **No published fix, no failure, in both profiles.** The finding is printed on every run.
4. **A fix in the standard library is a change to `go.mod`.** The message names the command that
   raises the toolchain line. The Go command then downloads that toolchain itself, and CI
   follows the same line.
5. **Test code is scanned too.**
6. **With no vulnerability data the check is a named gap**, a failure in CI.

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

- `profile` is `standard` or `strict`.
- `vulnerabilities.grace_days` and `vulnerabilities.counts` override the first two dials.
  `schedule.every` (`week` or `day`) overrides the third.
- A value looser than its profile needs a `reason` in the same object. Without one the tool
  exits with code 2. A tighter value needs none.
- A key the tool does not know is exit code 2, so that a typing error is not read as "default".

### 6.4 The `compromised` check

The Go vulnerability database lists at least one malicious module, as `GO-2025-3451`, with
nothing a program can read to tell that it is malicious, no fix and no call information. Under
the rules of 6.2 it would pass. So malicious modules get a check of their own.

- **Data.** The OpenSSF malicious-packages reports, which use identifiers that begin `MAL-` and
  cover Go. On 2026-11-18 the OSV database for Go held 9,959 advisories, 20 of them `MAL-`.
- **Tool.** osv-scanner, built through Go, in offline mode only. Its default mode sends the
  dependency list to a public service, which would leak internal module names. In offline mode
  it downloads one archive of about 13 MB and matches locally in about 0.3 s.
- **Rule.** A dependency with a `MAL-` report fails at once. There is no grace period, no
  reachability test and no suppression. Only `MAL-` reports are used from this tool; the
  others are govulncheck's.
- **Fixture.** A hand-written `go.mod` that names the typosquat `github.com/boltdb-go/bolt`. The
  module is never downloaded. osv-scanner reported `MAL-2025-2545` for it.

How often the archive is refreshed is an open point (section 14, point 7).

## 7. Output

One plain-text format, read by people, agents and CI logs.

```
floor v0.1.0 · profile standard · go1.27.3 · linux/amd64

tidy              ok      0.1 s
build             ok      3.2 s   tag sets: none; cluster,e2e
lint              FAIL    5.1 s   265 findings, 111 fixed by: go tool floor fix
vulnerabilities   FAIL    6.0 s   5 past grace, 2 inside it
compromised       ok      0.3 s
test              ok     30.4 s   tests behind tags cluster, e2e compiled, not run

lint
  errcheck (62): an error result is dropped
    Why: a dropped error hides a failed write or close.
    Fix: handle the error, or suppress with //nolint:errcheck // <reason>
    internal/cluster/registry.go:40:16  Error return value of `ln.Close` is not checked
    ...

vulnerabilities
  GO-2026-6603  golang.org/x/net v0.57.0  FAIL  past grace since 2026-10-22
    Called from internal/cluster/cluster.go:407
    Fix: go get golang.org/x/net@v0.60.0
  GO-2026-6865  github.com/klauspost/compress v1.19.2  warning  fails from 2026-11-19
    Fix: go get github.com/klauspost/compress@v1.20.2

Suppressions in this repo: 0
Result: FAIL (lint, vulnerabilities)
Rerun one check: go tool floor check lint
```

The example uses the findings of section 3. Its two dates are worked from the advisories'
publication dates; the tool works from each advisory's latest change (section 6.2).

Rules:

1. **A summary first**, one line for each check with its outcome and its duration.
2. **Findings are grouped by rule.** The rule's reason and fix are printed once, then its
   findings, one to a line, as `file:line:col  message`, so that editors and scripts can read
   them.
3. **The reason and the fix come from the rule's ledger row** (section 9). A rule with no row has
   no message and cannot ship.
4. **One form of suppression:** `//nolint:<rule> // <reason>` on the line it is for. The rule
   must be named and the reason is required. A suppression that matches nothing is a finding.
5. **Every run prints the number of suppressions for each rule.**
6. **What cannot be suppressed in the code:** `tidy`, `build`, `test` and `compromised`.
   `vulnerabilities` is relaxed only through the settings file.
7. **A failed test shows Go's own output for the failing tests**, the shuffle seed, and the
   command that reproduces the failure.
8. **Not in 0.1:** colour, flags for more or less output, and GitHub annotations.

## 8. Inside the tool

| Part | Its one job |
|---|---|
| `settings` | Read `floor.json` and resolve the profile and overrides into one policy value |
| `repo` | Find the modules, the build tags and the targets, and what this host can run |
| `tools` | Build each pinned tool once and run it; tell "ran and found things" from "could not run" |
| `checks` | One unit for each check; each takes the repository and the policy and returns findings |
| `ledger` | The embedded rule table: tool versions, and each rule's defect class, reason and fix |
| `report` | Produce the text of section 7 and the exit code |
| `scaffold` | `init`: write the starting files once |

Mechanics:

1. **A tool is built for the host and only then run with the target in its environment.** Each
   tool is built once for each version, with `go install <package>@<version>`, into the user's
   cache folder, and run from there. Setting the target system while building produces a binary
   for that system, which the host cannot run. A host-built golangci-lint analysed a package for
   Windows correctly.
2. **The lint configuration is assembled on every run from the ledger rows** and written outside
   the repository, as JSON. A layer (section 2, point 17) will supply more rows; that is the
   extension point, and it is the reason the configuration is never a hand-edited file.
3. **The clock is passed in**, so that grace periods are tested with fixed dates.
4. **Checks run one after another** in 0.1.
5. **Deliberately absent:** plug-ins, checks defined by the adopter, and merging of
   configurations.

Where the tool writes: into the repository only through `fix` and `init`; into Go's own caches;
and into the user's cache folder (built tools and the OSV archive). None needs administrator
rights.

The size is estimated at about 1,500 lines with tests besides.

## 9. The ledger and how the tool proves itself

### 9.1 The rule for a tool or a rule set

To get in, it needs a row with all of these:

1. A defect class in one sentence, something an agent or a junior plausibly writes.
2. A broken fixture that it rejects for the stated reason.
3. No overlap: nothing already admitted rejects that fixture.
4. Numbers from real code: findings and run time on rollproof, a sample project and the canary,
   and a read sample that says how many findings would be fixed.
5. A failure message the literal author can act on.
6. It is built through Go and runs on all three hosts, or the row says it runs in CI only and
   why that is worth it.

It stays while all of these hold, checked at every release:

- Its fixture is still rejected, and by it alone.
- Suppressions stay low. Each names its rule, so noise is counted for each rule across adopters.
- Its upkeep stayed within its share.
- Upstream supports the current Go release.

A gate that works leaves little trace, so "it stopped finding anything" is not a test for
removal. The maintainer decides on the row; an agent gathers the evidence. Each rule set inside
golangci-lint gets its own row and its own fixture.

### 9.2 The ledger file

One file, embedded in the tool. Each row holds: the rule's name and its check; the tool and its
pinned version; the defect class, the reason and the fix; the rule's own settings; the fixture's
path and the text expected in the output; and the evidence (findings, run time, read sample,
date). The readable ledger document is generated from this file, and a test fails when the two
differ.

### 9.3 Three proofs for every row

1. **It rejects its fixture.** A small module with the defect must fail with exit code 1, naming
   this rule at the expected line with the row's message.
2. **It alone rejects it.** With this row switched off, the same fixture must pass.
3. **The clean module still passes.** One shared module without defects stays green with every
   row on. In 0.2 it becomes the template's sample program.

The fixtures sit under `testdata`, so that neither the Go command nor gofloor's own check treats
them as part of gofloor.

Checks that depend on dates and on outside data run against fixed data: a small local advisory
database with fixed dates and a fixed clock, and a small local archive that holds the typosquat's
report. One job also runs both against the live sources. The named gaps are tested by provoking
them: the race detector with the C compiler disabled, the vulnerability data with the network
cut off.

### 9.4 Where the proofs run

On every pull request to gofloor: Linux, macOS and Windows, each with the two supported Go
releases, six jobs. On a public repository these runners are free. gofloor must also pass its own
`check` under `strict`.

"Supported" means these jobs pass on that system. Anything else is written as "expected to work,
not verified": at the start, processor architectures other than the one each runner offers, and
Windows without administrator rights (section 12).

### 9.5 The candidate rows for 0.1

The rows are proposed here and earned in the build. A rule that cannot produce a fixture it alone
rejects is dropped and reported to the maintainer.

Checks that are not lint rules: `tidy`, `build` (compile, and `go vet`), `test` (pass, race,
shuffle), `vulnerabilities`, `compromised`.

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
| intrange | 3 | 13 |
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
their fixture alone or not at all. nolintlint is needed for rule 4 of section 7 whatever it
finds.

That is 33 rule sets of golangci-lint: its five defaults less `govet` (section 5, rule 8), 27
more, and two formatters.

Still to evaluate, each as a task of its own with a proper read sample and a tuned
configuration: nilaway and gosec.

One row carries a known risk. golangci-lint's maintainers recommend their released binaries and
say that installs from source "aren't guaranteed to work" (section 16). gofloor builds it from
source at one exact version, because nothing else passes through a network that allows only a Go
module proxy. The proofs of 9.3, on three systems and two Go releases, are the test that the
maintainers say such a build lacks. If a release of golangci-lint does not build this way,
gofloor does not move to it.

### 9.6 A release is an evidence pack

An agent prepares it, and the maintainer approves or rejects it:

- The version changes.
- The proofs green on all six jobs.
- Findings before and after on rollproof, a sample project and the canary, and how many the
  tools fix themselves.
- Suppressions for each rule in the adopters.
- Performance:
  - for each check, wall time and CPU time, the median of five runs with warm caches, on the
    same three repositories;
  - for each lint rule, its cost on rollproof, measured by switching each off in turn;
  - a first run on a clean machine: build time for each tool, download size and disk use;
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

- **Triggers:** pull requests, pushes to the default branch, a daily schedule, and manual runs.
- **Actions are pinned by commit**, and its permissions are read-only.
- **It is the same under every profile.** The schedule fires daily and runs
  `go tool floor check --scheduled`; the tool decides whether a scan is due: every day under
  `strict`, Mondays (UTC) under `standard`. On other days it exits at once. So the third dial lives in
  `floor.json`, and a change of profile never means editing the workflow.
- **The scheduled run covers `vulnerabilities` and `compromised` only.**
- **`floor` is the job to require** before a merge. That is a setting of the repository, which
  gofloor cannot make; the README names it.

The instruction file:

```
## Quality floor
Before every commit, run `go tool floor check` and make it pass.
- Run `go tool floor fix` first. It applies what the tools can fix themselves.
- Never weaken the floor to get to green. Do not edit `floor.json` or delete a test.
- A suppression is `//nolint:<rule> // <reason>` on the one line it is for.
  The reason says why the rule is wrong here.
- Exit code 2 means the check could not run. Do not change code to fix it.
  Report the output.
```

It is a plain file, so that any coding agent can use it.

An existing project comes in with four commands:

```
go get -tool github.com/nzneit/gofloor/cmd/floor@v0.1.0
go tool floor init
go tool floor fix
go tool floor check
```

When the module is not at the root of its git repository, `init` does not write the workflow. It
prints the file to place at the git root, with the working directory set.

Two limits:

- GitHub switches off scheduled workflows in a public repository after 60 days without activity
  (section 16). The quietest repositories lose the scheduled scan. Nothing in the tool can fix
  that; the README says so.
- The daily schedule costs up to six near-empty runs a week under `standard`.

## 11. Versions and releases

1. **One number covers everything:** tool versions, rules and profile values. An adopter records
   one gofloor version in one place.
2. **The number says whether new failures are possible.**
   - Patch: code that passed still passes.
   - Minor: may add findings, through a new or changed rule or a newer tool.
   - Major: changes what the adopter touches, such as the settings, a command or what a profile
     means.
3. **Every minor ships its numbers** (section 9.6).
4. **New failures arrive only by choice.** Code that passes at a pinned version passes at that
   version for good. The exception is section 6: advisories are live data and not part of a
   release.
5. **No backports.** Only the newest release gets fixes. Old versions keep working, and an
   adopter may skip versions.
6. **Go:** the two most recent releases.
7. **Before version 1 the number is 0.x**, anything may change, and only the maintainer's own
   projects adopt.

An upgrade that adds findings carries its own fixes in the same change. Whether that makes
adopters put upgrades off is what 0.3 is for; if it does, the file of exempted old findings
(section 2, point 6) is designed then.

## 12. Hosts and network

**Hosts.** Authors work on Linux, macOS and Windows. Adopters' CI is Linux. A Windows author who
uses WSL is a Linux host; WSL is not required.

Windows without administrator rights cannot be reproduced on a hosted runner, which runs with
them. It is held by construction: gofloor never asks for more rights and writes only where
section 8 says. It stays "not verified" until the maintainer runs it on a machine set up that
way, which is a condition for version 1.

**Network.** Three uses and no others:

1. Modules, fetched by the Go command with the machine's own settings (proxy, checksum database,
   private-module settings), on a first run and on an upgrade.
2. The Go vulnerability database, read by govulncheck on every vulnerability check.
3. The OSV archive for Go, downloaded by osv-scanner for the `compromised` check.

Nothing about the adopter's code or dependencies is sent anywhere. There is no telemetry. No
release binary is downloaded.

Without a network and with warm caches, every check runs except `vulnerabilities`, and
`compromised` when no archive was downloaded before. Each of those is a named gap. A setting for the address of a mirror of either database is added when an adopter
needs it.

## 13. rollproof's adoption and the order of work

### 13.1 What rollproof requires of 0.1

- A module that is not at the root of its git repository: rollproof sits in a subfolder of
  another repository (sections 4.2 and 10).
- Two modules (section 5, rule 7). The second showed 60 findings.
- Build tags and Linux-only files: 7 tagged files and 24 files tagged `linux` (section 5,
  rules 3 to 6).

### 13.2 The adoption

It starts after rollproof's current work is merged, so that the two do not meet in one branch.

1. Raise the dependencies that carry vulnerabilities, and the toolchain line.
2. One mechanical commit from `fix`.
3. The remaining findings, fixed or suppressed with a reason.
4. Replace the steps of rollproof's pull-request workflow with `go tool floor check`.

Measured while doing it: agent time to reach green (the bar is about a day; more means the floor
is too strict); suppressions for each rule (a rule that mostly earned suppressions is a candidate
for removal before 0.1 ships). `strict` is run for evidence and not adopted; rollproof stays on
`standard`.

Step 4 changes a file of the repository that hosts rollproof, outside rollproof's own folder,
and that repository's rules apply to it. One of its recorded decisions limits what a hosted
project's workflows may run on a pull request and on a schedule. The plan for the adoption, which
is written in that repository, proposes an amendment there for the maintainer's word. While
rollproof stays in that repository its scheduled scan is on manual trigger.

### 13.3 The order

| Step | Content | Needs the maintainer's word |
|---|---|---|
| 1 | This spec, then a plan, in the local repository | Review of this file |
| 2 | Build 0.1 with its ledger and fixtures | |
| 3 | Publish the repository and tag a release candidate | Yes: it becomes public |
| 4 | rollproof adopts | The amending row |
| 5 | Release 0.1 with its evidence pack | Approval of the pack |
| 6 | 0.2, the template for new projects; 0.3, the first real upgrade | |

### 13.4 Conditions for version 1

- rollproof and one new project have each taken two upgrades without hand repair. The new
  project is the first real Go project the maintainer starts after 0.2.
- The run on a Windows machine without administrator rights.
- How the organization's machines reach Go modules and the two databases is known.
- The decision on the file of exempted old findings, from what 0.3 showed.

## 14. Open points for the plan

1. **How a CI run is recognised.** Proposed: the environment variable `CI` is `true`, which
   GitHub Actions sets. Not put to the maintainer.
2. **Whether Dependabot proposes a change to a tool's `require` line.** `go get -tool` marks it
   `// indirect`. GitHub documents `allow` with `dependency-type: all`, which for Go modules
   includes indirect dependencies (section 16); `init` writes that. It is proven only when the
   first upgrade is proposed.
3. **Scheduled workflows in a private repository.** GitHub's page states the 60-day rule for
   public repositories and says nothing of private ones.
4. **A local folder as govulncheck's database.** Its documentation says a database that follows
   the published layout can be named with `-db`. Not tried. The fixed data of section 9.3
   depends on it.
5. **The canary in CI.** `github/gh-actions-lock` is public and carries no licence. gofloor
   reads it at a pinned commit and copies nothing from it. If that is not acceptable its numbers
   are gathered on the maintainer's machine.
6. **The tags left out of discovery** (section 5, rule 3), such as `ignore`, `cgo` and `unix`.
7. **How often the OSV archive is refreshed.** Proposed: at most once a day, and a run without a
   network uses the archive it has and says how old it is.
8. **The settings' shape when two values in one object need different reasons.**
9. **Two runs that build the same tool at the same time.**
10. **Peak memory on Windows**, which the standard library does not report for a child process.
11. **The template's step that renames the module**, for 0.2.
12. **The first evidence pack has no previous release** to compare with.
13. **The README and the licence file**, written with the first code.

## 15. Not in the first release

- Mutation testing and fuzzing, as opt-ins on packages the adopter names. Mutation testing will
  report and never gate, because some surviving mutants are equivalent to the original code.
  Fuzzing will run on a schedule for a fixed time; a crash fails that run, and the saved input
  then fails the ordinary tests.
- The template for new projects (0.2).
- Layers.
- A git hook.
- Severity as a dial. The Go vulnerability database assigns none; osv-scanner shows one where a
  linked advisory has it.
- An exception for one advisory.
- The file of exempted old findings.
- Targets other than Linux as a setting.
- GitHub annotations, colour, and a second output format.
- Release, signing, software bills of materials, container images.
- Checks of files that are not Go.

## 16. Sources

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
  an excluded report are NOT_GO_CODE, NOT_IMPORTABLE, EFFECTIVELY_PRIVATE,
  DEPENDENT_VULNERABILITY, NOT_A_VULNERABILITY and WITHDRAWN. Malicious modules are not
  mentioned.
- The Go vulnerability database's entry `https://vuln.go.dev/ID/GO-2025-3451.json`: "This module
  is a malicious typosquat, attempting to take advantage of confusion with the
  github.com/boltdb/bolt module." It has no aliases and no fixed version.
- OpenSSF, `https://github.com/ossf/malicious-packages`, the folder `osv/malicious/go` and the
  report `MAL-2025-2545` for `github.com/boltdb-go/bolt`, whose ecosystem is "Go".
- osv-scanner, "Installation", `https://google.github.io/osv-scanner/installation/`:
  "go install github.com/google/osv-scanner/v2/cmd/osv-scanner@latest" and "This requires Go
  1.26.2+ to be installed."
- osv-scanner, "Offline mode", `https://google.github.io/osv-scanner/usage/offline-mode/`:
  "Offline scanning checks your project against a local database instead of calling the OSV.dev
  API."
- govulncheck, `https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck`: "Use the -db flag to
  specify a different database, which must implement the specification at
  https://go.dev/security/vuln/database."
- Go blog, "How Go Mitigates Supply Chain Attacks", `https://go.dev/blog/supply-chain`: "If a
  module gets compromised and a new malicious version is published, no one will be affected
  until they explicitly update that dependency."
- GitHub, "Disabling and enabling a workflow",
  `https://docs.github.com/en/actions/how-tos/manage-workflow-runs/disable-and-enable-workflows`:
  "In a public repository, scheduled workflows are automatically disabled when no repository
  activity has occurred in 60 days."
- GitHub, "Dependabot options reference",
  `https://docs.github.com/en/code-security/dependabot/working-with-dependabot/dependabot-options-reference`:
  under `allow`, `dependency-type: all` is "All explicitly defined dependencies. For `bundler`,
  `pip`, `composer`, `cargo`, `gomod`, `uv`, also the dependencies of direct dependencies."

Tried on 2026-11-18 on the machine of section 3:

- `go get -tool` with a tool that has no dependencies adds a `tool` line and one `require` line
  marked `// indirect`. A tool whose module declares a newer Go release raises the adopter's
  `go` line.
- golangci-lint 2.15.0 accepts a JSON configuration that lies outside the repository.
- A golangci-lint built for the host analyses a package for another system when that system is
  set in its environment.
- osv-scanner 2.7.1, in its default mode and in offline mode, reports `MAL-2025-2545` for a
  hand-written `go.mod`.

## 17. Alternatives considered

### cmd/floor

Common case: an author at the root of the module runs the check before committing and reads what failed.

**A. Pinned in the adopter's go.mod, nothing owned**

- `tool` and `require` lines in the adopter's `go.mod`
- `check [check ...] [--scheduled]`, `fix`, `init [--profile strict]`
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
| Generality | One upgrade step, which a dependency bot can propose | Two upgrade steps; a bot does not read a module file with another name | One upgrade step, typed by hand |
| Information hidden | Lint configuration, tool versions and profile values stay in the tool | The lint configuration sits in the repository and must be guarded | As A, but the version leaks into prose |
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
