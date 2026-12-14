// Package lib is the API of the fixture whose methods with type parameters convert their type
// parameters to interfaces.
package lib

import (
	"fmt"

	"example.com/genericbodies/internal/h"
)

// Client is a public type with a method that has type parameters.
type Client struct{}

// Get converts a slice of its type parameter to an interface, and is the only caller of h.ByGet.
func (c *Client) Get[T any](v T) string { h.ByGet(); return fmt.Sprint([]T{v}) }

// Gen is a public generic type with a method that has type parameters of its own.
type Gen[T any] struct{ t T }

// Pick converts slices of both its type parameters to interfaces, and is the only caller of
// h.ByPick.
func (g Gen[T]) Pick[U any](u U) string { h.ByPick(); return fmt.Sprint([]U{u}, []T{g.t}) }

// NewBox hands out a *h.Box, whose method Map has type parameters.
func NewBox() *h.Box { return nil }

// NewOuter hands out an h.Outer, which promotes Each from an embedded h.Sub[string].
func NewOuter() h.Outer { return h.Outer{} }
