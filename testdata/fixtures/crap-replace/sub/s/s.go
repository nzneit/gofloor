// Package s holds a function that no test of its own module runs.
package s

// Five steps n down once for each limit it passes.
func Five(n int) int {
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
