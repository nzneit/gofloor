//go:build !cgo

// Package pure builds only without cgo, so a test run with it on leaves it out.
package pure

// Answer returns 42.
func Answer() int { return 42 }
