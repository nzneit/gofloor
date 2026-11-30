package p

import "testing"

func TestGen(t *testing.T) {
	if got := Gen(1); got != 2 {
		t.Errorf("Gen(1) = %d, want 2", got)
	}
}
