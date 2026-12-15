// Package lib holds functions called behind build tags, and one called by nothing.
package lib

// ByE2E is called from a file of the program behind e2e.
func ByE2E() {}

// ByE2ETest is called from a test behind e2e.
func ByE2ETest() {}

// ByNotE2E is called from a file of the program behind !e2e.
func ByNotE2E() {}

// Nothing is called by nothing.
func Nothing() {}
