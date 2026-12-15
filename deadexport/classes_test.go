package main

import (
	"slices"
	"testing"
)

// classes holds section 4.5's classes where the program decides them (trial 8): a method
// needed for an interface, its type converted in live code (T.M), only in a dead
// function (T2.M) and only by var _ I = T3{} (T3.M); a method called through
// reflect.Value.MethodByName, a function through reflect.Value.Call, and a method of a
// type used only through an interface.
var classes = map[string]string{
	"main.go": `package main
import ("example.com/m/internal/iface"; "example.com/m/internal/refl"; "example.com/m/internal/via")
func main() { iface.Keep(iface.T{}); _ = refl.ByName() + refl.ByCall() + via.Use() }
`,
	"internal/iface/iface.go": `package iface
type I interface{ M() }
type T struct{}
type T2 struct{}
type T3 struct{}
func (T) M() {}
func (T2) M() {}
func (T3) M() {}
var _ I = T3{}
var kept I
func Keep(i I) { kept = i }
func deadKeep() { Keep(T2{}) }
`,
	"internal/refl/refl.go": `package refl
import "reflect"
type T struct{}
func (T) Hello() string { return "" }
func Fn() string { return "" }
func ByName() string { return reflect.ValueOf(T{}).MethodByName("Hello").Call(nil)[0].String() }
func ByCall() string { return reflect.ValueOf(Fn).Call(nil)[0].String() }
`,
	"internal/via/via.go": `package via
type I interface{ M() }
type V struct{}
func (V) M() {}
func Use() string { var i I = V{}; i.M(); return "" }
`,
}

func TestTheClassesOfSectionFourFive(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, classes)
	want := []string{"internal/iface/iface.go:7:11 T2.M", "internal/iface/iface.go:8:11 T3.M"}
	if got := found(judge(t, dir), dir); !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
}
