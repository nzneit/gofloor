package b

import (
	"os"
	"testing"
)

func TestB(t *testing.T) {
	t.Run("sub", func(t *testing.T) {
		if got := Step(10); got != 6 {
			t.Fatalf("Step(10) = %d, want 6", got)
		}
		if os.Getenv("CRAPCHECK_FAIL_B") != "" {
			t.Fatal("TestB fails, as CRAPCHECK_FAIL_B asks")
		}
	})
}
