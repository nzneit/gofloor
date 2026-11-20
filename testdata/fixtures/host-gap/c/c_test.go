package c

import "testing"

func TestSize(t *testing.T) {
	if got := Size(); got <= 0 {
		t.Errorf("Size() = %d, want more than 0", got)
	}
}
