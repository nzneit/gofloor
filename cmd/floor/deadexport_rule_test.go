package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
)

// deadexportGroup is the group of the row deadexport as report prints it: its heading with the
// number of findings, the row's reason and fix, then one line for each finding, each written as
// filePos writes a file, two spaces, and the message.
func deadexportGroup(findings ...string) string { return rowGroup("deadexport", findings...) }

// suppressAt appends " //nolint:deadexport // kept for a build this floor does not make" to each
// given line of file, a slash path in dir, in the copy the test owns.
func suppressAt(t *testing.T, dir, file string, lines ...int) {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(file))
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// The text after the last newline is no line, so a line past the end is refused.
	text := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	for _, n := range lines {
		if n < 1 || n > len(text) {
			t.Fatalf("%s has no line %d", file, n)
		}
		text[n-1] += " //nolint:deadexport // kept for a build this floor does not make"
	}
	if err := os.WriteFile(path, []byte(strings.Join(text, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

const (
	isDead           = " is dead: no program, test or exported API of this module reaches it"
	noRoot           = "; no program, test or API that this floor builds calls into this module"
	unusedDeadexport = "    %s  directive `//nolint:deadexport // %s` is unused for linter \"deadexport\"\n"
	deadNoReason     = "  suppression `//nolint:deadexport` gives no reason; the one form is //nolint:<rule> // <reason>, at the end of the line it is for\n"
)

// genericMethodsToolchain is the 1.27 toolchain of the proofs' matrix, which every proofs job holds
// in its module cache: the release that deadexport-generic-methods and
// deadexport-generic-method-bodies, whose methods have type parameters, run under on every proofs
// job (7.3; V28). TestTheProofsRunTheToolchainsTheTestsName holds it to the matrix.
const genericMethodsToolchain = "go1.27.4"

// TestDeadexportAModuleWhoseOnlyProgramIsForWindows is the judge's T7: Start and Stop are called
// only from a program for Windows, which the floor does not build, so both are findings, and the
// note says that nothing it builds calls into the module and counts the file it did not compile
// (4.5; 5.1; 5.5; V13).
func TestDeadexportAModuleWhoseOnlyProgramIsForWindows(t *testing.T) {
	t.Parallel()
	dir := floortest.Fixture(t, "deadexport-windows-only")
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "deadexport")
	if code != 1 ||
		!lineReads(lineOf(out, "deadexport"), "deadexport", "FAIL", "2 findings; 2 functions judged"+noRoot+" (1 file not compiled for linux/amd64)") ||
		!strings.Contains(out, "\n\ndeadexport"+deadexportGroup(
			filePos("internal/svc/svc.go", 5, 6)+"  Start"+isDead,
			filePos("internal/svc/svc.go", 8, 6)+"  Stop"+isDead)) {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestDeadexportAModuleOfInternalPackagesAlone: a module of internal packages, with no program and
// no test, has nothing that calls into it, so each of its functions is a finding and the note says
// so, with no count of files (5.1; 5.5; V13).
func TestDeadexportAModuleOfInternalPackagesAlone(t *testing.T) {
	t.Parallel()
	dir := floortest.Fixture(t, "deadexport-internal-only")
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "deadexport")
	if code != 1 ||
		!lineReads(lineOf(out, "deadexport"), "deadexport", "FAIL", "2 findings; 2 functions judged"+noRoot) ||
		!strings.Contains(out, "\n\ndeadexport"+deadexportGroup(
			filePos("internal/store/store.go", 5, 6)+"  Open"+isDead,
			filePos("internal/store/store.go", 8, 6)+"  Size"+isDead)) {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestDeadexportTheTagSetsOfTrial3: over the sets none and e2e, a function is a finding only when
// no set reaches it, so the functions called behind e2e, by its test behind e2e and behind !e2e are
// not, and exactly the function called by nothing and the dead function behind e2e are (trial 3;
// 4.3).
func TestDeadexportTheTagSetsOfTrial3(t *testing.T) {
	t.Parallel()
	dir := floortest.Fixture(t, "deadexport-tag-sets")
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "deadexport")
	if code != 1 ||
		!lineReads(lineOf(out, "deadexport"), "deadexport", "FAIL", "2 findings; 5 functions judged") ||
		!strings.Contains(out, "\n\ndeadexport"+deadexportGroup(
			filePos("internal/lib/lib.go", 14, 6)+"  Nothing"+isDead,
			filePos("internal/lib/tagged.go", 6, 6)+"  TaggedDead"+isDead)) {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestDeadexportACallerBehindASecondTag is the judge's T8: F's only caller is behind cluster, a
// build the floor does not make for F behind e2e, so that F is a finding; a suppression at its line
// silences it and is used (4.5; 5.3).
func TestDeadexportACallerBehindASecondTag(t *testing.T) {
	t.Parallel()
	dir := floortest.Fixture(t, "deadexport-two-tags")
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "deadexport")
	if code != 1 ||
		!lineReads(lineOf(out, "deadexport"), "deadexport", "FAIL", "1 finding; 2 functions judged") ||
		!strings.Contains(out, "\n\ndeadexport"+deadexportGroup(filePos("internal/p/f_e2e.go", 6, 6)+"  F"+isDead)) {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
	suppressAt(t, dir, "internal/p/f_e2e.go", 6)
	code, out = runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "deadexport")
	if code != 0 || !lineReads(lineOf(out, "deadexport"), "deadexport", "ok", "2 functions judged") ||
		strings.Contains(out, "is unused for linter") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestDeadexportComesBeforeCrap is the judge's T9: a dead exported function of 5 branches that no
// test runs is a finding of both checks, and deadexport's section comes before crap's, since its
// line does (D2; D12).
func TestDeadexportComesBeforeCrap(t *testing.T) {
	t.Parallel()
	dir := floortest.Fixture(t, "deadexport-crap")
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "deadexport", "crap")
	dead := strings.Index(out, "\n\ndeadexport"+deadexportGroup(filePos("internal/k/k.go", 8, 6)+"  Grade"+isDead))
	crap := strings.Index(out, "\n\ncrap"+crapGroup(filePos("internal/k/k.go", 8, 6)+"  Grade has 5 branches; tests run 0 of its 9 statements and must run at least 1"))
	if code != 1 ||
		!lineReads(lineOf(out, "deadexport"), "deadexport", "FAIL", "1 finding; 2 functions judged") ||
		!lineReads(lineOf(out, "crap"), "crap", "FAIL", "1 finding; 3 functions judged") ||
		dead < 0 || crap < 0 || dead > crap ||
		!strings.Contains(out, "\nResult: FAIL (deadexport, crap)\n") ||
		lastLine(out) != "Rerun one check: go tool floor check deadexport" {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestDeadexportCallersInBuildsTheFloorDoesNotMake: the only callers of three functions are in a
// file for Windows, a file that imports "C" and a generator behind //go:build ignore, none of which
// the floor builds, so all three are findings; a suppression at each silences it, and the count of
// suppressions names the rule (4.5; 5.3).
func TestDeadexportCallersInBuildsTheFloorDoesNotMake(t *testing.T) {
	t.Parallel()
	dir := floortest.Fixture(t, "deadexport-other-builds")
	w := "internal/work/work.go"
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "deadexport")
	if code != 1 ||
		!lineReads(lineOf(out, "deadexport"), "deadexport", "FAIL", "3 findings; 4 functions judged") ||
		!strings.Contains(out, "\n\ndeadexport"+deadexportGroup(
			filePos(w, 8, 6)+"  ForWindows"+isDead,
			filePos(w, 11, 6)+"  ForCgo"+isDead,
			filePos(w, 14, 6)+"  ForGenerator"+isDead)) {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
	suppressAt(t, dir, w, 8, 11, 14)
	code, out = runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "deadexport")
	if code != 0 || !lineReads(lineOf(out, "deadexport"), "deadexport", "ok", "4 functions judged") ||
		!strings.Contains(out, "\nSuppressions in this repo: 3\n  deadexport 3\n") || lastLine(out) != "Result: PASS" {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestDeadexportSuppressionsThatSilenceNothing: a suppression at a line with no function, at a
// function that is called, at a function only one tag set reports, and at a signature's opening
// brace rather than its name, are each a finding of nolintlint under deadexport; the suppression
// with no reason silences its function, while lint reports that it gives no reason (5.3; Review
// Focus 4).
func TestDeadexportSuppressionsThatSilenceNothing(t *testing.T) {
	t.Parallel()
	dir := floortest.Fixture(t, "deadexport-suppress")
	s := "internal/s/s.go"
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "lint", "deadexport")
	if code != 1 || !lineReads(lineOf(out, "deadexport"), "deadexport", "FAIL", "4 findings; 4 functions judged") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
	section := sectionOf(t, out, "deadexport")
	unused := "\n" + fmt.Sprintf(unusedDeadexport, filePos(s, 5, 17), "no function stands at this line") +
		fmt.Sprintf(unusedDeadexport, filePos(s, 8, 36), "the program calls it") +
		fmt.Sprintf(unusedDeadexport, filePos(s, 11, 31), "only one tag set reports it") +
		fmt.Sprintf(unusedDeadexport, filePos(s, 19, 9), "at the opening brace, not at the name")
	if !strings.Contains(section, "\n  nolintlint (4): ") || !strings.Contains(section, unused) ||
		strings.Contains(section, "\n  deadexport (") ||
		!lineReads(lineOf(out, "lint"), "lint", "FAIL", "1 finding") ||
		!strings.Contains(sectionOf(t, out, "lint"), "\n    "+filePos(s, 14, 34)+deadNoReason) ||
		!strings.Contains(out, "\nSuppressions in this repo: 6\n  deadexport 6\n") ||
		!strings.Contains(out, "\nResult: FAIL (lint, deadexport)\n") ||
		strings.Contains(out, "NoReason"+isDead) || strings.Contains(out, "Spread"+isDead) {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestADeadexportSuppressionOnASignatureOfSeveralLines is Review Focus 4: Spread's signature spans
// three lines; it is found at its name's line, so the suppression there silences it, and the one at
// its opening brace's line silences nothing, before and after the first is cut (5.3).
func TestADeadexportSuppressionOnASignatureOfSeveralLines(t *testing.T) {
	t.Parallel()
	dir := floortest.Fixture(t, "deadexport-suppress")
	s := "internal/s/s.go"
	atBrace := fmt.Sprintf(unusedDeadexport, filePos(s, 19, 9), "at the opening brace, not at the name")
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "deadexport")
	if code != 1 || !lineReads(lineOf(out, "deadexport"), "deadexport", "FAIL", "4 findings; 4 functions judged") ||
		!strings.Contains(out, atBrace) || strings.Contains(out, "Spread"+isDead) {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
	path := filepath.Join(dir, filepath.FromSlash(s))
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	cut := strings.Replace(string(data), " //nolint:deadexport // kept for a build this floor does not make", "", 1)
	if err := os.WriteFile(path, []byte(cut), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out = runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "deadexport")
	if code != 1 || !lineReads(lineOf(out, "deadexport"), "deadexport", "FAIL", "5 findings; 4 functions judged") ||
		!strings.Contains(out, atBrace) ||
		!strings.Contains(out, "\n\ndeadexport"+deadexportGroup(filePos(s, 17, 6)+"  Spread"+isDead)) {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestDeadexportIsNotRunWhenTheBuildFails: a module whose build fails is not analysed (5.5).
func TestDeadexportIsNotRunWhenTheBuildFails(t *testing.T) {
	t.Parallel()
	dir := floortest.Fixture(t, "build-compile")
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "deadexport")
	if code != 1 || !lineReads(lineOf(out, "deadexport"), "deadexport", "not run", "the build failed") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestDeadexportMethodsWithTypeParameters: under go1.27.4, a public method with type parameters
// roots the one function it calls, and such a method of an internal type the API hands out, or
// promoted to a handed-out type from an embedded Gen[int], is no finding; such a method of a type
// the program converts to an interface, and a function nothing calls, are (7.3; 4.2, item 3; V28;
// V29).
//
// It calls builtTools first, so that the suite's one build of the tools is the toolchain under
// test's. It sets FLOOR_TEST_TOOLCHAIN with t.Setenv, so that the copy names go1.27.4 and go1.27.4
// is first on the PATH; t.Setenv forbids t.Parallel. It runs with ToolProxy's environment, so that
// the check can build the program under go1.27.4 where the suite built it under another release.
func TestDeadexportMethodsWithTypeParameters(t *testing.T) {
	builtTools(t)
	t.Setenv("FLOOR_TEST_TOOLCHAIN", genericMethodsToolchain)
	dir := floortest.Fixture(t, "deadexport-generic-methods")
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t, floortest.ToolProxy(t)...), "check", "deadexport")
	if code != 1 ||
		!lineReads(lineOf(out, "deadexport"), "deadexport", "FAIL", "2 findings; 5 functions judged") ||
		!strings.Contains(out, "\n\ndeadexport"+deadexportGroup(
			filePos("internal/k/k.go", 17, 14)+"  Shown.Never"+isDead,
			filePos("internal/k/k.go", 20, 6)+"  Dead"+isDead)) ||
		!ranAndPassed(out, "build") || !strings.Contains(out, " · "+genericMethodsToolchain+" · ") ||
		strings.Contains(out, "OnlyByGet"+isDead) || strings.Contains(out, "Box.Map"+isDead) || strings.Contains(out, "Gen.Pick"+isDead) {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestDeadexportGenericCodeIsRootedByItsGeneralInstance: public generic code whose bodies convert
// a slice of a type parameter to an interface roots what it calls, as does the unexported method
// of a constraint and of an interface that the API accepts, which another module can call through
// a public type; a public generic type that only a dead function instantiates, with an internal
// type, roots neither, and two //go:linkname pulls of generic code that nothing calls root
// nothing. So the check fails with exactly the three true findings, and never could not run
// (7.3; 4.2, items 3 and 5; D16; V29).
func TestDeadexportGenericCodeIsRootedByItsGeneralInstance(t *testing.T) {
	t.Parallel()
	dir := floortest.Fixture(t, "deadexport-generic-roots")
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "deadexport")
	if code != 1 ||
		!lineReads(lineOf(out, "deadexport"), "deadexport", "FAIL", "3 findings; 7 functions judged") ||
		!strings.Contains(out, "\n\ndeadexport"+deadexportGroup(
			filePos("internal/b/b.go", 8, 17)+"  Gen.Pick"+isDead,
			filePos("internal/k/k.go", 22, 13)+"  Impl.M"+isDead,
			filePos("internal/k/k.go", 25, 6)+"  Dead"+isDead)) ||
		strings.Contains(out, "could not run") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestDeadexportMethodsWithTypeParametersThatConvertThem: under go1.27.4, methods with type
// parameters whose bodies convert a slice of a type parameter to an interface, on a public type, on
// a public generic type, on an internal type the API hands out, and promoted to a handed-out type
// with a constraint that names its receiver's type parameter, each root the function they call, so
// the check fails with exactly the function that nothing calls, and never could not run (4.2, item
// 3; D16; V28; V29; the spike's n07 and n22). It runs as TestDeadexportMethodsWithTypeParameters
// does, and for the same reasons.
func TestDeadexportMethodsWithTypeParametersThatConvertThem(t *testing.T) {
	builtTools(t)
	t.Setenv("FLOOR_TEST_TOOLCHAIN", genericMethodsToolchain)
	dir := floortest.Fixture(t, "deadexport-generic-method-bodies")
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t, floortest.ToolProxy(t)...), "check", "deadexport")
	if code != 1 ||
		!lineReads(lineOf(out, "deadexport"), "deadexport", "FAIL", "1 finding; 7 functions judged") ||
		!strings.Contains(out, "\n\ndeadexport"+deadexportGroup(
			filePos("internal/h/h.go", 20, 6)+"  Dead"+isDead)) ||
		!ranAndPassed(out, "build") || !strings.Contains(out, " · "+genericMethodsToolchain+" · ") ||
		strings.Contains(out, "could not run") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}
