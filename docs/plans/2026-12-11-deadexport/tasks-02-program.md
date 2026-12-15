# Tasks 3 to 5: the program, the nested module `deadexport/`

Read `README.md` first. Spec: sections 3 (deadcode and RTA), 4.1, 4.2, 4.5, 5.5 (a module that
nothing can call into), 6.1 (the first bullet) and 6.2, whole; trials 1, 2, 8, 10 and 13 and the
judge's T1 to T7; the runs of the review of 2026-12-12 (section 10); section 15's items on the
program. Choices V1, V2, V8, V14, V15, V17, V21, V26 to V29. The
prototype, the independent judge's `dx2/main.go` in the session's scratch folder, guides the size
and the parts; it is not the program to build (section 15).

The three tasks build one module, `github.com/nzneit/gofloor/deadexport`, `package main`, which
gofloor's own floor checks from task 3's commit: `tidy`, `compromised`, `build`, `lint`,
`vulnerabilities`, `test` (with the race detector) and `crap` on its code, and from task 8
`deadexport`. Its tests are those of V17's first half. Each writes its modules from strings
(`writeModule`), so that no file named `go.mod` stands below the module's root (V2), and runs `run`
in process with the target's variables (`judge`, V21). No test module holds a method with type
parameters, since these tests are built by the job's Go (V21); task 9's fixture proves task 4's rule
for one (V28). No copy exists before task 6, so these tasks
change no file outside `deadexport/`.

### Task 3: The program: load, what is judged, roots of programs and tests, the document

Spec: sections 3, 4.1 and 6.2, whole (the internal test, and `-root`); section 4.2, items 1 and 2,
and item 4's "not judged"; section 5.5, the paragraphs on a module that nothing can call into;
trials 10 and 13; the judge's T5, T6; the review's F1 and the fold-in's runs (section 10). Review
Focus 2 and 3.

**Files:**
- Create: `deadexport/go.mod` (V1: `module github.com/nzneit/gofloor/deadexport`, `go 1.26.0`, the
  `toolchain` line of gofloor's `go.mod`, the three requirements of Global Constraints)
- Create: `deadexport/go.sum` (as `go tool floor fix`'s `go mod tidy` writes it)
- Create: `deadexport/main.go` (the package comment, `main`, `run`, `document`, `position`,
  `finding`)
- Create: `deadexport/load.go` (`analysis`, `load`, `analysis.document`)
- Create: `deadexport/candidates.go` (`candidate`, `analysis.candidates`, `isInternal`, the names
  of test functions)
- Create: `deadexport/roots.go` (`analysis.roots`)
- Test: `deadexport/module_test.go` (`writeModule`, `judge`, `targetEnv`, `found`)
- Test: `deadexport/main_test.go`
- Test: `deadexport/candidates_test.go`
- Test: `deadexport/roots_test.go`

**Interfaces:**
- Consumes: `golang.org/x/tools/go/packages`, `go/ssa`, `go/ssa/ssautil`, `go/callgraph/rta`
  (v0.53.0).
- Produces: `module github.com/nzneit/gofloor/deadexport`
  gofloor's analysis program for the check deadexport (6.1): one run judges
  one tag set of one module and prints what is judged, how many roots the
  analysis starts from, and each judged function no root reaches (6.2). It
  writes nothing, has no telemetry, and starts only go/packages' go list.
- Produces: `func run(dir string, env []string, args []string, stdout, stderr io.Writer) int`
  The whole program; main calls it with "", nil, the command line and the
  standard streams. It reads -tags, -root, each -api and the patterns (6.2),
  loads them in dir ("" the working folder) with env (nil this process's),
  writes the document to stdout and returns 0; 1 when the packages did not
  load or the document could not be written, 2 for arguments it does not
  accept, an empty -root among them (V15, V26); each with the cause on stderr.
- Produces: `type document struct { Judged []position; Roots int; Findings []finding }`
  The document of 6.2, JSON names judged, roots and findings: each candidate's
  position, the number of distinct roots, and each candidate no root reaches;
  both lists in file, line, column order, and [] rather than null when empty.
- Produces: `type position struct { File string; Line, Col int }`
  Where a function's name stands: File absolute, Line and Col from 1, the
  file's own place whatever a //line comment says (V8); JSON file, line, col.
- Produces: `type finding struct { position; Name string }`
  A candidate no root reaches: its position, and Name as 5.2 prints it, the
  function's name or Type.Method, without * or type parameters (V14).
- Produces: `type analysis struct { prog *ssa.Program; initial []*packages.Package; module, root string; api map[string]bool }`
  One load of one module for one tag set: its SSA program, built with generic
  functions instantiated; the packages the patterns named, test variants
  included; the module's path and the root module's, from -root; and the
  import paths that -api names.
- Produces: `func load(dir string, env []string, tags, root string, api, patterns []string) (*analysis, error)`
  Loads patterns with their tests, syntax and types under tags, as deadcode
  -test does, and builds the SSA program. The error's lines are the load's,
  or each package error's, for stderr; one package error fails the load (6.2).
- Produces: `type candidate struct { fn *ssa.Function; finding }`
  A function that 4.1 judges: its SSA function, and its finding if no root
  reaches it.
- Produces: `func (a *analysis) candidates() []candidate`
  The functions 4.1 judges, each once by position: exported, of any receiver
  (D6), declared in a package of the module that isInternal finds internal or
  that is named main, and not named by -api; outside testdata and generated
  files; and not a function that go test runs by its name.
- Produces: `func isInternal(path, module, root string) bool`
  Reports whether path is internal by section 4.1's test: an element internal
  of it counts when the path before that element is root or module, or begins
  with one of them followed by "/"; an empty root or module matches nothing.
  gofloor's scan of import blocks holds the same test (V27).
- Produces: `func (a *analysis) roots() []*ssa.Function`
  The roots of 4.2 for this tag set, each once: in this task each main
  package's init and main, test mains included (items 1, 2); task 4 adds
  apiRoots and task 5 linkRoots, each by one call here.
- Produces: `func (a *analysis) document() document`
  The run's document: the candidates' positions, the number of roots, and
  each candidate that RTA from the roots does not reach; with no root, RTA
  does not run and every candidate is a finding (5.5, D7).
- Produces: `func writeModule(t *testing.T, files map[string]string) string`
  Writes files, by slash path, into a new t.TempDir() and returns the folder;
  adds a go.mod of "module example.com/m" and "go 1.26.0" unless files hold one.
- Produces: `func judge(t *testing.T, dir string, flags ...string) document`
  Runs run in dir with targetEnv(), -root=example.com/m unless flags give a
  -root, flags and "./...", and gives the document it printed; fails t unless
  it exits 0 and prints exactly one document.
- Produces: `func targetEnv() []string`
  This process's environment with GOOS=linux, GOARCH=amd64, GOAMD64=v1,
  CGO_ENABLED=0, GOFLAGS=-buildvcs=false, GOWORK=off and GOPROXY=off, as gofloor
  runs the program, so that each test holds on every host (V21).
- Produces: `func found(d document, dir string) []string`
  Each finding of d as "<slash path from dir>:<line>:<col> <name>", in the
  document's order: the form the tests compare.

**Error surface** (the planner's audit of `run` and `load`):

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| the packages do not load, or one has an error | expose | gofloor shows the lines and reads exit 1 as a run that could not run (6.2) | `TestAModuleThatDoesNotCompileExitsOne` |
| an argument it does not accept, a missing or empty `-root` among them | expose | exit 2, which gofloor reads the same way (V15, V26) | `TestAnUnknownFlagExitsTwo` |
| the document cannot be written to standard output | expose | exit 1 with the cause on stderr, which gofloor reads as a run that could not run (V15) | `TestAFailedWriteExitsOne` |
| no root in the set | define-out | not an error: every candidate is a finding and `roots` is 0 (5.5) | `TestNoRootMakesEveryCandidateAFinding` |

Handlers callers must write: 1 (gofloor's reading of a run; task 7).

**Delivers.** Task 3 delivers the module and its program for the roots of programs and tests, and the module
passes gofloor's floor from this commit. Its tests: trial 13's module gives exactly
`internal/greet/greet.go:11:6 Farewell`, `judged` at 5:6 and 11:6, and a positive `roots`; trial 10's
benchmark, fuzz test and example with an `// Output:` line call, an example with none does not, so the
function it calls is a finding and the example is no candidate; `TestMain` and an example with
`// Unordered output:` call (section 4.2, item 2: Run, the review of 2026-12-12); `Test_x` is a test's name and
`Testing` is a candidate (section 4.1); an exported function of a `main` package is judged, and so
is a name `go test` runs outside a test file (`TestAnExportedFunctionOfAMainPackageIsJudged`); an exported method of an unexported type that nothing calls,
and the judge's T6 function called only by such a method, are both findings (D6); a function in a generated
file and one in a `testdata` package that a test imports are no candidates; a package that `-api`
names has no candidate; a dead method of a generic type used through two instances is one finding,
`List.Push` (`TestADeadMethodOfAGenericTypeIsOneFinding`, Review Focus 2); an external test package's helper that no test calls is a finding and
the one a test calls is not (`TestHelpersOfAnExternalTestPackage`, Review Focus 3); a function after a `//line` comment is found at the
file's own line; the document's JSON names, order and empty lists; section 4.1's internal test,
V27's table (`TestTheInternalTest`), and the root's say on an element `internal` in the module's own
path: the module `corp.example/internal/billing` judges nothing with `-root` its own path, and
reports `Client.Refund` with `-root=corp.example` (`TestTheRootDecidesAnElementInternalInTheModulesPath`;
T11); and each row of the table above.

- [ ] **Step 1: Write `go.mod`, the test helpers and the failing tests**

`deadexport/go.mod` (V1), its parts apart by empty lines: `module github.com/nzneit/gofloor/deadexport`;
`go 1.26.0`; gofloor's `toolchain` line (`toolchain go1.27.5`, from P1);
`require golang.org/x/tools v0.53.0`; and a `require` block of `golang.org/x/mod v0.43.0 // indirect`
and `golang.org/x/sync v0.25.0 // indirect`. `go mod tidy` keeps it so once the code imports x/tools
(run on 2026-12-11, with the prototype's code).

`deadexport/module_test.go`: `func writeModule(t *testing.T, files map[string]string) string`,
`func judge(t *testing.T, dir string, flags ...string) document`, `func targetEnv() []string` and
`func found(d document, dir string) []string`, each with its interface comment from the Interfaces
block, `t.Helper()` first where it takes `t`. `judge` decodes standard output with a
`json.Decoder` and `DisallowUnknownFields`, and a second `Decode` must give `io.EOF`; `targetEnv`
appends to `os.Environ()`, since `os/exec` keeps a name's last value; `found` writes the file
relative to `dir` (`filepath.Rel`, then `filepath.ToSlash`), or as it is when `Rel` fails.

Every test file is `package main`; every test calls `t.Parallel()`, since each load reads the
standard library from source (V21). Each module is a `map[string]string` of raw strings, named as below, in the
test file of the tests that use it (`bare`, `runs` and `skip`, which tests of several files use, in
`main_test.go`), written by this rule, which tasks 4 and 5 use too: line 1 `package <name>`;
then, when the file imports, one line, `import "<path>"` or `import ("<a>"; "<b>")`, `internal/x`
meaning `example.com/m/internal/x`; then the declarations in the order given, one to a line, each
body on its line (the shortest that type-checks where none is given); no empty line. A `main.go`
given as main: `<statements>` imports what they name and is `func main() { <statements> }`. The
positions below follow from the rule. On these modules the prototype, with the file's own positions
(V8), printed each finding below and no other, but `ExampleByBare` in `runs`, which 4.1 does not
judge, and nothing in `bare`, which has no root; a module of its own with a program held its `//line`
case (run on 2026-12-11). On `billing`, a copy of the prototype that applies section 4.1's test from
`-root` printed both of its test's answers (T11). The names `go test` runs, the case with no root and the document are
expected, not run; that `TestMain` and an example with `// Unordered output:` are roots was run by
the review of 2026-12-12 with the prototype.

| Module | Files |
| --- | --- |
| `row` (trial 13) | main: `_ = greet.Greeting("floor")`; `internal/greet/greet_test.go`: `func TestGreeting(t *testing.T) { _ = Greeting("floor") }`; `internal/greet/greet.go`, the row fixture's text: line 1 `// Package greet builds the lines the program prints.`, line 2 `package greet`, `func Greeting(name string) string {` at line 5 and `func Farewell(name string) string {` at line 11, each with its comment above and its body and brace on the two lines below |
| `runs` (trial 10) | `internal/w/w.go`: `func <Name>() {}` for `ByBenchmark`, `ByFuzz`, `ByExample`, `ByUnordered`, `ByTestMain`, `ByTestX`, `ByBare` and `ByTesting`; `internal/w/w_test.go`, importing `testing`: `func TestMain(m *testing.M) { ByTestMain(); m.Run() }`, `func BenchmarkB(b *testing.B) { ByBenchmark() }`, `func FuzzF(f *testing.F) { ByFuzz() }`, `func Test_x(t *testing.T) { ByTestX() }`, `func Testing() { ByTesting() }` (line 7), `func ExampleByBare() { ByBare() }`, then `ExampleByExample` and `ExampleByUnordered`, each on four lines: `func <Name>() {`, the call of `ByExample` or `ByUnordered`, the line `// Output:` or `// Unordered output:`, and `}` |
| `recv` (D6; the judge's T6) | main: `d.Use()`; `internal/d/d.go`: `type hidden struct{}`, `func (hidden) Orphan() { OnlyByOrphan() }`, `func OnlyByOrphan() {}`, `func Use() { var h hidden; _ = h }` |
| `skip` | `internal/g/g.go`: `// Code generated by hand. DO NOT EDIT.`, `package g`, `func Generated() {}`; `internal/g/g_test.go`, importing `testing` and `internal/g/testdata/helper`: `func TestG(t *testing.T) { helper.Used() }`; `internal/g/testdata/helper/helper.go`: `func Used() {}`, `func Unused() {}` |
| `bare` | `internal/a/a.go`: `package a`, `//line other.go:100`, `func A() {}`; `internal/b/b.go`, importing `internal/a`: `func B() { a.A() }` |
| `generic` (this plan's T6; Review Focus 2) | main: `_ = list.New[int]().Len() + list.New[string]().Len()`; `internal/list/list.go`: `type List[T any] struct{ items []T }`, `func New[T any]() *List[T]`, `func (l *List[T]) Len() int`, `func (l *List[T]) Push(v T) { l.items = append(l.items, v) }` |
| `ext` (T7) | main: `_ = greet.Hello()`; `internal/greet/greet.go`: `func Hello() string`; `internal/greet/greet_test.go`, `package greet_test`, importing `testing` and `internal/greet`: `func Want() string`, `func Unused() string`, `func TestHello(t *testing.T) { _ = greet.Hello() + Want() }` |
| `broken` | `internal/x/x.go`: `func F() int { return missing() }` |
| `mainpkg` | `cmd/app/main.go`, `package main`: `func main() { Used() }`, `func Used() {}`, `func Unused() {}`, `func TestLike() {}` |
| `billing` (the review's F1; T11) | `go.mod`: `module corp.example/internal/billing`, `go 1.26.0`; `client/client.go`: `type Client struct{}`, `func New() *Client`, `func (c *Client) Charge(cents int) int`, `func (c *Client) Refund(cents int) int`; `cmd/billingd/main.go`, `package main`, importing `corp.example/internal/billing/client`: `func main() { _ = client.New().Charge(1) }` |

The tests. "Found" is `found(d, dir)` by `slices.Equal`; `<g>` is
`filepath.Join(dir, "internal", "greet", "greet.go")`:

| Test (file) | Module, flags | Wants |
| --- | --- | --- |
| `TestTheRowsFixtureGivesFarewell` (`roots_test.go`) | `row` | found `internal/greet/greet.go:11:6 Farewell`; `d.Judged` is `{<g>, 5, 6}`, `{<g>, 11, 6}`; `d.Roots > 0` |
| `TestWhatGoTestRunsCalls` (`roots_test.go`) | `runs` | found `internal/w/w.go:8:6 ByBare`, `internal/w/w.go:9:6 ByTesting`, `internal/w/w_test.go:7:6 Testing` |
| `TestTheNamesGoTestRunsAreNotJudged` (`candidates_test.go`) | `runs` | `len(d.Judged) == 9`: `w.go`'s lines 2 to 9, then `w_test.go`'s 7:6 alone |
| `TestAnExportedFunctionOfAMainPackageIsJudged` (`candidates_test.go`) | `mainpkg` | found `cmd/app/main.go:4:6 Unused`, `cmd/app/main.go:5:6 TestLike`: a name `go test` runs is judged outside a test file; `len(d.Judged) == 3` (derived, not run) |
| `TestAMethodOfAnyReceiverIsJudged` (`candidates_test.go`) | `recv` | found `internal/d/d.go:3:15 hidden.Orphan`, `internal/d/d.go:4:6 OnlyByOrphan` |
| `TestGeneratedFilesAndTestdataAreNotJudged` (`candidates_test.go`) | `skip` | `len(d.Judged) == 0`, `d.Roots > 0` |
| `TestAPackageThatAPINamesHasNoCandidate` (`candidates_test.go`) | `bare`, `-api=example.com/m/internal/a` | found `internal/b/b.go:3:6 B`; `B`'s position alone judged |
| `TestADeadMethodOfAGenericTypeIsOneFinding` (`candidates_test.go`) | `generic` | found `internal/list/list.go:5:19 List.Push` |
| `TestHelpersOfAnExternalTestPackage` (`roots_test.go`) | `ext` | found `internal/greet/greet_test.go:4:6 Unused` |
| `TestNoRootMakesEveryCandidateAFinding` (`roots_test.go`) | `bare` | `d.Roots == 0`; found `internal/a/a.go:3:6 A`, `internal/b/b.go:3:6 B`: `B` calls `A`, but RTA did not run |
| `TestAFunctionAfterALineCommentIsFoundAtItsOwnLine` (`main_test.go`) | `bare` | `d.Judged[0]` is `{filepath.Join(dir, "internal", "a", "a.go"), 3, 6}`, not `other.go`'s line 100 |
| `TestTheDocumentsNamesOrderAndEmptyLists` (`main_test.go`) | `bare`; `skip` | on `bare`'s standard output, decoded into maps, the keys are exactly `findings`, `judged`, `roots`; of a judged entry `col`, `file`, `line`; of a finding those and `name`; `a.go` is judged before `b.go`; `skip`'s output holds `"judged":[]` and `"findings":[]` |
| `TestAModuleThatDoesNotCompileExitsOne` (`main_test.go`) | `broken`, by `run` | exit 1; standard output empty; standard error holds `x.go:2:23: undefined: missing` (the prototype's line after the file's path: run on 2026-12-11) |
| `TestAnUnknownFlagExitsTwo` (`main_test.go`) | `run` in `t.TempDir()`, with `-nope -root=example.com/m ./...`, then with `-tags= -root=example.com/m` alone, then with `-tags= ./...` | exit 2 each; standard output empty, standard error not; the third's standard error holds `deadexport: no root module path (-root)` |
| `TestAFailedWriteExitsOne` (`main_test.go`) | `bare`, by `run`, its standard output an `*os.File` closed before the call | exit 1; standard error holds `file already closed` |
| `TestTheInternalTest` (`candidates_test.go`) | none: `isInternal` on each row of V27's table | each row's answer |
| `TestTheRootDecidesAnElementInternalInTheModulesPath` (`candidates_test.go`) | `billing`, `-root=corp.example/internal/billing`; then `-root=corp.example` | first no finding and `len(d.Judged) == 0`: the element stands above the root module, so `client` is API (section 4.1); then found `client/client.go:5:18 Client.Refund` and `len(d.Judged) == 3` |

- [ ] **Step 2: Run the tests to see them fail**

Run, in `deadexport/`: `go test ./...`.
Expected, not run with these tests: `FAIL	github.com/nzneit/gofloor/deadexport [build failed]`, with
`undefined: run` among the compiler's lines, as a stub test with this `go.mod` and no `go.sum` gave
(run on 2026-12-11): no test file imports x/tools.

- [ ] **Step 3: Write `main.go` and `load.go`**

`main.go`: the package comment is the module's interface comment, then "Every bare section number in
this module is one of the deadexport design, docs/specs/2026-12-09-dead-exports-design.md."; `main`
is `os.Exit(run("", nil, os.Args[1:], os.Stdout, os.Stderr))`;
`func run(dir string, env []string, args []string, stdout, stderr io.Writer) int`,
`type document struct { Judged []position; Roots int; Findings []finding }`,
`type position struct { File string; Line, Col int }` and `type finding struct { position; Name string }`,
each with its interface comment; JSON tags `judged`, `roots`, `findings`, `file`, `line`, `col`,
`name`, the embedded `position` untagged, so that its fields are promoted. `run`, in this
order: a `flag.FlagSet` named `deadexport`, `flag.ContinueOnError`, output `stderr`, with `-tags` and
`-root` (strings) and `-api` (`FlagSet.Func`, appending each value); a parse error, an empty `-root`
(`deadexport: no root module path (-root)`), or no pattern after the
flags (`deadexport: no package pattern`), returns 2; `load`'s error, its text and a line break, 1; the
error of `json.NewEncoder(stdout).Encode(a.document())`, `deadexport: <error>`, 1 (the error table's write row);
else 0. Writes to `stderr` are `_, _ = io.WriteString(...)`, as `internal/report` writes: `errcheck`
refuses an unchecked `fmt.Fprintln` to an `io.Writer`.

`load.go`: `type analysis struct { prog *ssa.Program; initial []*packages.Package; module, root string; api map[string]bool }`,
`func load(dir string, env []string, tags, root string, api, patterns []string) (*analysis, error)` and
`func (a *analysis) document() document`, each with its interface comment, and
`func (a *analysis) at(p token.Pos) position`, "at gives the file's own place of p, whatever a //line
comment says (V8).", from `a.prog.Fset.PositionFor(p, false)`. `load`: `packages.Load` with
`Config{Mode: packages.LoadAllSyntax | packages.NeedModule, Tests: true, Dir: dir, Env: env, BuildFlags: []string{"-tags=" + tags}}`;
its error as it is; then the `Error()` of each error of each package (`packages.Visit`), one to a
line, in one `errors.New`; `module`, the `Module.Path` of the first package that has one; `root`,
as given; then
`ssautil.AllPackages(initial, ssa.InstantiateGenerics)` and `prog.Build()`, as deadcode builds.
`document`:

1. `cands := a.candidates()`; `roots := a.roots()`.
2. Only when `roots` is not empty (`rta.Analyze` returns nil for none): `rta.Analyze(roots, false)`,
   and the set of `a.at(fn.Pos())` of each function in `Reachable` whose `Pos()` is valid. A function
   has an SSA function in each test variant of its package and in each instance of a generic type,
   and any of them reached keeps it (T6).
3. `Judged`, each candidate's position; `Findings`, each candidate whose position is not in the set;
   `Roots`, `len(roots)`; both lists by `slices.SortFunc` and `cmp.Or` of file, line and column, and
   `[]position{}` and `[]finding{}` when empty.

- [ ] **Step 4: Write `candidates.go` and `roots.go`**

`type candidate struct { fn *ssa.Function; finding }`, `func (a *analysis) candidates() []candidate`
and `func isInternal(path, module, root string) bool`, each with its interface comment, and two
functions:
- `func runByGoTest(name string) bool`: "runByGoTest reports whether go test runs a function of a test
  file named name by that name: TestMain, or Test, Benchmark, Fuzz or Example alone or followed by a
  rune that is not a lower-case letter (4.1)."
- `func funcName(f *types.Func) string`: "funcName gives the name a finding prints: f's name, or
  Type.Method for a method, without * or type parameters (V14)." From `f.Signature().Recv()`: a
  pointer dropped, `types.Unalias`, the `*types.Named`'s `Obj().Name()`.

`candidates` visits `a.initial` and their imports (`packages.Visit`) and keeps, tested in this order:
a package whose `Module.Path` is `a.module`, for which `isInternal(p.PkgPath, a.module, a.root)` holds
or whose name is `main`, and that `a.api` does not hold; a file that `ast.IsGenerated` does not mark, whose path from
`p.Module.Dir`, by `filepath.Rel` and then `filepath.ToSlash`, has no element `testdata`. This keeps
judging a repository below a folder named `testdata`, and it holds on Windows, where both paths use
backslashes. Keep a file that `Rel` places outside that folder, such as the test main that go test
writes in the build cache: it declares no exported function; each `*ast.FuncDecl` with an
exported name, but not one without a receiver, in a file whose name ends `_test.go`, that
`runByGoTest` names; its `*types.Func` from `p.TypesInfo.Defs` (comma-ok, for `forcetypeassert`)
and `a.prog.FuncValue` of it; each once by `a.at(decl.Name.Pos())`.

`roots.go`: `func (a *analysis) roots() []*ssa.Function` with its interface comment: for each package
of `a.initial` named `main` whose SSA package (`a.prog.Package(p.Types)`) has a function `main`, its
`init` and `main`; each function once, by a set beside the slice. Tasks 4 and 5 add one call each.

- [ ] **Step 5: Run the tests to see them pass**

Run, in `deadexport/`: `go mod tidy`, then `go test -race ./...` and
`env GOTOOLCHAIN=go1.26.0 go test ./...`.
Expected: `go.mod` unchanged; `go.sum` the prototype's eight lines, `go-cmp v0.6.0`, x/mod, x/sync
and x/tools (run on 2026-12-11); `ok  	github.com/nzneit/gofloor/deadexport` from both runs; with
`-v`, seventeen tests `PASS`.

- [ ] **Step 6: Run the gate**

Global Constraints, "The gate", forms 1 to 4 (P1 is merged, so they pass on the branch). The copy's
command waits for task 6. Particular to this task: form 1 also tidies `deadexport/`, and
`git status --short` shows `?? deadexport/` as the task's only line (in tasks 4 and 5, its files
under `deadexport/`); form 2 gains the block headed `deadexport` alone
(derived, not run: the report names a block's toolchain only when it differs from the header's,
and V1 gives the nested module the root's), each line `ok`, `crap` too (these tests run each function of 5
branches or more; split one of 30, `AGENTS.md`), and still `Suppressions in this repo: 2`; form 3
does not reach the nested module, which step 5 ran; `gofmt -l deadexport` prints nothing.

- [ ] **Step 7: Commit**

Add, under `deadexport/`: `go.mod`, `go.sum`, `main.go`, `load.go`, `candidates.go`, `roots.go`,
`main_test.go`, `module_test.go`, `candidates_test.go`, `roots_test.go`; commit as Global Constraints,
"Commits", give. The message: the sentence
`Add the analysis program of deadexport, a nested module that judges one tag set from its programs and tests`,
a blank line, `## Error surface`, the table above, and
`Handlers callers must write: 1`.

### Task 4: The program: the exported API and the packages other modules import

Spec: section 4.2, item 3, whole (the closed list of hand-out paths, the narrow form, as amended on
2026-12-12: every exported type name of an API package, an alias included, counts as handed out with
what it holds, a type argument of a generic type of this module counts as one of another module's
does, and a method with type parameters is rooted through its generic function, which D16 replaced) and item 4; section
3, RTA's skip of such a method; D4, D15; trials 1, 2 and 5; the judge's T1 to T4; the review's F2,
F3 and F5 (section 10); section 15's items on D4 and a generic type's methods.

**Files:**
- Create: `deadexport/api.go` (`analysis.apiRoots`, `handOut`, `handOut.walk`)
- Modify: `deadexport/roots.go` (`roots` adds `apiRoots`)
- Test: `deadexport/api_test.go`

**Interfaces:**
- Consumes: `analysis`, `analysis.roots`, `writeModule`, `judge`, `found` (task 3).
- Produces: `func (a *analysis) apiRoots() []*ssa.Function`
  Items 3 and 4 of 4.2: for each package of the module, test variants left
  out, that is neither main nor internal by isInternal unless -api names it,
  its init, exported functions and its exported types' exported methods; then
  the exported methods, by method set of the type and its pointer, of each
  named type of the module that handOut finds the API hands out. A method
  with no method value, one with type parameters, is rooted by its Origin.
  (Superseded by V29 as replaced by D16: generic code is rooted by its general instance.)
- Produces: `type handOut struct { module string; out, in map[types.Type]bool; named []*types.Named }`
  The named types of the module whose values the API hands to a caller in
  another module, in the order first found, with the types already walked
  where the caller receives a value (out) and where it supplies one (in).
- Produces: `func (h *handOut) walk(t types.Type, out bool)`
  Adds each named type of the module whose values reach the caller through t:
  out is true where the caller receives a value of t, false where it supplies
  one. It follows item 3's closed list, a type argument of any generic type
  among its paths; a type of which it cannot tell whether it is handed out
  counts as handed out.

**Delivers.** Task 4 delivers the API roots in the narrow form (D4). Its tests: trial 1's library, whose internal
package the API reaches by a plain call, a method of an exported type, a generic function, a value
returned as an interface, a concrete type returned and a callback, gives exactly `Dead` and
`Impl2.Method`, and the same module with no test and no program gives the same two; the judge's
module of T1 to T3, a public package that hands out internal types by an exported constant, by
`iter.Seq[greet.Item]` and by `*atomic.Pointer[greet.Cfg]`, gives exactly `Dead` and `hidden.Orphan`;
a method of a type that the API only accepts as a parameter is a finding (the narrow form); the
methods of an exported generic type are roots; trial 2's root module with the nested module's
import given as `-api` gives no finding, and without it the function that only the nested module
calls; a module with one public package and no exported function has a positive `roots`; the
review's module, a `*Report` and an `Event` that the caller supplies and the module's own
`Handle[T]` that a generic function reads, each holding an internal type, gives exactly `Dead` (D4 as
amended; T10); and an internal generic type that a generic function returns with the caller's type
arguments, and a generic alias of one, give no finding (T10). The rule for a method with type
parameters (V29) has no test here, since no test module can hold one (V21): task 9's fixture proves
it (V28).

- [ ] **Step 1: Write the failing tests in `deadexport/api_test.go`**

Modules by task 3's rule; on them the prototype, with this task's walk (step 3), printed each finding
the tests want and no other (run on 2026-12-11; `fill` and `instances` with the review's `dx5`, T10, `fill` with `k.Base` by
reader D).

| Module | Files |
| --- | --- |
| `lib` (trial 1) | `lib/lib.go`, importing `io` and `internal/greet`: `func Hello() { greet.Farewell() }`, `func Tested() { greet.ForTested() }`, `func NewReader() io.Reader { return &greet.Impl{} }`, `func NewImpl() *greet.Impl`, `type Client struct{}`, `func (c *Client) Do() { greet.ForClient() }`, `func Map[T any](xs []T) []T { greet.ForGeneric(); return xs }`, `func Take(i *greet.Impl2) {}`, `func Each(f func(*greet.Item)) { f(greet.NewItem()) }`; `lib/lib_test.go`: `func TestTested(t *testing.T) { Tested() }`; `internal/greet/greet.go`: `func <Name>() {}` for `Farewell`, `ForTested`, `ForClient`, `ForGeneric` and `Dead`, then `type Impl struct{}`, `func (i *Impl) Read(p []byte) (int, error)`, `func (i *Impl) Extra() {}`, `type Impl2 struct{}`, `func (i *Impl2) Method() {}`, `type Item struct{}`, `func NewItem() *Item`, `func (i *Item) Name() {}` |
| `libBare` | `lib` without `lib/lib_test.go`: no test and no program |
| `paths` (the judge's T1 to T3) | `lib/lib.go`, importing `iter`, `sync/atomic` and `internal/greet`: `const Default greet.Mode = 1`, `type Public struct{ greet.Base }`, `func All() iter.Seq[greet.Item]`, `func Current() *atomic.Pointer[greet.Cfg]`, `func Use() { greet.Use() }`; `internal/greet/greet.go`: `type Item struct{}`, `type Mode int`, `type Base struct{}`, `type Cfg struct{}`, `type hidden struct{}`, `func (Item) Name() {}`, `func (Mode) String() string`, `func (Base) Describe() {}`, `func (*Cfg) Value() {}`, `func (hidden) Orphan() {}`, `func Use() { var h hidden; _ = h }`, `func Dead() {}` |
| `kinds` (each path of item 3's list) | `lib/lib.go`, importing `internal/k`: `type Alias = k.ByAlias`, `type Box[T any] struct{}`, `type S struct { F k.ByField; g k.Unexported }`, `const Const k.ByConst = 1`, `var Var k.ByVar`, `func (Box[T]) Get() { k.ForBox() }`, `func Ptr() *k.ByPtr`, `func Slice() []k.BySlice`, `func Array() (a [1]k.ByArray)`, `func Map() map[k.ByKey]k.ByElem`, `func Chan() chan k.ByChan`, `func Callback(f func(k.ByCallback)) {}`, `func Result() interface{ M() k.ByResult }`, `func Supply(i interface{ M(k.BySupplied) }) {}`, `func Gen[T k.ByConstraint \| int](v T) T`, `func Accept(k.Accepted) {}`, `func Instance() k.ByInstance[int]`, `type Handler func(k.ByHandler)`, `func Register(h Handler) {}`; `internal/k/k.go`: for each `X` of `ByAlias`, `ByField`, `Unexported`, `ByConst`, `ByVar`, `ByPtr`, `BySlice`, `ByArray`, `ByKey`, `ByElem`, `ByChan`, `ByCallback`, `ByResult`, `BySupplied`, `ByConstraint`, `Accepted`, `ByInstance` and `ByHandler`, in that order from line 2, the one line `type X struct{}; func (X) Get() {}`, but `type ByConst int; func (ByConst) Get() {}` and `type ByInstance[T any] struct{}; func (ByInstance[T]) Get() {}`; then `func ForBox() {}` |
| `nested` (trial 2) | main: `used.F()`; `internal/used/used.go`: `func F() {}`; `internal/shared/shared.go`, importing `internal/deep`: `func Helper() { deep.Used() }`, which only the nested module calls, its import given as `-api`; `internal/deep/deep.go`: `func Used() {}` |
| `noexport` | `lib/lib.go`: `package lib` alone; `internal/a/a.go`: `func Dead() {}` |
| `fill` (the review's F3; T10) | `lib/lib.go`, importing `internal/k`: `type Report struct{ Level k.ByOutParam; k.Base }`, `func Fill(r *Report) {}`, `type Event struct{ Item k.ByChanParam }`, `func Watch(ch chan<- Event) {}`, `type Handle[T any] struct{ v T }`, `func Value[T any](h Handle[T]) T { return h.v }`, `func Level() Handle[k.ByOwnGeneric] { return Handle[k.ByOwnGeneric]{} }`; `internal/k/k.go`: for each `X` of `ByOutParam`, `ByChanParam` and `ByOwnGeneric`, in that order from line 2, `type X struct{}` and, on the next line, `func (X) Get() {}`; then `func Dead() {}`; then, from line 9, `type Base struct{ Deep ByPromoted }`, `type ByPromoted struct{}` and `func (ByPromoted) Get() {}` |
| `instances` (the review's F5; T10) | `lib/lib.go`, importing `internal/k`: `type Set[T comparable] = k.Set[T]`, `func NewCache[K comparable, V any]() *k.Cache[K, V] { return &k.Cache[K, V]{} }`; `internal/k/k.go`: `type Set[T comparable] map[T]struct{}`, `func (s Set[T]) Has(v T) bool { _, ok := s[v]; return ok }`, `type Cache[K comparable, V any] struct{ m map[K]V }`, `func (c *Cache[K, V]) Get(k K) (V, bool) { v, ok := c.m[k]; return v, ok }` |

| Test | Module, flags | Wants |
| --- | --- | --- |
| `TestTheLibraryOfTrialOne` | `lib`, then `libBare` | found, each: `internal/greet/greet.go:6:6 Dead`, `internal/greet/greet.go:11:17 Impl2.Method`, the method of a type the API only accepts (the narrow form, D4) |
| `TestTheHandOutPathsOfTheJudge` | `paths` | found `internal/greet/greet.go:11:15 hidden.Orphan`, `internal/greet/greet.go:13:6 Dead` |
| `TestEachPathOfTheClosedList` | `kinds` | found `internal/k/k.go:4:45 Unexported.Get`, `internal/k/k.go:17:41 Accepted.Get`: `ForBox` lives, so an exported generic type's methods are roots |
| `TestAnInternalPackageAnotherModuleImports` | `nested`; then with `-api=example.com/m/internal/shared` | found `internal/deep/deep.go:2:6 Used`, `internal/shared/shared.go:3:6 Helper`; then none, and `deep.go`'s `Used` and `used.go`'s `F` judged |
| `TestAPublicPackageWithNoExportedFunctionIsARoot` | `noexport` | `d.Roots > 0`; found `internal/a/a.go:2:6 Dead` |
| `TestTheHandOutPathsOfTheReview` | `fill` | found `internal/k/k.go:8:6 Dead`: each `Get` lives, through an exported type name that holds its type, through a field that `Report` promotes from `k.Base` and through a type argument of the module's own `Handle` (D4 as amended) |
| `TestInstancesOfAnInternalGenericType` | `instances` | no finding, and `len(d.Judged) == 2`: `Set.Has` and `Cache.Get` live through the generic type's origin |

- [ ] **Step 2: Run the tests to see them fail**

Run, in `deadexport/`: `go test -run 'TestTheLibraryOfTrialOne|TestTheHandOutPathsOf|TestEachPathOfTheClosedList|TestAnInternalPackageAnotherModuleImports|TestAPublicPackageWithNoExportedFunctionIsARoot|TestInstancesOfAnInternalGenericType' ./...`.
Expected, not run: FAIL in all seven, since the only roots are programs and tests: `lib` gives trial
1's nine, every function of `internal/greet` but `ForTested`; `nested` with `-api` gives `Used`;
`noexport`'s `d.Roots` is 0; `fill`, with no root, gives its five functions, and `instances` its
two.

- [ ] **Step 3: Write `api.go`**

`func (a *analysis) apiRoots() []*ssa.Function`,
`type handOut struct { module string; out, in map[types.Type]bool; named []*types.Named }` and
`func (h *handOut) walk(t types.Type, out bool)`, each with its interface comment, and
`func (h *handOut) namedType(n *types.Named, out bool)`, "namedType is walk's case of a named
type: the first three rows of the table below.", which keeps each under 15 branches (it cannot
be called `named`, the name of the field that holds the types found). `apiRoots`: each package of
`a.initial` with `p.ID == p.PkgPath` (no test variant), of the module, not `main`, not internal by
`isInternal(p.PkgPath, a.module, a.root)` unless `a.api` holds it, gives its `init` (`a.prog.Package(p.Types).Func("init")`), then
each exported object of `p.Types.Scope()`: a `*types.Func` is a root by `a.prog.FuncValue`, and its
type is walked out; a `*types.TypeName`, `*types.Var` or `*types.Const`, its type walked out, so that
every exported type name, an alias included, counts as handed out with what it holds (D4). Then
each of `h.named` that is no interface: a generic type, instances included (`TypeParams().Len() > 0`),
roots each exported method of `n.Origin()` by `FuncValue`, since SSA gives no method value of a
generic method set; any other, each exported selection of `a.prog.MethodSets.MethodSet` of `n` and of
`types.NewPointer(n)`, by `a.prog.MethodValue`, or, where that is nil, as it is for a method with
type parameters of its own, by `a.prog.FuncValue` of the `Origin()` of the selection's
`*types.Func`, a nil result skipped (V29): a method promoted from an embedded instance of a generic
type is an instance, whose own `FuncValue` is nil, and a nil root stops `rta.Analyze`. (Superseded by V29 as replaced by D16.) A named type is of the module when its
package's path is `h.module` or begins with it and `/`. `walk` takes `types.Unalias(t)`, returns when
that type is in `h.out` (out) or `h.in` (in), adds it there, then:

| The type | What `walk` walks |
| --- | --- |
| named, of the module, out | appends it to `h.named`; each type argument, out; each exported method's signature and the underlying type, out |
| named, of the module, in | each type argument, out: a generic type of this module counts as another module's does (D4); the underlying type, in: a function or interface the caller supplies is given values |
| named, of another module | each type argument, out, whatever `out` is |
| pointer, slice, array, channel; map | the element, as `out`; a map's key and element, as `out` |
| signature | each parameter, the other way; each result, as `out` |
| struct | each exported or embedded field, as `out` |
| interface | each method's signature, as `out`; each embedded type, out |
| type parameter; union | its constraint, out; each term's type, out: the walk cannot tell which type argument a caller supplies, so it counts as handed out (item 3) |
| any other | nothing |

On `kinds` the prototype reported `ByConstraint.Get`, `ByInstance.Get` and `ByHandler.Get` (run on
2026-12-11): it had no type-parameter row, took an instance's methods, and walked `in` interfaces only.
On `fill` it reported `ByOwnGeneric.Get`, and on `instances` `Set.Has` and `Cache.Get` (T10): it
walked no type argument of the module's own generic types, and rooted an instance's method objects,
which have no function.

- [ ] **Step 4: Add the call in `roots.go`**

`roots` appends `a.apiRoots()` after the programs and tests, each function still once.

- [ ] **Step 5: Run the tests to see them pass**

Run, in `deadexport/`: `go test -race ./...` and `env GOTOOLCHAIN=go1.26.0 go test ./...`.
Expected: `ok  	github.com/nzneit/gofloor/deadexport` from both; with `-v`, twenty-four tests `PASS`.

- [ ] **Step 6: Run the gate**

As task 3's step 6.

- [ ] **Step 7: Commit**

Add `deadexport/api.go`, `deadexport/roots.go` and `deadexport/api_test.go`; commit as in task 3's
step 7. The message: the sentence
`Root the program's analysis at the exported API, in the narrow form, and at each package -api names`,
a blank line, and `Error surface: none added.`

### Task 5: The program: the roots the Go code does not show, and section 4.5's classes

Spec: section 4.2, item 5; section 4.5, the table; trials 8 and 9; section 15's items on
`//go:linkname` and assembly.

**Files:**
- Create: `deadexport/links.go` (`analysis.linkRoots`)
- Modify: `deadexport/roots.go` (`roots` adds `linkRoots`)
- Test: `deadexport/links_test.go`
- Test: `deadexport/classes_test.go`

**Interfaces:**
- Consumes: `analysis`, `analysis.roots`, `writeModule`, `judge`, `found` (task 3).
- Produces: `func (a *analysis) linkRoots() []*ssa.Function`
  Item 5 of 4.2: each function of the module that a //go:linkname directive
  in a Go file of the module names, as its local name when it has a body or as
  its target, and each that an assembly file of a package of the module names
  as ·Name(SB) or path·Name(SB), with ∕ (U+2215) for each / of the path.

**Error surface** (the planner's audit of `linkRoots`):

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| an assembly file of a package cannot be read | mask | it gives no root, which can only add findings, as section 6.3 skips an import block that does not parse | none: go list has just named the file, and no test makes a file unreadable on all three systems |

Handlers callers must write: 0.

**Delivers.** Task 5 delivers the last roots of section 4.2 and proves section 4.5's table where the program
decides it. Its tests: a function reached only through `//go:linkname` in the push form and in the
pull-only form, and one called only from an amd64 assembly file, both as `·Name(SB)` and as
`path·Name(SB)`, give no finding (the assembly file is the target's, so the test holds on every
host); a method needed only for an interface, the type converted to it in live code, gives none,
and converted only in a dead function gives the method; a method needed only by `var _ I = T{}` is a
finding; a method called through `reflect.Value.MethodByName`, a function through
`reflect.Value.Call`, and a method of a type used only through an interface give none. The table's
row of a method with type parameters is task 9's fixture (V28).

- [ ] **Step 1: Write the failing tests**

Modules by task 3's rule; the prototype printed each finding below on them, and with its link roots
none on `links` (run on 2026-12-11).

| Module | Files |
| --- | --- |
| `links` | main: `_ = asm.Asm() + pull.Call()`, importing `internal/push` blank too; `internal/push/push.go`, importing `_ "unsafe"`: `//go:linkname Pushed example.com/m/internal/pull.pushed`, `func Pushed() int { return 1 }` (the push form); `internal/pull/pull.go`, importing `_ "unsafe"` and `_ "example.com/m/internal/target"`: `//go:linkname pulled example.com/m/internal/target.Pulled`, `func pulled() int`, `func pushed() int`, `func Call() int { return pulled() + pushed() }` (the pull-only form); `internal/pull/empty.s`, empty, as a real build of bodiless functions needs; `internal/target/target.go`: `func Pulled() int { return 2 }`; `internal/asm/asm.go`, importing `_ "example.com/m/internal/other"`: `func Asm() int`, `func Helper() {}`; `internal/other/other.go`: `func Other() {}`; `internal/asm/asm_amd64.s`, its lines `#include "textflag.h"`, `TEXT ·Asm(SB), $8-8`, then, each after a tab, `CALL ·Helper(SB)`, `CALL example.com∕m∕internal∕other·Other(SB)`, `MOVQ $0, ret+0(FP)` and `RET` |
| `classes` (trial 8, where the program decides) | main: `iface.Keep(iface.T{}); _ = refl.ByName() + refl.ByCall() + via.Use()`; `internal/iface/iface.go`: `type I interface{ M() }`, `type T struct{}`, `type T2 struct{}`, `type T3 struct{}`, `func (T) M() {}`, `func (T2) M() {}`, `func (T3) M() {}`, `var _ I = T3{}`, `var kept I`, `func Keep(i I) { kept = i }`, `func deadKeep() { Keep(T2{}) }`; `internal/refl/refl.go`, importing `reflect`: `type T struct{}`, `func (T) Hello() string`, `func Fn() string`, `func ByName() string { return reflect.ValueOf(T{}).MethodByName("Hello").Call(nil)[0].String() }`, `func ByCall() string { return reflect.ValueOf(Fn).Call(nil)[0].String() }`; `internal/via/via.go`: `type I interface{ M() }`, `type V struct{}`, `func (V) M() {}`, `func Use() string { var i I = V{}; i.M(); return "" }` |

| Test (file) | Module | Wants |
| --- | --- | --- |
| `TestWhatLinknameAndAssemblyName` (`links_test.go`) | `links` | no finding; `d.Roots > 0` |
| `TestTheClassesOfSectionFourFive` (`classes_test.go`) | `classes` | found `internal/iface/iface.go:7:11 T2.M`, `internal/iface/iface.go:8:11 T3.M`: `T.M`, `refl.T.Hello`, `refl.Fn` and `via.V.M` are reached |

- [ ] **Step 2: Run the tests to see them fail**

Run, in `deadexport/`: `go test -run 'TestWhatLinknameAndAssemblyName|TestTheClassesOfSectionFourFive' ./...`.
Expected: `TestWhatLinknameAndAssemblyName` FAIL with the four findings the prototype printed without
its link roots, `internal/asm/asm.go:4:6 Helper`, `internal/other/other.go:2:6 Other`,
`internal/push/push.go:4:6 Pushed` and `internal/target/target.go:2:6 Pulled` (run on 2026-12-11);
`TestTheClassesOfSectionFourFive` passes already: no root of item 5 is in its module.

- [ ] **Step 3: Write `links.go`**

`func (a *analysis) linkRoots() []*ssa.Function` with its interface comment. It reads each package of
`a.initial` of the module, test variants included, since a directive in a test file shows a use too;
it finds a function by path and name in the scope of a package of the module with
`p.ID == p.PkgPath`, as a `*types.Func`, by `a.prog.FuncValue`.
- Directives: each comment of `p.Syntax` whose text begins `//go:linkname `, its fields
  `local [target]`. `local` in `p.Types.Scope()` is a root when its SSA function has a body
  (`len(fn.Blocks) > 0`), so that a bodiless declaration that nothing calls stays judged; `target`,
  split at its last `.` into a path and a name, is a root when it finds a function.
- Assembly: each name of `p.OtherFiles` ending `.s`, read whole by `os.ReadFile` (one that cannot be
  read gives no root: the error table); each match of `([^\s(),$]*)·([\pL_][\pL\pN_]*)\(SB\)` names
  the function of group 2 in the package of group 1 with each `∕` made `/`, or in `p`'s package when
  group 1 is empty. `asm_amd64.s` is among them on every host: the load's environment has
  `GOARCH=amd64` (V21).

- [ ] **Step 4: Add the call in `roots.go`**

`roots` appends `a.linkRoots()` after `a.apiRoots()`, each function still once.

- [ ] **Step 5: Run the tests to see them pass**

Run, in `deadexport/`: `go test -race ./...` and `env GOTOOLCHAIN=go1.26.0 go test ./...`.
Expected: `ok  	github.com/nzneit/gofloor/deadexport` from both; with `-v`, twenty-six tests `PASS`.

- [ ] **Step 6: Run the gate**

As task 3's step 6.

- [ ] **Step 7: Commit**

Add `deadexport/links.go`, `deadexport/roots.go`, `deadexport/links_test.go` and
`deadexport/classes_test.go`; commit as in task 3's step 7. The message: the sentence
`Root the program's analysis at what //go:linkname and assembly name, and hold section 4.5's classes`,
a blank line, `## Error surface`, this task's table and its Handlers line.

## Alternatives considered

In `README.md`, under the same heading: `deadexport (the nested module)`.
