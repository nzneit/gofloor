package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/repo"
)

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
func crapGroup(findings ...string) string { return rowGroup("crap", findings...) }

// rowGroup is the group of the ledger's row rule as report prints it: its heading with the
// number of findings, the row's reason and fix, then one line for each finding, as given.
func rowGroup(rule string, findings ...string) string {
	row, _ := ledger.Embedded().Row(rule)
	return fmt.Sprintf("\n  %s (%d): %s\n    Why: %s\n    Fix: %s\n    %s\n",
		rule, len(findings), row.DefectClass, row.Reason, row.Fix, strings.Join(findings, "\n    "))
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

// TestCrapAFunctionLiteralAndAFunctionNamedUnderscore: one function judged, the literal: func _ is
// no unit (4.1).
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
