// Command app pulls generic code by //go:linkname, and never calls what it pulls.
package main

import (
	_ "unsafe"

	_ "example.com/genericroots/internal/b"
)

//go:linkname pick example.com/genericroots/internal/b.Gen.Pick
func pick()

//go:linkname promoted example.com/genericroots/internal/b.T.Pick
func promoted()

func main() {}
