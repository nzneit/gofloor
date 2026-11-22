package greet

import "fmt"

// Hello greets name.
func Hello(name string) string {
	return format(name, true)
}

func format(name string, loud bool) string {
	return fmt.Sprintf("hello, %s", name)
}
