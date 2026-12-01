# gofloor: gofloor adopts itself, design

Date: 2026-11-30.

Status: the design below was agreed in conversation on 2026-11-30 (section 2). The maintainer
answered three questions, saw the design in three parts and found it "overall" fine with one doubt,
on the daily scan, which the third answer settled. The main session, which held the conversation,
ran the trials of section 9 and wrote this text. One independent reader then checked it against the
code, the two earlier designs and the trials' records, and reported seventeen findings. The main
session checked each against its source, ran two more trials for two of them (trials 11 and 12),
and corrected the text for all seventeen on 2026-12-01. The same reader then checked the
corrections: it judged fourteen findings answered and three answered in part, and found seven
points more, three of them sentences that were wrong or said more than their source. Those are
corrected too, in the reader's words where it gave them. A last check of that commit found one
point of wording, which is corrected in the reader's words. Nothing is built: the checkout of
`main` at `6a3b73c` is unchanged, and nothing is pushed. On 2026-12-01 the maintainer ruled on the
ten points that were decided in the writing (section 2), which the main session put in a table
with a recommendation for each: each stands as written, and the first amends a ruling of
2026-11-27. One independent reader then checked the sentences that record those rulings against
the maintainer's answer.

This document names the first design, `docs/specs/2026-11-18-gofloor-design.md`, "the 0.1 design",
and `docs/specs/2026-11-29-crap-check-design.md` "the crap design". Other documents name this one
"the own adoption design".

## 1. Purpose

gofloor already passes its own `check` under `strict` on every pull request, and three of the files
`init` writes are in its repository, held equal to `init`'s texts by a test. It does not yet hold
what an adopter holds: it has no `tool` line, no instruction file for the agents that work in it,
and a workflow that was written by hand.

The maintainer chose two purposes:

1. **Instruct the agents.** An agent at work in gofloor's repository is told what an agent in any
   adopter's repository is told: run the floor before every commit, and how to read its result.
2. **Prove the adopter's path.** gofloor's own pull requests run what an adopter gets: a `tool`
   line, the command `go tool floor check`, and the workflow that `init` writes.

Two things are not purposes. The scheduled scan was not chosen for its own sake; it comes with the
workflow's text and stays (section 2, answers 2 and 3). A released gofloor does not judge the
tree: the tree's own code keeps judging the tree, so a new rule binds gofloor in the pull request
that adds it, as `crap` did.

**The word.** In the 0.1 design an adopter is "a repository that pins a gofloor version and runs
it". gofloor pins no version of itself, so in that sense it is no adopter after this change either,
and the sentence of `docs/evidence/template.md` that gofloor's own line "is no adopter's" stands.
"Adopts" means here: gofloor's repository holds every file `init` writes, as `init` writes it,
and runs the floor by the adopter's command.

The work is done when these four hold:

- `go tool floor init --profile strict`, run in a clone of gofloor, writes nothing and names six
  files as already there.
- Each of the six is byte for byte the text `init` writes, and one test holds that.
- `go tool floor check` passes in the checkout and in the job `floor` of a pull request.
- The 0.1 design says what the repository then holds (section 8).

## 2. Decisions

### The maintainer's answers

In order. What is in quotation marks is the maintainer's own words or the label of an option as it
was offered; the rest tells what was asked.

1. **The purposes.** Asked what adopting gofloor on itself should add, with four purposes to pick
   from, the maintainer picked "Instruct the agents" and "Prove the adopter's path", and left
   "Scheduled scan" and "A release judges the tree".
2. **The workflow is `init`'s, byte for byte.** Asked how literally the own `floor.yml` should
   become the workflow `init --profile strict` writes, the maintainer chose "Byte for byte" over
   "Init's text, named differences" and "Own file, adopter's command". Named with the choice: the
   daily scan comes with it, as do `ubuntu-latest`, a timeout of 30 minutes and no cancelling of an
   earlier run; the job `live` moves; the two warm-up steps go.
3. **The daily scan stays.** After the three parts the maintainer wrote: "This overall seems fine,
   but I am skeptical about the daily scan of main." The main session then reported what section
   5.2 holds, the report on the 60-day rule among it, and recommended a `floor.yml` without the two
   schedule lines. The maintainer chose "Keep the daily scan" over that, over "Split the scan in
   init first" and over "Weekly, init's standard text".
4. **The cold trial.** "Yes, you may run a cold trial with the network." It is trial 8.

### Drawn from the answers

- **The tree judges itself.** The maintainer left "A release judges the tree" (answer 1), and
  inside gofloor's own module the Go command refuses the README's pin line (trial 1). So the
  `tool` line carries no version. This is the main session's conclusion, not an answer.

### Decided in the writing, and ruled on by the maintainer

The main session put the ten points to the maintainer with a recommendation for each: for W1, to
amend the ruling for the one job; for W6, to make the check required; for W7, to allow the
dispatch when the pull request is up; for W10, to confirm or correct; for the others, the point as
written. On 2026-12-01 the maintainer answered each of W1 to W9 with "Take your recommendation",
adding to W6 "I'll do that soon", and W10 with "Confirm". So each point stands as written below.

- **W1. The job `floor` leaves the pinned runner.** On 2026-11-27 the maintainer confirmed "that
  the runners are pinned to `ubuntu-24.04`, `macos-15` and `windows-2022`" (the 0.1 design, section
  2). `init`'s workflow names `ubuntu-latest`, and the option of answer 2 said so, but the ruling
  was not put beside it. Byte for byte, the job `floor` runs on `ubuntu-latest`; the six `proofs`
  jobs and the job `live` stay on the pinned systems. The maintainer ruled that the ruling of
  2026-11-27 is amended for that one job. The other course, the runner as one named difference
  from `init`'s text, is turned down.
- **W2. The job `live` gets a file of its own,** `.github/workflows/live.yml`, with the job as it is
  and the triggers it has today (section 4.4). The other home, a second job in `proofs.yml`, would
  change a file that two tests read and that this design otherwise leaves alone. Shown in part 1.
- **W3. No test holds the `tool` line, and none runs `init` on the tree.** Without the line the
  job's `go tool floor check` fails by itself, with the Go command's own message. A test that ran
  `init` and expected six skipped files would say less than the byte-equal test, which says which
  file differs. The first half was shown in part 2.
- **W4. How the 0.1 design is amended** (section 8): its sections 9.4 and 10 are changed in place;
  its section 16 gains one source with the date it was read; and, as the crap design's section 9
  set the rule, a dated paragraph at the end of its section 2 and a dated sentence in its Status.
  The crap design is not edited: its sentence on gofloor's `AGENTS.md` stands as the record of its
  day.
- **W5. The 0.1 design's first limit in section 10 gains the report** that the 60-day rule may stop
  the whole workflow, as a report and not as a fact (section 8). The design should not say less
  than is known.
- **W6. Making `floor` a required check on `main` is recommended, and is the maintainer's own
  setting.** Read on 2026-11-30: gofloor's repository has no ruleset, and `main` is not a protected
  branch. With the check required, a workflow that GitHub has switched off blocks a merge; without
  it, a pull request merges with no `floor` run and nothing says so (section 5.2). It is not part
  of the build. The maintainer: "I'll do that soon."
- **W7. The scan's first run on a hosted runner is a manual dispatch on the pull request's
  branch,** for which the maintainer took the recommendation "Allow it when the pull request is
  up" (section 7). The main session asks for the word again at that time, and the push and the
  pull request themselves need the maintainer's word too. No hosted runner and no trial has run
  the scan step on gofloor's tree.
- **W8. The README and `docs/ledger.md` do not change.** Nothing an adopter does changes. The
  README's sentence on the 60-day rule says that GitHub "switches a scheduled workflow off", which
  is true whether or not the report is; and a report that nobody has verified is not for the page
  an adopter acts on. If the maintainer wants adopters told, that is one sentence of the README,
  and a change for every adopter that section 10 leaves out of this design.
- **W9. There is no release for this change.** The next tag carries the `tool` line and the two
  instruction files in the module's zip. The Go command reads the `tool` lines of the main module
  only, so the line is not expected to reach an adopter's build; that is how Go is documented, and
  no trial here showed it beyond the pin test, which passed with the line in place (trial 5) and
  checks that an adopter gains its two lines and that `go tool floor` runs there.
- **W10. What the instruction file means for a build of gofloor** (section 5.1): a plan may add
  gates of its own and may not take the whole check away, and a plan that replaces a test says so
  in its own text. These were the main session's reading of the file, and the maintainer
  confirmed them.

## 3. What is there today

Read from `main` at `6a3b73c` on 2026-11-30.

| File `init` writes | In gofloor's repository today |
|---|---|
| `AGENTS.md` | Not there |
| `CLAUDE.md` | Not there |
| `.gitattributes` | `init`'s bytes, held by `TestTheOwnFilesAreWhatInitWrites` |
| `floor.json` (with `--profile strict`) | `init`'s bytes, held by the same test |
| `.github/dependabot.yml` | `init`'s bytes, held by the same test |
| `.github/workflows/floor.yml` | Written by hand; differs from `init`'s as below |

`go.mod` holds three lines: the module's path, `go 1.26.0` and `toolchain go1.27.4`. It has no
`tool` line and no `require` line.

The own `floor.yml` differs from the text of `init --profile strict` in these ways (trial 4):

- It has no schedule, so no workflow of gofloor runs the scan.
- It runs on a push to `main` only; `init`'s runs on every push and holds the job back, with an
  `if`, on a push to anything but the default branch.
- Its job `floor` runs on `ubuntu-24.04` with a timeout of 20 minutes and a concurrency group that
  cancels an earlier run; `init`'s runs on `ubuntu-latest` with 30 minutes and no group.
- It has two warm-up steps before the check. "Fetch the pinned tools' modules" runs both tools
  once with `go run`, and "Put both toolchains in the module cache" names both Go releases.
- Its last step is `go run ./cmd/floor check`; `init`'s is `go tool floor check` on a pull request
  and a push, and `go tool floor check vulnerabilities compromised` on the schedule and on a manual
  dispatch.
- It holds a second job, `live`.

The warm-up steps exist for the suite. gofloor's tests build the two pinned tools with no network,
from the download folder of the machine's module cache (`internal/floortest`, `ToolProxy`), and a
test fails, and does not skip, where a module is missing (`Tools`). Two tests that need a second
Go release skip where the machine's module cache holds none (`otherToolchain`, in
`internal/floortest/floortest_test.go`).

## 4. The repository after the change

### 4.1 `go.mod`

`go get -tool github.com/nzneit/gofloor/cmd/floor`, with no version, writes it (trial 2):

```
module github.com/nzneit/gofloor

go 1.26.0

toolchain go1.27.4

tool github.com/nzneit/gofloor/cmd/floor
```

`go tool floor` then builds `cmd/floor` from the tree, as `go run ./cmd/floor` does today. The
file stays tidy: `go mod tidy -diff` prints nothing, and `go tool floor fix` changes nothing
(trial 11).

### 4.2 The instruction files

`AGENTS.md` and `CLAUDE.md`, at the root, with the bytes `init` writes: the text of the 0.1 design's
section 10, and the one line `@AGENTS.md`. `go tool floor init` writes both and skips the rest
(trial 3).

### 4.3 `.github/workflows/floor.yml`

The text of `init --profile strict` for a module at the root of its repository, which is
`scaffold.Workflow(true, "")`:

```yaml
name: floor
on:
  pull_request:
  push:
  schedule:
    - cron: '23 6 * * *'
  workflow_dispatch:
permissions:
  contents: read
jobs:
  floor:
    if: ${{ github.event_name != 'push' || github.ref == format('refs/heads/{0}', github.event.repository.default_branch) }}
    runs-on: ubuntu-latest
    timeout-minutes: 30
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version-file: go.mod
      - run: go tool floor check
        if: ${{ github.event_name == 'pull_request' || github.event_name == 'push' }}
      - run: go tool floor check vulnerabilities compromised
        if: ${{ github.event_name == 'schedule' || github.event_name == 'workflow_dispatch' }}
```

The text above is a copy for the reader. The binding text is the one `internal/scaffold` returns,
and where `init`'s text changes in a later version, gofloor's file changes in the same commit,
because the test of section 6 fails until it does.

### 4.4 `.github/workflows/live.yml`

New. It holds the job `live` as `floor.yml` holds it today, step for step, under the triggers and
the permission that file has today:

```yaml
name: live
on:
  pull_request:
  push:
    branches:
      - main
  workflow_dispatch:
permissions:
  contents: read
jobs:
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
      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version-file: go.mod
      - run: |
          set +e
          go test -tags live -json -count=1 -run '^TestLive' ./cmd/floor > "$RUNNER_TEMP/live.jsonl"
          code=$?
          if [ "$code" -ne 0 ]; then
            grep '"Action":"output"' "$RUNNER_TEMP/live.jsonl" || true
            exit "$code"
          fi
          missing=0
          for name in TestLiveTheTyposquatIsReported TestLiveTheDateOfOneToolchain; do
            if ! grep -q '"Action":"pass","Package":"[^"]*","Test":"'"$name"'"' "$RUNNER_TEMP/live.jsonl"; then
              echo "the live test $name did not run and pass"
              missing=1
            fi
          done
          exit "$missing"
```

The job's name stays `live`. A pull request then lists it under the workflow `live` and no longer
under the workflow `floor`. Nothing names either: the repository has no ruleset (W6).

### 4.5 What does not change

`.github/workflows/proofs.yml`, the three files under `.github/skips/`, `floor.json`,
`.gitattributes`, `.github/dependabot.yml`, the README, `docs/ledger.md`, and every Go file but
one test file (section 6). No check, no rule, no setting and no output of the tool changes.

## 5. What changes for those who work here

### 5.1 The agents

An agent at work in the repository reads `AGENTS.md`; Claude Code reads it through `CLAUDE.md`.

- **The whole check before every commit.** On this machine, with warm caches, six checks took
  135 s (trial 6); `vulnerabilities`, the seventh, took 6.4 s in the cold trial (trial 8). At
  about 140 s a run, a build of 50 commits spends about two hours in the check.
- **The check reaches the network.** `vulnerabilities` asks the Go vulnerability database at each
  run, and `compromised` refreshes the OSV archive at most once a day after a successful refresh
  (the 0.1 design, section 6.4). The crap build's gate ran the own floor without `vulnerabilities`
  and with proxy addresses on which nothing listens, so it reached neither source. From this
  change on, an agent that follows the file reaches the database at each commit.
- **`fix` first.** The file's first item is "Run `go tool floor fix` first." The crap plan told its
  builders not to run `fix`, because its `go mod tidy` put a blank line into gofloor's `go.mod`.
  The `go.mod` of section 4.1 has that layout already, and `fix` changes nothing (trial 11).
- **A plan may still add gates of its own,** as the builds so far did. It may not take the whole
  check away (W10).
- **"Do not edit `floor.json` or delete a test"** is the file's rule against weakening the floor to
  get to green. A plan that replaces a test says so in its own text (W10).

### 5.2 The daily scan

Each day GitHub starts the job `floor` on `main` at 06:23 UTC or later, and the job runs
`go tool floor check vulnerabilities compromised`. GitHub may delay a scheduled run and may drop
it (the 0.1 design, section 10).

- **What it can find here.** gofloor has no dependency, so `compromised` has nothing to match, and
  `vulnerabilities` has the standard library alone: an advisory against the Go command is not
  reported when source is scanned (the 0.1 design, section 6.2). So the one finding the scan can
  have is a vulnerability of the standard library that counts under `strict` and has a published
  fix, which is a newer Go release. `strict` has no grace period.
- **What it adds.** The next pull request's full check has the same finding. The scan tells of it
  within a day and without a pull request.
- **What a finding costs.** From the day of such a release, `main` shows one failed run each day
  until the `toolchain` line is raised. GitHub's notice goes to whoever created the workflow or
  last changed its schedule line (the 0.1 design, section 10).
- **What an outage costs.** In CI a named gap gives exit code 2. A scheduled run also fails, with
  that code, on a day when the vulnerability database cannot be reached, or when the job has no
  copy of the OSV archive and cannot download one. A hosted job very likely starts with no copy:
  `setup-go` restores the module cache and the build cache, and gofloor's cache folder is neither.
  That is an inference from what `setup-go` caches, not something a run or the log showed.
- **The 60-day rule.** GitHub switches off scheduled workflows in a public repository after 60 days
  without activity. The 0.1 design says that the quietest repositories lose the scheduled scan. A
  report in GitHub's community forum says more (section 12): that this "disables that action for
  all types of invocation, including (problematically) on:push and on:pull_request". GitHub's own
  page speaks of "scheduled workflows" and does not say. It is not verified, and a trial needs a
  repository that has been quiet for 60 days. In the workflow `init` writes, the gate and the
  schedule are one file.
- **The risk that is accepted** (answer 3). If the report is true, then after 60 quiet days a
  pull request to gofloor runs no job `floor` until someone enables the workflow again, on the
  Actions page or with `gh workflow enable floor.yml`. The repository requires no check today, so
  nothing would stop the merge (W6). Until this change the own `floor.yml` had no schedule and
  could not be switched off this way.
- **What gofloor learns from it.** gofloor's repository becomes the first place where the report
  can be seen true or false: after a quiet 60 days, the state of the workflow `floor` and what the
  next pull request runs are the answer, for every adopter.

### 5.3 The job `floor`

- **One warm-up step's work moves into the check; the other's is not done.** `lint` and
  `vulnerabilities` run before `test` and install the two tools with the Go command, which leaves
  the tools' modules in the module cache, where the suite's own builds find them. The whole check
  passed that way with every cache empty (trial 8). Nothing puts the second Go release into the
  module cache any more (next item).
- **Two tests skip where the job starts with no second toolchain,** as in trial 8:
  `TestTheToolchainLinkRuns` and `TestToolchainOnPath` of `internal/floortest` (trial 10). They
  test the harness's own link to a toolchain. Whether the cache that `setup-go` restores holds a
  second toolchain on some runs is not tried. The job `floor` does not audit skips. The six
  `proofs` jobs keep their two warm-up steps, run those two tests and audit their skips as before,
  so no proof is lost.
- **`crap` judges with less coverage in the job than on a machine that holds two toolchains.**
  It passed that way: 405 functions judged, none refused (trial 8). A later change to the code
  those two tests run can pass locally and fail in the job; the crap design says that the verdict
  that gates is CI's (its section 4.6).
- **A failed fetch of the tools reads as failed tests.** With no way to fetch, `lint` and
  `vulnerabilities` are `error`, the suite's own builds of the tools fail, and `test` is `FAIL`
  with 165 tests failed; a failed check outranks one that could not run, so the run ends with exit
  code 1 (trial 12), which the README's table reads as "The code does not meet the floor". The
  instruction file names exit code 2, not 1, as a run whose output an agent reports and does not
  fix. The failures print the hint that names the two fetch commands, 164 times in that run,
  and the `Result:` line names `lint` and `vulnerabilities` as checks that could not run. Today
  the warm-up step fails first and the check does not start.
- **A manual dispatch runs the scan only.** Today it runs the whole check.
- **Every push that is not to `main` starts a run whose one job is skipped:** a push to any other
  branch, and a push of a tag. The `if` holds the job back, and GitHub shows it as skipped. On a
  branch with a pull request, that run stands beside the pull request's own. Read from the text;
  not tried on a hosted runner.
- **`ubuntu-latest` moves when GitHub moves it** (W1), and `proofs` stays on `ubuntu-24.04`. What
  "supported" means still rests on `proofs` alone (the 0.1 design, section 9.4).
- **An earlier run of the same pull request is no longer cancelled.** On a public repository the
  runners are free; the cost is a longer queue of checks on a branch that is pushed often.

## 6. What holds it

`TestTheOwnFilesAreWhatInitWrites` (`cmd/floor/own_files_test.go`) gains three entries:

| File | Held equal to |
|---|---|
| `AGENTS.md` | `scaffold.AgentsMD` |
| `CLAUDE.md` | `scaffold.ClaudeMD` |
| `.github/workflows/floor.yml` | `scaffold.Workflow(true, "")` |

With the three it has, it then holds all six files, and its comment says so. That a second `init`
writes nothing follows from the six being there; no test runs `init` on the tree (W3).

The two tests of `cmd/floor/own_workflows_test.go` do not change. The first reads every workflow
file in the folder, `live.yml` now among them, and still holds each action that `init` pins to the
commit gofloor's own workflows pin it at. The second reads `proofs.yml` alone.

Two limits:

- **No line of gofloor's own can enter `AGENTS.md`.** The test refuses one. What an agent must know
  about gofloor beyond the floor, such as how a commit is written, has no place in that file.
- **No test holds the `tool` line** (W3), and none holds `live.yml`: a `live.yml` that is deleted
  takes the check `live` away, and nothing fails. That is so today for the job in `floor.yml`.

## 7. The build and its proof

One branch and one pull request. The plan orders the commits; the tree is green at each.

- **The pull request's own runs are the proof on hosted runners:** the job `floor` under `init`'s
  text, which is the first run of `go tool floor check` on gofloor's tree on a hosted runner, and
  the job `live` from its new file. In the six `proofs` jobs every Go command reads a `go.mod`
  that holds the `tool` line, on macOS, on Windows and under go1.26.11; no job runs
  `go tool floor` there.
- **The scan** has its first run on a hosted runner when the workflow is started by hand on the
  pull request's branch, for which the maintainer took the recommendation "Allow it when the pull
  request is up" (W7); a manual run executes the step the schedule executes. The first scheduled
  run follows the merge.
- **Every push and everything that runs on Actions needs the maintainer's word,** and the
  maintainer merges.
- **No release** (W9). The roadmap keeps its numbers: 0.3 the template for new projects, 0.4 the
  first real upgrade.

## 8. What this changes in other documents

The 0.1 design, at the build (W4):

- **Section 9.4, in place.** These sentences:

  > gofloor's own workflows are `floor.yml` and `proofs.yml`, and its Dependabot configuration is
  > `.github/dependabot.yml`. Both workflows run on a pull request, on a push to the default branch
  > and on a manual dispatch, with permission to read the repository only, and each has a
  > concurrency group that cancels an earlier run of the same pull request. `floor.yml` holds the
  > job `floor`, which runs gofloor's own `check` under `strict` on Linux only, and the job `live`,
  > which runs the two tests against the live sources (section 9.3); their timeouts are 20 minutes
  > and 10.

  become:

  > gofloor's own workflows are `floor.yml`, `live.yml` and `proofs.yml`, and its Dependabot
  > configuration is `.github/dependabot.yml`. `floor.yml` is the workflow that
  > `init --profile strict` writes (section 10), byte for byte, and a test holds the two equal: its
  > job `floor` runs gofloor's own `check` under `strict` on Linux only, through the `tool` line of
  > gofloor's own `go.mod`, and its schedule runs the scan each day (the own adoption design).
  > `live.yml` and `proofs.yml` run on a pull request, on a push to the default branch and on a
  > manual dispatch, with permission to read the repository only, and each has a concurrency group
  > that cancels an earlier run of the same pull request. `live.yml` holds the job `live`, which
  > runs the two tests against the live sources (section 9.3), with a timeout of 10 minutes.

  The sentences on `proofs.yml` that follow stand as they are.
- **Section 10, in place.** The sentence "gofloor's own repository holds no `AGENTS.md`, so nothing
  of its own changes with the item (the crap design, section 9)." becomes: "gofloor's own
  repository holds the file as `init` writes it, and a test holds the two equal, so its copy
  changes in the commit that changes the text (the own adoption design, section 6)."
- **Section 10, the first of the two limits, in place** (W5). After "Nothing in the tool can fix
  that; the README says so." it gains: "A report in GitHub's community forum says the rule stops
  the whole workflow, its pull-request job included; it is not verified (section 16)."
- **Section 16** gains the source, as section 12 of this document gives it, with the date it was
  read: its other pages are under "Pages read on 2026-11-18".
- **Section 2, the end.** A dated paragraph: that gofloor adopted itself as the own adoption design
  says; and that this amends the ruling of 2026-11-27 that the runners are pinned (W1): the job
  `floor` runs on `ubuntu-latest`, as the workflow `init` writes, and the proofs and the job
  `live` stay on the pinned systems.
- **The Status paragraph** gains one sentence, with the date of the merge: that gofloor adopted
  itself, and that the own adoption design says how.

The crap design is not edited (W4). The README and `docs/ledger.md` do not change (W8).
`docs/evidence/template.md` does not change: gofloor's own line stays no adopter's (section 1).

## 9. Trials

By the main session, on linux/amd64: trials 1 to 10 on 2026-11-30, trials 11 and 12 on 2026-12-01.
Each ran in a scratch folder, on a clone of `main` at `6a3b73c` unless it names another folder, and
with `GOPROXY=off` unless it says otherwise. "The target state" is such a clone with the `tool`
line, the two instruction files, `init`'s `floor.yml` and the `live.yml` of section 4.4.

1. **The README's pin line is refused in gofloor's own module.**
   `go get -tool github.com/nzneit/gofloor/cmd/floor@v0.2.0` exited 1: "package
   github.com/nzneit/gofloor/cmd/floor is in the main module, so can't request version v0.2.0".
2. **The pin with no version works.** `go get -tool github.com/nzneit/gofloor/cmd/floor` exited 0
   and wrote the `go.mod` of section 4.1. `go mod tidy -diff` then printed nothing and exited 0.
3. **`init` on the own tree writes two files.** In that clone, `go tool floor init` wrote
   `AGENTS.md` and `CLAUDE.md` and skipped `.gitattributes`, `.github/workflows/floor.yml` and
   `.github/dependabot.yml`. In a second clone, with no `tool` line,
   `go run ./cmd/floor init --profile strict` did the same and skipped `floor.json` too.
4. **The two workflows compared.** In an empty module of its own, `init --profile strict` gave
   the text of section 4.3; `diff` against the own `floor.yml` gave the differences of section 3.
5. **The suite passes in the target state with no test changed.** `go test -count=1 ./...` passed
   in 62 s under go1.27.4.
6. **Six checks pass through the `tool` line.** `go tool floor check tidy build lint test crap`
   ended `Result: PASS` in 135 s. `compromised` ran too, unasked, since `test` needs it, and read
   the archive the machine held from 20:34; the run had proxy addresses on which nothing listens,
   so it reached no network.
7. **A second `init` writes nothing.** In the target state, `go tool floor init --profile strict`
   skipped all six files.
8. **The whole check passes cold, without the warm-up steps.** With the network, as the maintainer
   allowed. The run was shaped as the hosted job is (the reading below): go1.27.4 as the local Go,
   `GOTOOLCHAIN=local` and `CI=true` in the environment, and a module cache, a build cache, a cache
   folder and a configuration folder that were empty. `go tool floor check` ended `Result: PASS`
   with exit code 0 in 163 s, all seven checks `ok`: `lint` 20.6 s, `vulnerabilities` 6.4 s, `test`
   69.0 s with 3 tests skipped, `crap` 59.2 s with 405 functions judged. The module cache then held
   no toolchain.
9. **The suite passes in the target state in the two forms that name go1.26.0,** each with
   `-count=1 -timeout 15m`. `env GOTOOLCHAIN=go1.26.0 go test ./...`, which runs the suite under
   go1.26.0, and `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./...`, which runs the suite under
   go1.27.4 and its fixtures under go1.26.0, each exited 0 with all thirteen packages `ok`; the
   longest, `cmd/floor`, took 66 s and 82 s. The second shared the machine with trial 10.
10. **The tests that skip without a second toolchain, by name.** With trial 8's caches and
    `GOPROXY=off`, `go test -json -count=1 ./...` exited 0 and three tests skipped:
    `TestTheHostGapIsNamed`, which `.github/skips/Linux.txt` holds, and `TestTheToolchainLinkRuns`
    and `TestToolchainOnPath`, each with the message that the module cache "holds no toolchain of
    Go 1.26 or 1.27 other than the Go running the tests".
11. **`fix` changes nothing in the target state.** `go tool floor fix` exited 0 with "nothing to
    change" for `tidy` and "nothing to format" for `lint`, and no file of the clone differed
    afterwards.
12. **With no way to fetch, the run ends with exit code 1.** Trial 8's shape with empty caches
    again, `GOPROXY=off` and proxy addresses on which nothing listens. `go tool floor check` exited
    1 in 29 s: `compromised` a gap, `lint` and `vulnerabilities` `error` ("could not be had"),
    `test` `FAIL` with 165 tests failed and 3 skipped, `crap` not run. The failed tests print "the
    pinned tools could not be built for go1.27.4 with no network" and the two fetch commands.

Read on 2026-11-30:

- **The hosted job today,** from the log of run 46537237471, the job `floor` on `main` at
  `6a3b73c`. `setup-go` took Go 1.27.4 from the runner's own tool folder, set `GOTOOLCHAIN` to
  `local` and restored a cache of about 28 MB. "Fetch the pinned tools' modules" took 42 s. "Put
  both toolchains in the module cache" took 3 s and downloaded go1.26.11 alone. The check took
  6 min 12 s, and the run 7 min 15 s.
- **The repository's settings:** no ruleset, and `main` is not a protected branch.
- **The source:** the tools are installed with `go install <package>@<version>` and no module
  cache of gofloor's own (`internal/tools/pinned.go`), which is why trial 8 could pass.

Read on 2026-12-01:

- **The source:** a failed check outranks one that could not run (`internal/report/report.go`,
  `exitCode`).

Not tried:

- A hosted runner with the new `floor.yml`, and `ubuntu-latest`.
- The scan step, `go tool floor check vulnerabilities compromised`, anywhere on gofloor's tree; the
  schedule event; a manual dispatch on a branch.
- `go tool floor` on macOS and Windows, and under go1.26.11. The proofs run `gofmt`, `go vet` and
  `go test` there, and not the tool.
- What `setup-go` restores once `go.mod` has changed, and which job saves the cache first. A job
  that starts with the tools' modules or a second toolchain restored does less, or skips less,
  than trial 8 did.
- Whether the report on the 60-day rule is true.
- That a `tool` line of gofloor's `go.mod` changes nothing in an adopter's build, beyond what the
  pin test checks (W9).
- A release of gofloor judging the tree, which this design does not want.

## 10. Not in this design

- A released gofloor that judges the tree, and the second module file it would need.
- A change to what `init` writes, the scan in a workflow file of its own among it, and a sentence
  of the README on the report. The report of section 5.2 concerns every adopter in a public
  repository; what gofloor does about it for them is a separate decision of the maintainer's.
- rollproof's adoption, the evidence pack of 0.2 and the template of 0.3.
- Lines of gofloor's own in `AGENTS.md`, and a git hook.
- A required check on `main`, which is a setting of the repository (W6).

## 11. Approaches turned down

By the maintainer (the reasons are the main session's):

- **`init`'s text with named differences,** each held by a test (answer 2). Each difference is a
  line of the adopter's workflow that gofloor's own runs do not exercise. The runner as one such
  difference was turned down too (W1).
- **The own file with the adopter's command** (answer 2). It proves the `tool` line and leaves the
  workflow's text proven by its pinned actions alone.
- **`init`'s text without the two schedule lines** (answer 3). The main session recommended it
  after the report. It would have kept the gate out of reach of the 60-day rule and left the
  schedule unproven.
- **The scan split off in what `init` writes** (answer 3). It would fix the shared file for every
  adopter, and is a change of the product (section 10).
- **A weekly scan,** `init`'s text for `standard` beside a `floor.json` of `strict` (answer 3). It
  is a seventh of the failed runs, it does not remove the 60-day risk, and the README says a strict
  workflow scans daily.

In the writing, and so ruled by the maintainer:

- **The job `live` as a second job of `proofs.yml`** (W2).
- **A test that runs `init` on the tree** and expects six skipped files (W3).

## 12. Sources

- GitHub community discussion 66834, "Bug: automatically disabled GitHub Action should not affect
  on:push or on:pull_request", `https://github.com/orgs/community/discussions/66834`, read through
  a web search on 2026-11-30, not on the page itself: the automatic disabling "disables that
  action for all types of invocation, including (problematically) on:push and on:pull_request". A
  user's report; the search also gave a later reply in the thread, on continuous integration that
  did not run from `on:pull_request`.
- GitHub, "Disabling and enabling a workflow",
  `https://docs.github.com/en/actions/how-tos/manage-workflow-runs/disable-and-enable-workflows`,
  as the 0.1 design's section 16 quotes it: "In a public repository, scheduled workflows are
  automatically disabled when no repository activity has occurred in 60 days."
- The log of run 46537237471 of `nzneit/gofloor`, read with `gh run view` on 2026-11-30.
