# Tasks 1 to 5: the ledger's tools, `repo`'s additions, building and running a pinned tool, the harness

Read `README.md` first. Spec: 4.1; 8, mechanics 1 and 2 and the paragraph on the environment; 9.2;
12, "Network", its last paragraph; 14, points 13, 19 and 22. Trials: T1, T1b, T1c; H2, items 8 to
10; H5, section 5; H6, items 1 to 9. Rulings G1 to G9, G50, G54, G55.

### Task 1: The table of tools in the ledger

**Files:**
- Modify: `internal/ledger/ledger.go` (`Ledger`, `Row`, a new `Tool`, `Ledger.Tool`, `Without`)
- Modify: `internal/ledger/ledger.json` (the list `tools`)
- Test: `internal/ledger/ledger_test.go`

**Interfaces:**
- Consumes: plan 1's `ledger.Parse`, `Embedded`, `Row`, `Without`, `HasCheck`.
- Produces: `type Ledger struct { SupportedGoReleases []string; Tools []Tool; Rows []Row }`
  A set of rules, the pinned tools that find them, and the Go releases they
  were proven with. SupportedGoReleases are minor lines such as "1.26",
  oldest first; Rows are in the order of the checks of section 5.
- Produces: `type Tool struct { Name, Module, Package, Version, Toolchain string }`
  One tool that gofloor builds with the Go command: the name rows give it, its
  module, the package go install builds, the version, and the toolchain the go
  line of its module file names, such as "go1.26.0" (9.2; G1).
- Produces: `type Row struct { Rule, Check, Tool, DefectClass, Reason, Fix string; Formatter bool; Settings json.RawMessage; Silencers []string; Fixture string; Expect []string }`
  One rule. Tool is "go", "gofloor" or the Name of a Tool. Formatter: a lint
  rule that formats. Settings: its golangci-lint settings, as JSON. Silencers:
  regular expressions for comments other than //nolint that silence it (G21).
  Fixture is a slash path from gofloor's root; Expect, text its proof 1 shows.
- Produces: `func (l *Ledger) Tool(name string) (Tool, bool)`
  The tool named name; false when this ledger pins none of that name.
- Produces: `func (l *Ledger) Without(rule string) *Ledger`
  A copy with the row named rule removed: "switched off" of 9.3. The copy
  shares nothing with l, so l is unchanged whatever the caller does to it.

The JSON names of the fields: `tools`; `name`, `module`, `package`, `version`, `toolchain`;
`formatter` (`omitempty`), `settings` (`omitempty`), `silencers` (`omitempty`). `Row.Version` and
`Row.Toolchain` go, with their JSON names, so a row that still holds `version` is refused by
`Parse`'s unknown-field rule.

- [ ] **Step 1: Write the failing tests**

Replace `TestRowsWithoutAPinnedToolAreComplete` and add to `internal/ledger/ledger_test.go`:

```go
// TestTheToolsArePinned holds the pins of section 3 and the go line of each tool's module file
// (4.1; 9.2; T1).
func TestTheToolsArePinned(t *testing.T) {
	want := []Tool{
		{Name: "golangci-lint", Module: "github.com/golangci/golangci-lint/v2", Package: "github.com/golangci/golangci-lint/v2/cmd/golangci-lint", Version: "v2.15.0", Toolchain: "go1.26.0"},
		{Name: "govulncheck", Module: "golang.org/x/vuln", Package: "golang.org/x/vuln/cmd/govulncheck", Version: "v1.10.0", Toolchain: "go1.26.0"},
	}
	if got := Embedded().Tools; !slices.Equal(got, want) {
		t.Fatalf("Tools = %+v, want %+v", got, want)
	}
	if tool, ok := Embedded().Tool("govulncheck"); !ok || tool.Version != "v1.10.0" {
		t.Errorf("Tool(govulncheck) = %+v, %v", tool, ok)
	}
	if _, ok := Embedded().Tool("go"); ok {
		t.Error("Tool(go) found a pinned tool")
	}
}

// TestEveryRowNamesAKnownTool: a row's tool is the Go command, gofloor itself or a pinned tool
// (9.2; G1), and the rows of tidy, build and test name the Go command, compromised gofloor.
func TestEveryRowNamesAKnownTool(t *testing.T) {
	l := Embedded()
	fixed := map[string]string{"tidy": "go", "compromised": "gofloor", "build": "go", "test": "go"}
	for _, r := range l.Rows {
		if r.Check == "" || r.DefectClass == "" || r.Reason == "" || r.Fixture == "" || len(r.Expect) == 0 {
			t.Errorf("row %q lacks a field: %+v", r.Rule, r)
		}
		if want, ok := fixed[r.Rule]; ok && r.Tool != want {
			t.Errorf("row %q: tool %q, want %q", r.Rule, r.Tool, want)
		}
		if _, pinned := l.Tool(r.Tool); !pinned && r.Tool != "go" && r.Tool != "gofloor" {
			t.Errorf("row %q names the tool %q, which this ledger does not pin", r.Rule, r.Tool)
		}
	}
}

// TestEverySilencerCompiles: a row's patterns are Go regular expressions (G21).
func TestEverySilencerCompiles(t *testing.T) {
	for _, r := range Embedded().Rows {
		for _, p := range r.Silencers {
			if _, err := regexp.Compile(p); err != nil {
				t.Errorf("row %q: %v", r.Rule, err)
			}
		}
	}
}
```

In `TestRowAndWithout` add, after the existing checks: `off.Tools[0].Version = "changed"` leaves
`l.Tools[0].Version` at `"v2.15.0"`; and for a ledger parsed from
`{"supported_go_releases":["1.26"],"tools":[],"rows":[{"rule":"x","check":"lint","settings":{"a":1},"silencers":["^//x"]}]}`,
writing into `Without("y").Rows[0].Settings[0]` and `.Silencers[0]` leaves the parsed ledger's
values as they were. In `TestParseRefusesUnknownFields` add the case
`{"supported_go_releases":["1.26"],"rows":[{"rule":"x","version":"v1.0.0"}]}`, which `Parse`
refuses.

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/ledger/`
Expected: FAIL: `undefined: Tool`.

- [ ] **Step 3: Implement**, with the interface comments from the Interfaces block

`ledger.json` gains, after `supported_go_releases`, the list `tools` with the two entries of
`TestTheToolsArePinned` in that order. `Without` clones `Tools`, each row's `Expect`, `Settings` and
`Silencers`. The package comment becomes: "Package ledger holds the rules this gofloor version ships
with: for each rule, its check, the tool that finds it, the defect class, the reason and the fix that
the report prints, its tool's settings, and the fixture its proofs use; the tools it pins; and the
Go releases this version was proven with. A ledger is a value, never shared state."

- [ ] **Step 4: Run the whole suite in its three forms** (Global Constraints, "Commands you run")

Expected: `ok` for every package in each form; `gofmt -l cmd internal` prints nothing; `go vet ./...`
is clean.

- [ ] **Step 5: Commit**

Message file: `Pin golangci-lint and govulncheck once, in a table of tools that rows name`, a blank
line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| Ledger.Tool for a name the ledger does not pin | expose | false; TestEveryRowNamesAKnownTool fails on such a row, and lint names its tool by a fixed name | `TestTheToolsArePinned` |
| A row with the old field version | aggregate | Parse's unknown-field refusal | `TestParseRefusesUnknownFields` |

Handlers callers must write: 0
```

```
git add internal/ledger/ledger.go internal/ledger/ledger.json internal/ledger/ledger_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 2: The build files, the tag sets of each file, toolchain names, and the reason rule

**Files:**
- Modify: `internal/repo/load.go` (`Module.BuildFiles`), `internal/repo/tags.go` (`TagPlan`,
  `DiscoverTags`, `readGoFiles`), `internal/repo/toolchain.go` (`ToolchainOf`, `LaterToolchain`)
- Modify: `internal/settings/settings.go` (`visible` becomes `Visible`)
- Test: `internal/repo/load_test.go`, `tags_test.go`, `toolchain_test.go`;
  `internal/settings/settings_test.go`

**Interfaces:**
- Consumes: plan 1's `repo.Module`, `DiscoverTags`, `parseGoLine`, `parseToolchainLine`.
- Produces: `func (m *Module) BuildFiles() []string`
  The slash paths of GoFiles whose base name begins with neither _ nor ., in
  GoFiles' order: the files the Go command may build, which gofloor reads for
  the tag sets, for the suppressions and for fix, whatever their constraints.
- Produces: `type TagPlan struct { Sets [][]string; Uncompiled int; TestTags []string; Compiles map[string][]int }`
  As plan 1 has it, and Compiles: for each of BuildFiles that some set compiles
  for Target, the indexes in Sets of the sets that compile it, in order; a file
  Go cannot judge compiles under the empty set alone (M7). Nil with no Sets.
- Produces: `func ToolchainOf(v string) (string, bool)`
  The toolchain a Go version of the form 1.N or 1.N.P names, as gofloor reads
  a go line (8, mechanic 2): "1.26" is "go1.26.0", "1.27.3" is "go1.27.3";
  false for any other form.
- Produces: `func LaterToolchain(a, b string) (string, bool)`
  The later of two toolchains of the form go1.N.P, a when they are equal; false
  when either has another form.
- Produces: `func Visible(reason string) bool`
  (`internal/settings`) Whether reason holds a character one can see, by the
  rule of 6.3 that plan 2 built (X11); unchanged but for its name.

- [ ] **Step 1: Write the failing tests**

In `internal/repo/load_test.go`:

```go
func TestBuildFiles(t *testing.T) {
	m := &Module{GoFiles: []string{"_x.go", ".h.go", "a.go", "sub/_y.go", "sub/b_test.go", "sub/.z.go"}}
	if got, want := m.BuildFiles(), []string{"a.go", "sub/b_test.go"}; !slices.Equal(got, want) {
		t.Fatalf("BuildFiles = %q, want %q", got, want)
	}
}
```

In `internal/repo/tags_test.go`, `TestDiscoverTags`'s `want` gains:

```go
		Compiles: map[string][]int{
			"a.go": {0, 1, 2, 3}, "b_test.go": {1}, "c.go": {2}, "d.go": {1, 2}, "e.go": {3},
			"m.go": {0}, // a build line Go cannot parse: the empty set alone (M7)
		},
```

The four other tests of `tags_test.go` that compare a whole `TagPlan` gain its `Compiles`:
`TestPlusBuildLinesAndDottedNames`' `want` gains
`Compiles: map[string][]int{"p.go": {1}, "q.go": {2}, "r.go": {0, 1, 2}, "s.go": {0, 1, 2}}`;
`TestAByteOrderMarkDoesNotHideTheConstraint`'s gains `Compiles: map[string][]int{"a.go": {0}}`;
`TestUnixIsJudgedNotDiscovered`'s gains `Compiles: map[string][]int{"a_test.go": {0}}`; in
`TestAFileGoCannotJudgeIsTakenToCompile` each case's `want` is
`TagPlan{Sets: [][]string{{}}, Compiles: map[string][]int{<its one file>: {0}}}`, the file being
`bad/gone.go` for "gone" and `bad/x.go` for the others. Worked out by hand from `DiscoverTags` and
the tests' files, not run; if the run shows another value that follows from this task's rule for
`Compiles`, the test takes it and the commit body says so.

and a new test:

```go
// TestCompilesKnowsTheSetsOfEachFile: G19 needs, for a file, the tag sets whose run compiles it.
func TestCompilesKnowsTheSetsOfEachFile(t *testing.T) {
	m := loadModule(t, map[string]string{
		"a.go":           "package p\n",
		"x.go":           "//go:build x\n\npackage p\n",
		"either.go":      "//go:build e2e || x\n\npackage p\n",
		"win_windows.go": "package p\n",
		"_skip.go":       "package p\n",
	})
	got := DiscoverTags(m, "go1.27.3")
	if !reflect.DeepEqual(got.Sets, [][]string{{}, {"e2e"}, {"x"}}) {
		t.Fatalf("Sets = %v", got.Sets)
	}
	want := map[string][]int{"a.go": {0, 1, 2}, "x.go": {2}, "either.go": {1, 2}}
	if !reflect.DeepEqual(got.Compiles, want) {
		t.Fatalf("Compiles = %v, want %v", got.Compiles, want)
	}
}
```

In `internal/repo/toolchain_test.go`:

```go
func TestToolchainOfAndLaterToolchain(t *testing.T) {
	for v, want := range map[string]string{"1.26": "go1.26.0", "1.26.0": "go1.26.0", "1.27.3": "go1.27.3", "1.27.10": "go1.27.10"} {
		if got, ok := ToolchainOf(v); !ok || got != want {
			t.Errorf("ToolchainOf(%q) = %q, %v; want %q", v, got, ok, want)
		}
	}
	for _, v := range []string{"", "go1.27.3", "1", "1.27.3.1", "1.027.3", "1.27rc1"} {
		if got, ok := ToolchainOf(v); ok {
			t.Errorf("ToolchainOf(%q) = %q, want false", v, got)
		}
	}
	tests := []struct{ a, b, want string }{
		{"go1.26.0", "go1.27.3", "go1.27.3"}, {"go1.27.3", "go1.26.0", "go1.27.3"},
		{"go1.27.10", "go1.27.9", "go1.27.10"}, {"go1.26.0", "go1.26.0", "go1.26.0"},
	}
	for _, tt := range tests {
		if got, ok := LaterToolchain(tt.a, tt.b); !ok || got != tt.want {
			t.Errorf("LaterToolchain(%q, %q) = %q, %v; want %q", tt.a, tt.b, got, ok, tt.want)
		}
	}
	if _, ok := LaterToolchain("go1.27.3", "default"); ok {
		t.Error("LaterToolchain accepted default")
	}
}
```

In `internal/settings/settings_test.go`, a new `TestVisible` takes the blanks of
`TestAReasonNeedsACharacterOneCanSee`: each alone gives false, and with `x` beside it true.

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/repo/ ./internal/settings/`
Expected: FAIL: `m.BuildFiles undefined`, `unknown field Compiles`, `undefined: Visible`.

- [ ] **Step 3: Implement**, with the interface comments from the Interfaces block

`readGoFiles` reads `m.BuildFiles()` instead of filtering itself, so the rule has one home.
`DiscoverTags` fills `Compiles` after it sorts `Sets`, from the same matches that decide `compiled`
and `kept`. `ToolchainOf` and `LaterToolchain` use `parseGoLine` and `parseToolchainLine`.
`settings.Visible` keeps `visible`'s comment, with its first word changed.

- [ ] **Step 4: Run the whole suite in its three forms**

Expected: as in Task 1.

- [ ] **Step 5: Commit**

Message file: `Record which tag sets compile each file, name the build files, and compare toolchains`,
a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| ToolchainOf for a version of another form | expose | false: the test of 8, mechanic 2 fails on a target it cannot read | `TestToolchainOfAndLaterToolchain` |
| LaterToolchain for a toolchain of another form | expose | false: Build refuses to guess a build toolchain | `TestToolchainOfAndLaterToolchain` |
| A file absent from Compiles | define-out | no set compiles it, which is what absent means | `TestCompilesKnowsTheSetsOfEachFile` |

Handlers callers must write: 1 (a false from either function)
```

```
git add internal/repo/load.go internal/repo/tags.go internal/repo/toolchain.go internal/repo/load_test.go internal/repo/tags_test.go internal/repo/toolchain_test.go internal/settings/settings.go internal/settings/settings_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 3: Where a pinned tool lives and how it gets there

**Files:**
- Create: `internal/tools/pinned.go` (`Build`)
- Modify: `internal/tools/gocmd.go` (the package comment)
- Test: `internal/tools/pinned_test.go` (package `tools`)

**Interfaces:**
- Consumes: Task 1's `ledger.Tool`; Task 2's `repo.LaterToolchain`; plan 1's `tools.Go`,
  `Go.OnHost`, `failure`.
- Produces: `func Build(ctx context.Context, g Go, dir string, t ledger.Tool) (string, error)`
  The path of tool t's file built for the module of g, in the tools' folder
  dir; a file already there is used, and a build never leaves a partial file
  at that path. The error says why the tool could not be had, with the Go
  command's output.

The rules of the build (G2 to G4; H6, items 1 to 5):

1. The build toolchain is `repo.LaterToolchain(g.Toolchain, t.Toolchain)`; a false is the error
   `<name> <version> could not be built: no build toolchain for <g's> and <t's>`.
2. A `dir` that is not absolute is the error
   `<name> could not be had: the tools' folder "<dir>" is not an absolute path`, the folder quoted
   as Go quotes a string (`%q`), and nothing is made (J34); `tools` cannot import `checks`, so the
   check passes the error through `Printable` as it does every error of `Run`. The final file is
   `<dir>/<name>@<version>/<toolchain>-<GOOS>-<GOARCH>/<name>`, with `.exe` on Windows, the host's
   `runtime.GOOS` and `runtime.GOARCH` (G3). When `os.Stat` finds a regular file there, it is
   returned and nothing runs.
3. Else the final folder is made with `os.MkdirAll` and mode 0700, and every entry of it whose name
   begins `build-`, that is a folder, and whose modification time is more than one hour before the
   present, is removed with `os.RemoveAll`; an error of that removal is ignored.
4. `os.MkdirTemp(<final folder>, "build-*")` gives the build folder, removed at the end in every
   case.
5. The Go command runs as `Go{Dir: <final folder>, Toolchain: <build toolchain>, Env: <g.Env without
   any GOBIN entry, then GOBIN=<build folder>>, Exec: g.Exec}.OnHost(ctx, false, "install",
   t.Package+"@"+t.Version)`: the variables every mode sets, the host's `GOOS` and `GOARCH`,
   `CGO_ENABLED=0`, `GOAMD64=v1`, `GOARM64=v8.0`, and `GOBIN` (14, point 22; G2). No `-trimpath`
   (W2).
6. On exit code 0 the file `<build folder>/<path.Base(t.Package)>` (with `.exe` on Windows) is
   renamed to the final file through the package variable `rename`, which is `os.Rename` and which
   the tests replace. When the rename fails and a regular file is now at the final name, that file is
   returned (another run won, or on Windows the file is in use; G4). There is no lock.

The build these rules give was tried once per tool under each toolchain (H8, point 5): the final
folder made with mode 0700, a `build-*` folder in it, `go install` with the fixed variables, then a
rename; exit code 0, the final folder holds the tool alone. Rule 2's refusal, rule 3's removal of
old folders and rule 6's lost rename were not tried with the tools; their tests use fakes.

Errors, each `failure`'s form, first line then the Go command's printed lines or the system's
error with two spaces before each:
`<name> <version> could not be built with <toolchain>` (the folder cannot be made, `go install` does
not exit 0, or its file is missing), and `<name> <version> could not be put in place` (the rename
failed and no final file exists).

- [ ] **Step 1: Write the failing tests** in `internal/tools/pinned_test.go`

```go
// golangci and vuln are the ledger's two tools (Task 1).
var (
	golangci = ledger.Tool{Name: "golangci-lint", Module: "github.com/golangci/golangci-lint/v2", Package: "github.com/golangci/golangci-lint/v2/cmd/golangci-lint", Version: "v2.15.0", Toolchain: "go1.26.0"}
	vuln     = ledger.Tool{Name: "govulncheck", Module: "golang.org/x/vuln", Package: "golang.org/x/vuln/cmd/govulncheck", Version: "v1.10.0", Toolchain: "go1.26.0"}
)

// exe is the suffix of an executable on this host.
func exe() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

// installer is a fake Go command that writes nothing and answers every call with code and stderr.
func installer(calls *[]call, code int, stderr string) ExecFunc {
	return fake(calls, func([]string) Output {
		return Output{Code: code, Stderr: stderr}
	})
}

func TestBuildRunsGoInstallWithTheFixedSettings(t *testing.T) {
	dir := t.TempDir()
	var calls []call
	exec := func(ctx context.Context, d string, env []string, argv []string) Output {
		calls = append(calls, call{dir: d, env: slices.Clone(env), argv: slices.Clone(argv)})
		gobin, _ := lookup(env, "GOBIN")
		_ = os.WriteFile(filepath.Join(gobin, "golangci-lint"+exe()), []byte("built"), 0o755)
		return Output{}
	}
	g := Go{Dir: "/m", Toolchain: "go1.27.3", Env: []string{"PATH=/bin", "GOBIN=/elsewhere", "GOOS=windows", "CGO_ENABLED=1"}, Exec: exec}
	path, err := Build(context.Background(), g, dir, golangci)
	if err != nil {
		t.Fatal(err)
	}
	final := filepath.Join(dir, "golangci-lint@v2.15.0", "go1.27.3-"+runtime.GOOS+"-"+runtime.GOARCH)
	if path != filepath.Join(final, "golangci-lint"+exe()) {
		t.Errorf("path %s", path)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "built" {
		t.Errorf("the final file: %q, %v", b, err)
	}
	if len(calls) != 1 || calls[0].dir != final || !slices.Equal(calls[0].argv, []string{"go", "install", "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0"}) {
		t.Fatalf("Build ran %v", calls)
	}
	want := map[string]string{"GOTOOLCHAIN": "go1.27.3", "GOOS": runtime.GOOS, "GOARCH": runtime.GOARCH, "CGO_ENABLED": "0",
		"GOAMD64": "v1", "GOARM64": "v8.0", "GOWORK": "off", "GOFLAGS": "-buildvcs=false", "PATH": "/bin"}
	for k, v := range want {
		if got, n := lookup(calls[0].env, k); got != v || n != 1 {
			t.Errorf("%s = %q in %d entries, want %q in 1", k, got, n, v)
		}
	}
	if gobin, n := lookup(calls[0].env, "GOBIN"); n != 1 || filepath.Dir(gobin) != final || !strings.HasPrefix(filepath.Base(gobin), "build-") {
		t.Errorf("GOBIN = %q in %d entries", gobin, n)
	}
	entries, _ := os.ReadDir(final)
	if len(entries) != 1 {
		t.Errorf("the final folder holds %v, want the tool alone", entries)
	}
	if runtime.GOOS != "windows" {
		if fi, err := os.Stat(final); err != nil || fi.Mode().Perm() != 0o700 {
			t.Errorf("the final folder's mode: %v, %v", fi.Mode(), err)
		}
	}
}

func TestTheBuildToolchainIsTheLaterOne(t *testing.T) {
	for _, tt := range []struct{ module, tool, want string }{
		{"go1.27.3", "go1.26.0", "go1.27.3"}, {"go1.26.0", "go1.27.4", "go1.27.4"},
	} {
		var calls []call
		tool := golangci
		tool.Toolchain = tt.tool
		g := Go{Dir: "/m", Toolchain: tt.module, Exec: installer(&calls, 1, "go: no\n")}
		_, err := Build(context.Background(), g, t.TempDir(), tool)
		if got, _ := lookup(calls[0].env, "GOTOOLCHAIN"); got != tt.want || err == nil ||
			!strings.HasPrefix(err.Error(), "golangci-lint v2.15.0 could not be built with "+tt.want+"\n  go: no") {
			t.Errorf("module %s, tool %s: GOTOOLCHAIN %q, err %v", tt.module, tt.tool, got, err)
		}
	}
}

func TestAToolThatIsBuiltIsUsedAsItIs(t *testing.T) {
	dir := t.TempDir()
	final := filepath.Join(dir, "govulncheck@v1.10.0", "go1.27.3-"+runtime.GOOS+"-"+runtime.GOARCH)
	if err := os.MkdirAll(final, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(final, "govulncheck"+exe()), []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	var calls []call
	path, err := Build(context.Background(), Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, nil)}, dir, vuln)
	if err != nil || len(calls) != 0 || path != filepath.Join(final, "govulncheck"+exe()) {
		t.Fatalf("path %s, err %v, calls %v", path, err, calls)
	}
}

func TestAFailedBuildLeavesNoFile(t *testing.T) {
	dir := t.TempDir()
	var calls []call
	g := Go{Dir: "/m", Toolchain: "go1.27.3", Exec: installer(&calls, 1,
		"go: github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0: loading deprecation for github.com/golangci/golangci-lint/v2: module lookup disabled by GOPROXY=off\n")}
	_, err := Build(context.Background(), g, dir, golangci)
	want := "golangci-lint v2.15.0 could not be built with go1.27.3\n  go: github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0: loading deprecation"
	if err == nil || !strings.HasPrefix(err.Error(), want) {
		t.Fatalf("err %v", err)
	}
	final := filepath.Join(dir, "golangci-lint@v2.15.0", "go1.27.3-"+runtime.GOOS+"-"+runtime.GOARCH)
	if entries, _ := os.ReadDir(final); len(entries) != 0 {
		t.Errorf("the final folder holds %v after a failed build", entries)
	}
}

func TestOldBuildFoldersAreRemoved(t *testing.T) {
	dir := t.TempDir()
	final := filepath.Join(dir, "golangci-lint@v2.15.0", "go1.27.3-"+runtime.GOOS+"-"+runtime.GOARCH)
	for _, name := range []string{"build-old", "build-new"} {
		if err := os.MkdirAll(filepath.Join(final, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	old := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(filepath.Join(final, "build-old"), old, old); err != nil {
		t.Fatal(err)
	}
	var calls []call
	_, _ = Build(context.Background(), Go{Dir: "/m", Toolchain: "go1.27.3", Exec: installer(&calls, 1, "")}, dir, golangci)
	if _, err := os.Stat(filepath.Join(final, "build-old")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("build-old is still there: %v", err)
	}
	if _, err := os.Stat(filepath.Join(final, "build-new")); err != nil {
		t.Errorf("build-new, younger than an hour, was removed: %v", err)
	}
}

// TestALostRenameUsesTheFileThatWon: when the rename fails and another run's file is at the final
// name, that file is the result (G4).
func TestALostRenameUsesTheFileThatWon(t *testing.T) {
	defer func(r func(string, string) error) { rename = r }(rename)
	rename = func(_, to string) error {
		if err := os.WriteFile(to, []byte("the other run's"), 0o755); err != nil {
			t.Fatal(err)
		}
		return errors.New("rename: access is denied")
	}
	dir := t.TempDir()
	exec := func(_ context.Context, _ string, env []string, _ []string) Output {
		gobin, _ := lookup(env, "GOBIN")
		_ = os.WriteFile(filepath.Join(gobin, "govulncheck"+exe()), []byte("mine"), 0o755)
		return Output{}
	}
	path, err := Build(context.Background(), Go{Dir: "/m", Toolchain: "go1.27.3", Exec: exec}, dir, vuln)
	if b, _ := os.ReadFile(path); err != nil || string(b) != "the other run's" {
		t.Fatalf("path %s holds %q, err %v", path, b, err)
	}
	rename = func(string, string) error { return errors.New("rename: no space left on device") }
	_, err = Build(context.Background(), Go{Dir: "/m", Toolchain: "go1.26.0", Exec: exec}, dir, vuln)
	if err == nil || !strings.HasPrefix(err.Error(), "govulncheck v1.10.0 could not be put in place\n  rename: no space left on device") {
		t.Fatalf("err %v", err)
	}
}

// TestBuildRefusesARelativeFolder: a tools' folder that is not absolute is refused, and nothing is
// made in the working folder (J34).
func TestBuildRefusesARelativeFolder(t *testing.T) {
	var calls []call
	_, err := Build(context.Background(), Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, nil)}, "tools", golangci)
	if err == nil || err.Error() != `golangci-lint could not be had: the tools' folder "tools" is not an absolute path` || len(calls) != 0 {
		t.Fatalf("err %v, calls %v", err, calls)
	}
	if _, err := os.Stat("tools"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Build made the folder tools in the working folder: %v", err)
	}
}

// TestAFolderThatCannotBeMade: the tool's folder under a file cannot be made; go install does not
// run.
func TestAFolderThatCannotBeMade(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	var calls []call
	_, err := Build(context.Background(), Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, nil)}, file, golangci)
	if err == nil || !strings.HasPrefix(err.Error(), "golangci-lint v2.15.0 could not be built with go1.27.3\n  ") || len(calls) != 0 {
		t.Fatalf("err %v, calls %v", err, calls)
	}
}
```

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/tools/`
Expected: FAIL: `undefined: Build`.

- [ ] **Step 3: Implement `Build`** in `internal/tools/pinned.go`, with its interface comment from the
  Interfaces block and the rules above

The package comment of `internal/tools/gocmd.go` becomes: "Package tools runs programs for
gofloor: the Go command under one exact toolchain, in the environment a check needs, and the pinned
tools that it builds with the Go command; it tells an exit code apart from a program that could not
start or a tool that could not be had."

- [ ] **Step 4: Run the whole suite in its three forms**

Expected: as in Task 1.

- [ ] **Step 5: Commit**

Message file: `Build a pinned tool beside its final name and rename it into place`, a blank line,
then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| No build toolchain for the two names | aggregate | one more cause of "could not be had", which the checks print (G7) | - |
| A tools' folder that is not absolute | aggregate | the same handler; nothing is made (J34) | `TestBuildRefusesARelativeFolder` |
| The tool's folder cannot be made | aggregate | the same handler, with the system's error | `TestAFolderThatCannotBeMade` |
| go install exits other than 0, or leaves no file | aggregate | the same handler, with the Go command's output | `TestAFailedBuildLeavesNoFile` |
| The rename fails | mask | another run's file at the final name is used (G4) | `TestALostRenameUsesTheFileThatWon` |
| The rename fails and no final file exists | aggregate | the same handler | `TestALostRenameUsesTheFileThatWon` |
| An old build-* folder that cannot be removed | mask | ignored; a later build tries again | none: not provoked in a way that holds on the three systems |

Handlers callers must write: 1 (a tool that could not be had)
```

```
git add internal/tools/pinned.go internal/tools/pinned_test.go internal/tools/gocmd.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 4: How a pinned tool runs

**Files:**
- Modify: `internal/tools/pinned.go` (`Pinned`, `Pinned.Run`, `Pinned.Folder`)
- Test: `internal/tools/pinned_test.go`

**Interfaces:**
- Consumes: Task 3's `Build`; plan 1's `Go`, `Go.Plain`, `Go.env`.
- Produces: `type Pinned struct { Dir string; Err error }`
  The pinned tools of one run. Dir is the tools' folder in gofloor's cache
  folder, an absolute path; with Err set, Dir is empty and Err says why there
  is none (G6). Run and Build refuse a Dir that is not absolute.
- Produces: `func (p Pinned) Run(ctx context.Context, g Go, t ledger.Tool, args ...string) (Output, error)`
  Runs tool t with args in g's folder, building it first when it is not
  there. The tool reads g's module as analysis does, under the module's
  toolchain. A nil error means the tool ran, and Output holds what it gave
  whatever its exit code; the error says why the tool could not be had.
- Produces: `func (p Pinned) Folder(g Go, t ledger.Tool) string`
  The folder that holds t as built for g's module; removing it makes the next
  run build t again (G7). Empty when the toolchains do not compare.

The environment of a tool's run (G5), built from `g.env("GOOS=linux", "GOARCH=amd64",
"GOAMD64=v1", "CGO_ENABLED=0")`, which is `Analyse`'s:

1. `PATH` is `<GOROOT>/bin`, the list separator, then the `PATH` that `g.Env` holds (its last entry
   of that name, compared without case on Windows), or `<GOROOT>/bin` alone when it holds none.
   `<GOROOT>` is the one line that `g.Plain(ctx, "env", "GOROOT")` prints, with exit code 0, made
   absolute; anything else is the error
   `<name> could not be run: the toolchain <toolchain> gave no folder of its own` with the printed
   lines (`failure`'s form).
2. `GOPACKAGESDRIVER=off`; no `GOVERSION` (H5, "Other findings" and section 8).
3. For the tool named `golangci-lint`: `GOLANGCI_LINT_CACHE=<Folder>/cache`; no
   `GOLANGCI_DIFF_PROCESSOR_PATCH`, no `GOLANGCI_LINT_CACHEPROG` (H2, items 5, 9 and 10).
4. Every other variable passes through, and each variable gofloor sets appears once.

The tool runs as `g.exec()(ctx, g.Dir, <environment>, append([]string{<file>}, args...))`. With
`p.Err` set, `Run` runs nothing and returns
`<name> could not be had: gofloor has no cache folder: <p.Err>`. Else with a `p.Dir` that is not
absolute, the zero `Pinned` among them, `Run` runs nothing and returns Task 3's refusal,
`<name> could not be had: the tools' folder "<dir>" is not an absolute path` (J34).

- [ ] **Step 1: Write the failing tests** in `internal/tools/pinned_test.go`

```go
// placeTool writes an empty file where p keeps t for g, so that Run builds nothing.
func placeTool(t *testing.T, p Pinned, g Go, tool ledger.Tool) string {
	t.Helper()
	path := filepath.Join(p.Folder(g, tool), tool.Name+exe())
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// goroot answers go env GOROOT with root and gives every other call reply.
func goroot(calls *[]call, root string, reply Output) ExecFunc {
	return fake(calls, func(argv []string) Output {
		if slices.Equal(argv, []string{"go", "env", "GOROOT"}) {
			return Output{Stdout: root + "\n"}
		}
		return reply
	})
}

func TestTheToolsEnvironment(t *testing.T) {
	root := filepath.Join(t.TempDir(), "goroot")
	p := Pinned{Dir: t.TempDir()}
	base := []string{"PATH=/bin" + string(os.PathListSeparator) + "/usr/bin", "GOVERSION=go1.20.0", "GOPACKAGESDRIVER=/x/driver",
		"GOLANGCI_DIFF_PROCESSOR_PATCH=p", "GOLANGCI_LINT_CACHEPROG=prog", "GOLANGCI_LINT_CACHE=/elsewhere",
		"GOOS=windows", "CGO_ENABLED=1", "HTTPS_PROXY=http://proxy.example:3128"}
	for _, tool := range []ledger.Tool{golangci, vuln} {
		var calls []call
		g := Go{Dir: "/m", Toolchain: "go1.27.3", Env: base, Exec: goroot(&calls, root, Output{Code: 3, Stderr: "boom\n"})}
		file := placeTool(t, p, g, tool)
		out, err := p.Run(context.Background(), g, tool, "run", "./...")
		if err != nil || out.Code != 3 || out.Stderr != "boom\n" {
			t.Fatalf("%s: %+v, %v", tool.Name, out, err)
		}
		run := calls[len(calls)-1]
		if run.dir != "/m" || !slices.Equal(run.argv, []string{file, "run", "./..."}) {
			t.Errorf("%s ran %v in %s", tool.Name, run.argv, run.dir)
		}
		want := map[string]string{"PATH": filepath.Join(root, "bin") + string(os.PathListSeparator) + "/bin" + string(os.PathListSeparator) + "/usr/bin",
			"GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0", "GOTOOLCHAIN": "go1.27.3",
			"GOPACKAGESDRIVER": "off", "HTTPS_PROXY": "http://proxy.example:3128"}
		if tool.Name == "golangci-lint" {
			want["GOLANGCI_LINT_CACHE"] = filepath.Join(p.Folder(g, tool), "cache")
		} else {
			want["GOLANGCI_LINT_CACHE"] = "/elsewhere"
			want["GOLANGCI_DIFF_PROCESSOR_PATCH"] = "p"
		}
		for k, v := range want {
			if got, n := lookup(run.env, k); got != v || n != 1 {
				t.Errorf("%s: %s = %q in %d entries, want %q in 1", tool.Name, k, got, n, v)
			}
		}
		absent := []string{"GOVERSION"}
		if tool.Name == "golangci-lint" {
			absent = append(absent, "GOLANGCI_DIFF_PROCESSOR_PATCH", "GOLANGCI_LINT_CACHEPROG")
		}
		for _, k := range absent {
			if _, n := lookup(run.env, k); n != 0 {
				t.Errorf("%s: %s is still set", tool.Name, k)
			}
		}
	}
}

// TestTheToolsPATHBeginsWithTheModulesToolchain is Review Focus 2: the bin folder comes from go env
// GOROOT run under the module's own toolchain, so that go/packages finds that go first (H5, section
// 5; G5).
func TestTheToolsPATHBeginsWithTheModulesToolchain(t *testing.T) {
	var calls []call
	g := Go{Dir: "/m", Toolchain: "go1.26.0", Env: []string{"PATH=/host/go/bin"}, Exec: fake(&calls, func(argv []string) Output {
		if argv[0] == "go" {
			return Output{Stdout: "/cache/golang.org/toolchain@v0.0.1-go1.26.0.linux-amd64\n"}
		}
		return Output{}
	})}
	p := Pinned{Dir: t.TempDir()}
	placeTool(t, p, g, vuln)
	if _, err := p.Run(context.Background(), g, vuln, "-version"); err != nil {
		t.Fatal(err)
	}
	if tc, _ := lookup(calls[0].env, "GOTOOLCHAIN"); tc != "go1.26.0" || calls[0].dir != "/m" {
		t.Errorf("go env GOROOT ran under %q in %s", tc, calls[0].dir)
	}
	path, _ := lookup(calls[1].env, "PATH")
	if want := filepath.Join("/cache/golang.org/toolchain@v0.0.1-go1.26.0.linux-amd64", "bin") + string(os.PathListSeparator) + "/host/go/bin"; path != want {
		t.Errorf("PATH = %q, want %q", path, want)
	}
}

func TestRunWithNoCacheFolder(t *testing.T) {
	var calls []call
	p := Pinned{Err: errors.New("neither $XDG_CACHE_HOME nor $HOME are defined")}
	_, err := p.Run(context.Background(), Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, nil)}, golangci, "run")
	if err == nil || err.Error() != "golangci-lint could not be had: gofloor has no cache folder: neither $XDG_CACHE_HOME nor $HOME are defined" || len(calls) != 0 {
		t.Fatalf("err %v, calls %v", err, calls)
	}
}

// TestRunWithAZeroPinned: the zero Pinned has no folder, so Run refuses it and runs and builds
// nothing (J34).
func TestRunWithAZeroPinned(t *testing.T) {
	var calls []call
	_, err := Pinned{}.Run(context.Background(), Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, nil)}, vuln, "-version")
	if err == nil || err.Error() != `govulncheck could not be had: the tools' folder "" is not an absolute path` || len(calls) != 0 {
		t.Fatalf("err %v, calls %v", err, calls)
	}
}

func TestRunWhenTheToolchainGivesNoFolder(t *testing.T) {
	var calls []call
	g := Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, func([]string) Output {
		return Output{Code: 1, Stderr: "go: download go1.27.3 for linux/amd64: toolchain not available\n"}
	})}
	p := Pinned{Dir: t.TempDir()}
	placeTool(t, p, g, vuln)
	_, err := p.Run(context.Background(), g, vuln, "-version")
	if err == nil || !strings.HasPrefix(err.Error(), "govulncheck could not be run: the toolchain go1.27.3 gave no folder of its own\n  go: download") || len(calls) != 1 {
		t.Fatalf("err %v, calls %v", err, calls)
	}
}

func TestRunBuildsAToolThatIsMissing(t *testing.T) {
	var calls []call
	g := Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, func([]string) Output { return Output{Code: 1, Stderr: "go: offline\n"} })}
	_, err := Pinned{Dir: t.TempDir()}.Run(context.Background(), g, golangci, "run")
	if err == nil || !strings.HasPrefix(err.Error(), "golangci-lint v2.15.0 could not be built with go1.27.3\n  go: offline") ||
		!slices.Equal(calls[0].argv, []string{"go", "install", "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0"}) {
		t.Fatalf("err %v, calls %v", err, calls)
	}
}
```

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/tools/`
Expected: FAIL: `undefined: Pinned`.

- [ ] **Step 3: Implement `Pinned`, `Run` and `Folder`**, with the interface comments from the
  Interfaces block and the rules above

`Folder` and `Build` share one unexported function that gives the final folder, so the two cannot
disagree.

- [ ] **Step 4: Run the whole suite in its three forms**

Expected: as in Task 1.

- [ ] **Step 5: Commit**

Message file: `Run a pinned tool for one module, with that module's toolchain first on PATH`, a blank
line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| No cache folder (Pinned.Err) | aggregate | "could not be had", the one handler lint and vulnerabilities write (G6) | `TestRunWithNoCacheFolder` |
| A Dir that is not absolute, the zero Pinned among them | aggregate | the same handler; nothing runs or is made (J34) | `TestRunWithAZeroPinned` |
| go env GOROOT does not give one folder | aggregate | the same handler | `TestRunWhenTheToolchainGivesNoFolder` |
| The tool is missing and its build fails | aggregate | the same handler, Build's text | `TestRunBuildsAToolThatIsMissing` |
| The tool's exit code | expose | Output, as for the Go command; the check reads it (5, rule 10) | `TestTheToolsEnvironment` |

Handlers callers must write: 1 (a tool that could not be had)
```

```
git add internal/tools/pinned.go internal/tools/pinned_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 5: The harness's tools, the real builds, and the tests of 8, mechanic 2 and of 9.2

**Files:**
- Create: `internal/floortest/tools.go` (`ToolProxy`, `Tools`, `RunTests`, `FetchHint`)
- Create: `internal/tools/main_test.go` (package `tools_test`: `TestMain`, the stand-in `go`,
  `builtTools`)
- Create: `internal/tools/real_test.go` (package `tools_test`)
- Test: `internal/floortest/floortest_test.go`

**Interfaces:**
- Consumes: Tasks 1 to 4; plan 1's `floortest.Toolchain`, `Env`, `WriteModule`; plan 2's
  `linkToolchain`.
- Produces: `func ToolProxy(t testing.TB) []string`
  NAME=value entries for Env that let a Go command build gofloor's pinned
  tools with no network: GOPROXY names the download folder of the machine's
  module cache as one file proxy (T1c), and when the toolchain under test is
  not the running Go, PATH begins with a link to it, as ModuleProxy's does.
- Produces: `func Tools(t testing.TB, build func(dir string, env []string) error) string`
  A folder holding the pinned tools for the toolchain under test, made and
  filled by build once for the test process, with Env and ToolProxy's
  variables; later calls return it. A failed build fails each caller with its
  error and FetchHint (G9). RunTests removes the folder at the end; in a test
  process whose TestMain did not call RunTests, Tools fails each caller.
- Produces: `func RunTests(m *testing.M) int`
  Runs m's tests, then removes the folder Tools made, and returns the exit code
  for os.Exit. A package that calls Tools calls it from its TestMain; Tools
  fails a test that runs without it.
- Produces: `const FetchHint string`
  The two commands that fetch the pinned tools' modules into the machine's
  module cache, with a network (not tried; G9). A second copy of the ledger's
  pins, kept because floortest imports nothing of gofloor.

`FetchHint` is exactly:

```
The machine's module cache may lack a module of the pinned tools. With a network, these commands fetch them:
  go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 version
  go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 -version
```

`RunTests` sets a package variable of `floortest` before it runs the tests. `Tools` does, in order:

1. When that variable is not set, it calls `t.Fatalf` with a text that names `RunTests`:
   `floortest.Tools needs floortest.RunTests in the package's TestMain, which removes the tools' folder`.
   Without it, each test process would leave about 60 MB in the temporary folder, in silence.
2. It computes `Env(t, ToolProxy(t)...)` before the once, so that a skip or a failure of those
   helpers (`linkToolchain` can skip) happens in the caller's own test, never inside the once.
3. Behind a `sync.Once` it makes its folder with `os.MkdirTemp("", "gofloor-tools-")` (not
   `t.TempDir`, which ends with the first test), calls `build(dir, env)`, and records the build's
   error and the folder.
4. Every call that finds an error recorded, or no folder, calls `t.Fatalf` with
   `"the pinned tools could not be built for %s with no network: %v\n%s"`, `Toolchain(t)`, the error
   and `FetchHint`; else it returns the folder.

Cost, measured: about 10 s of wall time (98 CPU seconds) for golangci-lint the first time a
toolchain builds it on a machine, and under 1 s for each test process after that while Go's build
cache holds it (T1; T1b).

The stand-in `go` (G54): `TestMain` in `internal/tools/main_test.go` checks, before anything else,
whether `FLOOR_TEST_STANDIN_LOG` is set and the base name of `os.Args[0]`, without `.exe`, is `go`.
If so, the test binary is the stand-in: it appends one line to the file that variable names,
`GOSECGOVERSION=<value>` or `GOSECGOVERSION unset`, then runs the program that
`FLOOR_TEST_REAL_GO` names with `os.Args[1:]`, the same environment and the same standard streams,
and exits with its exit code. Otherwise `TestMain` returns `os.Exit(floortest.RunTests(m))`. These
two variables are seams of this test only. Tried (H8, points 6 and 8): such a stand-in, linked from
`os.Executable()` first on `PATH`, records `GOSECGOVERSION unset` once and then the target on every
later call, with `errcheck` alone enabled, under both toolchains.

- [ ] **Step 1: Write the failing tests**

In `internal/floortest/floortest_test.go`:

```go
func TestToolProxy(t *testing.T) {
	values := map[string]string{}
	for _, kv := range ToolProxy(t) {
		name, value, _ := strings.Cut(kv, "=")
		values[name] = value
	}
	u, err := url.Parse(values["GOPROXY"])
	if err != nil || u.Scheme != "file" || !strings.HasSuffix(u.Path, "/cache/download") {
		t.Fatalf("GOPROXY = %q, %v", values["GOPROXY"], err)
	}
	if _, ok := values["GOSUMDB"]; ok {
		t.Error("ToolProxy sets GOSUMDB; the default works with the machine's module cache (T1c)")
	}
}

// fatalRecorder records the message of Fatalf and ends its goroutine, as Fatalf does.
type fatalRecorder struct {
	testing.TB
	msg string
}

func (f *fatalRecorder) Fatalf(format string, args ...any) {
	f.msg = fmt.Sprintf(format, args...)
	runtime.Goexit()
}

// TestToolsNeedsRunTests: floortest's own tests have no TestMain, so RunTests has not run, and Tools
// fails its caller, naming RunTests, before it builds anything.
func TestToolsNeedsRunTests(t *testing.T) {
	rec := &fatalRecorder{TB: t}
	built := false
	done := make(chan struct{})
	go func() {
		defer close(done)
		Tools(rec, func(string, []string) error { built = true; return nil })
	}()
	<-done
	if built || !strings.Contains(rec.msg, "RunTests") {
		t.Fatalf("built %v, message %q", built, rec.msg)
	}
}
```

`floortest`'s own test package must keep having no `TestMain`, so that this test runs in a process
where `RunTests` has not set the variable; no second test process is needed.

In `internal/tools/main_test.go`, beside `TestMain`:

```go
// builtTools gives the folder of the pinned tools for the toolchain under test, built once.
func builtTools(t *testing.T) string {
	t.Helper()
	return floortest.Tools(t, func(dir string, env []string) error {
		for _, tool := range ledger.Embedded().Tools {
			g := tools.Go{Dir: dir, Toolchain: floortest.Toolchain(t), Env: env}
			if _, err := tools.Build(context.Background(), g, dir, tool); err != nil {
				return err
			}
		}
		return nil
	})
}

// moduleGo gives the Go command of a new module whose go.mod names the toolchain under test as
// floortest.Fixture writes it.
func moduleGo(t *testing.T, env []string) tools.Go {
	t.Helper()
	tc := floortest.Toolchain(t)
	goLine := "go 1.26.0\n"
	if tc != "go1.26.0" {
		goLine += "\ntoolchain " + tc + "\n"
	}
	dir := floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/m\n\n" + goLine, "main.go": "package main\n\nfunc main() {}\n"})
	return tools.Go{Dir: dir, Toolchain: tc, Env: env}
}
```

In `internal/tools/real_test.go`:

```go
// TestBothToolsBuildAndRun: built with no network under the toolchain under test, each tool runs;
// golangci-lint names the Go that built it, and debug/buildinfo.ReadFile of each tool's file gives
// GoVersion equal to the toolchain under test (T1; H8, finding 7: govulncheck's Go: line names the
// Go on its PATH).
func TestBothToolsBuildAndRun(t *testing.T) {
	tc := floortest.Toolchain(t)
	p := tools.Pinned{Dir: builtTools(t)}
	l := ledger.Embedded()
	golangci, _ := l.Tool("golangci-lint")
	vuln, _ := l.Tool("govulncheck")
	g := moduleGo(t, floortest.Env(t))
	out, err := p.Run(context.Background(), g, golangci, "version")
	if err != nil || out.Code != 0 || !strings.Contains(out.Stdout, "golangci-lint has version 2.15.0 built with "+tc) {
		t.Errorf("golangci-lint version: %+v, %v", out, err)
	}
	out, err = p.Run(context.Background(), g, vuln, "-version")
	if err != nil || out.Code != 0 || !strings.Contains(out.Stdout, "Scanner: govulncheck@v1.10.0") {
		t.Errorf("govulncheck -version: %+v, %v", out, err)
	}
	for _, tool := range []ledger.Tool{golangci, vuln} {
		file := filepath.Join(p.Folder(g, tool), tool.Name+exe())
		if bi, err := buildinfo.ReadFile(file); err != nil || bi.GoVersion != tc {
			t.Errorf("%s: built with %+v, %v; want %s", tool.Name, bi, err, tc)
		}
	}
}

// TestABuildWithNoProxyFails: with GOPROXY=off a tool that is not built cannot be had, though its
// modules are cached: go install asks whether the module is deprecated (T1c). This is the case that
// G7 names.
func TestABuildWithNoProxyFails(t *testing.T) {
	golangci, _ := ledger.Embedded().Tool("golangci-lint")
	g := moduleGo(t, floortest.Env(t))
	_, err := tools.Build(context.Background(), g, t.TempDir(), golangci)
	if err == nil || !strings.Contains(err.Error(), "module lookup disabled by GOPROXY=off") {
		t.Fatalf("err %v", err)
	}
}

// TestEachToolsToolchainIsItsModuleFilesGoLine is the test of 9.2: a row's toolchain is the go line
// of its tool's module file (H6, item 9; G55).
func TestEachToolsToolchainIsItsModuleFilesGoLine(t *testing.T) {
	for _, tool := range ledger.Embedded().Tools {
		g := tools.Go{Dir: t.TempDir(), Toolchain: floortest.Toolchain(t), Env: floortest.Env(t, floortest.ToolProxy(t)...)}
		out := g.Plain(context.Background(), "list", "-m", "-f", "{{.GoVersion}}", tool.Module+"@"+tool.Version)
		got, ok := repo.ToolchainOf(strings.TrimSpace(out.Stdout))
		if out.Code != 0 || !ok || got != tool.Toolchain {
			t.Errorf("%s: go list printed %+v; the ledger says %s", tool.Name, out, tool.Toolchain)
		}
	}
}

// TestGolangciLintsTargetIsTheToolchain is the test of 8, mechanic 2 (G54): for each go.mod form
// gofloor accepts and this machine can run, the target golangci-lint takes equals the toolchain
// gofloor sets. The target is seen as GOSECGOVERSION in the environment of the go commands
// golangci-lint starts after its first (H2, item 8), recorded by a stand-in go: this test binary,
// put first on PATH through a fake answer to go env GOROOT. The Go command's own choice is plan 1's
// TestChoiceMatchesTheGoCommand.
func TestGolangciLintsTargetIsTheToolchain(t *testing.T) {
	tc := floortest.Toolchain(t)
	p := tools.Pinned{Dir: builtTools(t)}
	golangci, _ := ledger.Embedded().Tool("golangci-lint")
	realRoot := tools.Go{Dir: t.TempDir(), Toolchain: tc, Env: floortest.Env(t)}.Plain(context.Background(), "env", "GOROOT")
	if realRoot.Code != 0 {
		t.Fatalf("go env GOROOT: %+v", realRoot)
	}
	realGo := filepath.Join(strings.TrimSpace(realRoot.Stdout), "bin", "go"+exe())
	fakeRoot := t.TempDir()
	standIn(t, filepath.Join(fakeRoot, "bin", "go"+exe())) // a link to, or on Windows a copy of, os.Executable()
	config := filepath.Join(t.TempDir(), "config.json")
	writeFile(t, config, `{"version":"2","run":{"allow-parallel-runners":true},"linters":{"default":"none","enable":["errcheck"]},"output":{"formats":{"json":{"path":"stdout"}},"show-stats":false}}`)
	minor, patch, _ := strings.Cut(strings.TrimPrefix(tc, "go1."), ".")
	goMods := []string{"module m\n\ngo " + strings.TrimPrefix(tc, "go") + "\n"}
	if tc != "go1.26.0" {
		goMods = append(goMods, "module m\n\ngo 1.26.0\n\ntoolchain "+tc+"\n")
	}
	if patch == "0" {
		goMods = append(goMods, "module m\n\ngo 1."+minor+"\n")
	}
	for _, goMod := range goMods {
		gm, err := repo.ParseGoMod([]byte(goMod))
		if err != nil {
			t.Fatal(err)
		}
		choice := repo.ChooseToolchain(gm, ledger.Embedded().SupportedGoReleases)
		log := filepath.Join(t.TempDir(), "log")
		dir := floortest.WriteModule(t, map[string]string{"go.mod": goMod, "main.go": "package main\n\nfunc main() {}\n"})
		g := tools.Go{Dir: dir, Toolchain: choice.Toolchain, Env: floortest.Env(t, "FLOOR_TEST_STANDIN_LOG="+log, "FLOOR_TEST_REAL_GO="+realGo),
			Exec: func(ctx context.Context, d string, env []string, argv []string) tools.Output {
				if slices.Equal(argv, []string{"go", "env", "GOROOT"}) {
					return tools.Output{Stdout: fakeRoot + "\n"}
				}
				return tools.RealExec(ctx, d, env, argv)
			}}
		out, err := p.Run(context.Background(), g, golangci, "run", "--config", config, "./...")
		if err != nil || out.Code != 0 {
			t.Fatalf("%q: golangci-lint run: %+v, %v", goMod, out, err)
		}
		var targets []string
		for _, line := range strings.Split(readFile(t, log), "\n") {
			if v, ok := strings.CutPrefix(line, "GOSECGOVERSION="); ok {
				targets = append(targets, v)
			}
		}
		if len(targets) == 0 {
			t.Fatalf("%q: no go command that golangci-lint started recorded a target; log:\n%s", goMod, readFile(t, log))
		}
		for _, v := range targets {
			if got, ok := repo.ToolchainOf(v); !ok || got != choice.Toolchain {
				t.Errorf("%q: golangci-lint's target %q, gofloor's toolchain %s", goMod, v, choice.Toolchain)
			}
		}
	}
}
```

`exe`, `standIn`, `writeFile` and `readFile` are small helpers of `main_test.go`: the executable
suffix; a symbolic link to `os.Executable()` (a copy on Windows, where a link may be refused); and
`os.WriteFile` and `os.ReadFile` that fail the test on an error.

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/floortest/ ./internal/tools/`
Expected: FAIL: `undefined: ToolProxy`.

- [ ] **Step 3: Implement**, with the interface comments from the Interfaces block

`ToolProxy` reads `GOMODCACHE` as `linkToolchain` does (`go env GOMODCACHE` with
`GOTOOLCHAIN=local`) and writes the file address as `ModuleProxy` does (`file:///C:/...` on
Windows). Its PATH entry reuses `linkToolchain`, which skips the test where the toolchain cannot be
linked (P11).

- [ ] **Step 4: Run the whole suite in its three forms**

Expected: as in Task 1. The first run on a machine builds golangci-lint for 10 s or more for each
toolchain; later runs take under a second for the build. Tried (H8, point 6): the build in both
forms, also in the second with the running Go's go1.27.3 and `FLOOR_TEST_TOOLCHAIN=go1.26.0`
through the link that `ToolProxy` puts on `PATH`, with the default `GOSUMDB`; both tools built
(golangci-lint in 9.3 to 9.4 s with the build cache cold for these paths) and nothing was written
into the module cache. If `Tools` fails there in the toolchain switch rather than for a missing
module, stop and report it to the controller as a Y item.

- [ ] **Step 5: Commit**

Message file: `Build the pinned tools once per test process, and test golangci-lint's target and each tool's go line`,
a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| The tools cannot be built with no network | crash | t.Fatalf with the error and FetchHint, never a skip (G9) | - |
| No go command recorded a target | crash | the test fails closed (H2, item 8) | `TestGolangciLintsTargetIsTheToolchain` |

Handlers callers must write: 0
```

```
git add internal/floortest/tools.go internal/floortest/floortest_test.go internal/tools/main_test.go internal/tools/real_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```
