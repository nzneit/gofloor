//go:build !cgo

package pure

import "testing"

// TestWithoutCgo fails: only a run without cgo reaches it, and its failure must fail the check.
func TestWithoutCgo(t *testing.T) {
	t.Fatal("this test ran without cgo and failed")
}
