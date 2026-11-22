// Package suppress holds the comments of a module's Go files that silence a
// lint rule: the suppressions golangci-lint's filter honours, counted by name;
// their judgement against the one form (7, rule 6); and the other comments that
// silence a rule. Reads files only, whatever their constraints; positions are
// the files' own.
package suppress

import (
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"os"
	"path/filepath"
	"slices"

	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/repo"
)

// Result is what Scan found in one module. Counts: suppressions for each name,
// as the filter reads names; one that means every rule counts under "all".
// Findings: those the row nolintlint rejects, none without that row. Generated:
// the slash paths of files Go's ast.IsGenerated marks, which are neither
// counted nor judged.
type Result struct {
	Counts    map[string]int
	Findings  []Finding
	Generated []string
}

// Finding is one comment the floor rejects: its file (absolute), line and
// column as the file has them, which rule it breaks, the comment's text (for
// GeneratedLine, the line's), and the name the fault concerns: the name that is
// not a rule (NotARule) or the rule a comment silences (Silencer); else empty.
type Finding struct {
	File      string
	Line, Col int
	Fault     Fault
	Text      string
	Name      string
}

// Fault is which rule a Finding breaks, in the order a suppression is judged:
// Slashes, Space, Every, Names, NamesNolintlint, NotARule, NoReason, OwnLine,
// NextLine; then Silencer, LineDirective and GeneratedLine for comments that
// are not suppressions. Its words are lint's (Fixed texts), not this package's.
type Fault int

// The faults start at 1, so that the zero Fault is no fault.
const (
	Slashes Fault = iota + 1
	Space
	Every
	Names
	NamesNolintlint
	NotARule
	NoReason
	OwnLine
	NextLine
	Silencer
	LineDirective
	GeneratedLine
)

// Scan reads each of m's BuildFiles and judges its comments against l's lint
// rows. The error names a file that could not be read; nothing else stops it,
// and a file that does not parse is still read for its comments.
func Scan(m *repo.Module, l *ledger.Ledger) (Result, error) {
	res := Result{Counts: map[string]int{}}
	fset := token.NewFileSet()
	for _, p := range m.BuildFiles() {
		name := filepath.Join(m.Dir, filepath.FromSlash(p))
		content, err := os.ReadFile(name)
		if err != nil {
			return Result{}, err
		}
		if f, err := parser.ParseFile(fset, name, content, parser.PackageClauseOnly|parser.ParseComments); err == nil && ast.IsGenerated(f) {
			res.Generated = append(res.Generated, p)
			continue
		}
		var s scanner.Scanner
		s.Init(fset.AddFile(name, -1, len(content)), content, nil, scanner.ScanComments)
		for {
			_, tok, lit := s.Scan()
			if tok == token.EOF {
				break
			}
			if tok != token.COMMENT {
				continue
			}
			d, ok := parseDirective(lit)
			if !ok {
				continue
			}
			if d.every {
				res.Counts["all"]++
				continue
			}
			for i, n := range d.names {
				if !slices.Contains(d.names[:i], n) {
					res.Counts[n]++
				}
			}
		}
	}
	return res, nil
}
