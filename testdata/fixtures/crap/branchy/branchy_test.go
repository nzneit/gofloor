package branchy

import "testing"

func TestTested(t *testing.T) {
	if got := Tested(10); got != 5 {
		t.Fatalf("Tested(10) = %d, want 5", got)
	}
}
