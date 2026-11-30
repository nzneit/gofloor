//go:build !race

package user

import (
	"testing"

	"example.com/crapnorace/norace"
)

func TestStep(t *testing.T) {
	if got := norace.Step(10); got != 6 {
		t.Errorf("norace.Step(10) = %d, want 6", got)
	}
}
