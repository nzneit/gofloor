package main

import "testing"

func TestGreeting(t *testing.T) {
	if got := greeting("floor"); got != "hello, floor" {
		t.Errorf("greeting(%q) = %q, want %q", "floor", got, "hello, floor")
	}
}
