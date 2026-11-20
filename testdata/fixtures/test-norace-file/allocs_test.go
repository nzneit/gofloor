//go:build !race

package add

import "testing"

// TestAllocs stands for the allocation tests that a common idiom keeps from the race detector. It
// fails: only the run without the race detector reaches it, and its failure must fail the check.
func TestAllocs(t *testing.T) {
	t.Fatal("this test ran without the race detector and failed")
}
