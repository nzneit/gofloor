// Package lib is the API of the fixture with methods that have type parameters.
package lib

import "example.com/genericmethods/internal/k"

// Client is a public type with a method that has type parameters.
type Client struct{}

// Get is the only caller of k.OnlyByGet; only another module calls Get.
func (c *Client) Get[T any](v T) T { k.OnlyByGet(); return v }

// New hands out a *k.Box, whose method Map has type parameters.
func New() *k.Box { return &k.Box{} }

// Wrap hands out a *k.Outer, which embeds a k.Gen[int].
func Wrap() *k.Outer { return &k.Outer{} }
