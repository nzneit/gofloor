# Tasks 7 and 8: the module can be pinned, and the portability proofs

Read `README.md` first. Spec: 4.1; 5, rule 6; 4.4; 8, mechanic 1; 9.2; 9.3; 9.4; 13.2, step 1.
Trials: H15, sections 1 to 3; H17, sections 2.1, 3, 4, 5; H22, item 2; H23. Rulings G68 to G70,
G99 to G104, U5, U13, Z15, Z21.

### Task 7: The module can be pinned

**Files:**
- Modify: `internal/floortest/modproxy.go` (a new `ToolchainOnPath`, and `fileURL` becomes
  `FileURL`), `internal/floortest/floortest.go` (the package comment),
  `internal/floortest/tools.go`, `internal/floortest/vulndb.go` (their calls of `FileURL`)
- Test: `internal/floortest/floortest_test.go`
- Test: `cmd/floor/pin_test.go` (package `main`, no build tag)

**Interfaces:**
- Consumes: plan 1's `tools.Go`, `floortest.Env`, `floortest.Toolchain`, `floortest.ModuleRoot`,
  `floortest.WriteModule`, `floortest.ExeSuffix`; `repo.ParseGoMod`.
- Produces: `func ToolchainOnPath(t testing.TB) []string`
  The `NAME=value` entry that puts the toolchain under test first on `PATH`,
  when it is not the Go running the tests; nil when it is. Skips t, saying
  why, where the toolchain is not in the machine's module cache or the link
  is refused (G70).
- Produces: `func FileURL(dir string) string`
  The `file://` address of the absolute folder dir, with three slashes before a
  drive letter on Windows and each `,` written as `%2C`; the one place the
  suite builds a proxy address (plan 3's Y22; G69's `GOPROXY`).
- Produces: `func TestTheModuleCanBePinned(t *testing.T)`
  Serves gofloor's own tree from a proxy folder at `v0.0.0`, pins it in an
  adopter with `go get -tool`, and checks what the adopter's `go.mod` and
  `go tool floor` then give (G69).

The rules (G68, G69; H15):

1. `toolchainFirst(t, modCache)` stays as it is, and `ToolchainOnPath` is
   `toolchainFirst(t, machineModCache)`; `ModuleProxy` and `ToolProxy` keep their own call and
   change in no particular. `fileURL` is renamed `FileURL` where it is called.
2. The test's tree walk starts at gofloor's root and writes one zip entry for each file, in name
   order, each named `<module path>@v0.0.0/<the file's slash path from the root>`; a folder other
   than the root that holds a `go.mod`, and a folder of a version control system such as `.git`, is
   omitted with what is below it, as `CreateFromDir` omits it (the root holds the module's own
   `go.mod`), and `CheckZip` refuses a zip that holds a `go.mod` outside its root (H15, section 1).
   At `dbe9ee8` the tree has 57 `go.mod` files under `testdata` and the ecosystem's zip omits 52
   folders (H15, section 1); after task 1 it has 58 and omits 53, and the zip still holds 195 files,
   since the fixture's three files are below an omitted folder.
3. The proxy folder holds `<module path>/@v/v0.0.0.zip`, `v0.0.0.mod` (the root `go.mod`'s bytes),
   `v0.0.0.info` (`{"Version":"v0.0.0","Time":"2026-01-01T00:00:00Z"}`) and `list` (`v0.0.0`).
4. The module cache of the test's own is `t.TempDir()`, with a `t.Cleanup` that walks it and makes
   every folder mode 0755, as `ModuleProxy` does in `internal/floortest/modproxy.go`: the Go command
   leaves the cache read-only, and `t.TempDir` could not remove it (G69; H23, "Surprises").
5. The environment is `floortest.Env(t, <ToolchainOnPath's entry>, "GOTOOLCHAIN="+floortest.Toolchain(t),
   "GOPROXY="+FileURL(proxy), "GOSUMDB=off", "GOMODCACHE="+<the cache of rule 4>)`: `Env` drops
   `GOTOOLCHAIN` from the process's environment, so the test names the toolchain under test itself
   (H23 tried this environment in the suite's three forms).
6. The commands run with `exec.CommandContext` in the adopter's folder, no shell:
   `go get -tool <module path>/cmd/floor@v0.0.0`, then `go tool floor`. The module path is
   `repo.ParseGoMod`'s `Module` of the root `go.mod`, not typed twice (G69).

- [ ] **Step 1: Write the failing tests**

In `internal/floortest/floortest_test.go`, `TestToolchainOnPath`: `ToolchainOnPath` gives one
`PATH=` entry whose first element holds a file named after the toolchain under test when that is not
the running Go, and nil when it is, with `t.Setenv("FLOOR_TEST_TOOLCHAIN", <a toolchain the cache
holds>)` for the first case and the running Go for the second; skip the first where the cache holds
none of the other toolchain.

In `cmd/floor/pin_test.go`:

```go
// moduleZip writes gofloor's tree at root into a module zip at path, as CreateFromDir does (G68):
// every file below the root, omitting a child folder that holds a go.mod or is a VCS folder, in name
// order, each named prefix/<its path>.
func moduleZip(t *testing.T, root, path, prefix string) { /* WALK, OMIT, ZIP; fails t on an error */ }

// TestTheModuleCanBePinned serves gofloor's tree as v0.0.0 and pins it with go get -tool (G69;
// H15, sections 1 to 3).
func TestTheModuleCanBePinned(t *testing.T) {
	root := floortest.ModuleRoot(t)
	mod, err := repo.ParseGoMod(/* the root go.mod's bytes */)
	if err != nil {
		t.Fatal(err)
	}
	proxy, cache := t.TempDir(), t.TempDir()
	// the proxy of rule 3, the zip of rule 2, the writable cache of rule 4
	adopter := floortest.WriteModule(t, map[string]string{
		"go.mod":  "module example.com/adopter\n\ngo 1.26.0\n",
		"main.go": "package main\n\nfunc main() {}\n",
	})
	env := floortest.Env(t, append(floortest.ToolchainOnPath(t),
		"GOTOOLCHAIN="+floortest.Toolchain(t),
		"GOPROXY="+floortest.FileURL(proxy), "GOSUMDB=off", "GOMODCACHE="+cache)...)
	code, out := command(t, adopter, env, "go", "get", "-tool", mod.Module+"/cmd/floor@v0.0.0")
	if code != 0 {
		t.Fatalf("go get -tool: %d\n%s", code, out)
	}
	got, err := os.ReadFile(filepath.Join(adopter, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"\ntool " + mod.Module + "/cmd/floor\n", "\nrequire " + mod.Module + " v0.0.0 // indirect\n"} {
		if !strings.Contains(string(got), want) {
			t.Errorf("the adopter's go.mod lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(string(got), "toolchain ") {
		t.Errorf("the adopter's go.mod gained a toolchain line:\n%s", got)
	}
	code, out = command(t, adopter, env, "go", "tool", "floor")
	if code != 2 || !strings.Contains(out, "Valid checks: tidy, compromised, build, lint, vulnerabilities, test\n") ||
		!strings.HasSuffix(out, "Result: ERROR (no command)\n") {
		t.Fatalf("go tool floor: %d\n%s", code, out)
	}
}
```

`command` is a helper of the file: `exec.CommandContext(t.Context(), name, args...)` in dir with
`cmd.Env = env`, returning the exit code and the two streams joined. The zip's entries hold
`cmd/floor/main.go` and no `testdata/fixtures/*/go.mod`, which the test asserts.

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/floortest/ ./cmd/floor/ -run 'TestToolchainOnPath|TestTheModuleCanBePinned'`
Expected: FAIL: `undefined: ToolchainOnPath`, `undefined: FileURL`, `undefined: moduleZip`.

- [ ] **Step 3: Implement**, with the interface comments from the Interfaces block

`ToolchainOnPath`, `FileURL` (the rename), and the test's two helpers. Only the `fileURL` call sites
of `modproxy.go`, `tools.go`, `vulndb.go` and `floortest_test.go` change; `ModuleProxy` and
`ToolProxy` keep their values (G70).

- [ ] **Step 4: Run the gate and the own floor** (Global Constraints; from task 6 the own floor is
  part of it)

Expected: the three forms pass, the new test taking under a second with a warm build cache (H23:
62 to 64 ms for the two commands); `gofmt -l cmd internal` prints nothing; `go vet ./...` clean;
`go run ./cmd/floor check build lint` ends `Result: PASS` with `Suppressions in this repo: 2`.

- [ ] **Step 5: Commit**

Message file: `Prove that the module can be pinned through a proxy folder`, a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| ToolchainOnPath where the link is refused | expose | the test skips and says why, as ModuleProxy does | `TestToolchainOnPath` |
| A zip with a go.mod outside its root | - | the walk omits every folder that holds a `go.mod`, so the zip never holds one; H15, section 1 records the Go command's refusal | - |
| A module cache the Go command made read-only | mask | a t.Cleanup makes it writable, as ModuleProxy does | `TestTheModuleCanBePinned` |

Handlers callers must write: 0
```

```
git add internal/floortest cmd/floor/pin_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 8: The socket path, `inCI`, and the two links

**Files:**
- Modify: `internal/floortest/floortest.go` (a new `ShortTempDir`), `floortest_test.go`
- Modify: `cmd/floor/run.go` (`inCI`), `run_test.go` (the `CI` table and the socket subtest)
- Create: `cmd/floor/link_test.go` (`TestTheModuleFolderReachedThroughALink`)

**Interfaces:**
- Consumes: task 7's `ToolchainOnPath`; `floortest.Env`, `floortest.Fixture`, `floortest.Toolchain`,
  `floortest.ExeSuffix`.
- Produces: `func ShortTempDir(t testing.TB) string`
  A folder whose path is short enough for a Unix socket's: made under the system's
  temporary folder and removed when the test that made it ends; a socket at
  `<folder>/a.go` has a path of at most 26 bytes under `/tmp`, 71 under the
  macOS runner's `TMPDIR` and 61 under the Windows runner's `TEMP` (G99).
- Produces: `func inCI(env []string) bool`
  Whether the last entry named `CI` reads exactly `true`; the name is
  compared without case on Windows, as its environment does, and the value
  exactly, on every system (G100).
- Produces: `func TestTheModuleFolderReachedThroughALink(t *testing.T)`
  The command in a module reached through a symbolic link names each finding
  relative to the link and never by the link's target (G101).
- Produces: `func TestTheToolchainLinkRuns(t *testing.T)`
  In `internal/floortest`: the toolchain under test, run by the name on the
  `PATH` that `ToolchainOnPath` builds, prints its own version line (G104).

The rules:

1. `ShortTempDir` is `os.MkdirTemp("", "floor-")`, with
   `t.Cleanup(func() { _ = os.RemoveAll(dir) })`; a failure fails t. The socket subtest of
   `TestACountThatCannotReadAFileStopsTheRun` writes its `go.mod` and `r.go` into that folder with
   `os.WriteFile` rather than calling `floortest.WriteModule`, which makes a folder of its own, and
   keeps its skip when the socket is refused (G99; H17, section 4: 107 bytes is the longest socket
   path that works on Linux, 103 on macOS and 107 on Windows, and the socket's path is at most 26, 71
   and 61 bytes on the three systems).
2. `inCI` keeps its rule for the value and its last-entry-wins order; the name is compared with
   `strings.EqualFold` when `runtime.GOOS == "windows"` and exactly otherwise (G100). The table of
   `TestInCI` gains `{[]string{"ci=true"}, runtime.GOOS == "windows"}`.
3. `TestTheModuleFolderReachedThroughALink` takes `dir := floortest.Fixture(t, "errcheck")`, makes
   `link := filepath.Join(t.TempDir(), "m")` with `os.Symlink(dir, link)` and skips when the system
   refuses it, then runs
   `runFloor(t, link, ledger.Embedded(), floortest.Env(t, "PWD="+link), "check")`, which gives the
   command `inv.dir = link` and `PWD` the link, as a shell that entered through it gives them. It
   expects exit 1, the row's heading, a finding line holding `errcheck.go:`, and `out` to hold no
   path of the target folder (G101; plan 3's Y13 set `PWD` for the tool, and this proves the
   command's own paths on three systems).
4. `TestTheToolchainLinkRuns` reads `machineModCache(t)` through the package's own helper, lists
   `<cache>/golang.org/toolchain@v0.0.1-go*.<runtime.GOOS>-<runtime.GOARCH>` in name order, takes the
   first toolchain that is not `runtime.Version()` and whose name `Toolchain` accepts, and skips when
   there is none. It then sets `FLOOR_TEST_TOOLCHAIN` to it with `t.Setenv`, takes
   `env := Env(t, ToolchainOnPath(t)...)`, sets the process's `PATH` to that entry's first element
   with `t.Setenv`, finds the file with `exec.LookPath(tc + ExeSuffix())`, runs it with `version`,
   and expects a first line `go version <tc> <goos>/<goarch>` (G104; H17, section 2.5: Windows finds
   `go1.27.4.exe` through `PATHEXT`). The test is not parallel, since it sets two variables.
   G90's step gives the runner the other toolchain of the matrix, so the test runs on the six jobs
   too.

- [ ] **Step 1: Write the failing tests**

`TestShortTempDir` (in `floortest_test.go`): a parent test with one subtest. The subtest calls
`ShortTempDir(t)`, writes a file into the folder and gives the folder's path to the parent. The
parent checks that the base name begins `floor-` and that the folder is under `os.TempDir()`, and,
after the subtest has returned, that the folder no longer exists.
`TestInCI`'s new row; `TestTheModuleFolderReachedThroughALink`; `TestTheToolchainLinkRuns`; and the
socket subtest's body changed to `ShortTempDir` with its two `os.WriteFile` calls.

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/floortest/ ./cmd/floor/ -run 'TestShortTempDir|TestInCI|TestTheModuleFolderReachedThroughALink|TestTheToolchainLinkRuns|TestACountThatCannotReadAFileStopsTheRun'`
Expected: FAIL: `undefined: ShortTempDir`, and the two new tests undefined; the `ci=true` row passes
on Linux and fails on Windows, where the table wants true and `inCI` of today returns false.

- [ ] **Step 3: Implement**, with the interface comments from the Interfaces block

- [ ] **Step 4: Run the gate and the own floor**

Expected: the three forms pass; after this task `TestTheHostGapIsNamed` is the only skip in every
form (H13; the socket subtest, which skipped under H13's long `TMPDIR`, now runs under `/tmp`, 26
bytes); `gofmt -l cmd internal`
prints nothing; `go vet ./...` clean; the own floor ends `Result: PASS` with
`Suppressions in this repo: 2`.

- [ ] **Step 5: Commit**

Message file: `Fit the socket's path, read CI's name as Windows does, and prove the two links`,
a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| os.MkdirTemp in ShortTempDir | expose | a failure fails the test with the system's error | `TestShortTempDir` |
| A socket the system still refuses | define-out | the subtest skips with its reason, as before | `TestACountThatCannotReadAFileStopsTheRun` |
| A link the system refuses | define-out | the test skips with the system's error | `TestTheModuleFolderReachedThroughALink`, `TestTheToolchainLinkRuns` |
| No second toolchain in the cache | define-out | the test skips and says which folder it looked in | `TestTheToolchainLinkRuns` |

Handlers callers must write: 0
```

```
git add internal/floortest cmd/floor/run.go cmd/floor/run_test.go cmd/floor/link_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```
