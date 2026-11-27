package ledger

import (
	"slices"
	"strconv"
	"strings"
)

// documentIntro is the document's sentences on what it is, the command that
// writes it again, and what a repository's time covers (9.2).
const documentIntro = "This file is generated from the ledger that gofloor ships with; the command that writes it again is\n" +
	"go test ./internal/ledger -run TestTheDocumentMatchesTheLedger -update. A repository's time is the\n" +
	"sum of the medians of its modules, because gofloor checks a repository's modules one after another."

// Document returns the readable ledger document: a title, sentences that say what
// it is, the command that writes it again and what a repository's time covers,
// the supported Go releases, the tools, and one section for each check in the
// order of section 5, with a table of its rows. Every text is written as it is,
// with each character Markdown reads escaped by a backslash before it, and a cell
// that does not apply is "-". It changes only when the ledger does (9.2; G87).
func (l *Ledger) Document() []byte {
	parts := []string{"# The ledger", documentIntro}
	releases := []string{"## Supported Go releases", ""}
	for _, release := range l.SupportedGoReleases {
		releases = append(releases, "- "+escape(release))
	}
	parts = append(parts, strings.Join(releases, "\n"))
	tools := []string{"## Tools", ""}
	for _, tool := range l.Tools {
		tools = append(tools, "- "+escape(tool.Name)+" "+escape(tool.Version)+", built from "+
			escape(tool.Package)+" with "+escape(tool.Toolchain))
	}
	parts = append(parts, strings.Join(tools, "\n"))
	for _, check := range l.checks() {
		lines := []string{"## " + escape(check), ""}
		lines = append(lines, table(check, l.rows(check))...)
		parts = append(parts, strings.Join(lines, "\n"))
	}
	return []byte(strings.Join(parts, "\n\n") + "\n")
}

// checks returns the checks the ledger holds rows for, in the order of section 5,
// which is the order of the embedded ledger's rows.
func (l *Ledger) checks() []string {
	var checks []string
	for _, r := range l.Rows {
		if !slices.Contains(checks, r.Check) {
			checks = append(checks, r.Check)
		}
	}
	return checks
}

// rows returns the rows of the check named check, in the ledger's order.
func (l *Ledger) rows(check string) []Row {
	var rows []Row
	for _, r := range l.Rows {
		if r.Check == check {
			rows = append(rows, r)
		}
	}
	return rows
}

// table returns a check's table: the header row, its separator, and one line for
// each of the check's rows.
func table(check string, rows []Row) []string {
	head := columns(check)
	sep := make([]string, len(head))
	for i := range sep {
		sep[i] = "---"
	}
	lines := []string{
		"| " + strings.Join(head, " | ") + " |",
		"| " + strings.Join(sep, " | ") + " |",
	}
	for _, r := range rows {
		lines = append(lines, "| "+strings.Join(rowCells(r), " | ")+" |")
	}
	return lines
}

// columns returns a table's column names: the ten of a lint row, with the two
// repositories of 9.1 point 4, or the eight of another check (9.2).
func columns(check string) []string {
	if check == "lint" {
		return []string{
			"Rule", "Tool", "Defect class", "Why", "Fix",
			"Findings on rollproof", "Findings on github/gh-actions-lock",
			"Read sample on rollproof", "Read sample on github/gh-actions-lock", "Date",
		}
	}
	return []string{
		"Rule", "Tool", "Defect class", "Why", "Fix",
		"Time on rollproof (ms)", "Time on github/gh-actions-lock (ms)", "Date",
	}
}

// rowCells returns one row's cells in the order of its table's columns.
func rowCells(r Row) []string {
	cells := []string{cell(r.Rule), cell(r.Tool), cell(r.DefectClass), cell(r.Reason), cell(r.Fix)}
	if r.Check == "lint" {
		cells = append(cells,
			measurementCell(at(r.Evidence, 0).Findings),
			measurementCell(at(r.Evidence, 1).Findings),
			readCell(at(r.Evidence, 0).Read),
			readCell(at(r.Evidence, 1).Read))
	} else {
		cells = append(cells,
			measurementCell(at(r.Evidence, 0).Time),
			measurementCell(at(r.Evidence, 1).Time))
	}
	date := ""
	if r.Evidence != nil {
		date = r.Evidence.Date
	}
	return append(cells, cell(date))
}

// at returns the evidence of the repository at index i, or the zero value when
// the row holds none for it, so that its cells are written "-".
func at(e *Evidence, i int) RepoEvidence {
	if e != nil && i < len(e.Repos) {
		return e.Repos[i]
	}
	return RepoEvidence{}
}

// cell writes one table cell: the text as it is, escaped, or "-" when the ledger
// holds no text for it.
func cell(text string) string {
	if text == "" {
		return "-"
	}
	return escape(text)
}

// measurementCell writes a measured number in decimal and without a unit, or the
// sentence that says why it was not measured, or "-" when the cell does not
// apply.
func measurementCell(m *Measurement) string {
	switch {
	case m == nil:
		return "-"
	case m.Number != nil:
		return strconv.Itoa(*m.Number)
	default:
		return cell(m.NotMeasured)
	}
}

// readCell writes a read sample as "<read>/<would fix>", or the sentence that
// says why it was not measured, or "-" when the cell does not apply.
func readCell(r *ReadSample) string {
	switch {
	case r == nil:
		return "-"
	case r.Read != nil && r.WouldFix != nil:
		return strconv.Itoa(*r.Read) + "/" + strconv.Itoa(*r.WouldFix)
	default:
		return cell(r.NotMeasured)
	}
}

// escape writes s with a backslash before each character Markdown reads: "|",
// "<", ">", "*", "_", a backtick, "[", "]" and "\". It is one pass, so a text is
// escaped once and Markdown reads no structure of it (9.2).
func escape(s string) string {
	const marks = "|<>*_`[]\\"
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if strings.ContainsRune(marks, r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}
