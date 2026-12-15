package main

import (
	"fmt"
	"go/token"
	"go/types"
	"slices"
)

// typeArgs gives the general type arguments of list (D16; V29), one per type parameter, by
// its constraint:
//
//	| The constraint                          | The argument                                     |
//	| --------------------------------------- | ------------------------------------------------ |
//	| methods only                            | a named type whose underlying type is the        |
//	|                                         | interface of those methods, comparable left out  |
//	| a type set, no methods                  | the term that term chooses                       |
//	| a type set and methods                  | a named type of that term's underlying type,     |
//	|                                         | with the methods, which have no body             |
//	| interface{ *P; M() }, P of list         | *N, where N, P's argument, has M on its pointer  |
//
// A tilde term that names a type parameter of list gets a named type of its own too, so
// that core types that name each other, as F[A ~[]B, B ~[]A], get arguments. A constraint
// that names type parameters of list, its own included, is read with each replaced by its
// argument. Each constraint with an unexported method goes to seal. It fails as attach
// does.
func (g *generalInstances) typeArgs(list *types.TypeParamList) ([]types.Type, error) {
	n := list.Len()
	ifaces := make([]*types.Interface, n)
	terms := make([]*types.Term, n)
	ptrTo := make([]int, n)
	// onPtr[j] holds the methods that another constraint, interface{ *P; M() }, asks of
	// *P, for P the j-th type parameter.
	onPtr := make([][]*types.Func, n)
	for i := range n {
		// A constraint's underlying type is always an interface.
		ifaces[i], _ = list.At(i).Constraint().Underlying().(*types.Interface)
		g.seal(ifaces[i])
		terms[i] = term(ifaces[i])
		ptrTo[i] = pointerForm(list, ifaces[i], terms[i])
		if j := ptrTo[i]; j >= 0 {
			onPtr[j] = append(onPtr[j], slices.Collect(ifaces[i].Methods())...)
		}
	}
	s := subst{args: map[*types.TypeParam]types.Type{}, ctxt: g.ctxt}
	// First the arguments that are named types of their own, which the others may name
	// before their methods are attached.
	named := make([]*types.Named, n)
	for i := range n {
		if needsPlaceholder(ifaces[i], terms[i], ptrTo[i], onPtr[i]) {
			named[i] = g.placeholder(slices.Concat(slices.Collect(ifaces[i].Methods()), onPtr[i]))
			s.args[list.At(i)] = named[i]
		}
	}
	// Then the others, in an order in which each names only arguments already known. One
	// left without, which no constraint seen so far gives, gets any: where any does not
	// satisfy its constraint, the instance is refused, and roots fails.
	for range n {
		for i := range n {
			if _, ok := s.args[list.At(i)]; !ok && s.knows(list, ptrOrTerm(list, ptrTo[i], terms[i])) {
				s.args[list.At(i)] = s.typ(ptrOrTerm(list, ptrTo[i], terms[i]))
			}
		}
	}
	args := make([]types.Type, n)
	for i := range n {
		var ok bool
		if args[i], ok = s.args[list.At(i)]; !ok {
			args[i] = types.Universe.Lookup("any").Type()
		}
		if named[i] == nil {
			continue
		}
		if err := s.attach(named[i], ifaces[i], terms[i], onPtr[i]); err != nil {
			return nil, fmt.Errorf("the argument of %s: %w", list.At(i), err)
		}
	}
	return args, nil
}

// needsPlaceholder reports whether a type parameter's general argument must be a synthetic
// named type of its own: when another parameter puts methods on its pointer, when it has no
// type term, or for a non-pointer-form tilde term that names a type parameter or whose type
// does not already satisfy the constraint's methods (as ~int with String(), unlike ~*S
// where *S already has M()).
func needsPlaceholder(iface *types.Interface, t *types.Term, ptrTo int, onPtr []*types.Func) bool {
	if onPtr != nil || t == nil {
		return true
	}
	if ptrTo >= 0 || !t.Tilde() {
		return false
	}
	if parameterized(t.Type()) {
		return true
	}
	return iface.NumMethods() > 0 && (parameterized(iface) || !types.Satisfies(t.Type(), iface))
}

// ptrOrTerm gives the type an argument is made from when it is no named type of its own:
// *P for the pointer form, P the type parameter at ptrTo, or the chosen term's type.
func ptrOrTerm(list *types.TypeParamList, ptrTo int, t *types.Term) types.Type {
	if ptrTo >= 0 {
		return types.NewPointer(list.At(ptrTo))
	}
	return t.Type()
}

// term chooses the term of iface's type set that an argument takes: the first, as its
// embedded elements list them, that satisfies iface, as ~string for
// interface{ ~int | ~string; ~string }; when iface names a type parameter, which no term
// can be checked against, or none satisfies it, the first. It gives nil when iface has
// no term, as a constraint of methods only.
func term(iface *types.Interface) *types.Term {
	all := termsOf(iface)
	if !parameterized(iface) {
		for _, t := range all {
			if types.Satisfies(t.Type(), iface) {
				return t
			}
		}
	}
	if len(all) == 0 {
		return nil
	}
	return all[0]
}

// termsOf gives the terms of iface's embedded elements, depth first: a type, as in
// interface{ *T; M() }, is a term without a tilde.
func termsOf(iface *types.Interface) []*types.Term {
	var all []*types.Term
	for e := range iface.EmbeddedTypes() {
		if u, ok := e.(*types.Union); ok {
			all = append(all, slices.Collect(u.Terms())...)
		} else if inner, ok := e.Underlying().(*types.Interface); ok {
			all = append(all, termsOf(inner)...)
		} else {
			all = append(all, types.NewTerm(false, e))
		}
	}
	return all
}

// pointerForm gives, for a constraint of the form interface{ *P; M() } or
// interface{ ~*P; M() } with P a type parameter of list, the index of P; else -1.
func pointerForm(list *types.TypeParamList, iface *types.Interface, t *types.Term) int {
	if t == nil || iface.NumMethods() == 0 {
		return -1
	}
	p, _ := t.Type().(*types.Pointer)
	if p == nil {
		return -1
	}
	for i := range list.Len() {
		if list.At(i) == p.Elem() {
			return i
		}
	}
	return -1
}

// placeholder gives a new named type, with no underlying type yet, for an argument that
// carries methods: of the package of an unexported method among methods, since a method
// with no body must be of its type's package to have that method's name, else of the
// synthetic package. It is in no package's scope.
func (g *generalInstances) placeholder(methods []*types.Func) *types.Named {
	pkg := g.pkg
	for _, m := range methods {
		if !m.Exported() {
			pkg = m.Pkg()
		}
	}
	g.n++
	return types.NewNamed(types.NewTypeName(token.NoPos, pkg, fmt.Sprintf("X%d", g.n), nil), nil, nil)
}

// attach gives nt, a placeholder of typeArgs, its underlying type and its methods, each
// with no body: for a constraint of methods only, the interface of those methods; else the
// underlying type of the chosen term, or an empty struct for none, with the constraint's
// methods on nt and onPtr's on *nt. It fails when nt would be a pointer type with methods,
// which Go does not allow, as for interface{ ~*int; M() }, where *int has no methods.
func (s subst) attach(nt *types.Named, iface *types.Interface, t *types.Term, onPtr []*types.Func) error {
	if t == nil && onPtr == nil {
		nt.SetUnderlying(s.methodsOnly(iface))
		return nil
	}
	var under types.Type = types.NewStruct(nil, nil)
	if t != nil {
		under = s.typ(t.Type()).Underlying()
	}
	if _, ok := under.(*types.Pointer); ok && iface.NumMethods()+len(onPtr) > 0 {
		return fmt.Errorf("it would be a named pointer type with methods, %s", types.TypeString(under, nil))
	}
	nt.SetUnderlying(under)
	for m := range iface.Methods() {
		nt.AddMethod(s.bodiless(m, nt, nt))
	}
	for _, m := range onPtr {
		nt.AddMethod(s.bodiless(m, nt, types.NewPointer(nt)))
	}
	return nil
}
