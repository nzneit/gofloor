# Tasks 14 and 15: the live tests, and the evidence tests

Read `README.md` first. Spec: 5, rules 3 and 4; 6.2, rule 2; 6.4, Fixture; 9.3; 9.6; 11, point 3;
14, points 4, 10, 14 and 16. Trials: H16, sections 2 and 5; H17, section 6; H20, section 5; H22,
item 3; H23; H24. Rulings G97, G98, G107, G108, G110, U12, U15, Z16, Z17, Z22.

### Task 14: The live tests

**Files:**
- Create: `cmd/floor/live_test.go` (`//go:build live`, package `main`)
- Modify: `cmd/floor/run_test.go` (`testInvocation` is split)

**Interfaces:**
- Consumes: `main`'s `osvAddress`; plan 3's `checks.GoListDate`, `tools.Go`; the suite's
  `testInvocationWithoutTools`; `floortest.Env`, `floortest.Toolchain`.
- Produces: `func TestLiveTheTyposquatIsReported(t *testing.T)`
  The real typosquat, named in a hand-written `go.mod` with no Go file, fails
  `compromised` alone against the public archive, with the identifier and the
  require line (G98(a); 6.4, Fixture).
- Produces: `func TestLiveTheDateOfOneToolchain(t *testing.T)`
  `checks.GoListDate` reads one toolchain's date through the machine's own
  settings, and that date does not lie after the end of the day the toolchain
  was published (G98(b); 14, point 10).

The rules:

1. Both tests live behind `//go:build live`, so the gate never compiles them and they never skip
   there. In gofloor's own check `live` is a discovered tag set: `build` and `lint` compile the file
   and the `test` line names the tag as compiled and not run (5, rules 3 and 4; G97). The build line
   gains `; live`.
2. The typosquat's module, in `t.TempDir()` and never in the tree: `module example.com/typo`, an
   empty line, `floortest.GoLines(t, "1.26.0")`, an empty line, `require
   github.com/boltdb-go/bolt v1.3.1`, and a newline; no Go file beside it (Z16).
3. It builds its invocation with `testInvocationWithoutTools`, a helper of `cmd/floor/run_test.go`
   that fills every seam as `testInvocation` does but `toolsDir`, which stays empty; it sets
   `archive` to `osvAddress` (the suite's value is an address that refuses) and calls
   `run(context.Background(), inv)`. `testInvocation` becomes that helper plus
   `toolsDir: builtTools(t)`, and no other test changes. `compromised` reads only `go.mod` with
   `go mod edit -json` and fetches nothing, so the module is never downloaded (6.4, The
   requirements) and the job `live` builds no tool (G97; Z27). The environment is
   `floortest.Env(t)`, which needs no proxy.
4. It expects exit 1, `Result: FAIL (compromised)`, a finding line holding
   `MAL-2025-2545 reports github.com/boltdb-go/bolt v1.3.1 as malicious and covers every version.`
   (the form of H16, section 5), the `require github.com/boltdb-go/bolt v1.3.1` line, and a summary
   with the `compromised` line and no other check.
5. The date test calls
   `checks.GoListDate(ctx, tools.Go{Dir: t.TempDir(), Toolchain: floortest.Toolchain(t), Env: os.Environ()}, "golang.org/toolchain", "v0.0.1-go1.26.0.linux-amd64")`.
   The environment is the machine's own, not `floortest.Env`, whose `GOPROXY=off` ends the lookup
   (plan 3's H5, section 10). It fails when the date cannot be read, and when it is not before the
   start of the day after `go1260Published` (UTC; 6.2, rule 2: the date is the build's time, before
   the publication).
6. `const go1260Published = time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)` until task 19 fills it from
   Go's release page; until then the test fails and the gate does not see it.

- [ ] **Step 1: Write the failing test**

The two functions above, with the exact strings of rules 4 and 5.

- [ ] **Step 2: Run it to see it fail**

Run: `go test ./cmd/floor/`
Expected: PASS: the file is not compiled without the tag, and the package's tests are unchanged.
Then `go test -tags live -count=1 -run '^TestLive' ./cmd/floor` needs the network, so it is not run
here; the job `live` of task 16 runs it, on the maintainer's word (task 21).

- [ ] **Step 3: Run the gate and the own floor**

Expected: the three forms pass; `gofmt -l cmd internal` prints nothing; `go vet ./...` clean; the own
floor's `build` line reads `tag sets: none; live` and `lint` reads `ok`; then `go run ./cmd/floor
check test` in the same environment ends `Result: PASS`, and its `test` line's note holds `tests
behind tags live compiled, not run`. `Suppressions in this repo: 2`.

- [ ] **Step 4: Commit**

Message file: `Add the two live tests, behind their own build tag`, a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| A date that cannot be read | expose | the test fails with which lookup it made | `TestLiveTheDateOfOneToolchain` |
| A date after the publication day | expose | the test fails, naming both days | `TestLiveTheDateOfOneToolchain` |

Handlers callers must write: 0
```

```
git add cmd/floor/live_test.go cmd/floor/run_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 15: The evidence tests

**Files:**
- Create: `cmd/floor/evidence_test.go` (`//go:build evidence`, package `main`)
- Create: `cmd/floor/evidence_unix_test.go` (`//go:build evidence && unix`, package `main`)

**Interfaces:**
- Consumes: `testInvocation`, `runFloorIn`, `builtTools`; `floortest.Env`, `floortest.Tools`,
  `floortest.ToolProxy`, `floortest.VulnDB`, `floortest.RefusingAddress`; plan 3's `checks.Lint`,
  `checks.LintConfig`, `ledger.Without`, `tools.Build`, `tools.Pinned`, `repo.Load`,
  `repo.DiscoverTags`; `main`'s `osvAddress`; plan 3's `checks.GoVulnDB`, `checks.GoListDate`;
  `floortest.ModuleRoot`, `floortest.ExeSuffix`.
- Produces: `func evidenceRepo(t testing.TB) string`, `func evidenceName(t testing.TB) string`
  The folder of the copy to measure, `FLOOR_EVIDENCE_REPO`, and its name for
  the output, `FLOOR_EVIDENCE_NAME`; each skips t, saying so, when its
  variable is empty (G107).
- Produces: `func printTable(t testing.TB, title string, rows [][]string)`
  One Markdown table on standard output: the title as a line, then the header
  row's cells joined by ` | ` between pipes, then one line for each row. It
  writes no file (Z17).
- Produces: `func TestEvidenceFindings(t *testing.T)`
  (a): `check lint` once on the copy: per rule the findings of each module and their
  sum, the total and the fixable count, then the first ten findings of each rule
  as `file:line` and message, for the read sample (G108(a)).
- Produces: `func TestEvidenceTimes(t *testing.T)`
  (b): `check` five times after one warming run; per module and check, the median of
  the printed durations (G108(b)).
- Produces: `func TestEvidenceEachCheck(t *testing.T)`
  (c), in the `unix` file: the `floor` binary built into a temporary folder; each named check five
  times as a child under `syscall.Wait4`; per check the medians of wall, user and system time and of
  `Maxrss`, whose unit is measured first (G108(c)).
- Produces: `func TestEvidenceEachRule(t *testing.T)`
  (d), in the `unix` file: the cost of each lint rule with an empty golangci-lint cache for every
  run, through a fresh tools folder that holds a hard link to the built tool; the difference from
  the full ledger's five runs, and the band (G108(d); H24).
- Produces: `func TestEvidenceFirstBuild(t *testing.T)`
  (e): Each pinned tool built by `tools.Build` with an empty build cache: the wall
  time, the download size and the disk use (G108(e)).

The rules:

1. With no `FLOOR_EVIDENCE_REPO` or `FLOOR_EVIDENCE_NAME`, every test skips with a sentence that
   names the variable, so that a `-v` run shows it (G107).
2. The copy is made outside the repository: a copy at a commit with `toolchain go1.27.3` after
   the `go` line of each `go.mod` whose toolchain the machine cannot have (G85, G107). The tests
   change no file of it. With `FLOOR_EVIDENCE_LIVE` set, the runs of (b) and (c) use the real
   archive's address `osvAddress`, the real database's address `checks.GoVulnDB` and the real date
   lookup `checks.GoListDate`, each with a cache folder that is new and empty; without the variable
   they are the suite's, and no request leaves the machine (Z26).
3. The tools are built once by `builtTools(t)`, which is `floortest.Tools` under `ToolProxy`'s
   offline environment; `builtTools` is in `cmd/floor/main_test.go` and is compiled under the tag.
4. (a), (b) and (e) run on every system; (c) and (d) are in the `unix` file, since (c) needs
   `syscall.Wait4` (H17, section 6) and (d) is not one of the three the Windows job runs. The pack
   says that the system reports no peak memory for a child on Windows (14, point 14).
5. (a) parses gofloor's own report. A section of `lint` begins at a heading that is `lint` alone
   (a repository of one module) or `lint · <module>` (the root module's is `.`), and it ends at the
   next line that is a heading of another check, or the line `Suppressions in this repo:`, or
   `Result:`. Inside it, a line `  <rule> (<n>): ` begins a rule and gives its count; a line of
   four spaces, then `<path>:<line>:<col>`, then two spaces, is a finding's first line; any other
   line of four spaces (`Why: `, `Fix: `, the next line of a message) is none. It prints one table
   of rules by modules and sum, with one row for each of the ledger's 32 lint rows and `0` for a
   rule the output does not name; the total and the fixable count from the `lint` line; the
   `Suppressions in this repo:` line and each `<name> <count>` under it; and then one table per
   rule with its first ten findings on each module.
6. (b) runs `check` once, then five times, with one cache folder for the six runs, and prints each
   module's and check's median of the printed durations. The medians are printed in seconds as the
   summary prints them and in milliseconds.
7. (c) builds the command with `go build -o <t.TempDir()>/floor ./cmd/floor`, the command's folder
   `floortest.ModuleRoot(t)`, under the test's environment, gives the child `floortest.Env(t,
   "XDG_CACHE_HOME="+<a folder of the test's own>, "HTTPS_PROXY="+<a local address that refuses>,
   "NO_PROXY=")` and then `floortest.ToolProxy(t)...`, so that the child builds the two pinned tools
   from the machine's module cache with no network, as the suite does, and its warming run puts them
   into its own cache folder before the five runs; no request leaves the machine and `compromised`
   and `vulnerabilities` are gaps (Z22; H17, section 6 measured the binary so: the network cut off,
   and the tools built from a file proxy during the first runs). With `FLOOR_EVIDENCE_LIVE` set the
   child gets no `HTTPS_PROXY` entry (Z26). It warms each check once, then runs it five times and
   reads `syscall.Wait4`'s `Rusage`. The unit of `Maxrss` is found first from a child built in
   `t.TempDir()` from a program of the test's own, `package main; func main() { b := make([]byte,
   256<<20); for i := range b { b[i] = 1 }; time.Sleep(time.Second) }`, run under `syscall.Wait4`:
   the table says `kilobytes` when its `Maxrss` is 256*1024 and `bytes` otherwise (H17, section 6:
   kilobytes on Linux, by measurement; the source says nothing for darwin).
8. (d) makes, for each run, a fresh folder under `t.TempDir()` and a hard link at
   `filepath.Join(tools.Pinned{Dir: fresh}.Folder(g, tool), tool.Name+floortest.ExeSuffix())` to the
   golangci-lint file that `builtTools` made (the tool's file is named for the tool inside
   `Folder`'s folder; `os.Link`, parents made with `os.MkdirAll`). `Build` accepts a hard link as
   the tool's file and returns in microseconds, and `Pinned.Run` then puts golangci-lint's cache
   under the fresh folder, so every run has an empty cache (H24, part 2; H16, section 4(b): a warm
   cache measures nothing). The check runs through `checks.Lint` with `Shared.Ledger` the ledger
   `Without` the rule and `Shared.Tools` the `Pinned` of the fresh folder: this measures the check
   as a run makes it, the suppression scan and the configuration included, and it uses the "switched
   off" seam plan 3 built (9.3). Its `checks.Input` is built from `repo.Load` of the copy,
   `repo.DiscoverTags`, and `shared(testInvocation(...), policy, root)`, which is the command's own
   function and is in package `main` with the test. That `Input`'s `Shared.Tools` is then replaced
   with `tools.Pinned{Dir: fresh}`, the folder of this run, since `shared` sets the built tools'
   folder. Once for each of the 32 lint rows and five times for the full ledger; the difference and
   the band of the five full runs; `inside the noise` when the difference lies inside the band.
9. (e) gives each build a `GOCACHE` of its own in `t.TempDir()` through the environment, times
   `tools.Build`, reads `go version -m` of the built file for the module zips `go version -m` names,
   sums their bytes from `<GOMODCACHE>/cache/download/<module>/@v/<version>.zip` (the download size),
   sums the bytes of the tool's folder, and for golangci-lint runs `checks.Lint` once on the copy
   with `Shared.Tools` the folder `builtTools` gave (the check writes and runs the configuration
   itself), then sums the bytes of its cache folder under that tool's folder (the disk use). The control is H24: govulncheck 3.7 s and golangci-lint 10.5 s under go1.27.3, the
   files 15.9 MB and 57.7 MB.

- [ ] **Step 1: Write the tests**

The five functions and the three helpers, with the exact names and columns above.

- [ ] **Step 2: Run them to see them fail, then to see them skip**

Run: `go test ./cmd/floor/`: PASS, since the files are not compiled without the tag.
Run: `go test -tags evidence -count=1 -run '^TestEvidence' -v ./cmd/floor` with neither variable:
each test skips with its sentence.
Run it with the two variables on a copy of the first adopter at `ed08ae8`, outside the repository,
with `toolchain go1.27.3` after each `go` line of its `go.mod` files (H16, section 1): the tables
print; the copy is at H16's commit, so each rule's count is H16's (768 in all) and a count that
differs is a UU; a median that is more than twice H16's or less than half of it is a UU too. Keep
the printed tables with the execution's papers: task 18's pack takes from them the per-rule cost,
the peak memory and the first build, which need no network.

- [ ] **Step 3: Run the gate and the own floor**

Expected: the three forms pass; `gofmt -l cmd internal` prints nothing; `go vet ./...` clean; the own
floor's `build` line reads `tag sets: none; evidence; live` and `lint` `ok`; then `go run ./cmd/floor
check test` in the same environment ends `Result: PASS`, and its `test` line's note holds `tests
behind tags evidence, live compiled, not run`; `Suppressions in this repo: 2`.

- [ ] **Step 4: Commit**

Message file: `Add the evidence tests behind their tag, and print the numbers as Markdown`, a blank
line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| A missing FLOOR_EVIDENCE_REPO or FLOOR_EVIDENCE_NAME | expose | the test skips and names the variable | every test's first line |
| A heading or a summary line of a shape the parser does not know | expose | the test fails and prints the line | `TestEvidenceFindings` |
| A hard link the filesystem refuses | expose | the test fails with the system's error | `TestEvidenceEachRule` |
| A tool that cannot be built | expose | `tools.Build`'s error, with FetchHint | `TestEvidenceFirstBuild` |

Handlers callers must write: 0
```

```
git add cmd/floor/evidence_test.go cmd/floor/evidence_unix_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```
