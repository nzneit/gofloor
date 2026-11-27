package main

import "fmt"

// greeting returns the line the program prints.
func greeting(name string) string {
	return "hello, " + name
}

func main() {
	fmt.Println(greeting("floor"))
}
