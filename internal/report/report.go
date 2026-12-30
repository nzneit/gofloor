// Package report gives the one plain-text output of section 7 and the exit
// code of 4.4, made from the results of a run, and the output of the commands
// fix (W25) and init. Knows each check only by its name and its result, and
// writes nothing until it has the whole run. Every line is escaped as it is
// written, a tab kept (7, rule 11). Every module path, skipped folder, skipped
// folder's reason, finding path, suppression name, exempt folder and its
// reason, and init path or cause it writes itself goes through checks.Printable
// first, which escapes a tab too, since a folder's name comes from the
// repository (P12).
package report

import (
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/runner"
	"github.com/nzneit/gofloor/internal/scaffold"
)

// Header is the first line's parts: gofloor's version, the profile, the root
// module's toolchain and ReadBy. An empty Profile or Toolchain is left out of
// the line.
type Header struct {
	Version, Profile, Toolchain string
	// ReadBy is the Go whose parser read the modules' files, the last part of
	// the first line. Empty: the part is left out.
	ReadBy string
}

// Input is one report: the results, the skipped folders, whether the run is in
// CI, the folder the command ran in (findings print relative to it), the
// ledger for each rule's text, and Suppressions, the count of suppressions for
// each name over the whole run (7, rule 7); nil is a count of none, and the
// line "Suppressions in this repo: 0" is printed for it too. Exempt: the
// entries to list under "Not verified, allowed by floor.json" in this order,
// whatever the results; nil lists none (the crap design's 5.4).
type Input struct {
	Header       Header
	Run          runner.Results
	Skipped      []repo.Skip
	CI           bool
	Dir          string
	Ledger       *ledger.Ledger
	Suppressions map[string]int
	Exempt       []Exemption
}

// Exemption is one entry of crap.exempt as the listing prints it: the folder as
// floor.json gives it, the units at or below it summed over every module, and
// the reason of the object crap (the crap design's 5.4).
type Exemption struct {
	Folder    string
	Functions int
	Reason    string
}

// Write writes the whole output of one run (section 7) and returns its exit
// code. It panics, before it writes anything, for a result whose outcome is
// gap with no Gap, unverified with no Allowed, or none of the known outcomes.
func Write(w io.Writer, in Input) int {
	// judge first, so that a result it refuses stops the run before a line is
	// written.
	v := judge(in.Run)
	several := len(in.Run.Modules) > 1
	parts := append([][]string{{headerLine(in.Header)}, summary(in, several)}, sections(in, several)...)
	parts = append(parts, skipped(in.Skipped), gaps(in.Run, several), allowed(in.Run, several, in.Exempt), unneeded(in.Run, v), end(in, v))
	writeParts(w, parts)
	return exitCode(v, in.CI)
}

// ExitCode returns 1 when a check failed; else 2 when a check is error or, in
// CI, has a Gap; else 0 (4.4). Not run and unverified never raise it.
func ExitCode(r runner.Results, ci bool) int {
	return exitCode(judge(r), ci)
}

// exitCode is ExitCode for a run already judged.
func exitCode(v verdict, ci bool) int {
	switch {
	case len(v.failed) > 0:
		return 1
	case len(v.errors) > 0 || ci && len(v.gaps) > 0:
		return 2
	}
	return 0
}

// WriteError is for a run that stops before its checks: it writes the header,
// a blank line and "Result: ERROR (<cause>)". Returns 2.
func WriteError(w io.Writer, h Header, cause string) int {
	writeParts(w, [][]string{{headerLine(h)}, {"Result: ERROR (" + cause + ")"}})
	return 2
}

// WriteFix writes the output of fix (W25): the header, a line for each check
// and module as the summary has them, each check's Text under its section, the
// skipped folders, and the Result line. Returns 0 when every fix ran, else 2.
// It panics, before it writes anything, for a fix result whose outcome is
// neither ok nor error, which only a mistake in gofloor makes: a check's Fix
// gives those two, and another would print "Result: DONE" for a fix that did
// not run.
func WriteFix(w io.Writer, in Input) int {
	refuseNotFixes(in.Run)
	several := len(in.Run.Modules) > 1
	parts := append([][]string{{headerLine(in.Header)}, summary(in, several)}, sections(in, several)...)
	// judge names each check with an error once, in check order.
	errored := judge(in.Run).errors
	result, code := "Result: DONE", 0
	if len(errored) > 0 {
		result, code = "Result: ERROR ("+strings.Join(errored, ", ")+")", 2
	}
	parts = append(parts, skipped(in.Skipped), []string{result})
	writeParts(w, parts)
	return code
}

// refuseNotFixes panics for a fix result whose outcome is neither ok nor error,
// which only a mistake in gofloor makes (W25): another outcome would let the
// run end "Result: DONE" though the fix did not run. The panic names the check
// and the outcome, as judge names them.
func refuseNotFixes(r runner.Results) {
	for _, mr := range r.Modules {
		for _, cr := range mr.Checks {
			if cr.Result.Outcome == checks.OK || cr.Result.Outcome == checks.Error {
				continue
			}
			panic("report: check " + cr.Name + moduleWhere(r, mr) + " has the outcome " + outcomeText(cr.Result.Outcome) + " in a fix")
		}
	}
}

// Usage is what WriteUsage writes above the valid checks: nothing; the three
// command lines of check, fix and init; or init's line alone, which the four
// command lines it does not accept print.
type Usage int

const (
	// NoUsage writes no usage line.
	NoUsage Usage = iota
	// UsageAll writes the command line of check, fix and init.
	UsageAll
	// UsageInit writes init's command line alone.
	UsageInit
)

// WriteUsage is for a command line gofloor does not accept: it writes the
// usage lines u names, the valid check names, and "Result: ERROR (<cause>)".
// Returns 2.
func WriteUsage(w io.Writer, u Usage, valid []string, cause string) int {
	var lines []string
	switch u {
	case UsageAll:
		lines = append(lines, "Usage: go tool floor check [check ...]", "       go tool floor fix", "       go tool floor init [--profile strict]")
	case UsageInit:
		lines = append(lines, "       go tool floor init [--profile strict]")
	case NoUsage:
	}
	lines = append(lines, "Valid checks: "+strings.Join(valid, ", "), "Result: ERROR ("+cause+")")
	writeParts(w, [][]string{lines})
	return 2
}

// WriteInit writes one line for each file written or skipped, one for each
// failure, the two files to add by hand when Result holds any, the setting
// line, and Result: DONE, or Result: ERROR (the paths) with 2.
// It writes no header.
func WriteInit(w io.Writer, res scaffold.Result) int {
	var lines []string
	for _, f := range res.Wrote {
		lines = append(lines, "wrote "+checks.Printable(f.Display))
	}
	for _, f := range res.Skipped {
		lines = append(lines, "skipped "+checks.Printable(f.Display)+": it is already there")
	}
	for _, f := range res.Failed {
		lines = append(lines, "could not write "+checks.Printable(f.Display)+": "+checks.Printable(f.Cause))
	}
	parts := [][]string{lines}
	if len(res.AddByHand) > 0 {
		parts = append(parts, []string{"The module is not at the root of the git repository. Add these files by hand, at the root:"})
		for _, f := range res.AddByHand {
			parts = append(parts, append([]string{"--- " + checks.Printable(f.Display) + " ---"}, textLines(f.Data)...))
		}
	}
	parts = append(parts, []string{"To make the job floor required before a merge is a setting of the repository, which gofloor cannot make."})
	result, code := "Result: DONE", 0
	var failed []string
	for _, f := range res.Failed {
		failed = append(failed, checks.Printable(f.Display))
	}
	if len(failed) > 0 {
		result, code = "Result: ERROR ("+strings.Join(failed, ", ")+")", 2
	}
	parts = append(parts, []string{result})
	writeParts(w, parts)
	return code
}

// textLines returns data's lines, without the newline that ends its last one.
func textLines(data []byte) []string {
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

// writeParts writes the parts that hold a line, one blank line between two,
// each line escaped by printableTabs and ended by a newline, to w in one write
// (C13). Every line of the output goes through it, so no text from outside
// gofloor reaches the output raw, whatever a check passed (7, rule 11). A
// failed write does not change the exit code, so its error is not returned.
func writeParts(w io.Writer, parts [][]string) {
	var b strings.Builder
	for _, p := range parts {
		if len(p) == 0 {
			continue
		}
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		for _, line := range p {
			b.WriteString(printableTabs(line) + "\n")
		}
	}
	_, _ = io.WriteString(w, b.String())
}

// printableTabs is line with each piece of it before, between and after its
// tabs passed through checks.Printable and every tab kept as it is, so that a
// line break inside it is written as backslash-n and it stays one line. A tab
// is kept because the Go command's own output uses it (a diff of go.mod, a
// stack trace, a table that a test prints), and those lines written with
// backslash-t are hard to read (7, rule 11).
func printableTabs(line string) string {
	parts := strings.Split(line, "\t")
	for i, p := range parts {
		parts[i] = checks.Printable(p)
	}
	return strings.Join(parts, "\t")
}

// headerLine is the first line of the output.
func headerLine(h Header) string {
	line := "floor " + h.Version
	if h.Profile != "" {
		line += " · profile " + h.Profile
	}
	if h.Toolchain != "" {
		line += " · " + h.Toolchain
	}
	line += " · target " + repo.Target.String()
	if h.ReadBy != "" {
		line += " · read by " + h.ReadBy
	}
	return line
}

// summaryLine is one check's line of the summary: its name, its outcome, its
// duration and, after three spaces, its note when it has one.
func summaryLine(name string, r checks.Result, took time.Duration) string {
	// String is called here, not by fmt, so that a value that is no outcome
	// panics instead of printing as %!s(PANIC=...).
	line := fmt.Sprintf("%-18s%-6s %4.1f s", name, r.Outcome.String(), took.Seconds())
	if r.Note != "" {
		line += "   " + r.Note
	}
	return line
}

// summary is the summary part: one line per check, and with several modules a
// block per module, headed by its path and, when it differs from the header's,
// its toolchain, with a blank line between two blocks.
func summary(in Input, several bool) []string {
	var lines []string
	for i, mr := range in.Run.Modules {
		if several {
			if i > 0 {
				lines = append(lines, "")
			}
			heading := checks.Printable(mr.Module.Path)
			if mr.Toolchain != "" && mr.Toolchain != in.Header.Toolchain {
				heading += " · " + mr.Toolchain
			}
			lines = append(lines, heading)
		}
		for _, cr := range mr.Checks {
			lines = append(lines, summaryLine(cr.Name, cr.Result, cr.Took))
		}
	}
	return lines
}

// section is the part for one check of one module with Groups or Text: the
// groups under their rules' texts, then the Text.
func section(in Input, mr runner.ModuleRun, cr runner.CheckRun, several bool) []string {
	heading := cr.Name
	if several {
		heading += " · " + checks.Printable(mr.Module.Path)
	}
	lines := []string{heading}
	for _, g := range cr.Result.Groups {
		row, hasRow := in.Ledger.Row(g.Rule)
		head := fmt.Sprintf("  %s (%d)", g.Rule, g.Count)
		fix := g.Fix
		if hasRow {
			head += ": " + row.DefectClass
			if fix == "" {
				fix = row.Fix
			}
		}
		lines = append(lines, head)
		if hasRow {
			lines = append(lines, "    Why: "+row.Reason)
		}
		if fix != "" {
			lines = append(lines, "    Fix: "+fix)
		}
		for _, f := range g.Findings {
			lines = append(lines, finding(in.Dir, f)...)
		}
		for _, line := range g.Lines {
			lines = append(lines, indent("    ", line))
		}
	}
	for _, line := range cr.Result.Text {
		lines = append(lines, indent("  ", line))
	}
	return lines
}

// sections is the section of each check of each module with Groups or Text,
// in module order, then check order.
func sections(in Input, several bool) [][]string {
	var parts [][]string
	for _, mr := range in.Run.Modules {
		for _, cr := range mr.Checks {
			if len(cr.Result.Groups) > 0 || len(cr.Result.Text) > 0 {
				parts = append(parts, section(in, mr, cr, several))
			}
		}
	}
	return parts
}

// indent is line after prefix; an empty line stays empty.
func indent(prefix, line string) string {
	if line == "" {
		return ""
	}
	return prefix + line
}

// finding is one finding's lines: its path from dir (the file as it is when
// that cannot be worked out) through checks.Printable, its line and column
// when it has them, and its message's first line; then each later line of the
// message, whose leading tabs print as two spaces each, and an empty one as an
// empty line.
func finding(dir string, f checks.Finding) []string {
	path, err := filepath.Rel(dir, f.File)
	if err != nil {
		path = f.File
	}
	path = checks.Printable(path)
	switch {
	case f.Line == 0:
	case f.Col == 0:
		path += fmt.Sprintf(":%d", f.Line)
	default:
		path += fmt.Sprintf(":%d:%d", f.Line, f.Col)
	}
	msg := strings.Split(f.Message, "\n")
	lines := []string{"    " + path + "  " + msg[0]}
	for _, line := range msg[1:] {
		rest := strings.TrimLeft(line, "\t")
		tabs := len(line) - len(rest)
		lines = append(lines, indent("      ", strings.Repeat("  ", tabs)+rest))
	}
	return lines
}

// skipped is the part that lists the folders gofloor does not search.
func skipped(skips []repo.Skip) []string {
	if len(skips) == 0 {
		return nil
	}
	lines := []string{"Skipped folders"}
	for _, s := range skips {
		what := "Go files"
		if s.Module {
			what = "module"
		}
		lines = append(lines, fmt.Sprintf("  %s: %s not checked; %s", checks.Printable(s.Path), what, checks.Printable(s.Why)))
	}
	return lines
}

// gaps is the part that lists every check with a Gap, whatever its outcome,
// with its module's path first when the run has several modules.
func gaps(r runner.Results, several bool) []string {
	var lines []string
	for _, mr := range r.Modules {
		for _, cr := range mr.Checks {
			if cr.Result.Gap == "" {
				continue
			}
			where := ""
			if several {
				where = checks.Printable(mr.Module.Path) + ": "
			}
			lines = append(lines, "  "+where+cr.Name+": "+cr.Result.Gap)
		}
	}
	if len(lines) == 0 {
		return nil
	}
	return append([]string{"Not verified on this host"}, lines...)
}

// allowed is the part that lists every check whose outcome is unverified by its
// Allowed: the first line after the check's name, with its module's path first
// when the run has several modules, and each later line with four spaces
// before it. It is headed "Not verified, allowed by floor.json", and after
// those entries gives one entry for each exemption in order, its folder and
// reason escaped; nil when there is neither (V17).
func allowed(r runner.Results, several bool, exempt []Exemption) []string {
	var lines []string
	for _, mr := range r.Modules {
		for _, cr := range mr.Checks {
			if cr.Result.Outcome != checks.Unverified {
				continue
			}
			where := ""
			if several {
				where = checks.Printable(mr.Module.Path) + ": "
			}
			lines = append(lines, "  "+where+cr.Name+": "+cr.Result.Allowed[0])
			for _, line := range cr.Result.Allowed[1:] {
				lines = append(lines, indent("    ", line))
			}
		}
	}
	for _, e := range exempt {
		folder := checks.Printable(e.Folder)
		count := fmt.Sprintf("%d functions in %s are exempt", e.Functions, folder)
		if e.Functions == 1 {
			count = "1 function in " + folder + " is exempt"
		}
		lines = append(lines, "  crap: "+count, "    Reason: "+checks.Printable(e.Reason),
			"    Left unchecked: whether tests run the branches of those functions.")
	}
	if len(lines) == 0 {
		return nil
	}
	return append([]string{"Not verified, allowed by floor.json"}, lines...)
}

// unneeded is the part that gives, once for the run and in check order, the
// Unneeded of each check whose result in every module carries one, as the
// first module has it. A module with no result of the check gives no line, so
// that the setting is never called unneeded for a module that did not report
// it.
func unneeded(r runner.Results, v verdict) []string {
	var lines []string
	for _, name := range v.order {
		every := true
		first := ""
		for _, mr := range r.Modules {
			i := slices.IndexFunc(mr.Checks, func(cr runner.CheckRun) bool { return cr.Name == name })
			if i < 0 || mr.Checks[i].Result.Unneeded == "" {
				every = false
				break
			}
			if first == "" {
				first = mr.Checks[i].Result.Unneeded
			}
		}
		if every {
			lines = append(lines, first)
		}
	}
	return lines
}

// end is the last part: the count of suppressions, the pointer line of each
// check held up by the OSV archive, the Result line from v, and the rerun line
// when a check failed.
func end(in Input, v verdict) []string {
	total := 0
	var rules []string
	for rule, n := range in.Suppressions {
		// Rule 7 of section 7 lists each rule with one or more.
		if n > 0 {
			total += n
			rules = append(rules, rule)
		}
	}
	slices.Sort(rules)
	lines := []string{fmt.Sprintf("Suppressions in this repo: %d", total)}
	for _, rule := range rules {
		// A name is the repository's own text, which can hold a tab or a
		// control character, so it is escaped here, a tab too; the names
		// stay in the order they sort in as read (7, rule 11).
		lines = append(lines, fmt.Sprintf("  %s %d", checks.Printable(rule), in.Suppressions[rule]))
	}
	for _, name := range v.order {
		if heldUp(in.Run, name, in.CI) {
			lines = append(lines, name+": held up by the OSV archive or its download, not by this code; see above.")
		}
	}
	lines = append(lines, resultLine(v, in.CI))
	if len(v.failed) > 0 {
		lines = append(lines, "Rerun one check: go tool floor check "+v.failed[0])
	}
	return lines
}

// heldUp tells whether the check name has, in some module of r, a result with
// HeldUp whose outcome is error, or gap while the run is in CI (7, rule 2). An
// unverified result never counts, nor a result without HeldUp.
func heldUp(r runner.Results, name string, ci bool) bool {
	for _, mr := range r.Modules {
		for _, cr := range mr.Checks {
			res := cr.Result
			if cr.Name == name && res.HeldUp && (res.Outcome == checks.Error || ci && res.Outcome == checks.Gap) {
				return true
			}
		}
	}
	return false
}

// verdict is the checks of a run by what the Result line says of them, each
// named once, in check order (order), whatever the module.
type verdict struct {
	order, failed, gaps, errors, unverified []string
}

// moduleWhere is " in module <path>" when r has more than one module, else "";
// the path is escaped because the Go runtime prints a panic's text as it is.
func moduleWhere(r runner.Results, mr runner.ModuleRun) string {
	if len(r.Modules) > 1 {
		return " in module " + checks.Printable(mr.Module.Path)
	}
	return ""
}

// outcomeText names o for a panic's text: its word, or its number when it is
// none of the outcomes.
func outcomeText(o checks.Outcome) string {
	if o >= checks.OK && o <= checks.Unverified {
		return o.String()
	}
	return fmt.Sprintf("%d", int(o))
}

// judge sorts the checks of r into a verdict. Check order is the order in which
// the modules first name each check. It panics for a result whose outcome is
// none of the six, gap and whose Gap is empty, or unverified and whose Allowed
// is empty, which only a mistake in gofloor makes: such a result would
// otherwise list nothing as not verified, or as allowed, and pass in CI, or
// report success for a run with no verdict. The panic's text holds the module's
// path escaped, because the Go runtime prints a panic's text as it is.
func judge(r runner.Results) verdict {
	var v verdict
	for _, mr := range r.Modules {
		for _, cr := range mr.Checks {
			where := moduleWhere(r, mr)
			if cr.Result.Outcome < checks.OK || cr.Result.Outcome > checks.Unverified {
				panic("report: check " + cr.Name + where + " has the outcome " + outcomeText(cr.Result.Outcome) + ", which is none of the six")
			}
			if cr.Result.Outcome == checks.Gap && cr.Result.Gap == "" {
				panic("report: check " + cr.Name + where + " has the outcome gap and no Gap")
			}
			if cr.Result.Outcome == checks.Unverified && len(cr.Result.Allowed) == 0 {
				panic("report: check " + cr.Name + where + " has the outcome unverified and no entry")
			}
			if !slices.Contains(v.order, cr.Name) {
				v.order = append(v.order, cr.Name)
			}
		}
	}
	for _, name := range v.order {
		var failed, gap, errored, unverified bool
		for _, mr := range r.Modules {
			for _, cr := range mr.Checks {
				if cr.Name != name {
					continue
				}
				failed = failed || cr.Result.Outcome == checks.Fail
				gap = gap || cr.Result.Gap != ""
				errored = errored || cr.Result.Outcome == checks.Error
				unverified = unverified || cr.Result.Outcome == checks.Unverified
			}
		}
		if failed {
			v.failed = append(v.failed, name)
		}
		if gap {
			v.gaps = append(v.gaps, name)
		}
		if errored {
			v.errors = append(v.errors, name)
		}
		if unverified {
			v.unverified = append(v.unverified, name)
		}
	}
	return v
}

// resultLine is the Result line of rule 2 of section 7.
func resultLine(v verdict, ci bool) string {
	var line string
	switch {
	case len(v.failed) > 0:
		line = "Result: FAIL (" + strings.Join(v.failed, ", ") + ")"
		if len(v.gaps) > 0 {
			line += "; gaps: " + strings.Join(v.gaps, ", ")
		}
		if len(v.errors) > 0 {
			line += "; could not run: " + strings.Join(v.errors, ", ")
		}
	case len(v.errors) > 0 || ci && len(v.gaps) > 0:
		var those []string
		for _, name := range v.order {
			if slices.Contains(v.errors, name) || ci && slices.Contains(v.gaps, name) {
				those = append(those, name)
			}
		}
		line = "Result: ERROR (" + strings.Join(those, ", ") + ")"
	case len(v.gaps) > 0:
		line = "Result: PASS with gaps (" + strings.Join(v.gaps, ", ") + ")"
	default:
		line = "Result: PASS"
	}
	if len(v.unverified) > 0 {
		line += "; unverified: " + strings.Join(v.unverified, ", ")
	}
	return line
}
