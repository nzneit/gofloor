package main

import (
	"os"
	"path/filepath"
	"regexp"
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
	root := floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/r\n\n" + floortest.GoLines(t, "1.26.0"), "r.go": "package r\n"})
	// Embedded gives a new value on each call, so the added row is this test's alone.
	l := ledger.Embedded()
	l.Rows = append(l.Rows, ledger.Row{Rule: "badsilencer", Check: "lint", Tool: "golangci-lint", Silencers: []string{"^//(x"}})
	code, out := runFloor(t, root, l, floortest.Env(t), "fix")
	var lintLine string
	for line := range strings.SplitSeq(out, "\n") {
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

// TestFixDoesNotOpenAFileThroughAThreeDotsName: golangci-lint drops every "..." from an argument,
// so a file a....go would name a.go, a link out of the module; fix leaves both as they are, and the
// note counts them with their reasons (W25; 7, rule 11).
func TestFixDoesNotOpenAFileThroughAThreeDotsName(t *testing.T) {
	dir := floortest.WriteModule(t, map[string]string{
		"go.mod":  "module example.com/m\n\n" + floortest.GoLines(t, "1.26.0"),
		"a....go": "package m\n\nvar   x=1\n",
	})
	victim := filepath.Join(t.TempDir(), "victim.go")
	body := "package m\n\nvar   y=1\n"
	if err := os.WriteFile(victim, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(victim, filepath.Join(dir, "a.go")); err != nil {
		t.Skipf("this system refuses a symbolic link: %v", err)
	}
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "fix")
	b, err := os.ReadFile(victim)
	mine, errName := os.ReadFile(filepath.Join(dir, "a....go"))
	note := "   nothing to format; 2 files left as they are (generated, not regular files, or named with `...`)\n"
	if code != 0 || err != nil || string(b) != body || errName != nil || string(mine) != "package m\n\nvar   x=1\n" ||
		!strings.Contains(out, note) || lastLine(out) != "Result: DONE" {
		t.Fatalf("code %d, the file the link names: %q, %v; a....go: %q, %v; output:\n%s", code, b, err, mine, errName, out)
	}
}

// TestFixPrintsTheHeaderAndTheSkippedFolders: a whole fix prints the header and each folder gofloor
// does not search (4.2; 7, rule 3; W25).
func TestFixPrintsTheHeaderAndTheSkippedFolders(t *testing.T) {
	code, out := runFloor(t, floortest.Fixture(t, "nested"), ledger.Embedded(), floortest.Env(t), "fix")
	header := "floor v0.0.0-test · profile standard · " + floortest.Toolchain(t) + " · target linux/amd64\n\n"
	want := "\n\nSkipped folders\n" +
		"  .hidden: Go files not checked; the folder's name begins with a dot\n" +
		"  _old: Go files not checked; the folder's name begins with an underscore\n" +
		"  gen: Go files not checked; an ignore line in go.mod names it\n" +
		"  testdata/inner: module not checked; it is inside testdata, which is not searched\n"
	if code != 0 || !strings.HasPrefix(out, header) || !strings.Contains(out, want) || lastLine(out) != "Result: DONE" {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// fixTree writes a two-module fixture: the root module, with a file gofumpt formats and a subfolder,
// a module with no packages, and a folder gofloor does not search, which holds an unformatted file.
func fixTree(t *testing.T) string {
	t.Helper()
	return floortest.WriteModule(t, map[string]string{
		"go.mod":       "module example.com/r\n\n" + floortest.GoLines(t, "1.26.0"),
		"main.go":      "package r\n\nvar   x = 1\n\nvar _ = x\n",
		"sub/sub.go":   "package sub\n",
		"empty/go.mod": "module example.com/r/empty\n\n" + floortest.GoLines(t, "1.26.0"),
		"_old/old.go":  "package old\n\nvar   y = 1\n",
	})
}

// noDurations returns out with each summary line's duration replaced, so that two runs on the real
// clock can be compared.
func noDurations(out string) string {
	return regexp.MustCompile(`\d+\.\d s`).ReplaceAllString(out, "T s")
}

// TestFixChangesOnlyTheAcceptedModulesFiles: a whole fix on a two-module fixture with a folder
// gofloor does not search changes only go.mod, go.sum and .go files of the accepted modules; a run
// from a subfolder of the root module gives the same result; and the module with no packages gets
// its fix lines (4.2; 7, rule 3; W25; J37).
func TestFixChangesOnlyTheAcceptedModulesFiles(t *testing.T) {
	dir := fixTree(t)
	before := floortest.Tree(t, dir)
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "fix")
	after := floortest.Tree(t, dir)
	sep := string(filepath.Separator)
	changed := map[string]bool{}
	for path, content := range before {
		if now, ok := after[path]; !ok || now != content {
			changed[path] = true
		}
	}
	for path := range after {
		if _, ok := before[path]; !ok {
			changed[path] = true
		}
	}
	var paths []string
	for path := range changed {
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			t.Fatal(err)
		}
		paths = append(paths, rel)
		base := filepath.Base(rel)
		if strings.HasPrefix(rel, "_old"+sep) || base != "go.mod" && base != "go.sum" && !strings.HasSuffix(base, ".go") {
			t.Errorf("fix changed %q, which is not a go.mod, go.sum or .go file of the accepted modules", rel)
		}
	}
	mine := false
	for _, rel := range paths {
		mine = mine || rel == "main.go"
	}
	if code != 0 || !mine || lastLine(out) != "Result: DONE" {
		t.Fatalf("code %d, changed %q, output:\n%s", code, paths, out)
	}
	blocks := map[string]string{}
	for b := range strings.SplitSeq(out, "\n\n") {
		heading, _, _ := strings.Cut(b, "\n")
		blocks[heading] = b + "\n"
	}
	for _, want := range []string{"\ntidy              ok ", "\nlint              ok ", "   nothing to change\n", "   nothing to format\n"} {
		if !strings.Contains(blocks["empty"], want) {
			t.Errorf("the block of module empty lacks %q:\n%s", want, out)
		}
	}
	second := fixTree(t)
	code2, out2 := runFloor(t, filepath.Join(second, "sub"), ledger.Embedded(), floortest.Env(t), "fix")
	if code2 != code || noDurations(out2) != noDurations(out) {
		t.Errorf("a run from a subfolder: code %d and output\n%s\nwant code %d and\n%s", code2, out2, code, out)
	}
}
