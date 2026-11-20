# Rulings: tests that the test run leaves out

Written on 2026-11-20 by the controller of the build, the agent that led it. This file is the
binding statement of what the maintainer chose and of the details the controller ruled so that
the choice can be written and built. The spec amendment of 2026-11-20 and plan 1b
(`2026-11-20-plan-1b-left-out-tests.md`, beside this file) both follow it. The choice was made
from a survey of the tests a run leaves out, which compared five designs (A to E) and three
parts that go with any of them (P1 to P3); the survey is kept with the build's working files
outside the repository, and where it and this file differ, this file holds. E20, M and F numbers
are those of plan 1's README (`docs/plans/2026-11-19-plan-1-core/README.md`).

## What the maintainer chose

On 2026-11-20 the maintainer was shown seven questions with a recommendation for each and answered
"Go with your recommendations around the proposal". So:

1. Design D: a second test run where files differ. E20's gap is withdrawn.
2. D's trigger is any file that the first run leaves out, not test files only.
3. P1: the test run pins the CPU level.
4. P2: on a host that is not the target, a single test file that does not build for the host
   counts in the host gap.
5. S: the `test` line counts skipped tests.
6. A gap for tests that need cgo on a macOS host with no C compiler.
7. A test file behind `cgo && !race` is left as it is: no third run.
8. P3: the note of section 5, rule 4 is corrected for a negated tag.

Not chosen and not in scope: spec section 14, point 21 (a compile error in a test file that only
the host compiles); the `Reproduce:` line's missing variables (F10); the two other small defects
listed in plan 1's README under "Found on 2026-11-20". Nothing here changes them.

## Words used below

- **The host**: the platform gofloor runs on. **The target**: linux/amd64.
- **The first run**: today's test run. Its settings on the host: cgo on when a C compiler works,
  else off; the build tag `race` when the race detector runs (the platform supports it and, off
  macOS, a C compiler works).
- **The plain form**: the host's platform, cgo off, no `race` tag, no discovered tags.
- **The full settings**: the host's platform, cgo on, and the `race` tag when the platform has a
  race detector. They are what the first run would have with a working C compiler.
- A setting **compiles** a file when `go/build` would take the file under it, as `judge.match`
  decides today (a file Go cannot judge counts as compiled, M7).

## R1. The second run (design D)

1. **Which packages.** A package folder is tested again when both hold: the plain form compiles a
   file of it, test or not, that the first run's settings leave out; and the plain form compiles a
   test file of it. `PlanHost` works this list out from the files, before any command.
2. **No first run.** When the first run's settings compile no file of the module, there is no
   first run. Then every folder that the plain form compiles is tested once, in the plain form,
   with the package argument `./...`. Today this case is E20's gap with no command.
3. **The command.** `go test -json -shuffle=<seed> <packages>` with `CGO_ENABLED=0`, no `-race`,
   the same seed as the first run, and the same environment otherwise (R2 included). The packages
   are written as the `Reproduce:` line writes them: `.` and `./<path>`.
4. **When it does not happen.** When the list is empty: always when the first run is already
   plain (no race detector and cgo off), and for every module with no such file.
5. **Each run is judged alone, as the one run is judged today**: its stream is read, a foreign
   build (E21) or an unreadable stream or an exit code with no named failure means that run could
   not run.
6. **The merge.**
   - The first run could not run: `test` could not run, as today, and the second run is not
     started.
   - Either run found a failure: `test` is `FAIL`. When the second run could not run and the first
     found a failure, the result is `FAIL` and the second run's output is shown beside the
     findings, as `build` shows a tag set that could not run (section 5, rule 10; E12). This
     follows spec 4.4: code 2 is given only when nothing is known to be wrong with the code.
   - The second run could not run and the first found no failure: `test` could not run.
   - Otherwise `gap` when a gap applies, else `ok`.
7. **Counts.** The failed tests are counted once each, by package and test name, over both runs;
   so are the failed packages and, off the target, the packages that failed to build (M3).
8. **What a failed run prints.** For each run that found a failure, in the order first, second:
   Go's output for the failures as today, then `Seed: <seed>`, then that run's `Reproduce:` line.
   The second run's line is
   `Reproduce: [cd <folder> && ]env GOTOOLCHAIN=<toolchain> CGO_ENABLED=0 go test -shuffle=<seed> <packages>`
   with the packages that failed in that run. A test that fails in both runs prints under both.
9. **The note.** After the parts for failures and for the race detector:
   `<n> package tested without the race detector and cgo` (`packages` for more than one), with
   `<n>` the number of packages of the second run, or of the one plain run of point 2. One text
   for every case (changed on 2026-11-20 after the spec's reader: an earlier form said `tested
   again`, which is false for a package that the first run leaves out whole).
10. **The name of the second command** where a run that could not run is named:
    `go test -json (without the race detector and cgo)`.
11. **No setting** turns the second run off.
12. **Withdrawn:** E20's two gap texts (`... does not build with the race detector or with cgo,
    so its tests did not run`) and its note part. `HostPlan.Excluded` goes; the field that holds
    the second run's folders gets a name that says what it is (proposed: `Plain`).
13. **Limits to state in the spec.** A package with no such file of its own, whose behaviour
    differs through another package (a shared constant behind `race`, a dependency's pure
    variant, the standard library's `net` with and without cgo), is tested once. A test file
    behind `cgo && !race` runs only on a host with a C compiler and no race detector (choice 7).

## R2. The CPU level (P1)

1. Every Go command of the test run, both runs and the C compiler probe included, gets
   `GOAMD64=v1` and `GOARM64=v8.0` in place of the environment's values, on every host. Tried on
   2026-11-20 with go1.27.3 on linux/amd64: `go test` accepts both together.
2. `judge.match` sets the tool tag `arm64.v8.0` for an arm64 platform, as it sets `amd64.v1` for
   amd64, so that `PlanHost` judges what the Go command will do.
3. The cost, to state in the spec: a machine's `GOAMD64` or `GOARM64` is ignored, as its `GOFLAGS`
   is, so a test file behind `amd64.v2` or higher, or `arm64.v8.1` or higher, never runs. On other
   architectures their own level variables, such as `GORISCV64`, pass through; those hosts are
   "expected to work, not verified" (spec 9.4).
4. The `Reproduce:` lines do not gain the two variables. That is F10's question, still open, now
   two variables wider.

## R3. Test files that no run on this host compiles (P2 and choice 6)

`PlanHost` also counts test files (`_test.go`) that no run on this host compiles: neither the
first run's settings nor the plain form. Each such file falls in at most one group:

1. **It needs the race detector or cgo.** The full settings compile it. This is a named gap on
   every host:
   - gap: `1 test file needs the race detector or cgo, which the test run on this host does not
     have, so its tests did not run`; plural `<n> test files need the race detector or cgo, which
     the test run on this host does not have, so their tests did not run`;
   - note part: `1 test file needs the race detector or cgo`, `<n> test files need the race
     detector or cgo`.
   The count is zero when a C compiler works and the platform has a race detector. Off macOS it
   can be more than zero only where the race gap is named already, so the outcome changes only on
   a macOS host with no C compiler, which is choice 6. The controller made it one rule for every
   host so that the output does not depend on the system's name; the maintainer was shown only
   the macOS case, was told of the widening on 2026-11-20, and approved the plan that carries it
   the same day.
2. **It does not build for this host.** Otherwise, when the host is not the target, the target's
   plain form compiles the file (so `build` compiled it), and its folder is not one of the
   packages the host gap already names (`HostPlan.Left`). This is part of the host gap:
   - gap: `1 test file does not build for this host (<host>), so its tests did not run`; plural
     `<n> test files do not build for this host (<host>), so their tests did not run`;
   - note part: `1 test file does not build here`, `<n> test files do not build here`.
3. Any other such file (for another system, behind a discovered tag, behind `cgo && !race` where
   both run) is in neither group, as today.

A gap of either group is a gap like the others: exit code 0 outside CI, 2 in CI.

## R4. Skipped tests (S)

The note gains `1 test skipped`, `<n> tests skipped`. A test counts when a run reports `skip` for
it and no run reports `pass` or `fail` for it, by package and test name; a name that another
counted name extends with `/` is not counted, as for failed tests. The count changes no outcome.
Tried on 2026-11-20: the stream holds `{"Action":"skip","Package":...,"Test":...}` for each.

## R5. The rule 4 note (P3)

`TagPlan.TestTags` holds a discovered tag only when the smallest tag set of some test file's
build line holds it (the set `smallestSet` gives, as for the tag sets). A test file that says
`//go:build !integration` then adds no tag, and the note is not printed for it.

## R6. The parts of the `test` note, in order

`host <host>, seed <seed>`, then each part that applies, each after `; `:

1. `<n> test(s) failed`
2. `<n> package(s) failed`
3. `without the race detector: <why>`
4. `<n> package(s) tested without the race detector and cgo` (R1, point 9)
5. `<n> package(s) do(es) not build here` (as today)
6. `<n> test file(s) do(es) not build here` (R3, point 2)
7. `<n> test file(s) need(s) the race detector or cgo` (R3, point 1)
8. `<n> test(s) skipped` (R4)
9. `tests behind tags <tags> compiled, not run` (as today, with R5)

The gaps of `test`, in order: the race gap, the host gap for packages, the host gap for test
files, the gap of R3, point 1.

## R7. When nothing runs

- No first run, no folder for the plain form, and no package in `HostPlan.Left`: `not run`,
  `no packages`, as today.
- No first run and no folder for the plain form, with packages in `Left`: `gap`, no command, as
  today; the gaps of R3 are named with it when their counts are not zero.
- The race gap is named only when a command ran and the race detector could not run.

## R8. Ruled while the plan was written and reviewed

The drafter's questions Q1 to Q5 and three points the plan's reviewer raised. Each changes what a
user sees; the controller ruled them on 2026-11-20, and the maintainer approved the plan that
carries them the same day.

1. **Q1. The gaps of a result that could not run.** The race gap once a command started; the host
   gap and the gaps of R3 once a stream was read. A first run that could not start, was stopped,
   printed an unreadable line or failed to build a foreign package names the race gap alone, as
   today. A second run that could not run carries the gaps of the first. A run that could not run
   after its stream was read still adds its failed builds to the host gap's number, as the one
   run does today.
2. **Q2. The note of a `FAIL` whose second run could not run** holds the parts of the first run's
   reading, without part 4 of R6 (those packages were not tested); the skipped count comes from
   the first run alone.
3. **Q3. With no first run** the count of R1, point 9 is of every folder that the plain form
   compiles, one with no test file too.
4. **Q4. With no first run** the one plain run is named as the second command (R1, point 10)
   where it could not run.
5. **Q5. A folder on the second run's list in which the Go command finds no Go file** is read as
   the Go command reports it, a failed build of the module's own package: `FAIL` on the target,
   the host gap elsewhere. Nothing is built for it. It needs `PlanHost` and `go/build` to
   disagree, so it is believed not to happen.
6. **The second run's output in a `FAIL`.** When the first run found a failure and the second
   could not run, the second run's output follows the first run's block and begins with one line
   that names the command: `go test -json (without the race detector and cgo) could not run:`.
   Without it, two of the texts that follow (an unreadable line; a foreign build) do not say
   which command they belong to.
7. **Part 5 of the note has the host gap's number**, in every result, so that the two never
   differ, as in plan 1. In a `FAIL` whose second run could not run after its stream was read,
   that number counts the packages whose build failed in the second run (point 1), though the
   rest of the note comes from the first run (point 2).

## Where each lands in the spec

| Ruling | Spec place |
|---|---|
| R1 | section 5: the table's `test` row; a new rule 13 after rule 12 (no rule is renumbered); section 7, rule 9 (one block for each run that failed); 9.3 (proofs); 15 (the pure variant of a cgo package is now tested where its package is tested again) |
| R2 | section 8, the Go-environment paragraph; section 5, rule 6 (one clause) |
| R3 | section 5, rule 6; 5.1 (the host gap's bullet widened; one new bullet); 9.3 (provoked gaps) |
| R4 | section 7, rule 9 |
| R5 | section 5, rule 4 |
| The record | status paragraph; end of section 2 (a dated entry); section 16 (what was tried) |

## Not verified

macOS and Windows, every statement. No design was built: the second command was run by hand on
the survey's probe modules and again on 2026-11-20, each on linux/amd64 with go1.27.3. `GOARM64`
was never run on an arm64 host; the tag `arm64.v8.0` is from `go list` under `GOARCH=arm64`. The
plan's reviewer built a prototype from the plan in a scratch copy and ran the plan's tests under
go1.27.3 and go1.26.0 on linux/amd64; that prototype is not the build.

## After the build

The plan was built on 2026-11-20. Its tests pass on linux/amd64 under go1.27.3 and go1.26.0.
macOS, Windows and arm64 hosts remain not verified, and `TestTheHostGapIsNamed` skips on Linux, so
the gap of R3, point 2 has been provoked on no host.

In two places the build follows a ruling where the plan's wording differs:

- Task 5 of the plan gives the count of a `FAIL` as "T + P, plus B on the target, over the union
  of the readings": the failed tests, the failed packages and the failed builds, each set merged
  on its own. A package that fails with no named test in one run and fails to build in the other
  is then in two sets. On the target the build counts the union of the failed packages and the
  failed builds, so that such a package counts once (R1, point 7).
- With no first run, a shuffle seed that cannot be computed is reported under the second
  command's name (R8, point 4); the plan did not treat that case.

The file judgement sets a CPU-level tag for amd64 and arm64 only (R2). On a host of another
architecture the Go command sets one of its own (such as `riscv64.rva20u64`, `ppc64le.power8`,
`arm.5` or `386.sse2`), so a file behind such a tag is judged not to compile there though
`go test` compiles it. No such host has been tried.
