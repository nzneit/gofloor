package main

import (
	"slices"
	"testing"
)

// links holds what only //go:linkname and assembly name: Pushed by the push form,
// target.Pulled by the pull-only form, Helper by ·Name(SB) and other.Other by
// path·Name(SB), in an amd64 assembly file, which the load lists among the package's
// other files on every host, since its environment has GOARCH=amd64.
var links = map[string]string{
	"main.go": `package main
import ("example.com/m/internal/asm"; "example.com/m/internal/pull"; _ "example.com/m/internal/push")
func main() { _ = asm.Asm() + pull.Call() }
`,
	"internal/push/push.go": `package push
import _ "unsafe"
//go:linkname Pushed example.com/m/internal/pull.pushed
func Pushed() int { return 1 }
`,
	"internal/pull/pull.go": `package pull
import (_ "unsafe"; _ "example.com/m/internal/target")
//go:linkname pulled example.com/m/internal/target.Pulled
func pulled() int
func pushed() int
func Call() int { return pulled() + pushed() }
`,
	"internal/pull/empty.s": "",
	"internal/target/target.go": `package target
func Pulled() int { return 2 }
`,
	"internal/asm/asm.go": `package asm
import _ "example.com/m/internal/other"
func Asm() int
func Helper() {}
`,
	"internal/other/other.go": `package other
func Other() {}
`,
	"internal/asm/asm_amd64.s": "#include \"textflag.h\"\n" +
		"TEXT ·Asm(SB), $8-8\n" +
		"\tCALL ·Helper(SB)\n" +
		"\tCALL example.com∕m∕internal∕other·Other(SB)\n" +
		"\tMOVQ $0, ret+0(FP)\n" +
		"\tRET\n",
}

func TestWhatLinknameAndAssemblyName(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, links)
	d := judge(t, dir)
	if got := found(d, dir); !slices.Equal(got, []string{}) {
		t.Errorf("found %q, want nothing", got)
	}
	if d.Roots == 0 {
		t.Error("no root, want some")
	}
}

// inTest holds a push-form directive that only the package's test file holds: Pushed, an
// exported function of that file, is named by nothing else.
var inTest = map[string]string{
	"internal/t/t.go": `package t
func pushed() int
`,
	"internal/t/empty.s": "",
	"internal/t/t_test.go": `package t
import _ "unsafe"
//go:linkname Pushed example.com/m/internal/t.pushed
func Pushed() int { return 1 }
`,
}

func TestALinknameInATestFileIsRead(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, inTest)
	if got := found(judge(t, dir), dir); !slices.Equal(got, []string{}) {
		t.Errorf("found %q, want nothing", got)
	}
}

// notFunctions holds an assembly file that names only variables, as ·Name(SB) and as
// path·Name(SB), beside a program that calls data.Used and not data.Unused.
var notFunctions = map[string]string{
	"main.go": `package main
import "example.com/m/internal/data"
func main() { data.Used() }
`,
	"internal/data/data.go": `package data
var table, mask uint64
func Used() {}
func Unused() {}
`,
	"internal/data/data.s": "#include \"textflag.h\"\n" +
		"DATA ·table+0(SB)/8, $1\n" +
		"GLOBL ·table(SB), RODATA, $8\n" +
		"DATA example.com∕m∕internal∕data·mask+0(SB)/8, $2\n" +
		"GLOBL example.com∕m∕internal∕data·mask(SB), RODATA, $8\n",
}

func TestAnAssemblyNameThatIsNoFunctionRootsNothing(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, notFunctions)
	d := judge(t, dir)
	want := []string{"internal/data/data.go:4:6 Unused"}
	if got := found(d, dir); !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
	// main's init and main alone: neither variable is a root.
	if d.Roots != 2 {
		t.Errorf("%d roots, want 2", d.Roots)
	}
}

// methods holds a module of its own whose main pulls two methods of internal/b by
// //go:linkname: Bump, on *T, as b.(*T).Bump, and Get, on T, as b.T.Get. Nothing else
// calls either. The module's path holds a dot, as example.com does.
var methods = map[string]string{
	"go.mod": "module example.com/lm\n\ngo 1.26.0\n",
	"main.go": `package main
import (_ "unsafe"; "example.com/lm/internal/b")
//go:linkname bump example.com/lm/internal/b.(*T).Bump
func bump(*b.T) int
//go:linkname get example.com/lm/internal/b.T.Get
func get(b.T) int
func main() { println(bump(&b.T{}) + get(b.T{})) }
`,
	"empty.s": "",
	"internal/b/b.go": `package b
type T struct{}
func (*T) Bump() int { return 1 }
func (T) Get() int { return 2 }
`,
}

func TestALinknameTargetThatNamesAMethodRootsIt(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, methods)
	if got := found(judge(t, dir, "-root=example.com/lm"), dir); !slices.Equal(got, []string{}) {
		t.Errorf("found %q, want nothing", got)
	}
}

// promoted holds a module of its own whose main pulls two methods that T promotes from
// embedded instances of generic types by //go:linkname: Pick, on Gen[Impl], as b.T.Pick,
// and Ptr, on *Box[int], as b.(*T).Ptr. Main calls both. Pick calls a method of its type
// parameter's constraint, which only the instance resolves to Impl.M; Ptr converts a
// slice of its type parameter to an interface, which makes rta.Analyze panic when it
// walks the generic function. Ptr's type argument is not Impl, so that its instance does
// not make Impl a runtime type, which would reach Impl.M whatever roots Pick.
var promoted = map[string]string{
	"go.mod": "module example.com/lm\n\ngo 1.26.0\n",
	"main.go": `package main
import (_ "unsafe"; "example.com/lm/internal/b")
//go:linkname pick example.com/lm/internal/b.T.Pick
func pick(b.T) int
//go:linkname ptr example.com/lm/internal/b.(*T).Ptr
func ptr(*b.T) int
func main() { println(pick(b.T{}) + ptr(&b.T{})) }
`,
	"empty.s": "",
	"internal/b/b.go": `package b
type I interface{ M() int }
type Impl struct{}
func (Impl) M() int { return 3 }
type Gen[X I] struct{ x X }
func (g Gen[X]) Pick() int { return g.x.M() }
type Box[X any] struct{ xs []X }
func (g *Box[X]) Ptr() int { var a any = g.xs; _ = a; return 2 }
type T struct{ Gen[Impl]; Box[int] }
`,
}

func TestALinknameTargetThatNamesAMethodPromotedFromAGenericInstanceRootsTheInstance(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, promoted)
	if got := found(judge(t, dir, "-root=example.com/lm"), dir); !slices.Equal(got, []string{}) {
		t.Errorf("found %q, want nothing", got)
	}
}

// nowhere holds //go:linkname targets that look like methods of internal/b but name none:
// a type b lacks, a value form of a pointer method, a (*T without its ")", a variable,
// an interface's method and a method T lacks. Nothing calls T's two methods.
var nowhere = map[string]string{
	"main.go": `package main
import (_ "unsafe"; "example.com/m/internal/b")
//go:linkname noType example.com/m/internal/b.(*U).Bump
func noType()
//go:linkname valueForm example.com/m/internal/b.T.Bump
func valueForm()
//go:linkname unclosed example.com/m/internal/b.(*T.Bump
func unclosed()
//go:linkname variable example.com/m/internal/b.V.Bump
func variable()
//go:linkname abstract example.com/m/internal/b.I.Bump
func abstract()
//go:linkname noMethod example.com/m/internal/b.(*T).Nope
func noMethod()
func main() { var i b.I; _, _ = i, b.V }
`,
	"empty.s": "",
	"internal/b/b.go": `package b
type T struct{}
func (*T) Bump() int { return 1 }
func (T) Get() int { return 2 }
type I interface{ Bump() int }
var V = &T{}
`,
}

func TestALinknameTargetThatNamesNoMethodRootsNothing(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, nowhere)
	d := judge(t, dir)
	want := []string{"internal/b/b.go:3:11 T.Bump", "internal/b/b.go:4:10 T.Get"}
	if got := found(d, dir); !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
}

// unlinked holds two //go:linkname pulls of generic code that nothing calls, each in a
// module of its own: of Gen.Pick, a method of a generic type (p14), and of T.Pick, Gen's
// Pick promoted into the generic type T (p13). Pick converts a slice of its type
// parameter to an interface. A pull of generic code that a program calls does not link,
// so neither pull is evidence of a call.
var unlinked = []string{"b.Gen.Pick", "b.T.Pick"}

func TestALinknameTargetThatNamesGenericCodeRootsNothing(t *testing.T) {
	t.Parallel()
	for _, target := range unlinked {
		t.Run(target, func(t *testing.T) {
			t.Parallel()
			dir := writeModule(t, map[string]string{
				"main.go": `package main
import (_ "unsafe"; _ "example.com/m/internal/b")
//go:linkname pick example.com/m/internal/` + target + `
func pick()
func main() {}
`,
				"empty.s": "",
				"internal/b/b.go": `package b
type Gen[X any] struct{ xs []X }
func (g Gen[X]) Pick() int { var a any = g.xs; _ = a; return 1 }
type T[X any] struct{ Gen[X] }
`,
			})
			want := []string{"internal/b/b.go:3:17 Gen.Pick"}
			if got := found(judge(t, dir), dir); !slices.Equal(got, want) {
				t.Errorf("found %q, want %q", got, want)
			}
		})
	}
}

// genericFuncs holds a //go:linkname pull and an assembly call of a generic function,
// neither of which a program uses: a generic function has no symbol of its own (n14, n15).
var genericFuncs = map[string]map[string]string{
	"n14: a pull": {
		"main.go": `package main
import (_ "unsafe"; _ "example.com/m/internal/b")
//go:linkname show example.com/m/internal/b.Show
func show()
func main() {}
`,
		"empty.s": "",
		"internal/b/b.go": `package b
func Show[X any](xs []X) int { var a any = xs; _ = a; return 1 }
`,
	},
	"n15: an assembly call": {
		"main.go": `package main
import _ "example.com/m/internal/b"
func main() {}
`,
		"internal/b/b.go": `package b
func Show[X any](xs []X) int { var a any = xs; _ = a; return 1 }
func Asm()
`,
		"internal/b/b_amd64.s": "#include \"textflag.h\"\nTEXT ·Asm(SB),NOSPLIT,$0-0\n\tCALL ·Show(SB)\n\tRET\n",
	},
}

func TestALinknameOrAssemblyNameOfAGenericFunctionRootsNothing(t *testing.T) {
	t.Parallel()
	for name, files := range genericFuncs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := writeModule(t, files)
			want := []string{"internal/b/b.go:2:6 Show"}
			if got := found(judge(t, dir), dir); !slices.Equal(got, want) {
				t.Errorf("found %q, want %q", got, want)
			}
		})
	}
}
