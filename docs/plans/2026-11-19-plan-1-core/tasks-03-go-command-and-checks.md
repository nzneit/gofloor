# Tasks 7 to 10: the Go command, the harness and the checks `tidy`, `build`, `test`

Read `README.md` first. Spec sections: 5 (the table, rules 2 to 6, 10, 11), 5.1, 7 rules 1, 5 and
9, 8 mechanic 2, 9.3, 9.4.

### Task 7: The Go command under one toolchain

**Files:**
- Create: `internal/tools/gocmd.go`
- Test: `internal/tools/gocmd_test.go` (package `tools`), `internal/tools/choice_test.go` (package
  `tools_test`)

**Interfaces:**
- Consumes: `repo.ParseGoMod`, `repo.ChooseToolchain` (Tasks 3, 4), in `choice_test.go` only.
- Produces: `module internal/tools`
  Runs programs for gofloor: the Go command under one exact toolchain, in the
  environment a check needs, telling an exit code apart from a program that
  could not start. Plan 3 adds the pinned tools it builds and runs.
- Produces: `type Output struct { Stdout, Stderr string; Code int; Err error }`
  What one run of a program gave. Code is its exit code, or -1 when it could
  not start or a signal stopped it, and Err then says why. A non-zero Code
  alone is not an error.
- Produces: `type ExecFunc func(ctx context.Context, dir string, env []string, argv []string) Output`
  Starts argv[0] with the rest of argv in folder dir with exactly env, waits for
  it, and gives what it printed. Tests pass a fake.
- Produces: `func RealExec(ctx context.Context, dir string, env []string, argv []string) Output`
  The ExecFunc that starts a real process; argv[0] is looked up on this
  process's PATH, where `go tool` and `go test` put their own Go first.
- Produces: `type Go struct { Dir, Toolchain string; Env []string; Exec ExecFunc }`
  The Go command for one module: run in Dir under exactly Toolchain, on top of
  the machine's environment Env, with the variables every mode sets in place
  of Env's: GOTOOLCHAIN=Toolchain, GOWORK=off, GOFLAGS=-buildvcs=false,
  GOEXPERIMENT="," and GOFIPS140=off (M1). A nil Exec means RealExec.
- Produces: `func (g Go) Plain(ctx context.Context, args ...string) Output`
  Runs go with args, adding only the variables every mode sets: for tidy,
  version and the fetch.
- Produces: `func (g Go) Analyse(ctx context.Context, args ...string) Output`
  Runs go with args for the target, with GOOS=linux, GOARCH=amd64, GOAMD64=v1
  and CGO_ENABLED=0 in place of whatever Env holds (5, rule 5).
- Produces: `func (g Go) OnHost(ctx context.Context, cgo bool, args ...string) Output`
  Runs go with args for this host: GOOS and GOARCH are the host's, and
  CGO_ENABLED is 1 when cgo is true, else 0 (5, rule 6).
- Produces: `func (g Go) Probe(ctx context.Context) error`
  Nil only when go version printed exactly "go version <Toolchain> <os>/<arch>"
  for this host (8, mechanic 2). Otherwise the error's first line says the
  toolchain could not be had, and its other lines are what go version printed,
  standard error first.
- Produces: `func (g Go) CCWorks(ctx context.Context) bool`
  True when the host has a working C compiler: the words of go env CC, split as
  the Go command splits them, run with --version, exit 0 within 30 seconds
  (C10).
- Produces: `func (g Go) Fetch(ctx context.Context) error`
  Fetches the module's dependencies into the module cache and writes nothing in
  the module's folder: go mod download reads a copy of go.mod and go.sum in a
  temporary folder, which is removed. Nil when the Go command exits 0. Otherwise
  the error's first line reads "the dependencies of this module could not be
  fetched", and its other lines are what the Go command printed, standard error
  first (M2).

- [ ] **Step 1: Write the failing tests**

`internal/tools/gocmd_test.go`:

```go
type call struct {
	dir  string
	env  []string
	argv []string
}

// fake records each call in calls and answers with reply(argv), or with a zero Output when reply is
// nil; write its body.
func fake(calls *[]call, reply func(argv []string) Output) ExecFunc

// lookup gives the value of key in env and how many entries name it; write its body.
func lookup(env []string, key string) (string, int)

func TestEnvironmentOfEachMode(t *testing.T) {
	base := []string{"PATH=/bin", "GOOS=windows", "GOARCH=arm64", "GOAMD64=v3", "CGO_ENABLED=1",
		"GOTOOLCHAIN=auto", "GOWORK=/w/go.work", "GOPROXY=https://proxy.example",
		"GOFLAGS=-tags=x -mod=mod", "GOEXPERIMENT=jsonv2", "GOFIPS140=latest"}
	var calls []call
	g := Go{Dir: "/m", Toolchain: "go1.27.3", Env: base, Exec: fake(&calls, nil)}
	ctx := context.Background()
	g.Analyse(ctx, "vet", "./...")
	g.OnHost(ctx, true, "test", "./...")
	g.OnHost(ctx, false, "test", "./...")
	g.Plain(ctx, "mod", "tidy", "-diff")
	common := map[string]string{"GOTOOLCHAIN": "go1.27.3", "GOWORK": "off", "GOFLAGS": "-buildvcs=false",
		"GOEXPERIMENT": ",", "GOFIPS140": "off", "GOPROXY": "https://proxy.example", "PATH": "/bin"}
	want := []map[string]string{
		{"GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0"},
		{"GOOS": runtime.GOOS, "GOARCH": runtime.GOARCH, "GOAMD64": "v3", "CGO_ENABLED": "1"},
		{"GOOS": runtime.GOOS, "GOARCH": runtime.GOARCH, "GOAMD64": "v3", "CGO_ENABLED": "0"},
		{"GOOS": "windows", "GOARCH": "arm64", "GOAMD64": "v3", "CGO_ENABLED": "1"},
	}
	for i, c := range calls {
		if c.dir != "/m" || c.argv[0] != "go" {
			t.Errorf("call %d: dir %q, argv %q", i, c.dir, c.argv)
		}
		for k, v := range common {
			want[i][k] = v
		}
		for k, v := range want[i] {
			if got, n := lookup(c.env, k); got != v || n != 1 {
				t.Errorf("call %d (%q): %s = %q in %d entries, want %q in 1", i, c.argv, k, got, n, v)
			}
		}
	}
}

func TestProbe(t *testing.T) {
	host := runtime.GOOS + "/" + runtime.GOARCH
	tests := []struct {
		out     Output
		ok      bool
		mention string
	}{
		{Output{Stdout: "go version go1.27.3 " + host + "\n"}, true, ""},
		{Output{Stdout: "go version go1.27.3 X:nocoverageredesign " + host + "\n"}, false, "X:nocoverageredesign"},
		{Output{Stderr: "go: download go1.27.3 for " + host + ": toolchain not available\n", Code: 1}, false, "toolchain not available"},
		{Output{}, false, ""},
		{Output{Code: -1, Err: errors.New(`exec: "go": executable file not found in $PATH`)}, false, "executable file not found"},
	}
	for _, tt := range tests {
		var calls []call
		g := Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, func([]string) Output { return tt.out })}
		err := g.Probe(context.Background())
		if (err == nil) != tt.ok {
			t.Errorf("Probe with %+v: %v", tt.out, err)
		}
		if err != nil && (!strings.HasPrefix(err.Error(), "the toolchain go1.27.3 could not be had") || !strings.Contains(err.Error(), tt.mention)) {
			t.Errorf("Probe error = %q", err)
		}
		if !slices.Equal(calls[0].argv, []string{"go", "version"}) {
			t.Errorf("Probe ran %q", calls[0].argv)
		}
	}
}

func TestProbeWithTheHostToolchain(t *testing.T) {
	tc := runtime.Version()
	if !regexp.MustCompile(`^go1\.\d+\.\d+$`).MatchString(tc) {
		t.Skipf("the Go running the tests, %s, is not a release toolchain", tc)
	}
	g := Go{Dir: t.TempDir(), Toolchain: tc, Env: append(os.Environ(), "GOENV=off", "GOPROXY=off")}
	if err := g.Probe(context.Background()); err != nil {
		t.Fatal(err)
	}
}

// TestTheFixedEnvironmentMasksTheGoEnvFile shows that the values every mode sets take the place of
// a go env file's, which an empty value would not (M1).
func TestTheFixedEnvironmentMasksTheGoEnvFile(t *testing.T) {
	tc := runtime.Version()
	if !regexp.MustCompile(`^go1\.\d+\.\d+$`).MatchString(tc) {
		t.Skipf("the Go running the tests, %s, is not a release toolchain", tc)
	}
	file := filepath.Join(t.TempDir(), "goenv")
	if err := os.WriteFile(file, []byte("GOFLAGS=-tags=x\nGOEXPERIMENT=nosuchexperiment\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	g := Go{Dir: t.TempDir(), Toolchain: tc, Env: append(os.Environ(), "GOENV="+file, "GOPROXY=off")}
	out := g.Plain(context.Background(), "env", "GOFLAGS", "GOEXPERIMENT", "GOFIPS140")
	if out.Code != 0 || out.Stdout != "-buildvcs=false\n,\noff\n" {
		t.Fatalf("go env = %+v", out)
	}
}

func TestCCWorks(t *testing.T) {
	tests := []struct {
		cc       Output // the answer of go env CC
		version  Output // the answer of <cc> --version
		wantArgv []string
		want     bool
	}{
		{Output{Stdout: "gcc\n"}, Output{}, []string{"gcc", "--version"}, true},
		{Output{Stdout: "ccache gcc\n"}, Output{}, []string{"ccache", "gcc", "--version"}, true},
		{Output{Stdout: "'/opt/my cc/gcc' -m64\n"}, Output{}, []string{"/opt/my cc/gcc", "-m64", "--version"}, true},
		{Output{Stdout: "gcc\n"}, Output{Code: 1}, []string{"gcc", "--version"}, false},
		{Output{Stdout: "floor-no-such-cc\n"}, Output{Code: -1, Err: errors.New("not found")}, []string{"floor-no-such-cc", "--version"}, false},
		{Output{Code: 1}, Output{}, nil, false},
	}
	for _, tt := range tests {
		var calls []call
		g := Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, func(argv []string) Output {
			if argv[0] == "go" {
				return tt.cc
			}
			return tt.version
		})}
		if got := g.CCWorks(context.Background()); got != tt.want {
			t.Errorf("CCWorks with %+v, %+v = %v", tt.cc, tt.version, got)
		}
		if !slices.Equal(calls[0].argv, []string{"go", "env", "CC"}) || (tt.wantArgv != nil && !slices.Equal(calls[1].argv, tt.wantArgv)) {
			t.Errorf("CCWorks ran %v", calls)
		}
	}
}

// writeFiles writes files (slash path -> content) under a new temporary folder and returns it;
// write its body.
func writeFiles(t *testing.T, files map[string]string) string

func TestFetchReadsACopyOfTheModuleFiles(t *testing.T) {
	gomod, gosum := "module example.com/m\n\ngo 1.26.0\n", "example.com/x v1.0.0/go.mod h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=\n"
	dir := writeFiles(t, map[string]string{"go.mod": gomod, "go.sum": gosum})
	var calls []call
	var modfile, heldMod, heldSum string
	g := Go{Dir: dir, Toolchain: "go1.27.3", Exec: fake(&calls, func(argv []string) Output {
		modfile, _ = strings.CutPrefix(argv[len(argv)-1], "-modfile=")
		b, _ := os.ReadFile(modfile)
		s, _ := os.ReadFile(strings.TrimSuffix(modfile, ".mod") + ".sum")
		heldMod, heldSum = string(b), string(s)
		return Output{}
	})}
	if err := g.Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 1 || calls[0].dir != dir || !slices.Equal(calls[0].argv, []string{"go", "mod", "download", "-modfile=" + modfile}) {
		t.Fatalf("Fetch ran %v", calls)
	}
	if strings.HasPrefix(modfile, dir+string(filepath.Separator)) || heldMod != gomod || heldSum != gosum {
		t.Errorf("-modfile=%s held %q and %q", modfile, heldMod, heldSum)
	}
	if _, err := os.Stat(filepath.Dir(modfile)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the copy's folder is still there: %v", err)
	}
}

func TestFetchFails(t *testing.T) {
	dir := writeFiles(t, map[string]string{"go.mod": "module example.com/m\n\ngo 1.26.0\n"})
	var calls []call
	g := Go{Dir: dir, Toolchain: "go1.27.3", Exec: fake(&calls, func([]string) Output {
		return Output{Code: 1, Stderr: "go: example.com/notthere@v1.0.0: module lookup disabled by GOPROXY=off\n"}
	})}
	want := "the dependencies of this module could not be fetched\n  go: example.com/notthere@v1.0.0: module lookup disabled by GOPROXY=off"
	if err := g.Fetch(context.Background()); err == nil || err.Error() != want {
		t.Fatalf("Fetch error = %v, want %q", err, want)
	}
}

// TestFetchWithTheGoCommand runs go mod download offline under the running Go: a cached toolchain
// other than the running Go cannot be used with a module cache of its own. Its first case cannot
// tell a wrong implementation apart: plain go mod download writes no go.sum either for a module
// whose only requirement is replaced by a folder. TestFetchReadsACopyOfTheModuleFiles is the proof
// that Fetch reads a copy.
func TestFetchWithTheGoCommand(t *testing.T) {
	tc := runtime.Version()
	if !regexp.MustCompile(`^go1\.\d+\.\d+$`).MatchString(tc) {
		t.Skipf("the Go running the tests, %s, is not a release toolchain", tc)
	}
	env := append(os.Environ(), "GOENV=off", "GOPROXY=off", "GOMODCACHE="+t.TempDir())
	dir := writeFiles(t, map[string]string{
		"go.mod":     "module example.com/fetchok\n\ngo 1.26.0\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ./dep\n",
		"dep/go.mod": "module example.com/dep\n\ngo 1.26.0\n",
	})
	names := func() []string {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		var n []string
		for _, e := range entries {
			n = append(n, e.Name())
		}
		return n
	}
	before := names()
	if err := (Go{Dir: dir, Toolchain: tc, Env: env}).Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if after := names(); !slices.Equal(before, after) {
		t.Errorf("Fetch changed the module's folder: %q, then %q", before, after)
	}
	dir = writeFiles(t, map[string]string{
		"go.mod": "module example.com/fetchbad\n\ngo 1.26.0\n\nrequire example.com/notthere v1.0.0\n",
		"go.sum": "example.com/notthere v1.0.0 h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=\n" +
			"example.com/notthere v1.0.0/go.mod h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=\n",
	})
	err := Go{Dir: dir, Toolchain: tc, Env: env}.Fetch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "example.com/notthere@v1.0.0") {
		t.Fatalf("Fetch of a module that cannot be had: %v", err)
	}
}
```

`internal/tools/choice_test.go` (the Go-command half of the test that section 8, mechanic 2 asks
for; plan 3 adds golangci-lint's half):

```go
// TestChoiceMatchesTheGoCommand checks that the toolchain gofloor sets for a module equals the
// one the Go command chooses from the same go.mod. Under GOTOOLCHAIN=go1.21.0+auto the Go command
// switches to exactly what go.mod asks for, since every case asks for more than go1.21.0. Offline
// it can only compare cases in which both sides choose the running Go; the full test of section
// 8, mechanic 2 is plan 3's.
func TestChoiceMatchesTheGoCommand(t *testing.T) {
	tc := runtime.Version()
	m := regexp.MustCompile(`^go1\.(\d+)\.(\d+)$`).FindStringSubmatch(tc)
	if m == nil {
		t.Skipf("the Go running the tests, %s, is not a release toolchain", tc)
	}
	bodies := []string{"module m\n\ngo " + strings.TrimPrefix(tc, "go") + "\n"}
	if tc != "go1.26.0" {
		bodies = append(bodies, "module m\n\ngo 1.26.0\n\ntoolchain "+tc+"\n")
	}
	if m[2] == "0" {
		bodies = append(bodies, "module m\n\ngo 1."+m[1]+"\n")
	}
	for _, body := range bodies {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		gm, err := repo.ParseGoMod([]byte(body))
		if err != nil {
			t.Fatal(err)
		}
		c := repo.ChooseToolchain(gm, []string{"1.26", "1.27"})
		out := tools.Go{Dir: dir, Toolchain: "go1.21.0+auto", Env: append(os.Environ(), "GOENV=off", "GOPROXY=off")}.Plain(context.Background(), "version")
		if got, want := strings.TrimSpace(out.Stdout), "go version "+c.Toolchain+" "+runtime.GOOS+"/"+runtime.GOARCH; got != want {
			t.Errorf("for %q the Go command ran %q (%s), gofloor chose %q", body, got, out.Stderr, c.Toolchain)
		}
	}
}
```

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/tools/`
Expected: FAIL, `undefined: Go`.

- [ ] **Step 3: Implement `internal/tools/gocmd.go`**, with the interface comments from the
  Interfaces block

Build each environment by removing from `Env` every entry whose name is one this mode sets (names
compared with `strings.EqualFold` when `runtime.GOOS` is `windows`), then appending the variables
every mode sets and the mode's own. Every Go command gofloor runs, the probe and `go env CC`
included, gets `GOTOOLCHAIN=<Toolchain>`, `GOWORK=off`, `GOFLAGS=-buildvcs=false`,
`GOEXPERIMENT=,` and `GOFIPS140=off`; `Analyse` adds `GOOS=linux`, `GOARCH=amd64`, `GOAMD64=v1`,
`CGO_ENABLED=0`; `OnHost` adds the host's `GOOS` and `GOARCH` and `CGO_ENABLED` 0 or 1; everything
else in `Env` passes through. Why these values (M1): a value that is not empty takes the place of
both the environment's value and the go env file's, which an empty value does not; commands that
do not define `-buildvcs` ignore it, and `go build` then never runs git; `GOEXPERIMENT=,` keeps the
toolchain's default experiments; `GOFIPS140=off` is the default.

`RealExec` uses `exec.CommandContext` with `Dir` and `Env` set and separate buffers for the two
streams; a start failure or a signal gives `Code` -1. `Probe` runs `go version` in `Plain`. Its
error reads `the toolchain <Toolchain> could not be had`, then one line per line of what
`go version` printed (standard error, then standard output, the order of `couldNotRun` in Task 8)
with two spaces before it, or the start error on the second line. `CCWorks` runs `go env CC` with
`OnHost(ctx, true, …)`, splits its output as the Go command does (double or single quotes group
words, as `cmd/internal/quoted.Split` reads them), and runs those words plus `--version` through
`Exec` in `Dir`, with the same environment as `go env CC`, under
`context.WithTimeout(ctx, 30*time.Second)`.

`Fetch` copies `go.mod`, and `go.sum` when present, into `os.MkdirTemp("", "gofloor-fetch-")`,
runs `Plain(ctx, "mod", "download", "-modfile="+<the copy of go.mod>)`, and removes the folder
whatever the outcome. A `replace` line with a relative folder still resolves from the module's
folder, and `go mod download` writes only beside the copy. Its error has the shape of `Probe`'s:
the first line, then each line the Go command printed, standard error first, with two spaces
before it, or the error that kept it from running.

- [ ] **Step 4: Run the tests to see them pass**

Run: `go test ./internal/tools/`
Expected: `ok`.

- [ ] **Step 5: Commit**

```
git add internal/tools
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Run the Go command under a module's exact toolchain in a fixed environment, for the target or the host, probe the toolchain and fetch the dependencies"
```

### Task 8: The test harness, the shape of a check, and `tidy`

**Files:**
- Create: `internal/floortest/floortest.go`
- Create: `internal/checks/check.go`
- Create: `internal/checks/tidy.go`
- Create: `testdata/fixtures/clean/go.mod`, `main.go`, `main_test.go`, `integration_test.go`
- Create: `testdata/fixtures/tidy/go.mod`, `tidy.go`, `testdata/dep/go.mod`, `testdata/dep/dep.go`
- Test: `internal/floortest/floortest_test.go`, `internal/checks/check_test.go`,
  `internal/checks/tidy_test.go` (package `checks_test`), `internal/repo/experiments_test.go`
  (package `repo_test`)

**Interfaces:**
- Consumes: `repo.Load`, `repo.ChooseToolchain`, `repo.DiscoverTags`, `repo.Host`, `repo.Module`,
  `repo.Platform`, `repo.TagPlan`, and in tests `repo.BaselineExperiments` (Tasks 3 to 5);
  `tools.Go`, `tools.Go.Plain`, `tools.ExecFunc`, `tools.Output`, and in tests
  `tools.Go.Analyse` (Task 7);
  `settings.Policy` (Task 2); `ledger.Embedded` (Task 1), in tests.
- Produces: `module internal/floortest`
  Helpers for gofloor's own tests: the toolchain they check fixtures under,
  copies of the fixture modules with that toolchain written in, and an
  environment that keeps every Go command offline. Only tests import it.
- Produces: `func Toolchain(t testing.TB) string`
  The toolchain under test: FLOOR_TEST_TOOLCHAIN when it is not empty, else the
  Go running the tests. Fails the test unless it is a go1.N.P toolchain of Go
  1.26 or 1.27, which needs no download when it is the running Go.
- Produces: `func ModuleRoot(t testing.TB) string`
  The folder of gofloor's own go.mod, found upward from the working folder.
- Produces: `func Fixture(t testing.TB, name string) string`
  Copies testdata/fixtures/<name> into a new temporary folder and returns it,
  with "toolchain <Toolchain>" after the go line of every go.mod in the copy,
  unless that go line names the same toolchain (C15).
- Produces: `func WriteModule(t testing.TB, files map[string]string) string`
  Writes files (slash path to content) into a new temporary folder, as they
  are, and returns the folder.
- Produces: `func Env(t testing.TB, set ...string) []string`
  This process's environment without CI, GOFLAGS, GOTOOLCHAIN, GOOS, GOARCH,
  GOAMD64, CGO_ENABLED, CC, GOWORK, GOEXPERIMENT and GOFIPS140, and with
  GOPROXY=off and GOENV=off, so that no go env file is read; then each
  "NAME=value" in set replaces or adds that variable.
- Produces: `module internal/checks`
  The checks of the floor, one value each, run on one module at a time: what
  each verifies, what keeps it from running, and what it found. Plans 2 and 3
  add compromised, lint and vulnerabilities as more values.
- Produces: `type Outcome int`
  One check's verdict on one module. String gives the words of 7, rule 1:
  "ok", "FAIL", "gap", "not run", "error", "unverified".
- Produces: `const ( OK Outcome = iota; Fail; Gap; NotRun; Error; Unverified )`
  The outcomes, in that order; OK is the zero value. No check of plan 1 gives
  Unverified; plan 2's compromised does (6.4).
- Produces: `type Finding struct { File string; Line, Col int; Message string }`
  One place a tool points at. File is absolute; Col is 0 when the tool gave
  none; Message can hold further lines after a newline.
- Produces: `type Group struct { Rule string; Count int; Findings []Finding; Lines []string; Fix string }`
  What one rule found: Count findings or failures, printed under the rule's
  heading as Findings, then Lines as the tool wrote them. Fix, when set, takes
  the place of the ledger row's fix.
- Produces: `type Result struct { Outcome Outcome; Note string; Gap string; Groups []Group; Text []string }`
  One check's result on one module. Note follows the duration on the summary
  line. Gap, when set, is the entry under "Not verified on this host", whatever
  the outcome. Text is printed under the check after Groups: an error's cause,
  a tool's output.
- Produces: `type Shared struct { Env []string; Exec tools.ExecFunc; Host repo.Platform; Dir string; Policy settings.Policy }`
  What every check of one run shares: the machine's environment, how programs
  start, the host, the folder the command was run in, and the policy. Plans 2
  and 3 add fields that the command fills; the runner passes them on unread.
- Produces: `type Input struct { Shared; Module *repo.Module; Go tools.Go; Tags repo.TagPlan }`
  What one check gets for one module: the shared values, the module, its Go
  command under its toolchain, and its tag plan, whose Sets are empty when the
  module has no packages (M6).
- Produces: `type Check struct { Name string; NeedsPackages, NeedsDependencies bool; After []string; StopNote string; Run func(ctx context.Context, in Input) Result }`
  One check. A FAIL of a check in After, in the same module, makes it not run,
  and a named run adds those first. NeedsPackages: not run in a module with no
  packages. NeedsDependencies: error, without running, in a module whose
  dependencies could not be fetched (M2). StopNote: the note its own FAIL
  gives the checks that list it.
- Produces: `var Tidy Check`
  go.mod and go.sum hold exactly what the code needs (go mod tidy -diff, 5).
  FAIL carries the diff; runs in a module with no packages too.

- [ ] **Step 1: Write the fixtures**

`testdata/fixtures/clean/` is the shared clean module of 9.3, proof 3. One `main` package, so that
it also exercises Review Focus 1, and one test behind a tag, so that rule 4 is exercised: that test
fails if it is ever run.

```
-- go.mod --
module example.com/clean

go 1.26.0
-- main.go --
package main

import "fmt"

// greeting returns the line the program prints.
func greeting(name string) string {
	return "hello, " + name
}

func main() {
	fmt.Println(greeting("floor"))
}
-- main_test.go --
package main

import "testing"

func TestGreeting(t *testing.T) {
	if got := greeting("floor"); got != "hello, floor" {
		t.Errorf("greeting(%q) = %q, want %q", "floor", got, "hello, floor")
	}
}
-- integration_test.go --
//go:build integration

package main

import "testing"

func TestGreetingIntegration(t *testing.T) {
	t.Fatal("a test behind a discovered tag must not run (section 5, rule 4)")
}
```

`testdata/fixtures/tidy/` is the `tidy` row's fixture: a requirement that no package imports
(section 16: `go mod tidy -diff` exits 1 for it, `go build` and `go vet` exit 0). The requirement
is replaced by a folder, so no network is needed.

```
-- go.mod --
module example.com/tidy

go 1.26.0

require example.com/dep v0.0.0

replace example.com/dep => ./testdata/dep
-- tidy.go --
// Package tidy requires a module that none of its packages imports.
package tidy
-- testdata/dep/go.mod --
module example.com/dep

go 1.26.0
-- testdata/dep/dep.go --
// Package dep is never imported.
package dep
```

- [ ] **Step 2: Write the failing tests**

`internal/floortest/floortest_test.go`:

```go
func TestToolchain(t *testing.T) {
	t.Setenv("FLOOR_TEST_TOOLCHAIN", "go1.26.0")
	if got := Toolchain(t); got != "go1.26.0" {
		t.Fatalf("Toolchain = %q", got)
	}
	t.Setenv("FLOOR_TEST_TOOLCHAIN", "")
	if tc := runtime.Version(); regexp.MustCompile(`^go1\.2[67]\.\d+$`).MatchString(tc) && Toolchain(t) != tc {
		t.Fatalf("Toolchain = %q, want the running Go %q", Toolchain(t), tc)
	}
}

func TestFixtureWritesTheToolchainLine(t *testing.T) {
	read := func(dir, name string) string {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	t.Setenv("FLOOR_TEST_TOOLCHAIN", "go1.27.4")
	dir := Fixture(t, "tidy")
	if got, want := read(dir, "go.mod"), "module example.com/tidy\n\ngo 1.26.0\n\ntoolchain go1.27.4\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ./testdata/dep\n"; got != want {
		t.Errorf("go.mod =\n%s\nwant\n%s", got, want)
	}
	if got := read(dir, "testdata/dep/go.mod"); got != "module example.com/dep\n\ngo 1.26.0\n\ntoolchain go1.27.4\n" {
		t.Errorf("nested go.mod = %q", got)
	}
	if read(dir, "tidy.go") != read(filepath.Join(ModuleRoot(t), "testdata", "fixtures", "tidy"), "tidy.go") {
		t.Error("the copy of tidy.go differs")
	}
	t.Setenv("FLOOR_TEST_TOOLCHAIN", "go1.26.0")
	if got := read(Fixture(t, "clean"), "go.mod"); got != "module example.com/clean\n\ngo 1.26.0\n" {
		t.Errorf("go.mod under go1.26.0 = %q; a toolchain line equal to the go line is one tidy removes", got)
	}
}

func TestEnvIsOffline(t *testing.T) {
	removed := []string{"CI", "GOFLAGS", "GOTOOLCHAIN", "GOOS", "GOARCH", "GOAMD64", "CGO_ENABLED", "CC",
		"GOWORK", "GOEXPERIMENT", "GOFIPS140"}
	for _, name := range removed {
		t.Setenv(name, "x")
	}
	t.Setenv("GOPROXY", "https://proxy.golang.org")
	t.Setenv("GOENV", "/somewhere/go/env")
	env := Env(t)
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		if slices.Contains(removed, name) {
			t.Errorf("Env kept %q", kv)
		}
	}
	for _, want := range []string{"GOPROXY=off", "GOENV=off"} {
		name, _, _ := strings.Cut(want, "=")
		if n := slices.Index(env, want); n < 0 || slices.ContainsFunc(env[n+1:], func(kv string) bool { return strings.HasPrefix(kv, name+"=") }) {
			t.Errorf("%s is not off in %q", name, env)
		}
	}
	if !slices.Contains(Env(t, "CI=true"), "CI=true") {
		t.Error("Env(t, \"CI=true\") has no CI=true")
	}
}
```

`internal/repo/experiments_test.go` (package `repo_test`; it comes here because it needs the
harness):

```go
// TestBaselineExperimentsMatchTheGoCommand fails when a Go release changes its default
// experiments, so that gofloor's own tests catch it.
func TestBaselineExperimentsMatchTheGoCommand(t *testing.T) {
	tc := floortest.Toolchain(t)
	g := tools.Go{Dir: t.TempDir(), Toolchain: tc, Env: floortest.Env(t)}
	out := g.Analyse(context.Background(), "list", "-f", "{{context.ToolTags}}", "runtime")
	if out.Code != 0 {
		t.Fatalf("go list: %+v", out)
	}
	var got []string
	for _, tag := range strings.Fields(strings.Trim(strings.TrimSpace(out.Stdout), "[]")) {
		if name, ok := strings.CutPrefix(tag, "goexperiment."); ok {
			got = append(got, name)
		} else if tag != "amd64.v1" {
			t.Errorf("go list printed the tool tag %q, which is neither amd64.v1 nor an experiment", tag)
		}
	}
	slices.Sort(got)
	if want := repo.BaselineExperiments(tc); !slices.Equal(got, want) {
		t.Errorf("the Go command's experiments under %s are %v; BaselineExperiments gives %v", tc, got, want)
	}
}
```

`internal/checks/check_test.go`:

```go
func TestOutcomeWords(t *testing.T) {
	words := map[Outcome]string{OK: "ok", Fail: "FAIL", Gap: "gap", NotRun: "not run", Error: "error", Unverified: "unverified"}
	for o, w := range words {
		if o.String() != w {
			t.Errorf("%d.String() = %q, want %q", o, o.String(), w)
		}
	}
}
```

`internal/checks/tidy_test.go` (package `checks_test`), with a helper that Tasks 9 and 10 reuse:

```go
// input loads the module in dir and gives a check what the runner would: its toolchain, its Go
// command with env, and its tag plan.
func input(t *testing.T, dir string, env []string) checks.Input {
	t.Helper()
	r, err := repo.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	m := r.Modules[0]
	c := repo.ChooseToolchain(m.GoMod, ledger.Embedded().SupportedGoReleases)
	if c.Toolchain == "" {
		t.Fatalf("module refused: %q", c.Refusals)
	}
	return checks.Input{
		Shared: checks.Shared{Env: env, Host: repo.Host(), Dir: dir},
		Module: m,
		Go:     tools.Go{Dir: m.Dir, Toolchain: c.Toolchain, Env: env},
		Tags:   repo.DiscoverTags(m, c.Toolchain),
	}
}

func TestTidyPassesOnTheCleanModule(t *testing.T) {
	dir := floortest.Fixture(t, "clean")
	r := checks.Tidy.Run(context.Background(), input(t, dir, floortest.Env(t)))
	if r.Outcome != checks.OK || r.Note != "" || len(r.Groups) != 0 {
		t.Fatalf("Tidy = %+v", r)
	}
}

func TestTidyFailsOnARequirementNoPackageImports(t *testing.T) {
	dir := floortest.Fixture(t, "tidy")
	r := checks.Tidy.Run(context.Background(), input(t, dir, floortest.Env(t)))
	if r.Outcome != checks.Fail || r.Note != "go.mod not tidy, fixable with: go tool floor fix" {
		t.Fatalf("Tidy = %+v", r)
	}
	g := r.Groups[0]
	if g.Rule != "tidy" || g.Count != 1 || !slices.Contains(g.Lines, "diff current/go.mod tidy/go.mod") || !slices.Contains(g.Lines, "-require example.com/dep v0.0.0") {
		t.Fatalf("group = %+v", g)
	}
}

func TestTidyCouldNotRun(t *testing.T) {
	tests := []struct {
		out   tools.Output
		first string
	}{
		{tools.Output{Code: 1, Stderr: "go: updates to go.mod needed\n"}, "go mod tidy -diff exited with 1:"},
		{tools.Output{Code: 2, Stderr: "flag provided but not defined: -diff\n"}, "go mod tidy -diff exited with 2:"},
		{tools.Output{Code: -1, Err: errors.New("signal: killed")}, "go mod tidy -diff could not start: signal: killed"},
	}
	for _, tt := range tests {
		in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
		in.Go.Exec = func(context.Context, string, []string, []string) tools.Output { return tt.out }
		r := checks.Tidy.Run(context.Background(), in)
		if r.Outcome != checks.Error || r.Note != "go mod tidy -diff could not run" || r.Text[0] != tt.first {
			t.Errorf("Tidy with %+v = %+v", tt.out, r)
		}
	}
	in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
	in.Go.Exec = func(context.Context, string, []string, []string) tools.Output {
		return tools.Output{Code: 1, Stderr: "go: updates to go.mod needed\n"}
	}
	if r := checks.Tidy.Run(context.Background(), in); !slices.Equal(r.Text, []string{"go mod tidy -diff exited with 1:", "  go: updates to go.mod needed"}) {
		t.Errorf("Text = %q", r.Text)
	}
}
```

- [ ] **Step 3: Run the tests to see them fail**

Run: `go test ./internal/floortest/ ./internal/checks/ ./internal/repo/`
Expected: FAIL, `undefined: Toolchain` and `undefined: Tidy`.

- [ ] **Step 4: Implement `internal/floortest/floortest.go`**, with the interface comments from the
  Interfaces block

`Fixture` copies the folder tree, then rewrites each `go.mod` by replacing its line `go <v>` with
`go <v>`, a blank line and `toolchain <Toolchain>`, unless `<Toolchain>` is `go<v>`. `Toolchain`
calls `t.Fatalf` with the variable's value and the accepted form when it is not
`go1.26.<n>` or `go1.27.<n>`. These two releases are a second copy of the ledger's list; the copy
is kept because `floortest` imports nothing of gofloor.

- [ ] **Step 5: Implement `internal/checks/check.go` and `internal/checks/tidy.go`**, with the
  interface comments from the Interfaces block

`check.go` also holds one unexported helper that all three checks use for a command that could not
run: `couldNotRun(command string, out tools.Output) Result`, giving `Outcome: Error`,
`Note: command + " could not run"`, and `Text`: first `<command> exited with <code>:` (or
`<command> could not start: <err>` when `Code` is -1), then each line of `Stderr` and then of
`Stdout`, each with two spaces before it, with empty trailing lines dropped.

`Tidy` is `Check{Name: "tidy", NeedsDependencies: true, Run: …}`:
`in.Go.Plain(ctx, "mod", "tidy", "-diff")`. Code 0 with empty standard output is OK. Code 1 with
standard output that begins `diff current/go.` is FAIL: one `Group{Rule: "tidy", Count: <number of
lines beginning "diff current/">, Lines: <the standard output's lines, trailing empty lines
dropped>}` and the note `<files> not tidy, fixable with: go tool floor fix`, where `<files>` is
`go.mod`, `go.sum` or `go.mod and go.sum`, from those lines. Anything else is
`couldNotRun("go mod tidy -diff", out)` (M7).

- [ ] **Step 6: Run the tests to see them pass**

Run: `go test ./internal/floortest/ ./internal/checks/ ./internal/repo/`
Expected: `ok` three times.

- [ ] **Step 7: Commit**

```
git add internal/floortest internal/checks internal/repo/experiments_test.go testdata/fixtures/clean testdata/fixtures/tidy
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Add the test harness, the shape of a check, the clean module and the tidy check"
```

### Task 9: `build`

**Files:**
- Create: `internal/checks/build.go`
- Create: `testdata/fixtures/build-vet/go.mod`, `main.go`, `main_test.go`
- Create: `testdata/fixtures/build-compile/go.mod`, `main.go`, `sub/sub.go`
- Test: `internal/checks/build_test.go` (package `checks_test`)

**Interfaces:**
- Consumes: `checks.Check`, `checks.Input`, `checks.Result`, `checks.Group`, `checks.Finding`,
  `couldNotRun`, the outcome constants (Task 8); `repo.TagPlan` (Task 5); `tools.Go.Analyse`, and
  in tests `tools.Output` (Task 7); `input`, `floortest.Fixture`, `floortest.WriteModule`,
  `floortest.Env`, `floortest.Toolchain` in tests (Task 8).
- Produces: `var Build Check`
  Every package and every test compiles for the target and passes go vet, once
  per tag set (5, rules 3 to 5); writes nothing in the module. Decides "no
  packages" itself, to keep the count of files not compiled. Its FAIL stops
  lint, vulnerabilities and test: StopNote "the build failed".

- [ ] **Step 1: Write the fixtures**

`testdata/fixtures/build-vet/` is the `build` row's fixture: a `copylocks` defect, which `go vet`
reports and `go test`'s vet subset (`go help test`) does not, so that proof 2 passes with the row
switched off. Line 19 column 13 and line 26 column 7 are where `copylocks` reports. The test in
`main_test.go` makes `go test` run its own vet on the fixture, so that proof 2 proves what it says
(tried on 2026-11-19 under go1.27.3 and go1.26.0: `go vet` reports both positions, and
`go test -race` passes).

```
-- go.mod --
module example.com/buildvet

go 1.26.0
-- main.go --
package main

import (
	"fmt"
	"sync"
)

type counter struct {
	mu sync.Mutex
	n  int
}

func (c *counter) add() {
	c.mu.Lock()
	c.n++
	c.mu.Unlock()
}

func show(c counter) {
	fmt.Println(c.n)
}

func main() {
	c := &counter{}
	c.add()
	show(*c)
}
-- main_test.go --
package main

import "testing"

func TestNothing(t *testing.T) {}
```

`testdata/fixtures/build-compile/` is proven by proof 1 alone (9.3). Its `sub` package lets Task 13
run the command from a subfolder.

```
-- go.mod --
module example.com/buildcompile

go 1.26.0
-- main.go --
package main

import "fmt"

func main() {
	fmt.Println(greeting)
}
-- sub/sub.go --
// Package sub compiles.
package sub
```

- [ ] **Step 2: Write the failing tests in `internal/checks/build_test.go`**

```go
func TestBuildPassesOnTheCleanModule(t *testing.T) {
	r := checks.Build.Run(context.Background(), input(t, floortest.Fixture(t, "clean"), floortest.Env(t)))
	if r.Outcome != checks.OK || r.Note != "tag sets: none; integration" {
		t.Fatalf("Build = %+v", r)
	}
}

func TestBuildWritesNothingInTheModule(t *testing.T) {
	dir := floortest.Fixture(t, "clean")
	list := func() []string {
		var files []string
		filepath.WalkDir(dir, func(p string, _ fs.DirEntry, err error) error {
			files = append(files, p)
			return err
		})
		return files
	}
	before := list()
	r := checks.Build.Run(context.Background(), input(t, dir, floortest.Env(t)))
	if r.Outcome != checks.OK {
		t.Fatalf("Build = %+v", r)
	}
	if after := list(); !slices.Equal(before, after) {
		t.Fatalf("build changed the module's files:\nbefore %q\nafter  %q", before, after)
	}
}

func TestBuildReportsAVetFinding(t *testing.T) {
	dir := floortest.Fixture(t, "build-vet")
	r := checks.Build.Run(context.Background(), input(t, dir, floortest.Env(t)))
	if r.Outcome != checks.Fail || r.Note != "2 findings; tag sets: none" || len(r.Groups) != 1 {
		t.Fatalf("Build = %+v", r)
	}
	g := r.Groups[0]
	f0, f1 := g.Findings[0], g.Findings[1]
	if g.Rule != "build" || g.Count != 2 ||
		f0.File != filepath.Join(dir, "main.go") || f0.Line != 19 || f0.Col != 13 || !strings.HasPrefix(f0.Message, "show passes lock by value") ||
		f1.Line != 26 || f1.Col != 7 || !strings.HasPrefix(f1.Message, "call of show copies lock value") {
		t.Fatalf("group = %+v", g)
	}
}

func TestBuildReportsACompileError(t *testing.T) {
	dir := floortest.Fixture(t, "build-compile")
	r := checks.Build.Run(context.Background(), input(t, dir, floortest.Env(t)))
	want := checks.Finding{File: filepath.Join(dir, "main.go"), Line: 6, Col: 14, Message: "undefined: greeting"}
	if r.Outcome != checks.Fail || r.Note != "1 finding; tag sets: none" || !reflect.DeepEqual(r.Groups[0].Findings, []checks.Finding{want}) {
		t.Fatalf("Build = %+v", r)
	}
}

func TestBuildRunsEachTagSetAndMergesFindings(t *testing.T) {
	in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
	in.Tags = repo.TagPlan{Sets: [][]string{{}, {"x", "y"}}}
	var argvs [][]string
	in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		argvs = append(argvs, argv)
		if argv[1] == "vet" {
			return tools.Output{Code: 1, Stderr: "# example.com/clean\n./main.go:3:2: the same finding\n"}
		}
		return tools.Output{}
	}
	r := checks.Build.Run(context.Background(), in)
	want := [][]string{
		{"go", "build", "-o", os.DevNull, "./..."},
		{"go", "vet", "./..."},
		{"go", "build", "-o", os.DevNull, "-tags", "x,y", "./..."},
		{"go", "vet", "-tags", "x,y", "./..."},
	}
	if !reflect.DeepEqual(argvs, want) {
		t.Fatalf("commands = %q, want %q", argvs, want)
	}
	if r.Outcome != checks.Fail || len(r.Groups[0].Findings) != 1 || r.Note != "1 finding; tag sets: none; x,y" {
		t.Fatalf("Build = %+v", r)
	}
}

func TestBuildRunsOnlyTheSetsOfThePlan(t *testing.T) {
	in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
	in.Tags = repo.TagPlan{Sets: [][]string{{"x"}}}
	var argvs [][]string
	in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		argvs = append(argvs, argv)
		return tools.Output{}
	}
	r := checks.Build.Run(context.Background(), in)
	want := [][]string{{"go", "build", "-o", os.DevNull, "-tags", "x", "./..."}, {"go", "vet", "-tags", "x", "./..."}}
	if !reflect.DeepEqual(argvs, want) || r.Outcome != checks.OK || r.Note != "tag sets: x" {
		t.Fatalf("commands %q, Build = %+v", argvs, r)
	}
}

func TestBuildWithoutPackages(t *testing.T) {
	in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
	in.Tags = repo.TagPlan{Uncompiled: 1}
	started := false
	in.Go.Exec = func(context.Context, string, []string, []string) tools.Output { started = true; return tools.Output{} }
	r := checks.Build.Run(context.Background(), in)
	if started || r.Outcome != checks.NotRun || r.Note != "no packages; 1 file not compiled for linux/amd64" {
		t.Fatalf("started %v, Build = %+v", started, r)
	}
}

// TestBuildReadsEachShapeOfFailure feeds the texts the Go command printed on 2026-11-19, the same
// under go1.27.3 and go1.26.0, for a malformed build line, an import cycle and two packages in
// one folder (M7).
func TestBuildReadsEachShapeOfFailure(t *testing.T) {
	tests := []struct {
		stderr   string
		findings []checks.Finding // File relative to the module folder
		lines    []string
	}{
		{"x.go: parsing //go:build line: unexpected end of expression\n",
			[]checks.Finding{{File: "x.go", Message: "parsing //go:build line: unexpected end of expression"}}, nil},
		{"package example.com/cycle/a\n\timports example.com/cycle/b from a.go\n\timports example.com/cycle/a from b.go: import cycle not allowed\n",
			nil, []string{"package example.com/cycle/a", "  imports example.com/cycle/b from a.go", "  imports example.com/cycle/a from b.go: import cycle not allowed"}},
		{"found packages a (a.go) and b (b.go) in /m/twopkg\n",
			nil, []string{"found packages a (a.go) and b (b.go) in /m/twopkg"}},
	}
	for _, tt := range tests {
		in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
		in.Tags = repo.TagPlan{Sets: [][]string{{}}}
		in.Go.Exec = func(context.Context, string, []string, []string) tools.Output {
			return tools.Output{Code: 1, Stderr: tt.stderr}
		}
		r := checks.Build.Run(context.Background(), in)
		for i := range tt.findings {
			tt.findings[i].File = filepath.Join(in.Module.Dir, tt.findings[i].File)
		}
		if r.Outcome != checks.Fail || r.Note != "1 finding; tag sets: none" || r.Groups[0].Count != 1 ||
			!reflect.DeepEqual(r.Groups[0].Findings, tt.findings) || !slices.Equal(r.Groups[0].Lines, tt.lines) {
			t.Errorf("Build with %q = %+v", tt.stderr, r)
		}
	}
}

func TestBuildReportsAnImportCycle(t *testing.T) {
	dir := floortest.WriteModule(t, map[string]string{
		"go.mod": "module example.com/cycle\n\ngo 1.26.0\n\ntoolchain " + floortest.Toolchain(t) + "\n",
		"a/a.go": "package a\n\nimport _ \"example.com/cycle/b\"\n",
		"b/b.go": "package b\n\nimport _ \"example.com/cycle/a\"\n",
	})
	r := checks.Build.Run(context.Background(), input(t, dir, floortest.Env(t)))
	if r.Outcome != checks.Fail || r.Groups[0].Count != 1 || !slices.Contains(r.Groups[0].Lines, "package example.com/cycle/a") {
		t.Fatalf("Build = %+v", r)
	}
}

func TestBuildReportsAMalformedBuildLine(t *testing.T) {
	dir := floortest.WriteModule(t, map[string]string{
		"go.mod": "module example.com/badbuild\n\ngo 1.26.0\n\ntoolchain " + floortest.Toolchain(t) + "\n",
		"a.go":   "package p\n",
		"x.go":   "//go:build linux &&\n\npackage p\n",
	})
	r := checks.Build.Run(context.Background(), input(t, dir, floortest.Env(t)))
	want := checks.Finding{File: filepath.Join(dir, "x.go"), Message: "parsing //go:build line: unexpected end of expression"}
	if r.Outcome != checks.Fail || !reflect.DeepEqual(r.Groups[0].Findings, []checks.Finding{want}) {
		t.Fatalf("Build = %+v", r)
	}
}

func TestBuildCouldNotRun(t *testing.T) {
	for _, out := range []tools.Output{
		{Code: 1, Stderr: "go: example.com/x@v1.0.0: dial tcp: lookup proxy.golang.org: no such host\n"},
		{Code: 2, Stderr: "go: unknown flag -o\n"},
	} {
		in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
		in.Go.Exec = func(context.Context, string, []string, []string) tools.Output { return out }
		r := checks.Build.Run(context.Background(), in)
		if r.Outcome != checks.Error || r.Note != "go build could not run" || !strings.HasPrefix(r.Text[0], "go build -o ") {
			t.Errorf("Build with %+v = %+v", out, r)
		}
	}
	// gofloor found packages and the Go command did not: the two disagree, which must be loud (M6).
	in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
	in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		if argv[1] == "vet" {
			return tools.Output{Code: 1, Stderr: "no packages to vet\n"}
		}
		return tools.Output{}
	}
	if r := checks.Build.Run(context.Background(), in); r.Outcome != checks.Error || r.Note != "go vet could not run" {
		t.Errorf("Build when go vet sees no packages = %+v", r)
	}
}

func TestBuildNoteCountsTheFilesNoTagSetCompiles(t *testing.T) {
	for n, want := range map[int]string{1: "tag sets: none; 1 file not compiled for linux/amd64", 3: "tag sets: none; 3 files not compiled for linux/amd64"} {
		in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
		in.Tags = repo.TagPlan{Sets: [][]string{{}}, Uncompiled: n}
		in.Go.Exec = func(context.Context, string, []string, []string) tools.Output { return tools.Output{} }
		if r := checks.Build.Run(context.Background(), in); r.Note != want {
			t.Errorf("Note = %q, want %q", r.Note, want)
		}
	}
}
```

- [ ] **Step 3: Run the tests to see them fail**

Run: `go test ./internal/checks/ -run TestBuild`
Expected: FAIL, `undefined: checks.Build`.

- [ ] **Step 4: Implement `internal/checks/build.go`**, with the interface comments from the
  Interfaces block

`Build` is `Check{Name: "build", NeedsDependencies: true, StopNote: "the build failed", Run: …}`,
with `NeedsPackages` false: it decides "no packages" itself (M6). With no sets in `in.Tags` it
starts no command and returns `NotRun` with the note `no packages`, followed by
`; <n> file(s) not compiled for linux/amd64` when `Uncompiled` is not 0, so that the count rule 3
puts on the `build` line is not lost.

Otherwise, for each set of `in.Tags.Sets`, with `-tags <set joined by ",">` only for a set that is
not empty: `in.Go.Analyse(ctx, "build", "-o", os.DevNull, …, "./...")` (C9), then, only when that
gave code 0, `in.Go.Analyse(ctx, "vet", …, "./...")`. Read the lines of both streams of a command
that gave code 1, after dropping the lines that begin with `#` or `go: downloading` (M7):

1. A line matching `^(?:vet: )?(\S+?\.go):(\d+)(?::(\d+))?: (.*)$` is a finding, its path joined
   to the module folder when it is not absolute; a following line that begins with a tab adds a
   line to its message.
2. A line matching `^(\S+?\.go): (.*)$` is a finding with `Line` 0: the Go command reports a
   malformed build line so.
3. A line `package <path>` followed by lines that begin with a tab, the last of which ends
   `: import cycle not allowed`, is one failure; its lines go to the group's `Lines`, each tab
   written as two spaces.
4. A line that begins `found packages ` is one failure; it goes to `Lines`.

Any other line goes to `Lines`. `Findings` and `Lines` stay nil when there are none. Findings are
merged by (file, line, column, message) across sets and sorted by those four; a failure of kind 3
or 4 that several sets show is counted and printed once. Outcome: a finding or a failure of kind 3
or 4 is FAIL, with `Count` their sum; else the first command whose code was not 0, or 1 with
neither, gives `couldNotRun` with its words, `go build -o <os.DevNull> [-tags …] ./...` or
`go vet [-tags …] ./...`, and then its note replaced by `go build could not run` or
`go vet could not run`; else OK. So a `go:` line, a compiler that was killed, `no packages to vet`,
or anything else gofloor does not know is never read as a defect of the code. The note's tail is
`tag sets: ` and the sets joined by `; `, the empty set written `none` (it is among the sets only
when some file compiles with no tags), followed when `Uncompiled` is not 0 by `; <n> file(s) not
compiled for linux/amd64`. A FAIL note begins `<n> finding(s); `, `<n>` being `Count`; an error's
note is the could-not-run note alone.

- [ ] **Step 5: Run the tests to see them pass**

Run: `go test ./internal/checks/`
Expected: `ok`.

- [ ] **Step 6: Commit**

```
git add internal/checks/build.go internal/checks/build_test.go testdata/fixtures/build-vet testdata/fixtures/build-compile
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Add the build check: go build and go vet for linux/amd64 once per tag set"
```

### Task 10: `test`

**Files:**
- Create: `internal/checks/gotest.go`
- Create: `internal/checks/testdata/events/subtest.jsonl`, `panic.jsonl`, `buildfail.jsonl`,
  `buildfail-go1.26.jsonl`, `mixed.jsonl`
- Create: `testdata/fixtures/test-race/go.mod`, `counter.go`, `counter_test.go`
- Create: `testdata/fixtures/test-fail/go.mod`, `add.go`, `add_test.go`
- Create: `testdata/fixtures/test-order/go.mod`, `steps.go`, `steps_test.go`
- Create: `testdata/fixtures/host-gap/go.mod`, `a/a.go`, `a/a_test.go`, `b/b_linux.go`,
  `b/b_linux_test.go`, `c/c.go`, `c/c_linux.go`, `c/c_test.go` (its tests are in Task 14)
- Test: `internal/checks/gotest_test.go` (package `checks_test`)

**Interfaces:**
- Consumes: as Task 9, plus `repo.Seed`, `repo.RaceSupported`, `repo.RaceNeedsCgo`, `repo.Target`,
  `repo.PlanHost`, `repo.HostPlan`, `repo.Host`, `repo.Platform` (Tasks 5, 6), `repo.GoMod`, whose
  `Module` gives the package paths of the `Reproduce:` line (Task 3), `tools.Go.OnHost`,
  `tools.Go.CCWorks` (Task 7).
- Produces: `var Test Check`
  Runs the module's tests on the host with the race detector and the seed of 5,
  rule 11, without discovered tags (rules 4, 6). A race detector the host lacks,
  or packages that do not build here, are a named gap (5.1, M3), whatever the
  outcome. After: compromised and build.

- [ ] **Step 1: Write the fixtures**

Each has `go.mod` `module example.com/<name without the dash>` and `go 1.26.0`.

```
-- test-race/counter.go --
// Package counter is tested with a data race.
package counter
-- test-race/counter_test.go --
package counter

import "testing"

func TestCounter(t *testing.T) {
	n := 0
	done := make(chan struct{})
	go func() {
		n++
		close(done)
	}()
	n++
	<-done
	if n == 0 {
		t.Fatal("n is zero")
	}
}
-- test-fail/add.go --
// Package add adds, wrongly.
package add

// Add returns the sum of a and b.
func Add(a, b int) int { return a - b }
-- test-fail/add_test.go --
package add

import "testing"

func TestAdd(t *testing.T) {
	if got := Add(2, 3); got != 5 {
		t.Errorf("Add(2, 3) = %d, want 5", got)
	}
}
-- test-order/steps.go --
// Package steps has tests that pass only in the order they are written.
package steps
-- test-order/steps_test.go --
package steps

import "testing"

var step int

func check(t *testing.T, n int) {
	t.Helper()
	if step != n-1 {
		t.Fatalf("step %d ran after %d steps, want %d", n, step, n-1)
	}
	step = n
}

func TestStep1(t *testing.T) { check(t, 1) }
func TestStep2(t *testing.T) { check(t, 2) }
func TestStep3(t *testing.T) { check(t, 3) }
func TestStep4(t *testing.T) { check(t, 4) }
func TestStep5(t *testing.T) { check(t, 5) }
func TestStep6(t *testing.T) { check(t, 6) }
func TestStep7(t *testing.T) { check(t, 7) }
func TestStep8(t *testing.T) { check(t, 8) }
```

`test-order` passes under one order of 40,320, so any seed fails it except by a chance that small
(C4). If it ever passes, add a blank line to `steps.go`, which changes the seed.

`testdata/fixtures/host-gap/` (M3) builds and passes on Linux. On another system, `./...` leaves
out `b`, whose files are all for Linux, and `c` does not compile, since only `c_linux.go` defines
`pageSize`: the tests of 2 packages do not run there. Task 14 runs it. Tried on 2026-11-19 on
linux/amd64 under go1.27.3 and go1.26.0: `go vet`, `go build`, `go mod tidy -diff` and
`go test -race -shuffle=42` pass, and `gofmt -l` prints nothing.

```
-- go.mod --
module example.com/hostgap

go 1.26.0
-- a/a.go --
// Package a builds on every system.
package a

// Double returns twice n.
func Double(n int) int { return 2 * n }
-- a/a_test.go --
package a

import "testing"

func TestDouble(t *testing.T) {
	if got := Double(2); got != 4 {
		t.Errorf("Double(2) = %d, want 4", got)
	}
}
-- b/b_linux.go --
// Package b builds only on Linux.
package b

// Name returns the name of the system.
func Name() string { return "linux" }
-- b/b_linux_test.go --
package b

import "testing"

func TestName(t *testing.T) {
	if got := Name(); got != "linux" {
		t.Errorf("Name() = %q, want %q", got, "linux")
	}
}
-- c/c.go --
// Package c builds only where a file of its own defines pageSize.
package c

// Size returns the page size of the system.
func Size() int { return pageSize() }
-- c/c_linux.go --
package c

func pageSize() int { return 4096 }
-- c/c_test.go --
package c

import "testing"

func TestSize(t *testing.T) {
	if got := Size(); got <= 0 {
		t.Errorf("Size() = %d, want more than 0", got)
	}
}
```

- [ ] **Step 2: Write the canned `go test -json` streams** in `internal/checks/testdata/events/`

Each is cut, line for line, from a real stream: `go test -json -race -shuffle=42 ./...`, run on
2026-11-19 on linux/amd64 on a module with a package that does not compile (`bf`), one with a
failing test (`ft`), one whose failure is only in a subtest (`st`) and one that panics in `init`
(`pi`). The module path `example.com/ev` is replaced by `example.com/clean`, and the module's
folder in the panic's stack line by `/home/gopher/clean`, and the UTC offset of every `Time` by
`Z`, since it is a detail of the machine that ran them; nothing else is changed. go1.27.3
printed all but `buildfail-go1.26.jsonl`, which go1.26.0 printed: it has no `OutputType`. Real
events also carry `Time` and `Elapsed`, which the decoder ignores.

`subtest.jsonl` (package `st`):

```
{"Time":"2026-11-19T03:34:50.05571387Z\","Action":"start","Package":"example.com/clean/st"}
{"Time":"2026-11-19T03:34:50.059419466Z\","Action":"output","Package":"example.com/clean/st","Output":"-test.shuffle 42\n"}
{"Time":"2026-11-19T03:34:50.059490579Z\","Action":"run","Package":"example.com/clean/st","Test":"TestA"}
{"Time":"2026-11-19T03:34:50.059491601Z\","Action":"output","Package":"example.com/clean/st","Test":"TestA","Output":"=== RUN   TestA\n","OutputType":"frame"}
{"Time":"2026-11-19T03:34:50.059516718Z\","Action":"run","Package":"example.com/clean/st","Test":"TestA/ok"}
{"Time":"2026-11-19T03:34:50.05951779Z\","Action":"output","Package":"example.com/clean/st","Test":"TestA/ok","Output":"=== RUN   TestA/ok\n","OutputType":"frame"}
{"Time":"2026-11-19T03:34:50.059558286Z\","Action":"output","Package":"example.com/clean/st","Test":"TestA/ok","Output":"--- PASS: TestA/ok (0.00s)\n","OutputType":"frame"}
{"Time":"2026-11-19T03:34:50.0595814Z\","Action":"pass","Package":"example.com/clean/st","Test":"TestA/ok","Elapsed":0}
{"Time":"2026-11-19T03:34:50.059601608Z\","Action":"run","Package":"example.com/clean/st","Test":"TestA/sub"}
{"Time":"2026-11-19T03:34:50.059602569Z\","Action":"output","Package":"example.com/clean/st","Test":"TestA/sub","Output":"=== RUN   TestA/sub\n","OutputType":"frame"}
{"Time":"2026-11-19T03:34:50.05965068Z\","Action":"output","Package":"example.com/clean/st","Test":"TestA/sub","Output":"    st_test.go:8: got 1, want 2\n","OutputType":"error"}
{"Time":"2026-11-19T03:34:50.059668082Z\","Action":"output","Package":"example.com/clean/st","Test":"TestA/sub","Output":"--- FAIL: TestA/sub (0.00s)\n","OutputType":"frame"}
{"Time":"2026-11-19T03:34:50.059677801Z\","Action":"fail","Package":"example.com/clean/st","Test":"TestA/sub","Elapsed":0}
{"Time":"2026-11-19T03:34:50.059693149Z\","Action":"output","Package":"example.com/clean/st","Test":"TestA","Output":"--- FAIL: TestA (0.00s)\n","OutputType":"frame"}
{"Time":"2026-11-19T03:34:50.059699081Z\","Action":"fail","Package":"example.com/clean/st","Test":"TestA","Elapsed":0}
{"Time":"2026-11-19T03:34:50.05970941Z\","Action":"output","Package":"example.com/clean/st","Output":"FAIL\n","OutputType":"frame"}
{"Time":"2026-11-19T03:34:50.05978959Z\","Action":"output","Package":"example.com/clean/st","Output":"FAIL\texample.com/clean/st\t0.004s\n","OutputType":"frame"}
{"Time":"2026-11-19T03:34:50.05980028Z\","Action":"fail","Package":"example.com/clean/st","Elapsed":0.004}
```

`panic.jsonl` (package `pi`):

```
{"Time":"2026-11-19T03:34:50.055705695Z\","Action":"start","Package":"example.com/clean/pi"}
{"Time":"2026-11-19T03:34:50.061570142Z\","Action":"output","Package":"example.com/clean/pi","Output":"panic: boom\n"}
{"Time":"2026-11-19T03:34:50.061577276Z\","Action":"output","Package":"example.com/clean/pi","Output":"\n"}
{"Time":"2026-11-19T03:34:50.06157937Z\","Action":"output","Package":"example.com/clean/pi","Output":"goroutine 1 [running]:\n"}
{"Time":"2026-11-19T03:34:50.061580662Z\","Action":"output","Package":"example.com/clean/pi","Output":"example.com/clean/pi.init.0()\n"}
{"Time":"2026-11-19T03:34:50.061582015Z\","Action":"output","Package":"example.com/clean/pi","Output":"\t/home/gopher/clean/pi/pi.go:3 +0x2b\n"}
{"Time":"2026-11-19T03:34:50.061635405Z\","Action":"output","Package":"example.com/clean/pi","Output":"FAIL\texample.com/clean/pi\t0.006s\n","OutputType":"frame"}
{"Time":"2026-11-19T03:34:50.061647908Z\","Action":"fail","Package":"example.com/clean/pi","Elapsed":0.006}
```

`buildfail.jsonl` (package `bf`, go1.27.3):

```
{"ImportPath":"example.com/clean/bf [example.com/clean/bf.test]","Action":"build-output","Output":"# example.com/clean/bf [example.com/clean/bf.test]\n"}
{"ImportPath":"example.com/clean/bf [example.com/clean/bf.test]","Action":"build-output","Output":"bf/bf.go:3:23: undefined: undefinedName\n"}
{"ImportPath":"example.com/clean/bf [example.com/clean/bf.test]","Action":"build-fail"}
{"Time":"2026-11-19T03:34:49.957995544Z\","Action":"start","Package":"example.com/clean/bf"}
{"Time":"2026-11-19T03:34:49.9580734Z\","Action":"output","Package":"example.com/clean/bf","Output":"FAIL\texample.com/clean/bf [build failed]\n","OutputType":"frame"}
{"Time":"2026-11-19T03:34:49.958084Z\","Action":"fail","Package":"example.com/clean/bf","Elapsed":0,"FailedBuild":"example.com/clean/bf [example.com/clean/bf.test]"}
```

`buildfail-go1.26.jsonl` (package `bf`, go1.26.0):

```
{"ImportPath":"example.com/clean/bf [example.com/clean/bf.test]","Action":"build-output","Output":"# example.com/clean/bf [example.com/clean/bf.test]\n"}
{"ImportPath":"example.com/clean/bf [example.com/clean/bf.test]","Action":"build-output","Output":"bf/bf.go:3:23: undefined: undefinedName\n"}
{"ImportPath":"example.com/clean/bf [example.com/clean/bf.test]","Action":"build-fail"}
{"Time":"2026-11-19T03:34:54.826003934Z\","Action":"start","Package":"example.com/clean/bf"}
{"Time":"2026-11-19T03:34:54.826061763Z\","Action":"output","Package":"example.com/clean/bf","Output":"FAIL\texample.com/clean/bf [build failed]\n"}
{"Time":"2026-11-19T03:34:54.826066181Z\","Action":"fail","Package":"example.com/clean/bf","Elapsed":0,"FailedBuild":"example.com/clean/bf [example.com/clean/bf.test]"}
```

`mixed.jsonl` (packages `bf` and `ft`, go1.27.3, in stream order):

```
{"ImportPath":"example.com/clean/bf [example.com/clean/bf.test]","Action":"build-output","Output":"# example.com/clean/bf [example.com/clean/bf.test]\n"}
{"ImportPath":"example.com/clean/bf [example.com/clean/bf.test]","Action":"build-output","Output":"bf/bf.go:3:23: undefined: undefinedName\n"}
{"ImportPath":"example.com/clean/bf [example.com/clean/bf.test]","Action":"build-fail"}
{"Time":"2026-11-19T03:34:49.957995544Z\","Action":"start","Package":"example.com/clean/bf"}
{"Time":"2026-11-19T03:34:49.9580734Z\","Action":"output","Package":"example.com/clean/bf","Output":"FAIL\texample.com/clean/bf [build failed]\n","OutputType":"frame"}
{"Time":"2026-11-19T03:34:49.958084Z\","Action":"fail","Package":"example.com/clean/bf","Elapsed":0,"FailedBuild":"example.com/clean/bf [example.com/clean/bf.test]"}
{"Time":"2026-11-19T03:34:50.055630203Z\","Action":"start","Package":"example.com/clean/ft"}
{"Time":"2026-11-19T03:34:50.059049812Z\","Action":"output","Package":"example.com/clean/ft","Output":"-test.shuffle 42\n"}
{"Time":"2026-11-19T03:34:50.059115124Z\","Action":"run","Package":"example.com/clean/ft","Test":"TestPasses"}
{"Time":"2026-11-19T03:34:50.059119292Z\","Action":"output","Package":"example.com/clean/ft","Test":"TestPasses","Output":"=== RUN   TestPasses\n","OutputType":"frame"}
{"Time":"2026-11-19T03:34:50.059162694Z\","Action":"output","Package":"example.com/clean/ft","Test":"TestPasses","Output":"--- PASS: TestPasses (0.00s)\n","OutputType":"frame"}
{"Time":"2026-11-19T03:34:50.059171139Z\","Action":"pass","Package":"example.com/clean/ft","Test":"TestPasses","Elapsed":0}
{"Time":"2026-11-19T03:34:50.059178173Z\","Action":"run","Package":"example.com/clean/ft","Test":"TestFails"}
{"Time":"2026-11-19T03:34:50.059179295Z\","Action":"output","Package":"example.com/clean/ft","Test":"TestFails","Output":"=== RUN   TestFails\n","OutputType":"frame"}
{"Time":"2026-11-19T03:34:50.059206095Z\","Action":"output","Package":"example.com/clean/ft","Test":"TestFails","Output":"    ft_test.go:6: got 1, want 2\n","OutputType":"error"}
{"Time":"2026-11-19T03:34:50.059218027Z\","Action":"output","Package":"example.com/clean/ft","Test":"TestFails","Output":"--- FAIL: TestFails (0.00s)\n","OutputType":"frame"}
{"Time":"2026-11-19T03:34:50.05922462Z\","Action":"fail","Package":"example.com/clean/ft","Test":"TestFails","Elapsed":0}
{"Time":"2026-11-19T03:34:50.059232825Z\","Action":"output","Package":"example.com/clean/ft","Output":"FAIL\n","OutputType":"frame"}
{"Time":"2026-11-19T03:34:50.059404267Z\","Action":"output","Package":"example.com/clean/ft","Output":"FAIL\texample.com/clean/ft\t0.004s\n","OutputType":"frame"}
{"Time":"2026-11-19T03:34:50.059417412Z\","Action":"fail","Package":"example.com/clean/ft","Elapsed":0.004}
```

- [ ] **Step 3: Write the failing tests in `internal/checks/gotest_test.go`**

```go
// needsRace skips a test that expects the race detector when this host cannot run it; the race
// gap tests below cover such a host.
func needsRace(t *testing.T, in checks.Input) {
	t.Helper()
	h := repo.Host()
	if !repo.RaceSupported(h) || (repo.RaceNeedsCgo(h) && !in.Go.CCWorks(context.Background())) {
		t.Skipf("the race detector cannot run on this host (%s)", h)
	}
}

// seedOf gives repo.Seed of in's module and fails t on an error; write its body.
func seedOf(t *testing.T, in checks.Input) int64

func TestTestPassesOnTheCleanModule(t *testing.T) {
	in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
	needsRace(t, in)
	r := checks.Test.Run(context.Background(), in)
	want := fmt.Sprintf("host %s, seed %d; tests behind tags integration compiled, not run", repo.Host(), seedOf(t, in))
	if r.Outcome != checks.OK || r.Note != want || r.Gap != "" {
		t.Fatalf("Test = %+v; want note %q", r, want)
	}
}

func TestTestCatchesARace(t *testing.T) {
	in := input(t, floortest.Fixture(t, "test-race"), floortest.Env(t))
	needsRace(t, in)
	r := checks.Test.Run(context.Background(), in)
	if r.Outcome != checks.Fail || len(r.Groups) != 1 {
		t.Fatalf("Test = %+v", r)
	}
	lines := r.Groups[0].Lines
	seed := seedOf(t, in)
	cgo := 0 // on macOS the race detector runs without a C compiler, and then with CGO_ENABLED=0
	if in.Go.CCWorks(context.Background()) {
		cgo = 1
	}
	reproduce := fmt.Sprintf("Reproduce: env GOTOOLCHAIN=%s CGO_ENABLED=%d go test -race -shuffle=%d .", in.Go.Toolchain, cgo, seed)
	if r.Groups[0].Rule != "test" || r.Groups[0].Count != 1 ||
		!slices.ContainsFunc(lines, func(l string) bool { return strings.HasPrefix(l, "--- FAIL: TestCounter") }) ||
		!slices.ContainsFunc(lines, func(l string) bool { return strings.Contains(l, "race detected") }) ||
		!slices.Contains(lines, fmt.Sprintf("Seed: %d", seed)) || lines[len(lines)-1] != reproduce {
		t.Fatalf("lines = %q", lines)
	}
}

func TestTestReportsAFailingTest(t *testing.T) {
	in := input(t, floortest.Fixture(t, "test-fail"), floortest.Env(t))
	r := checks.Test.Run(context.Background(), in)
	if r.Outcome != checks.Fail || !strings.Contains(r.Note, "; 1 test failed") ||
		!slices.ContainsFunc(r.Groups[0].Lines, func(l string) bool { return strings.Contains(l, "Add(2, 3) = -1, want 5") }) {
		t.Fatalf("Test = %+v", r)
	}
}

func TestTestShufflesTheOrder(t *testing.T) {
	r := checks.Test.Run(context.Background(), input(t, floortest.Fixture(t, "test-order"), floortest.Env(t)))
	if r.Outcome != checks.Fail || !slices.ContainsFunc(r.Groups[0].Lines, func(l string) bool { return strings.Contains(l, "ran after") }) {
		t.Fatalf("Test = %+v", r)
	}
}

func TestRaceGapWithoutACompiler(t *testing.T) {
	if !repo.RaceNeedsCgo(repo.Host()) {
		t.Skip("on this host the race detector needs no C compiler, so its gap cannot be provoked (9.3)")
	}
	in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t, "CC=floor-no-such-cc"))
	r := checks.Test.Run(context.Background(), in)
	if r.Outcome != checks.Gap || r.Gap != "the race detector cannot run (no working C compiler), so the tests ran without it" ||
		!strings.Contains(r.Note, "; without the race detector: no working C compiler") {
		t.Fatalf("Test = %+v", r)
	}
}

func TestRaceGapOnAPlatformWithoutIt(t *testing.T) {
	in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
	in.Host = repo.Platform{OS: "plan9", Arch: "amd64"} // a label: the tests still run on this host
	r := checks.Test.Run(context.Background(), in)
	if r.Outcome != checks.Gap || r.Gap != "the race detector cannot run (this platform has none), so the tests ran without it" {
		t.Fatalf("Test = %+v", r)
	}
}

// canned runs Test with go test answering with the stream in testdata/events/<name>.jsonl and
// exit code 1, on the given host label.
func canned(t *testing.T, name string, host repo.Platform) checks.Result {
	t.Helper()
	stream, err := os.ReadFile(filepath.Join("testdata", "events", name+".jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
	in.Host = host
	in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		switch {
		case argv[0] == "go" && argv[1] == "env":
			return tools.Output{Stdout: "gcc\n"}
		case argv[0] == "go" && argv[1] == "test":
			if !slices.Equal(argv[1:4], []string{"test", "-json", "-race"}) || !strings.HasPrefix(argv[4], "-shuffle=") || argv[5] != "./..." {
				t.Errorf("go test argv = %q", argv)
			}
			return tools.Output{Stdout: string(stream), Code: 1}
		}
		return tools.Output{} // gcc --version
	}
	return checks.Test.Run(context.Background(), in)
}

func TestTestSubtestFailure(t *testing.T) {
	r := canned(t, "subtest", repo.Target)
	want := []string{"=== RUN   TestA", "=== RUN   TestA/sub", "    st_test.go:8: got 1, want 2", "--- FAIL: TestA/sub (0.00s)", "--- FAIL: TestA (0.00s)"}
	if r.Outcome != checks.Fail || r.Groups[0].Count != 1 || !slices.Equal(r.Groups[0].Lines[:5], want) || !strings.Contains(r.Note, "; 1 test failed") ||
		!strings.HasSuffix(r.Groups[0].Lines[len(r.Groups[0].Lines)-1], " ./st") {
		t.Fatalf("Test = %+v", r)
	}
}

func TestTestPackageFailsWithoutATest(t *testing.T) {
	r := canned(t, "panic", repo.Target)
	if r.Outcome != checks.Fail || !slices.Contains(r.Groups[0].Lines, "panic: boom") || !strings.Contains(r.Note, "; 1 package failed") {
		t.Fatalf("Test = %+v", r)
	}
}

func TestTestHostGap(t *testing.T) {
	for _, name := range []string{"buildfail", "buildfail-go1.26"} {
		r := canned(t, name, repo.Platform{OS: "darwin", Arch: "arm64"})
		if r.Outcome != checks.Gap || r.Gap != "the code does not build for this host (darwin/arm64), so the tests of 1 package did not run" ||
			!strings.Contains(r.Note, "; 1 package does not build here") || len(r.Groups) != 0 {
			t.Fatalf("%s on darwin/arm64: %+v", name, r)
		}
		r = canned(t, name, repo.Target)
		if r.Outcome != checks.Fail || r.Gap != "" || r.Groups[0].Count != 1 || !slices.Contains(r.Groups[0].Lines, "bf/bf.go:3:23: undefined: undefinedName") {
			t.Fatalf("%s on the target: %+v", name, r)
		}
	}
}

func TestTestMixed(t *testing.T) {
	r := canned(t, "mixed", repo.Platform{OS: "darwin", Arch: "arm64"})
	if r.Outcome != checks.Fail || r.Groups[0].Count != 1 ||
		r.Gap != "the code does not build for this host (darwin/arm64), so the tests of 1 package did not run" ||
		!strings.Contains(r.Note, "; 1 test failed") || !strings.Contains(r.Note, "; 1 package does not build here") ||
		slices.ContainsFunc(r.Groups[0].Lines, func(l string) bool { return strings.Contains(l, "undefinedName") }) {
		t.Fatalf("on darwin/arm64: %+v", r)
	}
	r = canned(t, "mixed", repo.Target)
	if r.Outcome != checks.Fail || r.Groups[0].Count != 2 || r.Gap != "" {
		t.Fatalf("on the target: %+v", r)
	}
}

// TestTestBeforeTheRun covers the modules in which go test is not started: no package compiles for
// the host and none is left out of it, or every package is left out (M3).
func TestTestBeforeTheRun(t *testing.T) {
	tests := []struct {
		file, content string
		host          repo.Platform
		outcome       checks.Outcome
		note, gap     string
	}{
		{"t.go", "//go:build tools\n\npackage tools\n", repo.Target, checks.NotRun, "no packages", ""},
		// plan9 has no race detector: no race gap is named all the same, since no test ran.
		{"t.go", "//go:build tools\n\npackage tools\n", repo.Platform{OS: "plan9", Arch: "amd64"}, checks.NotRun, "no packages", ""},
		{"l_linux.go", "package l\n", repo.Platform{OS: "darwin", Arch: "arm64"}, checks.Gap, "",
			"the code does not build for this host (darwin/arm64), so the tests of 1 package did not run"},
	}
	for _, tt := range tests {
		dir := floortest.WriteModule(t, map[string]string{
			"go.mod": "module example.com/before\n\ngo 1.26.0\n\ntoolchain " + floortest.Toolchain(t) + "\n",
			tt.file:  tt.content,
		})
		in := input(t, dir, floortest.Env(t))
		in.Host = tt.host
		started := false
		in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
			if argv[0] == "go" && argv[1] == "test" {
				started = true
			}
			return tools.Output{Stdout: "gcc\n"}
		}
		r := checks.Test.Run(context.Background(), in)
		if started || r.Outcome != tt.outcome || r.Gap != tt.gap || (tt.note != "" && r.Note != tt.note) {
			t.Errorf("%s on %s: started %v, Test = %+v", tt.file, tt.host, started, r)
		}
	}
}

func TestTestUnreadableOutput(t *testing.T) {
	in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
	in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		if argv[1] == "test" {
			return tools.Output{Stdout: "{\"Action\":\"start\",\"Package\":\"example.com/clean\"}\nnot a test event\n", Code: 1}
		}
		return tools.Output{Stdout: "gcc\n"}
	}
	r := checks.Test.Run(context.Background(), in)
	if r.Outcome != checks.Error || !slices.Equal(r.Text[:2], []string{"go test printed a line that is not a test event:", "  not a test event"}) {
		t.Fatalf("Test = %+v", r)
	}
}
```

- [ ] **Step 4: Run the tests to see them fail**

Run: `go test ./internal/checks/ -run 'TestTest|TestRaceGap'`
Expected: FAIL, `undefined: checks.Test`.

- [ ] **Step 5: Implement `internal/checks/gotest.go`**, with the interface comments from the
  Interfaces block

`Test` is `Check{Name: "test", NeedsPackages: true, NeedsDependencies: true, After:
[]string{"compromised", "build"}}` with its `Run`. `compromised` is not registered until plan 2;
the runner and `Select` pass over an `After` entry that is not in the list of checks they run. A
limit (M6): a module whose files all import `"C"` has no packages for the target, so its tests do
not run either; cgo is taken up after 0.1 (spec section 15).

Before the run (5.1): `cc := in.Go.CCWorks(ctx)`; the race detector runs when
`repo.RaceSupported(in.Host)` and (`cc` or not `repo.RaceNeedsCgo(in.Host)`). When it does not, the
gap is `the race detector cannot run (<why>), so the tests ran without it`, with `<why>` either
`this platform has none` or `no working C compiler`; when both apply, `this platform has none`.
Then `hp := repo.PlanHost(in.Module, in.Go.Toolchain, in.Host, cc)` (M3):

- `hp.Packages` is 0 and `hp.Left` is empty: `NotRun` with the note `no packages`; no command.
- `hp.Packages` is 0 and `hp.Left` is not empty: outcome `Gap` with the host gap; no command.
- Otherwise `in.Go.OnHost(ctx, cc, "test", "-json", ["-race",] "-shuffle=<seed>", "./...")` with
  the seed of `repo.Seed`.

In both cases without a command no race gap is named: `no packages` has no `Gap`, and the
host-gap case has the host gap alone; its note is `host <host>, seed <seed>` and the host-gap
part.

Reading the stream: every non-empty standard-output line must decode, with `json.Unmarshal`, into
a struct of the fields `Action`, `Package`, `Test`, `Output`, `ImportPath`, `FailedBuild`; fields
it does not name are ignored (real events carry `Time`, `Elapsed` and, from go1.27,
`OutputType`). The first line that does not decode gives `Error` with the note
`go test -json ./... could not run`, `Text` `go test printed a line that is not a test event:`
and the line with two spaces before it; `Gap` is the race gap alone, when the race detector did
not run. A
failed test is a `fail` event with `Test`; a leaf is one that no other failed test's name extends
with `/`. Let T be the leaf failed tests; P the failed packages (a `fail` event without `Test`)
with no failed test and no `FailedBuild`; B the packages whose `fail` event carries `FailedBuild`.

- On the target host (`in.Host` is `repo.Target`): FAIL when T + P + B > 0, with `Count` T + P + B.
- On another host: FAIL when T + P > 0, with `Count` T + P; the packages of B never enter the
  group, its `Count` or its `Lines`. The host gap's number is `len(hp.Left)` + B.
- Exit code 0, or 1 explained by T, P or B: FAIL as above, else `Gap` when a gap is named, else
  OK. Any other case is `couldNotRun("go test -json ./...", out)`.
- When `go test` ran, `Gap` is set whatever the outcome: the race gap when the race detector did
  not run, the host gap when its number is not 0, both joined by `; `, the race gap first.

On FAIL, one `Group{Rule: "test", Count: <as above>}`. Its `Lines`: for each failed package in the
order it first appears, the `Output` of every event of its failed tests in stream order; for a
package of P, its own `Output` events; for a package of B on the target host, the `Output` of the
`build-output` events whose `ImportPath` equals the package's `FailedBuild`, printed once per
distinct `FailedBuild` value, under the first package that carries it (a package that fails to
build is also named by each package that imports it). Each `Output` is split into lines and its
final newline dropped. Then two lines:

```
Seed: <seed>
Reproduce: <cd><env> go test [-race ]-shuffle=<seed> <pkgs>
```

`<cd>` is `cd <module folder relative to in.Dir> && ` when the two differ; `<env>` is
`env GOTOOLCHAIN=<toolchain> CGO_ENABLED=<0|1>`; `<pkgs>` are the failed packages of the group,
each written `.` or `./<path inside the module>`, or as it is when its path lies outside the module
(C13). The host gap is
`the code does not build for this host (<host>), so the tests of <n> package(s) did not run`.

The note: `host <host>, seed <seed>`, followed by each part that applies, each after `; `:
`<n> test(s) failed` (T), `<n> package(s) failed` (P, and B when the host is the target),
`without the race detector: <why>`, `<n> package does not build here` or
`<n> packages do not build here` (the host gap's number), and
`tests behind tags <TestTags joined by ", "> compiled, not run`. A run that `PlanHost` stopped
before any command has the note `no packages` alone, or, for the gap, the note said above.

- [ ] **Step 6: Run the tests to see them pass**

Run: `go test ./internal/checks/`
Expected: `ok`.

- [ ] **Step 7: Commit**

```
git add internal/checks/gotest.go internal/checks/gotest_test.go internal/checks/testdata testdata/fixtures/test-race testdata/fixtures/test-fail testdata/fixtures/test-order testdata/fixtures/host-gap
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Add the test check: the race detector, a seed from the code, and the race and host gaps"
```
