package c

import "testing"

// TestCover fails only when coverage is on, as a test that expects its child's
// exact output does (trial 29).
func TestCover(t *testing.T) {
	if mode := testing.CoverMode(); mode != "" {
		t.Fatalf("coverage is on, in mode %s", mode)
	}
	if got := Half(4); got != 2 {
		t.Errorf("Half(4) = %d, want 2", got)
	}
}
