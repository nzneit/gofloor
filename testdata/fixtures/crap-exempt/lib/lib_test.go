package lib

import "testing"

func TestLib(t *testing.T) {
	if got := Lib(10); got != 6 {
		t.Errorf("Lib(10) = %d, want 6", got)
	}
}
