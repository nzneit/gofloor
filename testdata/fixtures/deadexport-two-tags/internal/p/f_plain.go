//go:build !e2e

// Package p holds F in two forms, one behind e2e and one behind !e2e.
package p

// F is the plain form.
func F() string { return "plain" }
