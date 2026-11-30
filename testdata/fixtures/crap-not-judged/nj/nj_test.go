package nj

import "testing"

func TestShared(t *testing.T) {
	if got := Shared(10); got != 6 {
		t.Errorf("Shared(10) = %d, want 6", got)
	}
}
