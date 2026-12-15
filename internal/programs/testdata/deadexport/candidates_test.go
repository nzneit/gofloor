package main

import (
	"path/filepath"
	"slices"
	"testing"
)

// mainpkg has a program whose package declares exported functions.
var mainpkg = map[string]string{
	"cmd/app/main.go": `package main
func main() { Used() }
func Used() {}
func Unused() {}
func TestLike() {}
`,
}

// recv has an exported method of an unexported type that nothing calls (D6; the judge's T6).
var recv = map[string]string{
	"main.go": `package main
import "example.com/m/internal/d"
func main() { d.Use() }
`,
	"internal/d/d.go": `package d
type hidden struct{}
func (hidden) Orphan() { OnlyByOrphan() }
func OnlyByOrphan() {}
func Use() { var h hidden; _ = h }
`,
}

// generic has a dead method of a generic type used through two instances (this plan's T6).
var generic = map[string]string{
	"main.go": `package main
import "example.com/m/internal/list"
func main() { _ = list.New[int]().Len() + list.New[string]().Len() }
`,
	"internal/list/list.go": `package list
type List[T any] struct{ items []T }
func New[T any]() *List[T] { return nil }
func (l *List[T]) Len() int { return 0 }
func (l *List[T]) Push(v T) { l.items = append(l.items, v) }
`,
}

// billing is a module whose own path holds an element internal (the review's F1; T11).
var billing = map[string]string{
	"go.mod": "module corp.example/internal/billing\n\ngo 1.26.0\n",
	"client/client.go": `package client
type Client struct{}
func New() *Client { return nil }
func (c *Client) Charge(cents int) int { return 0 }
func (c *Client) Refund(cents int) int { return 0 }
`,
	"cmd/billingd/main.go": `package main
import "corp.example/internal/billing/client"
func main() { _ = client.New().Charge(1) }
`,
}

func TestTheNamesGoTestRunsAreNotJudged(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, runs)
	d := judge(t, dir)
	w := filepath.Join(dir, "internal", "w", "w.go")
	var want []position
	for line := 2; line <= 9; line++ {
		want = append(want, position{File: w, Line: line, Col: 6})
	}
	want = append(want, position{File: filepath.Join(dir, "internal", "w", "w_test.go"), Line: 7, Col: 6})
	if !slices.Equal(d.Judged, want) {
		t.Errorf("judged %v, want %v", d.Judged, want)
	}
}

func TestAnExportedFunctionOfAMainPackageIsJudged(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, mainpkg)
	d := judge(t, dir)
	// TestLike is a name go test runs, but outside a test file.
	want := []string{"cmd/app/main.go:4:6 Unused", "cmd/app/main.go:5:6 TestLike"}
	if got := found(d, dir); !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
	if len(d.Judged) != 3 {
		t.Errorf("judged %v, want 3", d.Judged)
	}
}

func TestAMethodOfAnyReceiverIsJudged(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, recv)
	want := []string{"internal/d/d.go:3:15 hidden.Orphan", "internal/d/d.go:4:6 OnlyByOrphan"}
	if got := found(judge(t, dir), dir); !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
}

func TestGeneratedFilesAndTestdataAreNotJudged(t *testing.T) {
	t.Parallel()
	d := judge(t, writeModule(t, skip))
	if len(d.Judged) != 0 {
		t.Errorf("judged %v, want none", d.Judged)
	}
	if d.Roots <= 0 {
		t.Errorf("roots %d, want some: the test's", d.Roots)
	}
}

func TestAPackageThatAPINamesHasNoCandidate(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, bare)
	d := judge(t, dir, "-api=example.com/m/internal/a")
	if got, want := found(d, dir), []string{"internal/b/b.go:3:6 B"}; !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
	want := []position{{File: filepath.Join(dir, "internal", "b", "b.go"), Line: 3, Col: 6}}
	if !slices.Equal(d.Judged, want) {
		t.Errorf("judged %v, want %v", d.Judged, want)
	}
}

func TestADeadMethodOfAGenericTypeIsOneFinding(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, generic)
	want := []string{"internal/list/list.go:5:19 List.Push"}
	if got := found(judge(t, dir), dir); !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
}

// TestTheInternalTest holds isInternal to V27's table, row for row, as gofloor's own
// isInternal is held in internal/repo/isinternal_test.go.
func TestTheInternalTest(t *testing.T) {
	t.Parallel()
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

func TestTheRootDecidesAnElementInternalInTheModulesPath(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, billing)
	// The element stands above the root module, so client is API (4.1).
	d := judge(t, dir, "-root=corp.example/internal/billing")
	if got := found(d, dir); len(got) != 0 || len(d.Judged) != 0 {
		t.Errorf("found %q and judged %v, want neither", got, d.Judged)
	}
	d = judge(t, dir, "-root=corp.example")
	if got, want := found(d, dir), []string{"client/client.go:5:18 Client.Refund"}; !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
	if len(d.Judged) != 3 {
		t.Errorf("judged %v, want 3", d.Judged)
	}
}
