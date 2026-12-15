package suppress

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"slices"
	"strings"

	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/settings"
)

// namesForm is what the one form allows between //nolint: and the reason:
// names in lower case, joined by commas alone (7, rule 6).
var namesForm = regexp.MustCompile(`^[a-z0-9-]+(,[a-z0-9-]+)*$`)

// judge is what the row nolintlint holds the comments of a file against: the
// rules of a ledger's lint rows, and crap and deadexport, each while the ledger
// holds its row, and the lint rows' silencers, compiled, in row order.
type judge struct {
	rules     map[string]bool
	silencers []silencer
}

// silencer is one compiled pattern of a lint row, with that row's rule.
type silencer struct {
	rule    string
	pattern *regexp.Regexp
}

// newJudge compiles the silencers of l's lint rows; crap and deadexport are
// rules while l holds a row whose check is theirs (the crap design's 5.3; the
// deadexport design's 5.3). It gives nil when l has no row nolintlint and every
// silencer compiles, since with that row switched off no comment is judged.
// The error names the row and the pattern that is not a regular expression
// (J35).
func newJudge(l *ledger.Ledger) (*judge, error) {
	j := &judge{rules: map[string]bool{}}
	on := false
	for _, r := range l.Rows {
		if r.Rule == "nolintlint" {
			on = true
		}
		if r.Check != "lint" {
			continue
		}
		j.rules[r.Rule] = true
		for _, p := range r.Silencers {
			re, err := regexp.Compile(p)
			if err != nil {
				return nil, fmt.Errorf("row %s: silencer %s is not a regular expression: %w", r.Rule, p, err)
			}
			j.silencers = append(j.silencers, silencer{r.Rule, re})
		}
	}
	if l.HasCheck("crap") {
		j.rules["crap"] = true
	}
	if l.HasCheck("deadexport") {
		j.rules["deadexport"] = true
	}
	if !on {
		return nil, nil
	}
	return j, nil
}

// place is a line and a column of a file, as the file has them.
type place struct{ line, col int }

// placeOf gives the place of pos in its file, whatever a //line comment says.
func placeOf(fset *token.FileSet, pos token.Pos) place {
	p := fset.PositionFor(pos, false)
	return place{p.Line, p.Column}
}

// file gives the findings of one file that is not generated: content, named
// name, whose comments scanComments gave. They are in the order of line, then
// column.
func (j *judge) file(fset *token.FileSet, name string, content []byte, comments []comment) []Finding {
	reaching := reachingComments(fset, name, content)
	lines := strings.Split(string(content), "\n")
	// A carriage return is part of a line end only where a line break follows
	// it, as staticcheck's detector of generated files strips only "\r\n": the
	// last line keeps a lone "\r", so that it is no generated-code line.
	for i := 0; i < len(lines)-1; i++ {
		lines[i] = strings.TrimSuffix(lines[i], "\r")
	}
	var findings []Finding
	for _, c := range comments {
		at := placeOf(fset, c.pos)
		// A comment that starts a generated-code line gets only the line's
		// GeneratedLine finding below, even when a silencer matches it too,
		// because that finding's message names the linters that skip the file.
		if at.col == 1 && generatedLine(lines[at.line-1]) {
			continue
		}
		var fault Fault
		var concerns string
		if d, ok := parseDirective(c.text); ok {
			fault, concerns = j.suppression(c, d, reaching[at])
		} else {
			fault, concerns = j.other(c.text)
		}
		if fault != 0 {
			findings = append(findings, Finding{File: name, Line: at.line, Col: at.col, Fault: fault, Text: c.text, Name: concerns})
		}
	}
	for i, line := range lines {
		if !generatedLine(line) {
			continue
		}
		findings = append(findings, Finding{File: name, Line: i + 1, Col: 1, Fault: GeneratedLine, Text: line})
	}
	slices.SortStableFunc(findings, func(a, b Finding) int {
		return cmp.Or(cmp.Compare(a.Line, b.Line), cmp.Compare(a.Col, b.Col))
	})
	return findings
}

// suppression gives the first fault of the suppression c, which the filter
// reads as d, and the name a NotARule concerns; 0 when c is in the one form.
// reaches tells whether golangci-lint would also apply c to a node of the next
// line.
func (j *judge) suppression(c comment, d directive, reaches bool) (Fault, string) {
	switch {
	case strings.HasPrefix(c.text, "///"):
		return Slashes, ""
	case strings.HasPrefix(c.text, "// "):
		return Space, ""
	case d.every:
		return Every, ""
	}
	// The text begins //nolint: now: the filter honours it, so it is a nolint
	// comment once the slashes and spaces after the first two characters are
	// gone; it has no third slash and no space there; and a suppression that
	// does not mean every rule has the colon.
	rest := strings.TrimPrefix(c.text, "//nolint:")
	names, _, _ := strings.Cut(rest, "//")
	names = strings.TrimRight(names, " ")
	if !namesForm.MatchString(names) {
		return Names, ""
	}
	list := strings.Split(names, ",")
	if slices.Contains(list, "nolintlint") {
		return NamesNolintlint, ""
	}
	for _, n := range list {
		if !j.rules[n] {
			return NotARule, n
		}
	}
	if reason, ok := strings.CutPrefix(rest[len(names):], " // "); !ok || !settings.Visible(reason) {
		return NoReason, ""
	}
	switch {
	case !c.afterCode:
		return OwnLine, ""
	case reaches:
		return NextLine, ""
	}
	return 0, ""
}

// other gives the fault of a comment that is not a suppression, and the rule a
// Silencer silences; 0 when the comment silences nothing.
func (j *judge) other(text string) (Fault, string) {
	for _, s := range j.silencers {
		if s.pattern.MatchString(text) {
			return Silencer, s.rule
		}
	}
	if strings.HasPrefix(text, "//line ") || strings.HasPrefix(text, "/*line ") {
		return LineDirective, ""
	}
	return 0, ""
}

// generatedLine tells whether line, with no line break, is one that
// staticcheck's detector of generated files takes, wherever it stands.
func generatedLine(line string) bool {
	return strings.HasPrefix(line, "// Code generated ") && strings.HasSuffix(line, " DO NOT EDIT.") ||
		line == "// Created by cgo - DO NOT EDIT"
}

// reachingComments gives the places of the comments of content, a file named
// name, whose comment group begins in the column where a node of the next line
// starts: golangci-lint applies a suppression there to that node too (W34).
// The nodes are those ast.Walk visits from the parsed file, the comment groups
// of nodes included. A file that does not parse gives none, and no partial
// tree is used: golangci-lint applies no suppression in such a file.
func reachingComments(fset *token.FileSet, name string, content []byte) map[place]bool {
	f, err := parser.ParseFile(fset, name, content, parser.ParseComments)
	if err != nil {
		return nil
	}
	starts := map[place]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if n != nil {
			starts[placeOf(fset, n.Pos())] = true
		}
		return true
	})
	reaching := map[place]bool{}
	for _, g := range f.Comments {
		begin := placeOf(fset, g.Pos())
		for _, c := range g.List {
			if at := placeOf(fset, c.Pos()); starts[place{at.line + 1, begin.col}] {
				reaching[at] = true
			}
		}
	}
	return reaching
}
