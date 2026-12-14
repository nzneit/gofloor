// Package b holds the generic code that cmd/app's //go:linkname directives name.
package b

// Gen is a generic type whose method converts a slice of its type parameter to an interface.
type Gen[X any] struct{ xs []X }

// Pick is named by two //go:linkname directives that pull it, and called by nothing.
func (g Gen[X]) Pick() int { var a any = g.xs; _ = a; return 1 }

// T promotes Pick from an embedded Gen.
type T[X any] struct{ Gen[X] }
