//go:build !race

package slow

import "testing"

// TestWithoutTheRaceDetector fails: only the run without the race detector reaches it, and its
// failure must fail the check.
func TestWithoutTheRaceDetector(t *testing.T) {
	t.Fatal("this test ran without the race detector and failed")
}
