// Package gen holds a public generic type that only a dead function of this module instantiates.
package gen

// I is the constraint of Gen.
type I interface{ M() int }

// Gen calls the method of its type argument.
type Gen[X I] struct{ x X }

// Pick calls the method of its type argument.
func (g Gen[X]) Pick() int { return g.x.M() }
