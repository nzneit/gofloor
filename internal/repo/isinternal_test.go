package repo

import "testing"

// TestIsInternal holds isInternal to V27's table, row for row; the program's own isInternal is held
// to the same table.
func TestIsInternal(t *testing.T) {
	for _, c := range []struct {
		path, module, root string
		internal           bool
	}{
		{"example.com/r/internal/a", "example.com/r", "example.com/r", true},                                                  // below the module
		{"example.com/r/a/internal", "example.com/r", "example.com/r", true},                                                  // the last element
		{"example.com/r/internalx/a", "example.com/r", "example.com/r", false},                                                // no element internal
		{"example.com/r/n/internal/c", "example.com/r/n", "example.com/r", true},                                              // below a nested module
		{"example.com/r/internal/x/shared", "example.com/r/internal/x", "example.com/r", true},                                // a nested module in the root's internal/ folder
		{"example.com/r/internal/x/shared", "example.com/r/internal/x", "", false},                                            // the root not known
		{"corp.example/internal/billing/client", "corp.example/internal/billing", "corp.example/internal/billing", false},     // above a root module
		{"corp.example/internal/billing/client", "corp.example/internal/billing", "corp.example", true},                       // the root decides
		{"corp.example/internal/tool/x", "corp.example/internal/tool", "example.com/r", false},                                // a nested module whose path does not begin with the root's
		{"corp.example/internal/billing/internal/db", "corp.example/internal/billing", "corp.example/internal/billing", true}, // the second element counts
		{"example.com/rx/internal/a", "example.com/r", "example.com/r", false},                                                // example.com/rx is not under example.com/r
	} {
		if got := isInternal(c.path, c.module, c.root); got != c.internal {
			t.Errorf("isInternal(%q, %q, %q) = %v, want %v", c.path, c.module, c.root, got, c.internal)
		}
	}
}
