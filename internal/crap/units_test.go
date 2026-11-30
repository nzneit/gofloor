package crap

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"testing"
)

// parse gives the file set and the syntax tree of src parsed as p.go with
// comments, failing the test on an error.
func parse(t *testing.T, src string) (*token.FileSet, *ast.File) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return fset, f
}

// TestBranches: gocyclo v0.6.0's count of each construct of 4.2 and of a literal in a declaration.
func TestBranches(t *testing.T) {
	for _, c := range []struct {
		src  string
		want int
	}{
		{"func f(a bool) { if a { return } }", 2},
		{"func f(a, b bool) { if a { return } else if b { return } }", 3},
		{"func f() { for i := 0; i < 3; i++ { } }", 2},
		{"func f(s []int) { for range s { } }", 2},
		{"func f(x int) { switch x { case 1: case 2: case 3: default: } }", 4},
		{"func f(x any) { switch x.(type) { case int: case string: } }", 3},
		{"func f(x int) { switch x { case 1, 2, 3: case 4, 5: default: } }", 3},
		{"func f(x any) { switch x.(type) { case int, string: case bool: default: } }", 3},
		{"func f(a, b chan int) { select { case <-a: case <-b: default: } }", 3},
		{"func f(a, b, c bool) bool { return a && b || c }", 3},
		{"func f(a, b bool) func() { if a { return nil }; if b { return nil }; return func() { if a { }; if b { } } }", 5},
	} {
		_, f := parse(t, "package p\n\n"+c.src+"\n")
		if got := branches(f.Decls[0]); got != c.want {
			t.Errorf("branches of %q = %d, want %d", c.src, got, c.want)
		}
	}
}

// TestUnitsOf: the units of 4.1 in source order, their names (5.2), places and spans.
func TestUnitsOf(t *testing.T) {
	// The source is cut in two literals before w's result type only so that the lint row
	// dupword does not read its two func() as a repeated word.
	fset, f := parse(t, `package p

import "unsafe"

func F() {}
func (t *T) M(x int) int { if x > 0 { return x }; return 0 }
func Asm(x int) int
func _() { if true {} }
func (t *T) _() {}
var v = func() int { return 1 }
var w = func() `+`func() {
	return func() {}
}
const c = unsafe.Sizeof(func() int { return 2 })
type A [unsafe.Sizeof(func() {})]byte
`)
	want := []unit{
		{"F", position{5, 6}, position{5, 1}, position{5, 11}, 1},
		{"M", position{6, 13}, position{6, 1}, position{6, 60}, 2},
		{"function literal", position{10, 9}, position{10, 9}, position{10, 31}, 1},
		{"function literal", position{11, 9}, position{11, 9}, position{13, 1}, 1},
		{"function literal", position{14, 25}, position{14, 25}, position{14, 47}, 1},
		{"function literal", position{15, 23}, position{15, 23}, position{15, 31}, 1},
	}
	if got := unitsOf(fset, f); !slices.Equal(got, want) {
		t.Errorf("units:\n got %+v\nwant %+v", got, want)
	}
}

// TestUnitsOfAGenericType (Review Focus 5): one unit, printed without its receiver, at its name.
func TestUnitsOfAGenericType(t *testing.T) {
	fset, f := parse(t, "package p\n\nfunc (s *Set[T]) Add(v T) bool {\n\tif s == nil { return false }\n\tif s.m[v] { return false }\n"+
		"\tif s.m == nil { s.m = map[any]bool{} }\n\ts.m[v] = true\n\treturn true\n}\n")
	if got := unitsOf(fset, f); !slices.Equal(got, []unit{{"Add", position{3, 18}, position{3, 1}, position{9, 1}, 4}}) {
		t.Errorf("units %+v", got)
	}
}
