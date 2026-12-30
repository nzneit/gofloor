# gofloor: a floor built by an older Go, design

Date: 2026-12-29.

Status: approved by the maintainer on 2026-12-29, with the recommendations of D1 to D4; built by
`docs/plans/2026-12-29-newer-go.md`. While it was built, texts of its sections 6, 7 and 8 were
corrected where they did not hold, and its sections 2.5, 10 and 12 and its size were brought up to
date. After a review of pull request 21, its sections 4 to 8 and 12 were corrected on
2026-12-30. On 2026-12-29, before this text, the maintainer ruled on issue 14:
"1. Let's opt for the full fix in the same release. 2. You may edit the crap design for this." The
full fix is that floor notices that a module needs a newer Go than the one that built floor, and
runs itself again under that Go. It ships in a minor release. The maintainer was also told that a
clear message stays as what it falls back to, that `lint` gives an `error` for a file floor's parser
cannot read, and that the message names the Go that runs `go tool floor`. D2 below changed the
second of these points. A drafter wrote this text from
`.superpowers/issue-14/brief-design-draft.md`, after an analysis with a
prototype (`fable-analysis.md` and `prototype.diff` beside the brief, "the analysis" below). An
independent reader then checked it against the code and the trials, and reported 7 important and 9
minor findings (`reader-design.md`, beside the brief). The drafter repeated the reader's trials that
the text rests on and folded the findings in, and the signals, D4, left the design at that point.
The reader then checked the changes, and found that a file cut short could be started, which section
2.3 now rules out. The main session folded that second reading in.

This document amends `docs/specs/2026-11-18-gofloor-design.md` ("the 0.1 design"),
`docs/specs/2026-11-29-crap-check-design.md` ("the crap design"),
`docs/specs/2026-12-09-dead-exports-design.md` ("the deadexport design") and the README, at the
places section 8 lists. They change with the build. "The first floor" is the one `go tool` started,
"the second floor" the one it runs again. A release is a minor line, such as 1.27, and a toolchain
is one patch of it, such as go1.27.5 (0.1 design, section 11, point 6).

Marks: **Run** means the drafter ran it on 2026-12-29 on one Linux machine (linux/amd64), with the
trial's number in section 9, or that the reader or the final reviewer of the built branch did, where
it says so; the record is `.superpowers/issue-14/trials.md`, and for the final reviewer
`.superpowers/issue-14/sdd/final-review.md`, neither tracked. **Read** means read in source at the
place named. **Reasoned** means neither. What is unverified is in section 12, and nothing there
counts as a pass. macOS, Windows and hosted runners were not tried by the drafter.

## The maintainer's decisions

| # | Decision | Recommended | Alternative, and its cost | Your word |
|---|---|---|---|---|
| D1 | When floor runs again (section 2.1) | When the toolchain of a module is of a newer Go release than the Go that built floor, on every `check`, whatever checks it names. Its cost, in such a repository only: one more build of floor, 3.7 s here with an empty build cache, and about 0.03 s on each run after that (Run, 10). And the older modules are then read by the newer parser too, so `lint` can fail on a file of theirs behind `//go:build go1.27`, which no check of theirs compiles, where it passed (Run, 12) | Only when floor's parser refuses a file. It spares a repository of mixed releases that holds no new syntax that build. But every file must be parsed before the checks to find out, and a file that the older parser accepts is then trusted to be read as the newer one reads it, which nothing proves | "Take your recommendation", 2026-12-29 |
| D2 | What a run does when no second floor can start (section 2.5) | Each check of a module of a newer release is `error`, with the cause and the remedy printed once, as when the module's toolchain cannot be had; the other modules are checked as always. **This differs from what you were told.** It is one test in one place, and no reading by an older parser can pass in silence. **Its cost:** a repository of mixed releases with no new syntax passes today, and would get exit code 2 when a Go of the older release starts floor by another way than the root's `go.mod`: `go tool -modfile=<file>`, `go run <package>@<version>` or an installed program (Run, 7; `go run` itself then gives 1). There, a newer module that fails today, exit code 1, would give 2 as well, since nothing of it is checked. Neither repository that runs gofloor today is of mixed releases | As you were told, with two additions that keep every count from being low in silence. The run goes on, and `lint` and `crap` are `error` where a file is refused; `crap` also for a file outside the build, and a refused file in an exempt folder stops the run before its checks. A module with no new syntax goes on passing, and one with new syntax keeps the verdicts of its other checks. The drafter built it too: about 55 more production lines, in `lint`, `crap`, `suppress` and the listing, and several edits of the crap design, for a path that few runs take | "Take your recommendation", 2026-12-29 |
| D3 | What the output says (section 2.6) | The first line of `check` ends with the Go that read the code, ` · read by go1.27.5`, in a repository whose modules name more than one release. It is there on a developer's machine too, where it may name another Go, and that is a difference worth seeing | A line on standard error from the first floor, on second runs only. It would explain the wait for the build, but it is not in the report that people paste. Or nothing: then nobody can tell which Go read the code | "Take your recommendation", 2026-12-29 |
| D4 | A fault of today that the trials found: under `go tool` of Go 1.26, a floor that a signal stops ends with exit code 0 and no `Result:` line (section 2.7) | An issue and a change of its own. The fault does not come from this design, which does not make it worse on Linux. It is issue 20 | In this change: floor catches the signals and exits with 2. About 60 lines on every command of every adopter, with edits of the 0.1 design and the crap design that have nothing to do with issue 14, one of them to the promise that code 2 means nothing is known to be wrong with the code. About 3 ms at the start of the second floor would stay open (Read, the reader's I3) | "Take your recommendation", 2026-12-29 |

The size: you were told about 150 production and 240 test lines. The prototype of the recommended
form has 315 production and about 270 test lines, comments included, and a fixture of 20; 58 of the
production lines came with the check of section 2.3 for a file cut short. Proofs 5 and 6 are not
among the tests. It passes gofloor's whole suite under go1.26.7 and go1.27.5 (Run, 11). As built,
the design has 406 production and 888 test lines, and the same fixture.

## 1. The fault

gofloor reads each module's files with the `go/parser` of the Go that built it, while the module
builds and tests under its own toolchain. A parser of an older release refuses what a newer one adds
to the language, such as a method with type parameters in Go 1.27. Then:

- `crap` is `error`, exit code 2, with no word of the cause (issue 14);
- `lint` passes over a suppression that also covers the next line, and the run ends `Result: PASS`
  where a floor built by go1.27.5 ends `Result: FAIL (lint)` (Run, 6);
- the listing of `crap.exempt` prints `0 functions in gen/hand are exempt` where there are two, and
  the `crap` line counts too few units outside the build (Run, 6).

It needs a Go of the older release to run `go tool`, and a module whose toolchain is newer. That is
mostly a nested module, but one module can meet it alone (Run, 6): it names `go 1.26.0` and
`toolchain go1.27.5`, its job has Go 1.26 and `GOTOOLCHAIN=local`, and it holds a file behind
`//go:build go1.27`, which may use Go 1.27's syntax. So the module's toolchain is what counts, and
not its `go` line, which the issue's proposal compares.

## 2. The mechanic

Go 1.26 starts floor; floor finds a module of Go 1.27; it has the Go command build floor again under
that module's toolchain, and starts that file in its own place. The second floor does the whole run.

### 2.1 When

On `check`, once the settings are read and accepted and before the counts and the checks, floor
compares the Go that built it (`runtime.Version()`) with the toolchain it sets for each module (0.1
design, section 8, mechanic 2). When some are of a newer release, it runs again under the newest of
them that can be had (D1). When one gives no floor, whatever the cause (section 2.5), floor tries
the next.

- A patch does not count: go1.27.3 reads the code of a module of go1.27.5, as today.
- A module whose `go.mod` cannot be read, or that is refused, has no toolchain here. Its checks are
  `error` in any floor (Run, 7).
- The version counts up to its first space, tab or hyphen, as the Go command reads it (Read,
  go1.27.5 `cmd/go/internal/gover/toolchain.go`, `FromToolchain`). So `go1.26.7-X:nodwarf5`, a floor
  built with an experiment (Run, 2), is of Go 1.26, and `go1.28-devel_<commit>`, a development
  version, is of Go 1.28. A version that names no release, such as `go1.26.7+vendor`, counts as
  older, so that it ends in a second floor or in the error of section 2.5. An empty version compares
  nothing; only gofloor's own tests give one, since the runtime puts `unknown` in its place in a
  real program (Read, go1.27.5 `runtime/proc.go`).
- `fix` does not run again. Nothing it does depends on floor's parser beyond a file's package
  clause, and the formatting is golangci-lint's, which is built under the module's toolchain. Built
  by go1.26.7 and built by go1.27.5 it formats a file with the new syntax to the same bytes (Run,
  8). `init` reads no Go file.

### 2.2 How the Go command finds floor again

`go tool -n <floor's own package>`, with `GOTOOLCHAIN` set to that toolchain, builds the pinned tool
and prints the path of the file in Go's build cache; it runs nothing (Read, go1.27.5
`cmd/go/internal/tool/tool.go:311-332, 389-393`). Floor knows its package from its own build record.

- The command runs **in the folder floor was started in, with floor's own environment** but for
  `GOTOOLCHAIN`, an empty `GOROOT`, and `PWD`. So it finds the pin exactly as the `go tool` that
  started floor did, through the adopter's `GOFLAGS`, `go.work` or `vendor` folder. The other Go
  commands of gofloor set `GOFLAGS` and `GOWORK` themselves; this one must not. In the root module's
  folder it found another floor when a `go.work` lay in a subfolder (Run, 6).
- `GOROOT` is emptied because one that names another Go's folder breaks the build (Run, 3).
- The package's whole path names it, so two tools that end in `/floor` do no harm (Run, 3).
- Standard output holds one line, the path as it is, also with a space in it. What the Go command
  says while it downloads or fails is on standard error (Run, 3). Floor takes the line only with
  exit code 0 and an absolute path.

It worked with a local `replace`, a version from a module proxy, a vendored module, `GOFLAGS` of
`-mod=mod`, `-mod=vendor` and `-modfile=`, workspaces, `GOTOOLCHAIN=local` as setup-go leaves it,
go1.26.0, and gofloor's own repository (Run, 3).

The build and the start are two steps on purpose. A plain `go tool floor` gives exit code 1 both for
a floor that does not build and for a `FAIL`.

### 2.3 What floor starts, and why there is no third

Before it starts the file, floor reads the build record in it (`debug/buildinfo`) and wants:

1. the same package and the same module, version, sum and `replace` as its own. The two records were
   equal in every form of section 2.2 (Run, 3). They differ when floor was not started through the
   pin: `go run ...@v0.8.0` in a module that pins v0.9.0 runs v0.8.0 (Run, 3), and floor must not
   hand the run to another version of itself;
2. a Go that is not of an older release than the toolchain asked for.

The file can be one that another run is still writing. When two floors start together after an
upgrade, the Go command gave one of them such a path in 10 of 280 runs (Run, 13), and it can also
print `DO NOT USE - ` and a cause in place of a path, with exit code 0 (Run, the reader). It writes
the file from its first byte to its last (Read, go1.27.5 `cmd/go/internal/cache/cache.go`,
`copyFile`), so what is there is always the beginning. A readable record does not prove the rest:
that of a floor for macOS on arm64 can be read while the code signature at the end is missing, and a
second floor that the system kills at its start would end with exit code 0 and no `Result:` line
under Go 1.26 (Run, the reader). So floor starts a file only when it is also as long as its own
headers say: no section or segment that they name ends after the file does (`debug/elf`,
`debug/macho`, `debug/pe`). The size is read before the headers, so that a file which grows
meanwhile is called short, and a file of no such format is refused.

When the Go command exits with 0 and prints no absolute path, when the record cannot be read, when
the file is too short, or when it does not start, floor waits 100 ms and asks the Go command again,
20 tries in all. In 900 runs, up to eight at once and some under heavy load, the second try was
always enough (Run, 13).

**No variable marks the second run.** The analysis's prototype set `GOFLOOR_RERUN=1`, which reached
every test the run started: a floor run by an adopter's own test lost its second run and printed a
count that was too low (Run, 5). Without a marker there is still no third floor. The second one asks
the same question, with the same function, of the version string that the first one read in its
file, and the first one has the answer already. Only a `go.mod` that changes in between, or a
toolchain that can be had by then and could not before, can lead to one more run, and each run is of
a newer release than the one before, so the chain ends. Seen from outside, one run was one process
with two program files, one after the other (Run, 5).

### 2.4 The process

- **On Unix the second floor takes the first one's place** (`syscall.Exec`), as the Go command does
  when it switches toolchains (Read, go1.27.5 `cmd/go/internal/toolchain/exec.go:38-61`). It keeps
  the process ID, the folder, the streams and the environment, so it gives its own exit code, and a
  signal finds one floor, as today. As a child it was left behind, still running, when `go tool` got
  a termination signal (Run, 9).
- **On Windows, which has no such call, it is a child** on the same streams. The first floor waits
  and gives its exit code. An interrupt in the console reaches both, and each ends (Reasoned). When
  the first alone is killed, the second runs on to its end, as the Go commands that floor starts do
  today.
- **Nothing is printed twice.** Floor writes its report at the end of the run (Read,
  `internal/report/report.go:1-10`), and the first floor has written nothing when it starts the
  second.

### 2.5 When no second floor can start

The causes are few: floor was not started through the pin that the Go command finds there, it does
not build under the newer toolchain, or its file cannot be read or started after the last try of
section 2.3. Then the first floor does the run, and each check of a module of a newer release is
`error` (D2). It is the stop that a module gets whose toolchain cannot be had: the note on every
line, the cause once, under the module's first check, and exit code 2, or 1 when another module
fails. The cause says what went wrong and names the remedy. When the module's own toolchain cannot
be had, that is the cause, as today; any other newer module still gets its second floor (Run, 7).
When several toolchains gave no floor, a module prints the cause met under its own toolchain.

This closes every case of section 1 in one place, the `error` of `crap` among them. In such a run
the listing of `crap.exempt` can still count too few functions, but the run never ends with exit
code 0. `fix` does not stop for it. The stop is not only for repositories of mixed releases, which
alone D2's row names: one module of go1.27.5 with no new syntax, checked by a floor that go1.26.11
built and that was installed apart, gave `PASS` at `a414988` and gives exit code 2 at `50fded2`.

### 2.6 What the output says

When the modules that floor could read name more than one release, the first line of `check` ends
with ` · read by <the Go that built floor>` (D3). It is absent in a repository of one release, a
second run included, since the line names that release already. gofloor's own repository and
rollproof name one toolchain each (Read, the analysis, section 5), so their output does not change.

### 2.7 A run that a signal stops

`go tool` of go1.26.0 and go1.26.7 exits with 0 when a signal ends the tool it started; from
go1.27.3 it exits with 1 (Run, 1; go.dev/issue/79540). So a floor that Ctrl-C or a termination
signal stops under Go 1.26 looks like a pass to a script, today and with this design. On Linux the
design does not make it worse (Run, 9):

- **While `go tool -n` builds**, floor waits for a Go command, as it does through most of a run.
- **At the start in place:** 700 runs stopped at random moments around it ended as today's do. No
  signal was lost, no run went on to a result, and no floor was left.
- **In the second floor** the signal finds one floor, as in the first.

On Windows a kill of the first floor leaves the second (section 2.4). To catch the signals is a
change of its own (D4, issue 20).

## 3. The fixed texts

The first line of `check`, in a repository of mixed releases:

```
floor v0.3.0 · profile standard · go1.26.7 · target linux/amd64 · read by go1.27.5
```

A module that needs a newer floor when none can start; the note is on each of its checks:

```
gen · go1.27.5
tidy              error   0.0 s   floor could not run again under a newer Go
...

tidy · gen
  This module needs a floor built by Go 1.27 or later. This one was built by go1.26.7 and could not run itself again under a newer Go:
    go tool -n github.com/nzneit/gofloor/cmd/floor gave no file under go1.27.5
      go: no such tool "github.com/nzneit/gofloor/cmd/floor"
  Run floor with Go 1.27 or later. On this machine: put env GOTOOLCHAIN=go1.27.5 before the go command that starts or installs floor. In CI: set up Go 1.27 or later for the job.
```

The toolchain in the remedy is the module's. The remedy was tried as printed, before a `go tool`
with `-modfile`, a `go run` and a `go install`, and so was a job of a newer Go: floor then needs no
second run, and the root module is still checked under go1.26.7 (Run, 7). Raising the root's
`toolchain` line, which the issue proposes, would change the Go that the root module is checked
under. The lines after `again under a newer Go:` are one of:

- `go tool -n <package> gave no file under <toolchain>`, then what the Go command printed;
- `go tool -n gives another floor: <package> <version>; this one is <package> <version>`, each with
  ` => <path> <version>` for a `replace`;
- `<file> was built by <version>`;
- `this floor does not know its own package`, for a program with no build record;
- after the last try of section 2.3: `go tool -n <package> gave no file under <toolchain>` with what
  the Go command printed, `<file> is shorter than its own headers say`, the error of reading the
  file's record, or the system's error at its start.

In the last case another run may be the cause, and one more line stands before the remedy:

```
  Another run may still have been writing that file, so first run the check again.
```

Every line passes the escape of the 0.1 design's section 7, rule 11. Paths and the Go command's
lines are also escaped where the text is built, as a failed fetch's are.

## 4. Trust, and where gofloor writes

Floor starts a file whose path a command printed. For a floor that `go tool` started, that adds no
trust: the first floor is itself a file that the same Go command built into the same cache and
started, so whoever can write there already controls the run. The rule for a pinned tool's file
(`internal/tools/pinned.go:242-273`: the user's own, with no write bit for group or others) guards
gofloor's own cache folder, and is not applied here. The Go command writes that file with mode 775
under a umask of 002 (Run, 3), so the rule would refuse a sound floor. The check of section 2.3
guards against a mistake and not against an attacker who can write there, and so can write any
record. A false Go on the `PATH` stays outside what gofloor can guard (0.1 design, section 4.4).

A floor started another way (`go run <package>@<version>`, an installed program, one built from a
checkout) gives the run, when a module needs a second floor, to the gofloor that the repository
names. A floor with a checksum in its build record, as `go run` and `go install` of a version give
it, starts only a file with the same one. A floor without one, such as one built from a checkout,
cannot tell a changed gofloor of the same version from itself, so a repository can put a changed one
in its place. The changed one can print any result, and it runs before `compromised` (Run, the
review of pull request 21). So a floor without a checksum is not to be run on a repository that one
does not trust, unless a Go of the newest release that the repository's modules name built that
floor: then there is no second floor.

gofloor writes nothing new. The second build goes into Go's own build cache, which the 0.1 design
names.

## 5. Time and network

Only a repository that needs a second floor pays. The build took 3.7 s of wall time, 24 s of CPU
time and 125 MB of build cache with that cache empty, with other work beside it. Warm, a whole
`check tidy` took 0.08 to 0.11 s with the second floor and 0.06 to 0.08 s without (Run, 10). A CI
job pays for the build on each run whose build cache does not hold it, and one that setup-go
restored may not: it is not renewed while the Go version and the root `go.mod` stay the same (Read,
the log of run 52666777900). The time on a hosted runner is not measured.

There is no new request to the network. The toolchain is one that a module names, so the run needs
it anyway, and floor's source is what the first build used. With `GOPROXY=off` and everything in the
caches the second floor started (Run, 6).

## 6. Where it lives

| Part | What it gains |
|---|---|
| `internal/repo/toolchain.go` | `OlderRelease(built, toolchain)`, the one comparison of releases, on the standard library's `go/version`. The trigger, the check of the file and the module's stop all use it |
| `internal/tools` | The run of `go tool -n`, beside the other Go commands; it gives the path or an error with what the Go command printed |
| `cmd/floor` | The choice of the toolchains, the check of the file, its length included, the tries, and the start, in one file for Unix and one for other systems, as `owner_unix.go` and `owner_other.go` are; the call in `run`, after the settings and the command `fix` |
| `internal/runner` | The stop of a module of a newer release, in `Run`, after the probes and before the fetch; the one place of the message. `Fix` makes no such comparison, so it does not stop |
| `internal/report` | One more part of the header |

`lint`, `crap`, `suppress`, the settings and the ledger do not change. No setting turns this off.
The Go version, the build record, the start and the pause between two tries are fields of
`invocation`, as the clock and the ledger are. The harness leaves the version empty, so the suite's
other tests compare nothing and go on as today, the deadexport design's two fixtures of Go 1.27 on
the 1.26 jobs among them.

## 7. The proofs

Each runs on all six jobs, with no network and no skip, unless it says otherwise. "Older" and
"newer" are the two toolchains of the matrix, go1.26.11 and go1.27.4 today. A step of the job asks
for both (Read, `.github/workflows/proofs.yml`, the step `Put both toolchains in the module cache`),
which puts the one that is not the job's own Go in its module cache; the tests that need both put a
link to each on the `PATH`, and name them in the constants `olderToolchain` and
`genericMethodsToolchain`, which a test, `TestTheProofsRunTheToolchainsTheTestsName`, holds to the
matrix and to that step. gofloor's own job `floor` has neither of the two, and both tests of proof 1
skip there.

1. **The real thing.** `go tool floor check build` under the older toolchain, in a repository that
   pins this tree by a `replace`, whose nested module names the newer one and holds a method with
   type parameters in an exempt folder. The first line ends `read by go1.27.4`, the listing counts
   the function, which the older parser does not read, and the result is `PASS`. It names `build`
   because a real floor that runs `lint` or `compromised` would need the machine's own cache folder
   and the public archive. A second test does the same with gofloor pinned at a version from a file
   proxy, so that its record holds a checksum.
2. **The issue's module**, a new fixture `crap-generic-method`, run in the test's own process with
   the Go that built the test: `crap ok` on the 1.27 jobs, and the stop of section 2.5 with its text
   on the 1.26 jobs. The silent pass of `lint` (section 1) has a test of the same form, with a
   module written in the test: `FAIL` on the 1.27 jobs, and on the 1.26 jobs the stop, with no
   golangci-lint built.
3. **No second floor**, with fakes of `go tool -n` and of the start. A table on the one function
   that runs again holds each cause: no build record, no pin, another version, another checksum, an
   older Go, and, after the 20 tries, no absolute path, a file that is no Go program, a file cut
   short, a file that does not start. A file whose record can be read only at the third try is
   started. Two of the causes, no pin and no absolute path, also go through a whole run: each gives
   the stop with its cause and its remedy, and the root module's checks run. In a third such run two
   toolchains give no floor, and each module prints the cause met under its own. The nested module
   of these runs names a release that only the test's ledger supports, and every Go command under it
   is a fake, so no machine needs a third toolchain.
4. **`fix`**, in two tests that both start nothing. On every job, with the version of an older Go,
   it hands a file of the new syntax to a fake golangci-lint. With the real one it formats a module
   of the job's own release, with the new syntax on the 1.27 jobs. A second build of golangci-lint
   would take the Windows job of Go 1.26 too near its limit.
5. **The start.** On the Linux and macOS jobs the program started has the process ID of the one that
   started it. On the Windows jobs its exit code comes back.
6. **A file cut short.** The test's own program file is taken when it is whole, and refused with its
   last byte, its last 100, 508, 4,096 and 50,000 bytes, its half and all of it cut off. On the
   macOS and Windows jobs the headers decide some of these, on the Linux jobs the record does.
7. Tables for the comparison of versions, odd ones included, and for the choice among several
   modules.

What the jobs cannot show: a Go that setup-go installed and that then starts the older floor by
itself (proof 1 sets `GOTOOLCHAIN`), a toolchain that must be downloaded, and Ctrl-C in a Windows
console. Each job builds floor up to four times more. The step `Test` took 4 to 8.5 minutes on the
six jobs at `a414988` (Read, the reader). In the first run of this design, at `50fded2`, it took
808 s on the Windows job of 1.26, where the package `cmd/floor` alone took 802 of the 900 s that a
package's tests had; the new tests were about 21 s of it (Read, run 52659319828 of `proofs`). So the
limits were raised, at the maintainer's word of 2026-12-29: from 15 to 20 minutes for the tests of
one package, and from 20 to 30 for the job.

## 8. What this changes in other documents

In the 0.1 design, a paragraph at
the end of section 2:

> On 2026-12-29 the maintainer ruled on issue 14, a floor that an older Go built and that cannot
> read a module of a newer release: the full fix, in the next minor release, with an edit of the
> crap design where it needs one. gofloor compares the Go that built it with the toolchain of each
> module. For a module of a newer release it has the Go command build it again, and that build does
> the whole run of `check` (section 8, mechanic 7). The maintainer's word on the decisions stands in
> `docs/specs/2026-12-29-newer-go-design.md` (called the newer-go design here), which amends this
> text at the places its section 8 lists.

And these places:

| Place | Now | New |
|---|---|---|
| Status, at its end | | "The same day `check` was made to run again under a newer Go, as `docs/specs/2026-12-29-newer-go-design.md` designs it, amending this text at the places its section 8 lists (end of section 2)." |
| 4.4, the row of code 2 | "a module's `toolchain` line is older than its `go` line or reads `default` (section 8, mechanic 2)," | the same, then "a module is of a newer Go release than the Go that built gofloor, and gofloor could not run itself again under that release (section 8, mechanic 7)," |
| 7, rule 11 | "a toolchain's refusal, the shuffle seed's error," and "in the fetch's own error, in the lines of a pinned tool's run" | "a toolchain's refusal, the cause and the remedy of a gofloor that could not run itself again (section 8, mechanic 7), the shuffle seed's error," and "in the fetch's own error, in the cause of a gofloor that could not run itself again, in the lines of a pinned tool's run" |
| 8, mechanic 2, the end of its first paragraph | "The header prints the root module's toolchain, and a nested module that names another prints it in its own heading." | the same, then "When the modules name more than one release, the header of `check` ends with the Go that read the code, as in `read by go1.27.5` (mechanic 7)." |
| 8, mechanics | six | a seventh, below |
| 8, the environment | "Every Go command gofloor runs gets `GOTOOLCHAIN`," | "Every Go command gofloor runs, but the one that builds gofloor again (mechanic 7), which gets `GOTOOLCHAIN`, an empty `GOROOT` and `PWD` alone, gets `GOTOOLCHAIN`," |
| 8, the environment | "So a workspace file (`go.work`) is not used and each module is checked alone, the author's `GOFLAGS` is ignored whole," | "So, the second build of gofloor apart, a workspace file (`go.work`) is not used and each module is checked alone, the author's `GOFLAGS` is ignored whole," |
| 9.4 | "Two more fixtures are the exception: `testdata/fixtures/deadexport-generic-methods` and `testdata/fixtures/deadexport-generic-method-bodies`, with methods that have type parameters, name `go 1.27.0`" | "Three more fixtures are the exception: `testdata/fixtures/deadexport-generic-methods`, `testdata/fixtures/deadexport-generic-method-bodies` and `testdata/fixtures/crap-generic-method`, with methods that have type parameters, name `go 1.27.0`" |
| 9.4, the end of that sentence | "(the deadexport design, section 7.3)" | "(the deadexport design, section 7.3; the crap design, section 7.3)" |
| 9.4, the workflows | "with a timeout of 20 minutes" | "with a timeout of 30 minutes, of which the tests of one package may take 20" (section 7) |
| 9.6, a first run on a clean machine | "build time for each tool," | "build time for each tool and for the second build of gofloor (section 8, mechanic 7)," |
| 11, point 4, at its end | | "So can `lint`, and the counts of `crap` can differ, on a file that only a newer Go release than its module's toolchain compiles: gofloor reads it with the parser of the Go that built it, which can differ between two machines (section 8, mechanic 7)." |
| 12, network use 1 | "and when a module names a toolchain that the tools are not built for yet." | the same, then "The second build of gofloor (section 8, mechanic 7) asks for nothing more: its toolchain is a module's own, and its source is what the first build used." |

The new mechanic of its section 8:

> 7. **gofloor reads a module's code with a Go that is not of an older release than the module's
> toolchain.** It parses files itself, with the parser of the Go that built it. When a module's
> toolchain is of a newer release, `check` has the Go command build gofloor again under the newest
> such toolchain that can be had, by `go tool -n`, in the folder and with the environment it was
> started with, but for `GOTOOLCHAIN`, `GOROOT` and `PWD`. It starts that file in its own place (on
> Windows, as its child) when the file's build record says that it is the same gofloor, built by a
> Go of that release or later, and the file is as long as its own headers say. Where that cannot be
> done, each check of such a module is `error`, with the cause and the remedy under the first, as
> when its toolchain cannot be had. `fix` needs none of this (the newer-go design).

The crap design:

- 6.2, after the list of what makes `crap` an `error`: "For error 3: gofloor's parser is never that
  of an older release than the module's toolchain (0.1 design, section 8, mechanic 7), so no file is
  refused here only because an older Go built gofloor." Its sections 4.5, 5.4 and 5.6 stay true as
  they are.
- 7.3, one more fixture: "A module of `go 1.27.0` with a method that has type parameters, which a
  test runs, under the 1.27 toolchain of the matrix on every job: `ok` where a Go of release 1.27
  builds the tests, and `error` with the cause of the 0.1 design's mechanic 7 where one of release
  1.26 does."

The deadexport design, 7.3, after "built by go1.27.4 it passes (Run, the fold-in).": "Since the
newer-go design (`docs/specs/2026-12-29-newer-go-design.md`), `go tool floor` runs itself again
under go1.27.4 where such a module is nested in a repository whose root module is of the 1.26
release, and a Go of that release built floor; the tests of these two fixtures, which run floor in
their own process, do not." In the same section the citation `internal/floortest/modproxy.go:55-74`
becomes `internal/floortest/modproxy.go:55-62, 84-94`.

The README:

- "What it checks", the paragraph that begins "`deadexport` is not in a release yet" becomes:

  > `deadexport` is not in a release yet, and neither is the second build of floor that "The output
  > and the exit codes" describes: `v0.2.0`, which the next section pins, runs the other seven
  > checks and never builds itself again.

- "The output and the exit codes", three new last paragraphs:

  > When a module names a newer Go release than the Go that built floor, as a nested module can,
  > floor has the Go command build it a second time under that module's toolchain, and that floor
  > does the run. In a repository whose modules name more than one release, the first line ends with
  > the Go that read the code, such as `read by go1.27.5`. When floor cannot be built again, every
  > check of that module is `error` and says why. The Go that built floor is the one that `go tool`
  > uses in your root module.
  >
  > On your own machine the second build stays in Go's build cache, and a later run takes about 0.03
  > s more. A CI job pays for the build on each run whose build cache does not hold it. The workflow
  > that `init` writes can restore a build cache, but setup-go does not renew a saved one until the
  > Go version or the `go.mod` at the repository's root changes, so the build can be missing from
  > it. To spare the build there, write `go-version: '1.27.5'` in place of the `go-version-file`
  > line, with the newest release that your modules name, and raise it with them. On your own
  > machine, `env GOTOOLCHAIN=go1.27.5 go tool floor check` does the same. Each module is still
  > checked under its own toolchain.
  >
  > A floor started another way than by `go tool` gives a run that needs a second build to the
  > gofloor that the repository names. A release that `go install` or `go run` built has a checksum
  > in its build record, and starts only a gofloor with the same one. A floor built from a checkout
  > has none: it cannot tell a changed gofloor of the same version from itself, and a changed one
  > can print any result. So do not run a floor built from a checkout on a repository you do not
  > trust, unless you built it with a Go of the newest release that the repository's modules name:
  > then there is no second build.

- "The network", after "the CPU level.": "The one exception is the command that builds floor a
  second time: it gets `GOTOOLCHAIN`, `PWD` and an empty `GOROOT` alone, and finds floor through
  your `GOFLAGS` and `go.work` as `go tool` does."

`init`'s files and the ledger do not change, and of the workflows only `proofs.yml` does, in its two
limits (section 7).

## 9. Trials

All by the drafter on linux/amd64, 2026-12-29; `trials.md` has the commands and the outputs. A job
was simulated by a Go of its release first on the `PATH` and `GOTOOLCHAIN=local`.

1. **A tool that a signal ends**, under `go tool`: exit code 0 with go1.26.0 and go1.26.7, and 1
   with go1.27.3, go1.27.4 and go1.27.5, for a kill, a termination and an interrupt.
2. **What a tool sees:** its Go first on the `PATH`; `GOROOT` set only after a switch; `-X:nodwarf5`
   in its version with that experiment.
3. **`go tool -n`** in some twenty forms, with the records of the two floors compared. It failed
   only with no pin, with no toolchain to be had, and with a stale `GOROOT`.
4. **The build record** of floors built for Windows and macOS reads right here, with go1.26.0,
   go1.26.7 and go1.27.5; a program that is not Go's and a text file each give an error.
5. **No marker:** one process and two program files; and an adopter's test that runs floor.
6. **The repositories** of the issue, of the silent passes and of one module, each today and with
   the second floor; go1.26.0; `GOTOOLCHAIN=auto`; subfolders; no network.
7. **No second floor:** no pin seen, `go run`, an installed program, a floor that does not build, a
   file that never gets readable, no toolchain, a broken and a refused `go.mod`, several newer
   modules; the remedies as printed; and a module with no new syntax, today and with D2.
8. **`fix`** by floors of go1.26.7 and go1.27.5: the same bytes. The analysis's `error` in `lint`
   also stopped `fix`, which works today.
9. **Stopped runs:** today, with the second floor in place, and as a child; and 700 runs stopped at
   random moments around the start.
10. **Times.**
11. **gofloor's suite** on the prototype, under both releases: it passes.
12. **An older module beside a newer one**, with a file behind `//go:build go1.27`: its `lint` is
    `ok` today and `FAIL` with the second floor. The same module alone: `PASS` for a floor of
    go1.26.7, `FAIL` for one of go1.27.4, today and with the prototype.
13. **Floors that start together**, right after a change of floor's source: without the second try,
    1 of 120 runs failed with two at once and 9 of 160 with four. With it, none of 900. A file cut
    short, and `DO NOT USE`: the reader's trials (`reader-design.md`, S1 and S2).

## 10. Not in this design

- Issues 12 (a module that could not be downloaded), 17 (`unused` and tag sets), 18 (gofumpt and the
  module's path) and 19 (the output of a test that failed in the measuring run).
- Reading each module with the parser of exactly its own release. A newer parser reads the older
  modules too, as on every machine whose Go is newer today.
- A file behind `//go:build go1.27` in a repository whose modules are all of Go 1.26. A floor built
  by Go 1.26 cannot parse it and says nothing, as today; one built by Go 1.27 judges its
  suppressions (Run, 12). Section 8 has the 0.1 design say so.
- An environment that names another `GOOS` or `GOARCH` while a program `go_<GOOS>_<GOARCH>_exec` is
  on the `PATH`. `go tool -n` then prints that program before the file, floor finds no such file,
  and the run ends in the error of section 2.5.
- What a signal does to a run (D4, issue 20), and the Go commands that a stopped floor leaves behind.

## 11. Turned down

- **A small program that parses, built under each module's toolchain**, as `deadexport`'s is: about
  six times the analysis's prototype in code, every adopter builds it, and it closes `crap` alone
  unless it grows (the analysis, section 3, which also weighs four more forms).
- **A marker variable** (section 2.3), and **a child process on Unix** (section 2.4).
- **Building floor by `go install <package>@<version>`** into gofloor's cache folder, as a tool is
  built: it cannot serve a `replace`, and needs a second set of rules for a file that the Go command
  already keeps.
- **The `go` line in place of the toolchain** (section 1).
- **Stopping the whole run when no second floor can start:** as loud as D2, but it takes the other
  modules' verdicts away.

## 12. Unverified

Run 52664230280 of `proofs`, at `2966ab7`, showed the start in place on macOS, and on Windows what
`go tool -n` prints, the start as a child, its output and its exit code (Read). What is left:

- **macOS:** whether the system lets a program start, and go on, while a second Go command writes
  the same bytes over its file.
- **Windows:** an interrupt in a console, and two floors that start together.
- **A hosted runner:** the time of the second build, with and without a build cache, and setup-go's
  own Go starting the first floor. It needs a repository of mixed releases.
- **The second floor's standard library** is that of the toolchain that the module names, which can
  be an older patch and lack a fix that the first floor's has. Whether an advisory of such a patch
  reaches floor's own code is not checked.
- A toolchain downloaded from the public proxy. A download from a local one worked (Run, 3).
- `go tool -n` of a later Go release. gofloor depends on what it prints, so each new release must
  pass proof 1 before gofloor supports it. The test of section 7 enforces it: it fails when the
  ledger supports a release that no toolchain of the matrix is of. If proof 1 fails, the affected
  modules are `error`, never a pass.
- A cache that `GOCACHEPROG` serves.
- A build cache that cannot keep the file, as a read-only one. Where it holds the record of an
  earlier build and not the file, `go tool -n` prints a path that is not there: floor asks 20 times
  and the message says that another run may be the cause. In the one trial of it, the run ended with
  exit code 2 and the remedy as printed then gave `PASS` (Run, the final reviewer).
