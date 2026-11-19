//go:build !race

// Package slow builds only without the race detector, so a test run with it on leaves it out.
package slow

// Answer returns 42.
func Answer() int { return 42 }
