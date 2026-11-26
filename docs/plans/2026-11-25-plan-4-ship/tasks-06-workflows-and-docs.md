# Tasks 16 to 18: gofloor's workflows, the README and the licence, the evidence pack

Read `README.md` first. Spec: 6.4; 9.3; 9.4; 9.6; 10; 11, point 3; 12; 13.3; 14, points 1, 2, 4, 14,
16 and 17. Trials: H14, section 4; H17, sections 3 to 6; H20, sections 1, 2, 5 to 9, 11 to 13; H21;
H22, item 4; H24. Rulings G89 to G96, G105, G106, G109, G111, U6, U10, U11, U14, Z12, Z18, Z23, Z24.

### Task 16: gofloor's workflows and the files of expected skips

**Files:**
- Create: `.github/workflows/floor.yml`, `.github/workflows/proofs.yml`
- Create: `.github/skips/Linux.txt`, `.github/skips/macOS.txt`, `.github/skips/Windows.txt`
- (`.github/dependabot.yml` is task 11's, with `init`'s text.)

**Interfaces:**
- Consumes: `floortest.FetchHint`'s two commands, as text; task 15's suite stream; G91's two
  toolchains.
- Produces: the files above. No Go name changes.

**The maintainer's word, which is this task's first step:** it covers one read of Go's release page
for the newest patch of each supported release, and nothing else (G91; the kickoff's rule on
downloads). The controller expects `1.26.11` and `1.27.4`, the two the spec's section 16 names for
2026-11-18; only go1.27.3, go1.26.0 and go1.27.4 are on the machine, so the gate proves go1.26.0 and
go1.27.4 and the jobs prove what they run. The two texts below hold `<1.26.x>` and `<1.27.y>`; this
step replaces each `<1.26.x>` and `<1.27.y>` with the number it read; the two `env GOTOOLCHAIN=`
lines keep the `go` before it.

- [ ] **Step 1: Read the two numbers, with the maintainer's word**

- [ ] **Step 2: Write `proofs.yml`**

The six jobs are one matrix job, `fail-fast: false` so that one system's failure does not cancel the
other five, and `GOTOOLCHAIN` pinned per job, or the job of the 1.26 release would prove go1.27.4
twice, since `go.mod` names it (G92; H11, "Surprises").

```yaml
name: proofs
on:
  pull_request:
  push:
    branches:
      - main
  workflow_dispatch:
permissions:
  contents: read
jobs:
  proofs:
    runs-on: ${{ matrix.os }}
    timeout-minutes: 20
    concurrency:
      group: proofs-${{ github.head_ref || github.run_id }}
      cancel-in-progress: true
    strategy:
      fail-fast: false
      matrix:
        os: [ubuntu-24.04, macos-15, windows-2022]
        go: ['<1.26.x>', '<1.27.y>']
    env:
      GOTOOLCHAIN: go${{ matrix.go }}
    defaults:
      run:
        shell: bash
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - uses: actions/setup-go@b7ad1dad31e06c5925ef5d2fc7ad053ef454303e # v7.0.0
        with:
          go-version: ${{ matrix.go }}
      - name: Fetch the pinned tools' modules
        run: |
          go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 version
          go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 -version
      - name: Put both toolchains in the module cache
        run: |
          env GOTOOLCHAIN=go<1.27.y> go version
          env GOTOOLCHAIN=go<1.26.x> go version
      - name: Format
        run: |
          gofmt -l cmd internal > "$RUNNER_TEMP/gofmt.txt"
          if [ -s "$RUNNER_TEMP/gofmt.txt" ]; then
            cat "$RUNNER_TEMP/gofmt.txt"
            exit 1
          fi
      - run: go vet ./...
      - name: Test
        run: |
          set +e
          go test -json -count=1 ./... > "$RUNNER_TEMP/suite.jsonl"
          code=$?
          if [ "$code" -ne 0 ]; then
            grep '"Action":"fail"' "$RUNNER_TEMP/suite.jsonl" || true
          fi
          exit "$code"
      - name: Audit the skips
        run: |
          grep '"Action":"skip"' "$RUNNER_TEMP/suite.jsonl" | sed -n 's/.*"Test":"\([^"]*\)".*/\1/p' | LC_ALL=C sort -u > "$RUNNER_TEMP/skips.txt" || true
          diff -u ".github/skips/$RUNNER_OS.txt" "$RUNNER_TEMP/skips.txt"
```

The two steps of the second toolchain stand in place of G90's one line `env GOTOOLCHAIN=<the other
toolchain of the matrix> go version`: a run step may hold an expression, but naming the other member
of a two-value matrix has no expression, and one step for each value puts both in the cache of every
job, which is what the ruling's step is for (Z23). `setup-go` reads a `toolchain` line only if its
version does; either way the Go command downloads the module's toolchain when it must (8, mechanic 2;
not tried).

- [ ] **Step 3: Write `floor.yml`**

```yaml
name: floor
on:
  pull_request:
  push:
    branches:
      - main
  workflow_dispatch:
permissions:
  contents: read
jobs:
  floor:
    runs-on: ubuntu-24.04
    timeout-minutes: 20
    concurrency:
      group: floor-${{ github.head_ref || github.run_id }}
      cancel-in-progress: true
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - uses: actions/setup-go@b7ad1dad31e06c5925ef5d2fc7ad053ef454303e # v7.0.0
        with:
          go-version-file: go.mod
      - name: Fetch the pinned tools' modules
        run: |
          go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 version
          go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 -version
      - run: go run ./cmd/floor check
  live:
    runs-on: ubuntu-24.04
    timeout-minutes: 10
    concurrency:
      group: live-${{ github.head_ref || github.run_id }}
      cancel-in-progress: true
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - uses: actions/setup-go@b7ad1dad31e06c5925ef5d2fc7ad053ef454303e # v7.0.0
        with:
          go-version-file: go.mod
      - run: go test -tags live -count=1 -run '^TestLive' ./cmd/floor
```

`CI=true` is set by Actions on every job, so a gap in the own check fails it (4.4; H17, section 2.1).
The own check runs on Linux only: it always analyses for linux/amd64 and runs under the toolchain
`go.mod` names, so another system would repeat `lint` and `vulnerabilities` and change `test` only
(G95; U11). Each job's concurrency group differs from the other workflow's, as the documentation
requires (H20, section 7; Z24).

- [ ] **Step 4: Write the three files of expected skips**

One test's name to a line, in byte order as `LC_ALL=C sort` gives it, from H17's section 3 for a
system with a C compiler on `PATH` (G93). Until task 21 they are these:

`Linux.txt`:

```
TestTheHostGapIsNamed
```

`macOS.txt`:

```
TestRaceGapWithoutACompiler
TestTheHostGapFixturePassesOnLinux
TestTheRaceGapIsNamed
```

`Windows.txt`:

```
TestABuiltToolIsMadeGofloorsOwn
TestACacheFolderThatCannotBeWritten
TestAFetchErrorIsEscaped
TestBuildRefusesAToolFileThatIsNotGofloorsOwn
TestBuildRefusesAToolsFolderThatIsNotGofloorsOwn
TestCompromisedArchiveThatCannotBeOpened
TestErrorsThatStopTheRunEscapeTheirPaths/a floor.json in a nested module
TestErrorsThatStopTheRunEscapeTheirPaths/a floor.json that cannot be read
TestErrorsThatStopTheRunEscapeTheirPaths/a folder that cannot be read
TestErrorsThatStopTheRunEscapeTheirPaths/no go.mod
TestFetchWithARelativeTMPDIR
TestLoadCannotOpenTheArchive
TestLoadListsAnUnreadableSkippedFolder
TestLoadStopsOnAnUnreadableSearchedFolder
TestTestReproduceIsEscaped/a folder with a line break and ESC
TestTheCacheFoldersGrantNothingToOthers
TestTheFetchErrorCannotHideALine
TestTheGoCommandsOwnOutputIsEscaped
TestTheHostGapFixturePassesOnLinux
TestTheReproduceLineCannotForgeTheResultLine/ESC alone, every check
TestTheReproduceLineCannotForgeTheResultLine/ESC alone, test alone
TestTheReproduceLineCannotForgeTheResultLine/a line break and ESC, every check
TestTheReproduceLineCannotForgeTheResultLine/a line break and ESC, test alone
TestTheSeedErrorCannotForgeTheResultLine
TestTidyFixWhenAFileCannotBeRead
```

The plan's README holds the same list with the reason of each row, under "Expected skips" (H17,
sections 3.2 to 3.6).

- [ ] **Step 5: Parse the YAML by hand**

No YAML reader is in the standard library. Task 9's test holds the four workflow texts and the two
Dependabot texts to the two fixed texts, line for line (Z28); a YAML reader is run on those two
copies and on gofloor's own three files. Save this as `<scratch>/parse.py` and run `python3
<scratch>/parse.py internal/scaffold/testdata/workflow.yml internal/scaffold/testdata/dependabot.yml
.github/workflows/floor.yml .github/workflows/proofs.yml .github/dependabot.yml` from the
repository root, on the maintainer's machine, where Python's `yaml` module is. Its `BaseLoader`
keeps every scalar a string, so the key `on` is not read as the boolean of YAML 1.1, which the
default loader does (H26).

```python
# Parses the files named on the command line with a YAML reader and prints each one's top keys,
# its `on` keys and its job names, or, for a Dependabot file, each entry's ecosystem and directory.
# BaseLoader keeps every scalar a string, so `on` is not read as the boolean of YAML 1.1.
import sys
import yaml

for name in sys.argv[1:]:
    with open(name, encoding="utf-8") as f:
        doc = yaml.load(f, Loader=yaml.BaseLoader)
    if "on" in doc:
        print(name, list(doc), list(doc["on"]), list(doc["jobs"]))
    else:
        print(name, list(doc), [u["package-ecosystem"] + " " + u["directory"] for u in doc["updates"]])
```

Expected (H26):

```
internal/scaffold/testdata/workflow.yml ['name', 'on', 'permissions', 'jobs'] ['pull_request', 'push', 'schedule', 'workflow_dispatch'] ['floor']
internal/scaffold/testdata/dependabot.yml ['version', 'updates'] ['gomod /', 'github-actions /']
.github/workflows/floor.yml ['name', 'on', 'permissions', 'jobs'] ['pull_request', 'push', 'workflow_dispatch'] ['floor', 'live']
.github/workflows/proofs.yml ['name', 'on', 'permissions', 'jobs'] ['pull_request', 'push', 'workflow_dispatch'] ['proofs']
.github/dependabot.yml ['version', 'updates'] ['gomod /', 'github-actions /']
```

This is a step of the execution and not a test of the suite (G83).

- [ ] **Step 6: Run the gate and the own floor**

Expected: the three forms pass; `gofmt -l cmd internal` prints nothing; `go vet ./...` clean; the own
floor ends `Result: PASS` with `Suppressions in this repo: 2`. The workflows have not run; task 21
does.

- [ ] **Step 7: Commit**

Message file: `Add gofloor's own workflows and the files of expected skips`, a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| A skip that a file does not expect | expose | the audit step's diff fails the job (G93) | the job's audit step |
| A file that cannot be fetched | expose | the step fails with the Go command's error | the fetch step |
| A suite that fails | expose | the step exits with its code and prints the failed tests | the test step |

Handlers callers must write: 0
```

```
git add .github/workflows .github/skips
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 17: The README and the licence file

**Files:**
- Create: `README.md`
- Create: `LICENSE`

**Interfaces:**
- Consumes: task 13's `docs/ledger.md` for the link, and the spec's sentences of G105.
- Produces: two files of the repository; no Go name changes.

The rules (G105, G106, Z18):

1. `README.md` is the text below, at most 150 lines, with no local path of a machine; the canary
   may be named and the first adopter is not (14, point 4).
2. `LICENSE` is the Apache License 2.0, 11,358 bytes, LF ends, whose SHA-256 is
   `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30`; the dispatch names a copy to
   copy from: a file on the machine whose bytes are these (H21: 95 byte-equal copies in 34 module
   roots of the module cache, and one outside them). The
   verification is `sha256sum LICENSE`. No source file gains a licence header (2, point 13 names the
   licence, not headers).

- [ ] **Step 1: Write `README.md`**

````markdown
# gofloor

gofloor is a quality floor for Go projects: one command that a person, a coding agent and CI all
run, which accepts a commit or refuses it and says in plain text what to change. It is a working
name. gofloor is not a supported product: this repository is public and readable, and there is no
promise of support to anyone. It is licensed under the Apache License 2.0; see `LICENSE`.

## What it checks

`go tool floor check` runs six checks, in this order:

| Check | What it verifies |
| --- | --- |
| `tidy` | `go.mod` and `go.sum` hold exactly what the code needs. |
| `compromised` | No dependency is a known malicious module. |
| `build` | Every package and every test compiles, and `go vet` finds nothing. |
| `lint` | Formatting and the fixed rule set. |
| `vulnerabilities` | A dependency or the standard library has a known vulnerability whose fix is published. |
| `test` | The tests pass with the race detector and, where files differ, without it and cgo, in a shuffled order that is the same for the same code. |

The rules behind the checks, with their numbers on real repositories, are in
[`docs/ledger.md`](docs/ledger.md).

## How to start

For a new project, three commands after `go mod init example.com/project`:

```sh
go get -tool github.com/nzneit/gofloor/cmd/floor@v0.1.0
go tool floor init
go tool floor check
```

An existing project runs four commands: the first two above, then `go tool floor fix`, then
`go tool floor check`. `fix` clears first what gofloor repairs itself.

`init` writes five files once and never overwrites one: `AGENTS.md`, `CLAUDE.md`, `.gitattributes`,
`.github/workflows/floor.yml` and `.github/dependabot.yml`. With `--profile strict` it writes
`floor.json` too. When the module is not at the root of its git repository, it writes the module's
files and prints the two repository files to place at the root, with the working directory set.

## The settings

`floor.json` at the module's root is optional; with no file the profile is `standard`.

- `profile` is `standard` or `strict`. `strict` has no grace period for a vulnerability, counts every
  vulnerable module the build requires, and its workflow runs the scheduled scan daily.
- `vulnerabilities.grace_days` and `vulnerabilities.counts` override the profile's two dials. A
  value looser than its profile needs a `reason` in the same object, or the run exits 2.
- `compromised.allow_unverified` is described under "The day the OSV archive breaks".
- The schedule is not a setting. It is the `cron` line of `.github/workflows/floor.yml`: an adopter
  who wants another frequency edits that line, and one who changes the profile changes it too.

## The output and the exit codes

The output is plain text: a header, one summary line for each check, the findings grouped by rule
with the reason and the fix, the gaps, the suppressions in the repository, and a `Result:` line.

| Code | Meaning |
| --- | --- |
| 0 | Pass. Outside CI this includes named gaps, which the output lists. |
| 1 | The code does not meet the floor. |
| 2 | The check itself could not run. The author must not change code for it. |

In CI a named gap gives exit code 2; outside CI it gives 0. A run is in CI when the environment
variable `CI` is `true`; a CI system which does not set `CI` must set it for the check. Output with
no `Result:` line did not come from gofloor: report it and do not change code.

## CI

`init` writes one job named `floor`. Making it a required check before a merge is a setting of the
repository, which gofloor cannot make. A failed scheduled run is the notice: GitHub tells whoever
created the workflow or last changed its schedule line, and nobody else. GitHub switches a scheduled
workflow off in a public repository after 60 days without activity, and may delay or drop a
scheduled run. A check that needs longer than the workflow's `timeout-minutes` needs that line
raised: edit it.

## The network

The first run needs the network to build golangci-lint and govulncheck. The tools use Go's own
resolver, so on a machine whose name lookup needs what that resolver does not implement, the Go
vulnerability database may not be reached; that is a named gap.

The Go command and govulncheck write Go's telemetry counters under your configuration folder.
gofloor has no telemetry. What it asks for itself is one public file, the OSV archive for Go, which
names nothing about your repository. The proxy and the checksum database learn each module's path and
version, the vulnerability database learns which advisories apply, and the matching of the archive is
local.

gofloor sets `GOTOOLCHAIN`, `GOWORK`, `GOFLAGS`, `GOEXPERIMENT` and `GOFIPS140` for every Go command
and, for analysis, `GOOS`, `GOARCH`, `GOAMD64` and `CGO_ENABLED`; for the test run, `CGO_ENABLED` and
the CPU level. Every other variable passes through, and of your machine's settings it relies on those
for fetching. Each module is checked alone, without your `go.work`.

## Behind a proxy

Behind a proxy that intercepts TLS, the proxy's certificate authority must be among the host's root
certificates, or in the file or folders that `SSL_CERT_FILE` or `SSL_CERT_DIR` name. On macOS and
Windows, since Go 1.27, setting either replaces the system's verifier when your `go` line is 1.27 or
later.

`GOSUMDB=off` blocks every Go toolchain but the host's own unless `GOPROXY` is one `file://` folder,
apart from one exception for the proxy's own use. A module that then names another toolchain gets
exit code 2, and a root module that names a newer one makes `go tool` exit with 1 before gofloor
starts. The two forms that worked with no network: one `file://` folder with `GOSUMDB=off` or
`GONOSUMDB=golang.org/toolchain`, and one folder that also holds the checksum database's files.

## The day the OSV archive breaks

If the public archive breaks, or gofloor has no copy of the archive and a download fails,
`compromised` cannot give a verdict. With a written reason, two causes can pass as `unverified` on
every run: gofloor has no archive and a refresh did not give it one, or a record it cannot read, or
a value it does not know, concerns the module. Write in the root module's folder:

```json
{
  "compromised": {
    "allow_unverified": true,
    "reason": ""
  }
}
```

Write why between the quotes; an empty reason is refused. This changes no match: a dependency that a
readable record covers still fails, and an archive that cannot be opened or read is still exit code
2. While the setting is on, a malicious module named in a record gofloor cannot read, or any
malicious module while gofloor has no copy of the archive, goes unnoticed apart from a line in every
run's output. The run says when the setting is no longer needed.

## What is supported

"Supported" means the jobs pass on that system. Linux, macOS and Windows, each with the two most
recent Go releases, are supported; `docs/ledger.md` names the two. Anything else is expected to work
and not verified: processor architectures other than the one each runner offers, and Windows without
administrator rights.

## What is not in this version

Mutation testing, fuzzing, layers, a git hook, severity, an exception for one advisory or one
malware record, a whole local copy of the vulnerability database, a file of exempted old findings,
targets other than `linux/amd64`, a second output format, GitHub annotations, and checks of files
that are not Go. `fix` applies no lint rule's own fix.
````

- [ ] **Step 2: Write `LICENSE`**

Copy the file the dispatch names, byte for byte, and check it:

Run: `sha256sum LICENSE`
Expected: `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30  LICENSE`, and
`wc -c LICENSE` gives 11358.

- [ ] **Step 3: Read the README against G105's thirteen sentences**

Each is in it: `CI` (The output and the exit codes), the variables (The network), nested modules
(The network), the first run and the resolver (The network), telemetry (The network), `GOSUMDB=off`
(Behind a proxy), the proxy's certificate authority (Behind a proxy), the archive's day (The day the
OSV archive breaks), the required job, the frequency, the profile and the 60 days (CI), the two exit
codes (The output and the exit codes), what is supported (What is supported), what is revealed (The
network), and the timeout (CI).

- [ ] **Step 4: Run the gate and the own floor**

Expected: the three forms pass; `gofmt -l cmd internal` prints nothing; `go vet ./...` clean; the own
floor ends `Result: PASS` with `Suppressions in this repo: 2`.

- [ ] **Step 5: Commit**

Message file: `Write the README and the licence`, a blank line, then:

```
## Error surface

None added.
```

```
git add README.md LICENSE
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 18: The evidence pack's template and the pack of 0.1

**Files:**
- Create: `docs/evidence/template.md`
- Create: `docs/evidence/0.1.md`

**Interfaces:**
- Consumes: task 12's numbers, task 15's five tests and their runs, task 21's measured cost.
- Produces: two Markdown files; no Go name changes.

The rules (G109, G111; 9.6):

1. `template.md` holds one section for each of 9.6's five bullets and its six under `Performance`, in
   its order, and under each a line that says what fills it and from which test or run: the version
   changes (the maintainer's word); the proofs green on all six jobs, naming each job's Go
   toolchain, the two values task 16 read (task 21's runs); the findings before and after on
   rollproof and the canary and how many the tools fix (`TestEvidenceFindings`, and the run after
   `fix`), and, from 0.2, on the template's sample program, for which the pack of 0.1 reads `not
   measured yet: the template is 0.2`; suppressions for each rule in the adopters, rollproof's and
   the canary's, each from what `TestEvidenceFindings` prints on it, and gofloor's own check as a
   third line that is no adopter's; upkeep (the maintainer's time); for each check the wall and CPU
   time, the median of five runs with warm caches (`TestEvidenceTimes`, `TestEvidenceEachCheck`);
   for each lint rule its cost (`TestEvidenceEachRule`); a first run on a clean machine, with the
   build time of each tool, the download size and the disk use (`TestEvidenceFirstBuild`), and the
   time to a passing check against the five minutes of section 2, point 5 (a clean machine's run:
   task 21's or the maintainer's, G111); the peak memory of each check, where the system reports it
   (`TestEvidenceEachCheck`); the duration of the proofs on each system (task 21's runs); and every
   number beside the previous release's, with the change in percent, and a note for each slowdown
   above 20%.
2. `0.1.md` follows the template. The cells that task 12's numbers and task 15's run on the first
   adopter fill are filled from them; every other cell reads `not measured yet: <why>` until task 19
   and the first run, among them the canary's, the two rows' times against the real sources, the
   read samples and the time to a passing check on a clean machine. The first pack has no previous
   release to compare with, and says so once (14, point 16). It names the canary and publishes
   counts only (14, point 4).
3. `G111`'s three things wait: the proofs' duration on each system is task 21's, the first run on a
   clean machine is the maintainer's or a runner's on a word of its own, and upkeep and each tool's
   share are the maintainer's.

- [ ] **Step 1: Write `template.md`**

- [ ] **Step 2: Write `0.1.md` from it**

- [ ] **Step 3: Check that every 9.6 bullet has a section**

Read 9.6's five bullets and the six under `Performance` against the template's headings, one at a
time.

- [ ] **Step 4: Run the gate and the own floor**

Expected: the three forms pass; `gofmt -l cmd internal` prints nothing; `go vet ./...` clean; the own
floor ends `Result: PASS` with `Suppressions in this repo: 2`.

- [ ] **Step 5: Commit**

Message file: `Add the evidence pack's template, and the pack of 0.1 as far as a machine measures
it`, a blank line, then:

```
## Error surface

None added.
```

```
git add docs/evidence
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```
