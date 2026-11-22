# Tasks 10, 11 and 12: the test data and the module proxy; the command, the harness and the row; the proofs

Read `README.md` first. Spec: 4.2 (named checks); 6.4 "Fixture" (lines 931 to 970); 8, "Where
gofloor writes" (lines 1287 to 1292); 9.2 (lines 1326 to 1339); 9.3 (lines 1341 to 1380); 12,
network use 3 (lines 1617 to 1619); 14, point 9. Rulings A3, A4, B6, D3 to D6; trial T1.

### Task 10: The fixed records, the harmless dependency, the fixture and the module proxy

Nothing is registered in this task, and the suite stays green: the fixture has no ledger row yet,
and no test walks `testdata/fixtures` (Step 1 checks it).

**Files:**
- Modify: `internal/floortest/archive.go` (`Records`); Create: `internal/floortest/modproxy.go`
- Create: `testdata/osv/fixed/MAL-2026-0001.json`, `GO-2026-0100.json`, `MAL-2026-0002.json`
- Create: `testdata/modproxy/example.com/harmless/v1.0.0/go.mod`, `harmless.go`, and the same in
  `v1.1.0/`
- Create: `testdata/fixtures/compromised/go.mod`, `go.sum`, `harmlessuse/use.go`,
  `harmlessuse/use_test.go`
- Test: `internal/floortest/floortest_test.go`

**Interfaces:**
- Consumes: Task 3's `floortest.Member`; plan 1's `floortest.ModuleRoot`, `floortest.Toolchain`,
  `floortest.Env`.
- Produces: `func Records(t testing.TB, set string, names ...string) []Member`
  (in `internal/floortest`) The files of testdata/osv/<set> of gofloor's
  module as archive members named by their file names: all of them in name
  order when names is empty, else those named, in the order given.
- Produces: `func ModuleProxy(t testing.TB) []string`
  (in `internal/floortest`) The environment that lets a Go command of a test
  resolve the modules of testdata/modproxy offline and from a module cache of
  the test's own, as NAME=value entries for Env; skips t, saying why, where the
  toolchain under test cannot be reached that way (P11).

- [ ] **Step 1: Check that no test walks the fixtures folder**

Run: `grep -rn fixtures --include='*.go' cmd internal`
Expected: only `floortest.Fixture` and its comments, `floortest_test.go`'s read of the `tidy`
fixture and a comment of `proofs_test.go`; no test lists the folder (checked at `e62f877` when
this plan was revised). If one does, the fixture `testdata/fixtures/compromised` moves to Task 11.

- [ ] **Step 2: Write the test data**

`testdata/modproxy/example.com/harmless/v1.0.0/go.mod` (39 bytes, T1):

```
module example.com/harmless

go 1.26.0
```

`testdata/modproxy/example.com/harmless/v1.0.0/harmless.go` (140 bytes, T1):

```go
// Package harmless does nothing harmful.
package harmless

// Hello returns a greeting.
func Hello() string { return "hello from v1.0.0" }
```

The `v1.1.0` folder holds the same `go.mod`, and `harmless.go` with `hello from v1.1.0` in place of
`hello from v1.0.0`. Byte for byte T1's files, so that their `h1:` hashes are T1's (K10).

`testdata/fixtures/compromised/go.mod`:

```
module example.com/compromised

go 1.26.0

require example.com/harmless v1.0.0
```

`testdata/fixtures/compromised/go.sum`, the two lines of the required version (T1, 1.3):

```
example.com/harmless v1.0.0 h1:EI1tqsoBePnT1T8UebeJ2uPwPrr21qu6rUXJAK5Lu5Q=
example.com/harmless v1.0.0/go.mod h1:h8QdUAeu7Dkdsqd0ihvLNeW/SSs3UOLAumFFOe0wMu8=
```

`testdata/fixtures/compromised/harmlessuse/use.go`:

```go
// Package harmlessuse calls the harmless dependency that the made-up report of gofloor's fixed
// archive names, so that its test runs that dependency's code.
package harmlessuse

import "example.com/harmless"

// Greet calls the dependency.
func Greet() string { return harmless.Hello() }
```

`testdata/fixtures/compromised/harmlessuse/use_test.go` (the marker of D6; `go test` does not cache
a run with `-shuffle`, by `go help test`: a flag outside the cacheable set; through gofloor's own
Go commands, under both toolchains, the marker came back on a second run, and the fixture
resolved, built and tested offline: plan-2-review-trials.md, trial 6):

```go
package harmlessuse

import (
	"os"
	"testing"

	"example.com/harmless"
)

// TestGreet writes the file test-ran in its folder, the marker that the proof of rule 12 looks
// for: it exists only when this test ran.
func TestGreet(t *testing.T) {
	if err := os.WriteFile("test-ran", nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if Greet() != harmless.Hello() {
		t.Fatal("Greet differs from harmless.Hello")
	}
}
```

`testdata/osv/fixed/MAL-2026-0001.json`, the made-up report of 9.3 (its range begins at `0` and
has a `fixed` event, so it covers v1.0.0 and not v1.1.0: 6.4, lines 947 to 950):

```json
{"schema_version": "1.7.3", "id": "MAL-2026-0001", "modified": "2026-11-20T00:00:00Z", "summary": "Made-up report for example.com/harmless, in gofloor's test data", "affected": [{"package": {"ecosystem": "Go", "name": "example.com/harmless"}, "ranges": [{"type": "SEMVER", "events": [{"introduced": "0"}, {"fixed": "1.1.0"}]}]}]}
```

`testdata/osv/fixed/GO-2026-0100.json`, a report that does not count and would cover v1.0.0 if it
did:

```json
{"schema_version": "1.7.3", "id": "GO-2026-0100", "modified": "2026-11-20T00:00:00Z", "summary": "Made-up advisory that is not MAL-", "affected": [{"package": {"ecosystem": "Go", "name": "example.com/harmless"}, "ranges": [{"type": "SEMVER", "events": [{"introduced": "0"}, {"fixed": "1.0.1"}]}]}]}
```

`testdata/osv/fixed/MAL-2026-0002.json`, a report that counts for a module no fixture requires:

```json
{"schema_version": "1.7.3", "id": "MAL-2026-0002", "modified": "2026-11-20T00:00:00Z", "summary": "Made-up report for a module no fixture requires", "affected": [{"package": {"ecosystem": "Go", "name": "example.com/typosquat"}, "ranges": [{"type": "SEMVER", "events": [{"introduced": "0"}]}]}]}
```

- [ ] **Step 3: Write the failing tests**

`internal/floortest/floortest_test.go`, add:

```go
// hash1 is the h1: hash of go.sum over files, by T1, 1.4: for each file in name order, the SHA-256
// of its content in hex, two spaces, its name and a newline; h1: is the base64 SHA-256 of those
// lines.
func hash1(files map[string][]byte) string {
	names := slices.Sorted(maps.Keys(files))
	var b strings.Builder
	for _, n := range names {
		fmt.Fprintf(&b, "%x  %s\n", sha256.Sum256(files[n]), n)
	}
	sum := sha256.Sum256([]byte(b.String()))
	return "h1:" + base64.StdEncoding.EncodeToString(sum[:])
}

// TestTheFixtureGoSumMatchesTheModuleProxy: a stale go.sum fails here, not in a Go command (D5).
func TestTheFixtureGoSumMatchesTheModuleProxy(t *testing.T) {
	root := ModuleRoot(t)
	src := filepath.Join(root, "testdata", "modproxy", "example.com", "harmless", "v1.0.0")
	read := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join(src, name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	zipHash := hash1(map[string][]byte{
		"example.com/harmless@v1.0.0/go.mod":      read("go.mod"),
		"example.com/harmless@v1.0.0/harmless.go": read("harmless.go"),
	})
	mod := hash1(map[string][]byte{"go.mod": read("go.mod")})
	want := "example.com/harmless v1.0.0 " + zipHash + "\nexample.com/harmless v1.0.0/go.mod " + mod + "\n"
	got, err := os.ReadFile(filepath.Join(root, "testdata", "fixtures", "compromised", "go.sum"))
	if err != nil || string(got) != want {
		t.Fatalf("go.sum =\n%s\nwant\n%s", got, want)
	}
}

func TestModuleProxy(t *testing.T) {
	env := ModuleProxy(t)
	values := map[string]string{}
	for _, kv := range env {
		name, value, _ := strings.Cut(kv, "=")
		values[name] = value
	}
	if values["GONOSUMDB"] != "example.com/harmless" || values["GOMODCACHE"] == "" {
		t.Fatalf("env = %q", env)
	}
	u, err := url.Parse(values["GOPROXY"])
	if err != nil || u.Scheme != "file" {
		t.Fatalf("GOPROXY = %q, %v", values["GOPROXY"], err)
	}
	p := u.Path
	if runtime.GOOS == "windows" {
		p = strings.TrimPrefix(p, "/") // file:///C:/...
	}
	dir := filepath.Join(filepath.FromSlash(p), "example.com", "harmless", "@v")
	if b, err := os.ReadFile(filepath.Join(dir, "list")); err != nil || string(b) != "v1.0.0\nv1.1.0\n" {
		t.Fatalf("list = %q, %v", b, err)
	}
	z, err := zip.OpenReader(filepath.Join(dir, "v1.0.0.zip"))
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	var names []string
	for _, f := range z.File {
		names = append(names, f.Name)
	}
	if !slices.Equal(names, []string{"example.com/harmless@v1.0.0/go.mod", "example.com/harmless@v1.0.0/harmless.go"}) {
		t.Errorf("zip members = %q", names)
	}
	for _, name := range []string{"v1.0.0.mod", "v1.0.0.info", "v1.1.0.zip"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Error(err)
		}
	}
}

func TestRecords(t *testing.T) {
	var names []string
	for _, m := range Records(t, "fixed") {
		names = append(names, m.Name)
	}
	if !slices.Equal(names, []string{"GO-2026-0100.json", "MAL-2026-0001.json", "MAL-2026-0002.json"}) {
		t.Errorf("Records(fixed) = %q", names)
	}
	if ms := Records(t, "fixed", "MAL-2026-0002.json", "MAL-2026-0001.json"); len(ms) != 2 || ms[0].Name != "MAL-2026-0002.json" || len(ms[1].Data) == 0 {
		t.Errorf("Records(fixed, two names) = %+v", ms)
	}
}
```

- [ ] **Step 4: Run the tests to see them fail**

Run: `go test ./internal/floortest/`
Expected: FAIL: `undefined: Records`, `undefined: ModuleProxy`.

- [ ] **Step 5: Implement**, with the interface comments from the Interfaces block

`Records`: read the folder `testdata/osv/<set>` under `ModuleRoot`, sorted by name; a missing name
fails t.

`ModuleProxy`:

1. For each folder `testdata/modproxy/<module>/<version>` (its parent's slash path from
   `testdata/modproxy` is the module path; the module paths hold no capital letter, which the proxy
   protocol would escape), write into a new temporary folder `<module>/@v/<version>.mod` (the
   folder's `go.mod`), `<version>.info` (`{"Version":"<version>","Time":"2026-01-01T00:00:00Z"}`),
   `<version>.zip` (each file of the folder, in name order, as `<module>@<version>/<file>`), and
   `<module>/@v/list` (the versions in order, one per line).
2. `GOMODCACHE` is a folder `modcache` in a new temporary folder; a `t.Cleanup`, registered after
   that folder was made, makes every folder in it writable (`os.Chmod(dir, 0o755)`) before the
   temporary folder's own cleanup removes it (T1, 1.5: the Go command leaves them read-only, and
   gofloor sets `GOFLAGS` itself, so `-modcacherw` cannot be passed).
3. `GOPROXY` is `file://` and the proxy folder's absolute slash path, with a `/` before a Windows
   drive letter (not tried on Windows; T1: a relative `file://` is refused). `GONOSUMDB` is the
   module paths joined by commas, so that a wrong `go.sum` can never reach the checksum database
   (D5).
4. When `Toolchain(t)` is not `runtime.Version()`: run `go env GOMODCACHE` with `Env(t)` (it reads
   only); the toolchain's binary is
   `<that folder>/golang.org/toolchain@v0.0.1-<toolchain>.<GOOS>-<GOARCH>/bin/go`, with `.exe` on
   Windows. When it is absent, skip:
   `the toolchain <toolchain> is not in the module cache (<path>), and a module cache of the test's own holds no toolchain`.
   Link it as `<toolchain>` (`.exe` on Windows) in a new temporary folder with `os.Symlink`; on an
   error, skip: `cannot make a symbolic link here, so the toolchain <toolchain> cannot be put on the PATH: <error>`.
   `PATH` is that folder, `os.PathListSeparator` and this process's `PATH` (T1, 1.6: the Go command
   looks on the `PATH` first, and the linked toolchain finds its own GOROOT in the real module
   cache).

- [ ] **Step 6: Run the whole suite**

Run: `go test ./...`, then `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./...`, `gofmt -l .` and
`go vet ./...`
Expected: `ok` for every package under both toolchains; `gofmt` and `go vet` clean.
`TestModuleProxy` runs under both on this machine: go1.26.0 is in the module cache.

- [ ] **Step 7: Commit**

Message file: `Add the fixed OSV records, the harmless dependency, the compromised fixture and a module proxy for tests`,
a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| A toolchain under test that a module cache of the test's own cannot reach (P11) | expose | ModuleProxy skips t and says why, so that a test that resolves the dependency reports a skip, not a failure | none on this machine: go1.26.0 and go1.27.3 are both reachable here, so the skip never fires; `TestModuleProxy` runs the path that does not skip |
| A name that Records does not find | crash | fails t: only a mistake in a test names a record that is not there | `-` |

Handlers callers must write: 1 (a skip)
```

```
git add internal/floortest testdata/osv/fixed testdata/modproxy testdata/fixtures/compromised
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 11: The command runs `compromised`, with an archive in every test

**Files:**
- Modify: `cmd/floor/main.go` (the cache folder, the address, the clock; the package comment),
  `cmd/floor/run.go` (`invocation`, `Shared`; `run`'s comment)
- Modify: `internal/checks/registry.go` (`All`, its comment, the comment on `Select`'s loop)
- Modify: `internal/ledger/ledger.json`
- Test: `cmd/floor/run_test.go`, `cmd/floor/proofs_test.go`, `internal/checks/registry_test.go`,
  `internal/ledger/ledger_test.go`

**Interfaces:**
- Consumes: Task 6's `osv.Source`, `osv.NewLoader`, `floortest.CacheFolder`,
  `floortest.RefusingAddress`; Task 3's `floortest.Member`; Task 9's `checks.Compromised`,
  `Shared.OSV`, `Shared.FloorJSON`; Task 10's `floortest.Records`, `floortest.ModuleProxy`; plan
  1's `run`, `invocation`, `lastLine`, `floortest.Fixture`, `floortest.Env`,
  `floortest.ModuleRoot`, `repo.Module.HasFloorJSON`.
- Produces: `type invocation struct { args []string; dir string; env []string; stdout io.Writer; ledger *ledger.Ledger; version string; exec tools.ExecFunc; cacheDir string; cacheDirErr error; archive string; now func() time.Time }`
  One run of the command: plan 1's fields, then gofloor's cache folder
  (<user cache folder>/gofloor, empty when cacheDirErr says why the user's
  cache folder could not be found), the OSV archive's address, and the clock of
  its refresh (nil: time.Now). These are the test seams; no setting (A4, K5).
- Produces: `const osvAddress = "https://osv-vulnerabilities.storage.googleapis.com/Go/all.zip"`
  The public OSV archive for Go (6.4, line 684), which main gives every run.
  No test gives a run this address.
- Produces: `func userAgent(version string) string`
  The User-Agent of the archive's requests: gofloor/<version>, and gofloor/devel
  when the build names no version ("" or "(devel)") (A4; 6.4, line 727).
- Produces: `func cacheFolder(userCache string, err error) (string, error)`
  gofloor's cache folder, userCache/gofloor, from what os.UserCacheDir gave.
  The error says why there is none: err itself, or "<userCache> is not an
  absolute path", since a relative one would put the cache inside the folder
  the command runs in (K15).

- [ ] **Step 1: Write the failing tests**

`internal/ledger/ledger_test.go`: `TestEmbeddedParses` wants the rules
`[]string{"tidy", "compromised", "build", "test"}`; `TestRowAndWithout` wants `len(l.Rows) != 4`;
`TestRowsOfTheGoCommandAreComplete` becomes:

```go
// TestRowsWithoutAPinnedToolAreComplete: the rows of tidy, build and test name the Go command, the
// row of compromised names gofloor itself, and none holds a pinned version or a toolchain (9.2).
func TestRowsWithoutAPinnedToolAreComplete(t *testing.T) {
	tool := map[string]string{"tidy": "go", "compromised": "gofloor", "build": "go", "test": "go"}
	for _, r := range Embedded().Rows {
		if r.Check == "" || r.DefectClass == "" || r.Reason == "" || r.Fixture == "" || len(r.Expect) == 0 {
			t.Errorf("row %q lacks a field: %+v", r.Rule, r)
		}
		if r.Tool != tool[r.Rule] || r.Version != "" || r.Toolchain != "" {
			t.Errorf("row %q: tool %q, version %q, toolchain %q; want tool %q and no version (9.2)", r.Rule, r.Tool, r.Version, r.Toolchain, tool[r.Rule])
		}
	}
}
```

`internal/checks/registry_test.go`: `TestRegistry` wants `All` as `tidy, compromised, build, test`,
`Enabled(l.Without("build"))` as `tidy, compromised, test`, and these rows of `Select`:

```go
		{checks.Enabled(l), nil, []string{"tidy", "compromised", "build", "test"}, ""},
		{checks.Enabled(l), []string{"test"}, []string{"compromised", "build", "test"}, ""},
		{checks.Enabled(l), []string{"test", "tidy"}, []string{"tidy", "compromised", "build", "test"}, ""},
		{checks.Enabled(l), []string{"build", "build"}, []string{"build"}, ""},
		{checks.Enabled(l), []string{"compromised"}, []string{"compromised"}, ""},
		{checks.Enabled(l), []string{"lint"}, nil, `unknown check "lint"`},
		{checks.Enabled(l.Without("build")), []string{"test"}, []string{"compromised", "test"}, ""},
		{checks.Enabled(l.Without("compromised")), []string{"test"}, []string{"build", "test"}, ""},
		{checks.Enabled(l.Without("build")), []string{"build"}, nil, `check "build" is switched off in this ledger`},
```

`cmd/floor/run_test.go`: the harness. `runFloor` keeps its signature for every existing caller;
add above it:

```go
// testNow is the clock of every run in these tests; the state file that runFloor writes names it,
// so that no run refreshes unless its test asks for one (9.3).
var testNow = time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)

// runFloorIn runs floor in dir with the ledger l and the environment env, with cache as gofloor's
// cache folder, an archive address that refuses (B6) and testNow as the clock.
func runFloorIn(t *testing.T, cache, dir string, l *ledger.Ledger, env []string, args ...string) (int, string) {
	t.Helper()
	var out strings.Builder
	code := run(context.Background(), invocation{args: args, dir: dir, env: env, stdout: &out, ledger: l, version: "v0.0.0-test",
		cacheDir: cache, archive: floortest.RefusingAddress(t), now: func() time.Time { return testNow }})
	return code, out.String()
}

// runFloor runs floor as runFloorIn does, in a cache folder of the test's own that holds the fixed
// archive, last refreshed at testNow (D4).
func runFloor(t *testing.T, dir string, l *ledger.Ledger, env []string, args ...string) (int, string) {
	t.Helper()
	return runFloorIn(t, floortest.CacheFolder(t, floortest.Records(t, "fixed"), testNow), dir, l, env, args...)
}
```

Change, in `run_test.go`: `TestCommandLinesGofloorDoesNotAccept`'s `valid` to
`"Valid checks: tidy, compromised, build, test\n"`; `TestCheckOnTheCleanModule`'s patterns gain
`"\ncompromised       ok"`, and the output must not contain `could not be refreshed` (no run
refreshes with a fresh state file); `TestNamedChecksRunWhatTheyNeed`'s first run must also contain
`"\ncompromised       ok"`, since a named `test` runs `compromised` before it (4.2). Add:

```go
func TestUserAgent(t *testing.T) {
	for version, want := range map[string]string{"v0.1.0": "gofloor/v0.1.0", "(devel)": "gofloor/devel", "": "gofloor/devel"} {
		if got := userAgent(version); got != want {
			t.Errorf("userAgent(%q) = %q, want %q", version, got, want)
		}
	}
}

// TestNoUserCacheFolder is Review Focus 1: with no user cache folder the refresh fails with that
// cause, and with no archive the check is the archive's gap (B7; 5.1).
func TestNoUserCacheFolder(t *testing.T) {
	var out strings.Builder
	code := run(context.Background(), invocation{args: []string{"check", "compromised"}, dir: floortest.Fixture(t, "clean"),
		env: floortest.Env(t), stdout: &out, ledger: ledger.Embedded(), version: "v0.0.0-test",
		cacheDirErr: errors.New("neither $XDG_CACHE_HOME nor $HOME are defined"), archive: floortest.RefusingAddress(t),
		now: func() time.Time { return testNow }})
	got := out.String()
	for _, want := range []string{"\ncompromised       gap ",
		"\n    Cause: the user's cache folder could not be found: neither $XDG_CACHE_HOME nor $HOME are defined\n",
		"\nNot verified on this host\n  compromised: gofloor has no copy of the public OSV archive, and its refresh failed, so no dependency was checked\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("output lacks %q:\n%s", want, got)
		}
	}
	if code != 0 || lastLine(got) != "Result: PASS with gaps (compromised)" {
		t.Errorf("code %d, output:\n%s", code, got)
	}
}

// TestTheUserCacheFolder: main's reading of os.UserCacheDir. A relative HOME gives a relative
// folder with no error (plan-2-review-trials.md, trial 5), which would put the cache inside the
// folder the command runs in, against "Writes" (K15).
func TestTheUserCacheFolder(t *testing.T) {
	user := t.TempDir()
	if dir, err := cacheFolder(user, nil); dir != filepath.Join(user, "gofloor") || err != nil {
		t.Errorf("an absolute folder: %q, %v", dir, err)
	}
	relative := filepath.Join("relative", "home", ".cache")
	if dir, err := cacheFolder(relative, nil); dir != "" || err == nil || err.Error() != relative+" is not an absolute path" {
		t.Errorf("a relative folder: %q, %v", dir, err)
	}
	cause := errors.New("neither $XDG_CACHE_HOME nor $HOME are defined")
	if dir, err := cacheFolder("", cause); dir != "" || err != cause {
		t.Errorf("no folder: %q, %v", dir, err)
	}
}

// TestTheArchiveAddressIsTheSpecs: osvAddress is the address of section 7's third example (6.4,
// line 684). The test reads it from the expected output, so that no test source names it.
func TestTheArchiveAddressIsTheSpecs(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(floortest.ModuleRoot(t), "internal", "report", "testdata", "example3.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(b), "\n") {
		if address, ok := strings.CutPrefix(line, "    Archive: "); ok {
			if address != osvAddress {
				t.Errorf("osvAddress differs from the address of example3.txt")
			}
			return
		}
	}
	t.Fatal("example3.txt has no Archive: line")
}

// TestTheWayOutUnderANestedModule is Review Focus 2: under the block of the nested module tools, the
// way out names the root module's folder and, since the root has a floor.json without the setting,
// the object to set (6.4, lines 840 to 845; D8). Its one bad record is written here.
func TestTheWayOutUnderANestedModule(t *testing.T) {
	dir := floortest.Fixture(t, "nested")
	if err := os.WriteFile(filepath.Join(dir, "floor.json"), []byte(`{"profile": "standard"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	members := append(floortest.Records(t, "fixed"), floortest.Member{Name: "MAL-2026-0000.json", Data: []byte("{")})
	code, out := runFloorIn(t, floortest.CacheFolder(t, members, testNow), dir, ledger.Embedded(), floortest.Env(t), "check", "compromised")
	_, section, ok := strings.Cut(out, "\ncompromised · tools\n")
	section, _, _ = strings.Cut(section, "\n\n")
	if code != 2 || !ok || !strings.Contains(section, "\n  as unverified by setting this object in the floor.json in the root module's folder:\n    \"compromised\": {\n") ||
		!strings.Contains(section, "  The record MAL-2026-0000.json in the public OSV archive is not valid JSON.\n") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}
```

`cmd/floor/proofs_test.go`: in `TestRowProofs`, the row `compromised` runs both proofs in the
module proxy's environment, since proof 2 builds and tests code that imports the dependency:

```go
			env := floortest.Env(t)
			if row.Rule == "compromised" {
				env = floortest.Env(t, floortest.ModuleProxy(t)...)
			}
```

and both `runFloor` calls of the subtest take `env` in place of `floortest.Env(t)`. In
`TestRefusals` the result line is `Result: ERROR (tidy, compromised, build, test)` and the loop over
names is `[]string{"tidy", "compromised", "build", "test"}`; in `TestAToolchainThatCannotBeHad` the
result line is the same.

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./...`
Expected: FAIL: `unknown field cacheDir in struct literal`, `undefined: cacheFolder`, and the
changed lists of `ledger` and `checks`.

- [ ] **Step 3: Implement**, with the interface comments from the Interfaces block

`ledger.json` gains, between the rows of `tidy` and `build`:

```json
    {
      "rule": "compromised",
      "check": "compromised",
      "tool": "gofloor",
      "defect_class": "a dependency is a module reported as malicious",
      "reason": "a malicious module's code runs with the rights of whoever tests or runs this code, and it was written to do harm.",
      "fixture": "testdata/fixtures/compromised",
      "expect": ["require example.com/harmless v1.0.0", "MAL-2026-0001 reports example.com/harmless v1.0.0 as malicious and covers: introduced 0, fixed 1.1.0"]
    },
```

`expect` holds no line number: the harness's toolchain line moves the require line (K12).

`checks.All` returns `Tidy, Compromised, Build, Test`. Its comment
(`internal/checks/registry.go:10-11`, "tidy, build and test in plan 1. Plans 2 and 3 insert theirs
in place.") becomes "tidy, compromised, build and test; plan 3 inserts lint and vulnerabilities in
place.", and the comment of `Select`'s loop no longer names `compromised` as missing.

`cacheFolder`: with `err` set, `""` and `err`; with a `userCache` that `filepath.IsAbs` refuses,
`""` and the error of the Interfaces block; otherwise `filepath.Join(userCache, "gofloor")` and
nil.

`main`: `cacheDir, cacheDirErr` are `cacheFolder(os.UserCacheDir())`. `archive` is `osvAddress`,
`now` is `time.Now`. The package comment (`cmd/floor/main.go:1-2`, "In plan 1 it has one command,
check, and writes only its output.") becomes "It has one command, check, and writes its output
and, for compromised, its cache folder (section 8)."

`run`: `Shared` gains `OSV: osv.NewLoader(osv.Source{Dir: <filepath.Join(inv.cacheDir, "osv"), or ""
with cacheDirErr>, DirErr: inv.cacheDirErr, Address: inv.archive, UserAgent: userAgent(inv.version),
Now: inv.now})` and `FloorJSON: root.HasFloorJSON` (K6). `run`'s comment, "writing only to
inv.stdout", becomes "writing only to inv.stdout and, through compromised, the cache folder".
Nothing else of `run` changes: a run that selects no `compromised` never loads (K8).

- [ ] **Step 4: Run the whole suite**

Run: `go test ./...`, then `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./...`, `gofmt -l .` and
`go vet ./...`
Expected: `ok` for every package under both toolchains; `gofmt` and `go vet` clean.
`TestRowProofs/compromised` runs under both on this machine: go1.26.0 is in the module cache.

- [ ] **Step 5: Commit**

Message file: `Run compromised in every check: register it, give the command its cache folder, address and clock, and give every test an archive`,
a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| os.UserCacheDir fails, or gives a folder that is not absolute (K15) | aggregate | cacheFolder turns both into cacheDirErr, which becomes the refresh's cause, and with no archive the archive's gap (B7) | `TestTheUserCacheFolder`, `TestNoUserCacheFolder` |
| The cache folder, the address and the clock (invocation fields) | default | main sets the user cache folder, osvAddress and time.Now; only tests set others; no setting or variable (A4) | `TestTheArchiveAddressIsTheSpecs`, `TestNoUserCacheFolder`, every proof through `runFloor` |
| A build with no version | define-out | the User-Agent reads gofloor/devel | `TestUserAgent` |

Handlers callers must write: 0
```

```
git add cmd/floor internal/checks/registry.go internal/checks/registry_test.go internal/ledger
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 12: The proofs of 6.4 "Fixture" and of 9.3

**Files:**
- Create: `testdata/osv/variants/MAL-2026-0000.json`, `MAL-2026-0003.json`, `MAL-2026-0004.json`,
  `MAL-2026-0005.json`, `MAL-2026-0006.json`, `GO-2026-0007.json`, `GO-2026-0008.json`,
  `MAL-2026-0009.json`
- Create: `cmd/floor/compromised_test.go`

**Interfaces:**
- Consumes: Task 11's `runFloorIn`, `runFloor`, `testNow` and `invocation`'s fields `cacheDir`,
  `archive` and `now`;
  Task 10's `floortest.Records`, `floortest.ModuleProxy`; Task 6's `floortest.CacheFolder`,
  `floortest.RefusingAddress`; Task 3's `floortest.Member`; Task 9's `repo.RequireLine`; plan 1's
  `run`, `invocation`, `lastLine`, `ranAndPassed`, `raceRuns`, `floortest.Fixture`,
  `floortest.Env`, `floortest.WriteModule`, `floortest.Toolchain`, `floortest.ModuleRoot`.
- Produces: nothing other tasks use.

Two kinds of run (D5). A **full** run is `check` in the module proxy's environment
(`floortest.Env(t, floortest.ModuleProxy(t)...)`): it resolves the dependency, builds and tests,
and skips where `ModuleProxy` skips. An **alone** run is `check compromised` in `floortest.Env(t)`:
it resolves nothing, needs neither the proxy nor a module cache of its own, and runs under any
toolchain (the runner fetches only for a check that declares `NeedsDependencies`, plan 1's E15). A
sentence about the fixture's `test` or a whole run's exit code is proven by a full run; one about
what `compromised` says, by a run alone.

| Sentence (spec line) | Test, or row of a table test | Run |
| --- | --- | --- |
| The fixture fails `compromised` alone: its `test` is `not run` for that reason and its other checks pass (932 to 934) | `TestTheCompromisedFixtureFailsCompromisedAlone` | full |
| A marker that its test leaves is absent after the run, and present when the row is switched off (934 to 935) | `TestACompromisedDependencyStopsTheTests` | full |
| One with a damaged record makes the check exit with 2 (937 to 939) | `TestCopiesOfTheArchive`, row "a damaged record" | alone |
| One with a record that counts and has an unknown range type for the fixture's dependency makes it exit with 2 (938 to 939) | `TestCopiesOfTheArchive`, row "an unknown range type for the dependency" | alone |
| One with an unknown range type, or a Go entry whose `ranges` is not a list, for a module the fixture does not require passes (939 to 940) | `TestCopiesOfTheArchive`, rows "an unknown range type for another module", "ranges not a list for another module" | alone |
| One with a record that is not valid JSON makes it exit with 2 (941) | `TestCopiesOfTheArchive`, row "not valid JSON" | alone |
| One with a record that counts and whose `affected` is not a list makes it exit with 2 (941 to 942) | `TestCopiesOfTheArchive`, row "affected not a list" | alone |
| One that holds the made-up report and also either record fails the dependency; `test` is `not run`; the output names the record (942 to 945) | `TestAFailureWinsOverARecordThatCannotBeRead`, two rows | full |
| A `GO-` record whose `aliases` name a `MAL-` identifier fails the dependency it covers (945 to 946) | `TestCopiesOfTheArchive`, row "a GO- record with a MAL- alias" | alone |
| One that names the identifier only under `related` passes, and so does a withdrawn `MAL-` record (946 to 947) | `TestCopiesOfTheArchive`, rows "MAL- under related only", "withdrawn" | alone |
| The made-up report covers one version and not a later one: the message for some versions, and the later version passes (947 to 950) | `TestTheCompromisedFixtureFailsCompromisedAlone` (the message); `TestCopiesOfTheArchive`, row "the later version" | full; alone |
| With the setting, the copy with a record that is not valid JSON is `unverified` and the run exits with 0, also with `CI=true`; the output names the record, the reason and what is left unchecked (950 to 953) | `TestTheSettingMakesTheCheckUnverified` | full |
| A copy with an unknown range type for the dependency is also `unverified` (953 to 954) | `TestTheSettingWithAnUnknownRangeType` | alone |
| The copy that also holds the made-up report still fails; `test` is `not run`; no entry under the heading and no line that the setting was not needed (954 to 957) | `TestTheSettingDoesNotTouchAFailure` | full |
| With the setting, the withdrawn copy passes and the output says that the setting was not needed (957 to 958) | `TestTheSettingWasNotNeeded` | alone |
| No archive and a refresh that cannot reach its server, with `CI=true`, is `unverified` and exits with 0 (958 to 959) | `TestTheSettingCoversTheArchivesGap`, CI half | full |
| The same without `CI` lists the check under "Not verified, allowed by floor.json" and not under "Not verified on this host", and exits with 0 (960 to 961) | `TestTheSettingCoversTheArchivesGap`, other half | full |
| A damaged copy in the cache folder whose refresh fails still gives exit code 2 (961 to 962) | `TestADamagedArchiveIsAnErrorWithTheSetting` | alone |
| So does a module whose `go` line is below 1.17, refused before any check (962 to 963) | `TestAGoLineBelow117WithTheSetting` | `check`, no resolution |
| `allow_unverified` true with an empty `reason`, and false with a `reason`, are exit code 2 with or without an archive (963 to 965) | `TestInvalidValuesOfTheSetting` | `check`, stops before the checks |
| Without the setting, the output for the record that is not valid JSON holds every part of the way out (965 to 966); section 7's third example and the run with the setting on (1040 to 1100) | `TestTheWayOutOfTheSpec` | full |
| 9.3: proofs 1 and 2 of the row (1343 to 1349) | `TestRowProofs/compromised` (Task 11) | full |
| 9.3: the clean module still passes (1350 to 1352) | `TestCheckOnTheCleanModule` (Task 11) | full, no proxy (the clean module has no dependency) |
| 9.3: a cache folder of the harness's own with the fixed archive and a state file, so that a refresh happens only where a proof needs one (1361 to 1363) | `runFloor` (Task 11); `TestCheckOnTheCleanModule` asserts no refresh | |
| 9.3: a run whose archive fails the reading refreshes whatever that time; the refresh fails, the damaged archive stays in use, the check exits with 2 (1363 to 1366) | `TestCopiesOfTheArchive`, row "a damaged record" (it asserts the refresh's lines) | alone |
| 9.3: the archive's gap provoked with no archive (1369 to 1370) | `TestTheArchivesGapIsNamed` | alone |
| 9.3: with an archive, a failed refresh keeps it in use (1370 to 1371) | `TestAFailedRefreshKeepsTheArchiveInUse` | alone |

- [ ] **Step 1: Write the records of the copies**

Each is one line, as the fixed records are.

`testdata/osv/variants/MAL-2026-0000.json`, cut short, so not valid JSON; its name is section 7's:

```
{"id": "MAL-2026-0000", "summary": "A record cut short, as on a day the archive breaks", "affected": [
```

`MAL-2026-0003.json`, an unknown range type for the fixture's dependency:

```json
{"id": "MAL-2026-0003", "affected": [{"package": {"ecosystem": "Go", "name": "example.com/harmless"}, "ranges": [{"type": "GIT", "repo": "https://example.com/harmless", "events": [{"introduced": "0"}]}]}]}
```

`MAL-2026-0004.json`, the same for a module no fixture requires:

```json
{"id": "MAL-2026-0004", "affected": [{"package": {"ecosystem": "Go", "name": "example.com/other"}, "ranges": [{"type": "GIT", "repo": "https://example.com/other", "events": [{"introduced": "0"}]}]}]}
```

`MAL-2026-0005.json`, `ranges` that is not a list, for that module:

```json
{"id": "MAL-2026-0005", "affected": [{"package": {"ecosystem": "Go", "name": "example.com/other"}, "ranges": {"type": "SEMVER", "events": [{"introduced": "0"}]}}]}
```

`MAL-2026-0006.json`, `affected` that is not a list:

```json
{"id": "MAL-2026-0006", "affected": {"package": {"ecosystem": "Go", "name": "example.com/harmless"}, "ranges": [{"type": "SEMVER", "events": [{"introduced": "0"}]}]}}
```

`GO-2026-0007.json`, a `GO-` record with a `MAL-` alias:

```json
{"id": "GO-2026-0007", "aliases": ["MAL-2026-0007"], "affected": [{"package": {"ecosystem": "Go", "name": "example.com/harmless"}, "ranges": [{"type": "SEMVER", "events": [{"introduced": "0"}]}]}]}
```

`GO-2026-0008.json`, the identifier only under `related`:

```json
{"id": "GO-2026-0008", "related": ["MAL-2026-0008"], "affected": [{"package": {"ecosystem": "Go", "name": "example.com/harmless"}, "ranges": [{"type": "SEMVER", "events": [{"introduced": "0"}]}]}]}
```

`MAL-2026-0009.json`, withdrawn:

```json
{"id": "MAL-2026-0009", "withdrawn": "2026-11-01T00:00:00Z", "affected": [{"package": {"ecosystem": "Go", "name": "example.com/harmless"}, "ranges": [{"type": "SEMVER", "events": [{"introduced": "0"}]}]}]}
```

- [ ] **Step 2: Write the tests in `cmd/floor/compromised_test.go`**

```go
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/repo"
)

const exampleReason = "MAL-2026-0000.json in the OSV archive is not valid JSON; reported upstream."

const heldUp = "compromised: held up by the OSV archive or its download, not by this code; see above."

// archiveOf gives the fixed archive's records, without the made-up report unless report is true,
// then the named records of testdata/osv/variants: 6.4's copies, each holding in place of the
// made-up report the record its sentence names.
func archiveOf(t *testing.T, report bool, variants ...string) []floortest.Member {
	t.Helper()
	ms := slices.DeleteFunc(floortest.Records(t, "fixed"), func(m floortest.Member) bool { return !report && m.Name == "MAL-2026-0001.json" })
	if len(variants) > 0 {
		ms = append(ms, floortest.Records(t, "variants", variants...)...)
	}
	return ms
}

// damagedArchive is the fixed archive with the made-up report damaged.
func damagedArchive(t *testing.T) []floortest.Member {
	t.Helper()
	ms := archiveOf(t, true)
	for i := range ms {
		ms[i].Damaged = ms[i].Name == "MAL-2026-0001.json"
	}
	return ms
}

// fixture copies the compromised fixture; floorJSON, when not "", is written as its floor.json.
func fixture(t *testing.T, floorJSON string) string {
	t.Helper()
	dir := floortest.Fixture(t, "compromised")
	if floorJSON != "" {
		if err := os.WriteFile(filepath.Join(dir, "floor.json"), []byte(floorJSON), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// setting is a floor.json that sets compromised.allow_unverified with section 7's reason.
const setting = `{"compromised": {"allow_unverified": true, "reason": "` + exampleReason + `"}}`

// fresh is a cache folder holding members, last refreshed at testNow.
func fresh(t *testing.T, members []floortest.Member) string {
	return floortest.CacheFolder(t, members, testNow)
}

var summaryLine = regexp.MustCompile(`^(\S+(?: run)?)\s+\d+\.\d s(?:   (.*))?$`)

// outcome gives the outcome and the note of check's summary line in out, the first one found.
func outcome(t *testing.T, out, check string) (string, string) {
	t.Helper()
	for _, line := range strings.Split(out, "\n") {
		if rest, ok := strings.CutPrefix(line, fmt.Sprintf("%-18s", check)); ok {
			if m := summaryLine.FindStringSubmatch(rest); m != nil {
				return m[1], m[2]
			}
		}
	}
	t.Fatalf("no summary line for %s in:\n%s", check, out)
	return "", ""
}

// beforeLast gives the line before out's last line.
func beforeLast(out string) string {
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	return lines[len(lines)-2]
}

// full gives the environment of a full run: floortest.Env with the module proxy's variables and
// extra.
func full(t *testing.T, extra ...string) []string {
	return floortest.Env(t, append(floortest.ModuleProxy(t), extra...)...)
}

func TestTheCompromisedFixtureFailsCompromisedAlone(t *testing.T) {
	dir := fixture(t, "")
	code, out := runFloorIn(t, fresh(t, archiveOf(t, true)), dir, ledger.Embedded(), full(t), "check")
	data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	finding := fmt.Sprintf("\n    go.mod:%d  require example.com/harmless v1.0.0\n", repo.RequireLine(data, "example.com/harmless"))
	for _, want := range []string{finding,
		"\n      MAL-2026-0001 reports example.com/harmless v1.0.0 as malicious and covers: introduced 0, fixed 1.1.0\n",
		"\n      Move to a version that the report does not cover, or remove the dependency.\n",
		"\n  If this code already ran on a machine, the secrets that machine could reach may be exposed.\n  Tell whoever handles security for this repository.\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q", want)
		}
	}
	if o, note := outcome(t, out, "test"); code != 1 || o != "not run" || note != "a compromised dependency" ||
		!ranAndPassed(out, "tidy") || !ranAndPassed(out, "build") || beforeLast(out) != "Result: FAIL (compromised)" ||
		lastLine(out) != "Rerun one check: go tool floor check compromised" {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestACompromisedDependencyStopsTheTests is rule 12 of section 5, by the marker the fixture's test
// writes.
func TestACompromisedDependencyStopsTheTests(t *testing.T) {
	marker := func(dir string) bool {
		_, err := os.Stat(filepath.Join(dir, "harmlessuse", "test-ran"))
		return err == nil
	}
	dir := fixture(t, "")
	if code, out := runFloorIn(t, fresh(t, archiveOf(t, true)), dir, ledger.Embedded(), full(t), "check"); code != 1 || marker(dir) {
		t.Fatalf("with the row: code %d, marker %v, output:\n%s", code, marker(dir), out)
	}
	dir = fixture(t, "")
	if code, out := runFloorIn(t, fresh(t, archiveOf(t, true)), dir, ledger.Embedded().Without("compromised"), full(t), "check"); code != 0 || !marker(dir) {
		t.Fatalf("with the row switched off: code %d, marker %v, output:\n%s", code, marker(dir), out)
	}
}

func TestCopiesOfTheArchive(t *testing.T) {
	tests := []struct {
		name          string
		members       []floortest.Member
		version       string // the version the fixture's go.mod requires; "" for v1.0.0
		code          int
		outcome, note string
		lines         []string // text the output holds
	}{
		{"a damaged record", damagedArchive(t), "", 2, "error", "the OSV archive in the cache folder fails the reading",
			[]string{"\n    Error: MAL-2026-0001.json: zip: checksum error\n", "\n  The refresh that this run made to replace it failed:\n", "\n    Proxy: none\n"}},
		{"an unknown range type for the dependency", archiveOf(t, false, "MAL-2026-0003.json"), "", 2, "error",
			"a record in the public OSV archive holds a value this gofloor version does not know",
			[]string{"\n  The record MAL-2026-0003.json in the public OSV archive holds a value this gofloor version does not know for example.com/harmless: a range of type \"GIT\".\n"}},
		{"an unknown range type for another module", archiveOf(t, false, "MAL-2026-0004.json"), "", 0, "ok", "", nil},
		{"ranges not a list for another module", archiveOf(t, false, "MAL-2026-0005.json"), "", 0, "ok", "", nil},
		{"not valid JSON", archiveOf(t, false, "MAL-2026-0000.json"), "", 2, "error", "a record in the public OSV archive cannot be read",
			[]string{"\n  The record MAL-2026-0000.json in the public OSV archive is not valid JSON.\n"}},
		{"affected not a list", archiveOf(t, false, "MAL-2026-0006.json"), "", 2, "error", "a record in the public OSV archive cannot be read",
			[]string{"\n  The record MAL-2026-0006.json in the public OSV archive has an affected value that is not a list.\n"}},
		{"a GO- record with a MAL- alias", archiveOf(t, false, "GO-2026-0007.json"), "", 1, "FAIL", "1 dependency reported as malicious",
			[]string{"\n      MAL-2026-0007 reports example.com/harmless v1.0.0 as malicious and covers every version.\n"}},
		{"MAL- under related only", archiveOf(t, false, "GO-2026-0008.json"), "", 0, "ok", "", nil},
		{"withdrawn", archiveOf(t, false, "MAL-2026-0009.json"), "", 0, "ok", "", nil},
		{"the later version", archiveOf(t, true), "v1.1.0", 0, "ok", "", nil},
	}
	for _, tt := range tests {
		dir := fixture(t, "")
		if tt.version != "" {
			data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(strings.Replace(string(data), "v1.0.0", tt.version, 1)), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		code, out := runFloorIn(t, fresh(t, tt.members), dir, ledger.Embedded(), floortest.Env(t), "check", "compromised")
		o, note := outcome(t, out, "compromised")
		if code != tt.code || o != tt.outcome || note != tt.note {
			t.Errorf("%s: code %d, %s, %q; output:\n%s", tt.name, code, o, note, out)
		}
		for _, line := range tt.lines {
			if !strings.Contains(out, line) {
				t.Errorf("%s: output lacks %q", tt.name, line)
			}
		}
		if (tt.code == 2) != (beforeLast(out) == heldUp) {
			t.Errorf("%s: the pointer line is wrong; output:\n%s", tt.name, out)
		}
	}
}

func TestAFailureWinsOverARecordThatCannotBeRead(t *testing.T) {
	for variant, record := range map[string]string{
		"MAL-2026-0000.json": "\n  The record MAL-2026-0000.json in the public OSV archive is not valid JSON.\n",
		"MAL-2026-0006.json": "\n  The record MAL-2026-0006.json in the public OSV archive has an affected value that is not a list.\n",
	} {
		code, out := runFloorIn(t, fresh(t, archiveOf(t, true, variant)), fixture(t, ""), ledger.Embedded(), full(t), "check")
		c, _ := outcome(t, out, "compromised")
		tst, note := outcome(t, out, "test")
		if code != 1 || c != "FAIL" || tst != "not run" || note != "a compromised dependency" || !strings.Contains(out, record) || strings.Contains(out, heldUp) {
			t.Errorf("%s: code %d, output:\n%s", variant, code, out)
		}
	}
}

// TestTheSettingMakesTheCheckUnverified fixes the exit code and the last line in CI, which a race
// gap would change, so it skips where the race detector cannot run, as plan 1's proofs do.
func TestTheSettingMakesTheCheckUnverified(t *testing.T) {
	raceRuns(t)
	entry := "\n\nNot verified, allowed by floor.json\n  compromised: the record MAL-2026-0000.json in the public OSV archive is not valid JSON\n" +
		"    Reason: " + exampleReason + "\n    Left unchecked: whether that record names a dependency of this module.\n"
	for _, env := range [][]string{full(t), full(t, "CI=true")} {
		code, out := runFloorIn(t, fresh(t, archiveOf(t, false, "MAL-2026-0000.json")), fixture(t, setting), ledger.Embedded(), env, "check")
		if o, _ := outcome(t, out, "compromised"); code != 0 || o != "unverified" || !strings.Contains(out, entry) || !ranAndPassed(out, "test") ||
			lastLine(out) != "Result: PASS; unverified: compromised" {
			t.Errorf("env %q: code %d, output:\n%s", env[len(env)-1], code, out)
		}
	}
}

func TestTheSettingWithAnUnknownRangeType(t *testing.T) {
	code, out := runFloorIn(t, fresh(t, archiveOf(t, false, "MAL-2026-0003.json")), fixture(t, setting), ledger.Embedded(), floortest.Env(t), "check", "compromised")
	if o, _ := outcome(t, out, "compromised"); code != 0 || o != "unverified" {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

func TestTheSettingDoesNotTouchAFailure(t *testing.T) {
	code, out := runFloorIn(t, fresh(t, archiveOf(t, true, "MAL-2026-0000.json")), fixture(t, setting), ledger.Embedded(), full(t), "check")
	c, _ := outcome(t, out, "compromised")
	tst, _ := outcome(t, out, "test")
	if code != 1 || c != "FAIL" || tst != "not run" || strings.Contains(out, "Not verified, allowed by floor.json") || strings.Contains(out, "was not needed") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

func TestTheSettingWasNotNeeded(t *testing.T) {
	code, out := runFloorIn(t, fresh(t, archiveOf(t, false, "MAL-2026-0009.json")), fixture(t, setting), ledger.Embedded(), floortest.Env(t), "check", "compromised")
	want := "\n\ncompromised.allow_unverified in floor.json was not needed on this run. This repository's owners can remove the whole compromised object; a reason left without a looser value is refused.\n\nResult: PASS\n"
	if code != 0 || !strings.HasSuffix(out, want) {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestTheSettingCoversTheArchivesGap fixes the exit code in CI; it skips as
// TestTheSettingMakesTheCheckUnverified does.
func TestTheSettingCoversTheArchivesGap(t *testing.T) {
	raceRuns(t)
	for _, ci := range []bool{true, false} {
		env := full(t)
		if ci {
			env = full(t, "CI=true")
		}
		code, out := runFloorIn(t, floortest.CacheFolder(t, nil, time.Time{}), fixture(t, setting), ledger.Embedded(), env, "check")
		if o, _ := outcome(t, out, "compromised"); code != 0 || o != "unverified" ||
			!strings.Contains(out, "\n\nNot verified, allowed by floor.json\n  compromised: gofloor has no copy of the public OSV archive, and its refresh failed: ") ||
			strings.Contains(out, "\n  compromised: gofloor has no copy of the public OSV archive, and its refresh failed, so no dependency was checked") ||
			!strings.HasSuffix(lastLine(out), "unverified: compromised") {
			t.Errorf("CI %v: code %d, output:\n%s", ci, code, out)
		}
	}
}

func TestADamagedArchiveIsAnErrorWithTheSetting(t *testing.T) {
	code, out := runFloorIn(t, fresh(t, damagedArchive(t)), fixture(t, setting), ledger.Embedded(), floortest.Env(t), "check", "compromised")
	if o, _ := outcome(t, out, "compromised"); code != 2 || o != "error" || beforeLast(out) != heldUp || strings.Contains(out, "Not verified, allowed by floor.json") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

func TestAGoLineBelow117WithTheSetting(t *testing.T) {
	dir := floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/old\n\ngo 1.16\n", "floor.json": setting})
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check")
	if o, note := outcome(t, out, "compromised"); code != 2 || o != "error" || note != "Go release not supported" || lastLine(out) != "Result: ERROR (tidy, compromised, build, test)" {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

func TestInvalidValuesOfTheSetting(t *testing.T) {
	tests := []struct{ floorJSON, cause string }{
		{`{"compromised": {"allow_unverified": true, "reason": ""}}`,
			"floor.json: compromised.reason is required, because allow_unverified true is looser than the standard profile's false"},
		{`{"compromised": {"allow_unverified": false, "reason": "x"}}`,
			"floor.json: compromised.reason is set, but no value in compromised is looser than the standard profile"},
	}
	for _, tt := range tests {
		for _, cache := range []string{fresh(t, archiveOf(t, true)), floortest.CacheFolder(t, nil, time.Time{})} {
			code, out := runFloorIn(t, cache, fixture(t, tt.floorJSON), ledger.Embedded(), floortest.Env(t), "check")
			want := "floor v0.0.0-test · " + floortest.Toolchain(t) + " · target linux/amd64\n\nResult: ERROR (" + tt.cause + ")\n"
			if code != 2 || out != want {
				t.Errorf("%s: code %d, output\n%s\nwant\n%s", tt.floorJSON, code, out, want)
			}
		}
	}
}

// specPart gives the part of the expected output internal/report/testdata/<file> headed heading,
// heading included, with the spec's archive address, read from its "Archive:" line, replaced by
// address.
func specPart(t *testing.T, file, heading, address string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(floortest.ModuleRoot(t), "internal", "report", "testdata", file))
	if err != nil {
		t.Fatal(err)
	}
	_, rest, ok := strings.Cut(string(b), "\n"+heading+"\n")
	if !ok {
		t.Fatalf("%s has no part headed %q", file, heading)
	}
	part, _, _ := strings.Cut(rest, "\n\n")
	part = "\n" + heading + "\n" + part + "\n\n"
	for _, line := range strings.Split(part, "\n") {
		if spec, ok := strings.CutPrefix(line, "    Archive: "); ok {
			return strings.ReplaceAll(part, spec, address)
		}
	}
	return part
}

// TestTheWayOutOfTheSpec holds the text under the check, the summary note, the pointer line and the
// entry to section 7's third example and its run with the setting on, word for word, but for the
// run's local address (C9; D4). It fixes the last line in CI, so it skips as
// TestTheSettingMakesTheCheckUnverified does.
func TestTheWayOutOfTheSpec(t *testing.T) {
	raceRuns(t)
	members := archiveOf(t, false, "MAL-2026-0000.json")
	address := floortest.RefusingAddress(t)
	runIn := func(dir string) (int, string) {
		var out strings.Builder
		code := run(t.Context(), invocation{args: []string{"check"}, dir: dir, env: full(t, "CI=true"),
			stdout: &out, ledger: ledger.Embedded(), version: "v0.0.0-test", cacheDir: fresh(t, members), archive: address,
			now: func() time.Time { return testNow }})
		return code, out.String()
	}
	code, out := runIn(fixture(t, ""))
	o, note := outcome(t, out, "compromised")
	if code != 2 || o != "error" || note != "a record in the public OSV archive cannot be read" || !ranAndPassed(out, "test") ||
		!strings.Contains(out, specPart(t, "example3.txt", "compromised", address)) || beforeLast(out) != heldUp || lastLine(out) != "Result: ERROR (compromised)" {
		t.Fatalf("without the setting: code %d, output:\n%s\nwant the part\n%s", code, out, specPart(t, "example3.txt", "compromised", address))
	}
	code, out = runIn(fixture(t, setting))
	o, note = outcome(t, out, "compromised")
	if code != 0 || o != "unverified" || note != "a record in the public OSV archive cannot be read" ||
		!strings.Contains(out, specPart(t, "unverified.txt", "compromised", address)) ||
		!strings.Contains(out, specPart(t, "unverified.txt", "Not verified, allowed by floor.json", address)) || lastLine(out) != "Result: PASS; unverified: compromised" {
		t.Fatalf("with the setting: code %d, output:\n%s", code, out)
	}
}

func TestTheArchivesGapIsNamed(t *testing.T) {
	entry := "\n\nNot verified on this host\n  compromised: gofloor has no copy of the public OSV archive, and its refresh failed, so no dependency was checked\n"
	code, out := runFloorIn(t, floortest.CacheFolder(t, nil, time.Time{}), fixture(t, ""), ledger.Embedded(), floortest.Env(t), "check", "compromised")
	if o, _ := outcome(t, out, "compromised"); code != 0 || o != "gap" || !strings.Contains(out, entry) || lastLine(out) != "Result: PASS with gaps (compromised)" {
		t.Fatalf("outside CI: code %d, output:\n%s", code, out)
	}
	code, out = runFloorIn(t, floortest.CacheFolder(t, nil, time.Time{}), fixture(t, ""), ledger.Embedded(), floortest.Env(t, "CI=true"), "check", "compromised")
	if code != 2 || beforeLast(out) != heldUp || lastLine(out) != "Result: ERROR (compromised)" {
		t.Fatalf("in CI: code %d, output:\n%s", code, out)
	}
}

func TestAFailedRefreshKeepsTheArchiveInUse(t *testing.T) {
	for last, when := range map[time.Time]string{testNow.Add(-25 * time.Hour): "2026-11-19 11:00 UTC", {}: "never, as far as this cache folder records"} {
		code, out := runFloorIn(t, floortest.CacheFolder(t, archiveOf(t, false), last), fixture(t, ""), ledger.Embedded(), floortest.Env(t), "check", "compromised")
		o, note := outcome(t, out, "compromised")
		if code != 0 || o != "ok" || note != "the archive's refresh failed, so the copy on disk was used" ||
			!strings.Contains(out, "\n  The OSV archive could not be refreshed, so the copy in the cache folder was used.\n") ||
			!strings.Contains(out, "\n    Last successful refresh: "+when+"\n") {
			t.Errorf("state %v: code %d, output:\n%s", last, code, out)
		}
	}
}
```

- [ ] **Step 3: Run the tests**

Run: `go test ./cmd/floor/ -run 'Compromised|Copies|AFailure|TheSetting|ADamaged|AGoLine|InvalidValues|TheWayOut|TheArchives|AFailedRefresh'`
Expected: `ok`. These tests prove what Tasks 1 to 11 built; a failure here is a defect of the task
whose code it names, fixed in this task's commit with the fix named in the commit's table.

- [ ] **Step 4: Run the whole suite**

Run: `go test ./...`, then `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./...`, `gofmt -l .` and
`go vet ./...`
Expected: `ok` for every package under both toolchains; `gofmt` and `go vet` clean. No full run
skips on this machine.

- [ ] **Step 5: Commit**

Message file: `Prove the compromised check against copies of the fixed archive, the setting and the archive's gap, as 6.4 and 9.3 list them`,
a blank line, then:

```
## Error surface

Error surface: none added. (The proofs exercise the rows of Tasks 3 to 11; a fix made here gets its
own row.)
```

```
git add cmd/floor/compromised_test.go testdata/osv/variants
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```
