// Package t holds a function that its test runs.
package t

// Down steps n down once for each limit it passes.
func Down(n int) int {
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
