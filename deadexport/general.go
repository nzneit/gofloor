package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/ssa"
)

// generalInstances builds the general instances of the generic code that 4.2, item 3 roots: each
// built once, with type arguments that stand for whatever a caller in another module could
// give, so that rta.Analyze gets only built functions, which its roots must be (D16; V29).
//
// A generic type's methods are built by MethodValue on its general instance. A generic
// function, and a method with type parameters of its own, are built through one synthetic
// package whose one function names each instance, since x/tools v0.53.0 builds no other
// instance on demand. Each interface of sealed has an unexported method, which a value of
// another module can reach through it; implementers roots that method on each type of the
// method's package that has it.
type generalInstances struct {
	a     *analysis
	ctxt  *types.Context
	pkg   *types.Package // the synthetic package: its scope holds one alias per type
	names map[*types.Package]string
	exprs []instantiation
	// aliases holds the type of each alias of pkg, by its name, so that an error can
	// name the type rather than the alias.
	aliases map[string]types.Type
	sealed  []*types.Interface
	// byOrigin holds each generic type's general instance, by its origin, once named
	// has made it.
	byOrigin map[*types.Named]types.Type
	scanned  map[*ssa.Function]bool // general-instance functions already scanned by scan
	n        int                    // the types named so far, for a new name
}

// instantiation is one expression of the synthetic file, and the name of the generic code
// it instantiates, which an error gives.
type instantiation struct{ expr, of string }

// newGeneralInstances gives a generalInstances with nothing asked for yet.
func newGeneralInstances(a *analysis) *generalInstances {
	return &generalInstances{
		a:        a,
		ctxt:     types.NewContext(),
		pkg:      types.NewPackage("deadexport.generic", "generic"),
		names:    map[*types.Package]string{},
		aliases:  map[string]types.Type{},
		byOrigin: map[*types.Named]types.Type{},
		scanned:  map[*ssa.Function]bool{},
	}
}

// function asks for the general instance of f, a generic function. It fails as typeArgs
// does.
func (g *generalInstances) function(f *types.Func) error {
	list, err := g.list(f.Signature().TypeParams())
	if err != nil {
		return fmt.Errorf("no general instance of %s: %w", f.FullName(), err)
	}
	g.exprs = append(g.exprs, instantiation{expr: g.qualifier(f.Pkg()) + "." + f.Name() + list, of: f.FullName()})
	return nil
}

// method asks for the general instance of m, a method with type parameters of its own in
// the method set of recv, which holds no type parameter. The synthetic file names it as a
// method expression, whose function is a thunk that calls the instance. It fails as
// typeArgs does.
func (g *generalInstances) method(recv types.Type, m *types.Func) error {
	of := types.TypeString(recv, nil) + "." + m.Name()
	list, err := g.list(m.Signature().TypeParams())
	if err != nil {
		return fmt.Errorf("no general instance of %s: %w", of, err)
	}
	g.exprs = append(g.exprs, instantiation{expr: g.alias(recv) + "." + m.Name() + list, of: of})
	return nil
}

// named gives the general instance of n, a generic type or an instance of one, the same
// one for each instance of a generic type. It fails as typeArgs does, and when the
// general type arguments do not satisfy their constraints.
func (g *generalInstances) named(n *types.Named) (types.Type, error) {
	if t, ok := g.byOrigin[n.Origin()]; ok {
		return t, nil
	}
	args, err := g.typeArgs(n.Origin().TypeParams())
	var t types.Type
	if err == nil {
		t, err = types.Instantiate(g.ctxt, n.Origin(), args, true)
	}
	if err != nil {
		obj := n.Origin().Obj()
		return nil, fmt.Errorf("no general instance of %s.%s: %w", obj.Pkg().Path(), obj.Name(), err)
	}
	g.byOrigin[n.Origin()] = t
	return t, nil
}

// seal adds iface to the interfaces whose unexported methods implementers roots, unless it
// has none or is there already.
func (g *generalInstances) seal(iface *types.Interface) {
	if hasUnexported(iface) && !slices.Contains(g.sealed, iface) {
		g.sealed = append(g.sealed, iface)
	}
}

// scan seals each interface with an unexported method that convertedIn finds in fns,
// catching generic helpers instantiated only when general instances are built.
func (g *generalInstances) scan(fns ...*ssa.Function) {
	add := func(t types.Type) {
		if i, ok := t.Underlying().(*types.Interface); ok {
			g.seal(i)
		}
	}
	for _, fn := range fns {
		convertedIn(fn, g.scanned, add)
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
func (g *generalInstances) alias(t types.Type) string {
	g.n++
	name := fmt.Sprintf("t%d", g.n)
	obj := types.NewTypeName(token.NoPos, g.pkg, name, nil)
	types.NewAlias(obj, t)
	g.pkg.Scope().Insert(obj)
	g.aliases[name] = t
	return name
}

// qualifier gives the name the synthetic file imports p by.
func (g *generalInstances) qualifier(p *types.Package) string {
	if name, ok := g.names[p]; ok {
		return name
	}
	name := fmt.Sprintf("p%d", len(g.names))
	g.names[p] = name
	return name
}

// list gives the general type arguments of tparams as an index of aliases: [t1, t2]. It
// fails as typeArgs does.
func (g *generalInstances) list(tparams *types.TypeParamList) (string, error) {
	args, err := g.typeArgs(tparams)
	if err != nil {
		return "", err
	}
	var names []string
	for _, t := range args {
		names = append(names, g.alias(t))
	}
	return "[" + strings.Join(names, ", ") + "]", nil
}

// roots gives the functions to root for what was asked: each function that the synthetic
// function names, an instance or a thunk that calls one, then the unexported methods that
// implementers gives after scanning the built synthetic instances for further assertions,
// conversions or unexported invokes. It fails as check and implementers do, and when
// building the synthetic package panics: a root left out could only add false findings.
func (g *generalInstances) roots() ([]*ssa.Function, error) {
	var synth []*ssa.Function
	if len(g.exprs) > 0 {
		file, info, err := g.check()
		if err != nil {
			return nil, err
		}
		err = guarded("building the general instances", func() error {
			sp := g.a.prog.CreatePackage(g.pkg, []*ast.File{file}, info, false)
			sp.Build()
			synth = operands(sp.Func("roots"))
			return nil
		})
		if err != nil {
			return nil, err
		}
		g.scan(synth...)
	}
	impls, err := g.implementers()
	if err != nil {
		return nil, err
	}
	return slices.Concat(impls, synth), nil
}

// operands gives each function that an instruction of fn names.
func operands(fn *ssa.Function) []*ssa.Function {
	var fns []*ssa.Function
	var space [32]*ssa.Value
	for _, b := range fn.Blocks {
		for _, instr := range b.Instrs {
			for _, op := range instr.Operands(space[:0]) {
				if f, ok := (*op).(*ssa.Function); ok {
					fns = append(fns, f)
				}
			}
		}
	}
	return fns
}

// check parses and type-checks the synthetic file: it imports each package that an
// expression names, and its function roots converts each expression to an interface, as
// one element of a composite literal, so that SSA gives the function an operand. It fails
// when the file does not parse or type-check, as when an argument does not satisfy its
// constraint, with each error as cause gives it.
func (g *generalInstances) check() (*ast.File, *types.Info, error) {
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
	file, err := parser.ParseFile(g.a.prog.Fset, "deadexport-generic.go", b.String(), parser.SkipObjectResolution)
	if err != nil {
		return nil, nil, fmt.Errorf("the synthetic file of general instances does not parse: %w", err)
	}
	var elts []ast.Expr
	ast.Inspect(file, func(n ast.Node) bool {
		if c, ok := n.(*ast.CompositeLit); ok {
			elts = c.Elts
		}
		return true
	})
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
	conf := types.Config{Importer: g, Error: func(err error) { errs = append(errs, g.cause(err, elts)) }}
	// Each error is in errs, and Files gives the first of them again.
	_ = types.NewChecker(&conf, g.a.prog.Fset, g.pkg, info).Files([]*ast.File{file})
	return file, info, errors.Join(errs...)
}

// aliasName matches a name that alias may have given.
var aliasName = regexp.MustCompile(`\bt[0-9]+\b`)

// cause gives err, an error of the type checker in the synthetic file, with the generic
// code of the element of elts it stands in, and each alias it names replaced by its type,
// which the synthetic file's lines do not show.
func (g *generalInstances) cause(err error, elts []ast.Expr) error {
	terr, ok := errors.AsType[types.Error](err)
	if !ok {
		return fmt.Errorf("the synthetic file of general instances does not type-check: %w", err)
	}
	msg := aliasName.ReplaceAllStringFunc(terr.Msg, func(name string) string {
		if t, ok := g.aliases[name]; ok {
			return types.TypeString(t, nil)
		}
		return name
	})
	for i, e := range elts {
		if e.Pos() <= terr.Pos && terr.Pos < e.End() && i < len(g.exprs) {
			return fmt.Errorf("no general instance of %s: %s", g.exprs[i].of, msg)
		}
	}
	return fmt.Errorf("the synthetic file of general instances does not type-check: %s", msg)
}

// Import gives the package the synthetic file imports by path: one of the loaded packages.
func (g *generalInstances) Import(path string) (*types.Package, error) {
	for p := range g.names {
		if p.Path() == path {
			return p, nil
		}
	}
	return nil, fmt.Errorf("no package %s", path)
}

// implementers gives, for each interface of sealed, each of its unexported methods on each
// type that receivers gives for it: a caller in another module can give a value of such a
// type where the interface or the constraint stands, and the method is then called,
// although no conversion that RTA sees need exist (D16; the spike's n04a, n04b and n17;
// the review's q01 to q04b). It fails as receivers does.
func (g *generalInstances) implementers() ([]*ssa.Function, error) {
	var fns []*ssa.Function
	done := map[string]bool{}
	// receivers and scan can append to g.sealed when instantiating a generic receiver
	// whose constraint or body seals another interface, so read by index (review C1).
	for i := 0; i < len(g.sealed); i++ {
		iface := g.sealed[i]
		for m := range iface.Methods() {
			if m.Exported() || done[m.Id()] {
				continue
			}
			done[m.Id()] = true
			recvs, err := g.receivers(m)
			if err != nil {
				return nil, err
			}
			for _, recv := range recvs {
				fn := g.a.prog.MethodValue(g.a.prog.MethodSets.MethodSet(recv).Lookup(m.Pkg(), m.Name()))
				fns = append(fns, fn)
				g.scan(fn)
			}
		}
	}
	return fns, nil
}

// receivers gives each named type that m's package declares at package level and that is
// no interface, or its pointer, whose method set has a method of m's package and name: by
// name alone, with no check that the type satisfies the interface, since only an
// instantiation that another module chooses can tell, as W[int] for
// func (W[X]) m(X), and a type of another package can satisfy it by embedding one of these
// (the maintainer's ruling of 2026-12-14). A generic type is taken as its general
// instance, and fails as named does.
func (g *generalInstances) receivers(m *types.Func) ([]types.Type, error) {
	var recvs []types.Type
	scope := m.Pkg().Scope()
	for _, name := range scope.Names() {
		// An alias, or a variable or function of a named type, is not that type's name.
		obj := scope.Lookup(name)
		n, ok := obj.Type().(*types.Named)
		if !ok || n.Obj() != obj || types.IsInterface(n) {
			continue
		}
		// Only a type with the method (never a struct field of the same name) is
		// instantiated, so that one that cannot have it does not stop the run (review I3).
		f, _, _ := types.LookupFieldOrMethod(n, true, m.Pkg(), m.Name())
		if _, ok := f.(*types.Func); !ok {
			continue
		}
		var t types.Type = n
		if n.TypeParams().Len() > 0 {
			var err error
			if t, err = g.named(n); err != nil {
				return nil, err
			}
		}
		for _, recv := range []types.Type{t, types.NewPointer(t)} {
			if sel := g.a.prog.MethodSets.MethodSet(recv).Lookup(m.Pkg(), m.Name()); sel != nil {
				recvs = append(recvs, recv)
			}
		}
	}
	return recvs, nil
}

// guarded runs step and gives its error, or, when it panics, an error that names what it
// was doing and holds the panic's value: x/tools panics on some input it does not expect,
// and a panic would reach the user as exit 2 with a stack, where every other cause that
// stops the run is exit 1 with a line (6.2).
func guarded(what string, step func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%s panicked: %v", what, r)
		}
	}()
	return step()
}
