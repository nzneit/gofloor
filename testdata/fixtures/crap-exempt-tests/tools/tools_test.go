package tools

import (
	"testing"

	"example.com/crapexempttests/lib"
)

func TestLib(t *testing.T) {
	if got := lib.Lib(10); got != 6 {
		t.Errorf("lib.Lib(10) = %d, want 6", got)
	}
}
