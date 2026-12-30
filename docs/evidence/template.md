# Evidence pack: template

A release of gofloor is an evidence pack: an agent prepares it and the maintainer approves or
rejects it. This is the template of the pack. It holds one section for each part of section 9.6, in
the order the spec has them. An agent copies it for a release, replaces the line under each heading
with the measured value and its date, and writes `not measured yet: <the cause>` in every cell that
no measurement fills. A number stands in a pack only where the source the section names measured
it.

## How the numbers were taken

Said once for the whole pack: the machine and its load, whether it had a network, the toolchain it
ran, the copy measured, and the conditions of each test run, such as a warming run or an empty tool
cache.

## Version changes

The maintainer's word: the release's number, and each change since the previous release to a rule
set, to a pinned tool or to a profile value (section 11).

For the release that adds `deadexport`: whether the first adopter's upgrade brought a finding of
it. An upgrade that is the version line alone counts toward section 13.4 whatever the release's
number, and the pack records that it had no finding (`docs/specs/2026-12-09-dead-exports-design.md`,
D14).

For the release that adds the second build of floor, the change list tells an adopter what it costs
(`docs/specs/2026-12-29-newer-go-design.md`, D1 to D3 and section 2.5). Where the Go that built
floor is of an older release than a module's toolchain, also in a repository of one module:

- floor has the Go command build it a second time. On a machine the build is kept. A CI job pays for
  it on each run whose build cache does not hold it, and the one that the workflow of `init`
  restores may not;
- `lint` can find more, also in an older module: a file of it behind a build tag of the newer
  release, such as `//go:build go1.27`, can fail where it passed;
- `check` gives exit code 2 where floor cannot be built again, also where it passed before.

And in a repository whose modules name more than one release, whichever Go built floor, the first
line of `check` ends with the Go that read the code, as in `read by go1.27.5`.

## Proofs green on all six jobs

One row for each of the six jobs, Linux, macOS and Windows, each with go1.26.11 and go1.27.4,
holding that job's result and the toolchain it ran (section 9.4); from the proofs workflow's runs.

## Findings before and after

For each lint rule, the findings before and after `fix` on the first adopter and on the canary (from
0.4 also on the template's sample program): before `fix`, on each module of the first adopter and
their sum, and on the canary; after `fix`, on both; then the total, the count the tools fix
themselves, and the read sample of the first ten findings; from `TestEvidenceFindings`, from the run
after `fix` and from the canary's run.

For the row `crap`, on each module of the first adopter and their sum, and on the canary: its
findings and the read sample of its first ten, the number read and the number that name a function
where tests or a split are the right answer; from `TestEvidenceCrap`. `fix` repairs nothing for it.

For the row `deadexport`, on each module of the first adopter and their sum, and on the canary: its
findings and the read sample of its first ten, the number read and the number whose function is
better deleted, or called where it was meant to be, than suppressed; from `TestEvidenceDeadExport`.
`fix` repairs nothing for it.

## Suppressions

For each rule, the suppressions in the first adopter, in the canary and in gofloor's own repository;
from what `TestEvidenceFindings` prints on each adopter, and from a run of gofloor's own check, whose
line is no adopter's.

## Upkeep

For each pinned tool and for the analysis program of `deadexport`, which gofloor builds from its
own source, the maintainer's time spent on it since the previous release and the share the
maintainer sets for it; the maintainer's word, and the first pack sets each share.

## Performance

The six sections below hold section 9.6's performance numbers, in its order.

### Wall time and CPU time of each check

For each check, on the first adopter and on the canary: the time it prints on each module, the median
of five runs after one warming run (`TestEvidenceTimes`), and the wall, user and system time of its
command, the median of five runs (`TestEvidenceEachCheck`); the second table's rows overlap and are
not summed, because each command runs the checks it needs first.

In the release that adds `crap`, the `crap` line's time is its measuring run's, which adds 71 to 95%
to the test time of `test` as released (`docs/specs/2026-11-29-crap-check-design.md`, section 3),
outside the 20% rule; the release explains it.

In the release that adds `deadexport`, its line's time is stated as any check's, beside the
ledger's other times on the first adopter; it has no previous release's number, so the 20% rule says
nothing of it (`docs/specs/2026-12-09-dead-exports-design.md`, D13).

### Cost of each lint rule

For each lint rule, its cost on the first adopter, measured by switching the rule off in turn
(`TestEvidenceEachRule`); a rule whose difference is inside the noise of the full runs has no
measured cost.

### First run on a clean machine

A first run on a machine with Go and git only, timed from the first command to the first passing
check against the five minutes of section 2, point 5. It records each tool's build time and the
analysis program's, which the first run builds too, the download size and the disk use
(`TestEvidenceFirstBuild`) and the run's own time, and it is the maintainer's or a runner's. The
row `floor` of that test's table is the second build of floor with an empty build cache, which only
a run that needs it pays (`docs/specs/2026-12-29-newer-go-design.md`, D1). The commands, with the
release's number in place of `v0.1.0`:

```sh
go get -tool github.com/nzneit/gofloor/cmd/floor@v0.1.0
go tool floor init
go tool floor check
```

### Peak memory of each check

For each check, on the first adopter and on the canary: the peak memory of the command of the wall
time and CPU time section's second table (`floor check` with the check named, the checks it needs
first and every module included, so a figure is the command's peak and not the check's own), the
median of five runs, in the unit `TestEvidenceEachCheck` found by measurement, and the largest
process of the tree rather than a sum; on Windows Go's standard library does not report the peak
memory of a child (section 14, point 14).

### Duration of the proofs on each system

For each of Linux, macOS and Windows, the duration of the proofs workflow's run on that system; from
the workflow's runs.

### Numbers beside the previous release's

Every number above beside the previous release's, with the change in percent, and a note for each
slowdown above 20% (section 9.6); from the previous pack and this one.
