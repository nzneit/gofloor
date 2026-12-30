// Package box holds a method with type parameters, which Go 1.27 adds.
package box

// Box holds a number.
type Box struct{ N int }

// Map gives f of the number, as a T.
func (b Box) Map[T any](f func(int) T) T { return f(b.N) }
