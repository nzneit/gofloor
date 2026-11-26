package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
)

// TestTheModuleFolderReachedThroughALink: the command in a module reached
// through a symbolic link names each finding relative to the link and never by
// the link's target (G101).
func TestTheModuleFolderReachedThroughALink(t *testing.T) {
	dir := floortest.Fixture(t, "errcheck")
	link := filepath.Join(t.TempDir(), "m")
	if err := os.Symlink(dir, link); err != nil {
		t.Skipf("this system refuses a symbolic link: %v", err)
	}
	code, out := runFloor(t, link, ledger.Embedded(), floortest.Env(t, "PWD="+link), "check")
	if code != 1 || !strings.Contains(out, "\n  errcheck (1): ") || !strings.Contains(out, "\n    errcheck.go:7:14  Error return value of `os.WriteFile` is not checked\n") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
	if strings.Contains(out, dir) {
		t.Errorf("the output holds the link's target %q:\n%s", dir, out)
	}
}
