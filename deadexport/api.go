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
// module that handOut finds the API hands out.
func (a *analysis) apiRoots() []*ssa.Function {
	var roots []*ssa.Function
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
				roots = append(roots, a.prog.FuncValue(o))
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
		if !types.IsInterface(n) {
			roots = append(roots, a.methods(n)...)
		}
	}
	// A nil root stops rta.Analyze.
	return slices.DeleteFunc(roots, func(f *ssa.Function) bool { return f == nil })
}

// methods gives the SSA functions of the exported methods of n, a named type that is no
// interface: of a generic type, instances included, those of n's origin, since SSA gives
// no method value of a generic method set; of any other, those of the method sets of n
// and of its pointer, a method with no method value, as one with type parameters of
// its own, by the generic function of its Origin (V29). Nil stands for a method that
// has no function.
func (a *analysis) methods(n *types.Named) []*ssa.Function {
	var fns []*ssa.Function
	if n.TypeParams().Len() > 0 {
		for m := range n.Origin().Methods() {
			if m.Exported() {
				fns = append(fns, a.prog.FuncValue(m))
			}
		}
		return fns
	}
	for _, t := range []types.Type{n, types.NewPointer(n)} {
		for sel := range a.prog.MethodSets.MethodSet(t).Methods() {
			if !sel.Obj().Exported() {
				continue
			}
			f := a.prog.MethodValue(sel)
			// A method with no method value, one with type parameters of its own, is
			// rooted by its generic function (V29): by its Origin, since one promoted
			// from an embedded instance of a generic type is an instance, whose own
			// FuncValue is nil.
			if m, ok := sel.Obj().(*types.Func); ok && f == nil {
				f = a.prog.FuncValue(m.Origin())
			}
			fns = append(fns, f)
		}
	}
	return fns
}

// handOut holds the named types of the module whose values the API hands to a caller in
// another module, in the order first found, with the types already walked
// where the caller receives a value (out) and where it supplies one (in).
type handOut struct {
	module  string
	out, in map[types.Type]bool
	named   []*types.Named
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
//	| interface                         | each method's signature, as out; each embedded type, out        |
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
		for m := range t.Methods() {
			h.walk(m.Type(), out)
		}
		for e := range t.EmbeddedTypes() {
			h.walk(e, true)
		}
	}
}
