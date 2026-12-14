package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/ssa"
)

// general builds the general instances of the generic code that 4.2, item 3 roots: each
// built once, with type arguments that stand for whatever a caller in another module could
// give, so that rta.Analyze gets only built functions, which its roots must be (D16; V29).
//
// A generic type's methods are built by MethodValue on its general instance. A generic
// function, and a method with type parameters of its own, are built through one synthetic
// package whose one function names each instance, since x/tools v0.53.0 builds no other
// instance on demand. Each interface of sealed has an unexported method: only types of
// that method's package can satisfy it, so implementers roots the method on each of them.
type general struct {
	a      *analysis
	ctxt   *types.Context
	pkg    *types.Package // the synthetic package: its scope holds one alias per type
	names  map[*types.Package]string
	exprs  []rooted
	sealed []*types.Interface
	// instances holds each generic type's general instance, by its origin, once named
	// has made it.
	instances map[*types.Named]types.Type
	n         int // the types named so far, for a new name
}

// rooted is one expression of the synthetic file, and the generic code it instantiates, by
// the name an error gives it.
type rooted struct{ expr, of string }

// newGeneral gives a general with nothing asked for yet.
func newGeneral(a *analysis) *general {
	return &general{
		a:         a,
		ctxt:      types.NewContext(),
		pkg:       types.NewPackage("deadexport.generic", "generic"),
		names:     map[*types.Package]string{},
		instances: map[*types.Named]types.Type{},
	}
}

// function asks for the general instance of f, a generic function.
func (g *general) function(f *types.Func) {
	expr := g.qualifier(f.Pkg()) + "." + f.Name() + g.list(f.Signature().TypeParams())
	g.exprs = append(g.exprs, rooted{expr: expr, of: f.FullName()})
}

// method asks for the general instance of m, a method with type parameters of its own in
// the method set of recv, which holds no type parameter. The synthetic file names it as a
// method expression, whose function is a thunk that calls the instance.
func (g *general) method(recv types.Type, m *types.Func) {
	expr := g.alias(recv) + "." + m.Name() + g.list(m.Signature().TypeParams())
	g.exprs = append(g.exprs, rooted{expr: expr, of: types.TypeString(recv, nil) + "." + m.Name()})
}

// named gives the general instance of n, a generic type or an instance of one, the same
// one for each instance of a generic type, or an error when its general type arguments do
// not satisfy their constraints.
func (g *general) named(n *types.Named) (types.Type, error) {
	if t, ok := g.instances[n.Origin()]; ok {
		return t, nil
	}
	t, err := types.Instantiate(g.ctxt, n.Origin(), g.typeArgs(n.Origin().TypeParams()), true)
	if err != nil {
		obj := n.Origin().Obj()
		return nil, fmt.Errorf("no general instance of %s.%s: %w", obj.Pkg().Path(), obj.Name(), err)
	}
	g.instances[n.Origin()] = t
	return t, nil
}

// seal adds iface to the interfaces whose unexported methods implementers roots, unless it
// has none or is there already.
func (g *general) seal(iface *types.Interface) {
	if hasUnexported(iface) && !slices.Contains(g.sealed, iface) {
		g.sealed = append(g.sealed, iface)
	}
}

// hasUnexported reports whether iface has an unexported method.
func hasUnexported(iface *types.Interface) bool {
	for m := range iface.Methods() {
		if !m.Exported() {
			return true
		}
	}
	return false
}

// alias declares an alias of t in the synthetic package and gives its name.
func (g *general) alias(t types.Type) string {
	g.n++
	name := fmt.Sprintf("t%d", g.n)
	obj := types.NewTypeName(token.NoPos, g.pkg, name, nil)
	types.NewAlias(obj, t)
	g.pkg.Scope().Insert(obj)
	return name
}

// qualifier gives the name the synthetic file imports p by.
func (g *general) qualifier(p *types.Package) string {
	if name, ok := g.names[p]; ok {
		return name
	}
	name := fmt.Sprintf("p%d", len(g.names))
	g.names[p] = name
	return name
}

// list gives the general type arguments of tparams as an index of aliases: [t1, t2].
func (g *general) list(tparams *types.TypeParamList) string {
	var names []string
	for _, t := range g.typeArgs(tparams) {
		names = append(names, g.alias(t))
	}
	return "[" + strings.Join(names, ", ") + "]"
}

// roots gives the functions to root for what was asked: the unexported methods that
// implementers gives, then each function that the synthetic function names, an instance
// or a thunk that calls one. It fails when a general instance of a type does not satisfy
// its constraints, or when the synthetic file does not parse or type-check, as when an
// argument does not satisfy its constraint: a root left out could only add false findings.
func (g *general) roots() ([]*ssa.Function, error) {
	fns, err := g.implementers()
	if err != nil || len(g.exprs) == 0 {
		return fns, err
	}
	src := g.source()
	file, err := parser.ParseFile(g.a.prog.Fset, "deadexport-generic.go", src, parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("the synthetic file of general instances does not parse: %w", err)
	}
	info := &types.Info{
		Types:        map[ast.Expr]types.TypeAndValue{},
		Instances:    map[*ast.Ident]types.Instance{},
		Defs:         map[*ast.Ident]types.Object{},
		Uses:         map[*ast.Ident]types.Object{},
		Implicits:    map[ast.Node]types.Object{},
		Selections:   map[*ast.SelectorExpr]*types.Selection{},
		Scopes:       map[ast.Node]*types.Scope{},
		FileVersions: map[*ast.File]string{},
	}
	var errs []error
	conf := types.Config{Importer: g, Error: func(err error) { errs = append(errs, g.cause(err)) }}
	// Each error is in errs, and Files gives the first of them again.
	_ = types.NewChecker(&conf, g.a.prog.Fset, g.pkg, info).Files([]*ast.File{file})
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	sp := g.a.prog.CreatePackage(g.pkg, []*ast.File{file}, info, false)
	sp.Build()
	var space [32]*ssa.Value
	for _, b := range sp.Func("roots").Blocks {
		for _, instr := range b.Instrs {
			for _, op := range instr.Operands(space[:0]) {
				if f, ok := (*op).(*ssa.Function); ok {
					fns = append(fns, f)
				}
			}
		}
	}
	return fns, nil
}

// source gives the synthetic file: it imports each package that an expression names, and
// its function roots converts each expression to an interface, so that SSA gives the
// function an operand, on a line of its own, the first on line 6 plus one for each import.
func (g *general) source() string {
	var b strings.Builder
	b.WriteString("package generic\n\n")
	for p, name := range g.names {
		fmt.Fprintf(&b, "import %s %q\n", name, p.Path())
	}
	b.WriteString("\nfunc roots() {\n\t_ = []any{\n")
	for _, e := range g.exprs {
		b.WriteString("\t\t" + e.expr + ",\n")
	}
	b.WriteString("\t}\n}\n")
	return b.String()
}

// cause gives err, an error of the type checker in the synthetic file, with the generic
// code whose expression it stands in, which the synthetic file's lines do not show.
func (g *general) cause(err error) error {
	if terr, ok := errors.AsType[types.Error](err); ok {
		if i := g.a.prog.Fset.Position(terr.Pos).Line - 6 - len(g.names); i >= 0 && i < len(g.exprs) {
			return fmt.Errorf("no general instance of %s: %s", g.exprs[i].of, terr.Msg)
		}
	}
	return fmt.Errorf("the synthetic file of general instances does not type-check: %w", err)
}

// Import gives the package the synthetic file imports by path: one of the loaded packages.
func (g *general) Import(path string) (*types.Package, error) {
	for p := range g.names {
		if p.Path() == path {
			return p, nil
		}
	}
	return nil, fmt.Errorf("no package %s", path)
}

// implementers gives, for each interface of sealed, each of its unexported methods on each
// named type of that method's package, or its pointer, that satisfies the interface: a
// caller in another module can give such a type where the interface or the constraint
// stands, and the method is then called, although no conversion that RTA sees need exist
// (D16; the spike's n04a, n04b, n17). It fails as named does on a generic type.
func (g *general) implementers() ([]*ssa.Function, error) {
	var fns []*ssa.Function
	// namedTypes can seal the constraints of the generic types it instantiates, so sealed
	// can grow while it is read.
	for i := 0; i < len(g.sealed); i++ {
		iface := g.sealed[i]
		for m := range iface.Methods() {
			if m.Exported() {
				continue
			}
			kinds, err := g.namedTypes(m.Pkg())
			if err != nil {
				return nil, err
			}
			for _, t := range kinds {
				for _, recv := range []types.Type{t, types.NewPointer(t)} {
					if g.satisfies(recv, iface) {
						sel := g.a.prog.MethodSets.MethodSet(recv).Lookup(m.Pkg(), m.Name())
						fns = append(fns, g.a.prog.MethodValue(sel))
					}
				}
			}
		}
	}
	return fns, nil
}

// namedTypes gives each named type that p declares at package level and that is no
// interface, a generic one as its general instance.
func (g *general) namedTypes(p *types.Package) ([]types.Type, error) {
	var kinds []types.Type
	for _, name := range p.Scope().Names() {
		// An alias, or a variable or function of a named type, is not that type's name.
		obj := p.Scope().Lookup(name)
		n, ok := obj.Type().(*types.Named)
		if !ok || n.Obj() != obj || types.IsInterface(n) {
			continue
		}
		var t types.Type = n
		if n.TypeParams().Len() > 0 {
			var err error
			if t, err = g.named(n); err != nil {
				return nil, err
			}
		}
		kinds = append(kinds, t)
	}
	return kinds, nil
}

// satisfies reports whether recv satisfies iface. An interface that holds a type parameter,
// as interface{ less(T) bool }, cannot be checked without the argument a caller gives, so
// it is satisfied by a type that has each of its methods by name: a root too many only
// removes findings.
func (g *general) satisfies(recv types.Type, iface *types.Interface) bool {
	if !parameterized(iface) {
		return types.Satisfies(recv, iface)
	}
	mset := g.a.prog.MethodSets.MethodSet(recv)
	for m := range iface.Methods() {
		if mset.Lookup(m.Pkg(), m.Name()) == nil {
			return false
		}
	}
	return true
}
