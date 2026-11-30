// Package m holds a method of five branches.
package m

// T is the receiver of Step.
type T struct{}

// Step steps n down once for each limit it passes.
func (*T) Step(n int) int {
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
