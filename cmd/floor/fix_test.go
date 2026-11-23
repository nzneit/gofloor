package main

import (
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
)

// TestFixTidiesAModule: fix drops the requirement the fixture's code does not need, with no network
// (H4, section 8, case C2), and check tidy then passes.
func TestFixTidiesAModule(t *testing.T) {
	dir := floortest.Fixture(t, "tidy")
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "fix")
	if code != 0 || !strings.Contains(out, "\ntidy              ok ") || !strings.Contains(out, "   changed go.mod") || lastLine(out) != "Result: DONE" {
		t.Fatalf("fix: code %d, output:\n%s", code, out)
	}
	if code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "tidy"); code != 0 {
		t.Fatalf("check tidy after fix: code %d, output:\n%s", code, out)
	}
}

// TestFixInARefusedModule: a module gofloor refuses gets error, exit code 2 (4.2; G41).
func TestFixInARefusedModule(t *testing.T) {
	dir := floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/r\n\ngo 1.25.0\n", "main.go": "package main\n\nfunc main() {}\n"})
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "fix")
	if code != 2 || !strings.Contains(out, "\ntidy              error   0.0 s   Go release not supported\n") || !strings.HasPrefix(lastLine(out), "Result: ERROR (tidy") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestFixCountsNoSuppressions: a silencer that is not a regular expression, which stops check before
// its checks, does not stop fix, since the count of suppressions is check's alone (W16).
func TestFixCountsNoSuppressions(t *testing.T) {
	root := floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/r\n\n" + goLines(t), "r.go": "package r\n"})
	// Embedded gives a new value on each call, so the added row is this test's alone.
	l := ledger.Embedded()
	l.Rows = append(l.Rows, ledger.Row{Rule: "badsilencer", Check: "lint", Tool: "golangci-lint", Silencers: []string{"^//(x"}})
	code, out := runFloor(t, root, l, floortest.Env(t), "fix")
	if code != 0 || !strings.Contains(out, "\ntidy              ok ") || strings.Contains(out, "Suppressions") || lastLine(out) != "Result: DONE" {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}
