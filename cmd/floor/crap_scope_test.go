package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
)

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

// sectionOf is the part of out headed by the line heading, that line included, up to its end; it
// fails the test when out has no such part.
func sectionOf(t *testing.T, out, heading string) string {
	t.Helper()
	_, rest, ok := strings.Cut(out, "\n\n"+heading+"\n")
	if !ok {
		t.Fatalf("the output has no part headed %q:\n%s", heading, out)
	}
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
	lintPart, crapPart := sectionOf(t, out, "lint"), sectionOf(t, out, "crap")
	unused := "\n    " + filePos("s/s.go", 42, 24) + "  directive `//nolint:crap // four branches are never refused` is unused for linter \"crap\"\n"
	if code != 1 || !lineReads(lineOf(out, "crap"), "crap", "FAIL", "2 findings; 4 functions judged") ||
		!strings.Contains(crapPart, "\n  nolintlint (2): ") || !strings.Contains(crapPart, unused) || strings.Contains(crapPart, "\n  crap (") ||
		!strings.Contains(lintPart, "\n  nolintlint (2): ") || !strings.Contains(lintPart, "\n    "+filePos("s/s.go", 56, 28)+noReason) ||
		strings.Contains(out, filePos("s/s.go", 8, 28)) || strings.Contains(out, filePos("s/s.go", 25, 26)) ||
		!strings.Contains(out, "\nSuppressions in this repo: 5\n  crap 5\n") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestCrapAndLintBothReportABrokenSuppression: Limit's comment has no reason and stands at no
// function (7.4).
func TestCrapAndLintBothReportABrokenSuppression(t *testing.T) {
	t.Parallel()
	code, out := runFloor(t, floortest.Fixture(t, "crap-suppress"), ledger.Embedded(), floortest.Env(t), "check", "lint", "crap")
	at := "\n    " + filePos("s/s.go", 5, 17)
	if code != 1 || !strings.Contains(sectionOf(t, out, "lint"), at+noReason) ||
		!strings.Contains(sectionOf(t, out, "crap"), at+"  directive `//nolint:crap` is unused for linter \"crap\"\n") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestCrapExemptsANestedModulesOwnFolder is Review Focus 1: proofs is a nested module's own
// folder, as in rollproof (5.4).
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
		lineOf(blockOf(out, "proofs"), "crap") != "" || lastLine(out) != "Result: PASS" {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestCrapEntriesThatAreRefused: each floor.json, written into the copy in turn, stops check and
// fix with V15's message.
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

// TestCrapALineDirectiveToAHandWrittenFile: hand.go's function of 30 branches is only counted
// (4.6, the ways past the rule; trial 32).
func TestCrapALineDirectiveToAHandWrittenFile(t *testing.T) {
	t.Parallel()
	crapPasses(t, floortest.Fixture(t, "crap-line-hand"), "0 functions judged, 1 in generated files, 1 in files a line directive touches")
}

// TestCrapMeasuresEachModuleAlone: the root's test runs sub's Five, which sub's own run does not
// (trial 16; 0.1 design, 5, rule 7).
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
