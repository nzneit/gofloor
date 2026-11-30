// Package branchy holds two functions of six branches: a test runs one of them.
package branchy

// Untested steps n down once for each limit it passes; no test runs it.
func Untested(n int) int {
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
	if n > 5 {
		n--
	}
	return n
}

// Tested steps n down once for each limit it passes; its test runs it.
func Tested(n int) int {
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
	if n > 5 {
		n--
	}
	return n
}
