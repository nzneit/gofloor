package main

import (
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/ssa"
)

// apiRoots gives items 3 and 4 of 4.2: for each package of the module, test variants left
// out, that is neither main nor internal by isInternal unless -api names it,
// its init, exported functions and its exported types' exported methods; then
// the exported methods, as methods gives them, of each named type of the
// module that handOut finds the API hands out. Generic code is rooted by its general
// instance, and each interface with an unexported method that handOut meets goes to
// general's seal (D16). It fails as general's roots and named do.
func (a *analysis) apiRoots() ([]*ssa.Function, error) {
	var roots []*ssa.Function
	g := newGeneral(a)
	h := &handOut{module: a.module, out: map[types.Type]bool{}, in: map[types.Type]bool{}}
	for _, p := range a.initial {
		if p.ID != p.PkgPath || p.Module == nil || p.Module.Path != a.module || p.Name == "main" ||
			isInternal(p.PkgPath, a.module, a.root) && !a.api[p.PkgPath] {
			continue
		}
		roots = append(roots, a.prog.Package(p.Types).Func("init"))
		scope := p.Types.Scope()
		for _, name := range scope.Names() {
			obj := scope.Lookup(name)
			if !obj.Exported() {
				continue
			}
			switch o := obj.(type) {
			case *types.Func:
				if o.Signature().TypeParams().Len() > 0 {
					g.function(o)
				} else {
					roots = append(roots, a.prog.FuncValue(o))
				}
			case *types.Var:
				// The caller can also set an exported variable: a function it
				// stores there is given the values the module calls it with.
				h.walk(o.Type(), false)
			}
			// Every exported name hands out its type: a function its signature, a
			// variable or a constant the type of its value, and a type name, an
			// alias included, the type with what it holds, since a caller can
			// declare a value of it for the API to fill (D4).
			h.walk(obj.Type(), true)
		}
	}
	for _, n := range h.named {
		if types.IsInterface(n) {
			continue
		}
		fns, err := a.methods(n, g)
		if err != nil {
			return nil, err
		}
		roots = append(roots, fns...)
	}
	for _, iface := range h.sealed {
		g.seal(iface)
	}
	fns, err := g.roots()
	if err != nil {
		return nil, err
	}
	// A nil root stops rta.Analyze.
	return slices.DeleteFunc(append(roots, fns...), func(f *ssa.Function) bool { return f == nil }), nil
}

// methods gives the SSA functions of the exported methods of n, a named type that is no
// interface, those of the method sets of n and of its pointer, each as methodRoot gives
// it: of a generic type, or of an instance whose type arguments hold a type parameter,
// those of its general instance, which has method values where the generic type has none.
// A method with type parameters of its own has no method value either: methods asks g for
// its general instance, which g's roots gives. Nil stands for a method that has no
// function. It fails as g's named does.
func (a *analysis) methods(n *types.Named, g *general) ([]*ssa.Function, error) {
	var fns []*ssa.Function
	var t types.Type = n
	if n.TypeParams().Len() > 0 && (n.TypeArgs().Len() == 0 || parameterized(n)) {
		var err error
		if t, err = g.named(n); err != nil {
			return nil, err
		}
	}
	for _, t := range []types.Type{t, types.NewPointer(t)} {
		for sel := range a.prog.MethodSets.MethodSet(t).Methods() {
			if !sel.Obj().Exported() {
				continue
			}
			if m, ok := sel.Obj().(*types.Func); ok && m.Signature().TypeParams().Len() > 0 {
				g.method(t, m)
				continue
			}
			fns = append(fns, a.methodRoot(sel))
		}
	}
	return fns, nil
}

// handOut holds the named types of the module whose values the API hands to a caller in
// another module, in the order first found, with the types already walked
// where the caller receives a value (out) and where it supplies one (in).
type handOut struct {
	module  string
	out, in map[types.Type]bool
	named   []*types.Named
	// sealed holds each interface walked that has an unexported method (D16).
	sealed []*types.Interface
}

// namedType is walk's case of a named type: the first three rows of the table below.
func (h *handOut) namedType(n *types.Named, out bool) {
	// A type argument of a generic type, of this module or of another, counts as
	// handed out wherever that type stands (D4).
	for arg := range n.TypeArgs().Types() {
		h.walk(arg, true)
	}
	// A type with no package, as error or comparable, is no module's own, so it
	// is walked as another module's type: its type arguments alone.
	pkg := n.Obj().Pkg()
	if pkg == nil || pkg.Path() != h.module && !strings.HasPrefix(pkg.Path(), h.module+"/") {
		return
	}
	if !out {
		// A function or interface the caller supplies is given values.
		h.walk(n.Underlying(), false)
		return
	}
	h.named = append(h.named, n)
	for m := range n.Methods() {
		if m.Exported() {
			h.walk(m.Type(), true)
		}
	}
	h.walk(n.Underlying(), true)
}

// walk adds each named type of the module whose values reach the caller through t:
// out is true where the caller receives a value of t, false where it supplies
// one. It follows item 3's closed list, a type argument of any generic type
// among its paths; a type of which it cannot tell whether it is handed out
// counts as handed out.
//
//	| The type                          | What walk walks                                                 |
//	| --------------------------------- | --------------------------------------------------------------- |
//	| named, of the module, out         | appends it to named; each type argument, out; each exported     |
//	|                                   | method's signature and the underlying type, out                 |
//	| named, of the module, in          | each type argument, out; the underlying type, in                |
//	| named, of another module          | each type argument, out, whatever out is                        |
//	| pointer, slice, array, channel    | the element, as out                                             |
//	| map                               | the key and the element, as out                                 |
//	| signature                         | each parameter, the other way; each result, as out              |
//	| struct                            | each exported or embedded field, as out; walked out, each       |
//	|                                   | exported field in as well, since the caller can set it          |
//	| interface                         | each method's signature, as out; each embedded type, out; it    |
//	|                                   | goes to sealed when it has an unexported method                 |
//	| type parameter; union             | its constraint, out; each term's type, out                      |
//	| any other                         | nothing                                                         |
func (h *handOut) walk(t types.Type, out bool) {
	t = types.Unalias(t)
	seen := h.in
	if out {
		seen = h.out
	}
	if seen[t] {
		return
	}
	seen[t] = true
	switch t := t.(type) {
	case *types.Named:
		h.namedType(t, out)
	case *types.Map:
		h.walk(t.Key(), out)
		h.walk(t.Elem(), out)
	case interface{ Elem() types.Type }: // a pointer, slice, array or channel
		h.walk(t.Elem(), out)
	case *types.Signature:
		for v := range t.Params().Variables() {
			h.walk(v.Type(), !out)
		}
		for v := range t.Results().Variables() {
			h.walk(v.Type(), out)
		}
	// The walk cannot tell which type argument a caller supplies, so a type
	// parameter's constraint and a union's terms count as handed out (item 3).
	case *types.TypeParam:
		h.walk(t.Constraint(), true)
	case *types.Union:
		for term := range t.Terms() {
			h.walk(term.Type(), true)
		}
	default:
		h.members(t, out)
	}
}

// members is walk's case of a struct or an interface: the rows struct and interface of
// the table on walk; any other type holds nothing that walk follows.
func (h *handOut) members(t types.Type, out bool) {
	switch t := t.(type) {
	case *types.Struct:
		for f := range t.Fields() {
			if f.Exported() || f.Embedded() {
				h.walk(f.Type(), out)
			}
			// The caller can set an exported field of a value it receives: a
			// function it stores there is given the values the module calls it with.
			if out && f.Exported() {
				h.walk(f.Type(), false)
			}
		}
	case *types.Interface:
		if hasUnexported(t) {
			h.sealed = append(h.sealed, t)
		}
		for m := range t.Methods() {
			h.walk(m.Type(), out)
		}
		for e := range t.EmbeddedTypes() {
			h.walk(e, true)
		}
	}
}
