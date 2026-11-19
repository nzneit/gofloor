//go:build !race

package slow

import "testing"

// TestLeftOut fails: it proves that the run left this package out.
func TestLeftOut(t *testing.T) {
	t.Fatal("this test ran, so the package was not left out")
}
