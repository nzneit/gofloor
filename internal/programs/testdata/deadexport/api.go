package main

import (
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
)

// apiRoots gives items 3 and 4 of 4.2: for each package of the module, test variants left
// out, that is neither main nor internal by isInternal unless -api names it,
// its init, exported functions and its exported types' exported methods; then
// the exported methods, as methods gives them, of each named type of the
// module that handOut finds the API hands out. Generic code is rooted by its general
// instance; each interface with an unexported method that handOut meets, or that
// converted finds, goes to seal (D16). It fails as exported, methods and roots do, and
// when one of them panics.
func (a *analysis) apiRoots() ([]*ssa.Function, error) {
	g := newGeneralInstances(a)
	h := &handOut{module: a.module, out: map[types.Type]bool{}, in: map[types.Type]bool{}}
	var roots []*ssa.Function
	err := guarded("rooting the API and the general instances", func() error {
		var err error
		roots, err = a.exported(g, h)
		if err != nil {
			return err
		}
		for _, n := range h.named {
			if types.IsInterface(n) {
				continue
			}
			fns, err := a.methods(n, g)
			if err != nil {
				return err
			}
			roots = append(roots, fns...)
		}
		for _, iface := range slices.Concat(h.sealed, a.converted()) {
			g.seal(iface)
		}
		g.scan(roots...)
		fns, err := g.roots()
		roots = append(roots, fns...)
		return err
	})
	if err != nil {
		return nil, err
	}
	// A nil root stops rta.Analyze.
	return slices.DeleteFunc(roots, func(f *ssa.Function) bool { return f == nil }), nil
}

// exported gives the first part of apiRoots: each API package's init and exported
// functions, a generic one asked of g; and it walks each exported name with h. It fails
// as g's function does.
func (a *analysis) exported(g *generalInstances, h *handOut) ([]*ssa.Function, error) {
	var roots []*ssa.Function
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
				if o.Signature().TypeParams().Len() == 0 {
					roots = append(roots, a.prog.FuncValue(o))
				} else if err := g.function(o); err != nil {
					return nil, err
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
	return roots, nil
}

// converted gives each interface with an unexported method that a package of the module,
// test variants included, asserts a value to, converts a value to, or invokes an unexported
// method on, directly or through instantiated generic helpers, closures, method values or
// method expressions (D16; the reviews' q01, q02, r02–r04, r22, r23, r28, r30).
func (a *analysis) converted() []*types.Interface {
	var found []*types.Interface
	seen := map[*ssa.Function]bool{}
	add := func(t types.Type) {
		if i, ok := t.Underlying().(*types.Interface); ok && hasUnexported(i) {
			found = append(found, i)
		}
	}
	packages.Visit(a.initial, nil, func(p *packages.Package) {
		if p.Module == nil || p.Module.Path != a.module {
			return
		}
		sp := a.prog.Package(p.Types)
		if sp == nil {
			return
		}
		for _, member := range sp.Members {
			switch m := member.(type) {
			case *ssa.Function:
				convertedIn(m, seen, add)
			case *ssa.Type:
				// The methods the package declares, a generic type's by their
				// generic bodies.
				if n, ok := m.Type().(*types.Named); ok {
					for method := range n.Methods() {
						convertedIn(a.prog.FuncValue(method), seen, add)
					}
				}
			}
		}
	})
	return found
}

// followConverted reports whether convertedIn should descend into an SSA function operand f:
// instantiated generic functions and methods (such as errors.AsType or generic helpers),
// closures, and synthetic wrappers or thunks (such as bound method values and method
// expressions), leaving out package initializers of imported dependencies.
func followConverted(f *ssa.Function) bool {
	return len(f.TypeArgs()) > 0 || f.Parent() != nil || f.Synthetic != "" && f.Synthetic != "package initializer"
}

// convertedIn calls add with the target of each TypeAssert, ChangeInterface and
// MakeInterface, and the receiver interface of each unexported interface method invoke, in
// fn, in the function literals it holds, and in any instantiated generic or synthetic
// function operands it references.
func convertedIn(fn *ssa.Function, seen map[*ssa.Function]bool, add func(types.Type)) {
	if fn == nil || seen[fn] {
		return
	}
	seen[fn] = true
	var space [16]*ssa.Value
	for _, b := range fn.Blocks {
		for _, instr := range b.Instrs {
			switch instr := instr.(type) {
			case *ssa.TypeAssert:
				add(instr.AssertedType)
			case *ssa.ChangeInterface:
				add(instr.Type())
			case *ssa.MakeInterface:
				add(instr.Type())
			case ssa.CallInstruction:
				if c := instr.Common(); c.IsInvoke() && !c.Method.Exported() {
					add(c.Value.Type())
				}
			}
			for _, op := range instr.Operands(space[:0]) {
				if f, ok := (*op).(*ssa.Function); ok && followConverted(f) {
					convertedIn(f, seen, add)
				}
			}
		}
	}
	for _, anon := range fn.AnonFuncs {
		convertedIn(anon, seen, add)
	}
}

// methods gives the SSA functions of the exported methods of n, a named type that is no
// interface, those of the method sets of n and of its pointer, each as methodRoot gives
// it: of a generic type, or of an instance whose type arguments hold a type parameter,
// those of its general instance, which has method values where the generic type has none.
// A method with type parameters of its own has no method value either: methods asks g for
// its general instance, which g's roots gives. Nil stands for a method that has no
// function. It fails as g's named and method do.
func (a *analysis) methods(n *types.Named, g *generalInstances) ([]*ssa.Function, error) {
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
				if err := g.method(t, m); err != nil {
					return nil, err
				}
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
