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
// the supported Go releases, the tools, the programs gofloor builds from its own
// source (V19), and one section for each check in the order of section 5, with a
// table of its rows. A check's table has the findings columns when one of its
// rows holds findings, the read-sample columns when one holds a read sample, and
// the time columns when one holds a time, in that order (V16). Every text is
// written as it is, with each character Markdown reads escaped by a backslash
// before it, and a cell that does not apply is "-". It changes only when the
// ledger does (9.2).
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
	programs := []string{"## Programs", ""}
	for _, p := range l.Programs {
		programs = append(programs, "- "+escape(p.Name)+", gofloor's own program, built from its embedded source on "+
			escape(p.Module)+" "+escape(p.Version)+" with "+escape(p.Toolchain))
	}
	parts = append(parts, strings.Join(programs, "\n"))
	for _, check := range l.checkNames() {
		lines := []string{"## " + escape(check), ""}
		lines = append(lines, table(l.rows(check))...)
		parts = append(parts, strings.Join(lines, "\n"))
	}
	return []byte(strings.Join(parts, "\n\n") + "\n")
}

// checkNames returns the names of the checks the ledger holds rows for, in the order of section 5,
// which is the order of the embedded ledger's rows.
func (l *Ledger) checkNames() []string {
	var checks []string
	for _, r := range l.Rows {
		if !slices.Contains(checks, r.Check) {
			checks = append(checks, r.Check)
		}
	}
	return checks
}

func (l *Ledger) rows(check string) []Row {
	var rows []Row
	for _, r := range l.Rows {
		if r.Check == check {
			rows = append(rows, r)
		}
	}
	return rows
}

// cells is the kinds of cell a check's rows hold: findings, a read sample, a time.
type cells struct{ findings, read, time bool }

// cellsOf gives the kinds of cell that at least one repository of one of rows holds.
func cellsOf(rows []Row) cells {
	var c cells
	for _, r := range rows {
		if r.Evidence == nil {
			continue
		}
		for _, re := range r.Evidence.Repos {
			c.findings = c.findings || re.Findings != nil
			c.read = c.read || re.Read != nil
			c.time = c.time || re.Time != nil
		}
	}
	return c
}

// table returns a check's table: the header row, its separator, and one line for
// each of the check's rows, with the columns of the cells its rows hold.
func table(rows []Row) []string {
	c := cellsOf(rows)
	head := columns(c)
	sep := make([]string, len(head))
	for i := range sep {
		sep[i] = "---"
	}
	lines := []string{
		"| " + strings.Join(head, " | ") + " |",
		"| " + strings.Join(sep, " | ") + " |",
	}
	for _, r := range rows {
		lines = append(lines, "| "+strings.Join(rowCells(r, c), " | ")+" |")
	}
	return lines
}

// columns returns a table's column names: the five texts, then two columns, one
// for each repository of 9.1 point 4, for each kind of cell c holds, findings,
// read sample and time in that order, then the date (9.2; V16).
func columns(c cells) []string {
	head := []string{"Rule", "Tool", "Defect class", "Why", "Fix"}
	if c.findings {
		head = append(head, "Findings on rollproof", "Findings on github/gh-actions-lock")
	}
	if c.read {
		head = append(head, "Read sample on rollproof", "Read sample on github/gh-actions-lock")
	}
	if c.time {
		head = append(head, "Time on rollproof (ms)", "Time on github/gh-actions-lock (ms)")
	}
	return append(head, "Date")
}

// rowCells returns r's cells under the columns of c, with "-" where r holds no
// cell of a column.
func rowCells(r Row, c cells) []string {
	out := []string{cell(r.Rule), cell(r.Tool), cell(r.DefectClass), cell(r.Reason), cell(r.Fix)}
	first, second := evidenceAt(r.Evidence, 0), evidenceAt(r.Evidence, 1)
	if c.findings {
		out = append(out, measurementCell(first.Findings), measurementCell(second.Findings))
	}
	if c.read {
		out = append(out, readCell(first.Read), readCell(second.Read))
	}
	if c.time {
		out = append(out, measurementCell(first.Time), measurementCell(second.Time))
	}
	date := ""
	if r.Evidence != nil {
		date = r.Evidence.Date
	}
	return append(out, cell(date))
}

// evidenceAt returns the evidence of the repository at index i, or the zero value when
// the row holds none for it, so that its cells are written "-".
func evidenceAt(e *Evidence, i int) RepoEvidence {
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
