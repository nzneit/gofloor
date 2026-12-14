// Package h holds the internal code of the fixture whose methods with type parameters convert
// their type parameters to interfaces.
package h

import "fmt"

// ByGet is called only by lib.Client's Get.
func ByGet() {}

// ByPick is called only by lib.Gen's Pick.
func ByPick() {}

// ByMap is called only by Box's Map.
func ByMap() {}

// ByEach is called only by Sub's Each.
func ByEach() {}

// Dead is called by nothing.
func Dead() {}

// Box is handed out by lib.NewBox.
type Box struct{}

// Map converts a slice of its type parameter to an interface; only another module calls it.
func (b *Box) Map[T any](v T) string { ByMap(); return fmt.Sprint([]T{v}) }

// Sub is a generic type whose method's constraint names Sub's type parameter.
type Sub[T any] struct{ t T }

// Each converts its argument and a slice of it to interfaces; only another module calls it,
// promoted to Outer.
func (s Sub[T]) Each[U interface{ ~[]T }](u U) string { ByEach(); return fmt.Sprint(u, []U{u}) }

// Outer is handed out by lib.NewOuter and embeds a Sub[string].
type Outer struct{ Sub[string] }
