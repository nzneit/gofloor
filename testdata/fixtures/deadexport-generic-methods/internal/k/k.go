// Package k holds the internal code of the fixture with methods that have type parameters.
package k

// OnlyByGet is called only by lib's Client.Get, a method with type parameters.
func OnlyByGet() {}

// Box is handed out by lib.New.
type Box struct{}

// Map is a method with type parameters that only another module calls.
func (b *Box) Map[T any](v T) T { return v }

// Shown is converted to an interface by the program.
type Shown struct{}

// Never is a method with type parameters that nothing calls.
func (Shown) Never[T any](v T) T { return v }

// Dead is called by nothing.
func Dead() {}

// Gen is a generic type with a method that has type parameters.
type Gen[T any] struct{}

// Pick is a method with type parameters that Outer promotes; only another module calls it.
func (Gen[T]) Pick[U any](u U) U { return u }

// Outer is handed out by lib.Wrap and embeds a Gen[int].
type Outer struct{ Gen[int] }
