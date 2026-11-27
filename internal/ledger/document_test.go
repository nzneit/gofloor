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
