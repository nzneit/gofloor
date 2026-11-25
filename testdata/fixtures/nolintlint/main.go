package main

import "os"

func main() {
	f, err := os.Create("out.txt")
	if err != nil {
		return
	}
	f.Close() //nolint:errcheck
}
