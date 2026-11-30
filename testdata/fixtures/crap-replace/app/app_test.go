package app

import "testing"

func TestRun(t *testing.T) {
	if got := Run(10); got != 6 {
		t.Errorf("Run(10) = %d, want 6", got)
	}
}
