# gofloor plan 3, the built tools, `lint`, `vulnerabilities` and `fix`: Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `go tool floor check` builds golangci-lint 2.15.0 and govulncheck 1.10.0 with the Go
command and runs `lint` (32 rule sets, an assembled configuration, suppressions judged by gofloor
itself and counted on every run) and `vulnerabilities` (the profile, the grace clock and the gap of
the Go database); `go tool floor fix` applies a tidy module file and formatting.

**Architecture:** `internal/tools` gains `Pinned`, which builds a pinned tool into gofloor's cache
folder once for each version, build toolchain and host, and runs it for one module with the
module's toolchain first on `PATH`. A new package `internal/suppress` reads the comments of a
module's Go files: it counts suppressions as golangci-lint's filter reads them, judges them against
the one form, and finds the other comments that silence a rule. `checks.Lint` and
`checks.Vulnerabilities` are two more values of `checks.Check`; `checks.Check` gains `Fix`, the
runner gains the pass that runs it, and `report` gains the output of `fix`. The ledger gains a table
of tools and 33 rows. The runner and `report` still know no check by name.

**Tech Stack:** Go, standard library only (`go/scanner`, `go/parser`, `go/ast`, `encoding/json`,
`crypto/sha256`, `regexp`, `testing`). At run time the Go command under the toolchain each module
names, golangci-lint 2.15.0 and govulncheck 1.10.0 built by it, and the Go vulnerability database.

**Spec:** `docs/specs/2026-11-18-gofloor-design.md`, which the maintainer approved at `13c1dbe`.
After the build the spec was changed, at the maintainer's word, in `014f1d1`: that commit states
the decisions this plan needed and records what was built. It added sentences, a table row and
records, and moved no section, rule, mechanic, point or bullet, so every citation below still names
the same place. Section numbers are that document's, and this plan cites the spec by section, rule,
mechanic, point, bullet or example, never by line. The binding rulings for this plan are the
controller's brief, cited as G1 to G56, and the trials it rests on, cited as T1 (with T1b and T1c),
H2, H3, H4, H5, H6, H7a and H7b, each by its section or item. Two later trials are cited the same
way:

- H8 (by finding or point): this plan's draft tried against the tools, from its fixtures and
  methods to a suppression that reaches the next line.
- H9 (by item): `go mod tidy` through a linked `go.mod`, the Go command with no cache folder, and
  the next-line test applied by a program to this plan's sources.

The brief and the trial reports are kept outside the repository with the plan's other working
papers. A fact about Go, golangci-lint or govulncheck in this plan cites the spec, a trial or a file
of the code, or is marked "not tried". An executor reads the spec places a task names before
starting the task.

This plan builds on plans 1, 1b and 2 as executed (`docs/plans/2026-11-19-plan-1-core/`,
`docs/plans/2026-11-20-plan-1b-left-out-tests.md`, `docs/plans/2026-11-20-plan-2-compromised/`) and
on the one escape of the output, which the spec had at `13c1dbe`. It is plan 3 of the four of the
spec's step "Build 0.1".

## Global Constraints

Every task's requirements include these. They are plan 2's, word for word, but for the changes named
after the list.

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
  `go env CC`). A pinned tool's build gets, in place of the environment's values, the host's `GOOS`
  and `GOARCH`, `CGO_ENABLED=0`, `GOAMD64=v1`, `GOARM64=v8.0` and `GOBIN` (14, point 22; G2). A
  pinned tool's run gets the target's variables, `GOROOT` set to the module's toolchain's folder,
  the `bin` folder of the module's toolchain first on `PATH`, `PWD` set to the module's folder,
  `GOPACKAGESDRIVER=off` and no `GOVERSION`; golangci-lint also gets `GOLANGCI_LINT_CACHE`
  and neither `GOLANGCI_DIFF_PROCESSOR_PATCH` nor `GOLANGCI_LINT_CACHEPROG` (G5).
- **Writes.** In plan 3 gofloor itself writes one temporary folder per module, outside the
  repository, for the fetch (M2), and removes it; and its cache folder (section 8, "Where gofloor
  writes"): `<user cache folder>/gofloor/osv/`, holding `all.zip`, `state.json` and their temporary
  files `all.zip.tmp-*` and `state.json.tmp-*`; `<user cache folder>/gofloor/tools/<name>@<version>/<toolchain>-<goos>-<goarch>/`,
  holding the tool's file, its `build-*` folders and golangci-lint's own cache folder `cache`; and
  `<user cache folder>/gofloor/lint/config-<hex>.json` with its temporary files. Every folder it
  makes there has mode 0700. Through `fix` it writes the module's `go.mod`, `go.sum` and `.go` files,
  and nothing else in the repository. The Go commands and the tools it runs write Go's own caches,
  the Go command's work folders in the system's temporary folder, and Go's telemetry counters under
  the user's configuration folder (H2, item 9; H5, section 8).
- **Commands you run.** Never `go env -w`, `go clean -modcache` or `go clean -cache`. Never write in
  the module cache. Never set `GOOS` or `GOARCH` on `go run` or `go test`, and never execute a
  binary built for another system. Name only go1.27.3, go1.26.0 or go1.27.4 in `GOTOOLCHAIN`. Before
  each commit run, from the repository root, `go test ./...`, then
  `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./...`, then `env GOTOOLCHAIN=go1.26.0 go test ./...`;
  each must pass, with `gofmt -l cmd internal` printing nothing and `go vet ./...` clean.
- **No network, nothing installed.** A unit test starts no Go command and no tool, or gives it a
  fake. Tests that run the Go command on a fixture run offline with `GOPROXY=off`, or with `GOPROXY`
  naming a module proxy folder that the test built itself (plan 2's `floortest.ModuleProxy`), under
  the toolchain that `FLOOR_TEST_TOOLCHAIN` names, default the Go running the tests (plan 1's Task
  8). On this machine that is go1.27.3; go1.26.0 and go1.27.4 are in the module cache. A test never
  builds a tool inside a run of gofloor: each test package that needs the real tools builds each once
  for the test process, through `tools.Build`, with `GOPROXY` naming the download folder of the
  machine's module cache as a file proxy (`floortest.ToolProxy`; T1c), which writes nothing into the
  module cache. The vulnerability database of every test is a local folder that the test writes
  (`floortest.VulnDB`). No test reaches any address but a local listener of its own, and no test
  names the real archive's address or the real database's address: no test source holds either,
  and no run is given the archive's address. One test gives a run the real database's address,
  which it takes from `checks.GoVulnDB`, and makes it unreachable through a local proxy address that
  refuses (G30, W23). The expected outputs copied from the spec hold the archive's address as text,
  and a test that compares with them reads it from that file's `Archive:` line. Never download, or
  name as a real dependency, `github.com/boltdb-go/bolt`.
- **Three systems.** Tests must be able to run on Linux, macOS and Windows (9.4), though only Linux
  runs them now: `filepath` for disk paths, `os.DevNull`, `t.TempDir`, no shell, and every
  `t.Skip` says why.
- **Shells.** A command a person is meant to run behaves the same in bash and fish: no unquoted
  glob, `env NAME=value command` instead of a `NAME=value` prefix, no `$(…)`.
- **Escapes.** A file that must hold a backslash followed by `u` and four hex digits is written from
  a script that builds the backslash (Python's `chr(92)`), never typed, and its bytes are checked
  afterwards.
- **Comments.** Each exported name gets the interface comment its task's Interfaces block gives.
- **Commits.** One commit per task, with
  `git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>`,
  the message file written outside the repository: one plain sentence, a blank line, and the
  task's error-surface table.
  No AI attribution of any kind: no `Co-Authored-By` trailer, no "Generated with" line, no session
  link. Push nothing and open no pull request; the maintainer decides both.

The changes, each named: **Environment of every Go command** adds the two sentences on a pinned
tool's build and run. **Writes** adds the tools' folder, the `build-*` folders, golangci-lint's cache
folder, the lint configuration, the folders' mode, what `fix` writes, the telemetry counters, and
the Go command's work folders.
**Commands you run** adds the rule on `GOTOOLCHAIN` and makes the gate three forms, with
`gofmt -l cmd internal` in place of `gofmt -l .`, since `testdata` holds the fixtures. **No network**
adds how the suite builds a tool, the local vulnerability database and the one exception of G30,
and a unit test starts no tool either. **Escapes** is new.

"Plan 1's Task 8" in the constraint on the network is the task that built `floortest`.

## Review Focus

The spec implies these inputs and no other test of this plan would exercise them. Chosen by how
likely each is to reach an adopter; each has its test in the task named.

1. **A generated file that holds a `//nolint` with no reason**, as code generators write. Expected:
   no finding and no count, since golangci-lint leaves the file out and the scan reads no
   suppression in it (G20, G22). Task 7, `TestAGeneratedFileIsNeitherJudgedNorCounted`.
2. **A module whose toolchain is older than the Go that runs gofloor, with a dependency**, as a
   nested module or a CI image with a newer Go gives. Expected: the tool runs with that toolchain's
   own `go` first on `PATH`, and govulncheck reads the module (H5, section 5; G5). Task 4,
   `TestTheToolsPATHBeginsWithTheModulesToolchain`; in the suite's second form
   (`FLOOR_TEST_TOOLCHAIN=go1.26.0` under go1.27.3) every proof of Task 16 runs this case for real.
3. **A `.golangci.yml` that the adopter wrote, in the module.** Expected: it changes nothing; the
   findings are those of gofloor's configuration (H2, item 6). Task 11,
   `TestAnAdoptersGolangciFileChangesNothing`.
4. **Two findings of two rules on one line, and one suppression that names both.** Expected: no
   finding, and the suppression counted under each name (H3, section 1, f30). Task 13,
   `TestOneSuppressionForTwoRulesOnOneLine`.
5. **A symbolic link among the module's `.go` files under `fix`.** Expected: the link is not handed
   to `golangci-lint fmt`, which writes through links (H4, section 7), the file it names is
   unchanged, and the note says a file was left. Task 19, `TestFixLeavesASymbolicLink`. The same
   holds for `go.mod`, which `go mod tidy` writes through (H9, item 1), and `go.sum`, which Task 18
   leaves in the same way (not tried with a link): Task 18, `TestTidyFix`, with a `go.mod` that is a
   link. A hard link is detected in neither place (J29).

---

## File Structure

| Path | Responsibility | Task |
| --- | --- | --- |
| `internal/ledger/ledger.go`, `ledger.json`, `ledger_test.go` | The table of tools; a row's `formatter`, `settings` and `silencers`; `Version` and `Toolchain` of a row go | 1 |
| `internal/repo/load.go`, `tags.go`, `toolchain.go`, `load_test.go`, `tags_test.go`, `toolchain_test.go` | `Module.BuildFiles`; `TagPlan.Compiles`; `ToolchainOf`, `LaterToolchain` | 2 |
| `internal/settings/settings.go`, `settings_test.go` | `Visible`, the reason rule of 6.3, exported for the scan | 2 |
| `internal/tools/pinned.go`, `pinned_test.go`, `gocmd.go` | `Build`: where a tool lives and how it gets there (G2 to G4); the package comment | 3 |
| `internal/tools/pinned.go`, `pinned_test.go` | `Pinned`, `Pinned.Run`, `Pinned.Folder`: how a tool runs (G5 to G7) | 4 |
| `internal/floortest/tools.go`, `floortest_test.go` | `ToolProxy`, `Tools`, `RunTests`, `FetchHint` | 5 |
| `internal/tools/main_test.go`, `real_test.go` | The real builds, the test of 8, mechanic 2 (G54) and of 9.2 (G55) | 5 |
| `internal/suppress/suppress.go`, `directive.go`, `suppress_test.go` | `Scan`, `Result`, `Finding`, `Fault`: the grammar of G17, generated files, the counts | 6 |
| `internal/suppress/judge.go`, `judge_test.go`, `testdata/reach/`, `testdata/reach2/` | The one form (G18), the reach to the next line (W34) and the other comments that silence a rule (G21) | 7 |
| `cmd/floor/run.go`, `run_test.go`, `compromised_test.go`; `internal/report/report.go`, `report_test.go`, `testdata/two-modules.txt` | The count on every run of `check` (G22) | 8 |
| `internal/checks/lintconfig.go`, `lintconfig_test.go` | `LintConfig`, `writeLintConfig` (G12) | 9 |
| `internal/checks/lint.go`, `lint_test.go`, `lint_internal_test.go`, `testdata/golangci/*.json` | `Lint`: reading the runs, findings, the note (G11, G13 to G15, G19); `suppressionMessage` | 10 |
| `internal/checks/check.go` | `Shared.Ledger`, `Shared.Tools`, `Shared.CacheDir` | 10 |
| `internal/checks/registry.go`, `registry_test.go`; `cmd/floor/main.go`, `run.go`, `run_test.go`, `proofs_test.go`, `compromised_test.go`, `main_test.go`, `lint_test.go`; `internal/ledger/ledger.json`, `ledger_test.go`; `testdata/fixtures/{errcheck,gofumpt,nolintlint,nolintlint-unused}/` | `lint` registered, the command's tools and cache folder, `testInvocation`, the first three rows with their fixtures and proofs | 11 |
| `internal/ledger/ledger.json`, `ledger_test.go`; `testdata/fixtures/<rule>/` for 15 rules; `internal/suppress/judge_test.go` | The rows of H7a but `errcheck` | 12 |
| `internal/ledger/ledger.json`, `ledger_test.go`; `testdata/fixtures/<rule>/` for 14 rules; `internal/checks/testdata/lint-config.json`, `lintconfig_test.go`; `internal/suppress/judge_test.go`; `cmd/floor/lint_test.go` | The rows of H7b but `gofumpt` and `nolintlint`; the configuration of the embedded ledger | 13 |
| `internal/checks/vulnerabilities.go`, `check.go`, `vulnerabilities_internal_test.go`, `testdata/govulncheck/*` | Reading the runs, levels, call sites, the gap (G23 to G25); `GoVulnDB`, `Shared.VulnDB` | 14 |
| `internal/checks/grace.go`, `vulnerabilities.go`, `check.go`, `grace_test.go`, `vulnerabilities_test.go` | `Vulnerabilities`: the clock and the dates (G26), the texts (G27); `Shared.Now`, `Shared.Dates`, `DateLookup`, `GoListDate` | 15 |
| `internal/floortest/vulndb.go`, `floortest_test.go`; `testdata/vulndb/default/`, `testdata/vulndb/variants/`; `testdata/modproxy/example.com/parser/v1.4.0/`; `testdata/fixtures/vulnerabilities/`; `internal/ledger/ledger.json`, `ledger_test.go`; `internal/checks/registry.go`, `registry_test.go`; `cmd/floor/main.go`, `run.go`, `run_test.go`, `proofs_test.go`, `compromised_test.go` | The row `vulnerabilities`, its fixture, the suite's database, the command's address, clock and lookup | 16 |
| `cmd/floor/vulnerabilities_test.go` | The variants of G29, a call in an external test package, and the gap's proof (G30) | 17 |
| `internal/checks/check.go`, `tidy.go`, `tidy_test.go`; `internal/runner/runner.go`, `runner_test.go`; `internal/report/report.go`, `report_test.go`; `cmd/floor/run.go`, `run_test.go`, `fix_test.go` | `Check.Fix`, `runner.Fix`, `report.WriteFix`, `tidy`'s fix, the command `fix` | 18 |
| `internal/checks/lintfix.go`, `lintfix_test.go`, `lint.go`; `cmd/floor/fix_test.go` | `lint`'s fix: `golangci-lint fmt` on the module's own files (G41) | 19 |
| `internal/report/report_test.go`, `testdata/example1.txt`; `cmd/floor/compromised_test.go` | Examples 1 and 3 (G56); the suite's time | 20 |

Imports still run one way. `ledger`, `repo` and `settings` import nothing of gofloor. `tools` gains
`ledger` and `repo`. `suppress` imports `ledger`, `repo` and `settings`. `checks` gains `suppress`.
`floortest` imports nothing of gofloor and only tests import it.

## Alternatives considered

### internal/tools (`Pinned`)

Common case: `lint`, in one module, wants golangci-lint's output for one tag set and must tell "the
tool could not be had" from "the tool ran".

**A. A value of the run that builds on demand and runs**

- `type Pinned struct{ Dir string; Err error }`
- `func (p Pinned) Run(ctx context.Context, g Go, t ledger.Tool, args ...string) (Output, error)`
- `func (p Pinned) Folder(g Go, t ledger.Tool) string`, `func Build(ctx context.Context, g Go, dir string, t ledger.Tool) (string, error)`

```
out, err := in.Tools.Run(ctx, in.Go, tool, "run", "--config", cfg, "./...")
if err != nil { return couldNotHave(tool, err) }   // the tool could not be had

if out.Code != 0 && out.Code != 1 { /* crashed: name in.Tools.Folder(in.Go, tool) */ }
```

**B. Separate steps for the caller** (expected to lose)

- `func Path(dir string, g Go, t ledger.Tool) string`, `func Exists(path string) bool`, `func Build(...) error`
- `func Env(g Go, goroot string, t ledger.Tool) []string`, `func GoRoot(ctx context.Context, g Go) (string, error)`

```
path := tools.Path(dir, in.Go, tool); if !tools.Exists(path) { if err := tools.Build(ctx, in.Go, dir, tool); err != nil { /* ... */ } }
root, err := tools.GoRoot(ctx, in.Go); if err != nil { /* ... */ }
out := in.Go.Exec(ctx, in.Go.Dir, tools.Env(in.Go, root, tool), append([]string{path}, args...))
```

**C. A tool as a Go-like value per module**

- `func (g Go) Tool(p Pinned, t ledger.Tool) Tool`, `func (t Tool) Run(ctx context.Context, args ...string) (Output, error)`

```
lint := in.Go.Tool(in.Tools, tool)

out, err := lint.Run(ctx, "run", "--config", cfg, "./...")
```

Third design: C is the third; it saves one argument per call at the cost of one more type.

| Criterion | A | B | C |
| --- | --- | --- | --- |
| Ease of use for the common caller | One call, one error to handle | Five calls in the right order, in each of three callers | Two calls |
| Interface size | 1 type, 3 operations | 5 operations | 2 types, 3 operations |
| Generality | `lint`, `vulnerabilities`, `fix` and the suite's helpers (`Build`) | Every caller re-derives the order of G4 and the variables of G5 | As A |
| Information hidden | The folder layout, the build protocol, the variables, the toolchain's `PATH` | All of it leaks into `checks` | As A |
| Implementation simplicity | One file in `tools` | The same code, spread | As A, plus a type |
| Efficiency | One `go env GOROOT` and two `stat`s per run of a tool | The same if every caller is right | As A |

Pick: A.

Losers: B, because the variables of G5, which a mistake drops in silence, would be rebuilt in three
callers. Losers: C, because it adds a type that saves one argument.

Canary kept: 2: `Folder`'s comment names a folder of the cache, since naming it to the author is
its whole job (G7).

### internal/suppress

Common case: `lint` asks for one module's suppression findings and its generated files; the command
asks for each module's counts.

**A. One scan, one result**

- `func Scan(m *repo.Module, l *ledger.Ledger) (Result, error)`
- `type Result struct{ Counts map[string]int; Findings []Finding; Generated []string }`, `type Finding struct{ File string; Line, Col int; Fault Fault; Text, Name string }`

```
res, err := suppress.Scan(in.Module, in.Ledger)   // lint: res.Findings, len(res.Generated)

res, err := suppress.Scan(m, l)                    // the command: res.Counts
```

**B. Three questions** (expected to lose)

- `func Count(m *repo.Module) (map[string]int, error)`, `func Judge(m *repo.Module, rules []string, silencers map[string][]string) ([]Finding, error)`, `func Generated(m *repo.Module) ([]string, error)`

```
gen, err := suppress.Generated(in.Module); fs, err := suppress.Judge(in.Module, lintRules(in.Ledger), silencers(in.Ledger))

counts, err := suppress.Count(m)
```

**C. Comments as values**

- `func Comments(m *repo.Module) ([]Comment, error)`, `func (c Comment) Directive() (Directive, bool)`, `func (d Directive) Fault(rules []string) string`

```
cs, err := suppress.Comments(in.Module); for _, c := range cs { if d, ok := c.Directive(); ok { if f := d.Fault(rules); f != "" { /* ... */ } } }
```

Third design: C is the third; it exposes the grammar so that callers can build anything from it.

| Criterion | A | B | C |
| --- | --- | --- | --- |
| Ease of use for the common caller | One call | Two or three calls, each reading every file | A loop and the fault order in the caller |
| Interface size | 1 operation, 2 types | 3 operations | 3 operations, 2 types |
| Generality | Both callers; the ledger decides which rows judge | The caller extracts rule names and patterns | Any use, also wrong ones |
| Information hidden | The filter's grammar, the one form, the patterns, generated files, unadjusted positions | As A, but the caller knows which ledger parts matter | The grammar leaks to `checks` |
| Implementation simplicity | One reading of each file | Three readings | As A, with the order moved out |
| Efficiency | One read of each file per call | Up to three | One |

Pick: A.

A finding carries its `Fault`, not words: `checks` writes the words and escapes the comment where it
builds them, since `suppress` cannot import `checks` (J4).

A trailing suppression is not held to its own line: golangci-lint stretches it to a node of the
next line that starts in the column where its comment group begins (H8, finding 1). So A parses each
file in full and applies that test itself (`NextLine`, W34); a file is still read once per call.

Losers: B, because `lint` would read every file up to three times and rebuild the ledger's parts.
Losers: C, because the fault order and the counting rule would live in `checks` and the command,
where two copies can drift.

### internal/ledger (tools and the row's new fields)

Common case: `lint` assembles its configuration from the rows, and `Pinned` builds the tool a row
names.

**A. A table of tools; rows name one**

- `Ledger.Tools []Tool`, `type Tool struct{ Name, Module, Package, Version, Toolchain string }`, `func (l *Ledger) Tool(name string) (Tool, bool)`
- `Row.Formatter bool`, `Row.Settings json.RawMessage`, `Row.Silencers []string`

```
tool, _ := in.Ledger.Tool("golangci-lint")

for _, r := range l.Rows { if r.Check == "lint" && r.Formatter { /* formatters.enable */ } }
```

**B. Each row holds its pin** (expected to lose; the spec's 9.2 as it then stood)

- `Row.Version string`, `Row.Toolchain string`, `Row.Module string`, `Row.Package string`

```
row, _ := in.Ledger.Row("errcheck"); tool := tools.Pin{Package: row.Package, Version: row.Version}
```

Third design: not needed; A removes the 33 copies of one pin that B carries.

| Criterion | A | B |
| --- | --- | --- |
| Ease of use for the common caller | One lookup by tool name | Any row of the tool, and a check that all agree |
| Interface size | 1 type, 1 operation, 3 row fields | 4 row fields |
| Generality | A layer adds rows of a tool already pinned | Each new row repeats the pin |
| Information hidden | The pin is in one place | 33 copies |
| Implementation simplicity | One more list | A test that the copies agree |
| Efficiency | The same | The same |

Pick: A.

Losers: B, because 33 copies of one version must agree, and a run needs the pin once (G1).

### internal/checks (`Shared`: the clock and the dates)

Common case: `vulnerabilities`, for one advisory that counts, asks the date of the fixed version and
compares the grace period's end with the run's clock.

**A. Two fields**

- `Shared.Now func() time.Time`, `Shared.Dates DateLookup`, `type DateLookup func(ctx context.Context, g tools.Go, module, version string) (time.Time, bool)`

```
t, ok := in.Dates(ctx, in.Go, "example.com/parser", "v1.4.1")

if !in.Now().Before(failsFrom) { /* past grace */ }
```

**B. An interface** (expected to lose)

- `type Calendar interface{ Now() time.Time; VersionTime(ctx context.Context, g tools.Go, module, version string) (time.Time, error) }`, `Shared.Calendar Calendar`

```
t, err := in.Calendar.VersionTime(ctx, in.Go, "example.com/parser", "v1.4.1"); if err != nil { /* publication alone */ }
```

Third design: not needed; A asks nothing of the caller that B does not.

| Criterion | A | B |
| --- | --- | --- |
| Ease of use for the common caller | Two plain calls | Two calls on one value, an error the caller only tests for nil |
| Interface size | 2 fields, 1 function type | 1 field, 1 interface of 2 methods |
| Generality | A test passes two closures | A test writes a type |
| Information hidden | The Go command's lookup hides in `GoListDate` | The same |
| Implementation simplicity | No type to implement | One more type in each test |
| Efficiency | The same | The same |

Pick: A.

Losers: B, because a test would write a type where a closure does, and the error carries nothing a
caller acts on.

### internal/checks (`Check.Fix`) with internal/runner and internal/report

Common case: the command `fix` runs, in each module, each check's own repair, and prints what each
did.

**A. A field of `Check` that returns a `Result`; one more pass and one more writer**

- `Check.Fix func(ctx context.Context, in Input) Result`
- `func runner.Fix(ctx context.Context, in Input) Results`, `func report.WriteFix(w io.Writer, in Input) int`

```
res := runner.Fix(ctx, runner.Input{Repo: r, Checks: checks.Enabled(l), Shared: shared, Supported: l.SupportedGoReleases})

return report.WriteFix(w, report.Input{Header: header, Run: res, Dir: inv.dir, Ledger: l})
```

**B. A separate interface for fixers** (expected to lose)

- `type Fixer interface{ Name() string; Fix(ctx context.Context, in Input) (changed []string, err error) }`, `func FixAll(ctx context.Context, fixers []Fixer, ...) []FixReport`, `func report.WriteFixes(w io.Writer, rs []FixReport) int`

```
reps := checks.FixAll(ctx, []checks.Fixer{checks.TidyFixer{}, checks.LintFixer{}}, r, shared)
```

Third design: not needed; A reuses the result, the pass's order and the writer's escape that the
command already has.

| Criterion | A | B |
| --- | --- | --- |
| Ease of use for the common caller | Two calls, as for `check` | Two calls and a list of fixers the command names |
| Interface size | 1 field, 2 operations | 1 interface, 2 operations, 1 type |
| Generality | A check gains a fix by setting one field; the runner knows no check by name | The command names each fixer, against plan 1's seam (C14) |
| Information hidden | Toolchain choice, probe and order stay in the runner | Repeated in `FixAll` |
| Implementation simplicity | The runner's module preparation is reused | A second preparation |
| Efficiency | The same | The same |

Pick: A.

Losers: B, because the command would name each fixer and repeat the toolchain's choice and probe.

### internal/repo (which tag sets compile a file; the build files; toolchain names)

Common case: `lint` asks, for the file of a "matches nothing" report, which of its tag sets compile
that file (G19).

**A. A map in the tag plan**

- `TagPlan.Compiles map[string][]int`, `func (m *Module) BuildFiles() []string`, `func ToolchainOf(v string) (string, bool)`, `func LaterToolchain(a, b string) (string, bool)`

```
sets := in.Tags.Compiles["sub/x.go"]   // indexes into in.Tags.Sets

files := in.Module.BuildFiles()
```

**B. A second discovery** (expected to lose)

- `func CompilingSets(m *Module, toolchain string, sets [][]string, file string) []int`

```
sets := repo.CompilingSets(in.Module, in.Go.Toolchain, in.Tags.Sets, "sub/x.go")
```

Third design: not needed; A records what `DiscoverTags` already computes.

| Criterion | A | B |
| --- | --- | --- |
| Ease of use for the common caller | A map lookup | One call per file, each reading the file again |
| Interface size | 1 field, 3 functions | 1 function, and the same 3 others |
| Generality | Any check that runs per tag set | The same |
| Information hidden | The judge of constraints stays in `repo` | The same |
| Implementation simplicity | One more assignment in the existing loop | A second pass over every file |
| Efficiency | Free | A file read per lookup |

Pick: A.

Losers: B, because it reads and judges each file again for an answer the discovery already had.

### internal/floortest and cmd/floor (the harness)

Common case: a test of `cmd/floor` runs gofloor on a fixture with real tools that the whole test
process shares, its own cache folder, the suite's database, a fixed clock and fixed dates.

**A. Small helpers and invocation fields**

- `func ToolProxy(t testing.TB) []string`, `func Tools(t testing.TB, build func(dir string, env []string) error) string`, `func RunTests(m *testing.M) int`, `func VulnDB(t testing.TB, set string, names ...string) string`
- `invocation.toolsDir`, `invocation.vulnDB`, `invocation.dates`
- `testInvocation` in `cmd/floor`'s tests, which fills every seam of a test run

```
code, out := runFloor(t, floortest.Fixture(t, "errcheck"), l, floortest.Env(t), "check")   // testInvocation fills toolsDir, vulnDB, dates

env := floortest.Env(t, floortest.ToolProxy(t)...)
```

**B. A harness value in `cmd/floor`'s own tests** (expected to lose)

- `type harness struct{ cache, tools, db string; dates checks.DateLookup }`, `func (h harness) run(t *testing.T, dir string, env []string, args ...string) (int, string)`

```
h := harness{cache: floortest.CacheFolder(t, floortest.Records(t, "fixed"), testNow), tools: builtTools(t), db: floortest.VulnDB(t, "default"), dates: testDates}
code, out := h.run(t, floortest.Fixture(t, "errcheck"), floortest.Env(t), "check")
```

Third design: not needed; B is A's helpers gathered into one value, and no package can import
`main`, so a harness outside `cmd/floor` cannot run it.

| Criterion | A | B |
| --- | --- | --- |
| Ease of use for the common caller | `runFloor` as today | One value to build, then one call |
| Interface size | 4 functions, 3 fields, 1 test helper | 1 type of 4 fields, 1 method |
| Generality | `tools`' tests use `ToolProxy` and `Tools` alone | `cmd/floor`'s tests only |
| Information hidden | The shared folder, its build once, its removal | The same, and every seam of a test run in one place |
| Implementation simplicity | Independent helpers | One more type, and every existing test rewritten to it |
| Efficiency | Each tool built once per test process | The same |

Pick: A, with the one helper `testInvocation` (Task 11), through which every test run that reaches
the checks gets its invocation. It takes B's gain, that no hand-made invocation misses a seam,
without a new type.

Losers: B, because it adds a type and rewrites every test that runs `check`, where one helper that
fills the seams does the same.

Canary kept: 2: `Tools`' comment names a folder that it removes at the end of the process, since
that removal is why `RunTests` exists.

Design delta: neutral, because `checks.Check` gains the `Fix` seam plan 1 reserved (C14),
`checks.Shared` gains six fields that the runner passes on unread, `repo.TagPlan` gains a map its
discovery already computes, and the ledger trades two row fields for a table of tools.

## Fixed texts

Every text this plan adds or changes, once. `<n>`,
`<m>`, `<k>` are numbers; a word in the plural is written in the singular for 1 (`1 finding`,
`1 generated file not linted`, ``1 file left as it is (generated, not a regular file, or named with `...`)``).
A text built from a value of the repository or the machine is escaped through `checks.Printable`
where the code builds it. Lines a command printed are escaped by `checks.GoCommandText` before they
are written only where the code passes them through it, which makes a tab at the start of an
indented line two spaces (7, rule 11): the lines of `go mod edit -json`, the fetch's own error,
the error of a call that was to run a pinned tool and could not be had, what a run printed when it
could not run or be read, as `lint` and `vulnerabilities` show them, the lines that say a run could
not reach the vulnerability database, and, under `fix`, the warnings of the calls. A line built with
neither, such as the header's values, what a failed run of `tidy`, `build` or `test` printed,
`tidy`'s diff and, under `fix`, the lines of a call that could not run, is escaped by `report` alone
as it writes it, since `report` escapes every line as it writes it. Text already escaped is not
changed by a second pass (section 16). The texts under a check are `Result.Text` lines; the report
puts two spaces before each, and four before each line of a group.

**The tools** (`internal/tools`, Tasks 3 and 4; each an error's first line, the Go command's printed
lines or the system's error after it with two spaces before each):

| Case | Text |
| --- | --- |
| No build toolchain | `<name> <version> could not be built: no build toolchain for <g's> and <t's>` |
| The build fails | `<name> <version> could not be built with <toolchain>` |
| The rename fails, no final file | `<name> <version> could not be put in place` |
| The built file cannot be made mode 0755 | `<name> <version> could not be put in place`, then the system's error |
| No cache folder | `<name> could not be had: gofloor has no cache folder: <cause>` |
| The tools' folder is not absolute | `<name> could not be had: the tools' folder "<dir>" is not an absolute path`, the folder quoted as Go quotes a string |
| The tools' folder or a tool's file is not gofloor's own (Unix) | `<name> <version> could not be had: <path> is not gofloor's own (its owner, its mode or its kind)` |
| No folder for the toolchain | `<name> could not be run: the toolchain <toolchain> gave no folder of its own` |

**gofloor's own reads** (Tasks 1 and 2): `<n>` is a line's number and `<verb>` a go.mod verb.

| Case | Text |
| --- | --- |
| `settings.Load`, a `floor.json` that is there and is not a regular file | `floor.json: cannot read: <path>: not a regular file` |
| `repo.ParseGoMod`, a `)` with no open block | `line <n>: a ) with no open block` |
| `repo.ParseGoMod`, a block opened by a verb that does not open one | `line <n>: the verb <verb> does not open a block` |
| `ledger.Parse`, text after the JSON object | `text after the JSON object` |

A go.mod that `ParseGoMod` refuses stops its module, and the runner prints the error after
`go.mod cannot be read: `; `Embedded` stops with `ledger: the embedded ledger.json does not parse: `
and the ledger's error after it.

**`lint`** (Task 10):

| Case | Text |
| --- | --- |
| Note, `FAIL` | `<n> findings`, then `, <m> fixable with: go tool floor fix` when `m` (the findings of formatter rows) is not 0 |
| Note, generated files, any outcome | `<k> generated files not linted`, after `; ` when another note comes first |
| Note, the tool could not be had | `golangci-lint could not be had` |
| Note, a run could not run | `golangci-lint could not run` |
| Note, the scan failed | `the suppressions could not be read` |
| Text, the ledger pins no golangci-lint | `this ledger pins no golangci-lint` |
| Text, the configuration | `the lint configuration could not be written: <error>` |
| Text, a run's exit code | `golangci-lint run[ --build-tags <a,b>] exited with <code>:`, then what it printed |
| Text, a run's document | `golangci-lint run[ --build-tags <a,b>] printed what gofloor cannot read:`, then what it printed |
| Text, an issue that is not a rule | `golangci-lint run[ --build-tags <a,b>] reported what is not a finding of a rule of this floor:`, then `  <linter>: <text>` for each |
| Text, a file outside the module | `golangci-lint run[ --build-tags <a,b>] reported a file outside the module:`, then `  <file>` for each file, sorted, each once |
| Text, a run killed | `golangci-lint run[ --build-tags <a,b>] could not start or was stopped: <error>` |
| Text, last line after a run that could not run (G7) | `The tool is in <folder>; removing that folder makes the next run build it again.` |

The messages of `suppressionMessage`, `<c>` the comment's text, `<t>` the tail
`; the one form is //nolint:<rule> // <reason>, at the end of the line it is for` (G18, G21; J7):

| Fault | Message |
| --- | --- |
| `Slashes` | ``suppression `<c>` has more than two slashes<t>`` |
| `Space` | ``suppression `<c>` has a space after //<t>`` |
| `Every` | ``suppression `<c>` suppresses every rule<t>`` |
| `Names` | ``suppression `<c>` does not name its rules in lower case, joined by commas alone<t>`` |
| `NamesNolintlint` | ``suppression `<c>` names nolintlint, which would hide every report about it<t>`` |
| `NotARule` | ``suppression `<c>` names <name>, which is not a lint rule of this floor<t>`` |
| `NoReason` | ``suppression `<c>` gives no reason<t>`` |
| `OwnLine` | ``suppression `<c>` stands on a line of its own, so it covers the whole statement or declaration below it<t>`` |
| `NextLine` | ``suppression `<c>` also covers line <n>, where code or a comment starts in the column where this line's comment begins; leave an empty line after this line``, `<n>` being the line after the suppression's, with no tail |
| `Silencer` | ``comment `<c>` silences <rule> outside //nolint; delete it, or suppress with //nolint:<rule> // <reason> at the end of the line it is for`` |
| `LineDirective` | ``comment `<c>` moves or hides the findings after it; delete it`` |
| `GeneratedLine` | ``line `<c>` makes staticcheck and unused skip this file; a generated file has it in a comment before the package clause, and no other file has it`` |

**The count** (Task 8): `Suppressions in this repo: <total>`, then `  <name> <count>` for each name
with one or more, sorted (plan 1's form); the stop:
`Result: ERROR (suppressions could not be counted: <error>)`.

**The scan's errors** (Tasks 7 and 8):
`row <rule>: silencer <pattern> is not a regular expression: <error>`, `<error>` being Go's `regexp`
error (J35), and, for a build file of the module that the Go command may build and that is not a
regular file, `<path>: not a regular file`; `lint` prints either under the note `the suppressions
could not be read`, and the count's stop prints it as its `<error>`.

**`vulnerabilities`** (Tasks 15 to 17; `<date>` is `YYYY-MM-DD` in UTC; `<fixed>` is govulncheck's
own text of the fixed version, through `Printable`, `<x.y.z>` the standard library's without its
`v`):

| Case | Text |
| --- | --- |
| An advisory past grace (a line of the group) | `<id>  <module> <version>  FAIL  past grace since <date>` |
| A warning (Text) | `<id>  <module> <version>  warning  fails from <date>` |
| No published fix (Text) | `<id>  <module> <version>  no published fix` |
| A call site, under it | `  Called from <path>:<line>`, one line for each call site |
| The require line, under it (any advisory with no call site, not `stdlib`) | `  Required at <go.mod's path>:<line>`, or `  Required in <go.mod's path>` with no line found |
| The clock line, under it | `  The clock starts at the publication on <date>: the date of <module>@<fixed> could not be read.`, or `... lies after this run's clock.`; for `stdlib`, `the date of go<x.y.z>`; for `stdlib` with a `<fixed>` that is not `v<x>.<y>.<z>`: `  The clock starts at the publication on <date>: the fix, <fixed>, is not a stable Go release, and gofloor reads no date for it.` |
| The fix, last | `  Fix: go get <module>@<fixed>`; for `stdlib`, `  Fix: go get toolchain@go<x.y.z>`; for `stdlib` with such a `<fixed>`: `  Fix: raise the toolchain line to a stable Go release that holds the fix (govulncheck names <fixed>)` |
| An advisory whose date cannot be read (Text) | `The advisory <id> for <module> has no publication date that gofloor can read, so its grace period cannot be worked out.` |
| Note | `<n> past grace`, `<m> inside it` (`<m> inside grace` when nothing is past grace), `<k> with no published fix`, those that are not 0, joined by `, ` |
| Note, error for an advisory's date | `an advisory has no publication date that gofloor can read` |
| Note, the tool / a run | `govulncheck could not be had`; `govulncheck could not run` |
| Text, the ledger pins no govulncheck | `this ledger pins no govulncheck` |
| Text, a run | `govulncheck[ -tags <a,b>] exited with <code>:`; `govulncheck[ -tags <a,b>] printed what gofloor cannot read: <error>`; each then what it printed, and the line that names the tool's folder |
| Text, a run killed | `govulncheck[ -tags <a,b>] could not start or was stopped: <error>` |
| Note, the gap | `the vulnerability database could not be reached` |
| The gap (`Result.Gap`) | `the Go vulnerability database could not be reached, so no advisory was checked` |
| Text, the gap | `govulncheck could not reach the Go vulnerability database:`, then each line it printed on standard error with two spaces before it, then `The cause is in this machine's network, its proxy or the database's server, not in this code. Do not change code to fix it.` |

The require line gives the place of the `require` line, not its text, because the module and the
version are on the advisory's first line (W33).

**`fix`** (Tasks 18 and 19; W25):

| Case | Text |
| --- | --- |
| The usage | `Usage: go tool floor check [check ...]` and, on the next line, `       go tool floor fix` |
| An argument after fix | `Result: ERROR (fix takes no argument: "<word>")`, the word quoted as Go quotes a string |
| `tidy`'s note | `nothing to change`; `changed go.mod`; `changed go.sum`; `changed go.mod and go.sum`; `<name> left as it is (not a regular file)`, `<name>` being `go.mod` or `go.sum` |
| `tidy` fails | note `go mod tidy could not run`; text `go mod tidy exited with <code>:` and what it printed |
| `tidy`, a file cannot be examined or read before the run | note `go mod tidy could not run`; text the system's error through `Printable` |
| `tidy`, a file cannot be read after the run | note `go mod tidy ran, but go.mod or go.sum could not be read afterwards`; text the system's error through `Printable` |
| `lint`'s note | `nothing to format`; `formatted <n> files`; then ``; 1 file left as it is (generated, not a regular file, or named with `...`)`` when one file is left, or ``; <k> files left as they are (generated, not regular files, or named with `...`)`` for more |
| `lint`'s warnings | `golangci-lint fmt left these warnings:`, then each line of its standard error with two spaces before it |
| `lint` fails | note `golangci-lint fmt could not run`; text, when an earlier call warned, `golangci-lint fmt left these warnings:` and those lines first, then `golangci-lint fmt exited with <code>:`, what it printed, and the line that names the tool's folder |
| `lint`'s fix, the steps it shares with `lint` | they keep `lint`'s notes and texts; an error of `Pinned.Run` is noted `golangci-lint could not be had` |
| `lint`, a file cannot be examined or read before the calls | note `golangci-lint fmt could not run`; text the system's error through `Printable` |
| `lint`, a file cannot be read after the calls | note `golangci-lint fmt ran, but a file could not be read afterwards`; text the system's error through `Printable` |
| The last line | `Result: DONE` when every fix ran; `Result: ERROR (<checks>)` otherwise |

**A panic's text** (Tasks 8 and 18), which the Go runtime prints: `report: check <check> has the
outcome <outcome> in a fix` and `report: check <check> has the outcome <outcome>, which is none of
the six`; a run of several modules adds ` in module <module>` after the check's name, and an
outcome outside the six is named by its number. gofloor stops before it writes a line.

The output of `fix` for a module whose two fixes changed something:

```
floor v0.1.0 · profile standard · go1.27.3 · target linux/amd64

tidy              ok      0.4 s   changed go.mod
lint              ok      0.6 s   formatted 3 files

Result: DONE
```

## The rows

The 33 rows this plan adds, for the maintainer to read (9.1; G51; W30), in ledger order between
`build` and `test`. Each lint row's tool is `golangci-lint`; `vulnerabilities`' is `govulncheck`.
The fixture is `testdata/fixtures/<rule>`. The defect class, reason and fix start from the texts H7a
and H7b propose, with `errcheck`'s from the spec's first example; a fix that named `go tool floor
fix` for a rule whose repair `fix` does not apply (G40) names the repair instead. `expect` is what
proof 1 finds in the output; the trial named in the last column gave the finding under go1.27.3 and
go1.26.0.

| Rule | Defect class | Reason (`Why:`) | Fix | Settings, formatter, silencers | Expect | Trial |
| --- | --- | --- | --- | --- | --- | --- |
| `errcheck` | an error result is dropped | a dropped error hides a failed write or close. | handle the error, or suppress with //nolint:errcheck // <reason> | `{"exclude-functions":["fmt.Fprint(os.Stdout)","fmt.Fprintf(os.Stdout)","fmt.Fprintln(os.Stdout)"]}` | `` errcheck.go:7:14  Error return value of `os.WriteFile` is not checked `` | H7a, 1.1 |
| `gofumpt` | a file is not formatted the way gofumpt formats it | one format keeps diffs small and reviews about content. | go tool floor fix | formatter | `` write.go:7:1  File is not properly formatted `` | H7b, "gofumpt" |
| `modernize` | code uses an older form where the module's Go version has a simpler one | the older form is longer and easier to get wrong, such as a hand-written search loop. | rewrite the code in the form the message names, such as slices.Contains | - | `` has.go:5:2  slicescontains: Loop can be simplified using slices.Contains `` | H7b, "modernize" |
| `noctx` | an HTTP request, a dial, a lookup or a command is started without a context | it cannot be cancelled and has no deadline, so it can hang without end. | use the function that the message names and pass it the caller's context.Context | - | `` noctx.go:7:24  net/http.NewRequest must not be called. use net/http.NewRequestWithContext `` | H7a, 1.9 |
| `thelper` | a test helper does not call t.Helper() first, or does not take *testing.T first as t | a failure is then reported at the helper's line, not at the test that called it. | make t.Helper() the first line of the helper, and pass the *testing.T first, named t | - | `` sum_test.go:5:6  test helper function should start from t.Helper() `` | H7b, "thelper" |
| `forcetypeassert` | a type assertion has no ", ok" check | a value of another type makes the program panic at run time. | write v, ok := x.(T) and handle the case where ok is false | - | `` forcetypeassert.go:5:2  type assertion must be checked `` | H7a, 1.6 |
| `predeclared` | a variable, parameter or type takes the name of a built-in such as new, len or max | the built-in cannot be used in that scope, and the reader can mistake one for the other. | rename it, for example new to newValue | - | `` rename.go:6:20  new: shadows predeclared identifier `` | H7b, "predeclared" |
| `unparam` | an unexported function has a parameter or a result that does nothing | callers pass or check values that change nothing, which hides dead code or a bug. | remove the parameter or result and update the callers, or use the parameter | silencer `Code generated\|DO NOT EDIT` | `` greet.go:10:26  format - loud is unused `` | H7b, "unparam" |
| `staticcheck` | code that staticcheck marks as a bug, a misuse of the standard library or a needless form | such code does not do what it seems to do, such as a call whose result is thrown away. | change the code as the message says, or suppress with //nolint:staticcheck // <reason> | - | `` clean.go:7:2  SA4017: TrimSpace doesn't have side effects and its return value is ignored `` | H7b, "staticcheck" |
| `errorlint` | an error is formatted with %v, or compared with == or a type assertion, instead of being wrapped or matched | errors.Is and errors.As cannot see a cause that %v flattened, and == fails on a wrapped error. | format the error with %w; compare with errors.Is and convert with errors.As | - | `` errorlint.go:12:47  non-wrapping format verb for fmt.Errorf. Use `%w` to format errors `` | H7a, 1.3 |
| `musttag` | a struct that is encoded or decoded as JSON or XML has exported fields without tags | the wire names then follow the Go field names, so renaming a field silently changes the format. | add a json:"<name>" tag (or xml:"<name>") to every exported field of the struct passed at this line | - | `` musttag.go:13:22  the given struct should be annotated with the `json` tag `` | H7a, 1.8 |
| `exhaustive` | a switch on an enum type leaves out some of its constants and has no default case | a missed or newly added value falls through the switch silently. | add a case for each constant the message names, or a default case | `{"default-signifies-exhaustive":true}`; silencer `^//exhaustive:ignore[\s\v\x{85}\p{Z}]*$` | `` exhaustive.go:15:2  missing cases in expression switch: Failed `` | H7a, 1.7 |
| `dupword` | a comment or a string repeats a word, as in "the the" | a repeated word is a typo that ends up in the documentation and in messages. | delete the repeated word | - | `` conf.go:5:1  Duplicate words (the) found `` | H7b, "dupword" |
| `errchkjson` | the error of json.Marshal is thrown away with _ | Marshal fails on values it cannot encode, and the caller then sends empty or partial output. | check the error that json.Marshal returns, or suppress with //nolint:errchkjson // <reason> | - | `` errchkjson.go:7:10  Error return value of `encoding/json.Marshal` is not checked `` | H7a, 1.2 |
| `gocritic` | code that go-critic's default checks mark as a likely bug or a needlessly hard form | such forms often hide bugs, such as an append whose result shares memory with another slice. | rewrite the code as the message says, or suppress with //nolint:gocritic // <reason> | - | `` merge.go:5:9  appendAssign: append result not assigned to the same slice `` | H7b, "gocritic" |
| `ineffassign` | a value is assigned to a variable and never read | the assignment does nothing, and often a check or a use of the value was forgotten. | remove the assignment, or use the value before it is overwritten | - | `` label.go:7:2  ineffectual assignment to name `` | H7b, "ineffassign" |
| `nilerr` | a function checks that err is not nil and then returns a nil error | the caller sees success and carries on with an empty result. | return the error (wrap it with fmt.Errorf and %w to add context), or suppress with //nolint:nilerr // <reason> | silencer `^//[\s\v\x{85}\p{Z}]*lint:ignore ([^ ]*,)?nilerr(,[^ ]*)? .*[^\s\v\x{85}\p{Z}]` | `` nilerr.go:9:3  error is not nil (line 7) but it returns nil `` | H7a, 1.4 |
| `bodyclose` | an HTTP response body is never closed | the connection leaks and is not reused. | right after the error check, add defer func() { _ = resp.Body.Close() }() | silencer `^//[\s\v\x{85}\p{Z}]*bodyclose:handled[\s\v\x{85}\p{Z}]*$` | `` bodyclose.go:7:19  response body must be closed `` | H7a, 1.10 |
| `makezero` | a slice is made with a length and then appended to | the result starts with that many zero values before the appended ones. | make it with length 0 and a capacity, make([]T, 0, n), or assign by index instead of append | silencer `^(//\|/\*)\s*nozero\b` | `` makezero.go:7:9  append to slice `out` with non-zero initialized length `` | H7a, 1.11 |
| `unused` | an unexported function, type, constant, variable or field is never used | dead code misleads the reader and can hide a call that was forgotten. | delete the declaration, or call it where it was meant to be called | silencer `^//lint:(ignore\|file-ignore) ([^ ]*,)?U1000(,[^ ]*)?( \|$)` | `` slug.go:10:6  func trimDashes is unused `` | H7b, "unused" |
| `wastedassign` | a variable gets a value that every path overwrites before reading it | the first value is dead and makes the reader think it matters. | declare the variable with var instead (var port int), or remove the first assignment | - | `` pick.go:5:2  assigned to port, but reassigned without using the value `` | H7b, "wastedassign" |
| `recvcheck` | one type mixes pointer and value receivers | a value-receiver method works on a copy, so callers can read or change a stale value. | give every method of the type the same receiver kind, usually a pointer: func (c *T) | - | `` recvcheck.go:4:6  the methods of "Counter" use pointer receiver and non-pointer receiver. `` | H7a, 1.12 |
| `copyloopvar` | a loop variable is copied with x := x | since Go 1.22 each iteration has its own variable, so the copy is dead code that suggests a bug that is not there. | delete the line x := x | - | `` copyloopvar.go:8:3  The copy of the 'for' variable "name" can be deleted (Go 1.22+) `` | H7a, 1.16 |
| `durationcheck` | two time.Duration values are multiplied | the result is the wait times a billion or more, not the wait that was meant. | multiply a plain number by the unit, time.Duration(n) * time.Second, or use the Duration as it is | - | `` durationcheck.go:7:13  Multiplication of durations: `seconds * time.Second` `` | H7a, 1.14 |
| `gocheckcompilerdirectives` | a //go: directive is misspelled or has a space before go: | the compiler and go generate ignore it without an error, so it silently does nothing. | write the directive as //go:<name> with no space, spelled as in the Go documentation | - | `` gocheckcompilerdirectives.go:12:1  compiler directive unrecognized: //go:genrate `` | H7a, 1.15 |
| `goimports` | an import block is not as goimports writes it, such as an import of a package whose name differs from its folder | one form of imports keeps diffs small and shows which package a name comes from. | go tool floor fix | formatter | `` shout.go:4:1  File is not properly formatted `` | H7b, "goimports" |
| `misspell` | a comment, string or name holds a common English misspelling | misspellings make documentation, messages and searches harder to use. | correct the spelling as the message gives it | - | `` recv.go:3:34  `recieved` is a misspelling of `received` `` | H7b, "misspell" |
| `nilnesserr` | after checking one error, the code returns another error variable that is nil there | the caller sees success although the call failed. | return the error that the if statement just checked | - | `` nilnesserr.go:16:3  return a nil value error after check error `` | H7a, 1.5 |
| `nolintlint` | a suppression is not in the one form or suppresses nothing, or a comment silences a rule outside //nolint | a bypass that is not in the one form is easy to miss in review, and a stale one hides the next real finding on its line. | write //nolint:<rule> // <reason> at the end of the line it is for, naming only rules of this floor, or delete the comment | - | `` main.go:10:12  suppression `//nolint:errcheck` gives no reason; the one form is //nolint:<rule> // <reason>, at the end of the line it is for `` | H7b, "nolintlint", candidate a; the finding is the scan's (Task 7) |
| `reassign` | code assigns a new value to an error variable of another package | every errors.Is check against that variable, in all packages, then changes meaning. | declare your own error variable in your package and leave the other package's variable alone | - | `` reassign.go:9:2  reassigning variable ErrNotExist in other package os `` | H7a, 1.13 |
| `unconvert` | a value is converted to the type it already has | the conversion does nothing and hides what the types really are. | remove the conversion | - | `` size.go:7:17  unnecessary conversion `` | H7b, "unconvert" |
| `usetesting` | a test calls os.Setenv, os.MkdirTemp, os.CreateTemp or os.Chdir instead of the testing method | the change outlives the test and leaks into the tests that run after it. | use t.Setenv, t.TempDir or t.Chdir, as the message says | - | `` mode_test.go:9:12  os.Setenv() could be replaced by t.Setenv() in TestCurrent `` | H7b, "usetesting" |
| `vulnerabilities` | a dependency or the standard library has a known vulnerability whose fix is published | a published vulnerability is the first thing an attacker tries, and its fix is there to take. | (from the tool) | tool govulncheck | `` GO-2026-0201  example.com/parser v1.4.0  FAIL  past grace since 2026-01-19 ``; `` Called from load.go:9 ``; `` Fix: go get example.com/parser@v1.4.1 `` | made up (Task 16); tried under go1.27.3 and go1.26.0, H8, point 8 |

`nolintlint`'s finding is gofloor's own (G21): golangci-lint's `nolintlint` at its defaults reports
no missing reason (H7b, "nolintlint", candidate a). `nolintlint-unused` (H7b's fixture, candidate b)
proves "matches nothing" by proof 1 alone, with the expected text
``main.go:13:25  directive `//nolint:errcheck // printing to the console cannot fail here` is unused for linter "errcheck"``.

## Decisions that need the maintainer's word

Each was a place where the plan would build what the spec then did not say, or said otherwise:
what is built, why, the alternative, the cost if wrong, and the spec's place. Tasks cite them as W1
to W34.

**Confirmed by the maintainer on 2026-11-22: W1 to W34, as built.** The costs each names were put to
the maintainer with the plan; their answer was "Sure, seems all roughly as expected." The spec
states the decisions since `014f1d1`, but for W30's texts, which are under "The rows" and in the
ledger file; the wording is under "Spec wording this plan assumes"; the two variables that W5's
entry gained were confirmed by the maintainer on 2026-11-24, as the entry says.

- **W1. A table of tools; a row names its tool** (G1). Built: `ledger.json` has a list `tools`
  (name, module, package, version, toolchain); a row's `tool` names one, `go` or `gofloor`; a row
  holds no version or toolchain. Why: 33 rows would repeat one pin, and a run needs it once.
  Alternative: 9.2 as the spec then had it, each row with its pin, and a test that they agree. Cost
  if wrong: a move of fields. Spec 9.2.
- **W2. No `-trimpath`; "the same build" names its limits** (G2; H6, item 7). Built: a tool's
  build as 14, point 22 chose, without `-trimpath`. The bytes of a build then hold the paths of the
  module cache and of the toolchain, so two machines, or two users of one machine, get different
  bytes. Alternative: `-trimpath`, not tried with the two tools. Cost if wrong: a reproducibility
  claim that holds only on one machine's paths. Spec 8, mechanic 2; 14, point 22.
- **W3. Where a tool lives** (G3). Built: `<cache>/tools/<name>@<version>/<toolchain>-<goos>-<goarch>/<name>`,
  folders 0700; the system and the architecture are in the name, since a cache folder can be shared
  between machines (H6, item 10). Alternative: the spec's wording then, "once for each version and
  build toolchain", without the host. Cost: none known. Spec 8, mechanic 1.
- **W4. A build beside the final name, then a rename; no lock** (G4; H6, items 1 to 5). Built: rules
  of Task 3. Why: `go install` straight into the final folder writes in place when the temporary
  folder is on another file system, a killed write leaves a cut-short file under the final name, and
  the next `go install` keeps it; the rename never showed a partial file in 160 installs and 104
  kills. Alternative: a lock, which the standard library lacks on Windows. Costs: a killed build
  leaves its `build-*` folder (up to 58 MB) until a later build or run of that tool in that folder,
  more than an hour after the folder was last written, which removes it whether the tool's file is
  there or not; Go's own work folders stay in the temporary folder; builds for older toolchains are
  never removed; on Windows a rename over a running tool fails and the run uses the file there
  (read, not tried). Spec 14, point 13.
- **W5. A tool's run environment** (G5). Built: the target's variables; `GOROOT` set to the module's
  toolchain's folder and `PWD` set to the module's folder, both confirmed by the maintainer on
  2026-11-24; the `bin` folder of the module's toolchain first on `PATH`, read with `go env GOROOT`
  with `GOROOT=` in place of an inherited one, since the command prints an inherited `GOROOT` as it
  is; `GOPACKAGESDRIVER=off`; no `GOVERSION`; for golangci-lint its cache beside the tool's file, and
  neither `GOLANGCI_DIFF_PROCESSOR_PATCH` nor `GOLANGCI_LINT_CACHEPROG`. Why: go/packages asks the
  Go version with `GO111MODULE=off`, which ignores `GOTOOLCHAIN`, and a govulncheck built by
  go1.26.0 failed on every module with the host's go1.27.3 first (H5, section 5); each removed
  variable changes silently what a tool reads or reports (H2, items 5, 9, 10; H5, section 8). A
  `GOROOT` inherited from the environment can name another toolchain, which the module's own `go`
  would then read; without `PWD` golangci-lint names a file by the path with links resolved, and a
  stale suppression passes in silence. Alternative: pass everything through. Cost: one more Go
  command per tool run; a machine that relies on a packages driver (Bazel) cannot use one here;
  `GL_DEBUG`, `FAIL_ON_WARNINGS` and `GL_TEST_RUN` still pass, and each gives a loud error, not a
  silent pass (H2, item 9). Spec 8, the paragraph on the environment.
- **W6. No cache folder makes `lint` and `vulnerabilities` `error`** (G6). Why: the list of gaps of
  5.1 is fixed, and 4.4 names "a tool could not be had" as exit code 2. Alternative: build the tools
  into a temporary folder of the run and remove it after: a build on every run. Cost: on such a
  machine the floor cannot pass, while `compromised` there is only a gap. Such a machine is rare:
  with neither `HOME` nor `XDG_CACHE_HOME` set the Go command itself builds nothing unless `GOCACHE`
  is set (H9, item 2: `build cache is required, but could not be located`, exit code 1, under both
  toolchains). Spec 4.4; 5.1; 8, "Where gofloor writes".
- **W7. Where the configuration and golangci-lint's cache are written** (G12). Built:
  `<cache>/lint/config-<hex>.json`, named by its content, through a rename; golangci-lint's cache in
  `cache` beside the tool's file. The Go command and govulncheck also write Go's telemetry counters
  under the user's configuration folder (H2, item 9; H5, section 8), which gofloor does not stop.
  Alternative: one fixed name, which two gofloor versions running at once would share. Cost: one
  small file per distinct configuration, never removed. Spec 8, "Where gofloor writes".
- **W8. gofloor judges the form of a suppression itself** (G16). Why: golangci-lint's filter, which
  suppresses, and `nolintlint`, which reports, read a directive by two rules, and the differences are
  silent bypasses (H3, sections 1, 3, 4), against 2, point 2. Alternative: `nolintlint`'s strictest
  settings, which still miss three slashes, `all` in a list, its own name and names that are off.
  Cost: a second reading of directives, which must follow the filter's grammar exactly. Spec 7, rule
  6.
- **W9. What a suppression is** (G17): exactly what the filter honours, read from its source (H3,
  section 4). Alternative: `nolintlint`'s grammar. Cost: a filter change in a later golangci-lint
  needs this grammar changed; the tests take H3's tables. Spec 7, rules 6 and 7.
- **W10. The one form** (G18): `//nolint:` then one or more lint rules of the ledger in use, lower
  case, joined by commas with no space, not `nolintlint`, then ` // ` and a reason with a character
  one can see, at the end of the line it is for and not reaching the next line (W11, W34). Every
  other suppression is a finding, one per suppression, its first fault in a fixed order (J7). Why:
  each other form is a hole (H3, sections 3 and 4). Alternative: one rule per suppression, as the
  spec's example writes it. Cost: a finding of `nolintlint` itself can never be suppressed. Spec 7,
  rule 6.
- **W11. A suppression on a line of its own is a finding** (G18). Built: no code stands before the
  suppression on its line; a comment before it does not count, wherever that comment begins (J36).
  Why: golangci-lint applies it to the whole next node, up to the whole file (H3, section 2), and
  rule 6 says "on the line it is for". A trailing suppression is not held to its own line either: it
  can reach the next line (H8, finding 1), which W34 makes a finding of its own. Alternative: accept
  it and print how far it reaches. Cost: a finding on a line that cannot take a trailing comment (a
  line that ends inside a raw string) is suppressed only after the code is rearranged. Spec 7, rule
  6.
- **W12. `nolintlint` at its defaults, used for "matches nothing"** (G18). Its other reports are
  printed as they come, so a space after `//` is reported twice, by the scan and by `nolintlint`.
  Alternative: its strict settings, which report part of what the scan reports, twice. Spec 9.5.
- **W13. "Matches nothing" is the intersection over the tag sets that compile the file** (G19; H3,
  section 7): a report is a finding only when every run whose tag set compiles the file gave it, for
  that file, line, column and rule. A name that is off, unknown or in capitals is never reported
  unused by golangci-lint; the one form refuses such names first. Alternative: a report from any one
  tag set is a finding; a suppression that is needed under one tag set only could then never be
  kept. Spec 14, point 6; 7, rule 6.
- **W14. Generated files stay left out, and the `lint` line counts them** (G20). Why: with
  `disable` a repository with generated code cannot pass, and ineffassign, staticcheck and unused
  leave such files out whatever the setting (H3, section 5). Alternative: print each generated
  file's path, as section 5, rule 7 does for a skipped folder; a repository with much generated code
  then prints a long list on every run. Cost: a hand-written file with the generated header is not
  linted and its suppressions are not counted; only the count on the `lint` line and the header in
  the diff show it. That is a bypass with no written reason, against section 2, point 2, of the same
  kind as the skips of section 14, point 18, for which a reason is not decided either. Spec 2, point
  2; 5, rule 3; 7, rule 1; 14, point 18.
- **W15. Other comments that silence a rule are findings of `nolintlint`** (G21): a linter's own
  directive (each row's patterns), a `//line` or `/*line` comment, and a generated-code line outside
  a comment before the package clause. Why: each silences findings with nothing printed (H3,
  sections 5 and 6). The patterns of `nilerr`, `bodyclose` and `exhaustive` take as a space every
  rune for which `unicode.IsSpace` holds, as those linters do (H8, finding 2: a corpus of 12,825
  comment forms against each linter's own parse; these three patterns miss none and take none).
  `unused`'s pattern reads `//lint:` exactly, as staticcheck does, and `makezero`'s misses no form
  that makezero honours (H8, finding 2 and its table of facts, read).
  `unparam`'s pattern, `Code generated|DO NOT EDIT`, is unanchored: a hand-written comment that is
  not itself a suppression and holds either phrase is a finding, and a generated-code line at the
  file's first column keeps its `GeneratedLine` finding and text (Y16). A pattern may also match a
  comment its linter would not honour where it stands (`//exhaustive:ignore` at the end of a
  `switch` line; two forms of makezero's `nozero`); the finding then asks for a deletion that
  changes nothing. Alternative: leave the linters' own directives alone, a silent bypass; or switch
  each linter's directive off by a setting, which only some linters have (not tried). Cost: a
  repository that uses `//line` or `//lint:ignore` by hand has findings to clear. With the row
  switched off none is reported, and the row's fixture is gofloor's own finding. Spec 2, point 2; 7,
  rule 6.

**The skips left unpatterned** (Y17, and Y16 for the last).
Seven skips of golangci-lint's linters are accepted, not patterned, six of them read from a comment,
because no pattern can single them out, or a pattern would make legitimate code fail the floor,
where a silencer finding cannot be suppressed: A1, unparam's twin declaration in a file that no tag
set compiles, which is what its check is for, and the twin shows in the diff with the `build` line's
count; A2, unused's `//go:linkname`, which has a real effect and shows `import _ "unsafe"` in the
diff, and to which `unparam`'s accepted linkname skip joins (Y16); A3, modernize's version gate,
where the `//go:build` line changes the file's semantics; A4, modernize's `omitzero`, where a
`+kubebuilder:` marker means something to controller-gen, so a pattern would fail every kubebuilder
project; A5 and A7, modernize's `embedlit` and staticcheck's S1008, which trigger on any comment, so
no pattern can single them out, and they protect a comment from a fix; and A6, dupword's skip of an
`// Output:` group in a test file, which `go test` reads in examples and no pattern can tell from
another file. Each leaves a bypass an author can take with a visible line and no written reason
(spec 2, point 2), and each is listed here for the maintainer. Placed with W14 and W15.

- **W16. The count on every run, and a file it cannot read** (G22). Built: every run of `check` that
  reaches the checks scans every module first; a suppression counts once for each distinct name as
  the filter reads them, or once under `all`; generated files are left out; a file that cannot be
  read stops the run with exit code 2. The total is the sum of the counts by name, so a suppression
  that names two rules adds two (plan 1's `report`). Why: a count that leaves a file out is wrong.
  Alternative: count what can be read and make `lint` an `error` that names the file. Cost: a run of
  `check tidy` reads every Go file; one Go file that cannot be read stops every check of the run, so
  the author sees no other failure (against 5, rule 1's one pass). Spec 7, rule 7.
- **W17. How the gap of the Go database is told** (G24). Built: a failed run is the gap only with
  the address `https://vuln.go.dev` and a line `govulncheck: fetching vulnerabilities: Get "`; with
  any other address govulncheck gives one line for every cause (H5, section 6). Alternative: every
  failed fetch is a gap; a wrong address or a broken mirror would then pass outside CI with exit
  code 0. Cost: if Go's `net/http` changes its error's form, a gap becomes an `error`, which is
  loud; a mirror can never be a gap. Spec 6.2, rule 6; 5.1.
- **W18. An advisory with a fix and no publication date gofloor can read** (G26) is a check that
  could not run, unless another advisory fails. Alternative: the fixed version's date alone. Cost:
  exit code 2 for every adopter on the day the database publishes such a record. Spec 6.2, rule 2.
- **W19. The failing advisories are a group of the row `vulnerabilities`** (G27), so that the row's
  reason prints (7, rule 5) and its proofs are every other row's; warnings print under it. The
  spec's first example showed no heading and no `Why:` line; it now has them (7, the first example,
  in `014f1d1`). Alternative: lines without a heading, and a proof of their own. Cost: every failing
  run of `vulnerabilities` prints a heading and a `Why:` line more than the spec's first example
  had, and the failing advisory's lines sit two spaces deeper; the example changed as this entry
  says. Spec 7, the first example; rule 5.
- **W20. govulncheck misses a call made only by a test file of the package itself** (G28).
  govulncheck keeps one package for each import path, so with `-test` it reads an external test
  package (`package x_test`) and skips the test files of the package itself (H5, section 5). Built:
  nothing more; said so. Cost: a vulnerable function that only a test file of the package itself
  calls is not seen as called; when only such a test file imports the module, the module is not in
  govulncheck's list at all and its advisories are not reported at any level, under either profile.
  Alternative: a second reader of the test files' imports beside govulncheck, not built and not
  tried. Spec 6.2, rule 5; 2, point 2.
- **W21. Advisories for the Go command are never reported** when source is scanned (G28; H5, section
  3), so only the standard library's case of 6.2 arises. Cost: an advisory against the Go command,
  such as the seven of section 16 fixed in go1.27.4 and go1.26.11 that let a build run code through
  cgo or the linker, never fails or warns, whatever the module's toolchain. Alternative: gofloor
  reads the database's entries for the Go command itself and compares them with the module's
  toolchain; not built and not tried: a second reader of the database beside govulncheck. Spec 6.2,
  rules 2 and 4.
- **W22. No time limit on govulncheck** (G28). A server or proxy that accepts and never answers
  hangs the run until the CI job's limit (H5, section 6). A run that the job's limit kills prints no
  `Result:` line, which the instruction file of section 10 reads as a run that did not start; a
  local run waits without end. The other side: one limit for the whole run of the tool, which needs
  a number that nobody has measured on a large repository. Spec 6.2, rule 6; 12.
- **W23. One test gives a run the real database's address** (G30), unreachable through a local
  proxy address that refuses, because the words of the gap come only with that address. This departs
  from plan 2's rule that no run is given a real address. Alternative: a unit test with the recorded
  text only, the provoked gap left to plan 4's job; it leaves unproven that a real run reaches the
  gap. Cost: a request can leave the machine only if the proxy variables stop reaching govulncheck:
  the test would then fail, after one request for the database's index to the real address, which
  holds nothing of the repository. The port the test just closed could also be taken by another
  local process before the dial; the request then stays on the machine. Tried with no network (H8,
  point 6): the request went to the proxy and nowhere else. Spec 9.3, the provoked gaps.
- **W24. `fix` applies a tidy module file and formatting, and no lint rule's own fix** (G40). Why:
  `run --fix` changed what programs do (errorlint; misspell renamed identifiers and broke a build),
  said "0 issues" while fixable findings stayed, needed a second pass, judged a fix under one tag set
  only, followed a `//line` comment out of the module, and exited 0 when it could not write (H4,
  sections 2, 4, 6, 7). This removes "the lint fixes that are safe to apply" and the sentence on
  packages that do not load from 4.2, and the note's "fixable" counts formatting findings only.
  Alternative: a row-by-row list of safe fixes, run for each tag set, with a second pass and a check
  that every file is inside the module. Cost: an author repairs by hand what golangci-lint could
  have repaired: on rollproof 51 of the 111 findings it can fix (all but gofumpt's 60; sections 3
  and 9.5), on the canary 83 of 95. An upgrade whose new findings golangci-lint could fix then needs
  a change beyond what `fix` writes, which section 13.4 counts as hand repair against version 1. A
  hard link among the files is written through (not detected; J29). Spec 2, point 6; 4.2; 5, rule
  9; 7, the first example; 10; 13.2, step 3; 13.4.
- **W25. The output of `fix`** (G42): "Fixed texts", `fix`. Exit code 0 when every fix ran, 2 when
  one could not (4.2). Its wording is the last sentence of "Spec wording this plan assumes", item 3.
  Alternative: `Result: PASS`, which reads as the verdict of `check`. Cost if wrong: one word and
  its tests. Spec 4.2; 7, rules 2 and 11.
- **W26. `ineffassign` and `wastedassign`** report almost every case together (H7b, fact 1); each is
  alone only on a narrow case. Recommendation: weigh dropping `wastedassign`, whose own case (an
  initial zero value) is a matter of style. Built: both. Spec 9.1, point 3.
- **W27. `goimports` and `gofumpt`** report every plain layout fault together (H7b, fact 3);
  `goimports` is alone only on an import's name, and its message does not say so. Recommendation:
  weigh dropping `goimports`. Built: both. Spec 9.1, point 3.
- **W28. `gocheckcompilerdirectives` and staticcheck** both report a space before `go:` (H7a, fact
  2); the former is alone only on a misspelled name. Built: both. Spec 9.1, point 3.
- **W29. `copyloopvar` and `modernize`** both report a copy at the top of a loop (H7a, fact 3); the
  former is alone only when the copy comes later. Built: both. Spec 9.1, point 3.
- **W30. The texts of the 33 rows** ("The rows"). Spec 9.1, point 5; 7, rule 5.
- **W31. A part of its own, `suppress`, for the comments that silence a rule** (G16 to G22).
  Built: `internal/suppress` reads every comment of a module's Go files, counts the suppressions as
  golangci-lint's filter reads them, judges them against the one form, and finds the other comments
  that silence a rule; `checks.Lint` and the command call it. Why: the count is needed on every run
  of `check`, also when `lint` does not run (G22), so it cannot live in the check alone, and the
  grammar is tested apart from golangci-lint. Alternative: the scan in `checks`, with the command
  calling an exported function of `checks`, as section 8's table then had it. Cost if wrong: a move
  of files, no behaviour. Spec 8, the table.
- **W32. A standard-library fix that is not a stable release** (G26). govulncheck's JSON gives such
  a fix in SemVer form, such as `v1.28.0-rc.1` (read in its source, not tried), and
  `go get toolchain@go1.28.0-rc.1` names no toolchain. Built: no date is asked for it; the clock
  starts at the publication, and the clock line says that the fix is not a stable Go release; the
  `Fix:` line names no command: `Fix: raise the toolchain line to a stable Go release that holds the
  fix (govulncheck names <fixed>)` ("Fixed texts"). Such an advisory fails after its grace period
  with no fix that gofloor accepts until a stable release holds it (6.2, rule 2 with 14, point 11);
  the only relief is a longer grace period (6.2, "Not built yet"). Why: a printed command that
  cannot work is worse than none. Alternative: count such a fix as no published fix, so that it
  warns and never fails; the spec's 6.2, rule 2 chose the clock at the publication. Cost if wrong:
  in a rare case the reader gets no command to paste. Spec 6.2, rules 2 and 4; 14, point 11.
- **W33. The location line of an advisory** (G27). Built: the require line is printed as its place,
  `Required at <go.mod's path>:<line>`, because the module and the version are on the advisory's
  first line; it is printed for every advisory of a module that is not `stdlib` and has no call
  site. The standard library has no location line below the called level, and its `Fix:` line names
  the command, or, for a fix that is not a stable Go release, says to raise the toolchain line
  (W32). Alternative: the line's text as `compromised` prints it, and
  `Toolchain at <go.mod's path>:<line>` for the standard library. Cost if wrong: one text and its
  tests. Spec 7, rule 5.
- **W34. A suppression that golangci-lint would stretch to the next line is a finding** (G18; H8,
  finding 1). golangci-lint applies a suppression also to a node of the next line that starts in
  the column where the suppression's comment group begins: an expression of the next statement, or
  the trailing comment of the next struct field or constant, which gofmt puts in that column. Tried
  under both toolchains, in gofmt-clean code: an errcheck finding and two `unused` findings of the
  next line were gone, and neither golangci-lint nor `nolintlint` said so. Built: the scan parses
  the file and gives the finding `NextLine` by golangci-lint's own test; an empty line after the
  suppressed line ends the reach (tried), and the message says so. Why: a suppression that hides a
  finding of another line, with no reason written for it, is a bypass that does not show (2, point
  2). Alternative: accept the stretch and say so in the README; the count then says one suppression
  where two findings are hidden. Cost: an author can get this finding by a coincidence of columns,
  with nothing wrong on the next line, and must then leave an empty line; how often is not
  measured. One test of this plan's own draft met it by chance (Task 7,
  `TestAWholeLineAndASignature`, whose function is renamed for it). The scan parses every Go file of
  a module in full. Tried on 2026-11-24 on linux/amd64 with go1.27.3, with golangci-lint 2.15.0
  built by gofloor: 18 shapes, 36 formatted modules; every suppression that silenced a finding on a
  later line was reported by the scan (`NextLine` or `OwnLine`), because a suppression that is a
  trailing comment is always the last comment of its group, so the line the scan tests is the line
  the tool stretches from. Spec 7, rule 6; 2, point 2.

## Choices the plan makes

Each changes nothing the spec fixes. Tasks cite them as J1 to J37.

- **J1.** A row's fixture folder is named after its rule (`testdata/fixtures/<rule>`), and
  `nolintlint-unused` is the second fixture of `nolintlint`; the proofs take a fixture's name from the
  last element of its path.
- **J2.** `settings.Visible`, plan 2's reason rule, is exported for the scan rather than copied.
- **J3.** `repo.Module.BuildFiles` holds the rule of which files the Go command may build, for the
  tag sets, the scan and `fix`.
- **J4.** `suppress.Finding` carries a `Fault`; `checks` writes the words and escapes them, since
  `suppress` cannot import `checks`.
- **J5.** `lint` scans its module itself, and the command scans every module for the count, so each
  file is read twice in a run of `check`; the files are small.
- **J6.** The count takes each distinct name of a suppression once and leaves out an empty name (a
  trailing comma), which matches nothing. The total is the sum of the counts by name, so a
  suppression that names two rules adds two (plan 1's `report`).
- **J7.** The order of the faults of a suppression and their texts ("Fixed texts"), with `NextLine`
  after `OwnLine`.
- **J8.** A `//line` comment is any comment that begins `//line ` or `/*line `, wherever it stands.
- **J9.** A file whose package clause does not parse is not generated.
- **J10.** `TagPlan.Compiles` is an exported map; a file absent from it takes every set in G19's
  rule.
- **J11.** A tool's run reads `go env GOROOT` each time; no memo across modules.
- **J12.** `Pinned.Run` builds a missing tool on demand; `Pinned.Folder` names its folder for G7's
  line.
- **J13.** The configuration is compact JSON from ordered structs; temporary files of killed runs are
  not removed.
- **J14.** `fix` passes at most 30000 bytes of file arguments per call, each file as `./<path>`
  (`golangci-lint fmt ./-x.go` formats the file: tried, H8, point 1).
- **J15.** `fix` reports what changed by comparing each file's bytes before and after, or, for
  `lint`'s fix, a hash of them; `tidy`'s successful standard error is not shown.
- **J16.** `fix` stops where `check` stops before its checks, but for the count of suppressions, which
  is `check`'s, and prints the same header.
- **J17.** `fix`'s last line on success is `Result: DONE`.
- **J18.** An advisory below the policy's level is neither printed nor counted.
- **J19.** The note says `inside grace` when nothing is past grace, and `inside it` after
  `past grace`, as the spec's example has it.
- **J20.** The standard library prints as govulncheck names it, `stdlib v1.27.3`.
- **J21.** Each call site govulncheck gives for an advisory gets its line, sorted by file and line.
  govulncheck gives one representative call stack for each vulnerable symbol in each run, so the
  lines name some calls, not all, and runs of different tag sets can name different ones (H8,
  finding 5).
- **J22.** Advisories print in ID order, then module order.
- **J23.** The real database's address is `checks.GoVulnDB`, one constant that the check needs to
  tell the gap and that `main` passes; the gap's test takes it from there. The brief named `main`'s
  constant; the check cannot import `main`.
- **J24.** `floortest.VulnDB` writes the database's index from the advisories, with the last fixed
  event of a module's ranges as its `fixed`.
- **J25.** The clock line is a line of its own under the advisory's first line.
- **J26.** `Shared.Now` and `Shared.Dates` are two fields; `DateLookup` takes the module's Go
  command.
- **J27.** The fixture of `vulnerabilities` keeps its code at the module's root, so that its expected
  text holds no separator.
- **J28.** A message of govulncheck's stream with a key gofloor does not know makes the run one that
  could not run.
- **J29.** `fix` does not detect a hard link among the module's `.go` files, which `fmt` writes
  through (H4, section 7), nor a `go.mod` or `go.sum` that is a hard link, which `go mod tidy` would
  write through (not tried; H9, item 1 tried a symbolic link). A guard asks about the name when the
  module's files are listed, not about the object a tool opens when it writes, so a name that
  changes after the listing is not seen.
- **J30.** How the suite gets a built tool: each test package that needs the real tools builds each
  tool once for the test process by `tools.Build`, from the machine's module cache used as a file
  proxy (`floortest.ToolProxy`; T1c; H8, point 6), never inside a run of gofloor under test; a
  missing module fails the test with the two commands that fetch it (`FetchHint`, not tried); the
  measured cost is about 10 s of wall time (98 CPU seconds) for golangci-lint the first time a
  toolchain builds it on a machine, and under 1 s after while Go's build cache holds it (T1; T1b).
- **J31.** `floortest` holds the one build's folder, its `sync.Once` and its removal (`Tools`,
  `RunTests`), where G9 gave it only the environment of the build; it still imports nothing of
  gofloor.
- **J32.** `nilerr` is silenced by `//lint:ignore` alone, since its source reads no
  `//lint:file-ignore` (`gostaticanalysis/comment` v1.5.0, read), where G21 named both; and the
  generated-code line also takes `// Created by cgo - DO NOT EDIT`, from staticcheck's source.
- **J33.** `fix` leaves a `go.mod` or `go.sum` that is not a regular file as it is, and says so:
  `go mod tidy` writes through a `go.mod` that is a symbolic link to a file outside the module (H9,
  item 1).
- **J34.** `Build`, `Pinned.Run` and `writeLintConfig` refuse a folder that is not absolute, as plan
  2's loader of the archive does; a zero `Pinned` would otherwise build into the working folder of
  the test process, inside the repository.
- **J35.** `Scan` returns an error for a silencer that is not a regular expression; the ledger's
  test rules one out of the embedded ledger, so no path is masked.
- **J36.** `OwnLine` means that no code stands before the suppression on its line; its message is
  not exact for a suppression whose comment group begins on the line above after an open
  parenthesis, which covers that line (H8, finding 1).
- **J37.** A check's Fix runs in a module with no packages too: neither fix loads a package (4.2;
  5, rule 7).

## Changes made while the plan is executed

The controller ruled on Y1 to Y22 while the tasks were built, on Y23 and Y24 after them, and on Y25
to Y38 in the final fix wave. Each is built, and each names what made it: its task, the sweep, the
hygiene pass, or the part of the wave. The task files are as they were approved; where they differ
from this section, this section says what the code does. This README cites them as Y1 to Y38. They
were not put to the maintainer one by one: the final report lists them for the maintainer's word.

- **Y1. An `osv` message that comes twice reads as one** (Task 14). The real run printed six
  advisories twice, as equal copies. Equal copies read as one; two copies of one ID with different
  `published` values are an error of `readVulnRun` in the form `message <n>: <what>`, `n` the second
  copy's number. Why: the grace clock counts from `published`, and a silent choice between two
  dates could pass an advisory past its grace; a loud failure is preferred.
- **Y2. The citation sweep** (Task 2's review; the sweep after Task 20). (a) Through the tasks, the
  briefs' code blocks and the Interfaces comments stay byte for byte, but for `gofmt`'s spacing
  (Y8), so that a program keeps proving the transcription. (b) From Task 3 on, a comment an
  implementer writes and its commit message cite the spec or the README's own W and J items, never a
  G number or a trial; rule 4 of the build's implementer rules says so. (c) After Task 20 one sweep
  replaced every G, T and H citation in the Go files under `cmd` and `internal` with the spec place,
  the README item or a plain statement, before the hygiene pass and the whole-branch reviews; a
  program checked that the sweep changed comments and one test message only. Why: a citation that no
  tracked file defines misleads a reader. With it, the sweep's round corrected three comments of the
  plan's own test blocks: `TestAnAdoptersGolangciFileChangesNothing` (no configuration file of the
  module is read), `TestScanCounts` (which files the scan does not read), and
  `TestEachToolsToolchainIsItsModuleFilesGoLine` (a tool's toolchain).
- **Y3. Three tests of `Build`, and code -1 for a missing built file** (Task 4). Task 3's two minors
  pass to Task 4, which moves the folder's name into a function shared with `Folder`: three tests
  outside the brief's blocks (the refusal for toolchains that do not compare, with no call, nothing
  made and `Folder` empty; the folder named by the later toolchain, from `Build` and from `Folder`;
  `go install` exits 0 and leaves no file) and the one-line change that gives code -1 when the
  built file is missing. Why: a slip in that refactor would leave the suite green. `os.MkdirTemp`
  failing stays untested: no test provokes it in a way that holds on the three systems.
- **Y4. A tool's run sets `GOROOT`** (Task 4). A `GOROOT` inherited from the environment can name
  another toolchain, and the module's own `go` then reads that toolchain's standard library;
  setting it also gives golangci-lint, which reads `GOROOT` itself, the right value. The
  `go env GOROOT` that names the folder runs with `GOROOT=` in place of an inherited one, since the
  command prints an inherited `GOROOT` as it is, even another toolchain's. It changes the
  section 8 sentence, the Global Constraint's sentence on a tool's run and W5; the third sentence of
  `Run`'s comment in Task 4's Interfaces block is superseded by the code's comment
  (`internal/tools/pinned.go`, `Pinned.Run`). The maintainer confirmed the two variables on
  2026-11-24, and the spec states them since `014f1d1`.
- **Y5. The `PATH` test's fake prints a folder absolute on every system** (Task 4). The brief's fake
  printed `/cache/...`, which `filepath.Abs` gives a drive letter on Windows; it now prints a folder
  under `t.TempDir()`. Nothing else of the brief's block changed.
- **Y6. The stand-in `go` gives the real `go` the real `GOROOT`** (Task 5). `Run` now puts the fake
  folder into the tool's `GOROOT`, so the stand-in of `TestGolangciLintsTargetIsTheToolchain` runs
  the real `go` with `GOROOT` set to the real toolchain's folder, two levels above the file
  `FLOOR_TEST_REAL_GO` names, and the same environment otherwise. A consequence of Y4.
- **Y7. `modproxy.go` joins Task 5's files** (Task 5). The `PATH` entry, the read of `GOMODCACHE`
  and the file address exist once in `floortest`; `GOMODCACHE` is read once in a call of
  `ToolProxy`, and the `Fatalf` of that read prints the Go command's standard error. A test ties
  `FetchHint` to the ledger's pins: `TestTheFetchHintNamesThePins` replaced an earlier, weaker test,
  and `internal/tools/real_test.go` joined Task 11's files. Why: a copy of three pieces would drift,
  and two tests of one fact add nothing.
- **Y8. `suppress.go` joins Task 7's files, and `gofmt` wins over a block's spacing** (Task 7, which
  also takes Task 6's three minors; the spacing from Task 6 on, in every later task). `Finding`'s
  fields `Text` and `Name` share one line as the Interfaces block gives them, and two tests outside
  the brief's blocks pin that a file that does not parse is still read and counted, and that a
  generated file with a syntax error after its package clause is still generated. From Task 6 on,
  where `gofmt` moves the spaces before a trailing comment of a brief's code block, `gofmt` wins and
  the block is no longer byte for byte in the file; the transcription program searches each Go block
  as `gofmt` prints it and says which form it found. Why: the gate wants `gofmt -l` empty, and a
  file that does not parse must not lose its comments.
- **Y9. The count's names are escaped where they are built** (Task 8). `report` passes each name
  through `checks.Printable` where it builds the line `<name> <count>`, and a test pins it with a
  name that holds a tab. Why: a name is the repository's own text (a suppression can give the name
  `errcheck reason`), and spec 7, rule 11 says that such a text is escaped where it is built. The
  names stay sorted as they are read.
- **Y10. Task 8's three minors, in one fix round** (Task 8, as a new commit). A stop test for a
  silencer that is not a regular expression, with a tab in the pattern and a ledger of the test's
  own, which fails when the escape is dropped from the stop and does not depend on a Go release's
  wording of the error; a test with a root module and a nested module, one suppression each, whose
  count reads `unused 2`; and the package comment of `report`, which now names a suppression's name
  among the texts it escapes where it is built. Why: Tasks 11 and 16 edit the scan's loop in
  `cmd/floor/run.go`, and a slip there would leave the suite green.
- **Y11. A ledger with no settings and no formatter** (Task 9). One more test in
  `lintconfig_test.go`: a ledger whose lint rows have no settings and no formatter gives a document
  with no `settings` key under `linters` and no `enable` key under `formatters`, while both
  `exclusions` stay. Why: the brief's table says "left out" for both and its test builds only the
  form with the key left out, and Task 10's stand-in ledger has rows without settings.
- **Y12. A `Pinned.Run` error with two tag sets** (Task 10). One more test: `error`, the note
  `golangci-lint could not be had`, the error's lines in `Text`, golangci-lint never run, and the
  check stopped at the first set. Why: the brief's commit table credited a test with this row that
  never provokes it, and a slip would leave the suite green.
- **Y13. A stale suppression passed in silence, and `lint` fails closed** (Task 10). A report that a
  suppression matches nothing, whose file has no path inside the module, makes that run one that
  could not run, with the first line `<command> reported a file outside the module:` and the file on
  the next line. `Pinned.Run` sets `PWD` to the module's folder on every system, with a unit test
  that the tool's environment holds it and one real run of golangci-lint on a module reached through
  a symbolic link, which asserts that the file name lies under the link's path. Why: for a nested
  module, a temporary folder on macOS or a home folder reached through a link, golangci-lint names
  the file under the resolved path, the key misses `Compiles`, every set is asked, and a report only
  the compiling sets give is dropped. `PWD` was confirmed by the maintainer on 2026-11-24, and the
  spec states it since `014f1d1`.
- **Y14. Task 11's minors 1 and 3, in Task 16** (Task 16). One more test in `cmd/floor` runs a whole
  `check` through `runFloorIn` with the test's cache folder on a copy of `clean`, and expects exit
  0, the module's paths and contents unchanged, and exactly one `config-<hex>.json` under
  `<cache>/lint`; the mutation `CacheDir: inv.dir` is shown to fail it. The two comments on what the
  command writes are corrected in `main.go` and `run.go`. Minor 2, the join of the tools' folder,
  is built in the final fix wave by `toolsFolder` in `main`, with a test of the join. Why: the test
  guards section 8's "Where gofloor writes" for every check at once.
- **Y15. The embedded silencers are checked both ways** (Task 13, taking Task 12's minor 1).
  `TestTheEmbeddedSilencers` gains the reverse check that every embedded row with silencers is in
  its helper's list, with a mutation shown. Why: a silencer on a row outside the helper's list
  passed unseen, and Task 13 changes this very test.
- **Y16. The `unparam` row's silencer, and `//go:linkname` accepted** (Task 13, fix round 1). The
  row gains one silencer, `Code generated|DO NOT EDIT`, unanchored, so the scan reports every
  comment in a hand-written file that is not a suppression and holds either phrase; a comment at the
  file's first column that the generated rule takes keeps its `GeneratedLine` finding and text.
  `//go:linkname` is accepted as no silencer: the directive changes what the program links, unparam
  is right that a linked function's signature is fixed from outside, and a pattern would leave
  legitimate linkname code no way through, since a suppression of `nolintlint` is refused. Why: a
  stale suppression must not hide unparam's findings in silence. Cost: a hand-written comment that
  is not a suppression and mentions either phrase is a finding; an author can still silence unparam
  on a function with `//go:linkname f` and `import _ "unsafe"`, visible in the diff and with no
  reason.
- **Y17. Seven skips accepted, not patterned** (Task 13's re-review). They are A1 to A7, recorded
  with W14 and W15, and `//go:linkname` (Y16) joins A2. Why: each is either what its linter is for,
  or triggers on any comment, or would make legitimate code fail the floor. Cost: an author under
  pressure can silence these narrow checks with a visible line and no written reason. No code or
  test changes.
- **Y18. The reading's errors and the published date** (Task 14, fix round 1). A stream with no
  message is an error of `readVulnRun` with the text `no message`, so `vulnerabilities` prints
  `govulncheck printed what gofloor cannot read: no message`; `merge` keeps an empty `published`
  for an ID whose runs disagree, and keeps it on later merges, so that advisory becomes the one
  whose date gofloor cannot read; the reading's errors take the form `message <n>: <what>`, because
  `1th` is wrong English in a text the report prints; and a checked-module frame whose position has
  an empty file name or a line below 1 is no call site. Each of the first two and the last has a
  test and a mutation. Why: the first two would otherwise pass an advisory in silence, and a line
  of `.:0` names no place.
- **Y19. The test's stream begins with a `config` message** (Task 15). `vulnStream` begins its
  stream with a `config` message, as govulncheck's stream does, and `vulnRuns` fails its test unless
  every outcome it gets is `pass` with no note, so the test of the runs per tag set holds on a clean
  run. Why: Y18's `no message` turned the brief's empty stream into a run that could not run, and
  the test would have passed on that error path.
- **Y20. The plan's sentence on govulncheck's filter was wrong** (Task 16, fix round 1). `VulnDB`
  keeps the last fixed event as the index's `fixed`, and fails its test loudly for an advisory whose
  fixed events do not ascend or whose range opens again after its last fix; its comment says why the
  index's `fixed` must be the highest. Why: a wrong `fixed` would hide an advisory and make a test
  that expects none pass for the wrong reason. The plan's sentence that "govulncheck's filter on it
  has no effect" was wrong, as this record says.
- **Y21. One tree helper, and Task 16's minors** (Task 16, fix round 1). `floortest.Tree(t, dir)` is
  used by both tests, and `internal/checks/build_test.go` joins the round, because two copies of the
  "Writes" guard would drift. The round also takes five minors: one clause in each write comment,
  the invocation's comments on `vulnDB` and `dates`, `floortest`'s package comment,
  `TestNoUserCacheFolder` through `testInvocation`, and one `error`-with-`Gap` case in
  `report_test.go`.
- **Y22. `fileURL` escapes a comma** (Task 17). `fileURL` (`internal/floortest/modproxy.go`) builds
  the address through `net/url` and writes `,` as `%2C`, in its own commit before Task 17's, with a
  `floortest` test whose subtest name holds a comma and a bar, and a mutation shown. Why: a test
  name may hold any character, and escaping keeps every caller's parse working.
- **Y23. The suite's time with every row** (Task 20). The three wall times, measured on 2026-11-23
  on linux/amd64 with warm caches, and the time on the `ok` line of `cmd/floor` in each form:
  go1.27.3, 56.4 s (56.210 s); `FLOOR_TEST_TOOLCHAIN=go1.26.0`, 60.7 s (60.472 s); and
  `GOTOOLCHAIN=go1.26.0`, 60.0 s (59.660 s). The plan expected about 60 to 90 s; the first form is a
  little under it.
- **Y24. The hygiene pass** (after the sweep; six readers; comments only, one commit). It corrects
  13 comments in 8 files, gives reasons at the code in two more files and rewraps comments in four
  more: 22 comments in 14 files. The doc comment of `Lint`, which is the Interfaces sentence of
  Tasks 10 and 19, reads as built "Its Run writes only gofloor's cache folder." and names the
  comments that silence a rule, so that Interfaces sentence is superseded on those two points. Its
  six checks are the hygiene pass's checklist.
- **Y25. A name that holds `...` is left out of `lint`'s fix** (Task 19). `lintFix` leaves out of
  the calls, and counts with the generated and non-regular files, every build-file slash path that
  holds `...`, before it asks what the entry is: golangci-lint drops every `...` from an argument,
  so the name it opens can be another file, and that file can be a link out of the module, which
  the tool would write through. The note counts each such file with its reason ("Fixed texts"). A
  read of a file after the calls that fails gives `error`, noted `golangci-lint fmt ran, but a file
  could not be read afterwards`, with the system's error after it, since the run may have changed
  the files. When a later call fails, the warnings of the calls that exited 0 are shown before the
  failure's lines, under the heading `golangci-lint fmt left these warnings:`. A test of the
  stand-in shows that the call's arguments hold no path with `...` and that the note counts the
  file; a real `fix` on a module of `a....go` and a link `a.go` to a file outside it leaves both
  byte for byte as they were and counts the file. No test provokes a file that cannot be examined
  or read before the calls: `lint` reads every build file in its scan before the fix, so the fix
  cannot reach such a file, and the note `golangci-lint fmt could not run` with the system's error
  after it is built by no test.
- **Y26. `go env GOROOT` runs with `GOROOT=` in place of an inherited one** (Task 4). `goRoot` runs
  `go env GOROOT` with `GOROOT=` in place of the environment's value, since the command prints an
  inherited `GOROOT` as it is, even another toolchain's, and the `GOROOT` and the `bin` folder a
  tool's run gets would then name that toolchain (8, mechanic 2). A test with the real Go command
  gives the same folder with an inherited `GOROOT` that is no Go root as it does without it, and
  that folder holds `src`; the suite's real build-and-run test also asserts that govulncheck's line
  names its toolchain.
- **Y27. The tools' folder and a tool's file must be gofloor's own** (Tasks 3 and 4). On Unix,
  `Build` refuses a tools' folder that is there and is not a folder gofloor made (one that is no
  link, is the current user's, and that group or others may not write), and a tool's file that is
  there and is not a regular file of that owner and mode; the error's first line is
  `<name> <version> could not be had: <path> is not gofloor's own (its owner, its mode or its kind)`,
  and nothing is built or run. Why: another account's folder, one that group or others may write, or
  an entry of another kind could hold a tool that gofloor did not build (8, "Where gofloor writes").
  On Windows neither is checked, and an entry at the tool's name is used only when it is a regular
  file. A built tool is made mode 0755 before it is put in place, since a umask of 002 leaves the Go
  command's 0775, which the rule would refuse. A test hands the tools a folder made 0700 by
  `floortest.ToolsDir(t)`; the mode's refusal is provoked and the owner's is not tested.
- **Y28. A tool that could not be had beside a finding fails the check**
  (Tasks 10 and 15). In `lint`, when `Pinned.Run` gives an error beside a finding, the scan's
  included, the error's lines are kept, through `GoCommandText`, as the lines of a run that could
  not run are, and the result is `FAIL`, the error's lines beside the findings and the line that
  names the tool's folder after them (5, rule 10). With a set read and no finding, the result is
  `error`, noted `golangci-lint could not run`; before either, it stays `error`, noted
  `golangci-lint could not be had`. `vulnerabilities` has the same shape: after a run was read, an
  error is shown beside the advisories, and an advisory past grace makes the check `FAIL`; with
  none past grace it is `error`, noted `govulncheck could not run`, and before any run was read,
  `error`, noted `govulncheck could not be had`. Why: a finding or an advisory is not lost in
  silence to a tool that could not be had.
- **Y29. A file that is not a regular file where gofloor reads** (Tasks 2 and 8). `settings.Load`
  refuses a `floor.json` that is there and is not a regular file, as it refuses a link to a missing
  file; the first gives `floor.json: cannot read: <path>: not a regular file`, so a named pipe is
  never opened, and a link to a regular file is still read. `suppress.Scan` asks what each build
  file is before it reads it: a named pipe or a socket listed as a Go file gives `<path>: not a
  regular file`, which `lint` prints under the note `the suppressions could not be read`, and the
  count's stop prints it as its error, with exit code 2. A folder named as a Go file is no
  build-file entry: the loader reads it as a folder, so it is never listed as one, and the Go
  command ignores it. A symbolic link is followed, since the Go command may build the regular file
  it names, and a link whose target cannot be examined gives the read's own error, as before.
  `repo`'s read of the module's Go files refuses a build-file entry that is not regular too, so it
  is not read, and judges it as one Go cannot judge; the Go command waits on a named pipe and fails
  on a socket with an error of its own, so under `check` the count's stop, which reads every build
  file before the checks, is what ends a run on it.
- **Y30. An outcome that is none of the six stops `report`** (Tasks 8 and 18). `judge`, which
  `Write` and `ExitCode` call first, panics with `report: check <check> has the outcome <outcome>,
  which is none of the six` before a line is written; the module's path is added when the run has
  more than one module, and a value that is none of the six words is named by its number. `Write`
  and `ExitCode` give the same text. Why: such a value would otherwise let `ExitCode` return 0 for a
  result that `Write` cannot print.
- **Y31. A report that names a file outside the module is printed once for each file** (Task 10).
  `readLintRun` collects the names in a set, sorts them and prints each once under the heading
  `<command> reported a file outside the module:`; such a report cannot be matched with the tag
  sets that compile its file, so the run is one that could not run and the finding does not pass in
  silence (5, rule 10). A test with three reports for two files, one of them named twice, holds it.
- **Y32. `Pinned.Folder` names no folder when there is none** (Task 4). `Folder` returns "" when the
  `Pinned` has an error or a folder that is not absolute, since no such folder was made; the zero
  `Pinned` gives none too. G7's line names a folder for the author to remove, and with no folder
  there is none to name. Three values, an error, a relative folder and the zero `Pinned`, give no
  folder.
- **Y33. Old build folders are removed when the tool's file is there** (Task 3). `Build` removes the
  tool's folder's `build-*` folders that are more than an hour old before it returns on a tool's
  file that is there, since no other build would come for a stale folder (W4, 14, point 13). A
  test with a tool's file and an old `build-old` folder gets the file, no call to the Go command,
  and no folder.
- **Y34. `lint`'s fix keeps a hash of each file's bytes** (Task 19). `lintFix` keeps
  `sha256.Sum256` of each file in place of the bytes and compares the hash after the calls, so a
  file whose bytes the tool changed is counted; no text changes. Why: the whole bytes of every file
  need not be held for the comparison.
- **Y35. `floortest.VulnDB` refuses an index that could hide an advisory** (Task 16). `VulnDB` fails
  the test when any range's type is not `SEMVER`, and when a module has a fix beside a range that
  ends with an `introduced`, since the index's one `fixed` version cannot hold both; its comment
  and its failure say that a fixed version in this suite's advisories must be dot-separated whole
  numbers and that the helper refuses a prerelease. The test's rows hold it, and the suite's own
  advisories still pass.
- **Y36. One helper for a fixture's go.mod lines, and one for the name of a built tool** (the final
  fix wave). `floortest.GoLines(t, version)` gives the go line and, unless it names the toolchain
  under test, the toolchain line, and `floortest.ExeSuffix()` gives the suffix a built tool's name
  takes; every writer of either rule in the suite uses them, but for `internal/tools/choice_test.go`,
  which writes the rule of `tools.ReleaseToolchain`, not the fixture's, and for one literal in
  `internal/tools/main_test.go` that strips the suffix from the stand-in `go`'s own name and writes
  none. Why: a copy of either rule would drift from the others.
- **Y37. A fix result that is neither ok nor error stops `report`** (Task 18). `WriteFix` calls
  `refuseNotFixes` before it builds any part, and a fix result whose outcome is neither ok nor
  error panics there, with `report: check <check> has the outcome <outcome> in a fix`, the module
  named when the run has more than one and the outcome as `judge` names it (Y30); nothing is
  written. Why: a check's Fix gives those two outcomes, so another is a mistake in gofloor, and
  printing it would end the run `Result: DONE` for a fix that did not run.
- **Y38. A lone carriage return at a file's end is not a line end** (Task 7). The judge of a
  file's comments trims a final `\r` only where a `\n` follows it, as staticcheck's detector of
  generated files strips only `\r\n`, so a generated-code line at the very end of a file with a
  lone `\r` and no line break is no generated-code line: its comment gets the finding of a silencer
  that matches it, and none of a generated line whose text would be false. Why: a lone `\r` is not
  a line end, so the line is no generated-code line, and a finding that called it one would print
  text that is false.

**The wave's own comment pass** (comments only, one commit). Read in two groups against the six
checks of diff hygiene and the seventh, it corrects eight comments in seven files and one skip
reason, and changes nothing else.

Further sentences of the task files are superseded where the plan was wrong or silent, and the
code decides: `TestFixCountsNoSuppressions`, Task 18's own test, has the shape Task 19's dispatch
ruled; and the reading's error form of govulncheck's stream is `message <n>: <what>` (Y18), not the
`<n>th message: <what>` of Task 14's brief.

## Spec wording this plan assumes

The sentences the spec needed, for the maintainer's yes. The maintainer's answer to the hand-over
was "Proceed with recommendation"; the controller read it as the yes to the items in the plan's
words. They were written into the spec on 2026-11-24, in `014f1d1`, and a few words of items 5 and
14 were corrected the same day; the items stay here as the record of what was asked. Where the spec
says something else than an item's words, because the code differs, the item says so.

1. Section 8, the paragraph on the environment, in place of "What a tool's build gets ... is chosen
   and not built (section 14, point 22).": "A tool's build gets the variables every Go command gets,
   with `GOTOOLCHAIN` set to the build toolchain, and the host's `GOOS` and `GOARCH`,
   `CGO_ENABLED=0`, `GOAMD64=v1`, `GOARM64=v8.0` and `GOBIN` in place of the environment's values. A
   tool's run gets what analysis gets, with `GOTOOLCHAIN` set to the module's toolchain, and also
   the `bin` folder of that toolchain first on `PATH`, `GOPACKAGESDRIVER=off` and no `GOVERSION`;
   golangci-lint also gets `GOLANGCI_LINT_CACHE`, a folder beside the tool's file, and neither
   `GOLANGCI_DIFF_PROCESSOR_PATCH` nor `GOLANGCI_LINT_CACHEPROG`." (W5) Written into the spec on
   2026-11-24, with the two variables the build added, as the maintainer confirmed that day: "A
   tool's build gets the variables every Go command gets, with `GOTOOLCHAIN` set to the build
   toolchain, and the host's `GOOS` and `GOARCH`, `CGO_ENABLED=0`, `GOAMD64=v1`, `GOARM64=v8.0`
   and `GOBIN` in place of the environment's values. A tool's run gets what analysis gets, with
   `GOTOOLCHAIN` set to the module's toolchain, and also `GOROOT` set to that toolchain's folder,
   its `bin` folder first on `PATH`, `PWD` set to the module's folder, `GOPACKAGESDRIVER=off` and
   no `GOVERSION`; golangci-lint also gets `GOLANGCI_LINT_CACHE`, a folder beside the tool's file,
   and neither `GOLANGCI_DIFF_PROCESSOR_PATCH` nor `GOLANGCI_LINT_CACHEPROG`." The item above is
   what was first asked.
2. Section 8, mechanic 1: "Each tool is built once for each version, build toolchain, system and
   architecture, into a folder of its own in gofloor's cache folder, beside its final name, and takes
   that name by a rename." (W3, W4) The spec adds one sentence to it, because the design must still
   say how a tool is built: "It is built with `go install <package>@<version>` and `GOBIN` set to a
   folder of its own inside that folder."
3. Section 4.2, the bullet of `fix`: "`fix` applies what is safe to apply: a tidy module file and
   formatting. It applies no lint rule's own fix. It works in every module of section 5, rule 7. It
   exits 0 when every fix ran and 2 when one could not; what remains is for `check`. Its output is
   the header, one summary line for each module and check that has a fix, what each fix printed,
   the skipped folders, and `Result: DONE` when every fix ran, or `Result: ERROR (<checks>)` when
   one could not." (W24, W25)
4. Section 8, "Where gofloor writes": "... into the user's cache folder (built tools, with the
   folders of their builds and golangci-lint's own cache, the OSV archive with ..., and the assembled
   lint configuration, named by its content) ... The Go command and govulncheck also write Go's
   telemetry counters under the user's configuration folder." (W7)
5. Section 7, rule 6: "One form of suppression: `//nolint:<rule>[,<rule>...] // <reason>` at the end
   of the line it is for. Each rule is a lint rule of this floor, in lower case, other than
   nolintlint; the reason has a character one can see. Every other suppression outside a generated
   file is a finding of nolintlint. So is a suppression that golangci-lint would also apply to the
   next line, because code or a comment there starts in the column where the suppression's comment
   begins; an empty line after the suppressed line ends that. So is a suppression that matches
   nothing in every tag set that compiles its file, and a comment that silences a rule outside
   `//nolint`: a linter's own directive, a `//line` or `/*line` comment, and a generated-code line
   outside a comment before the package clause." (W8 to W15, W34) The spec says "the column where
   the suppression's comment group begins" in place of "the suppression's comment": golangci-lint
   builds a directive's range from its whole comment group (W34), and the code tests that column.
6. Section 7, rule 7: "... `Suppressions in this repo: <total>`, then `<name> <count>` for each name
   with one or more: each suppression outside a generated file counts once for each name, as
   golangci-lint reads it, and once under `all` when it suppresses every rule. A Go file of a module
   that the Go command may build, and that cannot be read, stops the run with exit code 2 before the
   checks." (W16) The spec's text differs here from what the code prints: the code prints two spaces
   before each name, `  <name> <count>`, as "The count" above gives it, where the spec's text has
   none; the correction waits for the maintainer's word.
7. Section 14, point 6, as a record: "Built: a suppression matches nothing only when every tag set
   that compiles its file reports it unused." (W13)
8. Section 14, point 7, as a record: "Built: golangci-lint's path mode is set to absolute paths,
   which gofloor prints relative to the folder the command ran in. Tried on 2026-11-22 on
   linux/amd64 with go1.27.3 and go1.26.0: with that mode every file name golangci-lint reports is
   absolute, whatever the folder it runs in."
9. Section 14, point 13, as a record: "Built: a tool is built into a folder of its own beside its
   final name and then renamed into place; there is no lock. Tried on 2026-11-22 on linux/amd64 with
   go1.27.3: in 160 installs, eight at a time, and in 104 kills of a build, no partial file was ever
   seen under the final name." (W4)
10. Section 14, point 22: "The two tools are built with the settings below, which section 8
    gives." in place of "Nothing builds a tool yet."; in the sentence after it, "said", "gave",
    "passed" and "reached" in place of "says", "gives", "passes" and "reach"; in place of "The
    choice is tried with the two tools when the plan that builds them starts, and written into
    section 8 then.", as a record: "Tried on 2026-11-22 on linux/amd64 with go1.27.3 and go1.26.0:
    both tools build with these settings and no network, are statically linked, and run. The choice
    is written into section 8."; "govulncheck built with `CGO_ENABLED=0` scanned small modules
    against a local database (tried on 2026-11-22 on linux/amd64 with go1.27.3 and go1.26.0;
    section 16)" in place of "whether govulncheck needs cgo was not checked"; and "tried on
    2026-11-22 on linux/amd64 with go1.27.3 and go1.26.0: the built govulncheck says that it uses
    Go's own resolver and that it was compiled without the C library's" in place of "read on
    2026-11-22 in the documentation of Go's `net` package in go1.27.3, not tried". Section 16 gains
    a record of each of the last two in the same words.
11. Section 12, the paragraph on no network, in place of "and the same is expected without a
    network": "and it was the same without a network (section 16)", with a record in section 16:
    "On 2026-11-22 on linux/amd64 with go1.27.3, with every module of the two tools in the module
    cache and no network, `go install` of a tool that is not built failed with the default
    settings."
12. Section 8, mechanic 2, after "So one tool version and one module toolchain give the same build on
    every machine and on every day": "The bytes of that build also hold the paths of the module cache
    and of the toolchain, so two machines give the same bytes only where those paths are the same."
    (W2)
13. Section 7, the first example: the `vulnerabilities` part as
    `internal/report/testdata/example1.txt` of Task 20 has it, with the row's heading and `Why:`
    line (W19), and the `lint` line with 60 fixable findings, as item 22 gives it (W24); and rule
    5's `vulnerabilities` item: "... the advisories past grace as one group of the row
    `vulnerabilities`, the warnings and those with no published fix after it."
14. Section 6.2, rule 5: "Test code is scanned too, but not the test files of a package itself
    (`package x`, not `package x_test`), which govulncheck does not read: a call made only there is
    not seen, and a module that only such a file imports is not reported at any level (section 16)."
    (W20) With a record in section 16: "On 2026-11-22 on linux/amd64 with go1.27.3 and go1.26.0,
    govulncheck 1.10.0 with `-test` found a call made in an external test package; a call made only
    in a test file of the package itself was not found, and the module it called was not in
    govulncheck's list of the build's modules." Rule 2, its sentence on the Go command: "Advisories
    for the Go command are not reported when source is scanned, so only the standard library's case
    arises, and an advisory against the Go command itself, such as those of section 16 fixed in
    go1.27.4, is not reported." (W21) Rule 6: "... The database counts as not reached when
    govulncheck, given the address `https://vuln.go.dev`, reports that its request got no answer: a
    line of its standard error begins `govulncheck: fetching vulnerabilities: Get "`. No time limit
    is set on govulncheck." (W17, W22) The spec says "a line of its standard error holds" in place
    of "begins": the plan's interface sentence for `unreachable` and the code say that a line of
    standard error holds the text.
15. Section 6.2, rule 2: "An advisory with a fixed version and no publication date that gofloor can
    read makes the check one that could not run, unless another advisory fails." (W18)
16. Section 9.2: "Each row holds the rule's name and its check; the tool that finds it, by name; ...
    The ledger also holds a table of the tools built through Go, each with its pinned version and
    the toolchain its module file names, and only those are compared with the tool's module file.
    ... Another test fails when a pinned tool's toolchain differs from the `go` line of its own
    module file." (W1) The spec keeps the rest of the paragraph, its list of what a row holds with
    the evidence (findings, run time, read sample, date) among it; the rows as built carry no
    evidence fields yet and the readable ledger document is not built, which a later plan adds; the
    spec's status paragraph says so.
17. Section 7, rule 1, and section 5, rule 9: "The `lint` line counts the findings that `fix`
    repairs (formatting) and the generated files that are not linted." (W14, W24)
18. Section 9.3, the provoked gaps: "the Go database's gap with its real address made unreachable
    through a local proxy address that refuses." (W23)
19. Section 4.4 and section 8, "Where gofloor writes": "with no cache folder, `lint` and
    `vulnerabilities` could not run." (W6)
20. Section 8, the table: a row `suppress`: "Read the comments of a module's Go files: count the
    suppressions, judge them against the one form of section 7, rule 6, and find the other comments
    that silence a rule." (W31)
21. Section 10, the instruction file: "- Run `go tool floor fix` first. It tidies `go.mod` and
    `go.sum` and formats the code." (W24)
22. Section 7, the first example: the `lint` line reads
    `265 findings, 60 fixable with: go tool floor fix`, and its caption gains: "Its fixable count is
    that of gofumpt's findings (section 9.5), because `fix` applies formatting only (section 4.2);
    golangci-lint itself could fix 111 (section 3)." (W24)
23. Section 14, point 18, after its first sentence: "A file that Go's `ast.IsGenerated` marks
    generated leaves `lint` the same way, and the `lint` line counts such files (section 7, rule
    1)." (W14)
24. Section 5, rule 10, after "that output is then shown beside the findings.": "So for `lint` and
    `vulnerabilities`: a run of one tag set that could not run, beside a finding of another, is
    shown beside the findings, and the check fails."
25. Section 8, mechanic 2: "which the ledger's entry for the tool records (section 9.2)" in place
    of "which the tool's ledger row records (section 9.2)"; and "So a test checks that ..." in place
    of "So a test, which comes with `lint` and is not written yet, checks that ...". (W1)
26. Section 8, mechanic 3, in place of its sentence on the path mode: "It sets golangci-lint's path
    mode to absolute paths, which gofloor prints relative to the directory the command runs in
    (section 14, point 7)."
27. Section 7, rule 11, its list of texts escaped where they are built, gains: "the comment of a
    suppression finding and the name it gives, the paths of a call site and of a require line, a
    pinned tool's folder, and the errors of the lint configuration and of the count of
    suppressions". The spec's text differs here from what the code prints: the list lacks the name of
    each suppression in the count and the system's error when a fix cannot examine or read a file,
    and the sentence that counts the forms says two where the code has three, since a tab at the
    start of an indented line of a pinned tool's run that the code passes through
    `checks.GoCommandText` is made two spaces before the line is escaped; the correction waits
    for the maintainer's word.
28. Section 6.2, rule 4: "For a fixed version that is not a stable toolchain the message names no
    command: it says that the toolchain line is to be raised to a stable Go release that holds the
    fix." (W32)
29. Section 8, the table, the row `checks`: "and, for `tidy` and `lint`, applies its repair for
    `fix`: a tidy module file, or formatting (section 4.2)" in place of "and, for `tidy` and `lint`,
    applies the tool's own fixes for `fix`". (W24)

## Not tried

What this plan rests on and nobody tried, beside the marks "not tried" where a task uses a fact:

- The two commands of `FetchHint`, which need the network (G9).
- The real vulnerability database, and a real toolchain's date from the real module proxy.
- macOS, Windows and arm64.
- `-trimpath` with the two tools (W2).
- `GL_DEBUG`, `FAIL_ON_WARNINGS` and `GL_TEST_RUN` beyond H2 (W5).
- Two masked paths that no test runs, since none is provoked in a way that holds on the three
  systems: an old `build-*` folder that cannot be removed (Task 3), and a rename of the lint
  configuration that fails while its file exists (Task 9).

## Deferred to later plans

Every requirement of sections 4.2 (`fix`), 4.4, 5, 5.1, 6.1, 6.2, 7, 8, 9 and 12 that concerns the
built tools, `lint`, `vulnerabilities` or `fix` is a task here, or a row below.

| Spec | Requirement | Owner | Seam in plan 3 |
| --- | --- | --- | --- |
| 4.2, 10 | `init` and its files | Plan 4 | |
| 9.4 | gofloor's own CI, and gofloor passing its own `check` under `strict` (94 findings on gofloor's tree today with this configuration, H8, finding 8; 95 with each linter's defaults, H2, item 11) | Plan 4 | The rows and `LintConfig` |
| 9.2 | The generated ledger document and the rows' evidence | Plan 4 | The rows (Tasks 11 to 13, 16) |
| 14, point 17 | The README, which says for an adopter: the first run needs the network to build the tools; the tools use Go's own resolver; the Go command and govulncheck write Go's telemetry counters | Plan 4 | |
| 9.3; 14, point 10 | The job against the live sources: one real run of govulncheck against the real database, and the date of one known toolchain | Plan 4 | `checks.GoVulnDB`, `checks.GoListDate` |
| 9.4 | The proofs on macOS and Windows; among them a module folder reached through a symbolic link (golangci-lint's absolute paths against `repo`'s, not tried) and a rename over a running tool on Windows (not tried) | Plan 4's jobs | Tests written portable |
| 4.2 | A lint rule's own fix in `fix` | A later release | W24 |
| 6.2; 12; 15 | An exception for one advisory; a whole local copy of the database; a setting for the database's address | Later, as the spec says | `invocation.vulnDB` |
| 6.2 | A time limit on govulncheck, if the maintainer chooses one | the maintainer's later choice (W22 chose none for now) | |

Plan 1's and plan 2's rows that plan 3 owns, each a task here:

| Row | Task |
| --- | --- |
| 4.2, `fix` (`Check.Fix`, C14) | 18, 19 |
| 4.2, named `lint`, `vulnerabilities` | 11, 16 |
| 4.4, exit 2 for a tool that cannot be had or built, and the vulnerability database | 4, 10, 11, 15, 17 |
| 4.5, the lint configuration and the tool versions inside the tool | 1, 9, 13 |
| 5, `lint` and `vulnerabilities` per tag set; tests behind tags linted | 10, 14, 15 |
| 5, rule 8, golangci-lint's `govet` off | 9 (`linters.default: none`), 13 |
| 5, rule 9, formatting labelled within `lint` | 10 (the note), 11, 13 |
| 5, rule 10, built tools that crash or print what gofloor cannot read | 10, 15 |
| 5.1, the advisory-data gap for the Go database | 14, 15, 17 |
| 6.1, applying grace and "what counts" | 15, 17 |
| 6.2, all of it, with the clock and the version-date lookup | 15, 16, 17 |
| 7, rule 5, the messages of `vulnerabilities` | 15 |
| 7, rules 6 and 7, suppressions, the count on every run, "matches nothing"; the nil case; `two-modules.txt` | 6, 7, 8, 10 |
| 7, examples 1 and 3 as real runs | 20: example 3 as a whole real run; example 1 from stand-ins, since its numbers are rollproof's (section 7, the caption), each of its forms held by a real run of the proofs |
| 8, `tools`: building pinned tools and their build toolchain | 3 |
| 8, the built tools' fixed variables; what golangci-lint's target governs | 4, 5 |
| 8, mechanic 2, the test that golangci-lint's target equals `GOTOOLCHAIN` | 5 |
| 8, mechanic 3, the assembled configuration and the path mode | 9 |
| 8, writes into the user's cache folder | 3, 9 |
| 9.2, the rows of `lint` and `vulnerabilities`; the test of a tool's toolchain | 11 to 13, 16; 5 |
| 9.3, the fixed database, the fixed clock, the provoked gap | 16, 17 |
| 14, points 6, 7, 13 | 10; 9; 3 |
| Plan 2: `lint`, `vulnerabilities`, suppressions and their count, `fix`, built tools | 3 to 19 |
| Plan 2: example 3 as a whole real run | 20 |

## Task index

Read this file first, then the file of the task at hand. Tasks are done in order.

| File | Tasks | What |
| --- | --- | --- |
| `tasks-01-ledger-repo-tools.md` | 1 to 5 | The table of tools; `repo`'s additions; building and running a pinned tool; the harness and the real builds |
| `tasks-02-suppressions.md` | 6 to 8 | The scan, the one form, the count on every run |
| `tasks-03-lint.md` | 9 to 11 | The configuration, the check `lint`, its first three rows |
| `tasks-04-lint-rows.md` | 12, 13 | The other 29 lint rows |
| `tasks-05-vulnerabilities.md` | 14 to 17 | Reading govulncheck, the grace clock, the row and its database, the variants and the gap |
| `tasks-06-fix.md` | 18, 19 | The command `fix`: `tidy`'s and `lint`'s |
| `tasks-07-examples-proofs.md` | 20 | Examples 1 and 3, and the suite's time |

Twenty tasks in all.

## Self-Review

Run against the spec and the brief after the plan was written, and again after its revision; each
line is true of the plan as it stands.

1. **Spec coverage.** Each requirement of the brief's scope is a task, and each item out of scope is
   a row of "Deferred"; plan 1's and plan 2's rows that plan 3 owns map to tasks in the table above,
   examples 1 and 3 as that table now says.
2. **Step scan.** Code bodies appear only in tests, test data and fixtures; every implementation step
   gives a signature, its rules and values, or the exact text.
3. **Type consistency.** `ledger.Tool`, `Ledger.Tool`, `Row.Formatter`, `Row.Settings`,
   `Row.Silencers`; `repo.Module.BuildFiles`, `TagPlan.Compiles`, `ToolchainOf`, `LaterToolchain`;
   `settings.Visible`; `tools.Build`, `Pinned`, `Pinned.Run`, `Pinned.Folder`; `floortest.ToolProxy`,
   `Tools`, `RunTests`, `FetchHint`, `VulnDB`; `suppress.Scan`, `Result`, `Finding`, `Fault` and its
   twelve values, `NextLine` among them; `checks.LintConfig`, `writeLintConfig`, `Lint`,
   `suppressionMessage`, `Vulnerabilities`, `GoVulnDB`, `DateLookup`, `GoListDate`, `Shared.Ledger`,
   `Tools`, `CacheDir`, `VulnDB`, `Now`, `Dates`, `Check.Fix`; `runner.Fix`; `report.WriteFix`;
   `invocation.toolsDir`, `vulnDB`, `dates`; and the test helpers `testInvocation`, `vulnStream`,
   `vulnRuns`, `on` and `noLookup` are spelled the same in every task that names them.
4. **Review Focus.** Five lines, each with a named test in the task that owns its code.
5. **Proportion.** Most of the task files' length is tests, recorded outputs and fixtures, which carry
   the trials' exact values; the rules of each step are a few lines each.
6. **Interface comments.** Every Produces entry has a comment of at most six lines; two canaries are
   kept with their reasons under "Alternatives considered" (`Folder` and `Tools`); the comments of
   `Build`, `Pinned.Run` and `writeLintConfig` say what a caller sees, and their folder layout,
   rename and variables are in the tasks' rules: the numbered rules of Tasks 3 and 4 and Task 9's
   paragraph on `writeLintConfig`, and, for the two variables those rules do not hold, `GOROOT` and
   `PWD`, the comment of `Pinned.Run` and section 8 of the spec (Y4 and Y13).
7. **Tasks.** Twenty, each ending green in the three forms with one commit; the existing tests that
   a task's change is known to turn red are named in that task.
8. **Counts.** 33 rows (32 lint rows and `vulnerabilities`); decisions W1 to W34; choices J1 to J37;
   29 items of spec wording; 13 recorded lines of govulncheck's standard error.
