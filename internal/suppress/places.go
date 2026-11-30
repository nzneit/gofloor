package suppress

import (
	"go/token"
	"path/filepath"
	"slices"

	"github.com/nzneit/gofloor/internal/repo"
)

// Place is one suppression that names a rule: its file, absolute; the line and
// column where the comment begins, as the file has them whatever a //line
// comment says; and the comment's text with its // (V12).
type Place struct {
	File      string
	Line, Col int
	Text      string
}

// Places gives the suppressions in m's BuildFiles that golangci-lint's filter
// reads as naming rule by name, not as every rule, whatever their form breaks;
// none in a generated file. In BuildFiles order, then line order. The error is
// Scan's: a file that cannot be read or is not a regular file (the crap
// design's section 14; V26).
func Places(m *repo.Module, rule string) ([]Place, error) {
	var places []Place
	fset := token.NewFileSet()
	for _, p := range m.BuildFiles() {
		name := filepath.Join(m.Dir, filepath.FromSlash(p))
		content, err := readBuildFile(name)
		if err != nil {
			return nil, err
		}
		if isGenerated(fset, name, content) {
			continue
		}
		for _, c := range scanComments(fset, name, content) {
			if d, ok := parseDirective(c.text); ok && !d.every && slices.Contains(d.names, rule) {
				at := placeOf(fset, c.pos)
				places = append(places, Place{File: name, Line: at.line, Col: at.col, Text: c.text})
			}
		}
	}
	return places, nil
}
