package greet

import "testing"

func TestGreeting(t *testing.T) {
	if got := Greeting("floor"); got != "hello, floor" {
		t.Errorf("Greeting(%q) = %q, want %q", "floor", got, "hello, floor")
	}
}
