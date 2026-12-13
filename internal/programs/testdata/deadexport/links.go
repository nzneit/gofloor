package main

import (
	"go/types"
	"os"
	"regexp"
	"strings"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
)

// asmName matches a function an assembly file names: ·Name(SB), or path·Name(SB) with ∕
// (U+2215) for each / of the path.
var asmName = regexp.MustCompile(`([^\s(),$]*)·([\pL_][\pL\pN_]*)\(SB\)`)

// linkRoots gives item 5 of 4.2: each function of the module that a //go:linkname directive
// in a Go file of the module names, as its local name when it has a body or as
// its target, and each that an assembly file of a package of the module names
// as ·Name(SB) or path·Name(SB), with ∕ (U+2215) for each / of the path.
func (a *analysis) linkRoots() []*ssa.Function {
	l := linker{a: a, scopes: map[string]*types.Scope{}}
	var mine []*packages.Package
	for _, p := range a.initial {
		if p.Module == nil || p.Module.Path != a.module {
			continue
		}
		// Test variants too: a directive in a test file shows a use as well.
		mine = append(mine, p)
		if p.ID == p.PkgPath {
			l.scopes[p.PkgPath] = p.Types.Scope()
		}
	}
	for _, p := range mine {
		l.directives(p)
		l.assembly(p)
	}
	return l.roots
}

// linker gathers linkRoots' roots: scopes holds the scope of each package of the module,
// test variants left out, by its path.
type linker struct {
	a      *analysis
	scopes map[string]*types.Scope
	roots  []*ssa.Function
}

// directives adds what each //go:linkname directive of p's Go files names: its local name
// when that has a body, so that a bodiless declaration that nothing calls stays
// judged, and its target.
func (l *linker) directives(p *packages.Package) {
	for _, file := range p.Syntax {
		for _, group := range file.Comments {
			for _, c := range group.List {
				text, ok := strings.CutPrefix(c.Text, "//go:linkname ")
				if !ok {
					continue
				}
				// A name the directive lacks is empty, and an empty name names no function.
				fields := append(strings.Fields(text), "", "")
				if f := l.a.funcOf(p.Types.Scope(), fields[0]); f != nil && len(f.Blocks) > 0 {
					l.keep(f)
				}
				l.add(fields[1])
			}
		}
	}
}

// assembly adds what each assembly file of p names as ·Name(SB), in p's package, or as
// path·Name(SB).
func (l *linker) assembly(p *packages.Package) {
	for _, name := range p.OtherFiles {
		if !strings.HasSuffix(name, ".s") {
			continue
		}
		// A file that cannot be read gives no root, which can only add findings.
		text, err := os.ReadFile(name)
		if err != nil {
			continue
		}
		for _, m := range asmName.FindAllStringSubmatch(string(text), -1) {
			if m[1] == "" {
				l.keep(l.a.funcOf(p.Types.Scope(), m[2]))
			} else {
				l.add(strings.ReplaceAll(m[1], "∕", "/") + "." + m[2])
			}
		}
	}
}

// add adds the function that path.name names, split at the last dot, when a package of the
// module declares it.
func (l *linker) add(pathName string) {
	dot := strings.LastIndex(pathName, ".")
	// With no dot the path is empty, and no package has an empty path.
	if scope := l.scopes[pathName[:max(dot, 0)]]; scope != nil {
		l.keep(l.a.funcOf(scope, pathName[dot+1:]))
	}
}

// keep adds f to the roots unless it is nil, which stops rta.Analyze.
func (l *linker) keep(f *ssa.Function) {
	if f != nil {
		l.roots = append(l.roots, f)
	}
}

// funcOf gives the SSA function of the function name declares in scope, or nil when it
// declares none.
func (a *analysis) funcOf(scope *types.Scope, name string) *ssa.Function {
	if f, ok := scope.Lookup(name).(*types.Func); ok {
		return a.prog.FuncValue(f)
	}
	return nil
}
