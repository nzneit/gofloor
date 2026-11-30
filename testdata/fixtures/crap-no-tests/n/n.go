// Package n holds a function of five branches in a module with no test file.
package n

// N steps n down once for each limit it passes.
func N(n int) int {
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
