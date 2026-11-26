# Tasks 9 to 11: the git root, `internal/scaffold`, the command `init`, and gofloor's own files

Read `README.md` first. Spec: 4.2; 4.4; 4.5; 7, rules 2, 3 and 11; 8, the table's row `scaffold` and
"Where gofloor writes"; 10. Trials: H14, sections 1 to 3; H18; H20, sections 8, 11 and 13. Rulings
G71 to G78, G82, U6, U7, U9, Z3 to Z6, Z19, Z20.

### Task 9: `repo.GitRoot` and the starting files

**Files:**
- Create: `internal/repo/gitroot.go`, `internal/repo/gitroot_test.go`
- Create: `internal/scaffold/scaffold.go`, `internal/scaffold/texts.go`,
  `internal/scaffold/scaffold_test.go`
- Create: `internal/scaffold/testdata/workflow.yml`, `internal/scaffold/testdata/dependabot.yml`

**Interfaces:**
- Consumes: `repo.Module.Dir`; the fixed texts of "Fixed texts".
- Produces: `module github.com/nzneit/gofloor/internal/scaffold`
  The starting files of one module and the one call that writes them, once
  each; it reads no file of gofloor and runs nothing.
- Produces: `func GitRoot(dir string) (string, bool)`
  The nearest folder at or above dir that holds an entry named `.git`, a folder,
  a file or a link, and true; dir itself included. False when the walk reaches
  the filesystem root with none (G71; H14, section 2).
- Produces: `type File struct { Display string; Data []byte }`
  One starting file as a line of the output names it: Display is the file's
  slash path from the folder the command ran in, or from the git root for a
  file to add by hand, and Data its bytes.
- Produces: `type Failure struct { Display, Cause string }`
  A file that could not be written: its path as File's Display, and the system's
  error's text (G74).
- Produces: `type Result struct { Wrote, Skipped []File; Failed []Failure; AddByHand []File }`
  What init wrote, skipped, could not write, and the two files to add by hand,
  each in the order of Z3.
- Produces: `func Init(moduleDir, gitRoot, dir string, strict bool) Result`
  Writes the starting files of the module at moduleDir and of the repository at
  gitRoot, each only when no file and no link is at its path, and never
  overwrites one; a folder at the path is a file that could not be written.
  moduleDir is the root module's folder, gitRoot the folder
  GitRoot gave or moduleDir when it gave false, and dir the folder the command
  ran in, whose paths Display holds (G72, G73).
- Produces: `func Workflow(strict bool, modulePath string) []byte`
  The workflow of G80: strict chooses the daily cron line, and modulePath, the
  module's path from the git root or "" at the root, chooses the nested form.
- Produces: `func Dependabot(modulePath string) []byte`
  The Dependabot file of G81: modulePath sets the gomod entry's `directory` to one double-quoted
  scalar, a slash and the module path; the actions entry's is the double-quoted scalar `"/"`.
- Produces: `AgentsMD`, `ClaudeMD`, `GitAttributes`, `FloorJSON` (untyped string constants)
  The four texts of "Fixed texts", the ones the tests compare with and that
  task 11's test holds against the repository's own files.

The rules (G72, G73, G76, Z3, Z5, Z6, Z20):

1. `Init` builds its plan as Z3 orders it: `AGENTS.md`, `CLAUDE.md`, `.gitattributes`, and
   `floor.json` when strict, each at moduleDir; then `.github/workflows/floor.yml` and
   `.github/dependabot.yml`, each at gitRoot.
2. `modulePath` is the slash path of moduleDir from gitRoot: `filepath.Rel`, `filepath.ToSlash`, and
   "" when the two are the same folder. A module that is not under gitRoot cannot arise from
   `GitRoot`'s answer; `Init` writes the repository's files at gitRoot with the module's path
   computed as `../`-style if it ever is, and the test holds only the two real layouts.
3. Write-once: `os.Lstat` of the absolute path. A regular file or a link there means `Skipped`,
   since nothing is overwritten (G73). A folder there is not the file: no skip, and the write is
   tried. With no entry, `os.MkdirAll(filepath.Dir(path), 0o755)`, then `os.WriteFile(path, data,
   0o644)`; an error of either is a `Failure` with `err.Error()` and the run goes on with the next
   file (G74).
4. The bytes are LF and end with a newline where "Fixed texts" says so; no file is written with CR.
5. `Workflow` and `Dependabot` build their text from one plan: the root form's lines, with the nested
   lines inserted where G80 says, and each module path through one YAML double-quoted scalar
   function, which escapes a backslash and a quote (Z20, G76).
6. `Display` of a file written or skipped is `filepath.Rel(dir, path)` with `filepath.ToSlash` (so
   `../AGENTS.md` from a folder below the module), and the absolute slash path when `Rel` fails, as
   `report`'s finding paths do; `Display` of a file to add by hand is its path from the git root
   (Z25).

- [ ] **Step 1: Write the failing tests**

Copy, byte for byte with LF ends, the two fenced blocks of the plan's README under "Fixed texts":
the standard workflow at the git root into `testdata/workflow.yml` and the Dependabot file at the git
root into `testdata/dependabot.yml`. Step 4 checks the two copies by their SHA-256 (H26).

`internal/repo/gitroot_test.go`:

```go
func TestGitRootWalksUp(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{root, sub} {
		if got, ok := GitRoot(dir); !ok || got != root {
			t.Errorf("GitRoot(%s) = %q, %v; want %q", dir, got, ok, root)
		}
	}
	// A .git that is a file, as a linked worktree has (H14, section 2).
	if err := os.Remove(filepath.Join(root, ".git")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".git"), []byte("gitdir: /elsewhere\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, ok := GitRoot(sub); !ok || got != root {
		t.Errorf("with a .git file: %q, %v", got, ok)
	}
}
```

and `TestGitRootWithoutARepository` after it: it walks up from
`t.TempDir()` as `TestNoGoModAbove` does and skips when a folder above holds `.git`; else it expects
`GitRoot(dir)` to give `false`.

`internal/scaffold/scaffold_test.go`:

```go
func TestInitWritesEveryFile(t *testing.T) {
	dir := t.TempDir()
	res := Init(dir, dir, dir, true)
	want := []string{"AGENTS.md", "CLAUDE.md", ".gitattributes", "floor.json", ".github/workflows/floor.yml", ".github/dependabot.yml"}
	if len(res.Wrote) != len(want) || len(res.Skipped) != 0 || len(res.Failed) != 0 {
		t.Fatalf("Init = %+v", res)
	}
	for i, p := range want {
		if res.Wrote[i].Display != p {
			t.Errorf("entry %d is %q, want %q", i, res.Wrote[i].Display, p)
		}
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(p)))
		if err != nil {
			t.Fatal(err)
		}
		if i < 4 && string(data) != []string{AgentsMD, ClaudeMD, GitAttributes, FloorJSON}[i] {
			t.Errorf("%s does not hold the text of %d", p, i)
		}
	}
}

// TestInitFromASubfolder: a command that ran in a folder below the module writes the files at the
// module and names them from that folder (rule 6).
func TestInitFromASubfolder(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	res := Init(root, root, filepath.Join(root, "sub"), true)
	want := []string{"../AGENTS.md", "../CLAUDE.md", "../.gitattributes", "../floor.json", "../.github/workflows/floor.yml", "../.github/dependabot.yml"}
	if len(res.Wrote) != len(want) || len(res.Skipped) != 0 || len(res.Failed) != 0 {
		t.Fatalf("Init = %+v", res)
	}
	for i, p := range want {
		if res.Wrote[i].Display != p {
			t.Errorf("entry %d is %q, want %q", i, res.Wrote[i].Display, p)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "AGENTS.md")); err != nil {
		t.Errorf("the files are not at the module's folder: %v", err)
	}
}

func TestInitASecondTimeSkipsEveryFile(t *testing.T) { /* the second Init skips six and writes none */ }
func TestInitOnlyWritesWhatIsAbsent(t *testing.T)  { /* a folder at .gitattributes: one Failure, the rest written */ }
func TestInitBelowTheGitRoot(t *testing.T)         { /* the module's four written, the two AddByHand with the nested text */ }
// TestInitInAModulePathThatNeedsQuoting: a module path that holds a quote and a backslash is one
// YAML double-quoted scalar in both texts, with both escaped, and no folder is made (G76, Z20).
func TestInitInAModulePathThatNeedsQuoting(t *testing.T) {
	const path = `a"b\c`
	for text, wants := range map[string][]string{
		string(Workflow(false, path)): {`working-directory: "a\"b\\c"`, `go-version-file: "a\"b\\c/go.mod"`},
		string(Dependabot(path)):      {`directory: "/a\"b\\c"`},
	} {
		for _, want := range wants {
			if !strings.Contains(text, want) {
				t.Errorf("the text lacks %q:\n%s", want, text)
			}
		}
	}
}

// read returns the bytes of the file under the package's folder and fails t when it cannot.
func read(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestTheWorkflowAndDependabotTexts: what Workflow and Dependabot build at the git root is the
// fixed text, and the strict and the nested forms differ from it in the lines G80 and G81 name
// and in no other (G79, G80, G81; Z28).
func TestTheWorkflowAndDependabotTexts(t *testing.T) {
	std, dep := read(t, "testdata/workflow.yml"), read(t, "testdata/dependabot.yml")
	if string(Workflow(false, "")) != std || string(Dependabot("")) != dep {
		t.Errorf("the texts at the git root are not the fixed texts:\n%s\n%s", Workflow(false, ""), Dependabot(""))
	}
	const weekly, daily = "    - cron: '23 6 * * 1'", "    - cron: '23 6 * * *'"
	if strings.Count(std, weekly) != 1 || strings.Replace(std, weekly, daily, 1) != string(Workflow(true, "")) {
		t.Errorf("the strict text differs from the standard text in another line than the cron line:\n%s", Workflow(true, ""))
	}
	const nested = "    defaults:\n      run:\n        working-directory: \"sub\"\n"
	for _, strict := range []bool{false, true} {
		got := strings.Replace(string(Workflow(strict, "sub")), nested, "", 1)
		if got == string(Workflow(strict, "sub")) || strings.Replace(got, `go-version-file: "sub/go.mod"`, "go-version-file: go.mod", 1) != string(Workflow(strict, "")) {
			t.Errorf("the nested text differs from the text at the git root in other lines than the four of G80 (strict %v):\n%s", strict, Workflow(strict, "sub"))
		}
	}
	if strings.Replace(string(Dependabot("sub")), `    directory: "/sub"`, `    directory: "/"`, 1) != dep {
		t.Errorf("the nested Dependabot text differs from the text at the git root in another line than the gomod directory:\n%s", Dependabot("sub"))
	}
}
```

The two repository files are held by `TestTheWorkflowAndDependabotTexts`, which compares their
bytes with `Workflow`'s and `Dependabot`'s texts.

The nested test asserts, from `res.AddByHand`, that the workflow's bytes hold
`        working-directory: "sub"` and `go-version-file: "sub/go.mod"`, and the Dependabot text holds
`    directory: "/sub"` for `gomod` and, later, `    directory: "/"` for `github-actions`; and that
`<gitRoot>/.github` does not exist.

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/repo/ ./internal/scaffold/`
Expected: FAIL: `undefined: GitRoot`, `undefined: Init`.

- [ ] **Step 3: Implement**, with the interface comments from the Interfaces block

`texts.go` holds the four values and the two builders; `scaffold.go` holds the plan, the write-once
rule and the two YAML helpers.

- [ ] **Step 4: Run the gate and the own floor**

Expected: the three forms pass; `gofmt -l cmd internal` prints nothing; `go vet ./...` clean;
`go run ./cmd/floor check build lint` ends `Result: PASS` with `Suppressions in this repo: 2`.
`sha256sum internal/scaffold/testdata/workflow.yml internal/scaffold/testdata/dependabot.yml` prints
`e2cf83e25ae56158d2643f1dba205faacdc06ccf7c02a656a7a2d273569816a2` and
`7abdd8f33bb0e93f8a68615603927bcb7ead1d8cddd557e21a98888f60d3c72a` (H26): 866 and 239 bytes, each
ending with a newline.

- [ ] **Step 5: Commit**

Message file: `Find the git root and write a module's starting files once`, a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| No entry named .git above dir | define-out | false; the caller uses the module's folder as the root (10) | `TestGitRootWithoutARepository` |
| A file or a link at a file's path | define-out | skipped, since nothing is overwritten (G73) | `TestInitASecondTimeSkipsEveryFile` |
| A folder at a file's path | expose | the write is tried and fails; one `Failure` with the system's error, and the run goes on (G74) | `TestInitOnlyWritesWhatIsAbsent` |
| A file that cannot be written | aggregate | one Failure each, and the run goes on (G74) | `TestInitOnlyWritesWhatIsAbsent` |
| A module path that holds a quote or a backslash | mask | the YAML scalar escapes both (G76) | `TestInitInAModulePathThatNeedsQuoting` |

Handlers callers must write: 1 (the Failed list, which the command prints and turns into exit 2)
```

```
git add internal/repo/gitroot.go internal/repo/gitroot_test.go internal/scaffold
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 10: The command `init` and its lines

**Files:**
- Modify: `cmd/floor/run.go` (the command line, and the call of `scaffold` and `report`)
- Modify: `internal/report/report.go` (`WriteInit`, a `Usage` value in place of `WriteUsage`'s bool),
  `report_test.go` (the three
  `WriteUsage` calls, lines 287, 292 and 773), `testdata/` if a whole output is held there
- Test: `cmd/floor/init_test.go`; `cmd/floor/run_test.go` (the usage test near line 134)

**Interfaces:**
- Consumes: task 9's `repo.GitRoot`, `scaffold.Init`, `scaffold.Result`; `report.Header`, `judge`,
  `writeParts`.
- Produces: `func WriteInit(w io.Writer, res scaffold.Result) int`
  Writes the lines of G75 to G77: one line for each file written or skipped,
  one for each failure, the two files to add by hand when Result holds any, the
  setting line, and Result: DONE, or Result: ERROR (the paths) with 2. It
  writes no header, which G75's list does not name.
- Produces: `type Usage int` with `NoUsage`, `UsageAll` and `UsageInit`
  What `WriteUsage` writes above the valid checks: nothing; the three command
  lines of G78; or init's line alone, which the four command lines it does not
  accept print (G78).
- Produces: `func WriteUsage(w io.Writer, u Usage, valid []string, cause string) int`
  As plan 3's, with u in place of its bool.

The rules (G74 to G78; the texts are "Fixed texts"):

1. The command line, read without the flag package as `check` reads its own: `init` takes no
   argument but `--profile strict`. `init` runs with the standard profile and `init --profile
   strict` with `strict`. Every other command line gives the usage line of `init` and
   `Result: ERROR (<cause>)` with `UsageInit`, and exits 2: a word that is not a flag (`init x`,
   `init strict`, `init --profile strict extra`) gives `init takes no argument: "<the word>"`; a
   flag that is not `--profile`, and `--profile=strict` (`init -x`, `init --other`, `init
   --profile=strict`) gives `unknown flag "<the flag>"`; `--profile` with no word after it gives
   `--profile takes one value, strict`; `--profile` with a word that is not `strict` gives
   `--profile names strict only: "<the word>"`.
2. The run: `repo.Load(inv.dir)`, which fails as it does for the other commands; the root module is
   `r.Modules[0]`; `gitRoot, ok := repo.GitRoot(root.Dir)` and `gitRoot = root.Dir` when !ok (Z6);
   `res := scaffold.Init(root.Dir, gitRoot, inv.dir, strict)`; `report.WriteInit(w, res)`. `init`
   reads no `floor.json` and does not judge the root's `go.mod`: when `repo.Load` gives the root
   module a `GoModErr`, `init` writes the files all the same, and the next `check` judges the module;
   only when no `go.mod` is at or above the folder does `repo.Load` stop it, as it stops `check` and
   `fix`.
3. `WriteInit`'s parts, one line each: one `wrote <Display>` for each `Wrote`; one
   `skipped <Display>: it is already there` for each `Skipped`; one
   `could not write <Display>: <Cause>` for each `Failed`; when `AddByHand` is not empty, the
   sentence of G76, then one part for each file holding `--- <Display> ---` and the file's lines;
   then the setting line of G77; then the result, `Result: DONE` or
   `Result: ERROR (<the Display of each Failed, joined by ", ">)`. Exit code 0 or 2.
4. `WriteUsage` prints, for `UsageAll`, the three lines of G78; for `UsageInit`, the third line
   alone; for `NoUsage`, neither.

- [ ] **Step 1: Write the failing tests**

`cmd/floor/init_test.go`: the seven tests of the Review Focus items 1 to 4 and these three:

```go
func TestInitWritesTheStartingFiles(t *testing.T) {
	dir := floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/r\n\n" + floortest.GoLines(t, "1.26.0")})
	noGitRootAbove(t, dir)
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "init")
	want := "wrote AGENTS.md\nwrote CLAUDE.md\nwrote .gitattributes\nwrote .github/workflows/floor.yml\nwrote .github/dependabot.yml\n\n" +
		"To make the job floor required before a merge is a setting of the repository, which gofloor cannot make.\n\nResult: DONE\n"
	if code != 0 || out != want {
		t.Fatalf("code %d, output\n%q\nwant\n%q", code, out, want)
	}
}

func TestInitStrictWritesTheSettings(t *testing.T) { /* six wrote lines, floor.json's text byte for byte */ }

func TestInitTakesNoArgument(t *testing.T) {
	usage := "       go tool floor init [--profile strict]\nValid checks: tidy, compromised, build, lint, vulnerabilities, test\n"
	tests := []struct{ args, want string }{
		{"init x", usage + "Result: ERROR (init takes no argument: \"x\")\n"},
		{"init strict", usage + "Result: ERROR (init takes no argument: \"strict\")\n"},
		{"init --profile strict extra", usage + "Result: ERROR (init takes no argument: \"extra\")\n"},
		{"init --profile", usage + "Result: ERROR (--profile takes one value, strict)\n"},
		{"init --profile standard", usage + "Result: ERROR (--profile names strict only: \"standard\")\n"},
		{"init -x", usage + "Result: ERROR (unknown flag \"-x\")\n"},
		{"init --profile=strict", usage + "Result: ERROR (unknown flag \"--profile=strict\")\n"},
	}
	for _, tt := range tests {
		if code, out := runFloor(t, t.TempDir(), ledger.Embedded(), floortest.Env(t), strings.Fields(tt.args)...); code != 2 || out != tt.want {
			t.Errorf("%s: code %d, output\n%q\nwant\n%q", tt.args, code, out, tt.want)
		}
	}
}
```

In `TestCommandLinesGofloorDoesNotAccept`, `usage` becomes three lines. In
`internal/report/report_test.go`, which is package `report`, the three `WriteUsage` calls (lines
287, 292 and 773) take `UsageAll` where they had true and `NoUsage` where they had false, without
the package's name, and their expected strings gain the third line. The six calls of
`cmd/floor/run.go` (lines 89, 91, 93, 95, 102 and 108) change the same way.

`TestNoGoModAbove` is a table over the two commands, `check` and `init`, each run in a folder with
no `go.mod` above it, each expecting exit 2 and the same line, `Result: ERROR (no go.mod in <dir> or
any folder above it)`.

The tests of the command that expect a file written or skipped (`TestInitWritesTheStartingFiles`,
`TestInitStrictWritesTheSettings`, `TestInitTwiceSkipsEveryFile`,
`TestInitWhenAFolderStandsAtAFilePath`, `TestInitDoesNotOverwriteTheSettings`) call first a helper
of the file, `noGitRootAbove(t, dir)`, which walks up from dir as `TestNoGoModAbove` does and skips
when a folder holds `.git`: with one above, `GitRoot` would find that repository's root and `init`
would write its two repository files there. `TestInitInAModuleBelowTheGitRoot` makes a `.git` of its
own below any other, and needs no skip. No skip file changes: no runner has a repository above its
temporary folder.

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./cmd/floor/ ./internal/report/`
Expected: FAIL: `undefined: WriteInit`, `cannot use true (untyped bool) as Usage`, and
`init takes no argument` missing.

- [ ] **Step 3: Implement**, with the interface comments from the Interfaces block

- [ ] **Step 4: Run the gate and the own floor**

Expected: the three forms pass; `gofmt -l cmd internal` prints nothing; `go vet ./...` clean; the own
floor ends `Result: PASS` with `Suppressions in this repo: 2`. Then a run of `init` in a copy of the
repository, twice, gives the second run five `skipped` lines and `Result: DONE` (Review Focus 1).

- [ ] **Step 5: Commit**

Message file: `Add the command init, which writes the starting files once`, a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| A file that cannot be written | expose | one line each, the other files written, exit 2 (G74) | `TestInitWhenAFolderStandsAtAFilePath` |
| An entry already at a file's path | define-out | skipped with its line; nothing is overwritten (G73) | `TestInitTwiceSkipsEveryFile` |
| An argument init does not accept | expose | the usage line for init and the cause, exit 2 (G78) | `TestInitTakesNoArgument` |
| A module below the git root | mask | the two repository files are printed, not written (G72, G76) | `TestInitInAModuleBelowTheGitRoot` |
| No go.mod above the folder | expose | repo.Load's error, as for check and fix | `TestNoGoModAbove` |

Handlers callers must write: 0
```

```
git add cmd/floor/run.go cmd/floor/init_test.go cmd/floor/run_test.go internal/report
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 11: gofloor's own files that are what `init` writes

**Files:**
- Create: `.github/dependabot.yml`
- Create: `cmd/floor/own_files_test.go`

**Interfaces:**
- Consumes: task 9's `scaffold.GitAttributes`, `scaffold.FloorJSON`, `scaffold.Dependabot`.
- Produces: `func TestTheOwnFilesAreWhatInitWrites(t *testing.T)`
  Holds three files of gofloor's repository byte for byte equal to the texts
  `init` writes: `.gitattributes`, `floor.json` and `.github/dependabot.yml`
  (G82; U9).

The rules (G82):

1. `.github/dependabot.yml` is `scaffold.Dependabot("")`, the root form of G81.
2. The test reads each of the three from `floortest.ModuleRoot(t)` with `filepath.Join`, compares
   with the text, and fails with the text it wanted.
3. `AGENTS.md` and the workflow are not among the three: the instruction file tells an author to run
   `go tool floor check`, which gofloor's own repository cannot (it has no `tool` line), and gofloor's
   workflows are its own (task 16).

- [ ] **Step 1: Write the failing test**

```go
// TestTheOwnFilesAreWhatInitWrites holds gofloor's copies of the files init writes byte for byte
// equal to the texts it writes (G82; U9).
func TestTheOwnFilesAreWhatInitWrites(t *testing.T) {
	for name, want := range map[string]string{
		".gitattributes":          scaffold.GitAttributes,
		"floor.json":              scaffold.FloorJSON,
		".github/dependabot.yml":  string(scaffold.Dependabot("")),
	} {
		got, err := os.ReadFile(filepath.Join(floortest.ModuleRoot(t), filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("%s does not hold init's text:\n%q\nwant\n%q", name, got, want)
		}
	}
}
```

- [ ] **Step 2: Run it to see it fail**

Run: `go test ./cmd/floor -run TestTheOwnFilesAreWhatInitWrites`
Expected: FAIL: `open .../.github/dependabot.yml: no such file or directory`.

- [ ] **Step 3: Write the file**

`.github/dependabot.yml` = `scaffold.Dependabot("")`'s bytes, written with LF ends.

- [ ] **Step 4: Run the gate and the own floor**

Expected: the three forms pass; `gofmt -l cmd internal` prints nothing; `go vet ./...` clean; the own
floor ends `Result: PASS` with `Suppressions in this repo: 2`.

- [ ] **Step 5: Commit**

Message file: `Carry gofloor's own dependabot file, as init writes it`, a blank line, then:

```
## Error surface

None added: a data file and a test.
```

```
git add .github/dependabot.yml cmd/floor/own_files_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```
