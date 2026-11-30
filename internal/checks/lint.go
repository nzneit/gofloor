package checks

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/suppress"
	"github.com/nzneit/gofloor/internal/tools"
)

// Lint is the check that the module passes the lint rows, once for each tag
// set (5, rule 3): golangci-lint's findings, the suppressions that break the one
// form or match nothing, the comments that silence a rule outside //nolint, and
// the count of generated files that are not linted. Its Run writes only
// gofloor's cache folder. Its Fix is golangci-lint fmt on the module's own
// files, named one by one: formatting only, no lint rule's own fix (W24). A
// file that is generated, not a regular file, or named with "...", whose name
// the tool would shorten to another file's, is left as it is, and counted.
var Lint = Check{Name: "lint", NeedsPackages: true, NeedsDependencies: true, After: []string{"build"}, Run: lint, Fix: lintFix}

// The notes of lint that are not counts ("Fixed texts", "lint").
const (
	lintNotHad = "golangci-lint could not be had"
	lintNotRun = "golangci-lint could not run"
)

// golangciIssue is the part of an issue in golangci-lint's JSON document that
// lint reads; the issue's other fields are ignored.
type golangciIssue struct {
	FromLinter string `json:"FromLinter"`
	Text       string `json:"Text"`
	Pos        struct {
		Filename string `json:"Filename"`
		Line     int    `json:"Line"`
		Column   int    `json:"Column"`
	} `json:"Pos"`
	ExpectNoLint         bool   `json:"ExpectNoLint"`
	ExpectedNoLintLinter string `json:"ExpectedNoLintLinter"`
}

// unusedReport is a report of nolintlint that a suppression matches nothing:
// the file's slash path from the module's folder, the place, and the rule the
// suppression names.
type unusedReport struct {
	file      string
	line, col int
	rule      string
}

// lintSetup is what lint and lintFix use after the steps they share: the
// pinned golangci-lint, the path of the configuration written for this run,
// and the scan of the module's suppressions.
type lintSetup struct {
	tool   ledger.Tool
	config string
	scan   suppress.Result
}

// lintPrepare takes the steps that lint and lintFix share, in order: the
// pinned golangci-lint, the refusal of a run with no cache folder, the
// configuration, and the scan of the module's suppressions. ok is false when a
// step could not be done, and res is then its result, with the note and text
// that "Fixed texts" gives it.
func lintPrepare(in Input) (setup lintSetup, res Result, ok bool) {
	tool, ok := in.Ledger.Tool("golangci-lint")
	if !ok {
		return lintSetup{}, Result{Outcome: Error, Note: lintNotHad, Text: []string{"this ledger pins no golangci-lint"}}, false
	}
	// Without a cache folder nothing is written (W6).
	if in.Tools.Err != nil {
		return lintSetup{}, Result{
			Outcome: Error, Note: lintNotHad,
			Text: []string{Printable("golangci-lint could not be had: gofloor has no cache folder: " + in.Tools.Err.Error())},
		}, false
	}
	config, err := writeLintConfig(in.CacheDir, LintConfig(in.Ledger))
	if err != nil {
		return lintSetup{}, Result{Outcome: Error, Note: lintNotRun, Text: []string{Printable("the lint configuration could not be written: " + err.Error())}}, false
	}
	scan, err := suppress.Scan(in.Module, in.Ledger)
	if err != nil {
		return lintSetup{}, Result{Outcome: Error, Note: "the suppressions could not be read", Text: []string{Printable(err.Error())}}, false
	}
	return lintSetup{tool: tool, config: config, scan: scan}, Result{}, true
}

// lint writes the configuration of in.Ledger's lint rows, scans the module's
// suppressions and runs golangci-lint once for each tag set of in.Tags. Each
// step that cannot be done ends the check with error, but for a tool that could
// not be had after a set was read or a finding exists: its lines are shown beside
// the findings, which make the check fail (5, rule 10). A finding of any run, or
// of the scan, is FAIL, with the runs that could not run shown beside the
// groups (5, rule 10); else a run that could not run is error; else ok.
func lint(ctx context.Context, in Input) Result {
	setup, res, ok := lintPrepare(in)
	if !ok {
		return res
	}
	generated := ""
	if k := len(setup.scan.Generated); k != 0 {
		generated = fmt.Sprintf("%d generated %s not linted", k, plural(k, "file", "files"))
	}

	runs, notHad, stop := lintRunSets(ctx, in, setup)
	if stop {
		return Result{Outcome: Error, Note: lintNote(lintNotHad, generated), Text: notHad}
	}
	runs.keepUnused(in.Tags)
	for _, f := range setup.scan.Findings {
		runs.add("nolintlint", Finding{File: f.File, Line: f.Line, Col: f.Col, Message: suppressionMessage(f)})
	}

	groups, count, fixable := lintGroups(in.Ledger.Rows, runs.found)
	var text []string
	if len(runs.failed) != 0 {
		last := "The tool is in " + Printable(in.Tools.Folder(in.Go, setup.tool)) + "; removing that folder makes the next run build it again."
		for _, lines := range runs.failed {
			text = append(append(text, lines...), last)
		}
	}
	switch {
	case count != 0:
		n := fmt.Sprintf("%d %s", count, plural(count, "finding", "findings"))
		if fixable != 0 {
			n += fmt.Sprintf(", %d fixable with: go tool floor fix", fixable)
		}
		return Result{Outcome: Fail, Note: lintNote(n, generated), Groups: groups, Text: text}
	case text != nil:
		return Result{Outcome: Error, Note: lintNote(lintNotRun, generated), Text: text}
	}
	return Result{Outcome: OK, Note: generated}
}

// lintNote gives lint's note: first, then the count of generated files if any.
func lintNote(first, generated string) string {
	if generated == "" {
		return first
	}
	return first + "; " + generated
}

// lintRuns is what lint gathers from its runs of golangci-lint.
type lintRuns struct {
	found    map[string][]Finding // by rule
	seen     map[string]map[Finding]bool
	read     []bool // the sets whose run was read
	reported map[unusedReport]map[int]bool
	first    map[unusedReport]Finding
	failed   [][]string // the text of each run that could not run
}

// add keeps f as a finding of rule, unless it is kept already.
func (r *lintRuns) add(rule string, f Finding) {
	if r.seen[rule] == nil {
		r.seen[rule] = map[Finding]bool{}
	}
	// A finding that several tag sets show is kept once (5, rule 3).
	if !r.seen[rule][f] {
		r.seen[rule][f] = true
		r.found[rule] = append(r.found[rule], f)
	}
}

// lintRunSets gives what golangci-lint's runs, one for each tag set, gathered;
// or stop true and the tool's error text when it could not be had before a run
// was read and the scan found nothing.
func lintRunSets(ctx context.Context, in Input, setup lintSetup) (runs *lintRuns, notHad []string, stop bool) {
	rules := map[string]bool{}
	for _, r := range in.Ledger.Rows {
		if r.Check == "lint" {
			rules[r.Rule] = true
		}
	}
	runs = &lintRuns{
		found:    map[string][]Finding{},
		seen:     map[string]map[Finding]bool{},
		read:     make([]bool, len(in.Tags.Sets)),
		reported: map[unusedReport]map[int]bool{},
		first:    map[unusedReport]Finding{},
	}
	for i, set := range in.Tags.Sets {
		command := "golangci-lint run"
		args := []string{"run", "--config", setup.config}
		if len(set) != 0 {
			tags := strings.Join(set, ",")
			command += " --build-tags " + tags
			args = append(args, "--build-tags", tags)
		}
		out, err := in.Tools.Run(ctx, in.Go, setup.tool, append(args, "./...")...)
		if err != nil {
			// A tool that could not be had after a set was read or a finding exists is
			// shown beside the findings, as a run that could not run is (5, rule
			// 10); with neither, no finding is lost, and lint then ends the check.
			if !slices.Contains(runs.read, true) && len(setup.scan.Findings) == 0 {
				return nil, GoCommandText(strings.Split(err.Error(), "\n")), true
			}
			runs.failed = append(runs.failed, GoCommandText(strings.Split(err.Error(), "\n")))
			break
		}
		issues, text := readLintRun(command, out, rules, in.Module.Dir)
		if text != nil {
			runs.failed = append(runs.failed, GoCommandText(text))
			continue
		}
		runs.read[i] = true
		for _, is := range issues {
			f := Finding{File: abs(in.Module.Dir, is.Pos.Filename), Line: is.Pos.Line, Col: is.Pos.Column, Message: is.Text}
			if is.FromLinter != "nolintlint" || !is.ExpectNoLint {
				runs.add(is.FromLinter, f)
				continue
			}
			file, _ := moduleSlashPath(in.Module.Dir, f.File) // readLintRun refused a file outside the module
			key := unusedReport{file: file, line: f.Line, col: f.Col, rule: is.ExpectedNoLintLinter}
			if runs.reported[key] == nil {
				runs.reported[key] = map[int]bool{}
				runs.first[key] = f
			}
			runs.reported[key][i] = true
		}
	}
	return runs, nil, false
}

// keepUnused adds to the findings each suppression reported as matching nothing
// by the runs of every set that compiles its file.
func (r *lintRuns) keepUnused(tags repo.TagPlan) {
	// A suppression matches nothing only when every set that compiles its file
	// ran and reported it; a file absent from Compiles takes every set (W13,
	// J10).
	for key, by := range r.reported {
		sets, ok := tags.Compiles[key.file]
		if !ok {
			sets = make([]int, len(tags.Sets))
			for i := range sets {
				sets[i] = i
			}
		}
		if !slices.ContainsFunc(sets, func(i int) bool { return !r.read[i] || !by[i] }) {
			r.add("nolintlint", r.first[key])
		}
	}
}

// lintGroups gives the groups of found in the lint rows' order, with the count
// of their findings and of those a formatter fixes. It removes from found each
// rule it groups, and sorts that rule's findings in place.
func lintGroups(rows []ledger.Row, found map[string][]Finding) (groups []Group, count, fixable int) {
	for _, r := range rows {
		fs := found[r.Rule]
		if r.Check != "lint" || len(fs) == 0 {
			continue
		}
		delete(found, r.Rule)
		slices.SortFunc(fs, compareFindings)
		groups = append(groups, Group{Rule: r.Rule, Count: len(fs), Findings: fs})
		count += len(fs)
		if r.Formatter {
			fixable += len(fs)
		}
	}
	return groups, count, fixable
}

// readLintRun reads one run of golangci-lint in the module's folder dir,
// written as command in the text. It gives the issues when the run exited 0
// with a document that lists none, or 1 with a document that lists some, every
// issue is of a rule in rules, and every report that a suppression matches
// nothing names a file inside dir. Otherwise the run could not run (5, rule
// 10), and the issues are nil and the text says why: how it ended and what it
// printed, that what it printed is not a document gofloor can read, each issue
// whose linter is not a rule, such as a type error golangci-lint reports as
// typecheck, or each file outside the module.
func readLintRun(command string, out tools.Output, rules map[string]bool, dir string) ([]golangciIssue, []string) {
	if out.Code != 0 && out.Code != 1 {
		return nil, couldNotRun(command, out).Text
	}
	issues, ok := readLintDocument(out.Stdout)
	if !ok || (out.Code == 0) != (len(issues) == 0) {
		return nil, append([]string{command + " printed what gofloor cannot read:"}, indented(out.Printed())...)
	}
	var others []string
	for _, is := range issues {
		if rules[is.FromLinter] {
			continue
		}
		lines := strings.Split(is.Text, "\n")
		others = append(others, "  "+is.FromLinter+": "+lines[0])
		others = append(others, indented(indented(lines[1:]))...)
	}
	if others != nil {
		return nil, append([]string{command + " reported what is not a finding of a rule of this floor:"}, others...)
	}
	// Such a report could not be matched with the tag sets that compile its
	// file, and taking every set for it would let it pass in silence. A file
	// that several reports name is printed once.
	var outside []string
	seen := map[string]bool{}
	for _, is := range issues {
		if is.FromLinter != "nolintlint" || !is.ExpectNoLint {
			continue
		}
		if _, ok := moduleSlashPath(dir, abs(dir, is.Pos.Filename)); !ok && !seen[is.Pos.Filename] {
			seen[is.Pos.Filename] = true
			outside = append(outside, is.Pos.Filename)
		}
	}
	if outside != nil {
		slices.Sort(outside)
		lines := make([]string, len(outside))
		for i, file := range outside {
			lines[i] = "  " + file
		}
		return nil, append([]string{command + " reported a file outside the module:"}, lines...)
	}
	return issues, nil
}

// readLintDocument reads golangci-lint's standard output: exactly one JSON
// object, with nothing but white space after it, whose Issues is a list. ok is
// false for anything else.
func readLintDocument(stdout string) (issues []golangciIssue, ok bool) {
	dec := json.NewDecoder(strings.NewReader(stdout))
	var doc map[string]json.RawMessage
	if err := dec.Decode(&doc); err != nil || doc == nil {
		return nil, false
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, false
	}
	list := doc["Issues"]
	if len(list) == 0 || list[0] != '[' {
		return nil, false
	}
	if err := json.Unmarshal(list, &issues); err != nil {
		return nil, false
	}
	return issues, true
}

// moduleSlashPath returns the slash path of file from the module's folder dir,
// the form of repo.Module.BuildFiles. ok is false when file has no path inside
// dir: it lies on another volume, is dir's parent or lies outside dir.
func moduleSlashPath(dir, file string) (path string, ok bool) {
	rel, err := filepath.Rel(dir, file)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

// oneFormTail ends the message of each suppression that breaks the one form (J7).
const oneFormTail = "; the one form is //nolint:<rule> // <reason>, at the end of the line it is for"

// suppressionMessage returns the message of a suppression finding, as "Fixed
// texts" gives it for each Fault, with the comment's text and the name escaped
// where they are built. It panics for a Fault that is none of these, which
// only a mistake in gofloor makes.
func suppressionMessage(f suppress.Finding) string {
	c, name := Printable(f.Text), Printable(f.Name)
	switch f.Fault {
	case suppress.Slashes:
		return "suppression `" + c + "` has more than two slashes" + oneFormTail
	case suppress.Space:
		return "suppression `" + c + "` has a space after //" + oneFormTail
	case suppress.Every:
		return "suppression `" + c + "` suppresses every rule" + oneFormTail
	case suppress.Names:
		return "suppression `" + c + "` does not name its rules in lower case, joined by commas alone" + oneFormTail
	case suppress.NamesNolintlint:
		return "suppression `" + c + "` names nolintlint, which would hide every report about it" + oneFormTail
	case suppress.NotARule:
		return "suppression `" + c + "` names " + name + ", which is not a lint rule of this floor" + oneFormTail
	case suppress.NoReason:
		return "suppression `" + c + "` gives no reason" + oneFormTail
	case suppress.OwnLine:
		return "suppression `" + c + "` stands on a line of its own, so it covers the whole statement or declaration below it" + oneFormTail
	case suppress.NextLine:
		return fmt.Sprintf("suppression `%s` also covers line %d, where code or a comment starts in the column where this line's comment begins; leave an empty line after this line", c, f.Line+1)
	case suppress.Silencer:
		return "comment `" + c + "` silences " + name + " outside //nolint; delete it, or suppress with //nolint:" + name + " // <reason> at the end of the line it is for"
	case suppress.LineDirective:
		return "comment `" + c + "` moves or hides the findings after it; delete it"
	case suppress.GeneratedLine:
		return "line `" + c + "` makes staticcheck and unused skip this file; a generated file has it in a comment before the package clause, and no other file has it"
	}
	panic(fmt.Sprintf("checks: suppress.Fault %d has no message", f.Fault))
}
