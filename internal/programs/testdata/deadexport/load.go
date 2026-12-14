package main

import (
	"cmp"
	"errors"
	"go/token"
	"slices"
	"strings"

	"golang.org/x/tools/go/callgraph/rta"
	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"
)

// analysis is one load of one module for one tag set: its SSA program, built with generic
// functions instantiated; the packages the patterns named, test variants
// included; the module's path and the root module's, from -root; and the
// import paths that -api names.
type analysis struct {
	prog         *ssa.Program
	initial      []*packages.Package
	module, root string
	api          map[string]bool
}

// load loads patterns with their tests, syntax and types under tags, as deadcode
// -test does, and builds the SSA program. The error's lines are the load's,
// or each package error's, for stderr; one package error fails the load (6.2).
func load(dir string, env []string, tags, root string, api, patterns []string) (*analysis, error) {
	cfg := &packages.Config{
		Mode:       packages.LoadAllSyntax | packages.NeedModule,
		Tests:      true,
		Dir:        dir,
		Env:        env,
		BuildFlags: []string{"-tags=" + tags},
	}
	initial, err := packages.Load(cfg, patterns...)
	if err != nil {
		return nil, err
	}
	var lines []string
	packages.Visit(initial, nil, func(p *packages.Package) {
		for _, e := range p.Errors {
			lines = append(lines, e.Error())
		}
	})
	if len(lines) > 0 {
		return nil, errors.New(strings.Join(lines, "\n"))
	}
	a := &analysis{initial: initial, root: root, api: map[string]bool{}}
	for _, p := range initial {
		if p.Module != nil && p.Module.Path != "" {
			a.module = p.Module.Path
			break
		}
	}
	for _, path := range api {
		a.api[path] = true
	}
	a.prog, _ = ssautil.AllPackages(initial, ssa.InstantiateGenerics)
	a.prog.Build()
	return a, nil
}

// at gives the file's own place of p, whatever a //line comment says (V8).
func (a *analysis) at(p token.Pos) position {
	pos := a.prog.Fset.PositionFor(p, false)
	return position{File: pos.Filename, Line: pos.Line, Col: pos.Column}
}

// document is the run's document: the candidates' positions, the number of roots, and
// each candidate that RTA from the roots does not reach; with no root, RTA
// does not run and every candidate is a finding (5.5, D7). It fails as roots and built
// do, before RTA runs, and when RTA panics.
func (a *analysis) document() (document, error) {
	cands := a.candidates()
	roots, err := a.roots()
	if err == nil {
		err = built(roots)
	}
	// A function has an SSA function in each test variant of its package and in
	// each instance of a generic type; any of them reached keeps it (T6).
	reached := map[position]bool{}
	if err == nil && len(roots) > 0 { // rta.Analyze returns nil for no root.
		err = guarded("rta.Analyze", func() error {
			for fn := range rta.Analyze(roots, false).Reachable {
				if fn.Pos().IsValid() {
					reached[a.at(fn.Pos())] = true
				}
			}
			return nil
		})
	}
	if err != nil {
		return document{}, err
	}
	d := document{Judged: []position{}, Roots: len(roots), Findings: []finding{}}
	for _, c := range cands {
		d.Judged = append(d.Judged, c.position)
		if !reached[c.position] {
			d.Findings = append(d.Findings, c.finding)
		}
	}
	slices.SortFunc(d.Judged, comparePositions)
	slices.SortFunc(d.Findings, func(x, y finding) int { return comparePositions(x.position, y.position) })
	return d, nil
}

// comparePositions orders positions by file, line and column.
func comparePositions(x, y position) int {
	return cmp.Or(cmp.Compare(x.File, y.File), cmp.Compare(x.Line, y.Line), cmp.Compare(x.Col, y.Col))
}
