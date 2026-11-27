package main

// This file imports C, so that a test run with cgo on builds C. With cgo off, the
// Go command leaves the file out, and the package is the clean fixture's.

// #include <stdlib.h>
import "C"

// two is two.
func two() C.int { return 2 }
