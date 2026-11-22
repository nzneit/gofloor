// Package harmlessuse calls the harmless dependency that the made-up report of gofloor's fixed
// archive names, so that its test runs that dependency's code.
package harmlessuse

import "example.com/harmless"

// Greet calls the dependency.
func Greet() string { return harmless.Hello() }
