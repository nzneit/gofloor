package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
)

// TestFixTidiesAModule: fix drops the requirement the fixture's code does not need, with no network
// (tried on go1.26.0 and go1.27.3), and check tidy then passes.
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

// TestFixInARefusedModule: a module gofloor refuses gets error, exit code 2 (4.2; 8, mechanic 2).
func TestFixInARefusedModule(t *testing.T) {
	dir := floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/r\n\ngo 1.25.0\n", "main.go": "package main\n\nfunc main() {}\n"})
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "fix")
	if code != 2 || !strings.Contains(out, "\ntidy              error   0.0 s   Go release not supported\n") || !strings.HasPrefix(lastLine(out), "Result: ERROR (tidy") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestFixCountsNoSuppressions: a silencer that is not a regular expression makes lint's own scan
// fail, but fix counts no suppressions: tidy runs, no count is printed, and lint is the check the
// Result line names (W16).
func TestFixCountsNoSuppressions(t *testing.T) {
	root := floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/r\n\n" + goLines(t), "r.go": "package r\n"})
	// Embedded gives a new value on each call, so the added row is this test's alone.
	l := ledger.Embedded()
	l.Rows = append(l.Rows, ledger.Row{Rule: "badsilencer", Check: "lint", Tool: "golangci-lint", Silencers: []string{"^//(x"}})
	code, out := runFloor(t, root, l, floortest.Env(t), "fix")
	var lintLine string
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "lint              error") {
			lintLine = line
		}
	}
	if code != 2 || !strings.Contains(out, "\ntidy              ok ") || lintLine == "" ||
		!strings.Contains(lintLine, "the suppressions could not be read") ||
		strings.Contains(out, "Suppressions in this repo") || lastLine(out) != "Result: ERROR (lint)" {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestFixFormatsAModule: fix writes the gofumpt fixture's mode as 0o644, and check lint then passes.
func TestFixFormatsAModule(t *testing.T) {
	dir := floortest.Fixture(t, "gofumpt")
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "fix")
	if code != 0 || !strings.Contains(out, "\nlint              ok ") || !strings.Contains(out, "   formatted 1 file\n") || lastLine(out) != "Result: DONE" {
		t.Fatalf("fix: code %d, output:\n%s", code, out)
	}
	b, err := os.ReadFile(filepath.Join(dir, "write.go"))
	if err != nil || !strings.Contains(string(b), "0o644") {
		t.Fatalf("write.go after fix: %s, %v", b, err)
	}
	if code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "lint"); code != 0 {
		t.Fatalf("check lint after fix: code %d, output:\n%s", code, out)
	}
}

// TestFixLeavesASymbolicLink is Review Focus 5: fmt writes through a link (tried on go1.26.0 and
// go1.27.3), so a link among the module's .go files is not handed to it, and the file it names stays
// as it was.
func TestFixLeavesASymbolicLink(t *testing.T) {
	dir := floortest.Fixture(t, "gofumpt")
	victim := filepath.Join(t.TempDir(), "victim.go")
	body := "package write\nvar   v = 1\n"
	if err := os.WriteFile(victim, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(victim, filepath.Join(dir, "link.go")); err != nil {
		t.Skipf("this system refuses a symbolic link: %v", err)
	}
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "fix")
	b, err := os.ReadFile(victim)
	if code != 0 || err != nil || string(b) != body || !strings.Contains(out, "   formatted 1 file; 1 file left as it is (generated, not a regular file, or named with `...`)\n") {
		t.Fatalf("code %d, the file the link names: %q, %v; output:\n%s", code, b, err, out)
	}
}
