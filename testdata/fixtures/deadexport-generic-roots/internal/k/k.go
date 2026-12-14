// Package k holds the internal code that the fixture's public generic code calls.
package k

import "example.com/genericroots/gen"

// ByMap is called only by lib.Map.
func ByMap() {}

// ByBox is called only by lib.Box's Get.
func ByBox() {}

// ByKey is called only by lib.Key's unexported method.
func ByKey() {}

// BySeal is called only by lib.Seal's unexported method.
func BySeal() {}

// Impl satisfies gen.I; no other module can name or receive one.
type Impl struct{}

// M is called only through gen.Gen[Impl], which only Dead makes.
func (Impl) M() int { return 3 }

// Dead is called by nothing; it alone instantiates gen.Gen, with Impl.
func Dead() int { return gen.Gen[Impl]{}.Pick() }
