# Tasks 3 to 6: what gofloor reads before any Go command runs

Read `README.md` first. Spec sections: 4.2 (the root module), 5 rules 3 to 7 and 11, 8 mechanic 2,
14 points 5, 11 and 18.

All four tasks add to the package `internal/repo`, which reads files only and imports nothing of
gofloor. Its tests build module trees with a helper, written in Task 3 in
`internal/repo/load_test.go` and reused; write its body:

```go
// writeTree writes files (slash path -> content) under a new temporary folder and returns it.
func writeTree(t *testing.T, files map[string]string) string
```

### Task 3: `go.mod` lines, modules and skipped folders

**Files:**
- Create: `internal/repo/gomod.go`
- Create: `internal/repo/load.go`
- Test: `internal/repo/gomod_test.go`, `internal/repo/load_test.go`

**Interfaces:**
- Consumes: nothing.
- Produces: `module internal/repo`
  What gofloor knows of the repository before any Go command runs: the root
  module and the modules below it, the folders it does not search, each
  module's toolchain, tag sets and seed, and the target and host platforms.
  Reads files only; runs nothing.
- Produces: `type GoMod struct { Module, Go, Toolchain string; Ignore []string }`
  The lines of a go.mod that gofloor reads, as written: Go such as "1.26.0",
  Toolchain such as "go1.27.3" or "default", each empty when its line is
  absent; Ignore holds each ignore path in file order.
- Produces: `func ParseGoMod(data []byte) (GoMod, error)`
  Reads the module, go, toolchain and ignore lines, single or in blocks, with
  comments, quoted values and CRLF; other lines are skipped. Errors: a repeated
  module, go or toolchain line; such a line without exactly one value; a block
  left open; a quote left open.
- Produces: `type Module struct { Path, Dir string; GoMod GoMod; GoModErr error; GoFiles []string; HasGoSum, HasFloorJSON bool }`
  One module gofloor checks. Path is the slash path from the root module's
  folder, "." for the root module. Dir is filepath.Abs of the folder; symbolic
  links are not resolved. GoFiles are the sorted slash paths, from Dir, of every
  .go file in its searched folders. GoModErr is why its go.mod could not be
  read; GoMod is then empty, so its ignore lines are not read and the folders
  they name are searched.
- Produces: `type Skip struct { Path string; Module bool; Why string }`
  A folder gofloor does not search, as the output lists it: Path from the root
  module's folder, whether it holds a go.mod, and why it is not searched, as a
  clause that follows "not checked; ".
- Produces: `type Repo struct { Modules []*Module; Skipped []Skip }`
  The modules to check, the root module first and then by Path, and the skipped
  folders to list, by Path.
- Produces: `func Load(dir string) (*Repo, error)`
  Finds the root module, the nearest folder at or above dir with a go.mod, and
  every module and skipped folder below it (5, rule 7). Errors: no go.mod at or
  above dir, or a folder that cannot be read. A go.mod that cannot be parsed is
  not an error here; its module carries GoModErr.

- [ ] **Step 1: Write the failing tests**

`internal/repo/gomod_test.go`:

```go
func TestParseGoMod(t *testing.T) {
	tests := []struct {
		name, in string
		want     GoMod
	}{
		{"canonical", "module example.com/m\n\ngo 1.26.0\n\ntoolchain go1.27.3\n",
			GoMod{Module: "example.com/m", Go: "1.26.0", Toolchain: "go1.27.3"}},
		{"written by hand",
			"module \"example.com/q\" // the path\r\n\r\n// a comment\r\ngo 1.27\r\nrequire (\r\n\texample.com/a v1.0.0 // indirect\r\n)\r\n" +
				"ignore (\r\n\t./gen\r\n\t`node_modules` // any depth\r\n)\r\nignore ./tmp\r\n",
			GoMod{Module: "example.com/q", Go: "1.27", Ignore: []string{"./gen", "node_modules", "./tmp"}}},
		{"default", "module m\ngo 1.26.0\ntoolchain default\n", GoMod{Module: "m", Go: "1.26.0", Toolchain: "default"}},
		{"forms judged later", "module m\ngo 1.27rc2\ntoolchain go1.27.3-custom\n",
			GoMod{Module: "m", Go: "1.27rc2", Toolchain: "go1.27.3-custom"}},
		{"no go line", "module m\n", GoMod{Module: "m"}},
	}
	for _, tt := range tests {
		got, err := ParseGoMod([]byte(tt.in))
		if err != nil || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: ParseGoMod = %+v, %v; want %+v", tt.name, got, err, tt.want)
		}
	}
	for _, bad := range []string{
		"module m\ngo 1.26.0\ngo 1.27.0\n",
		"module m\nignore (\n\t./a\n",
		"module \"example.com/m\n",
		"module m\ngo\n",
	} {
		if _, err := ParseGoMod([]byte(bad)); err == nil {
			t.Errorf("ParseGoMod(%q) gave no error", bad)
		}
	}
}
```

`internal/repo/load_test.go`:

```go
func TestLoad(t *testing.T) {
	root := writeTree(t, map[string]string{
		"go.mod":            "module example.com/root\n\ngo 1.26.0\n\nignore ./gen\n\nignore build\n",
		"go.sum":            "",
		"floor.json":        "{}",
		"main.go":           "package main\n",
		"_util.go":          "package main\n",
		"a/a.go":            "package a\n",
		"a/build/b.go":      "package build\n",
		"gen/gen.go":        "package gen\n",
		"_old/old.go":       "package old\n",
		"_old/inner/go.mod": "module example.com/inner\n\ngo 1.26.0\n",
		".git/HEAD":         "ref: refs/heads/main\n",
		".hidden/h.go":      "package hidden\n",
		"testdata/x.go":     "package x\n",
		"testdata/m/go.mod": "module example.com/m\n\ngo 1.26.0\n",
		"vendor/v/v.go":     "package v\n",
		"tools/go.mod":      "module example.com/root/tools\n\ngo 1.26.0\n\nignore ./skipme\n",
		"tools/tools.go":    "package tools\n",
		"tools/floor.json":  "{}",
		"tools/skipme/s.go": "package skipme\n",
		"empty/go.mod":      "module example.com/root/empty\n\ngo 1.26.0\n",
		"docs/notes.txt":    "notes\n",
	})
	r, err := Load(filepath.Join(root, "a"))
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, m := range r.Modules {
		paths = append(paths, m.Path)
	}
	if want := []string{".", "empty", "tools"}; !slices.Equal(paths, want) {
		t.Fatalf("module paths = %v, want %v", paths, want)
	}
	rm, em, tm := r.Modules[0], r.Modules[1], r.Modules[2]
	if rm.Dir != root || !rm.HasGoSum || !rm.HasFloorJSON {
		t.Errorf("root module = %+v", rm)
	}
	if want := []string{"_util.go", "a/a.go", "main.go"}; !slices.Equal(rm.GoFiles, want) {
		t.Errorf("root GoFiles = %v, want %v", rm.GoFiles, want)
	}
	if !slices.Equal(tm.GoFiles, []string{"tools.go"}) || !tm.HasFloorJSON || tm.HasGoSum {
		t.Errorf("tools module = %+v", tm)
	}
	if len(em.GoFiles) != 0 {
		t.Errorf("empty module GoFiles = %v", em.GoFiles)
	}
	want := []Skip{
		{".hidden", false, "the folder's name begins with a dot"},
		{"_old", false, "the folder's name begins with an underscore"},
		{"_old/inner", true, "it is inside _old, which is not searched"},
		{"a/build", false, "an ignore line in go.mod names it"},
		{"gen", false, "an ignore line in go.mod names it"},
		{"testdata/m", true, "it is inside testdata, which is not searched"},
		{"tools/skipme", false, "an ignore line in tools/go.mod names it"},
	}
	if !reflect.DeepEqual(r.Skipped, want) {
		t.Errorf("Skipped =\n%v\nwant\n%v", r.Skipped, want)
	}
}

func TestLoadFromANestedModuleFolder(t *testing.T) {
	root := writeTree(t, map[string]string{
		"go.mod": "module example.com/root\n\ngo 1.26.0\n", "main.go": "package main\n",
		"tools/go.mod": "module example.com/root/tools\n\ngo 1.26.0\n", "tools/t.go": "package tools\n",
	})
	r, err := Load(filepath.Join(root, "tools"))
	if err != nil || len(r.Modules) != 1 || r.Modules[0].Dir != filepath.Join(root, "tools") || r.Modules[0].Path != "." {
		t.Fatalf("Load(tools) = %+v, %v; want the tools module alone as the root module", r, err)
	}
}

// skipIfGoModAbove skips t when a folder at or above dir holds a go.mod; write its body.
func skipIfGoModAbove(t *testing.T, dir string)

func TestLoadWithoutGoMod(t *testing.T) {
	dir := t.TempDir()
	skipIfGoModAbove(t, dir) // "a go.mod above the temporary folder (<path>) makes this case impossible here"
	_, err := Load(dir)
	if err == nil || !strings.Contains(err.Error(), "no go.mod in ") {
		t.Fatalf("Load in a folder with no go.mod above: %v", err)
	}
}

func TestLoadKeepsAModuleWhoseGoModCannotBeParsed(t *testing.T) {
	root := writeTree(t, map[string]string{
		"go.mod": "module example.com/root\n\ngo 1.26.0\n", "main.go": "package main\n",
		"bad/go.mod": "module example.com/root/bad\n\ngo 1.26.0\n\ngo 1.27.0\n", "bad/b.go": "package bad\n",
	})
	r, err := Load(root)
	if err != nil || len(r.Modules) != 2 || r.Modules[1].GoModErr == nil {
		t.Fatalf("Load = %+v, %v; want the bad module listed with GoModErr", r, err)
	}
}
```

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/repo/`
Expected: FAIL, `undefined: ParseGoMod`.

- [ ] **Step 3: Implement `ParseGoMod` in `internal/repo/gomod.go`**, with the interface comments
  from the Interfaces block

Split lines on `\n` and drop a final `\r`. Cut a line at `//` outside quotes. Tokens are separated
by spaces and tabs; a token that begins with `"` is read with `strconv.Unquote` up to its closing
quote, one that begins with a backquote up to the next backquote. `verb (` opens a block whose
lines belong to `verb` until a line `)`. Keep only `module`, `go`, `toolchain` and `ignore`; each of
the first three takes exactly one value.

- [ ] **Step 4: Implement `Load`, `Module`, `Skip`, `Repo` in `internal/repo/load.go`**, with the
  interface comments from the Interfaces block

The walk, which the signature does not determine:

```
Load(dir):
  root := nearest folder at or above dir that holds go.mod; none → "no go.mod in <dir> or any folder above it"
  walk(the root module, root)
walk(m, folder):                        // entries in name order; symbolic links are not followed
  a file *.go → m.GoFiles; go.sum or floor.json in m.Dir → HasGoSum, HasFloorJSON
  a folder e:
    why := the first of: name "testdata" → "the folder is named testdata"; name "vendor" →
           "the folder is named vendor"; name begins "." → "the folder's name begins with a dot";
           name begins "_" → "the folder's name begins with an underscore"; an ignore line of m
           matches e → "an ignore line in <m.Path>/go.mod names it" ("in go.mod" for the root)
    why != "" → skipped(e, why)
    e holds go.mod → a new module, Path from the root; walk(it, e)
    otherwise → walk(m, e)
skipped(F, why):
  every folder at or below F that holds go.mod → Skip{its path, true, why if it is F,
      else "it is inside <F's path>, which is not searched"}
  F holds no go.mod, why is not testdata or vendor, and F's tree holds a .go file outside those
      module folders → Skip{F's path, false, why}
```

An ignore line matches as `cmd/go/internal/search.IgnorePatterns.ShouldIgnore` does (go1.27.3):
take the folder's slash path from `m.Dir` with a leading and a trailing `/`; a line `./x` matches
when that path begins with `/x/`, and a line `x` when it contains `/x/`. Sort `Modules` (the root
first) and `Skipped` by path. `Load` reads every module's `go.mod` with `ParseGoMod`.

- [ ] **Step 5: Run the tests to see them pass**

Run: `go test ./internal/repo/`
Expected: `ok`.

- [ ] **Step 6: Commit**

```
git add internal/repo
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Find the root module, its nested modules and the folders the Go command skips"
```

### Task 4: Each module's toolchain and the two refusals

**Files:**
- Create: `internal/repo/toolchain.go`
- Test: `internal/repo/toolchain_test.go`

**Interfaces:**
- Consumes: `GoMod` (Task 3).
- Produces: `type Choice struct { Toolchain string; Refusals []string; Note string }`
  The toolchain gofloor sets for one module, such as "go1.27.3", or why it
  refuses the module. Refusals are full sentences, those of the first kind
  first; Toolchain is empty when there are any. Note is the summary line's text
  for a refused module.
- Produces: `func ChooseToolchain(gm GoMod, supported []string) Choice`
  The newer of the toolchain line and the go line, "go 1.N" meaning go1.N.0
  (8, mechanic 2), unless the module is refused: for a release not in supported
  (first kind), or for a toolchain line older than the go line or reading
  "default" (second kind). Never runs the Go command.

- [ ] **Step 1: Write the failing test in `internal/repo/toolchain_test.go`**

```go
func TestChooseToolchain(t *testing.T) {
	sup := []string{"1.26", "1.27"}
	const tail = " Supported releases: 1.26, 1.27."
	k1, k2 := "Go release not supported", "toolchain line refused"
	tests := []struct {
		goLine, tcLine, want string
		refusals             []string
		note                 string
	}{
		{"1.26.0", "", "go1.26.0", nil, ""},
		{"1.26.0", "go1.27.3", "go1.27.3", nil, ""},
		{"1.26.0", "go1.26.0", "go1.26.0", nil, ""},
		{"1.27", "", "go1.27.0", nil, ""},
		{"1.27.4", "go1.27.3", "", []string{"The toolchain line go1.27.3 is older than the go line 1.27.4. For this repository's owners: remove the toolchain line, or raise it to go1.27.4 or later."}, k2},
		{"1.27", "go1.26.5", "", []string{"The toolchain line go1.26.5 is older than the go line 1.27. For this repository's owners: remove the toolchain line, or raise it to go1.27.0 or later."}, k2},
		{"1.26.0", "default", "", []string{"The toolchain line reads default. For this repository's owners: remove it, or write toolchain go1.26.0 or later."}, k2},
		{"1.27", "default", "", []string{"The toolchain line reads default. For this repository's owners: remove it, or write toolchain go1.27.0 or later."}, k2},
		{"1.25.0", "", "", []string{"The go line names Go 1.25, a release this gofloor version was not proven with." + tail}, k1},
		{"1.16", "", "", []string{"The go line names Go 1.16, a release this gofloor version was not proven with." + tail}, k1},
		{"", "", "", []string{"go.mod has no go line, which the Go command reads as go 1.16, a release this gofloor version was not proven with." + tail}, k1},
		{"1.26.0", "go1.28.1", "", []string{"The toolchain go1.28.1 is of Go 1.28, a release this gofloor version was not proven with." + tail}, k1},
		{"1.27rc2", "", "", []string{"The go line reads 1.27rc2, which is not a release this gofloor version was proven with." + tail}, k1},
		{"1.26.0", "go1.27.3-custom", "", []string{"The toolchain line reads go1.27.3-custom, which is not a toolchain this gofloor version was proven with." + tail}, k1},
		{"1.25.0", "go1.27.3", "", []string{"The go line names Go 1.25, a release this gofloor version was not proven with." + tail}, k1},
		{"1.25.0", "go1.24.0", "", []string{
			"The go line names Go 1.25, a release this gofloor version was not proven with." + tail,
			"The toolchain line go1.24.0 is older than the go line 1.25.0. For this repository's owners: remove the toolchain line, or raise it to go1.25.0 or later.",
		}, k1},
	}
	for _, tt := range tests {
		got := ChooseToolchain(GoMod{Go: tt.goLine, Toolchain: tt.tcLine}, sup)
		if got.Toolchain != tt.want || !slices.Equal(got.Refusals, tt.refusals) || got.Note != tt.note {
			t.Errorf("ChooseToolchain(go %q, toolchain %q) = %+v; want %q, %q, %q", tt.goLine, tt.tcLine, got, tt.want, tt.refusals, tt.note)
		}
	}
}
```

- [ ] **Step 2: Run it to see it fail**

Run: `go test ./internal/repo/ -run TestChooseToolchain`
Expected: FAIL, `undefined: ChooseToolchain`.

- [ ] **Step 3: Implement `ChooseToolchain` in `internal/repo/toolchain.go`**, with the interface
  comments from the Interfaces block

Forms gofloor reads: a go line `1.N` or `1.N.P`; a toolchain line `go1.N.P` or `default`
(C11). Judge the go line's release, and the chosen toolchain's release only when the
toolchain line chose it, so that one cause is not printed twice. Compare toolchains by (minor,
patch) as integers. The second kind's texts speak to the repository's owners (M4): the go line is
quoted as written, and the version it asks for is written `go1.N.P`, with `.0` for a go line
without a patch number. When both kinds apply, `Note` is the first kind's
(`Go release not supported`), as the last row of `TestChooseToolchain` pins.

- [ ] **Step 4: Run it to see it pass**

Run: `go test ./internal/repo/ -run TestChooseToolchain`
Expected: `ok`.

- [ ] **Step 5: Commit**

```
git add internal/repo/toolchain.go internal/repo/toolchain_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Choose each module's toolchain and refuse a release not proven or a toolchain line older than the go line"
```

### Task 5: Tag sets and the files no tag set compiles

**Files:**
- Create: `internal/repo/tags.go`
- Create: `internal/repo/experiments.go`
- Create: `internal/repo/host.go`
- Test: `internal/repo/tags_test.go`

**Interfaces:**
- Consumes: `Module`, `Load` (Task 3).
- Produces: `type Platform struct { OS, Arch string }`
  A system and an architecture as Go spells them; String gives "linux/amd64".
- Produces: `var Target = Platform{OS: "linux", Arch: "amd64"}`
  The one target that build, lint and vulnerabilities analyse (5, rule 5).
- Produces: `func Host() Platform`
  The platform this gofloor binary runs on, which is the host.
- Produces: `func BaselineExperiments(toolchain string) []string`
  The experiments that Go switches on by default for linux/amd64 in the release
  of toolchain (such as "go1.27.3"), sorted; nil for a release this version has
  no entry for. Their goexperiment tags hold when files are judged.
- Produces: `type TagPlan struct { Sets [][]string; Uncompiled int; TestTags []string }`
  Sets are the tag sets under which at least one file compiles for Target, the
  empty set first when it is one, then by size and sorted order; no sets means
  no packages (M6). Uncompiled counts the files no set compiles for Target.
  TestTags are the discovered tags named by a _test.go file, sorted.
- Produces: `func DiscoverTags(m *Module, toolchain string) TagPlan`
  The tag sets of 5, rule 3 for module m, judging release tags and experiments
  for toolchain (such as "go1.27.3"). A file that cannot be read or whose
  constraint cannot be parsed is taken to compile with no tags and is not
  counted, so that build runs and the Go command reports it (M7).
- Produces: `type HostPlan struct { Packages int; Left []string }`
  What a test run on a host can reach. Packages counts the package folders with
  a file that compiles for the host; Left holds, sorted, the slash paths of the
  folders with a file that compiles for Target and none for the host.
- Produces: `func PlanHost(m *Module, toolchain string, host Platform, cgo bool) HostPlan`
  The HostPlan of module m on host, with no tags, with cgo on or off, and with
  release tags and experiments judged for toolchain. Reads files only (M3).

- [ ] **Step 1: Write the failing tests in `internal/repo/tags_test.go`**

```go
func loadModule(t *testing.T, files map[string]string) *Module {
	t.Helper()
	files["go.mod"] = "module example.com/p\n\ngo 1.26.0\n"
	r, err := Load(writeTree(t, files))
	if err != nil {
		t.Fatal(err)
	}
	return r.Modules[0]
}

func TestDiscoverTags(t *testing.T) {
	m := loadModule(t, map[string]string{
		"a.go":         "package p\n",
		"b_test.go":    "//go:build cluster\n\npackage p\n",
		"c.go":         "//go:build e2e && !cluster\n\npackage p\n",
		"d.go":         "//go:build cluster || e2e\n\npackage p\n",
		"e.go":         "//go:build linux && integration\n\npackage p\n",
		"f_windows.go": "//go:build special\n\npackage p\n",
		"g.go":         "//go:build windows && extra\n\npackage p\n",
		"h.go":         "//go:build ignore\n\npackage main\n",
		"i.go":         "//go:build go1.99 && future\n\npackage p\n",
		"j.go":         "package p\n\nimport \"C\"\n",
		"k.go":         "//go:build race\n\npackage p\n",
		"l.go":         "//go:build amd64.v3 && fast\n\npackage p\n",
		"m.go":         "//go:build cluster &&\n\npackage p\n",
		"n.go":         "//go:build tools\n\npackage tools\n",
	})
	got := DiscoverTags(m, "go1.27.3")
	want := TagPlan{
		Sets:       [][]string{{}, {"cluster"}, {"e2e"}, {"integration"}},
		Uncompiled: 8, // f_windows, g, h, i, j, k, l, n
		TestTags:   []string{"cluster"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DiscoverTags = %+v, want %+v", got, want)
	}
}

func TestSmallestSetIsFirstInSortedOrder(t *testing.T) {
	// No file compiles with no tags, so the empty set is not a set here (M6).
	m := loadModule(t, map[string]string{"a.go": "//go:build (b && c) || (a && d) || (a && b && c)\n\npackage p\n"})
	if got := DiscoverTags(m, "go1.27.3").Sets; !reflect.DeepEqual(got, [][]string{{"a", "d"}}) {
		t.Fatalf("Sets = %v, want [[a d]]", got)
	}
}

func TestReleaseTagsFollowTheToolchain(t *testing.T) {
	m := loadModule(t, map[string]string{"a.go": "//go:build go1.27 && newapi\n\npackage p\n", "b.go": "package p\n"})
	if got := DiscoverTags(m, "go1.26.0"); !reflect.DeepEqual(got.Sets, [][]string{{}}) || got.Uncompiled != 1 {
		t.Errorf("under go1.26.0: %+v", got)
	}
	if got := DiscoverTags(m, "go1.27.3"); !reflect.DeepEqual(got.Sets, [][]string{{}, {"newapi"}}) || got.Uncompiled != 0 {
		t.Errorf("under go1.27.3: %+v", got)
	}
	// jsonv2 is a default experiment of go1.27 and not of go1.26.
	m = loadModule(t, map[string]string{"a.go": "//go:build goexperiment.jsonv2 && x\n\npackage p\n", "b.go": "package p\n"})
	if got := DiscoverTags(m, "go1.26.0"); !reflect.DeepEqual(got.Sets, [][]string{{}}) || got.Uncompiled != 1 {
		t.Errorf("experiment under go1.26.0: %+v", got)
	}
	if got := DiscoverTags(m, "go1.27.3"); !reflect.DeepEqual(got.Sets, [][]string{{}, {"x"}}) || got.Uncompiled != 0 {
		t.Errorf("experiment under go1.27.3: %+v", got)
	}
}

func TestANegatedTagNeedsNoSet(t *testing.T) {
	m := loadModule(t, map[string]string{
		"a.go": "//go:build !cluster\n\npackage p\n",
		"b.go": "//go:build linux || cluster\n\npackage p\n",
	})
	if got := DiscoverTags(m, "go1.27.3"); !reflect.DeepEqual(got.Sets, [][]string{{}}) || got.Uncompiled != 0 {
		t.Fatalf("DiscoverTags = %+v", got)
	}
}

func TestNoSetWhenNoFileCompiles(t *testing.T) {
	m := loadModule(t, map[string]string{"t.go": "//go:build tools\n\npackage tools\n"})
	if got := DiscoverTags(m, "go1.27.3"); len(got.Sets) != 0 || got.Uncompiled != 1 {
		t.Errorf("a module of one tools file: %+v", got)
	}
	m = loadModule(t, map[string]string{"i.go": "//go:build integration\n\npackage p\n"})
	if got := DiscoverTags(m, "go1.27.3"); !reflect.DeepEqual(got.Sets, [][]string{{"integration"}}) || got.Uncompiled != 0 {
		t.Errorf("a module of one integration file: %+v", got)
	}
	// A build line that cannot be parsed must reach go build, which reports it (M7).
	m = loadModule(t, map[string]string{"x.go": "//go:build cluster &&\n\npackage p\n"})
	if got := DiscoverTags(m, "go1.27.3"); !reflect.DeepEqual(got.Sets, [][]string{{}}) || got.Uncompiled != 0 {
		t.Errorf("a module of one file whose build line cannot be parsed: %+v", got)
	}
}

func TestBaselineExperiments(t *testing.T) {
	go126 := []string{"dwarf5", "greenteagc", "randomizedheapbase64", "regabiargs", "regabiwrappers"}
	go127 := []string{"dwarf5", "greenteagc", "jsonv2", "randomizedheapbase64", "regabiargs", "regabiwrappers", "sizespecializedmalloc"}
	for tc, want := range map[string][]string{"go1.26.0": go126, "go1.26.9": go126, "go1.27.3": go127, "go1.25.0": nil} {
		if got := BaselineExperiments(tc); !slices.Equal(got, want) {
			t.Errorf("BaselineExperiments(%s) = %v, want %v", tc, got, want)
		}
	}
}

func TestPlanHost(t *testing.T) {
	m := loadModule(t, map[string]string{
		"plain/p.go":       "package plain\n",
		"lx/l_linux.go":    "package lx\n",
		"bl/b.go":          "//go:build linux\n\npackage bl\n",
		"win/w_windows.go": "package win\n",
	})
	tests := []struct {
		host Platform
		want HostPlan
	}{
		{Platform{"darwin", "arm64"}, HostPlan{Packages: 1, Left: []string{"bl", "lx"}}},
		{Platform{"windows", "amd64"}, HostPlan{Packages: 2, Left: []string{"bl", "lx"}}},
		{Target, HostPlan{Packages: 3}},
	}
	for _, tt := range tests {
		if got := PlanHost(m, "go1.27.3", tt.host, false); got.Packages != tt.want.Packages || !slices.Equal(got.Left, tt.want.Left) {
			t.Errorf("PlanHost(%s) = %+v, want %+v", tt.host, got, tt.want)
		}
	}
}
```

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/repo/ -run 'TestDiscoverTags|TestSmallestSet|TestReleaseTags|TestANegatedTag|TestNoSet|TestBaseline|TestPlanHost'`
Expected: FAIL, `undefined: DiscoverTags`.

- [ ] **Step 3: Implement `Platform`, `Target`, `Host` in `internal/repo/host.go`,
  `BaselineExperiments` in `internal/repo/experiments.go`, and `DiscoverTags` and `PlanHost` in
  `internal/repo/tags.go`**, with the interface comments from the Interfaces block

Considered files: each of `m.GoFiles` whose name does not begin with `_` or `.` and whose name does
not exclude the target. A name excludes it when, after `.go` and a `_test` suffix are cut, its last
one or two `_` parts are a known system or architecture other than `linux` and `amd64`, as
`go/build`'s `goodOSArchFile` reads them. A file's constraint is its `//go:build` line
(`constraint.IsGoBuild`, `constraint.Parse`) before the package clause; with no `//go:build` line,
its `// +build` lines are its constraint, as `go/build` reads them.

`BaselineExperiments` holds one entry per supported release, keyed by its minor line, copied from
`go list -f '{{context.ToolTags}}'` under each toolchain (Task 8 tests the copy against the Go
command): 1.26 has `dwarf5`, `greenteagc`, `randomizedheapbase64`, `regabiargs`,
`regabiwrappers`; 1.27 has those and `jsonv2`, `sizespecializedmalloc`.

How a tag is judged when it is not discovered (M5): true for `linux`, `unix`, `amd64`, `amd64.v1`,
`gc`, `go1.K` with K at most the toolchain's minor, and `goexperiment.<name>` with `<name>` in
`BaselineExperiments(toolchain)`; false for everything else that is a known system or
architecture, `<known arch>.<anything>`, `go1.<digits>`, `cgo`, `gccgo`, `race`, `msan`, `asan`,
`boringcrypto`, any other `goexperiment.<name>`, `ignore` or `tools`. `ignore` and `tools` mean
"never build this file" by custom, so a file behind either is judged false and counted as not
compiled. Every other tag is discovered. The known lists, copied from go1.27.3
`src/internal/syslist/syslist.go`:

```
systems:       aix android darwin dragonfly freebsd hurd illumos ios js linux nacl netbsd openbsd
               plan9 solaris wasip1 windows zos
architectures: 386 amd64 amd64p32 arm armbe arm64 arm64be loong64 mips mipsle mips64 mips64le
               mips64p32 mips64p32le ppc ppc64 ppc64le riscv riscv64 s390 s390x sparc sparc64 wasm
```

The choice of a set for one constraint, which the signature does not determine: take `named`, the
discovered tags the constraint names, sorted; enumerate the subsets of `named` by size, then in
index order, and return the first that makes the constraint true, with ok true; the empty subset
counts.

Take one set for each distinct constraint (by `Expr.String()`) that names a discovered tag; add the
empty set; merge equal sets; keep only the sets under which at least one considered file, test
files included, compiles (M6); order by size, then by the sorted tag lists compared element by
element. The empty set is `[]string{}`, never nil. `Uncompiled` counts the considered files, plus
the files whose name excludes the target, that no set compiles: a file is compiled by a set when
`build.Context{GOOS: "linux", GOARCH: "amd64", Compiler: "gc", CgoEnabled: false, BuildTags: set,
ToolTags: <"amd64.v1" and "goexperiment.<name>" for each baseline experiment>,
ReleaseTags: go1.1 … go1.<minor>}.MatchFile` is true and its imports, read with
`go/parser.ParseFile(…, parser.ImportsOnly)`, do not include `"C"`. A file that cannot be read,
or whose constraint `constraint.Parse` or `MatchFile` gives an error for, is taken to compile
under the empty set and is not counted in `Uncompiled`: the module then has the empty set, `build`
runs, and `go build` reports the file (M7). `TestTags` are the discovered tags named by
considered `_test.go` files.

`PlanHost` judges each file of `m.GoFiles` whose name does not begin with `_` or `.`, test files
included, as `DiscoverTags` judges it for the target, with these changes: the host's `GOOS` and
`GOARCH`, no build tags, `CgoEnabled: cgo` (a file importing `"C"` compiles only with cgo on), and
the tool tags of the baseline experiments plus `amd64.v1` when the host's architecture is amd64. A
package folder is a folder of the module with at least one such file; `Packages` counts the
package folders with a file that compiles for the host. `Left` holds the folders with a file that
compiles for `Target` with no tags and cgo off, and none that compiles for the host.

- [ ] **Step 4: Run them to see them pass**

Run: `go test ./internal/repo/`
Expected: `ok`.

- [ ] **Step 5: Commit**

```
git add internal/repo/tags.go internal/repo/experiments.go internal/repo/host.go internal/repo/tags_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Discover build tags, choose the tag sets that compile every file the target allows, and find the packages the host leaves out"
```

### Task 6: The shuffle seed and the race detector's platforms

**Files:**
- Create: `internal/repo/seed.go`
- Modify: `internal/repo/host.go`
- Test: `internal/repo/seed_test.go`, `internal/repo/host_test.go`

**Interfaces:**
- Consumes: `Module`, `Load` (Task 3); `Platform` (Task 5).
- Produces: `func Seed(m *Module) (int64, error)`
  The shuffle seed of 5, rule 11: the same for the same go.mod, go.sum and Go
  files of m on every machine, and different when any of them changes. Never
  negative. Errors: a file that cannot be read.
- Produces: `func RaceSupported(p Platform) bool`
  True when Go's race detector runs on p.
- Produces: `func RaceNeedsCgo(p Platform) bool`
  True when the race detector on p needs cgo, which is everywhere but darwin.

- [ ] **Step 1: Write the failing tests**

`internal/repo/seed_test.go` (the expected values were computed by a separate script with C3's
framing):

```go
func TestSeed(t *testing.T) {
	files := map[string]string{
		"go.mod":   "module example.com/seed\n\ngo 1.26.0\n",
		"a.go":     "package seed\n",
		"sub/b.go": "package sub\n",
	}
	seedOf := func(files map[string]string) int64 {
		t.Helper()
		r, err := Load(writeTree(t, files))
		if err != nil {
			t.Fatal(err)
		}
		s, err := Seed(r.Modules[0])
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	if got := seedOf(files); got != 2023028137179116010 {
		t.Fatalf("Seed = %d, want 2023028137179116010", got)
	}
	more := maps.Clone(files)
	more["nested/go.mod"] = "module example.com/nested\n\ngo 1.26.0\n"
	more["nested/n.go"] = "package nested\n"
	more["testdata/t.go"] = "package t\n"
	more["_skip/s.go"] = "package skip\n"
	if got := seedOf(more); got != 2023028137179116010 {
		t.Errorf("nested modules or skipped folders changed the seed: %d", got)
	}
	changed := maps.Clone(files)
	changed["a.go"] = "package seed\n\n"
	if got := seedOf(changed); got != 491274762494242669 {
		t.Errorf("Seed after a change = %d, want 491274762494242669", got)
	}
	withSum := maps.Clone(files)
	withSum["go.sum"] = "example.com/x v1.0.0 h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=\n"
	if got := seedOf(withSum); got == 2023028137179116010 {
		t.Error("go.sum is not part of the seed")
	}
}
```

`internal/repo/host_test.go`:

```go
func TestRacePlatforms(t *testing.T) {
	tests := []struct {
		p              Platform
		supported, cgo bool
	}{
		{Platform{"linux", "amd64"}, true, true},
		{Platform{"linux", "arm64"}, true, true},
		{Platform{"linux", "386"}, false, true},
		{Platform{"darwin", "arm64"}, true, false},
		{Platform{"windows", "amd64"}, true, true},
		{Platform{"windows", "arm64"}, false, true},
		{Platform{"freebsd", "amd64"}, true, true},
		{Platform{"plan9", "amd64"}, false, true},
	}
	for _, tt := range tests {
		if got := RaceSupported(tt.p); got != tt.supported {
			t.Errorf("RaceSupported(%v) = %v", tt.p, got)
		}
		if got := RaceNeedsCgo(tt.p); got != tt.cgo {
			t.Errorf("RaceNeedsCgo(%v) = %v", tt.p, got)
		}
	}
}
```

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/repo/ -run 'TestSeed|TestRacePlatforms'`
Expected: FAIL, `undefined: Seed`.

- [ ] **Step 3: Implement `Seed` in `internal/repo/seed.go` and the race functions in
  `internal/repo/host.go`**, with the interface comments from the Interfaces block

The framing is C3's, which `TestSeed` pins. The files are `go.mod`, `go.sum` when present, and
every entry of `GoFiles`, sorted as strings.

The race platforms are those of go1.27.3 `src/internal/platform/supported.go`
`RaceDetectorSupported`: linux on amd64, arm64, loong64, ppc64le, riscv64 and s390x; darwin on
amd64 and arm64; freebsd, netbsd and windows on amd64. Only darwin runs it without cgo
(`cmd/go/internal/work/init.go`).

- [ ] **Step 4: Run them to see them pass**

Run: `go test ./internal/repo/`
Expected: `ok`.

- [ ] **Step 5: Commit**

```
git add internal/repo/seed.go internal/repo/host.go internal/repo/seed_test.go internal/repo/host_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Work out the shuffle seed from the code and record where the race detector runs"
```
