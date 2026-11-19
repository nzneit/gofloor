package b

import "testing"

func TestName(t *testing.T) {
	if got := Name(); got != "linux" {
		t.Errorf("Name() = %q, want %q", got, "linux")
	}
}
