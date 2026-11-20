//go:build cgo

package add

import "testing"

// TestWithCgo runs only where the test run has cgo on. With the C compiler disabled no run on the
// host compiles it, which is the gap of a test file that needs the race detector or cgo.
func TestWithCgo(t *testing.T) {
	if got := Add(1, 1); got != 2 {
		t.Errorf("Add(1, 1) = %d, want 2", got)
	}
}
