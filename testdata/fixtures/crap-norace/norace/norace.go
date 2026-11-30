//go:build !race

// Package norace builds only without the race detector and has no test file.
package norace

// Step steps n down once for each limit it passes.
func Step(n int) int {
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
