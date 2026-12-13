// Package k holds a live function and a dead one of 5 branches.
package k

// Live is called by the program.
func Live(n int) int { return n + 1 }

// Grade is called by nothing, and no test runs it.
func Grade(n int) string {
	if n > 90 {
		return "a"
	}
	if n > 80 {
		return "b"
	}
	if n > 70 {
		return "c"
	}
	if n > 60 {
		return "d"
	}
	return "f"
}
