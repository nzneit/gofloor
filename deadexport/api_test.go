package main

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"
)

// lib is trial 1's library: its API reaches internal/greet by a plain call, a method of
// an exported type, a generic function, a value returned as an interface, a concrete type
// returned and a callback; Dead and Impl2.Method, whose type the API only accepts, are
// reached by none of them.
var lib = map[string]string{
	"lib/lib.go": `package lib
import ("io"; "example.com/m/internal/greet")
func Hello() { greet.Farewell() }
func Tested() { greet.ForTested() }
func NewReader() io.Reader { return &greet.Impl{} }
func NewImpl() *greet.Impl { return nil }
type Client struct{}
func (c *Client) Do() { greet.ForClient() }
func Map[T any](xs []T) []T { greet.ForGeneric(); return xs }
func Take(i *greet.Impl2) {}
func Each(f func(*greet.Item)) { f(greet.NewItem()) }
`,
	"lib/lib_test.go": `package lib
import "testing"
func TestTested(t *testing.T) { Tested() }
`,
	"internal/greet/greet.go": `package greet
func Farewell() {}
func ForTested() {}
func ForClient() {}
func ForGeneric() {}
func Dead() {}
type Impl struct{}
func (i *Impl) Read(p []byte) (int, error) { return 0, nil }
func (i *Impl) Extra() {}
type Impl2 struct{}
func (i *Impl2) Method() {}
type Item struct{}
func NewItem() *Item { return nil }
func (i *Item) Name() {}
`,
}

// paths is the judge's module of T1 to T3: a public package that hands out internal types
// by an exported constant, by iter.Seq[greet.Item] and by *atomic.Pointer[greet.Cfg].
var paths = map[string]string{
	"lib/lib.go": `package lib
import ("iter"; "sync/atomic"; "example.com/m/internal/greet")
const Default greet.Mode = 1
type Public struct{ greet.Base }
func All() iter.Seq[greet.Item] { return nil }
func Current() *atomic.Pointer[greet.Cfg] { return nil }
func Use() { greet.Use() }
`,
	"internal/greet/greet.go": `package greet
type Item struct{}
type Mode int
type Base struct{}
type Cfg struct{}
type hidden struct{}
func (Item) Name() {}
func (Mode) String() string { return "" }
func (Base) Describe() {}
func (*Cfg) Value() {}
func (hidden) Orphan() {}
func Use() { var h hidden; _ = h }
func Dead() {}
`,
}

// kinds holds each path of item 3's closed list, and two types that no path hands out:
// one in an unexported field and one the API only accepts.
var kinds = map[string]string{
	"lib/lib.go": `package lib
import "example.com/m/internal/k"
type Alias = k.ByAlias
type Box[T any] struct{}
type S struct { F k.ByField; g k.Unexported }
const Const k.ByConst = 1
var Var k.ByVar
func (Box[T]) Get() { k.ForBox() }
func Ptr() *k.ByPtr { return nil }
func Slice() []k.BySlice { return nil }
func Array() (a [1]k.ByArray) { return a }
func Map() map[k.ByKey]k.ByElem { return nil }
func Chan() chan k.ByChan { return nil }
func Callback(f func(k.ByCallback)) {}
func Result() interface{ M() k.ByResult } { return nil }
func Supply(i interface{ M(k.BySupplied) }) {}
func Gen[T k.ByConstraint | int](v T) T { return v }
func Accept(k.Accepted) {}
func Instance() k.ByInstance[int] { return k.ByInstance[int]{} }
type Handler func(k.ByHandler)
func Register(h Handler) {}
`,
	"internal/k/k.go": `package k
type ByAlias struct{}; func (ByAlias) Get() {}
type ByField struct{}; func (ByField) Get() {}
type Unexported struct{}; func (Unexported) Get() {}
type ByConst int; func (ByConst) Get() {}
type ByVar struct{}; func (ByVar) Get() {}
type ByPtr struct{}; func (ByPtr) Get() {}
type BySlice struct{}; func (BySlice) Get() {}
type ByArray struct{}; func (ByArray) Get() {}
type ByKey struct{}; func (ByKey) Get() {}
type ByElem struct{}; func (ByElem) Get() {}
type ByChan struct{}; func (ByChan) Get() {}
type ByCallback struct{}; func (ByCallback) Get() {}
type ByResult struct{}; func (ByResult) Get() {}
type BySupplied struct{}; func (BySupplied) Get() {}
type ByConstraint struct{}; func (ByConstraint) Get() {}
type Accepted struct{}; func (Accepted) Get() {}
type ByInstance[T any] struct{}; func (ByInstance[T]) Get() {}
type ByHandler struct{}; func (ByHandler) Get() {}
func ForBox() {}
`,
}

// nested is trial 2's root module: Helper is called only by a nested module, which
// imports internal/shared.
var nested = map[string]string{
	"main.go": `package main
import "example.com/m/internal/used"
func main() { used.F() }
`,
	"internal/used/used.go": `package used
func F() {}
`,
	"internal/shared/shared.go": `package shared
import "example.com/m/internal/deep"
func Helper() { deep.Used() }
`,
	"internal/deep/deep.go": `package deep
func Used() {}
`,
}

// noexport has one public package with no exported function.
var noexport = map[string]string{
	"lib/lib.go": "package lib\n",
	"internal/a/a.go": `package a
func Dead() {}
`,
}

// fill holds the review's hand-out paths (F3; T10): a *Report and an Event that the
// caller supplies for the API to fill, and the module's own Handle[T] that a generic
// function reads, each holding an internal type.
var fill = map[string]string{
	"lib/lib.go": `package lib
import "example.com/m/internal/k"
type Report struct{ Level k.ByOutParam; k.Base }
func Fill(r *Report) {}
type Event struct{ Item k.ByChanParam }
func Watch(ch chan<- Event) {}
type Handle[T any] struct{ v T }
func Value[T any](h Handle[T]) T { return h.v }
func Level() Handle[k.ByOwnGeneric] { return Handle[k.ByOwnGeneric]{} }
`,
	"internal/k/k.go": `package k
type ByOutParam struct{}
func (ByOutParam) Get() {}
type ByChanParam struct{}
func (ByChanParam) Get() {}
type ByOwnGeneric struct{}
func (ByOwnGeneric) Get() {}
func Dead() {}
type Base struct{ Deep ByPromoted }
type ByPromoted struct{}
func (ByPromoted) Get() {}
`,
}

// instances holds the review's F5 (T10): an internal generic type that a generic function
// returns with the caller's type arguments, and a generic alias of one.
var instances = map[string]string{
	"lib/lib.go": `package lib
import "example.com/m/internal/k"
type Set[T comparable] = k.Set[T]
func NewCache[K comparable, V any]() *k.Cache[K, V] { return &k.Cache[K, V]{} }
`,
	"internal/k/k.go": `package k
type Set[T comparable] map[T]struct{}
func (s Set[T]) Has(v T) bool { _, ok := s[v]; return ok }
type Cache[K comparable, V any] struct{ m map[K]V }
func (c *Cache[K, V]) Get(k K) (V, bool) { v, ok := c.m[k]; return v, ok }
`,
}

func TestTheLibraryOfTrialOne(t *testing.T) {
	t.Parallel()
	libBare := maps.Clone(lib)
	delete(libBare, "lib/lib_test.go")
	// Impl2.Method is the method of a type the API only accepts: the narrow form (D4).
	want := []string{"internal/greet/greet.go:6:6 Dead", "internal/greet/greet.go:11:17 Impl2.Method"}
	for name, files := range map[string]map[string]string{"lib": lib, "libBare, with no test and no program": libBare} {
		dir := writeModule(t, files)
		if got := found(judge(t, dir), dir); !slices.Equal(got, want) {
			t.Errorf("%s: found %q, want %q", name, got, want)
		}
	}
}

func TestTheHandOutPathsOfTheJudge(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, paths)
	want := []string{"internal/greet/greet.go:11:15 hidden.Orphan", "internal/greet/greet.go:13:6 Dead"}
	if got := found(judge(t, dir), dir); !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
}

func TestEachPathOfTheClosedList(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, kinds)
	// ForBox lives, so the methods of an exported generic type are roots.
	want := []string{"internal/k/k.go:4:45 Unexported.Get", "internal/k/k.go:17:41 Accepted.Get"}
	if got := found(judge(t, dir), dir); !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
}

func TestAnInternalPackageAnotherModuleImports(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, nested)
	want := []string{"internal/deep/deep.go:2:6 Used", "internal/shared/shared.go:3:6 Helper"}
	if got := found(judge(t, dir), dir); !slices.Equal(got, want) {
		t.Errorf("without -api: found %q, want %q", got, want)
	}
	d := judge(t, dir, "-api=example.com/m/internal/shared")
	if got := found(d, dir); len(got) != 0 {
		t.Errorf("with -api: found %q, want none", got)
	}
	wantJudged := []position{
		{File: filepath.Join(dir, "internal", "deep", "deep.go"), Line: 2, Col: 6},
		{File: filepath.Join(dir, "internal", "used", "used.go"), Line: 2, Col: 6},
	}
	if !slices.Equal(d.Judged, wantJudged) {
		t.Errorf("with -api: judged %v, want %v", d.Judged, wantJudged)
	}
}

func TestAPublicPackageWithNoExportedFunctionIsARoot(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, noexport)
	d := judge(t, dir)
	if d.Roots <= 0 {
		t.Errorf("roots %d, want some: the package's init", d.Roots)
	}
	if got, want := found(d, dir), []string{"internal/a/a.go:2:6 Dead"}; !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
}

func TestTheHandOutPathsOfTheReview(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, fill)
	// Each Get lives: through an exported type name that holds its type, through a field
	// that Report promotes from k.Base, and through a type argument of the module's own
	// Handle (D4 as amended).
	if got, want := found(judge(t, dir), dir), []string{"internal/k/k.go:8:6 Dead"}; !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
}

func TestInstancesOfAnInternalGenericType(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, instances)
	d := judge(t, dir)
	// Set.Has and Cache.Get live through the generic type's origin.
	if got := found(d, dir); len(got) != 0 {
		t.Errorf("found %q, want none", got)
	}
	if len(d.Judged) != 2 {
		t.Errorf("judged %v, want 2", d.Judged)
	}
}

// hook holds an exported variable of a function type: the caller may set it, and the
// module calls it with a k.X.
var hook = map[string]string{
	"lib/lib.go": `package lib
import "example.com/m/internal/k"
var Hook func(k.X)
func Fire() { if Hook != nil { Hook(k.X{}) } }
`,
	"internal/k/k.go": `package k
type X struct{}
func (X) Get() {}
func Dead() {}
`,
}

// options holds an exported field of a function type in a struct the API hands out by
// pointer: the caller may set it, and the module calls it with a k.Ev.
var options = map[string]string{
	"lib/lib.go": `package lib
import "example.com/m/internal/k"
type Options struct{ OnEvent func(k.Ev) }
var opts Options
func Default() *Options { return &opts }
func Fire() { if opts.OnEvent != nil { opts.OnEvent(k.Ev{}) } }
`,
	"internal/k/k.go": `package k
type Ev struct{}
func (Ev) Get() {}
func Dead() {}
`,
}

func TestAFunctionTheCallerStoresInAnExportedVariable(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, hook)
	// X.Get lives: the caller's function is given each k.X the module passes to Hook.
	if got, want := found(judge(t, dir), dir), []string{"internal/k/k.go:4:6 Dead"}; !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
}

func TestAFunctionTheCallerStoresInAnExportedField(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, options)
	// Ev.Get lives: the caller can set OnEvent of the Options that Default hands out.
	if got, want := found(judge(t, dir), dir), []string{"internal/k/k.go:4:6 Dead"}; !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
}
