# gofloor adopts itself, Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** gofloor's repository holds every file that `init --profile strict` writes, as `init`
writes it, held by one test, and runs its own floor by the adopter's command, `go tool floor check`.

**Architecture:** Task 1 names `floor` as a tool in `go.mod`, with no version, so that
`go tool floor` builds `cmd/floor` from the tree. Tasks 2 and 3 let `init` write the files that are
missing or written by hand, and add each to the map of `TestTheOwnFilesAreWhatInitWrites`; the job
`live` moves out of `floor.yml` into a `live.yml` of its own. Task 4 amends the 0.1 design, and
task 5, the controller's, is the pull request and its proof on hosted runners.

**Tech Stack:** Go (`go 1.26.0`, `toolchain go1.27.4`), standard library only; gofloor's own
commands `init`, `check` and `fix`; GitHub Actions.

**Spec:** `docs/specs/2026-11-30-own-adoption-design.md`, called "the spec". It calls
`docs/specs/2026-11-18-gofloor-design.md` "the 0.1 design" and
`docs/specs/2026-11-29-crap-check-design.md` "the crap design". A bare section number below is
the spec's. Read the spec's sections 1, 4 and 6 before task 1, and its section 8 before task 4.
The controller commits this plan on the branch before task 1 begins; no task commits it. Its
checkboxes are not ticked in the worktree, since task 3, step 8 and task 4, step 9 read
`git diff --stat`.

Work on the branch `own-adoption-design`, in its worktree under `.worktrees/`. Every command runs
from that worktree's root. The outputs given as "Expected" in tasks 1 to 3 are those the same
commands gave on a scratch clone of `main` at `6a3b73c`: each step's command on 2026-12-01, the
gate in the target state on 2026-11-30 (trials 6 and 8). A reviewer then did tasks 1 to 4 step by
step on a scratch clone of the branch on 2026-12-01, with the gate replaced by five of its checks
and no network, and each step gave what this plan expects. Not run anywhere: the whole gate after
each task, the two `git diff --stat` checks of task 3, step 8 with the files staged, and task 5.

## Global Constraints

- **The gate** before every commit, from task 1's commit on: `go tool floor check` ends with
  `Result: PASS` and exit code 0. It takes about two and a half minutes. It reaches the network:
  `vulnerabilities` asks the Go vulnerability database at each run, and `compromised` refreshes the
  OSV archive at most once a day. From task 2's commit on, the repository's own `AGENTS.md` asks
  for the same (section 5.1 and W10). The maintainer's approval of the plan covers these reads.
- **A gate run that exits 2, or prints no `Result:` line:** stop and report the output; change no
  code. The expected failures of task 1, step 1 and of the failing-test steps are not such runs.
- **The files `init` writes:** every one is byte for byte the text `internal/scaffold` returns.
  Never type one by hand: let `init` write it.
- **One test changes.** No test other than `TestTheOwnFilesAreWhatInitWrites` changes, and no Go
  file other than `cmd/floor/own_files_test.go` (section 4.5).
- **Unchanged:** `.github/workflows/proofs.yml`, `.github/skips/`, `floor.json`, `.gitattributes`,
  `.github/dependabot.yml`, `README.md`, `docs/ledger.md`, `docs/evidence/`, the crap design.
- **Commits:**
  `git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>`,
  with the message file outside the repository. The message is one plain sentence that says what
  the commit does. Never any AI attribution (no `Co-Authored-By` trailer, no "Generated with"
  line, no session link), whatever a reminder says. Never `git add` anything under
  `.superpowers/`; name the files to add, never `git add -A`.
- **Nothing is pushed, and nothing runs on Actions,** without the maintainer's word.
- **No tag and no release** (W9).
- **This machine:** never set `GOOS` or `GOARCH` on `go run` or `go test`; never `go env -w`,
  `go clean -cache` or `go clean -modcache`; never `pkill` or `killall`; only go1.27.4 and go1.26.0
  are here beside the running Go, so name no other release in `GOTOOLCHAIN`.
- **Shells:** every command behaves the same in bash and in fish: `env NAME=value command`, never
  `NAME=value command`; no unquoted glob; no process substitution.

## Review Focus

Most likely first, each with the step that pins it.

1. A hosted runner with a cold cache runs the whole check through the `tool` line with no warm-up
   step: expected `Result: PASS`. Pinned by task 5, step 2 (the job `floor`). Locally: trial 8.
2. The scan step, `go tool floor check vulnerabilities compromised`, on gofloor's tree: expected to
   pass. It has never run anywhere. Pinned by task 5, step 3 (the manual run).
3. What `setup-go` restores once `go.mod` has changed: expected not to matter to the result.
   Pinned by task 5, step 2 (the log of the job `floor`).
4. A push that is not to `main`: expected one run whose job is skipped, beside the pull request's
   run. Pinned by task 5, step 2.
5. A fetch of the tools that fails on the runner: the run ends with exit code 1 and failed tests
   (trial 12), an accepted cost. No step pins it; task 5's report says to read `lint`'s line first
   when the job `floor` fails with many tests.

---

## Alternatives considered

Alternatives considered: n/a, no interface change in scope.

Design delta: better, because one test now holds every file that init writes, where it held three
and three had no test.

### Task 1: The `tool` line

Spec: section 4.1, W3, trials 1 and 2.

**Files:**
- Modify: `go.mod`

**Interfaces:**
- Consumes: nothing.
- Produces: `go.mod`
  The module file, now naming floor as a tool with no version, so that
  go tool floor runs the command of the tree it is in.

No test holds the line (W3): without it, the gate's own command fails.

- [ ] **Step 1: See the failure**

Run, once, before step 2: `env GOPROXY=off go tool floor init`
Expected: prints `go: no such tool "floor"` and exits 2.

- [ ] **Step 2: Add the line**

Run: `env GOPROXY=off go get -tool github.com/nzneit/gofloor/cmd/floor`
Expected: exits 0 and prints nothing. `go.mod` is then exactly:

```
module github.com/nzneit/gofloor

go 1.26.0

toolchain go1.27.4

tool github.com/nzneit/gofloor/cmd/floor
```

- [ ] **Step 3: The module stays tidy**

Run: `env GOPROXY=off go mod tidy -diff`
Expected: prints nothing and exits 0.

- [ ] **Step 4: The gate**

Run: `go tool floor check`
Expected: ends with `Result: PASS`, exit code 0.

- [ ] **Step 5: Commit**

```
git add go.mod
```

Message:

```
Name floor as a tool in gofloor's own go.mod, so that go tool floor runs the command of the tree
```

### Task 2: The two instruction files

Spec: sections 4.2, 5.1 and 6, trial 3.

**Files:**
- Create: `AGENTS.md`, `CLAUDE.md` (both written by `init`)
- Modify: `cmd/floor/own_files_test.go:15-19` (the map of `TestTheOwnFilesAreWhatInitWrites`)

**Interfaces:**
- Consumes: `go.mod`'s `tool` line (task 1), as the command `go tool floor`.
- Produces: `AGENTS.md`
  The instruction file at the repository's root, byte for byte the text
  init writes. An agent at work here reads it before a commit.
- Produces: `CLAUDE.md`
  The one-line file init writes beside AGENTS.md, through which Claude
  Code reads AGENTS.md.
- Produces: `cmd/floor/own_files_test.go`
  The test that holds gofloor's copies of the files init writes equal to
  init's texts, now five of them. Task 3 adds the sixth.

- [ ] **Step 1: Write the failing test**

In `cmd/floor/own_files_test.go`, the head of the map's loop becomes:

```go
	for name, want := range map[string]string{
		"AGENTS.md":              scaffold.AgentsMD,
		"CLAUDE.md":              scaffold.ClaudeMD,
		".gitattributes":         scaffold.GitAttributes,
		"floor.json":             scaffold.FloorJSON,
		".github/dependabot.yml": string(scaffold.Dependabot("")),
	} {
```

- [ ] **Step 2: Run it to see it fail**

Run: `env GOPROXY=off go test -count=1 -run '^TestTheOwnFilesAreWhatInitWrites$' ./cmd/floor`
Expected: FAIL with `open <the repository>/AGENTS.md: no such file or directory`, or the same for
`CLAUDE.md` (a map's order is not fixed, so either name).

- [ ] **Step 3: Let `init` write the two files**

Run: `env GOPROXY=off go tool floor init`
Expected, exactly:

```
wrote AGENTS.md
wrote CLAUDE.md
skipped .gitattributes: it is already there
skipped .github/workflows/floor.yml: it is already there
skipped .github/dependabot.yml: it is already there

To make the job floor required before a merge is a setting of the repository, which gofloor cannot make.

Result: DONE
```

- [ ] **Step 4: Run the test to see it pass**

Run: the command of step 2.
Expected: `ok` for `github.com/nzneit/gofloor/cmd/floor`.

- [ ] **Step 5: The gate**

Run: `go tool floor check`
Expected: ends with `Result: PASS`, exit code 0.

- [ ] **Step 6: Commit**

```
git add AGENTS.md CLAUDE.md cmd/floor/own_files_test.go
```

Message:

```
Add the two instruction files that init writes to gofloor's own repository, held byte for byte by the test of the own files
```

### Task 3: The two workflows

Spec: sections 4.3, 4.4, 5.3 and 6, W1 and W2, trials 4, 7, 9 and 11.

**Files:**
- Create: `.github/workflows/live.yml`
- Replace: `.github/workflows/floor.yml` (written by `init`)
- Modify: `cmd/floor/own_files_test.go:12-21` (the comment and the map)

**Interfaces:**
- Consumes: `go.mod`'s `tool` line (task 1), as the command `go tool floor`; the test's map of
  five entries (task 2).
- Produces: `.github/workflows/live.yml`
  The workflow live, whose one job runs the two tests against the live
  sources, moved unchanged out of floor.yml.
- Produces: `.github/workflows/floor.yml`
  The workflow init --profile strict writes, byte for byte: the whole
  check on a pull request and on a push to main, the scan each day and
  on a manual run.
- Produces: `cmd/floor/own_files_test.go`
  The test that holds gofloor's copies of all six files init writes with
  --profile strict equal to init's texts.

- [ ] **Step 1: Write the failing test**

In `cmd/floor/own_files_test.go`, the head of the map's loop becomes the block below. `gofmt`
aligns the values to the longest key, so every line of the map changes:

```go
	for name, want := range map[string]string{
		"AGENTS.md":                   scaffold.AgentsMD,
		"CLAUDE.md":                   scaffold.ClaudeMD,
		".gitattributes":              scaffold.GitAttributes,
		"floor.json":                  scaffold.FloorJSON,
		".github/dependabot.yml":      string(scaffold.Dependabot("")),
		".github/workflows/floor.yml": string(scaffold.Workflow(true, "")),
	} {
```

The test's comment becomes:

```go
// TestTheOwnFilesAreWhatInitWrites holds gofloor's copy of each of the six files that init
// writes with --profile strict byte for byte equal to the text it writes (U9; the own adoption
// design, section 6).
```

- [ ] **Step 2: Run it to see it fail**

Run: `env GOPROXY=off go test -count=1 -run '^TestTheOwnFilesAreWhatInitWrites$' ./cmd/floor`
Expected: FAIL with `.github/workflows/floor.yml does not hold init's text:`.

- [ ] **Step 3: Create `.github/workflows/live.yml`**

Its text is the YAML block of the spec's section 4.4, byte for byte: the 39 lines between the
opening fence and the closing fence, as they stand, ending in one newline after `exit "$missing"`.

Run: `git hash-object .github/workflows/live.yml`
Expected: `c0fa85633677b58756e981d4d4d5e1ed1df9c156`

- [ ] **Step 4: Prove the job moved unchanged, before the old file goes**

The job `live` is the last 29 lines of each file.

Run: `git show HEAD:.github/workflows/floor.yml | tail -n 29 | git hash-object --stdin`
Expected: `f2537b148a781c82701037fae590e7189e97e105`

Run: `tail -n 29 .github/workflows/live.yml | git hash-object --stdin`
Expected: `f2537b148a781c82701037fae590e7189e97e105`

- [ ] **Step 5: Let `init` write `floor.yml`**

Run: `git rm -q .github/workflows/floor.yml`
Then run: `env GOPROXY=off go tool floor init --profile strict`
Expected, exactly:

```
wrote .github/workflows/floor.yml
skipped AGENTS.md: it is already there
skipped CLAUDE.md: it is already there
skipped .gitattributes: it is already there
skipped floor.json: it is already there
skipped .github/dependabot.yml: it is already there

To make the job floor required before a merge is a setting of the repository, which gofloor cannot make.

Result: DONE
```

- [ ] **Step 6: Run the test to see it pass**

Run: `gofmt -l cmd internal`
Expected: prints nothing.

Run: the command of step 2.
Expected: `ok` for `github.com/nzneit/gofloor/cmd/floor`.

- [ ] **Step 7: A second `init` writes nothing**

Run: `env GOPROXY=off go tool floor init --profile strict`
Expected: no line begins `wrote`; six lines begin `skipped`, in the order `AGENTS.md`,
`CLAUDE.md`, `.gitattributes`, `floor.json`, `.github/workflows/floor.yml`,
`.github/dependabot.yml`.

- [ ] **Step 8: `fix` changes nothing**

Stage the three files first, so that a rewrite by `fix` would show.

Run:

```
git add .github/workflows/live.yml .github/workflows/floor.yml cmd/floor/own_files_test.go
```

Run: `git diff --stat`
Expected: prints nothing.

Run: `env GOPROXY=off go tool floor fix`
Expected: `nothing to change` for `tidy` and `nothing to format` for `lint`.

Run: `git diff --stat`
Expected: prints nothing.

- [ ] **Step 9: The suite under the older release, once**

The two forms that name go1.26.0 (trial 9): the first runs the suite under go1.26.0, as the proofs
run it under go1.26.11; the second runs the suite under go1.27.4 and its fixtures under go1.26.0.
Each takes about 70 to 85 seconds.

Run: `env GOPROXY=off GOTOOLCHAIN=go1.26.0 go test -count=1 -timeout 15m ./...`
Expected: exit code 0, all thirteen packages `ok`.

Run: `env GOPROXY=off FLOOR_TEST_TOOLCHAIN=go1.26.0 go test -count=1 -timeout 15m ./...`
Expected: exit code 0, all thirteen packages `ok`.

- [ ] **Step 10: The gate**

Run: `go tool floor check`
Expected: ends with `Result: PASS`, exit code 0.

- [ ] **Step 11: Commit**

The three files are already staged (step 8). Once added, the removed and rewritten `floor.yml`
shows in `git status --short` as one modified file.

Message:

```
Make gofloor's own floor.yml the workflow that init --profile strict writes, byte for byte, and move the job live into a live.yml of its own
```

### Task 4: The 0.1 design's amendments

Spec: section 8 and W4, W5.

**Files:**
- Modify: `docs/specs/2026-11-18-gofloor-design.md`, and no other file.

**Interfaces:**
- Consumes: the repository as tasks 1 to 3 leave it, which the new sentences describe.
- Produces: `docs/specs/2026-11-18-gofloor-design.md`
  The 0.1 design, now saying what gofloor's repository holds after its
  adoption of itself, with the date that adoption was built.

**Wrapping.** The file is wrapped at 100 columns, and every edit made in place (steps 2, 3, 4 and
7) keeps it so: rewrap the paragraph the edit touches. Lines before the first line an edit changes
stay as they are; from that line to the end of the paragraph, or of the list item, whose later
lines keep their two-space indent, put as many words on each line as fit in 100 columns. The two
inserted blocks (steps 5 and 6) are given already filled. The phrases of step 8 were chosen to fall
on one line under this rule and these blocks.

- [ ] **Step 1: The date**

Run: `git log -1 --format='%cs'` (HEAD is task 3's commit, or a later commit that corrects it).
Its output is `<DATE>` in steps 6 and 7.

- [ ] **Step 2: Section 9.4, in place**

In section 9.4, the paragraph that begins "gofloor's own workflows are `floor.yml` and
`proofs.yml`": replace the sentences of the spec's section 8, first bullet, first block quote
(they end "their timeouts are 20 minutes and 10.") with the sentences of its second block quote,
word for word. The sentences on `proofs.yml` that follow stay as they are.

- [ ] **Step 3: Section 10, the sentence on `AGENTS.md`, in place**

In section 10, the paragraph that begins "It is a plain file": replace the sentence "gofloor's own
repository holds no `AGENTS.md`, so nothing of its own changes with the item (the crap design,
section 9)." with the sentence the spec's section 8 gives for it, word for word: "gofloor's own
repository holds the file as `init` writes it, and a test holds the two equal, so its copy changes
in the commit that changes the text (the own adoption design, section 6)."

- [ ] **Step 4: Section 10, the first of the "Two limits"**

After "Nothing in the tool can fix that; the README says so." add the sentence the spec's section
8 gives: "A report in GitHub's community forum says the rule stops the whole workflow, its
pull-request job included; it is not verified (section 16)."

- [ ] **Step 5: Section 16, one source**

Directly after the entry that begins `- GitHub, "Disabling and enabling a workflow",` insert this
entry. Its line breaks are the file's; do not refill it.

```markdown
- GitHub community discussion 66834, "Bug: automatically disabled GitHub Action should not
  affect on:push or on:pull_request", `https://github.com/orgs/community/discussions/66834`,
  read on 2026-11-30 through a web search and not on the page itself: the automatic disabling
  "disables that action for all types of invocation, including (problematically) on:push and
  on:pull_request". It is a user's report, and it is not verified; the search also gave a later
  reply in the thread, on continuous integration that did not run from `on:pull_request`.
```

- [ ] **Step 6: Section 2, a paragraph at the end**

After the paragraph that begins "On 2026-11-30 the maintainer confirmed one more variable" and
before the paragraph that begins "A limit stated plainly", insert this paragraph, with `<DATE>`
from step 1. Its line breaks are the file's; do not refill it. They are filled for the ten
characters of a date, and its second, fifth and eighth lines are exactly 100 columns long.

```markdown
On <DATE> gofloor's adoption of itself was built, as
`docs/specs/2026-11-30-own-adoption-design.md` designs it (called the own adoption design here); the
maintainer agreed that design in conversation on 2026-11-30 and ruled on its ten points decided in
the writing on 2026-12-01. gofloor's `go.mod` names `floor` as a tool, its repository holds the two
instruction files, and its `floor.yml` is the workflow that `init --profile strict` writes, byte for
byte, with the job `live` in a `live.yml` of its own (sections 9.4 and 10). It amends the decision
of 2026-11-27 that the runners are pinned: the job `floor` runs on `ubuntu-latest`, as the workflow
`init` writes, and the proofs and the job `live` stay on the pinned systems. gofloor pins no version
of itself, so by the meaning section 1 gives the word it is still no adopter.
```

- [ ] **Step 7: The Status paragraph, one sentence**

At the end of the Status paragraph, after "and the job `floor` passed, with `crap` among gofloor's
own checks.", add this sentence, with `<DATE>` from step 1, rewrapped by the rule above; its line
breaks below are not the file's:

```markdown
On <DATE> gofloor's adoption of itself was built, as
`docs/specs/2026-11-30-own-adoption-design.md` designs it, amending this text at the places
its section 8 lists (end of section 2).
```

- [ ] **Step 8: Each new sentence is there once, and each replaced one is gone**

Each pattern stands in single quotes, so its backticks are plain characters in bash and in fish.

Run each of these.
Expected: each prints `1`.

```
grep -c -F 'workflows are `floor.yml`, `live.yml` and `proofs.yml`' docs/specs/2026-11-18-gofloor-design.md
grep -c -F 'byte for byte, and a test holds the two equal' docs/specs/2026-11-18-gofloor-design.md
grep -c -F '`live.yml` and `proofs.yml` run on a' docs/specs/2026-11-18-gofloor-design.md
grep -c -F '`live.yml` holds the job `live`' docs/specs/2026-11-18-gofloor-design.md
grep -c -F 'holds the file as `init` writes it' docs/specs/2026-11-18-gofloor-design.md
grep -c -F 'community forum says the rule stops' docs/specs/2026-11-18-gofloor-design.md
grep -c -F 'GitHub community discussion 66834' docs/specs/2026-11-18-gofloor-design.md
grep -c -F 'read on 2026-11-30 through a web search' docs/specs/2026-11-18-gofloor-design.md
grep -c -F 'reply in the thread, on continuous integration' docs/specs/2026-11-18-gofloor-design.md
grep -c -F 'designs it (called the own adoption design here)' docs/specs/2026-11-18-gofloor-design.md
grep -c -F 'names `floor` as a tool' docs/specs/2026-11-18-gofloor-design.md
grep -c -F 'It amends the decision' docs/specs/2026-11-18-gofloor-design.md
grep -c -F 'it is still no adopter' docs/specs/2026-11-18-gofloor-design.md
grep -c -F 'places its section 8 lists (end of section 2)' docs/specs/2026-11-18-gofloor-design.md
```

Run this. It matches once in step 6's paragraph and once in step 7's sentence.
Expected: it prints `2`.

```
grep -c -F 'adoption of itself' docs/specs/2026-11-18-gofloor-design.md
```

Run each of these.
Expected: each prints `0`.

```
grep -c -F 'workflows are `floor.yml` and `proofs.yml`' docs/specs/2026-11-18-gofloor-design.md
grep -c -F 'Both workflows run on a pull request' docs/specs/2026-11-18-gofloor-design.md
grep -c -F '`floor.yml` holds the job `floor`' docs/specs/2026-11-18-gofloor-design.md
grep -c -F 'their timeouts are 20 minutes and 10' docs/specs/2026-11-18-gofloor-design.md
grep -c -F 'holds no `AGENTS.md`' docs/specs/2026-11-18-gofloor-design.md
```

Before the task, the first fifteen print `0` and the last five print `1`.

- [ ] **Step 9: The wrapping is kept**

Run: `awk 'length($0)>100' docs/specs/2026-11-18-gofloor-design.md | wc -l`
Expected: `43`, as before the task.

Run: `git diff --stat`
Expected: names `docs/specs/2026-11-18-gofloor-design.md` alone.

- [ ] **Step 10: The gate**

Run: `go tool floor check`
Expected: ends with `Result: PASS`, exit code 0.

- [ ] **Step 11: Commit**

```
git add docs/specs/2026-11-18-gofloor-design.md
```

Message:

```
Amend the 0.1 design for gofloor's adoption of itself: sections 9.4 and 10 in place, one source in section 16, and a dated paragraph in section 2 and a dated sentence in its status
```

- [ ] **Step 12 (the controller's): An independent reader over the task's diff**

After the commit, the controller sends an independent reader over this task's diff, as the crap
design's section 9 set the rule.

### Task 5: The pull request and its proof on hosted runners

Spec: sections 5.2, 5.3 and 7, W6 and W7, "Not tried" of section 9.

This task is the controller's own, not an implementer's. Each step begins only at the
maintainer's word, and each step names the word it needs.

**Files:** none.

**Interfaces:**
- Consumes: the branch `own-adoption-design` with the commits of tasks 1 to 4.

This task produces no file.

- [ ] **Step 1: Push and open the pull request (word: the push and the pull request)**

Push the branch `own-adoption-design` and open a pull request against `main`: not a draft, no
attribution line, its body saying what is verified and what is not. The maintainer merges.

- [ ] **Step 2: Read the pull request's checks (word: step 1's, which covers its runs)**

Expected: `floor`, `live` and the six `proofs` jobs all pass. From the log of the job `floor`,
record what `setup-go` restored, the time of each check, and the number of tests skipped. Record
that the push started a second run of the workflow `floor` whose job is skipped.

- [ ] **Step 3: The scan's first run (word: asked again now, W7)**

Ask the maintainer for the word again. Then run
`gh workflow run floor.yml --ref own-adoption-design` and read the run.
Expected: its step `go tool floor check vulnerabilities compromised` ran, and the job passed. Not
tried: that a manual run on a branch uses the branch's file.

- [ ] **Step 4: Report to the maintainer (word: step 1's)**

The eight checks, the scan's run, and what is still not verified. When the job `floor` fails with
many tests, read `lint`'s line first (Review Focus, item 5).

- [ ] **Step 5: After the merge (word: the merge, which is the maintainer's)**

The first scheduled run is the next day's; reading it is the maintainer's choice. Making `floor` a
required check is the maintainer's own setting (W6).

## For the maintainer

- **One departure from the spec, which needs your yes before task 4.** The spec's section 8 has
  both dated texts say that gofloor "adopted itself", the Status sentence "with the date of the
  merge". The builder cannot know that date, and on the day of the build `main` does not hold the
  change. So task 4 writes that the adoption "was built", with the date of task 3's commit, in the
  form of the 0.1 design's own sentence on `crap`. If you want the spec's words, task 4's two texts
  change and the date is yours to write at the merge.
- **The gate's network reads.** Approving this plan covers them: each gate run asks the Go
  vulnerability database, and refreshes the OSV archive at most once a day (Global Constraints).
- **Three words in task 5:** the push and the pull request (step 1); the manual run of the scan,
  asked again when the pull request is up (step 3); the merge, which is yours (step 5).
- **The execution method** is the controller's question to you before task 1 begins.

On 2026-12-01 the maintainer answered: the plan is "Approved"; the method is "Subagent-driven"; and
to the departure, "Sure, take the departure on date record when we get there."
