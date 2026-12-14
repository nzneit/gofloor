// Package lib is the API of the fixture whose generic code is rooted by its general instance.
package lib

import (
	"fmt"

	"example.com/genericroots/internal/k"
)

// Map converts a slice of its type parameter to an interface, and is the only caller of k.ByMap.
func Map[T any](xs []T) string { k.ByMap(); return fmt.Sprint(xs) }

// Box is a public generic type.
type Box[T any] struct{ v []T }

// Get converts a slice of its type parameter to an interface, and is the only caller of k.ByBox.
func (b Box[T]) Get() string { k.ByBox(); return fmt.Sprint(b.v) }

// Keyed is a constraint with an unexported method.
type Keyed interface{ key() }

// Key satisfies Keyed; only another module passes it to Use.
type Key struct{}

func (Key) key() { k.ByKey() }

// Use calls the unexported method of its type argument.
func Use[X Keyed](x X) { x.key() }

// Sealed is an interface with an unexported method.
type Sealed interface{ seal() }

// Seal implements Sealed; nothing in this module converts a Seal to a Sealed.
type Seal struct{}

func (Seal) seal() { k.BySeal() }

// Open calls the method of the Sealed it is given.
func Open(s Sealed) { s.seal() }
