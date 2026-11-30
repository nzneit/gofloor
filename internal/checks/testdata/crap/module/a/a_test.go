package a

import (
	"os"
	"testing"
)

func TestA(t *testing.T) {
	if got := Pick(10); got != 6 {
		t.Fatalf("Pick(10) = %d, want 6", got)
	}
	if os.Getenv("CRAPCHECK_FAIL_A") != "" {
		t.Fatal("TestA fails, as CRAPCHECK_FAIL_A asks")
	}
}
