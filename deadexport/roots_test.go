package main

import (
	"path/filepath"
	"slices"
	"testing"
)

// row is the row's module (trial 13): Farewell is called by nothing.
var row = map[string]string{
	"main.go": `package main
import "example.com/m/internal/greet"
func main() { _ = greet.Greeting("floor") }
`,
	"internal/greet/greet_test.go": `package greet
import "testing"
func TestGreeting(t *testing.T) { _ = Greeting("floor") }
`,
	"internal/greet/greet.go": `// Package greet builds the lines the program prints.
package greet

// Greeting returns the line the program prints.
func Greeting(name string) string {
	return "hello, " + name
}

// Farewell returns the line the program was meant to print on exit. Nothing
// calls it: the call in main was forgotten.
func Farewell(name string) string {
	return "goodbye, " + name
}
`,
}

// ext has exported helpers in an external test package (T7).
var ext = map[string]string{
	"main.go": `package main
import "example.com/m/internal/greet"
func main() { _ = greet.Hello() }
`,
	"internal/greet/greet.go": `package greet
func Hello() string { return "" }
`,
	"internal/greet/greet_test.go": `package greet_test
import ("testing"; "example.com/m/internal/greet")
func Want() string { return "" }
func Unused() string { return "" }
func TestHello(t *testing.T) { _ = greet.Hello() + Want() }
`,
}

func TestTheRowsFixtureGivesFarewell(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, row)
	d := judge(t, dir)
	if got, want := found(d, dir), []string{"internal/greet/greet.go:11:6 Farewell"}; !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
	g := filepath.Join(dir, "internal", "greet", "greet.go")
	if want := []position{{File: g, Line: 5, Col: 6}, {File: g, Line: 11, Col: 6}}; !slices.Equal(d.Judged, want) {
		t.Errorf("judged %v, want %v", d.Judged, want)
	}
	if d.Roots <= 0 {
		t.Errorf("roots %d, want some", d.Roots)
	}
}

func TestWhatGoTestRunsCalls(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, runs)
	// An example with no output line is never run, so what it calls is a finding.
	want := []string{
		"internal/w/w.go:8:6 ByBare",
		"internal/w/w.go:9:6 ByTesting",
		"internal/w/w_test.go:7:6 Testing",
	}
	if got := found(judge(t, dir), dir); !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
}

func TestHelpersOfAnExternalTestPackage(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, ext)
	want := []string{"internal/greet/greet_test.go:4:6 Unused"}
	if got := found(judge(t, dir), dir); !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
}

func TestNoRootMakesEveryCandidateAFinding(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, bare)
	d := judge(t, dir)
	if d.Roots != 0 {
		t.Errorf("roots %d, want 0", d.Roots)
	}
	// B calls A, but with no root RTA does not run.
	want := []string{"internal/a/a.go:3:6 A", "internal/b/b.go:3:6 B"}
	if got := found(d, dir); !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
}

func TestAnAPIPathThatNamesNoPackageIsNoError(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, bare)
	// judge fails the test unless run exits 0.
	d := judge(t, dir, "-api=example.com/m/internal/none")
	if d.Roots != 0 {
		t.Errorf("roots %d, want 0: such a path roots nothing", d.Roots)
	}
	want := []string{"internal/a/a.go:3:6 A", "internal/b/b.go:3:6 B"}
	if got := found(d, dir); !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
}
