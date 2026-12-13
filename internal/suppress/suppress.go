// Package suppress holds the comments of a module's Go files that silence a
// lint rule, or the rule crap or deadexport while the ledger holds its row: the
// suppressions golangci-lint's filter honours, counted by name, and the places
// of those that name one rule; their judgement against the one form (7, rule
// 6); and the other comments that silence a rule. Reads files only, whatever
// their constraints; positions are the files' own.
package suppress

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"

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
	File       string
	Line, Col  int
	Fault      Fault
	Text, Name string
}

// Fault is which rule a Finding breaks, in the order a suppression is judged:
// Slashes, Space, Every, Names, NamesNolintlint, NotARule, NoReason, OwnLine,
// NextLine; then Silencer, LineDirective and GeneratedLine for findings that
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
// rows. It also fills Findings, when l has a row nolintlint: each suppression
// not in the one form, by its first fault, and each comment or line that
// silences a rule outside //nolint (W10, W15). The error names a file that
// could not be read or is not a regular file, or a silencer that is not a
// regular expression; nothing else stops it, and a file that does not parse is
// still read for its comments. While l holds a row of the check crap or
// deadexport, a suppression may name that check as it names a lint rule;
// without its row the name is not a rule (the crap design's 5.3; the
// deadexport design's 5.3).
func Scan(m *repo.Module, l *ledger.Ledger) (Result, error) {
	j, err := newJudge(l)
	if err != nil {
		return Result{}, err
	}
	res := Result{Counts: map[string]int{}}
	fset := token.NewFileSet()
	for _, p := range m.BuildFiles() {
		name := filepath.Join(m.Dir, filepath.FromSlash(p))
		content, err := readBuildFile(name)
		if err != nil {
			return Result{}, err
		}
		if isGenerated(fset, name, content) {
			res.Generated = append(res.Generated, p)
			continue
		}
		comments := scanComments(fset, name, content)
		for _, c := range comments {
			d, ok := parseDirective(c.text)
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
		if j != nil {
			res.Findings = append(res.Findings, j.file(fset, name, content, comments)...)
		}
	}
	return res, nil
}

// readBuildFile gives the content of name, a build file. The error names a
// file that could not be read or is not a regular file. Its twin is readFiles
// of internal/crap, which guards its read the same way: a change to one must
// be made to the other. readGoFiles of internal/repo is a third guard of the
// same kind.
func readBuildFile(name string) ([]byte, error) {
	// Lstat asks what the entry itself is before the file is opened: a
	// named pipe or any other kind is not read, since reading one might
	// never return. A symbolic link is followed, as the Go command may
	// build the regular file it names (7, rule 7).
	info, err := os.Lstat(name)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		if target, err := os.Stat(name); err == nil {
			info = target
		} else {
			// A link whose target cannot be examined is not judged for its
			// kind, as repo treats a file it cannot judge: the read below
			// gives the system's own error for it.
			info = nil
		}
	}
	if info != nil && !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: not a regular file", name)
	}
	return os.ReadFile(name)
}

// isGenerated tells whether content, a file named name, is one Go's
// ast.IsGenerated marks. A file whose package clause does not parse is not.
func isGenerated(fset *token.FileSet, name string, content []byte) bool {
	// The package clause alone decides, so that a file is generated
	// whatever follows its clause.
	f, err := parser.ParseFile(fset, name, content, parser.PackageClauseOnly|parser.ParseComments)
	return err == nil && ast.IsGenerated(f)
}

// comment is one comment of a file as go/scanner gives it: where it begins,
// its text with its // or /*, and whether code stands before it on the line
// where it begins.
type comment struct {
	pos       token.Pos
	text      string
	afterCode bool
}

// scanComments gives the comments of content, a file named name, in their
// order. Code is every token but a comment and a semicolon the scanner inserts;
// a raw string that spans lines stands on the line where it ends. A character
// the scanner refuses is a token too, and stops nothing.
func scanComments(fset *token.FileSet, name string, content []byte) []comment {
	file := fset.AddFile(name, -1, len(content))
	var s scanner.Scanner
	s.Init(file, content, nil, scanner.ScanComments)
	var comments []comment
	codeLine := 0 // the line where the last token of code ends
	for {
		pos, tok, lit := s.Scan()
		switch {
		case tok == token.EOF:
			return comments
		case tok == token.COMMENT:
			comments = append(comments, comment{pos, lit, file.PositionFor(pos, false).Line == codeLine})
		case tok == token.SEMICOLON && lit == "\n":
			// inserted by the scanner: no code
		default:
			codeLine = file.PositionFor(pos, false).Line + strings.Count(lit, "\n")
		}
	}
}
