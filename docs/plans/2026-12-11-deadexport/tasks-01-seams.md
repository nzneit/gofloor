# Tasks 1 and 2: one seam each in `tools` and `repo`

Read `README.md` first. Spec: sections 6.1 (the build path), 6.3 (the scan of import blocks; step 4,
the test of every set), 6.4 (`tools`, `checks`, `repo`), 4.1 (the internal test), 4.2, item 4 and
4.3; section 14, "The tool"
and "How the check learns what other modules import"; the 0.1 design's section 8, mechanics 1 and 2
and "Where gofloor writes". Choices V4, V5, V10, V11, V27. W2, W13, J10 and J34 are decisions of the tools plan,
`docs/plans/2026-11-22-plan-3-tools/README.md`, as the code's comments cite them. Neither task adds a row or a check: nothing an
adopter sees changes.

### Task 1: `tools`: the embedded program's build and a built tool's run

Spec: section 6.1, the bullets "Built where the other tools are built" and "Run as the other tools
are"; section 14, "The tool", C2. Review Focus 1.

**Files:**
- Create: `internal/tools/embedded.go` (`Embedded`, `Pinned.BuildEmbedded`, `Pinned.EmbeddedFolder`,
  the hash of a source and its write into a build folder)
- Create: `internal/tools/testdata/hello/` (`go.mod.txt` naming `module example.com/hello` and
  `go 1.26.0`, and `main.go`, a program on the standard library that prints its arguments)
- Modify: `internal/tools/pinned.go` (`Go.RunTool` and `Go.runTool`; `Pinned.Run` takes its
  environment from `runTool`; `refuseRelative`, `existingToolFile` and `notGofloorsOwn` take the
  words that name the program; `Pinned`'s comment names the embedded programs)
- Test: `internal/tools/embedded_test.go`
- Test: `internal/tools/pinned_test.go` (`RunTool`'s environment; `Run`'s tests stay as they are)

**Interfaces:**
- Consumes: `place`, `removeOldBuilds`, `rename`, `failure`, `goRoot`, `lastPath`, `setsName`,
  `name`, `Go.OnHost`, `Go.env`, `Go.exec` (`pinned.go`, `gocmd.go`); `repo.LaterToolchain`.
- Produces: `type Embedded struct { Name, Toolchain string; Source fs.FS }`
  A program that gofloor builds from source it holds, not a pinned tool: Name,
  the built file's name; Toolchain, its go line as "go1.26.0"; Source, its
  module's files at their slash paths, with go.mod and go.sum at the root named
  go.mod.txt and go.sum.txt, so that gofloor's module can embed them (6.1).
- Produces: `func (p Pinned) BuildEmbedded(ctx context.Context, g Go, e Embedded) (string, error)`
  Gives the path of e's file built for g's module, in EmbeddedFolder: a file
  there that is gofloor's own is used; else e is built by go build
  -mod=readonly as Build builds a tool (8, mechanics 1, 2), and no partial file
  is ever left at that path. The error says why e could not be had, with what
  the Go command printed (V5).
- Produces: `func (p Pinned) EmbeddedFolder(g Go, e Embedded) string`
  The folder that holds e built for g's module: <Name>@<16 hex digits of the
  SHA-256 of Source's files>/<build toolchain>-<GOOS>-<GOARCH> in p's tools'
  folder (V4); removing it makes the next run build e again. Empty when the
  toolchains do not compare, or p has no absolute tools' folder.
- Produces: `func (g Go) RunTool(ctx context.Context, file string, args ...string) (Output, error)`
  Runs the tool built at file with args in g's folder, with what a pinned
  tool's run gets (8): the target's variables, g's toolchain's go first on
  PATH and its GOROOT, GOPACKAGESDRIVER=off and no GOVERSION. Output is what
  it gave, whatever its exit code; the error says g's toolchain gave no folder.
- Produces: `func (g Go) runTool(ctx context.Context, file string, own, unset []string, args []string) (Output, error)`
  RunTool with own added to the environment and the variables named in unset
  removed, for golangci-lint's cache and its two removed variables in Run.
- Produces: `func (p Pinned) Run(ctx context.Context, g Go, t ledger.Tool, args ...string) (Output, error)`
  As today: what it builds, runs and returns, and the environment of the run,
  do not change.
- Produces: `func refuseRelative(dir, what string) error`
  As today, with what, the words that name the program, in place of t.Name.
- Produces: `func existingToolFile(path, what string) (file string, ok bool, err error)`
  As today, with what in place of t in the refusal's words.
- Produces: `func notGofloorsOwn(what, path string) error`
  As today: "<what> could not be had: <path> is not gofloor's own (its owner,
  its mode or its kind)"; what is "<name> <version>" for a pinned tool and the
  program's Name for an embedded one.

**Error surface** (the planner's audit of `BuildEmbedded` and `RunTool`):

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| no cache folder (`p.Err`) | expose | the check shows it as its `error`, as lint does | `TestBuildEmbeddedWithNoCacheFolder` |
| a tools' folder that is not absolute, or not gofloor's own | expose | the same handler; the folder is the machine's to repair | `TestBuildEmbeddedRefusesAFolderNotItsOwn` |
| no build toolchain, a source that cannot be written, a failed `go build`, a failed rename | aggregate | one "could not be had" error, with the Go command's lines | `TestBuildEmbeddedReportsAFailedBuild` |
| another run's rename won | mask | its file is gofloor's own and is used, as `Build` does | `TestTwoBuildsAtOnceGiveOneFile` |
| `RunTool`: the toolchain gave no folder | expose | the check reads it as that set's run that could not run | `TestRunToolWhenTheToolchainGivesNoFolder` |

Handlers callers must write: 1 (the check's `error` result; task 7).

**Delivers.** Task 1 delivers the build of a program from embedded source and the run of any built tool, with
`Run` unchanged in what it does. Its tests use `os.DirFS("testdata/hello")` as the source: a real
build under the toolchain under test with `floortest.Env` (the program needs no module, so
`GOPROXY=off` serves) gives a file of mode 0755 at `EmbeddedFolder(g, e)/hello` (`.exe` on Windows)
that runs and prints its arguments, and a second call uses it with no Go command started; a fake
`Exec` sees, during `go build`, a build folder holding `go.mod` and `main.go` under those names, the
arguments `build -mod=readonly -o <build folder>/hello .`, and `Build`'s environment and toolchain;
two sources that differ by one byte, two toolchains and a relative or missing tools' folder give the
folders V4 says; each row of the table above has its test; and `RunTool`'s environment holds what
`Run`'s held, without golangci-lint's own variables.

- [ ] **Step 1: Write the program `hello` and the failing tests**

`internal/tools/testdata/hello/`: `go.mod.txt` is `module example.com/hello`, an empty line, `go 1.26.0`;
`main.go`, gofmt-clean since form 4 of the gate reads `testdata`, is `package main` with the comment
`// Command hello prints each of its arguments on a line of its own.`, printing each of `os.Args[1:]`.

In `internal/tools/embedded_test.go`, package `tools`, beside `call`, `fake`, `lookup`, `installer`,
`goroot` and `skipUnlessOwnerAndModeAreChecked`: `var hello = Embedded{Name: "hello", Toolchain:
"go1.26.0", Source: os.DirFS("testdata/hello")}`; `func goBuild(calls *[]call) ExecFunc`, `fake` that
writes `built` at `argv[4]`, the path after `-o`, mode 0775 as under a umask of 002. Unless a test
says otherwise, `p` is `Pinned{Dir: floortest.ToolsDir(t)}`, `g` is `Go{Dir: "/m", Toolchain: "go1.27.3",
Exec: <its fake>}`, `exe` is `floortest.ExeSuffix()`; each `holds:` and bare expression is asserted.

```go
// TestAnEmbeddedProgramIsBuiltAndRuns: g is the real Go command, Go{Dir: t.TempDir(), Toolchain: floortest.Toolchain(t), Env: floortest.Env(t)}.
file, err := p.BuildEmbedded(ctx, g, hello) // holds: err == nil && file == filepath.Join(p.EmbeddedFolder(g, hello), "hello"+exe); mode 0755 off Windows
out, err := g.RunTool(ctx, file, "a", "b c") // holds: err == nil && out.Code == 0 && out.Stdout == "a\nb c\n"
g.Exec = fake(&calls, nil)                   // holds: BuildEmbedded gives file and nil again, and len(calls) == 0
// TestBuildEmbeddedRunsGoBuildWithTheFixedSettings: g.Env {"PATH=/bin", "GOOS=windows", "CGO_ENABLED=1"}; g.Exec sets held = floortest.Tree(t, dir), then answers as goBuild(&calls); b := calls[0].dir. Holds: err == nil, len(calls) == 1, and
file == filepath.Join(p.EmbeddedFolder(g, hello), "hello"+exe) && filepath.Dir(b) == p.EmbeddedFolder(g, hello) && strings.HasPrefix(filepath.Base(b), "build-")
maps.Equal(held, map[string]string{b: "", filepath.Join(b, "go.mod"): <go.mod.txt's bytes>, filepath.Join(b, "main.go"): <main.go's>})
slices.Equal(calls[0].argv, []string{"go", "build", "-mod=readonly", "-o", filepath.Join(b, "hello"+exe), "."})
// holds, once each in calls[0].env: GOTOOLCHAIN=go1.27.3, GOOS and GOARCH the host's, CGO_ENABLED=0, GOAMD64=v1, GOARM64=v8.0, GOWORK=off,
// GOFLAGS=-buildvcs=false, PATH=/bin, PWD=b; after it, the folder holds the file alone, 0755 off Windows
// TestTheEmbeddedFolder: x is Embedded{Name: "x", Toolchain: "go1.26.0", Source: src}, src the fstest.MapFS of "go.mod.txt" "module example.com/x\n", "a.go" "package x\n" and "a/b.go" "package b\n"; p.Dir is t.TempDir(); h is "-"+runtime.GOOS+"-"+runtime.GOARCH.
p.EmbeddedFolder(Go{Toolchain: "go1.27.3"}, x) == filepath.Join(p.Dir, "x@1c36b890e09f7dc4", "go1.27.3"+h)
p.EmbeddedFolder(Go{Toolchain: "go1.26.0"}, x /* Toolchain "go1.27.4" */) == filepath.Join(p.Dir, "x@1c36b890e09f7dc4", "go1.27.4"+h)
p.EmbeddedFolder(Go{Toolchain: "go1.27.3"}, x /* "a.go" "package y\n" */) == filepath.Join(p.Dir, "x@01e5e0a0c4cc8a9a", "go1.27.3"+h)
// holds: "" for x with Toolchain "devel", and for x in Pinned{Dir: "tools"}, Pinned{} and Pinned{Err: errors.New("no cache folder")}
// TestBuildEmbeddedWithNoCacheFolder: p is Pinned{Err: errors.New("neither $XDG_CACHE_HOME nor $HOME are defined")}, g.Exec fake(&calls, nil).
err.Error() == "hello could not be had: gofloor has no cache folder: neither $XDG_CACHE_HOME nor $HOME are defined" && len(calls) == 0
// TestBuildEmbeddedRefusesAFolderNotItsOwn: in t.Chdir(t.TempDir()), g.Exec fake(&calls, nil); no call in any case, no folder "tools" made.
err.Error() == `hello could not be had: the tools' folder "tools" is not an absolute path` // Pinned{Dir: "tools"}
err.Error() == `hello could not be had: the tools' folder "" is not an absolute path` // Pinned{}, hello with Toolchain "devel" (J34)
// then skipUnlessOwnerAndModeAreChecked(t): p.Dir made 0777, then 0700 with a file of mode 0666 at EmbeddedFolder's "hello"
err.Error() == "hello could not be had: " + p.Dir + " is not gofloor's own (its owner, its mode or its kind)" // then that file's path
// TestBuildEmbeddedReportsAFailedBuild: rows {e, exec, text, calls}; err.Error() begins with text, len(calls) == calls, and os.ReadDir(p.EmbeddedFolder(g, e)) gives no entry.
// pipe is hello with Source fstest.MapFS{"go.mod.txt": {Data: []byte("module example.com/hello\n")}, "main.go": {Mode: fs.ModeNamedPipe}}; the last row replaces rename, restored after.
{devel, fake(&calls, nil), "hello could not be built: no build toolchain for go1.27.3 and devel", 0},
{pipe, fake(&calls, nil), "hello could not be built with go1.27.3\n  CopyFS main.go: invalid argument", 0},
{hello, installer(&calls, 1, "main.go:3:1: syntax error\n"), "hello could not be built with go1.27.3\n  main.go:3:1: syntax error", 1},
{hello, installer(&calls, 0, ""), "hello could not be built with go1.27.3\n  ", 1}, // exit 0, no file: the system's error
{hello, goBuild(&calls), "hello could not be put in place\n  rename: no space left on device", 1}, // rename returns that error
// TestTwoBuildsAtOnceGiveOneFile (Review Focus 1): g.Exec calls Done and Wait on a sync.WaitGroup of 2, so that both builds are past
// the look for a built file, then writes "built whole" at argv[4]; two goroutines (done.Go) each call p.BuildEmbedded(ctx, g, hello).
errs == [2]error{} && files == [2]string{final, final} // final := filepath.Join(p.EmbeddedFolder(g, hello), "hello"+exe), reads "built whole", alone in its folder
// Then, the folder removed, rename writing "the other run's" at its target and returning errors.New("rename: access is denied"), and g.Exec goBuild(&calls): BuildEmbedded gives final, nil, that text.

// In pinned_test.go, after today's tests, which do not change:
// TestRunToolWhenTheToolchainGivesNoFolder: g.Exec answers {Code: 1, Stderr: "go: download go1.27.3 for linux/amd64: toolchain not available\n"}.
_, err := g.RunTool(ctx, "/t/deadexport")
// holds: err.Error() == "the toolchain go1.27.3 gave no folder of its own\n  go: download go1.27.3 for linux/amd64: toolchain not available" && len(calls) == 1
// TestRunToolsEnvironment: g.Env {"PATH=/bin", "GOVERSION=go1.20.0", "GOPACKAGESDRIVER=/x/driver", "GOROOT=/old", "GOOS=windows",
// "CGO_ENABLED=1", "GOLANGCI_LINT_CACHE=/elsewhere", "GOLANGCI_LINT_CACHEPROG=prog"}, g.Exec goroot(&calls, root, Output{Code: 3, Stderr: "boom\n"}).
out, err := g.RunTool(ctx, "/t/deadexport", "-tags=e2e", "./...") // holds: err == nil && out.Code == 3 && out.Stderr == "boom\n" && len(calls) == 2
// holds: calls[1].dir == "/m", calls[1].argv == {"/t/deadexport", "-tags=e2e", "./..."}, no GOVERSION, and once each: GOROOT=root,
// PATH=filepath.Join(root, "bin")+string(os.PathListSeparator)+"/bin", GOOS=linux, GOARCH=amd64, GOAMD64=v1, CGO_ENABLED=0, GOTOOLCHAIN=go1.27.3,
// GOPACKAGESDRIVER=off, PWD=/m, and as given GOLANGCI_LINT_CACHE=/elsewhere, GOLANGCI_LINT_CACHEPROG=prog
```

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/tools -run 'Embedded|TwoBuilds|RunTool'`
Expected (run on 2026-12-11, on a copy of `8995ba6`): FAIL, the test binary does not build:
`undefined: Embedded`, then `p.BuildEmbedded undefined (type Pinned has no field or method BuildEmbedded)`.

- [ ] **Step 3: Implement, each signature with its interface comment from the Interfaces block**

In `internal/tools/pinned.go`: `func (g Go) RunTool(ctx context.Context, file string, args ...string) (Output, error)`
and `func (g Go) runTool(ctx context.Context, file string, own, unset []string, args []string) (Output, error)`:
`Run`'s lines from `goRoot` to `g.exec()`, comments included, with `own` after today's variables,
`unset` after `GOVERSION`, and `goRoot`'s error as it is; `RunTool` passes nil, nil; `Run` sets
golangci-lint's two lists and wraps the error as today. `func refuseRelative(dir, what string) error`,
`func existingToolFile(path, what string) (file string, ok bool, err error)` and `func notGofloorsOwn(what, path string) error`
read `what` for `t`, given `t.Name` or `t.Name+" "+t.Version` as today's texts have them. `Pinned`'s
comment ends its first sentence ", and the programs it builds from gofloor's own source
(Embedded)", and names `BuildEmbedded` beside `Build`.

In `internal/tools/embedded.go`: `Embedded`, `BuildEmbedded` and `EmbeddedFolder`, the two taking the
folder from `place(p.Dir, g, ledger.Tool{Name: e.Name, Version: sourceHash(e.Source), Toolchain: e.Toolchain})`,
whose `<name>@<version>` is then V4's `<Name>@<h>`; `EmbeddedFolder` gives "" where `Folder` does.
`BuildEmbedded`, in this order, each error the Fixed texts' own, `notBuilt` the text
`e.Name + " could not be built with " + toolchain`, and `final` and `built` the folder's and the
build folder's `e.Name`, with `.exe` on Windows:

1. `p.Err` as `Run` words it; `refuseRelative(p.Dir, e.Name)`; `place`'s `!ok` as `Build`'s, less the version.
2. As `Build`, with `e.Name` for words: the tools' folder's refusal, `removeOldBuilds`,
   `existingToolFile(final, e.Name)`, `os.MkdirAll(folder, 0o700)`, `os.MkdirTemp(folder, "build-*")`.
3. `writeSource(build, e.Source)`; its error is `failure(notBuilt, Output{Code: -1, Err: err})`.
4. `Go{Dir: build, Toolchain: toolchain, Env: g.Env, Exec: g.Exec}.OnHost(ctx, false, "build", "-mod=readonly", "-o", built, ".")`:
   no `GOBIN`, no `-trimpath` (W2).
5. As `Build`: the stat of `built`, the chmod to 0755 and `rename(built, final)` with its mask, the
   last two failing as `e.Name + " could not be put in place"`.

Unexported, each with a comment that says what it gives:
- `func sourceHash(src fs.FS) string`, V4's `<h>`: the paths of src's entries that are not folders,
  from `fs.WalkDir`, sorted with `slices.Sort` (the walk gives `a/b.go` before `a.go`); for each, its
  length as 8 bytes big-endian (`binary.BigEndian.AppendUint64`), the path, the content's length so
  and the content (`fs.ReadFile`, or the error's text for a file it cannot read); the first 16
  hexadecimal digits of the SHA-256 of it all.
- `func writeSource(dir string, src fs.FS) error`: `os.CopyFS(dir, src)`, then `os.Rename` (not the
  tests' `rename`) of `go.mod.txt` to `go.mod` and of `go.sum.txt`, when there is one, to `go.sum`.

- [ ] **Step 4: Run the tests to see them pass**

Run: `go test ./internal/tools`, then `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./internal/tools`.
Expected: `ok  	github.com/nzneit/gofloor/internal/tools` from both, nine tests `PASS` under
`-run 'Embedded|TwoBuilds|RunTool' -v`. Run on 2026-12-11 on a copy under go1.27.4, `-race` too, all
but the tests that build the pinned tools: as expected. Under go1.26.0 only `hello`'s build ran.

- [ ] **Step 5: Run the gate**

Global Constraints, "The gate", forms 1 to 4 (P1 is merged, so they pass on the branch); the copy's
command has no copy to write before task 6. Form 2 still prints `Suppressions in this repo: 2`; its
`crap` line judges `BuildEmbedded`'s 22 branches, as many as `Build`'s, of which step 1's tests ran
88.9% in the trial (run on 2026-12-11): `crap` refuses 22 branches only below 74.5%.

- [ ] **Step 6: Commit**

`git add internal/tools/embedded.go internal/tools/embedded_test.go internal/tools/pinned.go internal/tools/pinned_test.go internal/tools/testdata/hello/go.mod.txt internal/tools/testdata/hello/main.go`,
then Global Constraints' commit, its message file `Build a program from source that gofloor embeds,
in the tools' folder, and run any built tool as a pinned tool is run`, a blank line, `## Error
surface`, this task's table and its Handlers line.

### Task 2: `repo`: the test of every compiling set, and the internal imports

Spec: section 6.3, the run's step 4 and the paragraph on the internal packages that other modules
import; section 6.4, `checks` and `repo` or `cmd/floor`; section 4.1, the internal test; section
4.2, item 4; section 4.3. Review Focus 5.

**Files:**
- Modify: `internal/repo/tags.go` (`TagPlan.InEverySet`)
- Create: `internal/repo/imports.go` (`InternalImports`, `isInternal`)
- Modify: `internal/checks/lint.go` (`keepUnused` asks `InEverySet`; its behaviour does not change)
- Test: `internal/repo/tags_test.go`
- Test: `internal/repo/imports_test.go`
- Test: `internal/repo/isinternal_test.go` (package `repo`, for the unexported `isInternal`)

**Interfaces:**
- Consumes: `TagPlan.Sets`, `TagPlan.Compiles`; `Repo.Modules`, `Module.Path`, `Module.Dir`,
  `Module.GoMod.Module`, `Module.BuildFiles`; `go/parser.ParseFile` with `parser.ImportsOnly`.
- Produces: `func (p TagPlan) InEverySet(file string, holds func(set int) bool) bool`
  Reports whether holds is true for each set of Sets that compiles file, a
  slash path from the module's folder, by Compiles; a file absent from
  Compiles takes every set (W13, J10). The one test of "every set that
  compiles its file" that lint's suppressions and deadexport's findings share.
- Produces: `func InternalImports(r *Repo) map[string][]string`
  For each module of r, by its Path, the sorted import paths of its own
  packages that are internal by isInternal, r's first module being the root,
  and that a Go file of another module of r imports; no entry for none. A path
  is the module's own when its module path is the longest of r's that the
  path is or begins with before "/". Reads each BuildFiles file's import
  block; one it cannot read or parse is skipped (V11).
- Produces: `func isInternal(path, module, root string) bool`
  Reports whether path is internal by the test of the deadexport design's
  section 4.1: an element internal of it counts when the path before that
  element is root or module, or begins with one of them followed by "/"; an
  empty root or module matches nothing. The program holds the same test (V27).
- Produces: `func (r *lintRuns) keepUnused(tags repo.TagPlan)`
  As today: it adds each suppression that the runs of every set compiling its
  file reported as matching nothing.

**Error surface** (the planner's audit of `InternalImports`):

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| a file that cannot be read, or whose import block does not parse | mask | skipping can only leave out an importer, so it adds findings and never passes a module (section 6.3) | `TestAFileThatDoesNotParseIsSkipped` |
| a module whose `go.mod` could not be read | define-out | it owns no package, since it has no path; its files still count as importers; when it is the root, the root's path is empty and matches nothing, which can only leave a path out (V26, V27) | `TestAModuleWithNoPathOwnsNothing` |

Handlers callers must write: 0.

**Delivers.** Task 2 delivers the two seams of section 6.4 that are `repo`'s. `InEverySet`'s tests hold a file
that sets 0 and 2 compile against predicates true for both, for one, and for none, a file absent from
`Compiles` against every set, and a plan with no set; `lint`'s tests of unused suppressions pass with
no test file changed. `InternalImports`' tests load, with `repo.Load`, repositories written by
`floortest.WriteModule`: a nested module whose `main.go` imports the root's `internal/a` gives
`{".": ["example.com/r/internal/a"]}`; the root's import of its own internal package, and an
import with no element `internal` (`example.com/r/internalx`), give nothing; an import of a path
under a nested module's path belongs to that module; the root's import of a package of a nested
module in its `internal/` folder gives that module the path (section 4.1); an import of a package
whose element `internal` stands in the root module's own path gives nothing, since it is API (section
4.1); an import in a `_test.go` file behind
`//go:build e2e` counts (`TestAnImportInATaggedTestFileCounts`, Review Focus 5); two importers of one path give it once; and each row of
the table above has its test. `TestIsInternal` holds V27's table, row for row. The rows that
section 4.1 and an unknown root add are derived from V27's table (Run, T13), not run as a scan.

- [ ] **Step 1: Write the failing tests**

`TestInEverySet` goes in `tags_test.go`, whose other tests, and `lint`'s, do not change; the rest
in `internal/repo/imports_test.go`, package `repo_test`, with `const pathA, pathB, pathC =
"example.com/r/internal/a", "example.com/r/internal/b", "example.com/r/n/internal/c"`;
`func importing(paths ...string) string`, a file of `package main` importing each path as `_`; and
`func repoOf(t *testing.T, files map[string]string) *repo.Repo`: `repo.Load` of what
`floortest.WriteModule` writes, the module `example.com/r` (`go 1.26.0`) with `internal/a/a.go`, its
nested module `n`, `example.com/r/n`, with `n/internal/c/c.go`, and files over them (`maps.Copy`). A
row `files: want` holds `reflect.DeepEqual(repo.InternalImports(repoOf(t, files)), want)`.

```go
// TestInEverySet: p := TagPlan{Sets: [][]string{{}, {"e2e"}, {"x"}}, Compiles: map[string][]int{"a.go": {0, 2}}} and
// in := func(sets ...int) func(int) bool { return func(i int) bool { return slices.Contains(sets, i) } }; each row holds p.InEverySet(file, holds) == want.
{"a.go", in(0, 2), true}, {"a.go", in(0), false}, {"a.go", in(2), false}, {"a.go", in(), false},
{"free.go", in(0, 1, 2), true}, {"free.go", in(0, 2), false}, // absent from Compiles: every set (W13, J10)
TagPlan{}.InEverySet("a.go", func(int) bool { t.Error("holds was asked with no set"); return false }) == true
// TestInternalImports:
{"n/main.go": importing(pathA)}: {".": {pathA}},
{"n/main.go": importing(pathB, pathA), "n/x.go": importing(pathA)}: {".": {pathA, pathB}}, // once each, sorted
{"main.go": importing(pathA), "n/main.go": importing("example.com/r/internalx")}: nil, // its own; no element internal
{"main.go": importing(pathC)}: {"n": {pathC}}, // the longest module path, though example.com/r begins it too
{"internal/x/go.mod": "module example.com/r/internal/x\n\ngo 1.26.0\n", "internal/x/shared/shared.go": "package shared\n",
	"main.go": importing("example.com/r/internal/x/shared")}: {"internal/x": {"example.com/r/internal/x/shared"}}, // the root's path decides (4.1)
{"go.mod": "module corp.example/internal/billing\n\ngo 1.26.0\n", "client/client.go": "package client\n",
	"n/main.go": importing("corp.example/internal/billing/client")}: nil, // internal stands above the root module: API (4.1)
// TestAnImportInATaggedTestFileCounts (Review Focus 5):
{"n/e2e_test.go": "//go:build e2e\n\n" + importing(pathA)}: {".": {pathA}}
// TestAFileThatDoesNotParseIsSkipped: after the load, n/gone.go is removed and a folder made at its path.
{"n/block.go": "package main\n\nimport (\n\t_ \"" + pathA + "\"\n\t_ \"unterminated\n)\n", "n/body.go": importing(pathB) + "\nfunc main() {\n",
	"n/gone.go": importing("example.com/r/internal/z")}: {".": {pathB}}
// TestAModuleWithNoPathOwnsNothing: n's go.mod has a second go line; r.Modules[1].GoModErr != nil holds too.
{"n/go.mod": "module example.com/r/n\n\ngo 1.26.0\n\ngo 1.27.0\n", "main.go": importing(pathC), "n/main.go": importing(pathA)}: {".": {pathA}}
{"go.mod": "module example.com/r\n\ngo 1.26.0\n\ngo 1.27.0\n", "internal/x/go.mod": "module example.com/r/internal/x\n\ngo 1.26.0\n",
	"internal/x/shared/shared.go": "package shared\n", "n/main.go": importing("example.com/r/internal/x/shared")}: nil, // the root's path is not known (V26)
// TestIsInternal (isinternal_test.go, package repo): for each row of V27's table, isInternal(path, module, root) == internal.
```

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/repo -run 'InEverySet|InternalImports|TaggedTestFile|DoesNotParse|NoPath|IsInternal'`
Expected: FAIL, the test binary does not build: `p.InEverySet undefined (type TagPlan has no field
or method InEverySet)` (run on 2026-12-11, on a copy), then `undefined: repo.InternalImports` and
`undefined: isInternal` (not run).

- [ ] **Step 3: Implement, in `internal/repo/tags.go`, `internal/checks/lint.go` and `internal/repo/imports.go`**

`func (p TagPlan) InEverySet(file string, holds func(set int) bool) bool`, after `Untagged`, with its
interface comment from the Interfaces block: it asks holds of each set of `Compiles[file]`, or of
each index of `Sets` for a file absent from it, and is false at the first false. `keepUnused` keeps its
comment; its loop's body is the README's
`if tags.InEverySet(key.file, func(i int) bool { return r.read[i] && by[i] }) { r.add(...) }`.

`func InternalImports(r *Repo) map[string][]string` and
`func isInternal(path, module, root string) bool`, each with its interface comment, and
`func importsOf(host string) []string`, commented: the import paths of the file at host,
`strconv.Unquote`d; nil when `os.Stat` gives no regular file (a named pipe would block the read, as
`readGoFiles` knows), when `os.ReadFile` fails, or when `parser.ParseFile` with `ImportsOnly` errs,
though it gives the imports before the error (run on 2026-12-11: two, and `string literal not
terminated`, for `n/block.go`'s text; no error for `n/body.go`'s). In `InternalImports`, a path's
owner is the module, of those with `GoModErr` nil and a `GoMod.Module`, whose module path q is the
longest with `path == q` or `strings.HasPrefix(path, q+"/")`; root is `r.Modules[0]`'s
`GoMod.Module` when its `GoModErr` is nil, else "". For each module m and each p of
`m.BuildFiles()`, each path of `importsOf(filepath.Join(m.Dir, filepath.FromSlash(p)))` that has an
owner q, with `isInternal(path, q, root)`, goes to that owner, unless q is m's own module path. Each owner's
paths, once each and sorted, go under its `Path`, in a map made at its first entry: nil for none.

- [ ] **Step 4: Run the tests to see them pass**

Run: `go test ./internal/repo ./internal/checks`
Expected: `ok  	github.com/nzneit/gofloor/internal/repo` and
`ok  	github.com/nzneit/gofloor/internal/checks` (run on 2026-12-11 on a copy, `-race` too).

- [ ] **Step 5: Run the gate**

Global Constraints, "The gate", forms 1 to 4 (P1 is merged, so they pass on the branch); the copy's
command has no copy to write before task 6. Form 2 still prints `Suppressions in this repo: 2`.

- [ ] **Step 6: Commit**

`git add internal/repo/tags.go internal/repo/tags_test.go internal/repo/imports.go internal/repo/imports_test.go internal/repo/isinternal_test.go internal/checks/lint.go`,
then Global Constraints' commit, its message file `Give repo the test of every tag set that compiles
a file, which lint now asks, and the scan of the internal packages other modules import`, a blank
line, `## Error surface`, this task's table and its Handlers line.

## Alternatives considered

In `README.md`, under the same heading: `internal/tools` and `internal/repo`.
