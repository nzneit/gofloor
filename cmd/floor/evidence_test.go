//go:build evidence

package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/programs"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/settings"
	"github.com/nzneit/gofloor/internal/tools"
)

// The folder of the copy to measure, `FLOOR_EVIDENCE_REPO`, and its name for
// the output, `FLOOR_EVIDENCE_NAME`; each skips tb, saying so, when its
// variable is empty.
func evidenceRepo(tb testing.TB) string {
	tb.Helper()
	dir := os.Getenv("FLOOR_EVIDENCE_REPO")
	if dir == "" {
		tb.Skip("FLOOR_EVIDENCE_REPO is not set: name the folder of the copy of the repository to measure")
	}
	return dir
}

// evidenceName gives the name for the output of the copy evidenceRepo names; it
// skips tb, saying so, when FLOOR_EVIDENCE_NAME is empty (9.6).
func evidenceName(tb testing.TB) string {
	tb.Helper()
	name := os.Getenv("FLOOR_EVIDENCE_NAME")
	if name == "" {
		tb.Skip("FLOOR_EVIDENCE_NAME is not set: name the copy for the output")
	}
	return name
}

// One Markdown table on standard output: the title as a line, then the header
// row's cells joined by ` | ` between pipes, the delimiter row under it, then
// one line for each row; a pipe inside a cell is written with a backslash
// before it, so that the cell stays one cell. It writes no file (Z17).
func printTable(tb testing.TB, title string, rows [][]string) {
	tb.Helper()
	var b strings.Builder
	b.WriteString(title)
	b.WriteByte('\n')
	var delimiter string
	for _, row := range rows {
		cells := make([]string, len(row))
		for i, cell := range row {
			cells[i] = strings.ReplaceAll(cell, "|", `\|`)
		}
		b.WriteString("| " + strings.Join(cells, " | ") + " |\n")
		if delimiter == "" {
			delimiter = "|" + strings.Repeat(" --- |", len(row)) + "\n"
			b.WriteString(delimiter)
		}
	}
	if _, err := os.Stdout.WriteString(b.String()); err != nil {
		tb.Fatalf("the table %q could not be printed: %v", title, err)
	}
}

// checkSummaryLine matches one check's summary line: its name, one of the eight with
// deadexport after lint, its outcome, its printed duration and its note when it has one.
var checkSummaryLine = regexp.MustCompile(`^(tidy|compromised|build|lint|deadexport|vulnerabilities|test|crap) +(ok|FAIL|gap|not run|error|unverified) +([0-9]+\.[0-9]) s(?:   (.*))?$`)

// summaryLineStart matches the start of a summary line: a check's name and a space. A line
// that begins so, is no heading and does not match checkSummaryLine has a shape the reader
// does not know.
var summaryLineStart = regexp.MustCompile(`^(tidy|compromised|build|lint|deadexport|vulnerabilities|test|crap) `)

// headingLine matches the report's headings: a check alone, or a check and the module of its
// section.
var headingLine = regexp.MustCompile(`^(?:tidy|compromised|build|lint|deadexport|vulnerabilities|test|crap)(?: · \S.*)?$`)

// moduleHeading returns the module of the report's heading line for a module block: the
// module's path alone, or its path, " · " and a toolchain when the module's differs from the
// run's. False for every other line.
func moduleHeading(line string, known map[string]bool) (string, bool) {
	if known[line] {
		return line, true
	}
	if path, _, ok := strings.Cut(line, " · "); ok && known[path] {
		return path, true
	}
	return "", false
}

// lintSectionEnder matches the lines that may end a lint section beside a check's heading: the
// title of a part; the one untitled line the report prints after its sections, which says that a
// floor.json setting was not needed; the pointer line of a check held up by the archive; the
// suppressions line, the Result line and the rerun line.
var lintSectionEnder = regexp.MustCompile(`^(?:Skipped folders|Not verified.*|compromised\.allow_unverified in floor\.json was not needed on this run\.|(?:tidy|compromised|build|lint|deadexport|vulnerabilities|test|crap): held up by |Suppressions in this repo:|Result:|Rerun one check: )`)

// endsLintSection reports whether line may end a lint section: a check's heading, a line
// lintSectionEnder matches, a module's heading, or a summary line.
func endsLintSection(line string, known map[string]bool) bool {
	if _, ok := moduleHeading(line, known); ok {
		return true
	}
	return headingLine.MatchString(line) || lintSectionEnder.MatchString(line) || checkSummaryLine.MatchString(line)
}

// summaryCheck is one check's line of the summary: the line as printed, its outcome and the
// duration printed for it.
type summaryCheck struct {
	line    string
	outcome string
	seconds float64
}

// parseSummary reads the summary of one report: for each module of mods, the outcome and the
// printed duration of each check line. The report heads one module block with the module's path
// when it has several modules; a line of another part is ignored. It fails the test for a check
// named twice and for a line it reads as a check line but cannot parse.
func parseSummary(t *testing.T, out string, mods []*repo.Module) map[string]map[string]summaryCheck {
	t.Helper()
	known := map[string]bool{}
	for _, m := range mods {
		known[m.Path] = true
	}
	got := map[string]map[string]summaryCheck{}
	module := "."
	for line := range strings.SplitSeq(out, "\n") {
		if path, ok := moduleHeading(line, known); ok {
			module = path
			continue
		}
		m := checkSummaryLine.FindStringSubmatch(line)
		if m == nil {
			if summaryLineStart.MatchString(line) && !headingLine.MatchString(line) {
				t.Fatalf("the summary has a line of an unknown shape: %q", line)
			}
			continue
		}
		if !known[module] {
			t.Fatalf("the summary names a check under module %q, which the repository does not hold", module)
		}
		if got[module] == nil {
			got[module] = map[string]summaryCheck{}
		}
		if _, ok := got[module][m[1]]; ok {
			t.Fatalf("the summary names the %s check twice for module %s", m[1], module)
		}
		seconds, err := strconv.ParseFloat(m[3], 64)
		if err != nil {
			t.Fatalf("the duration %q of the %s check for module %s cannot be read: %v", m[3], m[1], module, err)
		}
		got[module][m[1]] = summaryCheck{line: line, outcome: m[2], seconds: seconds}
	}
	return got
}

// lintFinding is one finding of a lint section, as its first line prints it: the file's path from
// the repository's root, the line, and the message's first line.
type lintFinding struct {
	file    string
	line    int
	message string
}

// lintOutput is what one report's lint sections and suppressions give: each module's count per
// rule and the findings in the order printed, the total and the fixable count of each module's
// lint line, and the suppressions part.
type lintOutput struct {
	modules         []string
	counts          map[string]map[string]int
	findings        map[string]map[string][]lintFinding
	totals          map[string]int
	fixable         map[string]int
	suppressionLine string
	suppressed      map[string]int
}

// The shapes of the lines of a lint section and of the suppressions part.
var (
	lintRuleLine = regexp.MustCompile(`^  (\S+) \(([0-9]+)\): `)
	lintFindLine = regexp.MustCompile(`^    (.+?):([0-9]+):([0-9]+)  (.*)$`)
	lintNote     = regexp.MustCompile(`^([0-9]+) findings?(?:, ([0-9]+) fixable)?`)
	suppressLine = regexp.MustCompile(`^Suppressions in this repo: ([0-9]+)$`)
	suppressName = regexp.MustCompile(`^  (.+) ([0-9]+)$`)
)

// parseLintOutput reads the lint sections of one report and its suppressions part, with the
// ledger's lint rows. It fails the test on a line of a shape it does not know, on a rule or a
// module the ledger and the repository do not hold, and on a count that the findings or the lint
// line do not bear out: a table cell is a number the test read, never a default.
func parseLintOutput(t *testing.T, out string, mods []*repo.Module, l *ledger.Ledger) *lintOutput {
	t.Helper()
	o := &lintOutput{
		counts:   map[string]map[string]int{},
		findings: map[string]map[string][]lintFinding{},
		totals:   map[string]int{},
		fixable:  map[string]int{},
	}
	known := map[string]bool{}
	for _, m := range mods {
		known[m.Path] = true
		o.modules = append(o.modules, m.Path)
		o.counts[m.Path] = map[string]int{}
		o.findings[m.Path] = map[string][]lintFinding{}
	}
	rules := map[string]bool{}
	for _, r := range lintRows(l) {
		rules[r.Rule] = true
	}
	module := "."
	section, rule := "", ""
	inSuppressions := false
	suppressedTotal := 0
	for line := range strings.SplitSeq(out, "\n") {
		if section != "" {
			if line == "" || strings.HasPrefix(line, " ") {
				switch {
				case line == "":
				case strings.HasPrefix(line, "      "):
					// A later line of a finding's message.
				case strings.HasPrefix(line, "    "):
					rest := line[4:]
					if strings.HasPrefix(rest, "Why: ") || strings.HasPrefix(rest, "Fix: ") {
						continue
					}
					m := lintFindLine.FindStringSubmatch(line)
					if m == nil {
						t.Fatalf("the lint section for module %s has a line of an unknown shape: %q", section, line)
					}
					lineNo, err := strconv.Atoi(m[2])
					if err != nil {
						t.Fatalf("the finding line %q has a line number that cannot be read: %v", line, err)
					}
					if _, err := strconv.Atoi(m[3]); err != nil {
						t.Fatalf("the finding line %q has a column that cannot be read: %v", line, err)
					}
					if rule == "" {
						t.Fatalf("a finding stands before any rule in the lint section for module %s: %q", section, line)
					}
					o.findings[section][rule] = append(o.findings[section][rule], lintFinding{file: m[1], line: lineNo, message: m[4]})
				default:
					m := lintRuleLine.FindStringSubmatch(line)
					if m == nil {
						t.Fatalf("the lint section for module %s has a line of an unknown shape: %q", section, line)
					}
					if !rules[m[1]] {
						t.Fatalf("the lint section for module %s names %q, which is not a lint rule of this ledger", section, m[1])
					}
					if _, ok := o.counts[section][m[1]]; ok {
						t.Fatalf("the lint section for module %s names rule %s twice", section, m[1])
					}
					n, err := strconv.Atoi(m[2])
					if err != nil {
						t.Fatalf("the count of rule %s cannot be read: %v", m[1], err)
					}
					o.counts[section][m[1]] = n
					rule = m[1]
				}
				continue
			}
			if !endsLintSection(line, known) {
				t.Fatalf("the lint section for module %s ends at a line of an unknown shape: %q", section, line)
			}
			section, rule = "", ""
		}
		switch {
		case line == "lint":
			if len(o.modules) != 1 {
				t.Fatalf("the report has a lint heading without a module in a repository of %d modules", len(o.modules))
			}
			section = "."
		case strings.HasPrefix(line, "lint · "):
			module = strings.TrimPrefix(line, "lint · ")
			if !known[module] {
				t.Fatalf("the report has a lint section for %q, which is not a module of the repository", module)
			}
			section = module
		case strings.HasPrefix(line, "Suppressions in this repo:"):
			m := suppressLine.FindStringSubmatch(line)
			if m == nil {
				t.Fatalf("the suppressions line has an unknown shape: %q", line)
			}
			var err error
			if suppressedTotal, err = strconv.Atoi(m[1]); err != nil {
				t.Fatalf("the suppressions count cannot be read: %v", err)
			}
			o.suppressionLine = line
			inSuppressions = true
		case inSuppressions && strings.HasPrefix(line, "  "):
			m := suppressName.FindStringSubmatch(line)
			if m == nil {
				t.Fatalf("a line under the suppressions count has an unknown shape: %q", line)
			}
			n, err := strconv.Atoi(m[2])
			if err != nil {
				t.Fatalf("a suppression's count cannot be read: %v", err)
			}
			if o.suppressed == nil {
				o.suppressed = map[string]int{}
			}
			o.suppressed[m[1]] = n
		default:
			inSuppressions = false
			m := checkSummaryLine.FindStringSubmatch(line)
			if m == nil {
				if path, ok := moduleHeading(line, known); ok {
					module = path
					continue
				}
				if summaryLineStart.MatchString(line) && !headingLine.MatchString(line) {
					t.Fatalf("the summary has a line of an unknown shape: %q", line)
				}
				continue
			}
			if m[1] != "lint" {
				continue
			}
			if !known[module] {
				t.Fatalf("the summary names the lint check under module %q, which the repository does not hold", module)
			}
			var total, fix int
			switch m[2] {
			case "FAIL":
				note := lintNote.FindStringSubmatch(m[4])
				if note == nil {
					t.Fatalf("the lint line of module %s has a note of an unknown shape: %q", module, line)
				}
				var err error
				if total, err = strconv.Atoi(note[1]); err != nil {
					t.Fatalf("the lint line's count cannot be read: %v", err)
				}
				if note[2] != "" {
					if fix, err = strconv.Atoi(note[2]); err != nil {
						t.Fatalf("the lint line's fixable count cannot be read: %v", err)
					}
				}
			case "ok":
			default:
				t.Fatalf("the lint check did not run on module %s: %q", module, line)
			}
			if _, ok := o.totals[module]; ok {
				t.Fatalf("the report has two lint lines for module %s", module)
			}
			o.totals[module] = total
			o.fixable[module] = fix
		}
	}
	if o.suppressionLine == "" {
		t.Fatalf("the report has no suppressions line")
	}
	sum := 0
	for _, n := range o.suppressed {
		sum += n
	}
	if sum != suppressedTotal {
		t.Fatalf("the suppressions count %d is not the sum %d of the names under it", suppressedTotal, sum)
	}
	for _, m := range o.modules {
		total, ok := o.totals[m]
		if !ok {
			t.Fatalf("the report has no lint line for module %s", m)
		}
		count := 0
		for r, n := range o.counts[m] {
			if got := len(o.findings[m][r]); got != n {
				t.Fatalf("the lint section for module %s says %d findings of %s and prints %d", m, n, r, got)
			}
			count += n
		}
		if count != total {
			t.Fatalf("the rules of module %s sum to %d findings, and its lint line says %d", m, count, total)
		}
		fix := 0
		for _, r := range lintRows(l) {
			if r.Formatter {
				fix += o.counts[m][r.Rule]
			}
		}
		if fix != o.fixable[m] {
			t.Fatalf("the formatters of module %s account for %d fixable findings, and its lint line says %d", m, fix, o.fixable[m])
		}
	}
	return o
}

// lintRows returns l's lint rows, in the ledger's order.
func lintRows(l *ledger.Ledger) []ledger.Row {
	var rows []ledger.Row
	for _, r := range l.Rows {
		if r.Check == "lint" {
			rows = append(rows, r)
		}
	}
	return rows
}

// TestEvidenceFindings prints the findings of one lint run on the copy: per rule the findings of
// each module and their sum, the total and the fixable count, and then the first ten findings of
// each rule, for the read sample (9.6).
func TestEvidenceFindings(t *testing.T) {
	dir := evidenceRepo(t)
	name := evidenceName(t)
	l := ledger.Embedded()
	loaded, err := repo.Load(dir)
	if err != nil {
		t.Fatalf("the copy could not be read: %v", err)
	}
	_, out := runFloorIn(t, t.TempDir(), dir, l, floortest.Env(t), "check", "lint")
	o := parseLintOutput(t, out, loaded.Modules, l)

	rows := [][]string{append([]string{"Rule"}, append(o.modules, "Sum")...)}
	for _, r := range lintRows(l) {
		row := []string{r.Rule}
		sum := 0
		for _, m := range o.modules {
			n := o.counts[m][r.Rule]
			row = append(row, strconv.Itoa(n))
			sum += n
		}
		rows = append(rows, append(row, strconv.Itoa(sum)))
	}
	for _, label := range []string{"Total", "Fixable"} {
		row := []string{label}
		sum := 0
		for _, m := range o.modules {
			n := o.totals[m]
			if label == "Fixable" {
				n = o.fixable[m]
			}
			row = append(row, strconv.Itoa(n))
			sum += n
		}
		rows = append(rows, append(row, strconv.Itoa(sum)))
	}
	printTable(t, "### "+name+": findings by rule", rows)

	var b strings.Builder
	b.WriteString("### " + name + ": suppressions\n")
	b.WriteString(o.suppressionLine + "\n")
	names := make([]string, 0, len(o.suppressed))
	for rule := range o.suppressed {
		names = append(names, rule)
	}
	slices.Sort(names)
	for _, rule := range names {
		b.WriteString("  " + rule + " " + strconv.Itoa(o.suppressed[rule]) + "\n")
	}
	if _, err := os.Stdout.WriteString(b.String()); err != nil {
		t.Fatalf("the suppressions could not be printed: %v", err)
	}

	for _, r := range lintRows(l) {
		table := [][]string{{"Module", "File:line", "Message"}}
		for _, m := range o.modules {
			found := o.findings[m][r.Rule]
			if len(found) > 10 {
				found = found[:10]
			}
			for _, f := range found {
				table = append(table, []string{m, fmt.Sprintf("%s:%d", f.file, f.line), f.message})
			}
		}
		printTable(t, "### "+name+": first ten findings of "+r.Rule, table)
	}
}

// findingsNote matches the count of findings at the start of a crap or deadexport line's note:
// `<n> findings` or `1 finding`.
var findingsNote = regexp.MustCompile(`^([0-9]+) findings?(?:;|$)`)

// TestEvidenceCrap, behind the tag evidence: one run of check crap on the copy
// FLOOR_EVIDENCE_REPO names; per module the crap line's note, the findings of the rows crap and
// nolintlint under the check and their sum; then each module's first ten findings as file:line
// and message, for the read sample (the crap design's 7.1; V24).
func TestEvidenceCrap(t *testing.T) {
	evidenceOfCheck(t, "crap")
}

// TestEvidenceDeadExport, behind the tag evidence: one run of check deadexport on the copy that
// FLOOR_EVIDENCE_REPO names; per module the deadexport line's note, the findings of the rows
// deadexport and nolintlint under the check and their sum; then each module's first ten findings
// as file:line and message, for the read sample (the deadexport design's 7.1; V24).
func TestEvidenceDeadExport(t *testing.T) {
	evidenceOfCheck(t, "deadexport")
}

// evidenceOfCheck runs check once on the copy that FLOOR_EVIDENCE_REPO names, fails t unless
// each module's groups of the rows check and nolintlint sum to the count its line of check
// gives, and prints three tables: per module the findings of those two rows and their sum;
// each module's line of check; each module's first ten findings as file:line and message.
func evidenceOfCheck(t *testing.T, check string) {
	t.Helper()
	dir := evidenceRepo(t)
	name := evidenceName(t)
	loaded, err := repo.Load(dir)
	if err != nil {
		t.Fatalf("the copy could not be read: %v", err)
	}
	_, out := runFloorIn(t, t.TempDir(), dir, ledger.Embedded(), floortest.Env(t), "check", check)
	summary := parseSummary(t, out, loaded.Modules)
	rules := []string{check, "nolintlint"}
	known := map[string]bool{}
	counts := map[string]map[string]int{}
	findings := map[string]map[string][]lintFinding{}
	for _, m := range loaded.Modules {
		known[m.Path] = true
		counts[m.Path] = map[string]int{}
		findings[m.Path] = map[string][]lintFinding{}
	}

	// The sections of the check: each group of a rule, from its line with the count to the next,
	// and its findings; the check's Text, from its first line on, is not read.
	section, rule := "", ""
	inText := false
	for line := range strings.SplitSeq(out, "\n") {
		if section != "" {
			if line == "" || strings.HasPrefix(line, " ") {
				switch {
				case line == "" || inText:
				case strings.HasPrefix(line, "      "):
					// A later line of a finding's message.
				case strings.HasPrefix(line, "    "):
					rest := line[4:]
					if strings.HasPrefix(rest, "Why: ") || strings.HasPrefix(rest, "Fix: ") {
						continue
					}
					m := lintFindLine.FindStringSubmatch(line)
					if m == nil {
						t.Fatalf("the %s section for module %s has a line of an unknown shape: %q", check, section, line)
					}
					if rule == "" {
						t.Fatalf("a finding stands before any rule in the %s section for module %s: %q", check, section, line)
					}
					lineNo, err := strconv.Atoi(m[2])
					if err != nil {
						t.Fatalf("the finding line %q has a line number that cannot be read: %v", line, err)
					}
					findings[section][rule] = append(findings[section][rule], lintFinding{file: m[1], line: lineNo, message: m[4]})
				case strings.HasPrefix(line, "  ") && len(line) > 2 && line[2] != ' ':
					m := lintRuleLine.FindStringSubmatch(line)
					if m == nil {
						inText = true
						continue
					}
					if !slices.Contains(rules, m[1]) {
						t.Fatalf("the %s section for module %s names %q, a rule but %s and nolintlint: %q", check, section, m[1], check, line)
					}
					if _, ok := counts[section][m[1]]; ok {
						t.Fatalf("the %s section for module %s names rule %s twice: %q", check, section, m[1], line)
					}
					n, err := strconv.Atoi(m[2])
					if err != nil {
						t.Fatalf("the count of rule %s cannot be read: %v", m[1], err)
					}
					counts[section][m[1]] = n
					rule = m[1]
				default:
					t.Fatalf("the %s section for module %s has a line of an unknown shape: %q", check, section, line)
				}
				continue
			}
			section, rule, inText = "", "", false
		}
		switch {
		case line == check:
			if len(loaded.Modules) != 1 {
				t.Fatalf("the report has a %s heading without a module in a repository of %d modules", check, len(loaded.Modules))
			}
			section = "."
		case strings.HasPrefix(line, check+" · "):
			section = strings.TrimPrefix(line, check+" · ")
			if !known[section] {
				t.Fatalf("the report has a %s section for %q, which is not a module of the repository", check, section)
			}
		}
	}

	byRule := [][]string{{"Rule"}}
	lines := [][]string{{"Module", "Outcome", "Note"}}
	first := [][]string{{"Module", "File:line", "Message"}}
	totals := map[string]int{}
	for _, m := range loaded.Modules {
		byRule[0] = append(byRule[0], m.Path)
		c, ok := summary[m.Path][check]
		if !ok {
			t.Fatalf("the run's summary has no %s line for module %s", check, m.Path)
		}
		switch c.outcome {
		case "ok", "FAIL", "gap":
		default:
			t.Fatalf("the %s check of module %s gave %q, so it has no findings to report: %q", check, m.Path, c.outcome, c.line)
		}
		note := checkSummaryLine.FindStringSubmatch(c.line)[4]
		if n := findingsNote.FindStringSubmatch(note); n != nil {
			if totals[m.Path], err = strconv.Atoi(n[1]); err != nil {
				t.Fatalf("the count of findings of the %s line of module %s cannot be read: %v", check, m.Path, err)
			}
		}
		sum := 0
		for _, r := range rules {
			if got := len(findings[m.Path][r]); got != counts[m.Path][r] {
				t.Fatalf("the %s section for module %s says %d findings of %s and prints %d", check, m.Path, counts[m.Path][r], r, got)
			}
			sum += counts[m.Path][r]
		}
		if sum != totals[m.Path] {
			t.Fatalf("the groups of module %s sum to %d findings, and its %s line says %d: %q", m.Path, sum, check, totals[m.Path], c.line)
		}
		lines = append(lines, []string{m.Path, c.outcome, note})
		found := findings[m.Path][check]
		if len(found) > 10 {
			found = found[:10]
		}
		for _, f := range found {
			first = append(first, []string{m.Path, fmt.Sprintf("%s:%d", f.file, f.line), f.message})
		}
	}
	byRule[0] = append(byRule[0], "Sum")
	for _, label := range append(slices.Clone(rules), "Total") {
		row := []string{label}
		sum := 0
		for _, m := range loaded.Modules {
			n := totals[m.Path]
			if label != "Total" {
				n = counts[m.Path][label]
			}
			row = append(row, strconv.Itoa(n))
			sum += n
		}
		byRule = append(byRule, append(row, strconv.Itoa(sum)))
	}
	printTable(t, "### "+name+": findings of "+check+" by module", byRule)
	printTable(t, "### "+name+": the "+check+" line of each module", lines)
	printTable(t, "### "+name+": first ten findings of "+check, first)
}

// TestEvidenceTimes prints the median printed duration of each check on the copy: one warming run,
// then five runs with one cache folder (9.6).
func TestEvidenceTimes(t *testing.T) {
	dir := evidenceRepo(t)
	name := evidenceName(t)
	loaded, err := repo.Load(dir)
	if err != nil {
		t.Fatalf("the copy could not be read: %v", err)
	}
	var out strings.Builder
	inv := testInvocation(t, t.TempDir(), dir, ledger.Embedded(), floortest.Env(t), &out, "check")
	if os.Getenv("FLOOR_EVIDENCE_LIVE") != "" {
		inv.archive = osvAddress
		inv.vulnDB = checks.GoVulnDB
		inv.dates = checks.GoListDate
	}
	out.Reset()
	_ = run(t.Context(), inv)
	samples := map[string]map[string][]summaryCheck{}
	for range 5 {
		out.Reset()
		_ = run(t.Context(), inv)
		summary := parseSummary(t, out.String(), loaded.Modules)
		for _, m := range loaded.Modules {
			for _, c := range checks.All() {
				got, ok := summary[m.Path][c.Name]
				if !ok {
					t.Fatalf("a run's summary has no %s line for module %s", c.Name, m.Path)
				}
				if samples[m.Path] == nil {
					samples[m.Path] = map[string][]summaryCheck{}
				}
				samples[m.Path][c.Name] = append(samples[m.Path][c.Name], got)
			}
		}
	}
	rows := [][]string{{"Module", "Check", "Median", "Milliseconds"}}
	for _, m := range loaded.Modules {
		for _, c := range checks.All() {
			runs := samples[m.Path][c.Name]
			if len(runs) != 5 {
				t.Fatalf("the test has %d runs of %s for module %s, not five", len(runs), c.Name, m.Path)
			}
			outcome := runs[0].outcome
			for _, sample := range runs[1:] {
				if sample.outcome != outcome {
					t.Fatalf("the %s check of module %s gave %q and %q in two runs:\n  %s\n  %s", c.Name, m.Path, outcome, sample.outcome, runs[0].line, sample.line)
				}
			}
			switch outcome {
			case "gap":
				rows = append(rows, []string{m.Path, c.Name, "gap", "gap"})
			case "ok", "FAIL":
				median := medianSeconds(runs)
				rows = append(rows, []string{
					m.Path, c.Name,
					fmt.Sprintf("%.1f s", median),
					strconv.FormatInt(int64(math.Round(median*1000)), 10),
				})
			default:
				t.Fatalf("the %s check of module %s gave %q in every run, so it has no time to report", c.Name, m.Path, outcome)
			}
		}
	}
	printTable(t, "### "+name+": time of each check, the median of five runs after one warming run", rows)
}

// medianSeconds returns the median of runs' printed durations.
func medianSeconds(runs []summaryCheck) float64 {
	values := make([]float64, len(runs))
	for i, run := range runs {
		values[i] = run.seconds
	}
	slices.Sort(values)
	return values[len(values)/2]
}

// TestEvidenceFirstBuild prints a table that holds each pinned tool's first build on a clean
// build cache and the analysis program's first build on an empty build cache: the wall time, the
// download size, the bytes of its folder and, for golangci-lint, the bytes of the cache its one
// lint run makes (9.6). Its last row is this tree's floor, built on an empty build cache as a run
// builds it again under a newer Go: the bytes of its file, and those of the build cache that the
// build leaves, which holds that file, so its disk use is the cache's alone. Its download is that of
// the modules it is built from, but for gofloor itself, which the row takes from this tree.
func TestEvidenceFirstBuild(t *testing.T) {
	dir := evidenceRepo(t)
	name := evidenceName(t)
	l := ledger.Embedded()
	loaded, err := repo.Load(dir)
	if err != nil {
		t.Fatalf("the copy could not be read: %v", err)
	}
	root := loaded.Modules[0]
	toolchain := floortest.Toolchain(t)
	var sink strings.Builder
	inv := testInvocation(t, t.TempDir(), dir, l, floortest.Env(t), &sink, "check")
	sh := shared(inv, policyOf(t, root), root)
	g := tools.Go{Dir: root.Dir, Toolchain: toolchain, Env: floortest.Env(t)}
	lintTool, ok := l.Tool("golangci-lint")
	if !ok {
		t.Fatal("the ledger pins no golangci-lint")
	}
	rows := [][]string{{"Tool", "Wall (s)", "Download (bytes)", "File or folder (bytes)", "Cache (bytes)", "Disk use (bytes)"}}
	for _, tool := range l.Tools {
		buildEnv := floortest.Env(t, append([]string{"GOCACHE=" + t.TempDir()}, floortest.ToolProxy(t)...)...)
		bg := tools.Go{Dir: t.TempDir(), Toolchain: toolchain, Env: buildEnv}
		folder := t.TempDir()
		start := time.Now()
		file, err := tools.Build(t.Context(), bg, folder, tool)
		took := time.Since(start)
		if err != nil {
			t.Fatalf("the first build of %s: %v\n%s", tool.Name, err, floortest.FetchHint)
		}
		download := downloadBytes(t, bg, file)
		files := folderBytes(t, folder)
		cache := "none"
		disk := files
		if tool.Name == "golangci-lint" {
			tags, err := repo.DiscoverTags(root, toolchain)
			if err != nil {
				t.Fatalf("the build tags of module %s: %v", root.Path, err)
			}
			// The tool built above runs the lint from its own folder, so that its cache is empty
			// whatever ran before in this process: the bytes are the one run's.
			sh.Tools = tools.Pinned{Dir: folder}
			res := checks.Lint.Run(t.Context(), checks.Input{Shared: sh, Module: root, Go: g, Tags: tags})
			if res.Outcome != checks.Fail && res.Outcome != checks.OK {
				t.Fatalf("the lint run that fills the tool's cache did not run: %s %s", res.Note, strings.Join(res.Text, "\n"))
			}
			if len(res.Text) != 0 {
				t.Fatalf("the lint run that fills the tool's cache did not run whole, since a tag set or the suppression scan could not run:\n%s", strings.Join(res.Text, "\n"))
			}
			cacheDir := filepath.Join(tools.Pinned{Dir: folder}.Folder(g, lintTool), "cache")
			bytes := folderBytes(t, cacheDir)
			cache = strconv.FormatInt(bytes, 10)
			disk += bytes
		}
		rows = append(rows, []string{
			tool.Name,
			fmt.Sprintf("%.1f", took.Seconds()),
			strconv.FormatInt(download, 10),
			strconv.FormatInt(files, 10),
			cache,
			strconv.FormatInt(disk, 10),
		})
	}
	buildEnv := floortest.Env(t, append([]string{"GOCACHE=" + t.TempDir()}, floortest.ToolProxy(t)...)...)
	bg := tools.Go{Dir: t.TempDir(), Toolchain: toolchain, Env: buildEnv}
	folder := t.TempDir()
	start := time.Now()
	file, err := tools.Pinned{Dir: folder}.BuildEmbedded(t.Context(), bg, programs.DeadExport())
	took := time.Since(start)
	if err != nil {
		t.Fatalf("the first build of deadexport: %v\n%s", err, floortest.FetchHint)
	}
	files := folderBytes(t, folder)
	rows = append(rows, []string{
		"deadexport",
		fmt.Sprintf("%.1f", took.Seconds()),
		strconv.FormatInt(downloadBytes(t, bg, file), 10),
		strconv.FormatInt(files, 10),
		"none",
		strconv.FormatInt(files, 10),
	})
	rows = append(rows, secondFloorRow(t, toolchain))
	printTable(t, "### "+name+": first build of each tool and of floor with an empty build cache", rows)
}

// secondFloorRow measures the row of TestEvidenceFirstBuild for this tree's floor, built under
// toolchain.
func secondFloorRow(t *testing.T, toolchain string) []string {
	t.Helper()
	cache := t.TempDir()
	g := tools.Go{
		Dir:       floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/pin\n\n" + floortest.GoLines(t, "1.26.0") + treePin(t)}),
		Toolchain: toolchain,
		Env:       floortest.Env(t, append([]string{"GOCACHE=" + cache}, floortest.ToolProxy(t)...)...),
	}
	start := time.Now()
	file, err := g.ToolFile(t.Context(), "github.com/nzneit/gofloor/cmd/floor")
	took := time.Since(start)
	if err != nil {
		t.Fatalf("the build of floor: %v", err)
	}
	info, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	if rel, err := filepath.Rel(cache, file); err != nil || !filepath.IsLocal(rel) {
		t.Fatalf("floor's file %s is not in the build cache %s, so the row's disk use would be wrong", file, cache)
	}
	left := strconv.FormatInt(folderBytes(t, cache), 10)
	return []string{
		"floor",
		fmt.Sprintf("%.1f", took.Seconds()),
		strconv.FormatInt(downloadBytes(t, g, file), 10),
		strconv.FormatInt(info.Size(), 10),
		left,
		left,
	}
}

// policyOf returns the policy of the module m, whose floor.json gofloor reads.
func policyOf(tb testing.TB, m *repo.Module) settings.Policy {
	tb.Helper()
	policy, err := settings.Load(m.Dir)
	if err != nil {
		tb.Fatalf("the policy of module %s: %v", m.Path, err)
	}
	return policy
}

// downloadBytes returns the summed bytes of the module zips that `go version -m file` names, from
// the machine's module cache; it passes over a mod line of version (devel), the main module of a
// program built from its own source, and counts nothing for a module that a folder replaces: no
// cache holds either as a zip.
func downloadBytes(tb testing.TB, g tools.Go, file string) int64 {
	tb.Helper()
	out := g.Plain(tb.Context(), "env", "GOMODCACHE")
	if out.Code != 0 || out.Stderr != "" {
		tb.Fatalf("go env GOMODCACHE gave exit %d and %q", out.Code, out.Stderr)
	}
	cache := strings.TrimSpace(out.Stdout)
	version := g.Plain(tb.Context(), "version", "-m", file)
	if version.Code != 0 {
		tb.Fatalf("go version -m of %s gave exit %d:\n%s", file, version.Code, strings.Join(version.Printed(), "\n"))
	}
	var total int64
	named := 0
	lines := strings.Split(version.Stdout, "\n")
	for i, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 3 || fields[0] != "mod" && fields[0] != "dep" {
			continue
		}
		if fields[0] == "mod" && fields[2] == "(devel)" {
			continue
		}
		named++
		// A replace is on the next line; a folder has the version (devel).
		if next := strings.TrimSpace(lines[i+1]); strings.HasPrefix(next, "=>") && strings.HasSuffix(next, "(devel)") {
			continue
		}
		zip := filepath.Join(cache, "cache", "download", filepath.FromSlash(escapeModule(fields[1])), "@v", fields[2]+".zip")
		info, err := os.Stat(zip)
		if err != nil {
			tb.Fatalf("the zip of %s@%s is not in the module cache: %v", fields[1], fields[2], err)
		}
		total += info.Size()
	}
	if named == 0 {
		tb.Fatalf("go version -m of %s names no module, so its download size is not measured", file)
	}
	return total
}

// escapeModule returns the module path as the Go command's module cache names it: an upper-case
// letter is written as an exclamation mark and its lower-case form.
func escapeModule(path string) string {
	var b strings.Builder
	for _, r := range path {
		if r >= 'A' && r <= 'Z' {
			b.WriteByte('!')
			b.WriteRune(r + ('a' - 'A'))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// folderBytes returns the summed bytes of the files under dir.
func folderBytes(tb testing.TB, dir string) int64 {
	tb.Helper()
	var total int64
	err := filepath.WalkDir(dir, func(_ string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		total += info.Size()
		return nil
	})
	if err != nil {
		tb.Fatalf("the bytes of %s could not be summed: %v", dir, err)
	}
	return total
}
