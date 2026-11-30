// Package lib holds a function that only the test of an exempt folder runs.
package lib

// Lib steps n down once for each limit it passes.
func Lib(n int) int {
	if n > 1 {
		n--
	}
	if n > 2 {
		n--
	}
	if n > 3 {
		n--
	}
	if n > 4 {
		n--
	}
	return n
}
