package main

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/ssa"
)

// generalCase is a module of its own and the findings that are true of it: the functions
// that no program, test or caller in another module can reach.
type generalCase struct {
	name  string
	files map[string]string
	want  []string
}

// generalCases are the spike's probes of generic code that the API roots (D16): each body
// that converts a slice of its type parameter to an interface made rta.Analyze panic when
// the generic body was the root.
var generalCases = []generalCase{
	{"p11: a public generic type's method boxes a slice of its type parameter", map[string]string{
		"pub/pub.go": `package pub
import "fmt"
type Box[X any] struct{ xs []X }
func (b Box[X]) Show() string { return fmt.Sprint(b.xs) }
`,
	}, []string{}},
	{"p12: a public generic function boxes a slice of its type parameter", map[string]string{
		"pub/pub.go": `package pub
import "fmt"
func Show[X any](xs []X) string { return fmt.Sprint(xs) }
`,
	}, []string{}},
	{"n01: the two call an internal helper each", map[string]string{
		"pub/pub.go": `package pub
import ("fmt"; "example.com/m/internal/h")
func Map[T any](xs []T) string { h.Used(); return fmt.Sprint(xs) }
type Box[T any] struct{ v []T }
func (b Box[T]) Get() string { h.UsedByMethod(); return fmt.Sprint(b.v) }
`,
		"internal/h/h.go": `package h
func Used() {}
func UsedByMethod() {}
func Dead() {}
`,
	}, []string{"internal/h/h.go:4:6 Dead"}},
	// Impl is handed out and Boxed returned as an I; no other module can name or receive
	// a Hidden, so no instance Apply[Hidden] exists.
	{"n03: a constraint's method, called on the type argument", map[string]string{
		"pub/pub.go": `package pub
import "example.com/m/internal/k"
type I interface{ M() int }
func Apply[X I](x X) int { var a any = []X{x}; _ = a; return x.M() }
func NewImpl() k.Impl { return k.Impl{} }
func NewI() I { return k.Boxed{} }
`,
		"internal/k/k.go": `package k
func ViaImpl() {}
func ViaHidden() {}
func ViaBoxed() {}
type Impl struct{}
func (Impl) M() int { ViaImpl(); return 1 }
type Hidden struct{}
func (Hidden) M() int { ViaHidden(); return 2 }
type Boxed struct{}
func (Boxed) M() int { ViaBoxed(); return 3 }
`,
	}, []string{"internal/k/k.go:3:6 ViaHidden", "internal/k/k.go:8:15 Hidden.M"}},
	// Another module's pub.F(pub.T{}) compiles and calls Helper.
	{"n04a: a constraint with an unexported method", map[string]string{
		"pub/pub.go": `package pub
import "example.com/m/internal/k"
type C interface{ m() }
type T struct{}
func (T) m() { k.Helper() }
func F[X C](x X) { x.m() }
`,
		"internal/k/k.go": `package k
func Helper() {}
`,
	}, []string{}},
	// Another module's pub.G(pub.T{}) compiles and calls Helper, and nothing in this
	// module converts a T to a C.
	{"n04b: a plain interface with an unexported method, which the API accepts", map[string]string{
		"pub/pub.go": `package pub
import "example.com/m/internal/k"
type C interface{ m() }
type T struct{}
func (T) m() { k.Helper() }
func G(c C) { c.m() }
`,
		"internal/k/k.go": `package k
func Helper() {}
`,
	}, []string{}},
	// Another module's pub.Max([]pub.T{{}}) compiles and calls Helper: T has the method
	// less(T) bool that the constraint asks of pub.T.
	{"a constraint with an unexported method that names its own type parameter", map[string]string{
		"pub/pub.go": `package pub
import "example.com/m/internal/k"
type T struct{}
func (T) less(T) bool { k.Helper(); return false }
type U struct{}
func Max[X interface{ less(X) bool }](xs []X) bool { return xs[0].less(xs[0]) }
`,
		"internal/k/k.go": `package k
func Helper() {}
`,
	}, []string{}},
	// Another module's pub.G(pub.W[int]{}) compiles and calls Helper.
	{"a generic type that satisfies a plain interface with an unexported method", map[string]string{
		"pub/pub.go": `package pub
import "example.com/m/internal/k"
type C interface{ m() }
type W[X any] struct{ x X }
func (W[X]) m() { k.Helper() }
func G(c C) { c.m() }
`,
		"internal/k/k.go": `package k
func Helper() {}
`,
	}, []string{}},
	{"n13: a public generic type that only a dead function instantiates, with a type no other module can give", map[string]string{
		"pub/pub.go": `package pub
type I interface{ M() int }
type Gen[X I] struct{ x X }
func (g Gen[X]) Pick() int { return g.x.M() }
`,
		"internal/k/k.go": `package k
import "example.com/m/pub"
type Impl struct{}
func (Impl) M() int { return 3 }
func DeadUser() int { return pub.Gen[Impl]{}.Pick() }
`,
	}, []string{"internal/k/k.go:4:13 Impl.M", "internal/k/k.go:5:6 DeadUser"}},
	// The module instantiates F with T; another module's pub.F(pub.U{}) compiles and
	// calls ViaU.
	{"n17: a constraint with an unexported method, two types satisfying it", map[string]string{
		"main.go": `package main
import "example.com/m/pub"
func main() { pub.UseT() }
`,
		"pub/pub.go": `package pub
import "example.com/m/internal/k"
type C interface{ m() }
type T struct{}
func (T) m() { k.ViaT() }
type U struct{}
func (U) m() { k.ViaU() }
func F[X C](x X) { x.m() }
func UseT() { F(T{}) }
`,
		"internal/k/k.go": `package k
func ViaT() {}
func ViaU() {}
func Dead() {}
`,
	}, []string{"internal/k/k.go:4:6 Dead"}},
}

func TestGenericCodeIsRootedByItsGeneralInstance(t *testing.T) {
	t.Parallel()
	for _, c := range generalCases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := writeModule(t, c.files)
			if got := found(judge(t, dir), dir); !slices.Equal(got, c.want) {
				t.Errorf("found %q, want %q", got, c.want)
			}
		})
	}
}

// typeSetCases are the spike's probes of constraints with a type set or a core type: in
// each, every function but Dead is called by a generic body that boxes its type
// parameter, or by a method that the API hands out.
var typeSetCases = []generalCase{
	{"n05: a union of two terms", map[string]string{
		"pub/pub.go": `package pub
import ("fmt"; "example.com/m/internal/h")
func Sum[N ~int | ~string](xs []N) string { var z N; for _, x := range xs { z += x }; h.Used(); return fmt.Sprint(xs, z) }
`,
		"internal/h/h.go": `package h
func Used() {}
func Dead() {}
`,
	}, []string{"internal/h/h.go:3:6 Dead"}},
	{"n06: a core type that names another type parameter", map[string]string{
		"pub/pub.go": `package pub
import ("fmt"; "example.com/m/internal/h")
func Each[S ~[]E, E any](s S, f func(E)) string { for _, e := range s { f(e) }; h.Used(); return fmt.Sprint(s) }
type Set[M ~map[K]V, K comparable, V any] struct{ m M }
func (s Set[M, K, V]) Keys() string { h.UsedBySet(); var ks []K; for k := range s.m { ks = append(ks, k) }; return fmt.Sprint(ks) }
`,
		"internal/h/h.go": `package h
func Used() {}
func UsedBySet() {}
func Dead() {}
`,
	}, []string{"internal/h/h.go:4:6 Dead"}},
	{"n10: a pointer to another type parameter, with a method", map[string]string{
		"pub/pub.go": `package pub
import ("fmt"; "example.com/m/internal/h")
type Unmarshaler[T any] interface{ *T; Unmarshal(string) error }
func Decode[T any, PT Unmarshaler[T]](s string) (T, error) { var t T; err := PT(&t).Unmarshal(s); h.Used(); _ = fmt.Sprint([]T{t}); return t, err }
func Parse(s string) (*h.Cfg, error) { return nil, nil }
`,
		"internal/h/h.go": `package h
func Used() {}
func ViaCfg() {}
func Dead() {}
type Cfg struct{}
func (c *Cfg) Unmarshal(s string) error { ViaCfg(); return nil }
`,
	}, []string{"internal/h/h.go:4:6 Dead"}},
	{"n11: a constraint that names its own type parameter, and a term with a method", map[string]string{
		"pub/pub.go": `package pub
import ("fmt"; "example.com/m/internal/h")
func Max[T interface{ Less(T) bool }](xs []T) string { h.UsedByMax(); var m T; for _, x := range xs { if m.Less(x) { m = x } }; return fmt.Sprint(xs, m) }
func Show[T interface{ ~int; String() string }](x T) string { h.UsedByShow(); return x.String() + fmt.Sprint([]T{x}) }
type Level int
func (l Level) String() string { h.UsedByLevel(); return "" }
`,
		"internal/h/h.go": `package h
func UsedByMax() {}
func UsedByShow() {}
func UsedByLevel() {}
func Dead() {}
`,
	}, []string{"internal/h/h.go:5:6 Dead"}},
	{"n21: a generic constraint, a struct term and a map term", map[string]string{
		"pub/pub.go": `package pub
import ("fmt"; "example.com/m/internal/h")
type Ordered[T any] interface{ Less(T) bool }
func Max[T Ordered[T]](xs []T) string { h.UsedByMax(); return fmt.Sprint(xs) }
func Field[P interface{ ~struct{ F int } }](p P) string { h.UsedByField(); s := struct{ F int }(p); return fmt.Sprint(s.F, []P{p}) }
func Keys[M ~map[K]V, K comparable, V any](m M) string { h.UsedByKeys(); var ks []K; for k := range m { ks = append(ks, k) }; return fmt.Sprint(ks) }
`,
		"internal/h/h.go": `package h
func UsedByMax() {}
func UsedByField() {}
func UsedByKeys() {}
func Dead() {}
`,
	}, []string{"internal/h/h.go:5:6 Dead"}},
	{"n23: an intersection whose first term is not in it", map[string]string{
		"pub/pub.go": `package pub
import ("fmt"; "example.com/m/internal/h")
func Len[T interface{ ~int | ~string; ~string }](x T) int { h.Used(); for range x {}; return len(x) + len(fmt.Sprint([]T{x})) }
`,
		"internal/h/h.go": `package h
func Used() {}
func Dead() {}
`,
	}, []string{"internal/h/h.go:3:6 Dead"}},
}

// moreTypeSets holds the constraints that the spike's probes do not: a named constraint
// embedded beside a method, and a term that is a named type, or a pointer to one, beside
// a method that the type has.
var moreTypeSets = generalCase{"a named constraint embedded, and a named term with a method", map[string]string{
	"pub/pub.go": `package pub
import ("fmt"; "example.com/m/internal/h")
type Number interface{ ~int | ~float64 }
func Fmt[T interface{ Number; String() string }](x T) string { h.ByFmt(); return x.String() + fmt.Sprint([]T{x}) }
type Level int
func (Level) String() string { return "" }
func Named[T interface{ Level; String() string }](x T) string { h.ByNamed(); return fmt.Sprint([]T{x}) }
func Pointer[T interface{ *Level; String() string }](x T) string { h.ByPointer(); return fmt.Sprint([]T{x}) }
`,
	"internal/h/h.go": `package h
func ByFmt() {}
func ByNamed() {}
func ByPointer() {}
func Dead() {}
`,
}, []string{"internal/h/h.go:5:6 Dead"}}

func TestTheGeneralInstanceOfATypeSet(t *testing.T) {
	t.Parallel()
	for _, c := range append(typeSetCases, moreTypeSets) {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := writeModule(t, c.files)
			if got := found(judge(t, dir), dir); !slices.Equal(got, c.want) {
				t.Errorf("found %q, want %q", got, c.want)
			}
		})
	}
}

// unsatisfiable holds generic code whose second type parameter's constraint holds only
// []string once the first is given: the general instance gives the first the first term
// of its union, int, so that no argument of the second satisfies its constraint. Another
// module's pub.F[string, []string]() compiles. It holds such a function, such a type's
// method, and such a type that only implementers instantiates, as a type of the package of
// a sealed interface; and a function whose type parameters' core types name each other,
// which no caller can instantiate, and whose arguments are any.
var unsatisfiable = map[string]map[string]string{
	"a generic function": {"pub/pub.go": `package pub
func F[T ~int | ~string, U interface{ ~[]T; ~[]string }]() {}
`},
	"a generic type's method": {"pub/pub.go": `package pub
type G[T ~int | ~string, U interface{ ~[]T; ~[]string }] struct{}
func (G[T, U]) M() {}
`},
	"a generic type beside a sealed interface": {"pub/pub.go": `package pub
type C interface{ m() }
func G(c C) {}
type w[T ~int | ~string, U interface{ ~[]T; ~[]string }] struct{}
`},
	"a cycle of core types": {"pub/pub.go": `package pub
func F[A ~[]B, B ~[]A]() {}
`},
}

func TestAGeneralInstanceThatDoesNotSatisfyItsConstraintExitsOne(t *testing.T) {
	t.Parallel()
	for name, files := range unsatisfiable {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var stdout, stderr bytes.Buffer
			code := run(writeModule(t, files), targetEnv(), []string{"-root=example.com/m", "./..."}, &stdout, &stderr)
			if code != 1 {
				t.Errorf("exit %d, want 1; standard error:\n%s", code, stderr.String())
			}
			if stdout.Len() != 0 {
				t.Errorf("standard output %q, want nothing", stdout.String())
			}
			for _, want := range []string{"deadexport: ", "no general instance of example.com/m/pub.", "satisfy"} {
				if !strings.Contains(stderr.String(), want) {
					t.Errorf("standard error %q does not hold %q", stderr.String(), want)
				}
			}
		})
	}
}

// guarded holds a generic function F, and G, whose body calls F with G's own type
// parameter: an instance of F whose type argument is a type parameter.
var guarded = map[string]string{
	"internal/g/g.go": `package g
func F[T any]() {}
func G[T any]() { F[T]() }
func H() { G[int]() }
`,
}

// loaded loads files as a module of its own, as run does, and gives the analysis.
func loaded(t *testing.T, files map[string]string) *analysis {
	t.Helper()
	a, err := load(writeModule(t, files), targetEnv(), "", "example.com/m", nil, []string{"./..."})
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// funcIn gives the SSA function of the function name declares in the package at path.
func funcIn(t *testing.T, a *analysis, path, name string) *ssa.Function {
	t.Helper()
	for _, p := range a.prog.AllPackages() {
		if p.Pkg.Path() == path {
			if f := p.Func(name); f != nil {
				return f
			}
		}
	}
	t.Fatalf("no function %s in %s", name, path)
	return nil
}

func TestTheGuardRefusesARootThatIsNotBuilt(t *testing.T) {
	t.Parallel()
	a := loaded(t, guarded)
	f := funcIn(t, a, "example.com/m/internal/g", "F")
	g := funcIn(t, a, "example.com/m/internal/g", "G")
	h := funcIn(t, a, "example.com/m/internal/g", "H")
	// The callee of G's call is F[T], an instance whose type argument is G's T.
	var fOfT *ssa.Function
	for _, b := range g.Blocks {
		for _, instr := range b.Instrs {
			if call, ok := instr.(*ssa.Call); ok {
				fOfT = call.Call.StaticCallee()
			}
		}
	}
	if fOfT == nil || len(fOfT.TypeArgs()) != 1 {
		t.Fatalf("G calls %v, want an instance of F", fOfT)
	}
	if _, ok := fOfT.TypeArgs()[0].(*types.TypeParam); !ok {
		t.Fatalf("F's instance in G has the type argument %v, want G's T", fOfT.TypeArgs()[0])
	}
	if err := built([]*ssa.Function{h}); err != nil {
		t.Errorf("a plain function: %v, want no error", err)
	}
	for _, c := range []struct {
		root *ssa.Function
		want string
	}{
		{f, "generic body"},
		{fOfT, "type parameter"},
	} {
		err := built([]*ssa.Function{h, c.root})
		if err == nil || !strings.Contains(err.Error(), c.want) || !strings.Contains(err.Error(), "F") {
			t.Errorf("%v: %v, want an error naming F that holds %q", c.root, err, c.want)
		}
	}
}

func TestASyntheticFileThatDoesNotParseOrCheckFailsClosed(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ expr, want string }{
		{"(", "deadexport-generic.go"},
		{"undefined", "no general instance of the test's expression: undefined: undefined"},
	} {
		g := newGeneral(loaded(t, guarded))
		g.exprs = append(g.exprs, rooted{expr: c.expr, of: "the test's expression"})
		_, err := g.roots()
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: %v, want an error that holds %q", c.expr, err, c.want)
		}
	}
}

// substituted holds a generic function whose parameters are each kind of type that subst
// replaces a type parameter in, and one, k, that holds none.
const substituted = `package p
type G[T any] struct{ t T }
type A[T any] = []T
func F[T comparable](a *T, b []T, c [2]T, d chan T, e map[T]T, f func(T) T, g struct{ F T "t" },
	h interface{ M(T) T }, i G[T], j A[T], k int) {}
func U[T comparable, V interface{ ~[]T | ~map[T]T }]() {}
`

func TestSubstReplacesEachTypeParameter(t *testing.T) {
	t.Parallel()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", substituted, 0)
	if err != nil {
		t.Fatal(err)
	}
	p, err := new(types.Config).Check("p", fset, []*ast.File{file}, nil)
	if err != nil {
		t.Fatal(err)
	}
	f, _ := p.Scope().Lookup("F").Type().(*types.Signature)
	u, _ := p.Scope().Lookup("U").Type().(*types.Signature)
	s := subst{args: map[*types.TypeParam]types.Type{f.TypeParams().At(0): types.Typ[types.Int]}, ctxt: types.NewContext()}
	want := []string{
		"*int", "[]int", "[2]int", "chan int", "map[int]int", "func(int) int", `struct{F int "t"}`,
		"interface{M(int) int}", "p.G[int]", "[]int", "int",
	}
	for i, w := range want {
		param := f.Params().At(i).Type()
		if got := types.TypeString(s.typ(param), nil); got != w {
			t.Errorf("%s: %s, want %s", param, got, w)
		}
	}
	if k := f.Params().At(len(want) - 1).Type(); s.typ(k) != k {
		t.Errorf("int is not given as it is")
	}
	// U's T has no argument in s, so it stays.
	if got, want := types.TypeString(s.typ(u.TypeParams().At(1).Constraint()), nil), "interface{~[]T | ~map[T]T}"; got != want {
		t.Errorf("U's constraint: %s, want %s", got, want)
	}
	s.args[u.TypeParams().At(0)] = types.Typ[types.String]
	if got, want := types.TypeString(s.typ(u.TypeParams().At(1).Constraint().Underlying()), nil), "interface{~[]string | ~map[string]string}"; got != want {
		t.Errorf("U's constraint: %s, want %s", got, want)
	}
}
