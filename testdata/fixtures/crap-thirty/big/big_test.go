package big

import "testing"

func TestBig(t *testing.T) {
	if got := Big(100); got != 71 {
		t.Errorf("Big(100) = %d, want 71", got)
	}
}
