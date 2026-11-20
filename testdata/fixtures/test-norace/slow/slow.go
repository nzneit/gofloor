//go:build !race

// Package slow builds only without the race detector, so only the run without it tests it.
package slow

// Answer returns 42.
func Answer() int { return 42 }
