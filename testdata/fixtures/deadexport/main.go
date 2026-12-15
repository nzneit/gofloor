package main

import (
	"fmt"

	"example.com/deadexport/internal/greet"
)

func main() {
	fmt.Println(greet.Greeting("floor"))
}
