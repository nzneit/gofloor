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
// its target, a method included as path.T.M or path.(*T).M and generic code left out
// (funcOf, methodRoot), and each that an assembly
// file of a package of the module names as ·Name(SB) or path·Name(SB), with ∕ (U+2215)
// for each / of the path.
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

// add adds the function or method that path.name names, when a package of the module
// declares it: path is the longest path of such a package that a dot follows, so that a dot
// in the path, as in example.com, does not split it, and name is F, T.M or (*T).M.
func (l *linker) add(pathName string) {
	path := ""
	for p := range l.scopes {
		if len(p) > len(path) && strings.HasPrefix(pathName, p+".") {
			path = p
		}
	}
	// With no such path, path is empty, and no package has an empty path.
	if scope := l.scopes[path]; scope != nil {
		l.keep(l.a.memberOf(scope, pathName[len(path)+1:]))
	}
}

// keep adds f to the roots unless it is nil, which stops rta.Analyze.
func (l *linker) keep(f *ssa.Function) {
	if f != nil {
		l.roots = append(l.roots, f)
	}
}

// funcOf gives the SSA function of the function name declares in scope, or nil when it
// declares none or a generic one: generic code has no symbol of its own, so a directive or
// an assembly reference that a built program uses cannot name it, and one that no program
// uses is no evidence of a call (4.2, item 5; V29).
func (a *analysis) funcOf(scope *types.Scope, name string) *ssa.Function {
	if f, ok := scope.Lookup(name).(*types.Func); ok && f.Signature().TypeParams().Len() == 0 {
		return a.prog.FuncValue(f)
	}
	return nil
}

// methodRoot gives the function to root for the method that sel selects: its method value,
// the promotion wrapper for a method promoted from an embedded type. It gives nil where
// x/tools v0.53.0 gives no method value: for an interface's method, and for generic code,
// a method with type parameters of its own, a method of a generic type or one promoted
// into one, which no directive that a built program uses can name (4.2, item 5; V29).
func (a *analysis) methodRoot(sel *types.Selection) *ssa.Function {
	return a.prog.MethodValue(sel)
}

// memberOf gives the SSA function of what name names in scope: the function F, the method
// M of the named type T for T.M, or the method M of *T for (*T).M, promoted methods
// included, as funcOf and methodRoot give them. It gives nil when name names none of
// these, or names an interface's method or generic code, which have no function to root.
func (a *analysis) memberOf(scope *types.Scope, name string) *ssa.Function {
	typeName, method, ok := strings.Cut(name, ".")
	if !ok {
		return a.funcOf(scope, name)
	}
	named, pointer := receiver(scope, typeName)
	if named == nil {
		return nil
	}
	var recv types.Type = named
	if pointer {
		recv = types.NewPointer(named)
	}
	// A method set's lookup gives nil when it holds no such method.
	if sel := types.NewMethodSet(recv).Lookup(named.Obj().Pkg(), method); sel != nil {
		return a.methodRoot(sel)
	}
	return nil
}

// receiver gives the named type that typeName names in scope, as T or as (*T), and whether
// it is the second form. It gives nil when scope declares no named type of that name; an
// alias is none, since the linker names a method by its type's own name.
func receiver(scope *types.Scope, typeName string) (*types.Named, bool) {
	name, pointer := strings.CutPrefix(typeName, "(*")
	if pointer {
		var closed bool
		if name, closed = strings.CutSuffix(name, ")"); !closed {
			return nil, false
		}
	}
	obj, _ := scope.Lookup(name).(*types.TypeName)
	if obj == nil {
		return nil, false
	}
	named, _ := obj.Type().(*types.Named)
	return named, pointer
}
