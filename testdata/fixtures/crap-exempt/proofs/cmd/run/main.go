// Command run is a program run by hand against a cluster.
package main

import "os"

func main() {
	os.Exit(step(len(os.Args)))
}

// step steps n down once for each limit it passes.
func step(n int) int {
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
