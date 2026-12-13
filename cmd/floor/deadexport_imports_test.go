package main

import (
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
)

// TestAnInternalPackageThatANestedModuleImportsIsAPI: the root's package internal/shared, which
// only the nested module tools calls, is API of the root, so its function is no finding; the root
// judges internal/used's Run, which its program calls (4.2, item 4; 6.3; V10, V12).
func TestAnInternalPackageThatANestedModuleImportsIsAPI(t *testing.T) {
	t.Parallel()
	code, out := runFloor(t, floortest.Fixture(t, "deadexport-nested"), ledger.Embedded(), floortest.Env(t), "check", "deadexport")
	if code != 0 || lastLine(out) != "Result: PASS" ||
		!lineReads(lineOf(blockOf(out, "."), "deadexport"), "deadexport", "ok", "1 function judged, 1 internal package another module imports") ||
		!lineReads(lineOf(blockOf(out, "tools"), "deadexport"), "deadexport", "ok", "0 functions judged") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestANestedModuleInTheRootsInternalFolderIsJudged: the nested module internal/x is in the root's
// internal/ folder, so only the root's modules can import its packages, and they are not its API;
// shared.Used, which the root's program calls, is the internal package another module imports.
// Dead is the one finding: Live is called by its test, Used by the root. It holds only when the
// command passes the root's path as -root (4.1; 4.2, item 4; 6.3; 7.3; V26, V27).
func TestANestedModuleInTheRootsInternalFolderIsJudged(t *testing.T) {
	t.Parallel()
	code, out := runFloor(t, floortest.Fixture(t, "deadexport-internal-nested"), ledger.Embedded(), floortest.Env(t), "check", "deadexport")
	if code != 1 ||
		!lineReads(lineOf(blockOf(out, "internal/x"), "deadexport"), "deadexport", "FAIL", "1 finding; 2 functions judged, 1 internal package another module imports") ||
		!lineReads(lineOf(blockOf(out, "."), "deadexport"), "deadexport", "ok", "0 functions judged") ||
		!strings.Contains(out, filePos("internal/x/x.go", 8, 6)+"  Dead is dead: no program, test or exported API of this module reaches it") ||
		strings.Contains(out, "Live is dead") || strings.Contains(out, "Used is dead") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestDeadexportWithNoRootModulePath: the root's go.mod is refused for its second go line, so the
// root module's path is not known; the program refuses an empty -root, and the nested module's
// deadexport is an error, never ok (Review Focus 6; V26). The header names no toolchain when the
// root's go.mod cannot be read, so n's block is headed with its own, the toolchain under test.
func TestDeadexportWithNoRootModulePath(t *testing.T) {
	t.Parallel()
	dir := floortest.WriteModule(t, map[string]string{
		"go.mod":    "module example.com/r\n\ngo 1.26.0\n\ngo 1.27.0\n",
		"main.go":   "package main\n\nfunc main() {}\n",
		"n/go.mod":  "module example.com/r/n\n\n" + floortest.GoLines(t, "1.26.0"),
		"n/main.go": "package main\n\nfunc main() {}\n",
	})
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "deadexport")
	if code != 2 ||
		!lineReads(lineOf(blockOf(out, "n · "+floortest.Toolchain(t)), "deadexport"), "deadexport", "error", "the analysis program could not run") ||
		!strings.Contains(out, "deadexport: no root module path (-root)") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}
