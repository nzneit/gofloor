package c

import (
	"os"
	"testing"
)

func TestC(t *testing.T) {
	if got := One(); got != 1 {
		t.Fatalf("One() = %d, want 1", got)
	}
	if os.Getenv("CRAPCHECK_EXIT_C") != "" {
		os.Exit(3)
	}
}
