package main

import (
	"go/token"
	"go/types"
)

// subst replaces each type parameter that args holds by its argument. go/types does the
// same inside types.Instantiate and does not export it; this one serves typeArgs alone,
// on the types a constraint is built from.
type subst struct {
	args map[*types.TypeParam]types.Type
	ctxt *types.Context
}

// knows reports whether t names no type parameter of list that has no argument yet.
func (s subst) knows(list *types.TypeParamList, t types.Type) bool {
	known := true
	eachType(t, func(t types.Type) {
		if tp, ok := t.(*types.TypeParam); ok && tp.Index() < list.Len() && list.At(tp.Index()) == tp {
			_, has := s.args[tp]
			known = known && has
		}
	})
	return known
}

// typ gives t with each type parameter of args replaced; t itself when it holds none.
func (s subst) typ(t types.Type) types.Type {
	if !parameterized(t) {
		return t
	}
	switch t := t.(type) {
	case *types.TypeParam:
		if arg, ok := s.args[t]; ok {
			return arg
		}
	case *types.Alias:
		return s.typ(types.Unalias(t))
	case *types.Pointer:
		return types.NewPointer(s.typ(t.Elem()))
	case *types.Slice:
		return types.NewSlice(s.typ(t.Elem()))
	case *types.Array:
		return types.NewArray(s.typ(t.Elem()), t.Len())
	case *types.Chan:
		return types.NewChan(t.Dir(), s.typ(t.Elem()))
	case *types.Map:
		return types.NewMap(s.typ(t.Key()), s.typ(t.Elem()))
	case *types.Signature:
		return s.signature(nil, t)
	default:
		return s.composite(t)
	}
	return t
}

// composite is typ's case of a struct, an interface, a union or an instance of a generic
// type; any other type is given as it is.
func (s subst) composite(t types.Type) types.Type {
	switch t := t.(type) {
	case *types.Struct:
		fields := make([]*types.Var, t.NumFields())
		tags := make([]string, t.NumFields())
		for i := range t.NumFields() {
			f := t.Field(i)
			fields[i] = types.NewField(f.Pos(), f.Pkg(), f.Name(), s.typ(f.Type()), f.Embedded())
			tags[i] = t.Tag(i)
		}
		return types.NewStruct(fields, tags)
	case *types.Interface:
		var methods []*types.Func
		for m := range t.ExplicitMethods() {
			methods = append(methods, types.NewFunc(m.Pos(), m.Pkg(), m.Name(), s.signature(nil, m.Signature())))
		}
		var embedded []types.Type
		for e := range t.EmbeddedTypes() {
			embedded = append(embedded, s.typ(e))
		}
		return types.NewInterfaceType(methods, embedded).Complete()
	case *types.Union:
		var terms []*types.Term
		for term := range t.Terms() {
			terms = append(terms, types.NewTerm(term.Tilde(), s.typ(term.Type())))
		}
		return types.NewUnion(terms)
	case *types.Named:
		var args []types.Type
		for arg := range t.TypeArgs().Types() {
			args = append(args, s.typ(arg))
		}
		// Without validation, Instantiate fails only on a count of arguments that is not
		// the type's, and args holds one for each of t's.
		inst, _ := types.Instantiate(s.ctxt, t.Origin(), args, false)
		return inst
	}
	return t
}

// signature gives sig, its receiver and type parameters left out, with recv as its
// receiver and each type parameter of args replaced in its parameters and results.
func (s subst) signature(recv *types.Var, sig *types.Signature) *types.Signature {
	return types.NewSignatureType(recv, nil, nil, s.tuple(sig.Params()), s.tuple(sig.Results()), sig.Variadic())
}

// tuple gives t with each type parameter of args replaced.
func (s subst) tuple(t *types.Tuple) *types.Tuple {
	var vars []*types.Var
	for v := range t.Variables() {
		vars = append(vars, types.NewParam(v.Pos(), v.Pkg(), v.Name(), s.typ(v.Type())))
	}
	return types.NewTuple(vars...)
}

// methodsOnly gives the interface of iface's methods, each type parameter of args replaced:
// comparable and type terms left out, since an interface that embeds them is no type of
// a value.
func (s subst) methodsOnly(iface *types.Interface) *types.Interface {
	var methods []*types.Func
	for m := range iface.Methods() {
		methods = append(methods, types.NewFunc(m.Pos(), m.Pkg(), m.Name(), s.signature(nil, m.Signature())))
	}
	return types.NewInterfaceType(methods, nil).Complete()
}

// bodiless gives a method of recv, which is nt or *nt, with m's name and signature, each
// type parameter of args replaced, in nt's package; it has no body.
func (s subst) bodiless(m *types.Func, nt *types.Named, recv types.Type) *types.Func {
	pkg := nt.Obj().Pkg()
	return types.NewFunc(token.NoPos, pkg, m.Name(), s.signature(types.NewVar(token.NoPos, pkg, "", recv), m.Signature()))
}

// parameterized reports whether t holds a type parameter.
func parameterized(t types.Type) bool {
	found := false
	eachType(t, func(t types.Type) {
		_, ok := t.(*types.TypeParam)
		found = found || ok
	})
	return found
}

// eachType calls f for t and for each type t is built from, an instance's type arguments
// among them; it does not enter a named type's underlying type.
func eachType(t types.Type, f func(types.Type)) {
	f(t)
	switch t := t.(type) {
	case *types.Alias:
		eachType(types.Unalias(t), f)
	case *types.Map:
		eachType(t.Key(), f)
		eachType(t.Elem(), f)
	case interface{ Elem() types.Type }: // a pointer, slice, array or channel
		eachType(t.Elem(), f)
	case *types.Signature:
		eachType(t.Params(), f)
		eachType(t.Results(), f)
	case *types.Tuple:
		for v := range t.Variables() {
			eachType(v.Type(), f)
		}
	default:
		eachMember(t, f)
	}
}

// eachMember is eachType's case of a struct, an interface, a union or an instance.
func eachMember(t types.Type, f func(types.Type)) {
	switch t := t.(type) {
	case *types.Struct:
		for v := range t.Fields() {
			eachType(v.Type(), f)
		}
	case *types.Interface:
		for m := range t.ExplicitMethods() {
			eachType(m.Type(), f)
		}
		for e := range t.EmbeddedTypes() {
			eachType(e, f)
		}
	case *types.Union:
		for term := range t.Terms() {
			eachType(term.Type(), f)
		}
	case *types.Named:
		for arg := range t.TypeArgs().Types() {
			eachType(arg, f)
		}
	}
}
