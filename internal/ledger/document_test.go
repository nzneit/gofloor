package ledger

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
)

// update rewrites docs/ledger.md from the ledger when the test runs with -update (9.2; Z11).
var update = flag.Bool("update", false, "write docs/ledger.md from the ledger")

// TestTheDocumentMatchesTheLedger: docs/ledger.md is what the embedded ledger generates, and the
// failure prints the command that writes it again (9.2).
func TestTheDocumentMatchesTheLedger(t *testing.T) {
	path := filepath.Join(floortest.ModuleRoot(t), "docs", "ledger.md")
	want := Embedded().Document()
	if *update {
		if err := os.WriteFile(path, want, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("docs/ledger.md differs from the ledger; write it with:\n  go test ./internal/ledger -run TestTheDocumentMatchesTheLedger -update")
	}
}

// TestTheDocumentEscapesWhatMarkdownReads: a row whose five texts hold every character Markdown
// reads is written with a backslash before each of them, once each; and a row whose evidence is
// absent, or holds one repository alone, is written with "-" in the cells that do not apply and
// does not panic (9.2).
func TestTheDocumentEscapesWhatMarkdownReads(t *testing.T) {
	text := "a|b<c>d*e_f`g[h]i\\j"
	escaped := "a\\|b\\<c\\>d\\*e\\_f\\" + "`" + "g\\[h\\]i\\\\j"
	zero := 0
	five, two, seven := 5, 2, 7
	own := &Ledger{
		SupportedGoReleases: []string{"1.26"},
		Rows: []Row{
			{
				Rule: text, Check: "tidy", Tool: text, DefectClass: text, Reason: text, Fix: text,
				Evidence: &Evidence{
					Date:  "2026-11-26",
					Repos: []RepoEvidence{{Name: "rollproof", Time: &Measurement{Number: &zero}}},
				},
			},
			{
				Rule: "bare", Check: "tidy", Tool: "go", DefectClass: "a defect", Reason: "a reason.",
			},
			{
				Rule: "orphan", Check: "lint", Tool: "golangci-lint", DefectClass: "a class",
				Reason: "a reason.", Fix: "a fix",
			},
			{
				Rule: "measured", Check: "lint", Tool: "golangci-lint", DefectClass: "a class",
				Reason: "a reason.", Fix: "a fix",
				Evidence: &Evidence{
					Date: "2026-11-25",
					Repos: []RepoEvidence{
						{Name: "rollproof", Findings: &Measurement{Number: &seven}, Read: &ReadSample{Read: &five, WouldFix: &two}},
						{Name: "github/gh-actions-lock", Findings: &Measurement{Number: &zero}, Read: &ReadSample{Read: &zero, WouldFix: &zero}},
					},
				},
			},
		},
	}
	doc := string(own.Document())
	want := "| " + strings.Join([]string{escaped, escaped, escaped, escaped, escaped, "0", "-", "2026-11-26"}, " | ") + " |"
	if !strings.Contains(doc, want) {
		t.Fatalf("the row's five texts are not written escaped once each: want a line of %q, got:\n%s", want, doc)
	}
	if got := strings.Count(doc, "\\"); got != 50 {
		t.Errorf("the document holds %d backslashes, want 50: each of the row's five texts holds nine "+
			"characters Markdown reads and a backslash of its own", got)
	}
	for _, line := range []string{
		"| bare | go | a defect | a reason. | - | - | - | - |",
		"| orphan | golangci-lint | a class | a reason. | a fix | - | - | - | - | - |",
	} {
		if !strings.Contains(doc, line) {
			t.Errorf("a row whose evidence does not apply is not written with \"-\" in every such cell: "+
				"want a line of %q, got:\n%s", line, doc)
		}
	}
	if !strings.Contains(doc, "| measured | golangci-lint | a class | a reason. | a fix | 7 | 0 | 5/2 | 0/0 | 2026-11-25 |") {
		t.Errorf("a measured row is not written with its numbers and its read samples as <read>/<would fix>:\n%s", doc)
	}
}

// TestTheDocumentColumnsFollowTheCells: a table has the findings, read-sample and time columns of
// the cells its rows hold, in that order; a row's cell of a column it lacks is "-" (V16).
func TestTheDocumentColumnsFollowTheCells(t *testing.T) {
	n := func(v int) *int { return &v }
	at := func(repos ...RepoEvidence) *Evidence { return &Evidence{Date: "2026-11-30", Repos: repos} }
	doc := string((&Ledger{Rows: []Row{
		{
			Rule: "l", Check: "lint", Tool: "golangci-lint", DefectClass: "c", Reason: "r.", Fix: "f",
			Evidence: at(RepoEvidence{Name: "rollproof", Findings: &Measurement{Number: n(1)}, Read: &ReadSample{Read: n(1), WouldFix: n(1)}}),
		},
		{Rule: "o", Check: "test", Tool: "go", DefectClass: "c", Reason: "r.", Evidence: at(RepoEvidence{Name: "rollproof", Time: &Measurement{Number: n(5)}})},
		{Rule: "c", Check: "crap", Tool: "gofloor", DefectClass: "c", Reason: "r.", Fix: "f", Evidence: at(
			RepoEvidence{Name: "rollproof", Findings: &Measurement{Number: n(3)}, Read: &ReadSample{Read: n(3), WouldFix: n(2)}, Time: &Measurement{Number: n(900)}},
			RepoEvidence{Name: "github/gh-actions-lock", Findings: &Measurement{NotMeasured: "not measured: x"}, Read: &ReadSample{NotMeasured: "not measured: x"}, Time: &Measurement{Number: n(80)}})},
	}}).Document())
	sep := func(cols int) string { return "|" + strings.Repeat(" --- |", cols) + "\n" }
	const head, findings, read, time = "| Rule | Tool | Defect class | Why | Fix | ", "Findings on rollproof | Findings on github/gh-actions-lock | ",
		"Read sample on rollproof | Read sample on github/gh-actions-lock | ", "Time on rollproof (ms) | Time on github/gh-actions-lock (ms) | "
	for _, want := range []string{
		"## lint\n\n" + head + findings + read + "Date |\n" + sep(10) + "| l | golangci-lint | c | r. | f | 1 | - | 1/1 | - | 2026-11-30 |\n",
		"## test\n\n" + head + time + "Date |\n" + sep(8) + "| o | go | c | r. | - | 5 | - | 2026-11-30 |\n",
		"## crap\n\n" + head + findings + read + time + "Date |\n" + sep(12) +
			"| c | gofloor | c | r. | f | 3 | not measured: x | 3/2 | not measured: x | 900 | 80 | 2026-11-30 |\n",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("the document lacks\n%s\nin:\n%s", want, doc)
		}
	}
}

// TestTheDocumentListsThePrograms: after the tools, a section "## Programs" holds one line for the
// program gofloor builds from its own source, and the checks' sections follow it (V19).
func TestTheDocumentListsThePrograms(t *testing.T) {
	const want = "with go1.26.0\n\n## Programs\n\n" +
		"- deadexport, gofloor's own program, built from its embedded source on golang.org/x/tools v0.53.0 with go1.26.0\n\n" +
		"## tidy\n"
	if doc := string(Embedded().Document()); !strings.Contains(doc, want) {
		t.Errorf("the document lacks\n%s\nin:\n%s", want, doc)
	}
}
