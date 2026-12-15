// Package greet builds the lines the program prints.
package greet

// Greeting returns the line the program prints.
func Greeting(name string) string {
	return "hello, " + name
}

// Farewell returns the line the program was meant to print on exit. Nothing
// calls it: the call in main was forgotten.
func Farewell(name string) string {
	return "goodbye, " + name
}
