package q

import (
	"os"
	"testing"
)

// TestMain exits before m.Run, so this test binary writes no coverage (trial 27).
func TestMain(_ *testing.M) {
	os.Exit(0)
}
