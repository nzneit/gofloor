package main

import (
	"fmt"
	"sync"
)

type counter struct {
	mu sync.Mutex
	n  int
}

func (c *counter) add() {
	c.mu.Lock()
	c.n++
	c.mu.Unlock()
}

func show(c counter) {
	fmt.Println(c.n)
}

func main() {
	c := &counter{}
	c.add()
	show(*c)
}
