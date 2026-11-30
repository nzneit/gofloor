# Tasks 20 and 21: the fixtures of section 7.3

Read `README.md` first. Spec: section 7.3, whole; section 7.2 ("A fixture proven as a passing run
must read `crap ok` on every job it applies to. A gap does not count as a pass there"); section
7.4, the end (macOS and Windows expected to work and not verified until the six jobs run);
sections 4.5, 4.6, 5.1 to 5.6 and 6.1 for the outcomes each fixture proves; trials 1, 9, 15, 16,
22, 27, 29, 31, 32, 40, 43 and 46. Choices V7, V8, V9, V17, V20, V25, V30.

Each fixture is a module under `testdata/fixtures/`, and every function it holds lies in a
subfolder of its module (section 7.3). Each test copies its fixture with `floortest.Fixture`, runs
it with `runFloor` and the embedded ledger, `check crap` unless V30 names another command, and
asserts each host's outcome by `repo.Host() == repo.Target` (V20). No fixture needs a C compiler on
any job (section 7.3). A function written to pass or be refused by a number uses the shape of V19's
fixture: `k` blocks `if n > i { n-- }`, then `return n`, which has `k + 1` branches and `2k + 1`
statements.

Tried by this file's writer on copies of the fixtures as the tables below give them, under
go1.26.0 and go1.27.4 (`env GOTOOLCHAIN=<toolchain> GOPROXY=off CGO_ENABLED=0 go test -count=1
-coverpkg=./... -coverprofile=<file> ./...` in each copy): 9 statements for `k = 4`, 59 for
`k = 29`, all run by `Big(100)`, 9 for the literal, 11 for the closure, 9 for the method, alike in
both; every line and column the tests name was read from those copies; `go vet ./...` with cgo
off and `go test -race ./...` with cgo on (gcc) passed in each. Not tried: `lint` on any of them.

### Task 20: The fixtures of the rule

Spec: section 7.3, the bullets on: 30 branches run in full; 5 branches run or not; another
package's test; a file behind `!race` in a package with no test file; a `TestMain` that exits
without `m.Run`; a file for Linux alone; a package that does not build off Linux; a test that
fails only in the measuring run; a function literal and `_`; a closure; a method, and 30 branches
in a file with no coverage; a failed test and a module behind a discovered tag. Review Focus 2.

**Files:**
- Create: `testdata/fixtures/crap-thirty/`, `crap-five/`, `crap-other-package/`, `crap-norace/`,
  `crap-no-coverage/`, `crap-linux-only/`, `crap-host-build/`, `crap-cover-fails/`,
  `crap-literal/`, `crap-closure/`, `crap-method/`, `crap-tagged/`, `crap-no-tests/` (each under
  `testdata/fixtures/`, with its `go.mod` of `go 1.26.0`)
- Test: `cmd/floor/crap_rule_test.go`

**Interfaces:**
- Consumes: `runFloor`, `lastLine`, `ranAndPassed` (cmd/floor's tests); `lineOf` (task 18);
  `floortest.Fixture`, `floortest.Env`; `repo.Host`, `repo.Target`; the row `crap` (task 18).
- Produces: `func lineReads(line, check, outcome, note string) bool`
  Reports whether line, a summary line as lineOf gives it, is check's line
  with outcome and exactly note, whatever its time.
- Produces: `func filePos(path string, line, col int) string`
  path, a slash path from the folder the command ran in, written as report
  writes a finding's file on this host, then its line and column.
- Produces: `func crapGroup(findings ...string) string`
  The group of the row crap as report prints it: its heading with the number
  of findings, the row's reason and fix, then one line for each finding.
- Produces: `func crapPasses(t *testing.T, dir, note string) string`
  Runs check crap in dir and fails t unless the run exits 0 and its crap line
  reads ok with note. Returns the output.

**Before starting.** The test file opens with helpers that the tests here and in task 21 use. A
test reads a summary line by its outcome and note, never its time (`lineReads`), and writes a
finding's or a gap's file as `report` does on the host, through `filepath.Rel`, so with `\` on
Windows (`filePos`). Where the spec says `test` reads `ok` on the Linux jobs, the test accepts `ok`
or the race gap through `ranAndPassed`, as `TestTheHostGapFixturePassesOnLinux` does: the race gap
needs a host with no working C compiler, which no job is. Every test calls `t.Parallel()` first. A
test's branch for the host it does not run on is expected to work and not verified here (V20).

- [ ] **Step 1: Write the failing tests**

`cmd/floor/crap_rule_test.go`, package `main`, importing `fmt`, `os`, `path/filepath`, `strings`,
`testing`, `floortest`, `ledger` and `repo`; `notRun` is section 5.2's message for a unit of 5
branches that no test ran (Fixed texts):

```go
// lineReads reports whether line, a summary line as lineOf gives it, is check's line with outcome
// and exactly note, whatever its time.
func lineReads(line, check, outcome, note string) bool {
	return strings.HasPrefix(line, fmt.Sprintf("%-18s%-6s ", check, outcome)) && strings.HasSuffix(line, " s   "+note)
}

// filePos is path, a slash path from the folder the command ran in, written as report writes a
// finding's file on this host, then its line and column.
func filePos(path string, line, col int) string {
	return fmt.Sprintf("%s:%d:%d", filepath.FromSlash(path), line, col)
}

// crapGroup is the group of the row crap as report prints it: its heading with the number of
// findings, the row's reason and fix, then one line for each finding.
func crapGroup(findings ...string) string {
	row, _ := ledger.Embedded().Row("crap")
	return fmt.Sprintf("\n  crap (%d): %s\n    Why: %s\n    Fix: %s\n    %s\n",
		len(findings), row.DefectClass, row.Reason, row.Fix, strings.Join(findings, "\n    "))
}

// crapRefuses runs check crap in dir and fails t unless the run exits 1, its crap line reads FAIL
// with note, the section of crap opens with the group of exactly findings, and the output holds a
// Result line that begins FAIL (crap) and ends with the rerun line of crap. It returns the output.
func crapRefuses(t *testing.T, dir, note string, findings ...string) string {
	t.Helper()
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "crap")
	if code != 1 || !lineReads(lineOf(out, "crap"), "crap", "FAIL", note) || !strings.Contains(out, "\n\ncrap"+crapGroup(findings...)) ||
		!strings.Contains(out, "\nResult: FAIL (crap)") || lastLine(out) != "Rerun one check: go tool floor check crap" {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
	return out
}

// crapPasses runs check crap in dir and fails t unless the run exits 0 and its crap line reads ok
// with note. It returns the output.
func crapPasses(t *testing.T, dir, note string) string {
	t.Helper()
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "crap")
	if code != 0 || !lineReads(lineOf(out, "crap"), "crap", "ok", note) {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
	return out
}

// gapEntry is crap's line under "Not verified on this host" for n functions (V8).
func gapEntry(n int) string {
	if n == 1 {
		return fmt.Sprintf("\n  crap: 1 function of 5 branches or more was not measured on this host (%s)\n", repo.Host())
	}
	return fmt.Sprintf("\n  crap: %d functions of 5 branches or more were not measured on this host (%s)\n", n, repo.Host())
}

const notRun = "  %s has 5 branches; tests run 0 of its %d statements and must run at least 1"

func TestCrapRefusesThirtyBranchesWhateverTheTests(t *testing.T) {
	t.Parallel()
	crapRefuses(t, floortest.Fixture(t, "crap-thirty"), "1 finding; 1 function judged",
		filePos("big/big.go", 5, 6)+"  Big has 30 branches; from 30 branches no test clears it: split it")
}

func TestCrapFiveBranches(t *testing.T) {
	t.Parallel()
	crapRefuses(t, floortest.Fixture(t, "crap-five"), "1 finding; 1 function judged", filePos("five/five.go", 5, 6)+fmt.Sprintf(notRun, "Five", 9))
	dir := floortest.Fixture(t, "crap-five")
	test := "package five\n\nimport \"testing\"\n\nfunc TestFive(t *testing.T) {\n\tif got := Five(0); got != 0 {\n\t\tt.Errorf(\"Five(0) = %d, want 0\", got)\n\t}\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "five", "five_test.go"), []byte(test), 0o644); err != nil {
		t.Fatal(err)
	}
	crapPasses(t, dir, "1 function judged") // Five(0) runs 5 of the 9; 5 branches need 1 (4.4)
}

func TestCrapCountsAnotherPackagesTest(t *testing.T) {
	t.Parallel()
	crapPasses(t, floortest.Fixture(t, "crap-other-package"), "1 function judged")
}

// TestCrapMeasuresAFileBehindNotRace: the measuring run compiles norace.go on every host (trial 22).
func TestCrapMeasuresAFileBehindNotRace(t *testing.T) {
	t.Parallel()
	crapPasses(t, floortest.Fixture(t, "crap-norace"), "1 function judged")
}

// TestCrapWhenNoTestBinaryWroteCoverage: q's one test binary exits before m.Run, so the profile
// names no file of q (trial 27); its function of 30 branches is V25's.
func TestCrapWhenNoTestBinaryWroteCoverage(t *testing.T) {
	t.Parallel()
	dir := floortest.Fixture(t, "crap-no-coverage")
	five, big := filePos("q/q.go", 5, 6), filePos("q/q.go", 22, 6)
	if repo.Host() == repo.Target {
		crapRefuses(t, dir, "2 findings; 2 functions judged", five+"  Five has 5 branches; no test binary wrote coverage for its file",
			big+"  Big has 30 branches; from 30 branches no test clears it: split it")
		return
	}
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "crap")
	gap := "\n\ncrap\n  " + five + "  Five has 5 branches; not measured on this host\n  " + big + "  Big has 30 branches; not measured on this host\n\n"
	if code != 0 || !lineReads(lineOf(out, "crap"), "crap", "gap", "2 functions judged, 2 not measured on this host") ||
		!strings.Contains(out, gap) || !strings.Contains(out, gapEntry(2)) {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestCrapAFileForLinuxAlone: off the target the measuring run does not compile l (5.6).
func TestCrapAFileForLinuxAlone(t *testing.T) {
	t.Parallel()
	onTarget := repo.Host() == repo.Target
	dir := floortest.Fixture(t, "crap-linux-only")
	gap := "  " + filePos("l/l_linux.go", 5, 6) + "  Down has 5 branches; not measured on this host\n"
	if onTarget {
		crapPasses(t, dir, "2 functions judged")
	} else {
		code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "crap")
		if code != 0 || !lineReads(lineOf(out, "crap"), "crap", "gap", "2 functions judged, 1 not measured on this host") ||
			!strings.Contains(out, "\n\ncrap\n"+gap+"\n") || !strings.Contains(out, gapEntry(1)) {
			t.Fatalf("code %d, output:\n%s", code, out)
		}
	}
	// Beside a refused function: FAIL on every host, and off the target the gap listed after it.
	u := "// Package u holds a function that no test runs.\npackage u\n\n// U steps n down four times.\nfunc U(n int) int {\n" +
		strings.Repeat("\tif n > 0 {\n\t\tn--\n\t}\n", 4) + "\treturn n\n}\n"
	if err := os.MkdirAll(filepath.Join(dir, "u"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "u", "u.go"), []byte(u), 0o644); err != nil {
		t.Fatal(err)
	}
	refused, note := filePos("u/u.go", 5, 6)+fmt.Sprintf(notRun, "U", 9), "1 finding; 3 functions judged"
	if !onTarget {
		note += ", 1 not measured on this host"
	}
	out := crapRefuses(t, dir, note, refused)
	if !onTarget && (!strings.Contains(out, crapGroup(refused)+gap) || !strings.Contains(out, gapEntry(1))) {
		t.Fatalf("off the target, the gap is not listed after the finding:\n%s", out)
	}
}

// TestCrapAPackageThatDoesNotBuildOffLinux: off Linux a does not compile, which under
// -coverpkg=./... fails every test binary (trials 9 and 31), so t's tested function is not measured.
func TestCrapAPackageThatDoesNotBuildOffLinux(t *testing.T) {
	t.Parallel()
	code, out := runFloor(t, floortest.Fixture(t, "crap-host-build"), ledger.Embedded(), floortest.Env(t), "check", "crap")
	if repo.Host() == repo.Target {
		// The host gap's text is refused, so a gap on the test line can only be the race gap.
		if code != 0 || !ranAndPassed(out, "test") || strings.Contains(out, "does not build for this host") ||
			!lineReads(lineOf(out, "crap"), "crap", "ok", "3 functions judged") {
			t.Fatalf("code %d, output:\n%s", code, out)
		}
		return
	}
	gap := "\n\ncrap\n  " + filePos("t/t.go", 5, 6) + "  Down has 5 branches; not measured on this host\n\n"
	if code != 0 || !strings.HasPrefix(lineOf(out, "test"), fmt.Sprintf("%-18s%-6s ", "test", "gap")) ||
		!strings.Contains(out, "the code does not build for this host ("+repo.Host().String()+")") ||
		!lineReads(lineOf(out, "crap"), "crap", "gap", "3 functions judged, 1 not measured on this host") ||
		!strings.Contains(out, gap) || !strings.Contains(out, gapEntry(1)) {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestCrapATestThatFailsOnlyUnderCoverage: a test that fails in the measuring run alone is no
// failure of crap (4.6); it is named, with the seed of test (V7).
func TestCrapATestThatFailsOnlyUnderCoverage(t *testing.T) {
	t.Parallel()
	out := crapPasses(t, floortest.Fixture(t, "crap-cover-fails"), "1 function judged, 1 test failed in the measuring run")
	_, seed, _ := strings.Cut(lineOf(out, "test"), ", seed ")
	seed, _, _ = strings.Cut(seed, ";")
	block := "\n\ncrap\n  Failed in the measuring run (crap judged the coverage that was written):\n    ./c  TestCover\n  Seed: " + seed +
		"\n  Reproduce: env GOTOOLCHAIN=" + floortest.Toolchain(t) + " CGO_ENABLED=0 go test -shuffle=" + seed + " -coverpkg=./... -cover ./c\n\n"
	if !ranAndPassed(out, "test") || seed == "" || !strings.Contains(out, block) {
		t.Fatalf("output:\n%s", out)
	}
}

// One function judged, the literal: func _ is no unit (4.1).
func TestCrapAFunctionLiteralAndAFunctionNamedUnderscore(t *testing.T) {
	t.Parallel()
	crapRefuses(t, floortest.Fixture(t, "crap-literal"), "1 finding; 1 function judged",
		filePos("lit/lit.go", 5, 16)+fmt.Sprintf(notRun, "function literal", 9))
}

// TestCrapFoldsAClosureIntoItsFunction: Outer and its closure have 3 branches each.
func TestCrapFoldsAClosureIntoItsFunction(t *testing.T) {
	t.Parallel()
	crapRefuses(t, floortest.Fixture(t, "crap-closure"), "1 finding; 1 function judged", filePos("clo/clo.go", 5, 6)+fmt.Sprintf(notRun, "Outer", 11))
}

func TestCrapPrintsAMethodWithoutItsReceiver(t *testing.T) {
	t.Parallel()
	crapRefuses(t, floortest.Fixture(t, "crap-method"), "1 finding; 1 function judged", filePos("m/m.go", 8, 11)+fmt.Sprintf(notRun, "Step", 9))
}

func TestCrapIsNotRunAfterAFailedTest(t *testing.T) {
	t.Parallel()
	code, out := runFloor(t, floortest.Fixture(t, "test-fail"), ledger.Embedded(), floortest.Env(t), "check", "crap")
	if code != 1 || !lineReads(lineOf(out, "crap"), "crap", "not run", "the tests failed") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

func TestCrapIsNotRunWhenEveryFileIsBehindADiscoveredTag(t *testing.T) {
	t.Parallel()
	code, out := runFloor(t, floortest.Fixture(t, "crap-tagged"), ledger.Embedded(), floortest.Env(t), "check", "crap")
	if code != 0 || !lineReads(lineOf(out, "test"), "test", "not run", "no packages") ||
		!lineReads(lineOf(out, "crap"), "crap", "not run", "no packages") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestCrapInAModuleWithNoTests is Review Focus 2: with no test file n is in the profile at 0
// (trial 1), so N is refused as run by no test, never as a file no test binary wrote coverage for.
func TestCrapInAModuleWithNoTests(t *testing.T) {
	t.Parallel()
	out := crapRefuses(t, floortest.Fixture(t, "crap-no-tests"), "1 finding; 1 function judged", filePos("n/n.go", 5, 6)+fmt.Sprintf(notRun, "N", 9))
	if strings.Contains(out, "no test binary wrote coverage") {
		t.Fatalf("output:\n%s", out)
	}
}
```

- [ ] **Step 2: Run them to see them fail**

Run: `go test -count=1 -run '^TestCrap' ./cmd/floor`
Expected: FAIL. Each test but one stops in `floortest.Fixture` with `stat .: no such file or
directory`. `TestCrapIsNotRunAfterAFailedTest` passes: its fixture, `test-fail`, exists, and tasks
9, 17 and 18 made its outcome; it holds section 7.3's last bullet.

- [ ] **Step 3: Create the thirteen fixtures**

In the table, `F(k)` is a function in the shape: the line `// F steps n down once for each limit it
passes.`, then `func F(n int) int {`, then for i = 1 to k the lines `if n > i {`, `n--` and `}`,
then `return n` and `}`, indented as gofumpt writes them. A Go file is its package comment (the
cell's text in quotes, after `// `), `package <its folder's name>`, an empty line, then its
declarations in order with an empty line between two; so its first function's name stands at line
5, column 6, and a second one after an `F(4)` at line 22. A test cell `F(x) = y` is the folder's
test file: `package <its folder's name>`, imports `testing` (and, for `p.F`, the fixture's package
`p` in a second group), and `TestF`, which calls `t.Errorf("F(x) = %d, want y", got)` unless `F(x)`
returns y, as `testdata/fixtures/test-fail/add_test.go` is written. Each `go.mod` is `module
example.com/<the fixture's folder name without its hyphens>`, an empty line, `go 1.26.0`. `Half`
is `// Half returns n divided by 2.` and `func Half(n int) int { return n / 2 }`.

| Fixture | Path | Content |
| --- | --- | --- |
| `crap-thirty` | `big/big.go` | "Package big holds a function of thirty branches that its test runs in full."; `Big(29)` |
| | `big/big_test.go` | `Big(100) = 71`, which runs all 59 statements |
| `crap-five` | `five/five.go` | "Package five holds a function of five branches."; `Five(4)` |
| `crap-other-package` | `lib/lib.go` | "Package lib holds a function that only another package's test runs."; `Lib(4)` |
| | `app/app.go` | "Package app holds the test that runs lib."; no declaration |
| | `app/app_test.go` | `lib.Lib(10) = 6` |
| `crap-norace` | `norace/norace.go` | `//go:build !race` and an empty line first; "Package norace builds only without the race detector and has no test file."; `Step(4)` |
| | `user/user.go` | "Package user holds the test that runs norace."; no declaration |
| | `user/user_test.go` | `//go:build !race` and an empty line first; `norace.Step(10) = 6` |
| `crap-no-coverage` | `q/q.go` | "Package q holds two functions that no test binary measures."; `Five(4)`, `Big(29)` |
| | `q/q_test.go` | below |
| `crap-linux-only` | `l/l_linux.go` | "Package l builds only on Linux."; `Down(4)` |
| | `l/l_linux_test.go` | `Down(10) = 6` |
| | `m/m.go`, `m/m_test.go` | "Package m builds on every system."; `Half`; and `Half(4) = 2` |
| `crap-host-build` | `a/a.go`, `a/a_linux.go` | `testdata/fixtures/host-gap/c/c.go` and `c/c_linux.go`, with `a` for `c` in the package clause and the package comment |
| | `t/t.go`, `t/t_test.go` | "Package t holds a function that its test runs."; `Down(4)`; and `Down(10) = 6` |
| `crap-cover-fails` | `c/c.go` | "Package c holds a function whose test fails when coverage is on."; `Half` |
| | `c/c_test.go` | below |
| `crap-literal` | `lit/lit.go` | "Package lit holds a function literal outside every declaration and a function named _."; `Classify(4)` with its `func` line written `var Classify = func(n int) int {`; then `_(4)` without its comment line |
| `crap-closure` | `clo/clo.go` | "Package clo holds a function with a closure, which counts as part of it."; `// Outer steps n down once for each limit it passes, two of them in a closure.`, `func Outer(n int) int {`, the blocks of i = 1 and 2, then `step := func(m int) int {` holding `if m > 3 { m-- }`, `if m > 4 { m-- }` and `return m`, its `}`, then `return step(n)` and `}` |
| `crap-method` | `m/m.go` | "Package m holds a method of five branches."; `// T is the receiver of Step.` and `type T struct{}`; `Step(4)` with its `func` line written `func (*T) Step(n int) int {` |
| `crap-tagged` | `tag/tag.go` | `//go:build integration` and an empty line first; "Package tag builds only with the tag integration."; `// Answer returns 42.` and `func Answer() int { return 42 }` |
| `crap-no-tests` | `n/n.go` | "Package n holds a function of five branches in a module with no test file."; `N(4)` |

The positions the tests name follow: `Big`, `Five`, `Down`, `N` at 5:6; `q`'s `Big` at 22:6; the
literal's `func` at 5:16; `Step` at 8:11.

`crap-no-coverage/q/q_test.go`:

```go
package q

import (
	"os"
	"testing"
)

// TestMain exits before m.Run, so this test binary writes no coverage (trial 27).
func TestMain(_ *testing.M) {
	os.Exit(0)
}
```

`crap-cover-fails/c/c_test.go`:

```go
package c

import "testing"

// TestCover fails only when coverage is on, as a test that expects its child's
// exact output does (trial 29).
func TestCover(t *testing.T) {
	if mode := testing.CoverMode(); mode != "" {
		t.Fatalf("coverage is on, in mode %s", mode)
	}
	if got := Half(4); got != 2 {
		t.Errorf("Half(4) = %d, want 2", got)
	}
}
```

`user_test.go` of `crap-norace` stands behind `!race` because under the race detector `norace` has
no file, so a test that imports it could not build in `test`'s first run; `test` then tests `user`
in its second run, without the race detector (`HostPlan.Plain` of `internal/repo/tags.go`), and the
measuring run compiles both (tried: `go test -race ./...` passed, `user` with no test files; the
measuring form ran all 9 statements of `Step`).

`crap-host-build` defines the function that `a/a.go` calls in `a/a_linux.go`, a file of the same
package, as section 7.3 says: off Linux `a.go` then does not compile, which fails every test
binary of the run (trials 9 and 31; section 6.1). In another package it would be a setup failure
that fails only `a` (trial 31), and `crap` would not read `gap`.

- [ ] **Step 4: Run them to see them pass**

Run: `go test -count=1 -run '^TestCrap' ./cmd/floor`
Expected: `ok  	github.com/nzneit/gofloor/cmd/floor`. A count or a position that differs from the
test's is a finding to report, not a value to copy into the test: each was tried as the preamble
says.

- [ ] **Step 5: Run the gate**

The gate of Global Constraints, from the repository root: forms 1 to 4 pass, and forms 2 and 3 run
these tests under go1.26.0. Form 5 applies to no file: the task changes no Go file of gofloor's
packages, and its fixtures, two of which hold a function of 30 branches on purpose, lie under
`testdata`, which neither the Go command's `./...` nor gofloor's own run searches (0.1 design,
section 5, rule 7). The coverage check before task 18 does not apply. Form 6 is the second form:
`go run ./cmd/floor check build lint crap` reads `crap ok` and ends `Result: PASS with gaps
(compromised)`, with `Suppressions in this repo: 2`; its `lint` holds the new test file to every
lint row (its helpers call `t.Helper()` first, for `thelper`).

- [ ] **Step 6: Commit**

Message file: `Add the thirteen fixtures of the rule crap and the tests that prove each on every
host`, a blank line, then `Error surface: none added.`

```
git add cmd/floor/crap_rule_test.go testdata/fixtures/crap-thirty testdata/fixtures/crap-five testdata/fixtures/crap-other-package testdata/fixtures/crap-norace testdata/fixtures/crap-no-coverage testdata/fixtures/crap-linux-only testdata/fixtures/crap-host-build testdata/fixtures/crap-cover-fails testdata/fixtures/crap-literal testdata/fixtures/crap-closure testdata/fixtures/crap-method testdata/fixtures/crap-tagged testdata/fixtures/crap-no-tests
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 21: The fixtures of what passes or is left out

Spec: section 7.3, the bullets on: the tests of an exempt folder; suppressions; an exempt folder
and its entries; units counted and not judged, the stub judged; a `//line` directive to a grammar
file and to a hand-written file; a nested module through a local `replace`. Section 7.4, the
check `crap`: "a comment that breaks the one form, reported by `lint` and by `crap` both". Review
Focus 1.

**Files:**
- Create: `testdata/fixtures/crap-exempt-tests/`, `crap-suppress/`, `crap-exempt/`,
  `crap-not-judged/`, `crap-line-grammar/`, `crap-line-hand/`, `crap-replace/` (each under
  `testdata/fixtures/`)
- Test: `cmd/floor/crap_scope_test.go`

**Interfaces:**
- Consumes: as task 20; `lineReads`, `filePos`, `crapGroup`, `crapPasses` (task 20);
  the entry check, the count and the listing (task 19).
- Produces: nothing that a later task reads; the tests below are this task's.

**Before starting.** This task uses task 20's helpers (its Interfaces), so it comes after
task 20. In a run of several modules each module has its own summary block headed by its path, and
a check's section is headed `<check> · <module>`; `blockOf` finds a block as `TestNestedModules`
does. No fixture needs a C compiler: `nj/c.go` is compiled only with cgo on, so never by `build`
or `lint` (cgo off, linux/amd64) nor by the measuring run (cgo off), and by `test`'s first run
only where `CCWorks` finds a working C compiler, which compiles it (tried with gcc under both
releases). That run compiles `shared_cgo.go` and leaves the stub out, so `test` tests `nj` again
in its second run, with cgo off (`HostPlan.Plain`); with no C compiler the first run has cgo off
and compiles the stub. Each run compiles one `Shared`, and the test passes in each.

- [ ] **Step 1: Write the failing tests**

`cmd/floor/crap_scope_test.go`, package `main`, importing `os`, `path/filepath`, `strings`,
`testing`, `floortest` and `ledger`:

```go
// blockOf is the summary block of module in out, the output of a run of several modules: its
// heading, the module's path, and its check lines, each ended by a newline.
func blockOf(out, module string) string {
	for b := range strings.SplitSeq(out, "\n\n") {
		if heading, _, _ := strings.Cut(b, "\n"); heading == module {
			return b + "\n"
		}
	}
	return ""
}

// sectionOf is the part of out headed by the line heading, that line included, up to its end.
func sectionOf(out, heading string) string {
	_, rest, _ := strings.Cut(out, "\n\n"+heading+"\n")
	part, _, _ := strings.Cut(rest, "\n\n")
	return heading + "\n" + part + "\n"
}

// proofsListing is crap-exempt's listing (5.4; V17).
const proofsListing = "\n\nNot verified, allowed by floor.json\n  crap: 2 functions in proofs are exempt\n" +
	"    Reason: Programs run by hand against a cluster.\n    Left unchecked: whether tests run the branches of those functions.\n"

// noReason is lint's message for crap-suppress's comments with no reason, after the position.
const noReason = "  suppression `//nolint:crap` gives no reason; the one form is //nolint:<rule> // <reason>, at the end of the line it is for\n"

func TestCrapCountsTheTestsOfAnExemptFolder(t *testing.T) {
	t.Parallel()
	out := crapPasses(t, floortest.Fixture(t, "crap-exempt-tests"), "1 function judged, 1 exempt")
	if !strings.Contains(out, "\n\nNot verified, allowed by floor.json\n  crap: 1 function in tools is exempt\n    Reason: Helpers run by hand.\n"+
		"    Left unchecked: whether tests run the branches of those functions.\n") {
		t.Fatalf("output:\n%s", out)
	}
}

// TestCrapSuppressions: Silenced and NoReason are silenced, Tested passes and is not reported, Four
// and Limit are reported under crap, NoReason and Limit by lint (5.3).
func TestCrapSuppressions(t *testing.T) {
	t.Parallel()
	code, out := runFloor(t, floortest.Fixture(t, "crap-suppress"), ledger.Embedded(), floortest.Env(t), "check", "lint", "crap")
	lintPart, crapPart := sectionOf(out, "lint"), sectionOf(out, "crap")
	unused := "\n    " + filePos("s/s.go", 42, 24) + "  directive `//nolint:crap // four branches are never refused` is unused for linter \"crap\"\n"
	if code != 1 || !lineReads(lineOf(out, "crap"), "crap", "FAIL", "2 findings; 4 functions judged") ||
		!strings.Contains(crapPart, "\n  nolintlint (2): ") || !strings.Contains(crapPart, unused) || strings.Contains(crapPart, "\n  crap (") ||
		!strings.Contains(lintPart, "\n  nolintlint (2): ") || !strings.Contains(lintPart, "\n    "+filePos("s/s.go", 56, 28)+noReason) ||
		strings.Contains(out, filePos("s/s.go", 8, 28)) || strings.Contains(out, filePos("s/s.go", 25, 26)) ||
		!strings.Contains(out, "\nSuppressions in this repo: 5\n  crap 5\n") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// Limit's comment has no reason and stands at no function (7.4).
func TestCrapAndLintBothReportABrokenSuppression(t *testing.T) {
	t.Parallel()
	code, out := runFloor(t, floortest.Fixture(t, "crap-suppress"), ledger.Embedded(), floortest.Env(t), "check", "lint", "crap")
	at := "\n    " + filePos("s/s.go", 5, 17)
	if code != 1 || !strings.Contains(sectionOf(out, "lint"), at+noReason) ||
		!strings.Contains(sectionOf(out, "crap"), at+"  directive `//nolint:crap` is unused for linter \"crap\"\n") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// Review Focus 1: proofs is a nested module's own folder, as in rollproof (5.4).
func TestCrapExemptsANestedModulesOwnFolder(t *testing.T) {
	t.Parallel()
	code, out := runFloor(t, floortest.Fixture(t, "crap-exempt"), ledger.Embedded(), floortest.Env(t), "check", "crap")
	if code != 0 || !lineReads(lineOf(blockOf(out, "."), "crap"), "crap", "ok", "1 function judged") ||
		!lineReads(lineOf(blockOf(out, "proofs"), "crap"), "crap", "ok", "0 functions judged, 2 exempt") ||
		!strings.Contains(out, proofsListing) || strings.Count(out, "  crap: 2 functions in proofs are exempt\n") != 1 {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

func TestCrapExemptFolderOnCheckLintAlone(t *testing.T) {
	t.Parallel()
	code, out := runFloor(t, floortest.Fixture(t, "crap-exempt"), ledger.Embedded(), floortest.Env(t), "check", "lint")
	if code != 0 || !strings.Contains(out, proofsListing) || lineOf(blockOf(out, "proofs"), "lint") == "" ||
		lineOf(blockOf(out, "proofs"), "crap") != "" || !strings.HasPrefix(lastLine(out), "Result: PASS") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// Each floor.json, written into the copy in turn, stops check and fix with V15's message.
func TestCrapEntriesThatAreRefused(t *testing.T) {
	t.Parallel()
	dir := floortest.Fixture(t, "crap-exempt")
	const form = ` must be a folder's path from the root module's folder, written with slashes as path.Clean leaves it, not ".", with no ".." and no backslash`
	const none = " names no folder that holds a Go file that is not a test file"
	tests := []struct{ floorJSON, cause string }{
		{`{"crap": {"exempt": ["notes"], "reason": "r"}}`, `crap.exempt entry "notes"` + none},
		{`{"crap": {"exempt": ["proofs"]}}`, "crap.reason is required, because exempt names 1 folder, where the standard profile names none"},
		{`{"crap": {"exempt": ["."], "reason": "r"}}`, `crap.exempt entry "."` + form},
		{`{"crap": {"exempt": ["proof"], "reason": "r"}}`, `crap.exempt entry "proof"` + none},
		{`{"crap": {"exempt": ["proofs/"], "reason": "r"}}`, `crap.exempt entry "proofs/"` + form},
		{`{"crap": {"exempt": ["proofs/cmd/run/main.go"], "reason": "r"}}`, `crap.exempt entry "proofs/cmd/run/main.go"` + none},
	}
	for _, tt := range tests {
		if err := os.WriteFile(filepath.Join(dir, "floor.json"), []byte(tt.floorJSON), 0o644); err != nil {
			t.Fatal(err)
		}
		for _, command := range []string{"check", "fix"} {
			if code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), command); code != 2 || lastLine(out) != "Result: ERROR (floor.json: "+tt.cause+")" {
				t.Errorf("%s with %s: code %d, output:\n%s", command, tt.floorJSON, code, out)
			}
		}
	}
}

// TestCrapCountsWhatItDoesNotJudge: of nj's five functions of 5 branches only the !cgo stub is
// judged, and the measuring run compiled it with cgo off, on every host (trials 22 and 40).
func TestCrapCountsWhatItDoesNotJudge(t *testing.T) {
	t.Parallel()
	crapPasses(t, floortest.Fixture(t, "crap-not-judged"), "1 function judged, 1 in generated files, 3 outside the target's build")
}

// TestCrapALineDirectiveToAGrammarFile: the profile names p/grammar.y, which is dropped (trial 15).
func TestCrapALineDirectiveToAGrammarFile(t *testing.T) {
	t.Parallel()
	crapPasses(t, floortest.Fixture(t, "crap-line-grammar"), "0 functions judged, 1 in generated files")
}

// hand.go's function of 30 branches is only counted (4.6, the ways past the rule; trial 32).
func TestCrapALineDirectiveToAHandWrittenFile(t *testing.T) {
	t.Parallel()
	crapPasses(t, floortest.Fixture(t, "crap-line-hand"), "0 functions judged, 1 in generated files, 1 in files a line directive touches")
}

// The root's test runs sub's Five, which sub's own run does not (trial 16; 0.1 design, 5, rule 7).
func TestCrapMeasuresEachModuleAlone(t *testing.T) {
	t.Parallel()
	code, out := runFloor(t, floortest.Fixture(t, "crap-replace"), ledger.Embedded(), floortest.Env(t), "check", "crap")
	refused := filePos("sub/s/s.go", 5, 6) + "  Five has 5 branches; tests run 0 of its 9 statements and must run at least 1"
	if code != 1 || !lineReads(lineOf(blockOf(out, "."), "crap"), "crap", "ok", "1 function judged") ||
		!lineReads(lineOf(blockOf(out, "sub"), "crap"), "crap", "FAIL", "1 finding; 1 function judged") ||
		!strings.Contains(out, "\n\ncrap · sub"+crapGroup(refused)) {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}
```

- [ ] **Step 2: Run them to see them fail**

Run: `go test -count=1 -run '^TestCrap' ./cmd/floor`
Expected: FAIL. Task 20's tests pass; each test of this task stops in `floortest.Fixture` with
`stat .: no such file or directory`.

- [ ] **Step 3: Create the seven fixtures**

The notation of task 20's step 3. `crap-exempt/floor.json` is section 5.4's example, byte for
byte, then a newline; `crap-exempt-tests/floor.json` is the same with `tools` for `proofs` and
`Helpers run by hand.` for the reason.

| Fixture | Path | Content |
| --- | --- | --- |
| `crap-exempt-tests` | `lib/lib.go` | "Package lib holds a function that only the test of an exempt folder runs."; `Lib(4)` |
| | `tools/tools.go` | "Package tools holds helpers run by hand."; `// Twice returns twice n.` and `func Twice(n int) int { return 2 * n }` |
| | `tools/tools_test.go` | `lib.Lib(10) = 6` |
| `crap-suppress` | `s/s.go` | "Package s holds suppressions of crap, two of which can suppress nothing."; `// Limit is the last limit a function here steps past.` and `const Limit = 4 //nolint:crap`; then `Silenced(4)`, `Tested(4)`, `Four(3)` and `NoReason(4)`, whose `func` lines end `{ //nolint:crap // run by hand against a cluster`, `{ //nolint:crap // a test runs it, so this suppresses nothing`, `{ //nolint:crap // four branches are never refused` and `{ //nolint:crap` |
| | `s/s_test.go` | `Tested(10) = 6` |
| `crap-exempt` | `lib/lib.go`, `lib/lib_test.go` | "Package lib holds a function that its test runs."; `Lib(4)`; and `Lib(10) = 6` |
| | `notes/notes.txt` | `Notes on how the programs in proofs are run. This folder holds no Go file.` |
| | `proofs/go.mod` | `module example.com/crapexempt/proofs`, an empty line, `go 1.26.0` |
| | `proofs/cmd/run/main.go` | "Command run is a program run by hand against a cluster."; `package main`; `import "os"`; `func main() {`, `os.Exit(step(len(os.Args)))`, `}`; `step(4)` |
| `crap-not-judged` | `nj/doc.go` | "Package nj holds functions that crap counts and does not judge, and a stub it judges."; no declaration |
| | `nj/gen.go` | `// Code generated by hand for this fixture. DO NOT EDIT.`, an empty line, `package nj`, an empty line, `Generated(4)` |
| | `nj/nj_windows.go` | `package nj`, an empty line, `Windows(4)` |
| | `nj/c.go` | `package nj`, an empty line, `import "C"`, an empty line, `ViaC(4)` |
| | `nj/shared_cgo.go` | `//go:build cgo`, an empty line, `package nj`, an empty line, `Shared(4)` |
| | `nj/shared_nocgo.go` | `//go:build !cgo`, an empty line, `package nj`, an empty line, `Shared(4)` |
| | `nj/nj_test.go` | `Shared(10) = 6` |
| `crap-line-grammar` | `p/parser.go` | below |
| | `p/parser_test.go` | `Parse(1) = 2` |
| `crap-line-hand` | `p/gen.go` | below |
| | `p/hand.go` | "Package p holds a hand-written function that a line directive in gen.go leaves only counted."; `Big(29)` |
| | `p/p_test.go` | `Gen(1) = 2` |
| `crap-replace` | `go.mod` | below |
| | `app/app.go`, `app/app_test.go` | "Package app calls into the nested module sub."; `import "example.com/crapreplace/sub/s"`; `// Run returns s.Five of n.` and `func Run(n int) int { return s.Five(n) }`; and `Run(10) = 6` |
| | `sub/go.mod` | `module example.com/crapreplace/sub`, an empty line, `go 1.26.0` |
| | `sub/s/s.go` | "Package s holds a function that no test of its own module runs."; `Five(4)` |

The suppressions of `s/s.go` stand at 5:17 (`Limit`), 8:28 (`Silenced`), 25:26 (`Tested`), 42:24
(`Four`) and 56:28 (`NoReason`); `sub/s/s.go`'s `Five` at 5:6.

`crap-line-grammar/p/parser.go`, then `crap-line-hand/p/gen.go`:

```go
// Code generated by goyacc -o parser.go grammar.y. DO NOT EDIT.

// Package p holds a parser generated from grammar.y.
package p

//line grammar.y:10
func Parse(n int) int {
	return n + 1
}
```

```go
// Code generated by hand for this fixture. DO NOT EDIT.

package p

//line hand.go:5
func Gen(n int) int {
	return n + 1
}
```

`crap-replace/go.mod` (tidy as it is: `go mod tidy -diff` printed nothing under go1.27.4, and `go
mod download -modfile=<a copy>`, as `Fetch` runs it, passed offline):

```
module example.com/crapreplace

go 1.26.0

require example.com/crapreplace/sub v0.0.0

replace example.com/crapreplace/sub => ./sub
```

- [ ] **Step 4: Run them to see them pass**

Run: `go test -count=1 -run '^TestCrap' ./cmd/floor`
Expected: `ok  	github.com/nzneit/gofloor/cmd/floor`. A count or a position that differs from the
test's is a finding to report, not a value to copy. Three tests run `lint` on `crap-exempt` and
`crap-suppress`, which no run of this file's writer did: a lint finding there other than those
the tests name is a fault of the fixture, to be fixed in it.

- [ ] **Step 5: Run the gate**

As task 20's step 5: forms 1 to 4; form 5 applies to no file, and `crap-line-hand` holds a function
of 30 branches on purpose; form 6 is the second form, which reads `crap ok`, ends `Result: PASS
with gaps (compromised)`, and still gives `Suppressions in this repo: 2`: the comments of
`crap-suppress` lie under `testdata`, which gofloor does not search.

- [ ] **Step 6: Commit**

Message file: `Add the seven fixtures of what crap passes or leaves out, and their tests`, a blank
line, then `Error surface: none added.`

```
git add cmd/floor/crap_scope_test.go testdata/fixtures/crap-exempt-tests testdata/fixtures/crap-suppress testdata/fixtures/crap-exempt testdata/fixtures/crap-not-judged testdata/fixtures/crap-line-grammar testdata/fixtures/crap-line-hand testdata/fixtures/crap-replace
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```
