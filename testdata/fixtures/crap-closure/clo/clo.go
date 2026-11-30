// Package clo holds a function with a closure, which counts as part of it.
package clo

// Outer steps n down once for each limit it passes, two of them in a closure.
func Outer(n int) int {
	if n > 1 {
		n--
	}
	if n > 2 {
		n--
	}
	step := func(m int) int {
		if m > 3 {
			m--
		}
		if m > 4 {
			m--
		}
		return m
	}
	return step(n)
}
