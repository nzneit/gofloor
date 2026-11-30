package s

import "testing"

func TestTested(t *testing.T) {
	if got := Tested(10); got != 6 {
		t.Errorf("Tested(10) = %d, want 6", got)
	}
}
