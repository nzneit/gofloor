//go:build !cgo

// Package pure builds only without cgo, so only the run without cgo tests it where a C compiler
// works.
package pure

// Answer returns 42.
func Answer() int { return 42 }
