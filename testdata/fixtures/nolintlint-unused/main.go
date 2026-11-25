package main

import (
	"fmt"
	"os"
)

func main() {
	f, err := os.Create("out.txt")
	if err != nil {
		return
	}
	fmt.Println("created") //nolint:errcheck // printing to the console cannot fail here
	if err := f.Close(); err != nil {
		os.Exit(1)
	}
}
