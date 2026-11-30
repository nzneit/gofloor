package l

import "testing"

func TestDown(t *testing.T) {
	if got := Down(10); got != 6 {
		t.Errorf("Down(10) = %d, want 6", got)
	}
}
