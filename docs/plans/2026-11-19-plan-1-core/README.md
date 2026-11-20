# gofloor plan 1: the core and the checks that need only the Go command — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A working `go tool floor check` for the checks `tidy`, `build` and `test`, on the root
module and its nested modules, with `floor.json`, both profiles, each module's own toolchain, the
output and exit codes of section 7, and the ledger proofs of 9.3 for those three rows.

**Architecture:** `repo` reads the folders and the `go.mod` files with the standard library and
decides each module's toolchain, tag sets, host plan and seed before any Go command runs. `runner`
probes each module's toolchain, fetches its dependencies, runs a list of checks on it and applies
rules 1, 2, 7 and 12 from what each check declares, so plans 2 and 3 add checks without changing
it. `report` turns the results into the text of section 7 and the
exit code; `cmd/floor` wires them and takes the ledger as an argument, so the proofs run in the
test process.

**Tech Stack:** Go, standard library only (`go/build`, `go/build/constraint`, `go/parser`,
`encoding/json`, `crypto/sha256`, `os/exec`, `embed`, `testing`). At run time the Go command, under
the toolchain each module names.

**Spec:** `docs/specs/2026-11-18-gofloor-design.md` at commit `32a2a6f`, approved by the maintainer
on 2026-11-19. Section numbers in this plan are that document's; line numbers are its lines at that
commit. An executor reads the sections a task names before starting the task.

This is plan 1 of the four into which the spec's step "Build 0.1" is split (approved by the
maintainer): 1 the core and `tidy`, `build`, `test`; 2 `compromised`; 3 golangci-lint and
govulncheck, `lint`, `vulnerabilities`, suppressions and `fix`; 4 `init`, gofloor's own CI, the
generated ledger document, the evidence pack, the README and licence, and the job against the live
sources.

## Global Constraints

Every task's requirements include these.

- **Module.** `github.com/nzneit/gofloor`, standard library only: `go.mod` never gets a `require`
  line (4.1). Its `go` line is `go 1.26.0`, the older supported release (4.1, 11.6). Code uses no
  standard-library API newer than Go 1.26; `go vet`'s `stdversion` check reports one.
- **Supported Go releases** are 1.26 and 1.27 (11.6), held in the ledger file (C12).
- **Target** (5, rule 5): analysis runs with `GOOS=linux`, `GOARCH=amd64`, `GOAMD64=v1`,
  `CGO_ENABLED=0`, whatever the host and the environment say.
- **Fixed words.** Check names `tidy`, `compromised`, `build`, `lint`, `vulnerabilities`, `test`, in
  that order (5). Outcomes `ok`, `FAIL`, `gap`, `not run`, `error`, `unverified` (7, rule 1).
  Not-run notes `no packages` (5, rule 7), `the build failed` (5, rule 2) and
  `a compromised dependency` (5, rule 12; C20). The header is
  `floor <version> · profile <profile> · <toolchain> · target linux/amd64` (7), with U+00B7 between
  spaces.
- **Environment of every Go command** (M1). gofloor sets `GOTOOLCHAIN=<toolchain>`, `GOWORK=off`,
  `GOFLAGS=-buildvcs=false`, `GOEXPERIMENT=,` and `GOFIPS140=off` for every Go command it runs, in
  place of the environment's values; of the machine's other settings it honours those for
  fetching. gofloor sets `GOOS` and `GOARCH` to the target only for `go build`, `go vet` and
  `go list`, and to this host's own values for everything else that reads them (`go test`,
  `go env CC`).
- **Writes.** In plan 1 gofloor itself writes one temporary folder per module, outside the
  repository, for the fetch (M2), and removes it; nothing in the repository and no cache folder of
  its own. The Go commands it runs write only Go's own caches (8, "Where gofloor writes").
- **Commands you run.** Never `go env -w`, `go clean -modcache` or `go clean -cache`. Never write in
  the module cache. Never set `GOOS` or `GOARCH` on `go run` or `go test`, and never execute a
  binary built for another system. Run `go test ./...` from the repository root before each
  commit; it must pass with `gofmt -l .` printing nothing and `go vet ./...` clean.
- **No network, nothing installed.** A unit test starts no Go command, or gives it a fake. Tests
  that run the Go command on a fixture run offline with `GOPROXY=off`, under the toolchain that
  `FLOOR_TEST_TOOLCHAIN` names, default the Go running the tests (Task 8). On this machine that is
  go1.27.3; go1.26.0 and go1.27.4 are in the module cache. Never download, or name as a real
  dependency, `github.com/boltdb-go/bolt`.
- **Three systems.** Tests must be able to run on Linux, macOS and Windows (9.4), though only Linux
  runs them now: `filepath` for disk paths, `os.DevNull`, `t.TempDir`, no shell, and every
  `t.Skip` says why.
- **Shells.** A command a person is meant to run behaves the same in bash and fish: no unquoted
  glob, `env NAME=value command` instead of a `NAME=value` prefix, no `$(…)`.
- **Comments.** Each exported name gets the interface comment its task's Interfaces block gives.
- **Commits.** One commit per task, with
  `git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "<one plain sentence>"`.
  No AI attribution of any kind: no `Co-Authored-By` trailer, no "Generated with" line, no session
  link. The repository is local only; nothing is pushed.

## Review Focus

The spec implies these inputs and no other test of this plan exercises them. Each has its test in
the task named.

1. **A module that is one `main` package.** `go build ./...` writes the binary into the module
   folder (cmd/go/internal/work/build.go:477 in go1.27.3); expected: the check writes nothing into
   the repository. Task 9, `TestBuildWritesNothingInTheModule`.
2. **The command run from a subfolder of the module.** Expected: the same verdict, and every
   finding's path relative to the folder it was run in (4.2; 7, rule 3). Task 13,
   `TestRunFromASubfolder`.
3. **`GOOS`, `GOARCH`, `GOAMD64`, `CGO_ENABLED`, `GOTOOLCHAIN`, `GOFLAGS` or `GOEXPERIMENT` set in
   the author's environment or go env file.** Expected: analysis still targets linux/amd64 with cgo
   off, the tests still run on the host, the module's own toolchain is used, and no flag or
   experiment of the author's reaches a Go command. Task 7, `TestEnvironmentOfEachMode` and
   `TestTheFixedEnvironmentMasksTheGoEnvFile`.
4. **A `go.mod` written by hand:** comments, block forms, quoted paths, CRLF line endings, `go 1.27`
   without a patch, `go 1.27rc2`, `toolchain go1.27.3-custom`. Expected: read as the Go command
   reads them, or refused with a message, never a crash. Task 3, `TestParseGoMod`; Task 4,
   `TestChooseToolchain`.
5. **A failure only inside a subtest, or a package that panics in `init` with no test failing.**
   Expected: the output shows Go's own text for that subtest or package, never an empty `FAIL`.
   Task 10, `TestTestSubtestFailure` and `TestTestPackageFailsWithoutATest`.

---

## File Structure

| Path | Responsibility | Task |
| --- | --- | --- |
| `go.mod`, `.gitattributes` | The module; LF line endings in every checkout, so that `tidy` and the seed read the same bytes on Windows | 1 |
| `internal/ledger/ledger.go`, `ledger.json` | The rows this gofloor version ships and the supported Go releases | 1 |
| `internal/settings/settings.go` | `floor.json` and the two profiles, resolved into one policy | 2 |
| `internal/repo/gomod.go` | The `module`, `go`, `toolchain` and `ignore` lines of a `go.mod` | 3 |
| `internal/repo/load.go`, `load_test.go` | The root module, nested modules, skipped folders, each module's Go files; the test helper `writeTree` | 3 |
| `internal/repo/toolchain.go` | Each module's toolchain, and the two refusals | 4 |
| `internal/repo/tags.go`, `experiments.go`, `host.go` | Tag sets, the files no tag set compiles, test tags, the packages a host leaves out; the default experiments; the target and host platforms | 5 |
| `internal/repo/seed.go`, `host.go` | The shuffle seed; where the race detector runs and whether it needs cgo | 6 |
| `internal/tools/gocmd.go` | The Go command under one toolchain in three environments; the probe; the C compiler; the fetch | 7 |
| `internal/floortest/floortest.go` | Test harness: the toolchain under test, fixture copies, the offline environment | 8 |
| `internal/repo/experiments_test.go` | The default experiments against the Go command | 8 |
| `internal/checks/check.go` | `Check`, `Input`, `Shared`, `Result`, `Outcome`, `Group`, `Finding` | 8 |
| `internal/checks/tidy.go`, `build.go`, `gotest.go` | The three checks | 8, 9, 10 |
| `internal/checks/registry.go` | The checks in their order, the ones the ledger enables, named selection | 13 |
| `internal/runner/runner.go` | Toolchains, probes and fetches, the order of checks, rules 1, 2, 7 and 12 | 11 |
| `internal/report/report.go` | The text of section 7 and the exit code of 4.4 | 12 |
| `cmd/floor/main.go`, `run.go`, `run_test.go` | The command `check` and its tests | 13 |
| `cmd/floor/proofs_test.go` | The proofs of 9.3 and the runs on fixtures | 14 |
| `testdata/fixtures/<name>/` | Fixture modules: `clean`, `tidy`, `build-vet`, `build-compile`, `test-race`, `test-fail`, `test-order`, `host-gap`, `nested-floor-json`, `nested` | 8, 9, 10, 13, 14 |
| `internal/checks/testdata/events/*.jsonl`, `internal/report/testdata/*.txt` | Real `go test -json` streams; expected outputs | 10, 12 |

Imports run one way: `ledger`, `settings`, `repo`, `tools` import nothing of gofloor; `checks`
imports `repo`, `tools`, `settings`, `ledger`; `runner` imports `checks`, `repo`, `tools`;
`report` imports `runner`, `checks`, `repo`, `ledger`; `cmd/floor` imports all; `floortest`
imports nothing of gofloor and only tests import it.

## Alternatives considered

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

### internal/ledger

Common case: the report looks up a rule's row to print its reason and fix, and a proof drops one
row to show that the rule alone rejects its fixture.

**A. An embedded data file**

- `func Embedded() *Ledger`
- `func (l *Ledger) Row(rule string) (Row, bool)`
- `func (l *Ledger) Without(rule string) *Ledger`

```
row, ok := l.Row("build")

off := ledger.Embedded().Without("tidy")
```

**B. Rows in Go code** (expected to lose)

- `func Rows() []Row`
- `func Without(rows []Row, rule string) []Row`
- `func Lookup(rows []Row, rule string) (Row, bool)`

```
row, ok := ledger.Lookup(ledger.Rows(), "build")

off := ledger.Without(ledger.Rows(), "tidy")
```

Third design: not needed; A asks no extra code of either caller.

| Criterion | A | B |
| --- | --- | --- |
| Ease of use for the common caller | One lookup; a proof builds its own ledger | One lookup; a proof builds its own slice |
| Interface size | 5 operations | 3 functions |
| Generality | Plan 3's version check and plan 4's document read the same file | Plan 3's version check must parse Go; plan 4's document must run Go |
| Information hidden | The file's format stays inside | The rows' layout stays inside |
| Implementation simplicity | `embed` and `encoding/json` | Simpler: nothing to parse |
| Efficiency | Parsed on each call, three rows | None to parse |

Pick: A.

Losers: B, only because a generated document cannot be compared with rows in code without running
Go, and plan 3's version check would parse Go.

### internal/settings

Common case: the command reads the root module's `floor.json`, or its absence, and gets the
profile's values with any overrides, or one message that says what is wrong.

**A. One call, one resolved policy**

- `func Load(dir string) (Policy, error)`
- `type Policy struct{ Profile string; GraceDays int; Counts string; Reasons map[string]string }`

```
pol, err := settings.Load(root.Dir)

grace := pol.GraceDays
```

**B. The file's shape, merged by the caller** (expected to lose)

- `func Read(dir string) (*File, error)`, `func (f *File) Validate() error`
- `func Profile(name string) Values`

```
f, err := settings.Read(root.Dir)
if err == nil { err = f.Validate() }

v := settings.Profile(f.ProfileName()); if f.Vulnerabilities != nil && f.Vulnerabilities.GraceDays != nil { v.Grace = *f.Vulnerabilities.GraceDays }
```

Third design: not needed; A leaves the caller no merging.

| Criterion | A | B |
| --- | --- | --- |
| Ease of use for the common caller | One call | Three calls and a merge in every caller |
| Interface size | 3 operations, 1 value | 3 operations, the file's types |
| Generality | Plan 2 adds the `compromised` object inside | Plan 2 changes the file type every caller sees |
| Information hidden | Keys, profile values and the reason rule | None of them |
| Implementation simplicity | One validator | Validation split from merging |
| Efficiency | The same | The same |

Pick: A.

Losers: B, because every caller learns the file's shape and redoes the merge.

### internal/repo

Common case: the command finds the modules to check and the toolchain each is checked under;
other callers then ask for a module's tag sets or its seed.

**A. One load, then pure functions**

- `func Load(dir string) (*Repo, error)`
- `func ChooseToolchain(gm GoMod, supported []string) Choice`
- `func DiscoverTags(m *Module, toolchain string) TagPlan`, `func Seed(m *Module) (int64, error)`
- `func PlanHost(m *Module, toolchain string, host Platform, cgo bool) HostPlan`,
  `func BaselineExperiments(toolchain string) []string`

```
r, err := repo.Load(dir)
c := repo.ChooseToolchain(r.Modules[0].GoMod, l.SupportedGoReleases)

tags := repo.DiscoverTags(m, c.Toolchain)

seed, err := repo.Seed(in.Module)
```

**B. Ask the Go command** (expected to lose)

- `func Load(ctx context.Context, g tools.Go, dir string) (*Repo, error)` with `go mod edit -json`
- `func Tags(ctx context.Context, g tools.Go, m *Module) (TagPlan, error)` with `go list -tags`

```
r, err := repo.Load(ctx, g, dir)

tags, err := repo.Tags(ctx, g, m)
```

Third design: not needed; A needs no toolchain, which is what the refusal requires.

| Criterion | A | B |
| --- | --- | --- |
| Ease of use for the common caller | No context, no errors after `Load` | A toolchain and a context for each question |
| Interface size | 10 functions | 2 operations, each with a process behind it |
| Generality | Works before `GOTOOLCHAIN` is set (8, mechanic 2) | Needs a toolchain before the module can be refused |
| Information hidden | Ignore rules, tag kinds, the seed's framing | The same, plus output formats of the Go command |
| Implementation simplicity | `go/build` and `go/build/constraint` do the matching | `go list` hides the `//go:build` expressions |
| Efficiency | File reads only | A process for each module and each tag set |

Pick: A.

Losers: B, because the refusal must come before any toolchain is set, and `go list` does not give
the constraint expressions that rule 3 chooses tag sets from.

### internal/tools

Common case: a check runs one Go command for one module under that module's toolchain, in the
analysis environment or on the host, and gets the exit code and the output.

**A. One value per module, a method per environment**

- `type Go struct{ Dir, Toolchain string; Env []string; Exec ExecFunc }`
- `func (g Go) Plain(ctx, args...) Output`, `Analyse(ctx, args...)`, `OnHost(ctx, cgo, args...)`
- `func (g Go) Probe(ctx) error`, `func (g Go) CCWorks(ctx) bool`, `func (g Go) Fetch(ctx) error`

```
out := in.Go.Analyse(ctx, "vet", "./...")

out := in.Go.OnHost(ctx, cgo, "test", "-json", "-shuffle=42", "./...")
```

**B. One function with an option bag** (expected to lose)

- `func RunGo(ctx context.Context, o Options, args ...string) Output`
- `type Options struct{ Dir, Toolchain string; Env []string; GOOS, GOARCH string; CGO *bool }`

```
off := false
out := tools.RunGo(ctx, tools.Options{Dir: m.Dir, Toolchain: tc, Env: env, GOOS: "linux", GOARCH: "amd64", CGO: &off}, "vet", "./...")
```

Third design: not needed; A leaves each caller one argument that varies.

| Criterion | A | B |
| --- | --- | --- |
| Ease of use for the common caller | One call naming the environment | Every call restates the target |
| Interface size | 6 methods | 1 function, 7 options |
| Generality | Plan 3 runs its tools with the same environments | The same, by copying options |
| Information hidden | The variables each environment sets | None |
| Implementation simplicity | One environment builder | One builder, more ways to misuse it |
| Efficiency | The same | The same |

Pick: A.

Losers: B, because a caller can forget `CGO_ENABLED=0` or the target, which rule 5 forbids.

### internal/checks

Common case: the runner runs each check on a module and gets its outcome, its summary note and its
findings.

**A. Checks as values that declare relations**

- `type Check struct{ Name string; NeedsPackages, NeedsDependencies bool; After []string; StopNote string; Run func(context.Context, Input) Result }`
- `func All() []Check`, `func Enabled(l *ledger.Ledger) []Check`, `func Select(enabled []Check, names []string) ([]Check, error)`

```
sel, err := checks.Select(checks.Enabled(l), names)

r := c.Run(ctx, in)
```

**B. An interface, relations in the runner** (expected to lose)

- `type Check interface{ Name() string; Run(context.Context, Input) Result }`
- `var stops = map[string][]string{"lint": {"build"}, "test": {"compromised", "build"}}` in the runner

```
func (tidy) Name() string { return "tidy" }

stops["test"] = []string{"compromised", "build"}
```

Third design: not needed; A puts all that a check is in one place.

| Criterion | A | B |
| --- | --- | --- |
| Ease of use for the common caller | One field read per question | A method call plus a runner table |
| Interface size | 1 type, 3 functions | 1 interface, a table in another package |
| Generality | Plans 2 and 3 add a value to `All` | Plans 2 and 3 change the runner's table |
| Information hidden | A check's relations stay with it | Split across two packages |
| Implementation simplicity | A struct literal per check | A type and two methods per check |
| Efficiency | The same | The same |

Pick: A.

Losers: B, because each new check would change the runner, which this plan must avoid.

### internal/runner

Common case: the command runs the selected checks on every module in order and gets each check's
result, where a failed build or a failed `compromised` keeps later checks from running.

**A. One function over what the checks declare**

- `func Run(ctx context.Context, in Input) Results`
- `type Input struct{ Repo *repo.Repo; Checks []checks.Check; Shared checks.Shared; Supported []string; Now func() time.Time }`

```
res := runner.Run(ctx, runner.Input{Repo: r, Checks: sel, Shared: sh, Supported: l.SupportedGoReleases})
```

**B. The loop in the command** (expected to lose)

- `func run(...)` in `cmd/floor` with `if res["build"].Outcome == checks.Fail { ... }`

```
for _, c := range sel {
	if c.Name == "test" && (res["build"].Outcome == checks.Fail || res["compromised"].Outcome == checks.Fail) { ... }
}
```

Third design: not needed; A is one call.

| Criterion | A | B |
| --- | --- | --- |
| Ease of use for the common caller | One call | The whole loop in the caller |
| Interface size | 1 function, 4 types | None, but the rules are spread in code |
| Generality | Any check list, stand-ins included | Changes with every check |
| Information hidden | Order, stops, refusals, probes, fetches | None |
| Implementation simplicity | One loop over declarations | Special cases per check |
| Efficiency | The same | The same |

Pick: A.

Losers: B, because rules 2 and 12 could not be proven with stand-in checks and every plan would edit
the loop.

### internal/floortest

Common case: a proof copies a fixture, runs `floor check` in it offline with a chosen ledger, and
reads the exit code and the output.

**A. Fixture copies and an in-process run**

- `func Fixture(t testing.TB, name string) string`, `func Env(t testing.TB, set ...string) []string`
- `func Toolchain(t testing.TB) string`
- `cmd/floor`'s tests call `run` with the ledger as an argument

```
dir := floortest.Fixture(t, "build-vet")

code, out := runFloor(t, dir, ledger.Embedded().Without("build"), floortest.Env(t), "check")
```

**B. A built binary with a row switch** (expected to lose)

- `func Binary(t testing.TB) string`
- `FLOOR_LEDGER_OFF=<rule>`, read by the command only when it is built with a test-only build tag

```
cmd := exec.Command(floortest.Binary(t), "check")
cmd.Env = append(env, "FLOOR_LEDGER_OFF=build")
```

Third design: not needed; A needs neither a build step nor a switch.

| Criterion | A | B |
| --- | --- | --- |
| Ease of use for the common caller | Two calls | A build step and an environment |
| Interface size | 5 functions | 1 function and a switch behind a build tag |
| Generality | Every package's tests use the same copies | The same |
| Information hidden | The toolchain line, the offline settings | The same |
| Implementation simplicity | No build in tests | A build in `TestMain` |
| Efficiency | No process per run of `floor` | One more process per run |

Pick: A.

Losers: B, because it needs a build step in `TestMain` and a process for each run; its switch could
be kept out of the shipped binary by a build tag, but at the price of testing a binary that is not
the shipped one.

## Deferred to later plans

Every requirement of sections 4 to 8 that plan 1 does not build, with the plan that owns it.

| Spec | Requirement | Owner | Seam in plan 1 |
| --- | --- | --- | --- |
| 4.1 | A pinnable release: tag, publication, `go get -tool` from the network | Spec step 3 (maintainer) | `go.mod` has no `require` and `go 1.26.0` |
| 4.2 | `fix` | Plan 3 | Adds a `Fix` field to `checks.Check`; unknown command until then (C14) |
| 4.2 | `init [--profile strict]` | Plan 4 | Unknown command until then |
| 4.2 | Named `compromised`, `lint`, `vulnerabilities`; a named `test` running `compromised` | Plans 2, 3 | Register in `checks.All`; `test.After` already names `compromised` |
| 4.4 | Exit 2 for a tool that cannot be had or built, the vulnerability database, the OSV archive, `allow_unverified` | Plans 2, 3 | `checks.Result` outcomes; `report.ExitCode` already counts them |
| 4.4 | README: a CI system that does not set `CI` must set it | Plan 4 | |
| 4.5 | Lint configuration and tool versions inside the tool | Plan 3 | Ledger rows gain `version`, `toolchain`, settings |
| 5 | `compromised` (all of 6.4) | Plan 2 | Registered between `tidy` and `build`, `StopNote` for rule 12 |
| 5 | `lint`, `vulnerabilities`, each run per tag set; tests behind tags linted (rule 4) | Plan 3 | `checks.Input.Tags`; `After: build`; both declare `NeedsPackages` and `NeedsDependencies` (M2) |
| 5, rule 8 | golangci-lint's `govet` switched off | Plan 3 | `build` runs `go vet` (plan 1) |
| 5, rule 9 | Formatting labelled within `lint` | Plan 3 | |
| 5, rule 10 | Built tools that crash or print unreadable output | Plan 3 | Same `error` outcome as the Go command |
| 5, rule 12 | The `compromised` failure itself, its message for code that already ran | Plan 2 | The runner's stop is built and proven here |
| 5.1 | The advisory-data gap (Go database, OSV archive) | Plans 2, 3 | `Result.Gap` |
| 6.1 | Applying grace and "what counts" | Plan 3 | Parsed into `settings.Policy` here |
| 6.1 | The scheduled scan, the third dial | Plan 4 | |
| 6.2 | All of it, with the clock and the version-date lookup (8, mechanic 4) | Plan 3 | Added to `checks.Shared` |
| 6.3 | The `compromised` object | Plan 2 | One more entry in `settings`' object list, one field in `Policy` (Task 2) |
| 6.4 | All of it; the test cache folder and how it is named (9.3) | Plan 2 | `checks.Shared` gains the cache folder |
| 6.4, 7 | `unverified` set by `compromised`: the struct for its entry and `Result`'s field for it, the heading `Not verified, allowed by floor.json` with its entries, the expected output `unverified.txt` (spec lines 937 to 944, as 976 to 991 show it), `TestTheSettingOnRun`, and the `unverified` half of `TestHeadingsWithSeveralModules` | Plan 2 | The outcome `checks.Unverified`, its word, its summary line, the `; unverified: <checks>` end of `Result:` and the exit code rule, with their test rows; plan 2 adds the heading between `Not verified on this host` and the end |
| 6.4 | `go mod edit -json` runs in `Plain`, so that a `-droprequire` in the author's `GOFLAGS` cannot hide a dependency | Plan 2 | `tools.Go.Plain` |
| 6.4, 9.3 | A fixture that reads a module proxy folder needs a module cache of its own: that rules out a cached toolchain other than the running Go, and leaves read-only folders that `t.TempDir` cannot remove | Plan 2 | `TestFetchWithTheGoCommand` uses the running Go for that reason |
| 7, rule 2 | The line `compromised: held up by the OSV archive ...`; the line that the setting was not needed | Plan 2 | Two fields of `checks.Result`, two rules in `report` |
| 7, rule 5 | Messages of `compromised` and `vulnerabilities` | Plans 2, 3 | `Result.Text` and `Result.Groups` |
| 7, rules 6, 7 | Suppressions, their count line, a suppression that matches nothing. Plan 3 counts suppressions on every run of `check`, whatever checks are named, removes the nil case, and adds the line to `two-modules.txt` | Plan 3 | `report.Input.Suppressions` (nil omits the line, M9) |
| 7 | Examples 1 and 3 as real runs | Plans 3, 2 | `report` reproduces example 2 from stand-ins |
| 8, part `tools` | Building pinned tools (mechanic 1), their build toolchain without `+auto` (mechanic 2) | Plan 3 | `tools` package exists |
| 8 | The built tools run with the same fixed variables as the Go command (M1); what golangci-lint's target governs is checked there (golangci-lint takes the `toolchain` line as its target when there is one; spec lines 1084 to 1086, 1102 to 1104) | Plan 3 | `tools.Go`'s environment builder |
| 8, mechanic 2 | The test that golangci-lint's target equals `GOTOOLCHAIN` | Plan 3 | Task 7's test compares with the Go command's choice |
| 8, mechanic 3 | The assembled lint configuration, path mode (14, point 7) | Plan 3 | |
| 8, part `scaffold` | `init` and its files (section 10) | Plan 4 | |
| 8 | Writes into the user's cache folder | Plans 2, 3 | |
| 9.2 | Rows of `compromised`, `lint`, `vulnerabilities`; the toolchain-equals-module-file test | Plans 2, 3 | Row fields reserved |
| 9.2 | The generated ledger document and its test; row evidence | Plan 4 | Rows carry no evidence yet (C8) |
| 9.3 | Fixed advisory database, fixed clock, fixed archive, provoked network gaps | Plans 2, 3 | |
| 9.3 | The host gap provoked on macOS and Windows, the race gap on Windows | Plan 4 runs it on macOS and Windows | The fixture `host-gap` (Task 10) and `TestTheHostGapIsNamed` (Task 14), which skips on Linux |
| 9.4 | The six CI jobs; gofloor's own `check` under `strict` | Plan 4 | Tests written portable |
| 4.4, 8 | The README says which variables gofloor ignores (M1), and that nested modules are checked without the repository's `go.work` | Plan 4 | |
| 14, points 6, 7, 13 | Suppressions under tag sets, lint paths, two runs building one tool | Plan 3 | |
| 14, points 8, 9, 20 | The archive's refresh, the fixture's module proxy, `replace` | Plan 2 | |
| 14, points 1–4, 10, 14, 16, 17 | Dependabot, the canary, the live job, the evidence pack, the README | Plan 4 | |

## Decisions that need the maintainer's word

Each is a place where plan 1 builds something the spec did not say, or said otherwise. Each says
what the plan builds, why, the alternative, and the spec lines. Tasks cite them as M1 to M9. The
spec lines here and in the sections below are those of the spec at `32a2a6f`, as it was when this
plan was written.

**Confirmed by the maintainer on 2026-11-20: M1 to M9, as built.** The maintainer took the
controller's recommendation on each. The spec states them since that day; the wording is under
"Spec wording this plan assumes". M9 changes no spec text: the suppressions line is printed from
plan 3 on. Two costs were named before the confirmation:

- By M1 a repository that builds only through a workspace file (`go.work`) does not pass `build`,
  because each module is checked alone. The spec did not mention workspaces before.
- By M6 a module whose files all import `"C"` passes, with its tests `not run`.

Two things were found while the spec was amended, and the maintainer was told them after the
confirmation:

- M8 makes an exception to the spec's rule that exit code 2 is given only when nothing is known to
  be wrong with the code. The exception is written into section 4.4. If the maintainer prefers the
  rule whole, M8's alternative (a `FAIL`) restores it.
- Through `go tool`, M8 concerns nested modules only: a root module whose `go.mod` cannot be
  parsed stops in the Go command, with exit code 1 and no `Result:` line, before gofloor starts
  (tried on 2026-11-20 with go1.27.3 on Linux).

A flaw in M3's clause was found on 2026-11-20 and is not decided (spec section 14, point 21; the
last group of "Changes made while the plan was executed").

- **M1. The author's Go environment.** Every Go command gofloor runs, in every mode, the probe and
  `go env CC` included, gets `GOTOOLCHAIN=<toolchain>`, `GOWORK=off`, `GOFLAGS=-buildvcs=false`,
  `GOEXPERIMENT=,` and `GOFIPS140=off`, each in place of whatever the environment holds. Analysis
  adds `GOOS=linux`, `GOARCH=amd64`, `GOAMD64=v1`, `CGO_ENABLED=0`; the test run adds the host's
  `GOOS` and `GOARCH` and `CGO_ENABLED` 0 or 1. Everything else passes through. Why: a value that
  is not empty takes the place of both the environment's value and the go env file's, which an
  empty value does not; commands that do not define `-buildvcs` ignore it, and `go build` then
  never runs git; `GOEXPERIMENT=,` keeps the toolchain's default experiments (tried on
  2026-11-19). An author's `GOFLAGS=-run=^$` would otherwise make a failing test pass, and
  `-tags`, `-race` or `-mod=mod` would change what is analysed or let a build write `go.mod`. Its
  costs: the author's `GOFLAGS` is ignored whole, `-modcacherw` and `-mod` included (a module with
  a `vendor` folder keeps the Go command's default); a module that gofloor's commands fetch gets
  read-only folders in the module cache; code that builds only with a `GOEXPERIMENT` set does not
  pass `build`. The alternatives: pass `GOFLAGS` through, or refuse a `GOFLAGS` that is not empty
  (exit 2). Spec lines 145 to 148 (the settings gofloor honours are those for fetching), 387 to
  390 (rule 5), 1142.
- **M2. The fetch before the checks.** After the probes and before the first check, gofloor runs
  `go mod download` for each module not stopped, reading a copy of `go.mod` and `go.sum` in a
  temporary folder outside the repository, which it removes (`tools.Go.Fetch`). When the fetch
  fails, each check of that module that declares `NeedsDependencies` (`tidy`, `build`, `test`) is
  `error` with the note `dependencies could not be fetched`; the module's other checks run. Why: a
  dependency that cannot be fetched otherwise shows as a position line, so `build` would report a
  fetch failure as a FAIL of the code; and plain `go mod download` writes `go.sum` in the module's
  folder (tried on 2026-11-19). The spec has no such mechanic. If the maintainer turns it down,
  delete `Fetch`, the runner's fetch pass, `NeedsDependencies` and their tests, and name the limit
  in the README: a dependency that cannot be fetched is reported as a `build` failure. Spec
  section 8 (lines 1055 to 1145), 4.4's code-2 row (line 317).
- **M3. The host gap, and what `test` reports.** Before the run, `repo.PlanHost` judges each file
  for the host with no tags. With no package for the host and none left out, `test` is `not run`,
  `no packages`; with none for the host and some left out, it is a gap and no command runs.
  Otherwise the tests run, and the packages that build for the target and not for the host, plus
  those that fail to build on a host that is not the target, are the host gap: `the code does not
  build for this host (<host>), so the tests of <n> package(s) did not run`. Packages that build
  still count, and a failure among them is FAIL; the gap is kept whatever the outcome. Why: `./...`
  silently leaves out a package the host's build excludes, and with every package left out
  `go test` exits 1 with `no packages to test` (tried on 2026-11-19). This widens 5.1's host gap
  to a run in which some packages do build. The alternative: the gap only when no package builds,
  which leaves the others' silence unnamed. Spec lines 394 to 398 (rule 6), 466 (5.1), 1221 to
  1222 (9.3).
- **M4. The second refusal speaks to the owners.** Exit code 2 stays, as the maintainer chose. The
  texts: `The toolchain line go1.27.3 is older than the go line 1.27.4. For this repository's
  owners: remove the toolchain line, or raise it to go1.27.4 or later.` and `The toolchain line
  reads default. For this repository's owners: remove it, or write toolchain go1.26.0 or later.`
  (the version of the go line, with `.0` for a go line without a patch number). Why: code 2 tells
  the author not to change code, so the remedy is addressed to the owners, as 6.4 does. The
  alternative: exit code 1 for the second kind, since `go tool floor fix` removes
  `toolchain default`. Spec lines 319 to 322, 1089 to 1092, 1363 to 1364.
- **M5. Tags left out of discovery, and the tags the Go command sets.** `ignore` and `tools` are
  left out: both mean "never build this file" by custom, so a file behind either is judged false
  and counted as not compiled. `tools` joins because discovering it makes `build` fail on every
  classic `tools.go` that imports a `main` package (tried on 2026-11-19). The tags the Go command
  sets are not discovered either: `<arch>.<feature>`, `gc`, `gccgo`, `race`, `msan`, `asan`,
  `goexperiment.*`, `boringcrypto`. For the target, `gc` and `amd64.v1` hold, and
  `goexperiment.<name>` holds when `<name>` is a default experiment of the toolchain's release
  (`repo.BaselineExperiments`, checked against the Go command by a test); the others do not. Why:
  `-tags race` sets the tag without the race mode, and a default experiment's tag is set by every
  build. The alternative: discover `tools` too, which fails `build` on such modules. Spec lines
  373 to 384 (rule 3), 1584 to 1586 (14, point 5).
- **M6. "No packages" is decided per tag set.** A module has no packages when no tag set compiles
  any of its files, test files included, for the target, which is what the Go command itself
  reports (`go vet` and `go test` exit 1 with `no packages to vet` and `no packages to test`;
  tried on 2026-11-19). `TagPlan.Sets` holds only the sets under which some file compiles. `build`
  decides it itself, so that the count of files not compiled stays on its line; `test` declares
  `NeedsPackages`. If the Go command still answers `no packages to ...`, that stays "could not
  run": gofloor and the Go command then disagree, which must be loud. A limit: a module whose files
  all import `"C"` has no packages for the target, so its tests do not run either; cgo is taken up
  after 0.1 (spec section 15). The alternative: decide by file names alone, which gives `error`
  for a module whose files all sit behind a tag. Spec lines 407 to 409 (rule 7).
- **M7. What counts as a `build` finding.** A command of `build` that exits 1 is FAIL for four
  shapes: a position line, a `<file>.go: <message>` line (a malformed build line, reported at
  line 0), an import cycle, and `found packages ...` (two packages in one folder). A compile-stage
  defect in any other shape is reported as could not run, with the Go command's output; so is a
  `go:` line. Discovery takes a file whose build line cannot be parsed as compiling with no tags,
  so that `build` always runs on it; `go build` reports it and `build` fails. `tidy` is FAIL only
  for exit 1 with a diff, and `test` only for failures it can name (M3); anything else could not
  run.
  Why: rule 10, a crash is never a pass, and nothing gofloor does not know is read as a defect.
  The alternative: any exit 1 of `go build` is FAIL, which reads a broken toolchain as broken
  code. Spec lines 414 to 415 (rule 10), 1039 (section 7, rule 5).
- **M8. A `go.mod` that cannot be parsed gives exit code 2.** The parser refuses what the Go
  command also refuses (a repeated line, an open block, an open quote); every check of that module
  is `error` with the note `go.mod cannot be read`. Why: gofloor cannot choose a toolchain for it.
  The alternative: a `FAIL` of the module's first check carrying the parser's message, since the
  defect is in the code and exit 2 tells the author not to change code. Spec lines 319 to 322,
  1363 to 1364.
- **M9. No suppressions line until plan 3.** It needs a count, which plan 3 makes; printing 0
  uncounted would be false. `report` prints it when given a count. This departs from spec lines
  1046 to 1047 ("every run prints the number of suppressions") until plan 3, which counts on every
  run of `check` (Deferred). The alternative: print `Suppressions in this repo: 0` from plan 1 on,
  as the spec's examples show, though nothing was counted.

## Choices the plan makes

Places where the spec leaves the choice to the plan. Tasks cite them as C1 to C20.

- **C1. One reason per object** (14, point 12; spec line 1636). One `reason` covers every looser
  value in its object, and the error names each looser value.
- **C2. A skip needs no reason** (14, point 18; spec lines 1672 to 1676). Plan 1 lists each skip in
  one line.
- **C3. The seed's framing** (5, rule 11; spec lines 416 to 421). Per file in sorted path order:
  path length (8 bytes, big-endian), path, content length (8 bytes), content. Seed = the first 8
  digest bytes, big-endian, shifted right by 1.
- **C4. The seed covers the harness's toolchain line** (spec lines 416 to 421, 1230 to 1231). The
  harness writes the job's toolchain into `go.mod`, so a fixture's test order differs between jobs;
  no fixture may depend on one order (the order fixture fails under any order but one of 40,320).
- **C5. Only a checked nested module's `floor.json` is refused** (spec lines 404 to 410, 1236). One
  in a skipped folder is not read, since rule 7 does not search those folders and gofloor's own
  fixtures hold `floor.json` files.
- **C6. Errors that stop the run** (spec lines 871, 1018): invalid settings, a nested `floor.json`,
  no `go.mod` above the run folder, a folder that cannot be read. They print the header with what
  is known, a blank line and `Result: ERROR (<cause>)`; invalid settings leave the profile out.
- **C7. A runner package**, which section 8 does not list (spec lines 1057 to 1065). Each check
  declares `After`, `NeedsPackages`, `NeedsDependencies` and `StopNote`; a check is registered only
  when the ledger has its row, and `TestEveryCheckHasItsRow` proves each check of `All` has one.
- **C8. One row per check and its fixtures** (spec lines 1183 to 1184, 1196 to 1199, 1247 to 1248).
  `build`'s fixture is a `copylocks` vet defect, which `go test`'s vet subset skips, so proof 2
  holds; `test`'s is a data race. Proof 1 alone also runs on a compile error, a failing test and
  an order-dependent test, kept in the proof test's own table. Evidence: plan 4.
- **C9. No binary is written** (spec line 1142). `build` runs `go build -o <os.DevNull> ./...`.
- **C10. A working C compiler** (spec lines 396 to 398): the words of `go env CC`, split as the Go
  command splits them, run with `--version`, exit 0 within 30 s. Cheap, and `CC=<missing>`
  provokes the race gap, as 9.3 asks.
- **C11. Toolchain forms** (8, mechanic 2; 14, point 11; spec lines 1076 to 1078, 1621 to 1625).
  `go 1.N` means go1.N.0. A `go` line that is not `1.N` or `1.N.P`, a `toolchain` line that is
  neither `go1.N.P` nor `default`, or no `go` line is a refusal of the first kind;
  `toolchain default` is one of the second kind (M4). When both kinds apply, both causes print.
  Every module not refused is probed before the first check.
- **C12. Supported releases live in the ledger file** (spec lines 1416 to 1417),
  `"supported_go_releases": ["1.26", "1.27"]`, since they change with each release, like tool
  versions.
- **C13. Output that section 7 does not show** (spec lines 996 to 1022). Module headings `.` and
  `<path>`, plus ` · <toolchain>` when it differs from the root's; detail headings
  `<check> · <path>` with several modules; `0.0 s` for a check that did not run; a
  `Skipped folders` section before the gap headings; the notes of `tidy`, `build`, `test`; each
  check named once in `Result:`; the reproduce command as `env GOTOOLCHAIN=… CGO_ENABLED=… go test
  …` (Git Bash or WSL on Windows); paths with the host's separator; all text written when the run
  ends.
- **C14. Unknown command** (spec lines 288 to 293). `fix`, `init`, any other word or none prints
  the usage line, the valid checks and `Result: ERROR (<cause>)`, exit 2, until plans 3 and 4.
- **C15. The harness** (spec lines 1197 to 1198, 1229 to 1231, 2105 to 2108). `floor` runs in the
  test process with the ledger as an argument; the shipped command has no switch for rows.
  `FLOOR_TEST_TOOLCHAIN` names the toolchain under test (default: the Go running the tests); the
  harness writes it as the `toolchain` line of each `go.mod` in a fixture copy, except where it
  equals the `go` line, which `go mod tidy` would remove, and runs offline.
- **C16. Module order:** the root module first, then nested modules by path.
- **C17. CI** is `CI` equal to `true`, exactly (4.4; spec lines 332 to 333).
- **C18. Strict JSON in `floor.json`** (spec line 566): duplicate keys, `null` values, a `reason`
  that is not a string, a `reason` beside no looser value whatever its text, and text after the
  object are exit code 2, so that a typing error is not read as a default.
- **C19. "A folder with Go files"** (spec lines 405 to 406). Plan 1 counts any `.go` file in the
  folder's tree outside a nested module.
- **C20. Rule 12's note is `a compromised dependency`**, as spec line 423 quotes it; 7.1 (lines
  1000 to 1001) paraphrases all three causes of `not run`.

## Spec wording this plan assumes

One line per change, with the spec lines and the exact words. The maintainer agreed to all 22 on
2026-11-20, and the spec holds each since that day. The list below is kept as it was written, as
the record of what the plan assumed. Where the spec's words differ from it, the spec's hold.
Apart from a pointer to another section here and there, they differ in these lines, most because
a reader who checked the amended spec against the code found the words below false or incomplete
in a case:

- Line 12 is an unnumbered paragraph after the mechanics, so that no mechanic is renumbered, and
  one more sentence names what follows from it: a `go.work` file is not used, the author's
  `GOFLAGS` is ignored whole, and code that builds only with an experiment set does not pass
  `build`.
- Line 13 has one more sentence: a module whose files all import `"C"` has no packages for the
  target, and its tests do not run either.
- Line 15 says "a package of the module", excepts the build of a package outside the module
  (E21), and adds that `test` is `not run`, `no packages` when no package builds on the host with
  none of the discovered tags and none is left out.
- Line 16 is the second paragraph of mechanic 2. The fetch runs only when a check of the run needs
  the dependencies (E15). The checks that wait for it are "`tidy`, `build` and `test` among them",
  since later plans add checks that need the dependencies; they could not run "also in a module
  with no packages", and `compromised` runs.
- Line 18 says "in the system's temporary folder", and that this folder can lie inside the
  repository.
- Line 20 adds "unless another tag set gave a finding; that output is then shown beside the
  findings" (E12).
- Line 21 has the exception named under M8 above.
- Lines 2, 3 and 10 say the same in other words, fitted to their places.

1. Line 1018 (C6): "Invalid settings print only the header, without the profile, and
   `Result: ERROR (<the cause>)`."
2. Lines 409 to 410 (C5): "...one in a nested module that gofloor checks is exit code 2; a folder
   rule 7 does not search is not read."
3. Line 374 (M5): "takes the tags that the Go command does not set itself".
4. Lines 416 to 421 (C4): "The seed covers `go.mod` as checked, so a toolchain line written by the
   harness changes it."
5. Lines 1229 to 1231 (C15): "...unless it equals the fixture's `go` line, which `go mod tidy`
   removes."
6. Line 996 (C13): "A check that did not run shows `0.0 s`."
7. Lines 1006 to 1013 (C13): "With several modules, the `Result:` line names each check once."
8. Lines 1621 to 1625 (C11): "A `go` line other than `1.N` or `1.N.P`, and a `toolchain` line
   other than `go1.N.P` or `default`, are refused as a release not proven."
9. Lines 1183 to 1184 (C8): "A row's fixture is its proof-2 fixture; the row's other fixtures are
   proven by proof 1."
10. Lines 405 to 406 (C19): "...each such folder whose tree holds a Go file outside a nested
    module".
11. Lines 1233 to 1234 (9.4): "...a fixture that proves a refusal of section 14, point 11 or of
    section 8, mechanic 2 keeps its own lines."
12. Section 8, after mechanic 5 (M1): "Every Go command gofloor runs gets `GOTOOLCHAIN`,
    `GOWORK=off`, `GOFLAGS=-buildvcs=false`, `GOEXPERIMENT=,` and `GOFIPS140=off` in place of the
    environment's values; analysis also gets `GOOS=linux`, `GOARCH=amd64`, `GOAMD64=v1` and
    `CGO_ENABLED=0`, and the test run the host's `GOOS` and `GOARCH` and its own `CGO_ENABLED`.
    Every other variable of the environment passes through unchanged; of the machine's settings,
    those that gofloor relies on are the ones for fetching: the proxy, the checksum database and
    the private-module settings."
13. Lines 407 to 409, rule 7 (M6): "A module with no Go packages, one in which no tag set compiles
    any of its files for the target, gets `tidy` and `compromised` only".
14. Line 466, 5.1 (M3): "Some packages, or all, do not build for this host and the host is not a
    target, so their tests did not run."
15. Lines 394 to 395, rule 6 (M3): "Tests run on the host for the packages that build there. The
    packages that build for the target and not for the host are a named gap, and so is a package
    that fails to build on a host that is not the target."
16. Section 8, a new mechanic after mechanic 2 (M2): "Before the first check, gofloor fetches each
    module's dependencies with `go mod download`, reading a copy of `go.mod` and `go.sum` in a
    temporary folder so that nothing is written in the module. When the fetch fails, the checks
    that need the dependencies (`tidy`, `build`, `test`) could not run; the others run."
17. Line 317, 4.4's code-2 row (M2): add "a module's dependencies could not be fetched".
18. Line 1142, "Where gofloor writes" (M2): "...and a temporary folder for each module's fetch,
    outside the repository, removed after it".
19. Lines 1090 to 1092, mechanic 2 (M4): "...and for the second, addressed to the repository's
    owners, that the `toolchain` line is to be removed or raised."
20. Lines 414 to 415, rule 10 (M7): "A failure of `build` is a finding when the Go command prints it
    at a file position, as a malformed build line, as an import cycle or as two packages in one
    folder; any other output of a failed build is a check that could not run."
21. Line 317, 4.4's code-2 row (M8): add "a module's `go.mod` cannot be read".
22. Lines 383 to 384, and 14, point 5 (spec lines 1584 to 1586) (M5): "The tags `ignore` and
    `tools`, which by custom mean "never build this file", are not discovered; a file behind either
    is judged false and counted on the `build` line."

## Changes made while the plan was executed

Plan 1 was executed on 2026-11-19, task by task, each task reviewed before the next began. The
controller of that run ruled on the points below, where a review or a trial showed that the
plan's text was wrong, silent or unsafe. Where a task file and this section differ, this section
and the code hold; the task files are left as they were written. E-numbers are cited nowhere
else.

The maintainer confirmed E1 to E19 and E21 to E23 on 2026-11-20, on the controller's
recommendation. The spec states those that change what it says: E2, E3, E5, E10, E12 to E16, E18,
E19 and E21 to E23. The others are matters of the code and its tests, and the spec is silent at
their level. E20 is withdrawn: later on 2026-11-20 the maintainer chose a second test run in its
place (spec section 5, rule 13, and the end of section 2), which plan 1b builds
(`docs/plans/2026-11-20-plan-1b-left-out-tests.md`). Until plan 1b is built, the code has E20's
gap and not what the spec says. The groups at the end of this section are still for the
maintainer to decide, apart from the points marked as settled.

**Texts and rules that changed**

- **E1 (Task 10, plan defect).** The canned `go test -json` streams ended each `Time` value in an
  escaped quote, so no line parsed. Corrected in the task file itself (`4f71284`).
- **E2 (Task 2).** A `floor.json` that is a symbolic link to a missing file is `floor.json: cannot
  read: ...`, not "no floor.json". A mistake is never read as a default.
- **E3 (Task 3; C6).** A folder that cannot be read inside a skipped folder does not stop the run.
  It is listed as its own skip line, `Skip{its path, false, why}`, with `why` the skipped folder's
  reason (or `it is inside <F>, which is not searched`) followed by `, and it cannot be read`. A
  folder gofloor searches that cannot be read still stops the run. The Go command never opens the
  first kind (a container's data folder at mode 0700 is the likely case).
- **E4 (Task 3).** For a `go.mod` that cannot be parsed, `GoModErr` is the parser's own error
  (`line N: ...`) without the file's path, since the output names the module already.
- **E5 (Task 4; M4, C11).** With a go line that is missing or cannot be read, the toolchain line is
  still judged: `default` gives `The toolchain line reads default. For this repository's owners:
  remove it.` (a new fixed text), a `go1.N.P` line of a release not supported gives the first-kind
  sentence, and no "older than the go line" comparison is made. The owners see every cause in one
  run.
- **E6 (Task 5).** A leading byte order mark is dropped before a file's build line is read, and a
  file counts as cgo only when its imports parse, both as go/build does.
- **E7 (Tasks 7, 8).** `tools.Output` gains `Printed() []string`: what the program printed as
  lines, standard error first, without the empty lines at the end of either. `tools.failure`,
  `checks.couldNotRun` and tidy's lines use it.
- **E8 (Task 8).** `couldNotRun` writes `<command> could not start or was stopped: <err>` for Code
  -1, since a signal that stops a started program gives -1 too.
- **E9 (Task 8; C15).** `floortest.Env` also drops `GOPRIVATE` and `GONOPROXY`, which send a
  matching module path to version control despite `GOPROXY=off`.
- **E10 (Task 8).** `tidy` is FAIL only when the diff's first line is exactly `diff current/go.mod
  tidy/go.mod` or `diff current/go.sum tidy/go.sum`; any other header is could not run.
- **E11 (Task 9 on; C15).** A test that writes a `go.mod` with a toolchain line writes it only when
  it differs from the go line. The whole suite is run under go1.27.3 and with
  `FLOOR_TEST_TOOLCHAIN=go1.26.0` before every commit.
- **E12 (Task 9; M7).** `build` reads an import cycle that a test file closes (`: import cycle not
  allowed in test`) as FAIL. A malformed build line, which the Go command names by base name only,
  is a finding at line 0 when exactly one file of the module has that name; otherwise the line is
  shown as printed and counts once. A position line that says `internal compiler error` or `too
  many errors` is not a finding. A command of another tag set that could not run is shown beside
  the findings.
- **E13 (Task 10; M3).** When `repo.Seed` fails, `test` starts no `go test` and is `error` with
  `the shuffle seed could not be computed: <err>`. On the target host the host gap's number is
  `len(hp.Left)`; elsewhere it is that plus the packages that failed to build.
- **E14 (Task 10).** Under a failed package the output of each test that was still running when
  the binary died is kept (a timeout, `log.Fatal`, a panic on another goroutine). A run with Code
  -1 is judged before its stream is read. A line with an empty `Action` is not a test event. The
  folder of the `cd` part of `Reproduce:` is put in single quotes when it holds anything but
  letters, digits, `/`, `.`, `_` and `-`. Two more real streams: `died.jsonl`, `sharedbuild.jsonl`.
- **E15 (Task 11; M2).** The fetch runs only when a check of the run declares `NeedsDependencies`.
  A stopped module carries an explicit flag.
- **E16 (Task 12; C13).** Module headings, skip paths and their reasons print as slash paths on
  every host; only a finding's path and the `cd` of `Reproduce:` use the host's separator. Each
  leading tab of a later message line prints as two spaces. An empty line prints as an empty
  line. With several modules, a section of the root module is headed `<check> · .` and its gap
  line reads `  .: <check>: <gap>`.
- **E17 (Task 12).** A result with the outcome `gap` and no `Gap` text makes the report panic
  before it writes anything; it used to print `Result: PASS`. An outcome is printed through its
  `String` method called directly, so that a value that is no outcome stops the run.
- **E18 (Task 13).** An unknown flag or command is quoted in the result line as `%q` writes it, so
  that an argument holding a line break cannot forge a `Result:` line.

- **E19 (Task 14; C8).** Proof 2 also requires that the last line begins `Result: PASS` and that
  the check of every other row has an `ok` or `gap` line, so that a check that did not run does
  not count as a pass. The Go files in the skipped folders of the fixture `nested` hold a type
  error, so that a run fails if a check reaches them.

After Task 14 one reviewer read the whole branch and ran the built command. The four points below
answer its findings (F-numbers are that review's own).

- **E20 (final review, F1 and F3; M3).** `repo.PlanHost` takes two more facts, whether the test
  run has cgo on and whether the race detector runs, and judges the host run with the build tag
  `race` set when it does. `HostPlan` gains `Excluded`: the packages that build for the host's
  platform with cgo off and no `race` tag, and that the run's own cgo setting or the `race` tag
  leaves out. `test` names them in a gap of their own, after the race gap and the host gap: `1
  package does not build with the race detector or with cgo, so its tests did not run`, or `<n>
  packages do not build with the race detector or with cgo, so their tests did not run` (new
  fixed texts). The note gains `<n> package does not build with the race detector or cgo`, or
  `<n> packages do not build with the race detector or cgo`, before its tags part. When no
  package runs, the result is `gap` with no command, and it names the host gap and this gap.
  Before, a package whose files all say `//go:build !race` was left out in silence, and one whose
  files all say `//go:build !cgo` was named with the host gap's text.
- **E21 (final review, F2; M7).** A failed build of a package that is not the module's own means
  that the test run could not run, on every host and whatever else failed: `error`, the note `go
  test -json ./... could not run`, and the text `go test could not build <import path>, which is
  not part of this module:` followed by the build's output (a new fixed text). The module's own
  are `<module>`, every path below `<module>/`, and the root package's `<module>_test` and
  `<module>.test`. The case found was a C compiler that cannot build `runtime/cgo`, which read as
  FAIL for clean code. One more real stream: `cgobuild.jsonl`.
- **E22 (final review, F7).** The fetch makes the path of its temporary folder absolute, so that
  a relative `TMPDIR` no longer gives a relative `-modfile`.
- **E23 (final review, F6, F8, F9).** Proof 3 requires that `test` ran. `couldNotRun` keeps an
  empty printed line empty. The target's name comes from `repo.Target` and the note `no packages`
  from `checks.NoPackages`. Comments that were no longer true are corrected.

**Found by the final review and not changed, for the maintainer to decide**

The first three points are settled by the maintainer's choice of 2026-11-20 and are built by plan
1b: a second test run, no gap for what the race detector or cgo leaves out, and the CPU level
pinned for amd64 and arm64 (the level variables of other architectures still pass through). The
sixth point goes with E20's gap.

- A test file that says `//go:build !race` beside other code is left out by `go test -race`, and
  nothing names it: a failing test in it reads `ok` where the race detector runs. The same holds
  for a `!cgo` test file where the run has cgo on. E20 covers only a package that is left out
  whole. The choices are a note part, a gap, or a second `go test` without `-race`.
- E20's gap is a gap like any other, so in CI it is exit 2: a repository with one package that
  the race detector or cgo leaves out cannot pass in CI.
- The host's `GOAMD64` (and `GOARM64`, `GOPPC64`, `GORISCV64`, `GO386`, `GOARM`) passes through to
  `go test`, and the host run is judged at the lowest level. With `GOAMD64=v3` set, a package
  whose files all say `//go:build !amd64.v3` is counted and never run.
- By E21, a dependency that builds for linux/amd64 and not for another host is `error` there. It
  was a host gap by M3.
- A C compiler that compiles and cannot link makes each test binary a failed build of the
  module's own, so clean code reads FAIL. A probe that also links would settle it.
- A result that could not run after its stream was read names the race gap and the host gap and
  not E20's gap.
- A module cache inside the repository (F4) prints one skip line for each cached module.
- Offline, the fetch of a module with a `vendor` folder fails (F5), which makes `build` and `test`
  errors that the Go command itself would not have.
- The `Reproduce:` line sets `GOTOOLCHAIN` and `CGO_ENABLED` and not `GOWORK`, `GOFLAGS` or
  `GOEXPERIMENT` (F10), so a `go.work` above the module changes what it runs.
- CI is detected only for `CI=true` exactly (F11; C17).
- A run in which no check ran prints `Result: PASS`. The shipped command cannot reach it.

**Left as the plan has it, for the maintainer to decide**

- `report.Write` returns only an exit code; a failed write to standard output does not change it.
- `GO111MODULE` and `GODEBUG` pass through to the Go command (M1 fixes five other variables). With
  `GO111MODULE=off` the fetch fails; with `gotestjsonbuildtext=1` in `GODEBUG` a package that does
  not build is read as a failed package.
- The search for the smallest tag set that satisfies one build line has no bound.
- A reason in `floor.json` is stored with any control characters it holds; plan 2 prints reasons.
- A cause that holds a path (`floor.json in <path> is not read`, `no go.mod in <dir>`) is printed
  raw, so a folder name with a line break can still forge a line.
- On a file system that ignores case, `Floor.json` is read as `floor.json`.

**Found on 2026-11-20 and not changed, for the maintainer to decide**

These came from a survey of the tests a run leaves out and from the reader of the amended spec.
What the maintainer chose on 2026-11-20 for those tests is in the spec (end of section 2) and in
plan 1b, and is not listed here. The second point below is settled by that choice (plan 1b
corrects the note), and the last one changes with it: until plan 1b is built, the code has E20's
gap and lacks the two gaps for test files that the spec's 5.1 now lists.

- Off the target, a package of the module that fails to build in the test run counts in the host
  gap (M3, E13), on the ground that `build` passed for the target. `build` never compiled a file
  that exists only for the host's system, such as `x_darwin_test.go`, so a compile error in one
  reads as a gap on that host and no run reports it as a failure (spec section 14, point 21;
  `internal/checks/gotest.go`, where the packages that failed to build are added to the gap's
  number).
- Rule 4's note is false for a tag that a build line negates: with `//go:build !integration` the
  tests run in the run with no tags, and the note says that they are compiled and not run
  (the tag plan's `TestTags`, `internal/repo/tags.go`).
- In a module whose every file sits behind a discovered tag, `test` reads `not run`, `no
  packages`, and rule 4's line is not printed.
- A failed build of a package of a nested module whose path is below the module's path reads as
  the module's own (E21 judges by the import path).
- The spec's 5.1 says that the list of gaps is fixed, with three gaps. The code has a fourth,
  E20's.

## Task index

Read this file first, then the file of the task at hand. Tasks are done in order.

| File | Tasks | What |
| --- | --- | --- |
| `tasks-01-ledger-and-settings.md` | 1, 2 | The module, the ledger, `floor.json` |
| `tasks-02-repo.md` | 3, 4, 5, 6 | `go.mod`, modules and skips, toolchains, tag sets, host plan, seed, host |
| `tasks-03-go-command-and-checks.md` | 7, 8, 9, 10 | The Go command and the fetch, the harness, `tidy`, `build`, `test` |
| `tasks-04-runner-report-command.md` | 11, 12, 13, 14 | The runner, the report, the command, the proofs |

## Self-Review

Run against the spec after this revision; each line is true of the plan as it stands.

1. **Spec coverage.** Every requirement of sections 4 to 8 is a task or a row of "Deferred".
2. **Step scan.** A code body appears only for the walk (Task 3) and for the test helpers whose
   behaviour sets what a test expects; every other step gives a signature, values and tests.
3. **Type consistency.** Every name a Consumes block, a code block or a test uses is a Produces
   entry of an earlier task, spelled the same.
4. **Review Focus.** Five lines, each with a named test in its task.
5. **Proportion.** Code fences are about half of the plan (58% of its lines): tests with the
   spec's exact values, fixtures, real `go test -json` streams and expected output.
6. **Interface comments.** Every Produces entry has one, of at most six lines; no canary is open.
