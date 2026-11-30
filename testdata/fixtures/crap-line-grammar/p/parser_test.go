package p

import "testing"

func TestParse(t *testing.T) {
	if got := Parse(1); got != 2 {
		t.Errorf("Parse(1) = %d, want 2", got)
	}
}
