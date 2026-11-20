package main

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
)

func runFloor(t *testing.T, dir string, l *ledger.Ledger, env []string, args ...string) (int, string) {
	t.Helper()
	var out strings.Builder
	code := run(context.Background(), invocation{args: args, dir: dir, env: env, stdout: &out, ledger: l, version: "v0.0.0-test"})
	return code, out.String()
}

// lastLine gives the last line of out, without its newline.
func lastLine(out string) string {
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	return lines[len(lines)-1]
}

// TestCheckOnTheCleanModule is proof 3 of 9.3: the clean module passes with every row on.
func TestCheckOnTheCleanModule(t *testing.T) {
	code, out := runFloor(t, floortest.Fixture(t, "clean"), ledger.Embedded(), floortest.Env(t), "check")
	header := "floor v0.0.0-test · profile standard · " + floortest.Toolchain(t) + " · target linux/amd64\n\n"
	if code != 0 || !strings.HasPrefix(out, header) || !strings.HasPrefix(lastLine(out), "Result: PASS") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
	for _, p := range []string{"\ntidy              ok", "\nbuild             ok"} {
		if !strings.Contains(out, p) {
			t.Errorf("output lacks %q", p)
		}
	}
	if !ranAndPassed(out, "test") {
		t.Errorf("test did not run and pass, output:\n%s", out)
	}
}

func TestCommandLinesGofloorDoesNotAccept(t *testing.T) {
	valid := "Valid checks: tidy, build, test\n"
	usage := "Usage: go tool floor check [check ...]\n"
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"check", "lnt"}, valid + "Result: ERROR (unknown check \"lnt\")\n"},
		{[]string{"check", "-v"}, valid + "Result: ERROR (unknown flag \"-v\")\n"},
		{[]string{"fix"}, usage + valid + "Result: ERROR (unknown command \"fix\")\n"},
		{[]string{"-h"}, usage + valid + "Result: ERROR (unknown flag \"-h\")\n"},
		{nil, usage + valid + "Result: ERROR (no command)\n"},
		{[]string{"check", "lnt", "-v"}, valid + "Result: ERROR (unknown flag \"-v\")\n"},
	}
	for _, tt := range tests {
		if code, out := runFloor(t, t.TempDir(), ledger.Embedded(), floortest.Env(t), tt.args...); code != 2 || out != tt.want {
			t.Errorf("%q: code %d, output\n%s\nwant\n%s", tt.args, code, out, tt.want)
		}
	}
}

// TestAnArgumentCannotForgeTheResultLine: an argument that holds a newline is quoted, so that the
// last line stays gofloor's own Result line.
func TestAnArgumentCannotForgeTheResultLine(t *testing.T) {
	for _, args := range [][]string{
		{"-x\nResult: PASS"},
		{"fix\nResult: PASS"},
		{"check", "-x\nResult: PASS"},
		{"check", "lnt\nResult: PASS"},
	} {
		code, out := runFloor(t, t.TempDir(), ledger.Embedded(), floortest.Env(t), args...)
		forged := slices.ContainsFunc(strings.Split(out, "\n"), func(l string) bool { return strings.HasPrefix(l, "Result: PASS") })
		if code != 2 || !strings.HasPrefix(lastLine(out), "Result: ERROR (") || !strings.HasSuffix(lastLine(out), ")") || forged {
			t.Errorf("%q: code %d, output\n%s", args, code, out)
		}
	}
}

func TestInCI(t *testing.T) {
	tests := []struct {
		env  []string
		want bool
	}{
		{[]string{"CI=true", "CI=false"}, false},
		{[]string{"CI=false", "CI=true"}, true},
		{[]string{"CI=1"}, false},
		{[]string{"CI=TRUE"}, false},
		{[]string{"HOME=/"}, false},
		{[]string{"CI=true"}, true},
	}
	for _, tt := range tests {
		if got := inCI(tt.env); got != tt.want {
			t.Errorf("inCI(%q) = %v, want %v", tt.env, got, tt.want)
		}
	}
}

func TestNoGoModAbove(t *testing.T) {
	dir := t.TempDir()
	for p := dir; ; p = filepath.Dir(p) {
		if _, err := os.Stat(filepath.Join(p, "go.mod")); err == nil {
			t.Skipf("a go.mod above the temporary folder (%s) makes this case impossible here", p)
		}
		if filepath.Dir(p) == p {
			break
		}
	}
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check")
	if want := "floor v0.0.0-test · target linux/amd64\n\nResult: ERROR (no go.mod in " + dir + " or any folder above it)\n"; code != 2 || out != want {
		t.Fatalf("code %d, output\n%s\nwant\n%s", code, out, want)
	}
}

func TestInvalidSettings(t *testing.T) {
	dir := floortest.Fixture(t, "clean")
	if err := os.WriteFile(filepath.Join(dir, "floor.json"), []byte(`{"profile": "lenient"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check")
	want := "floor v0.0.0-test · " + floortest.Toolchain(t) + " · target linux/amd64\n\nResult: ERROR (floor.json: profile must be \"standard\" or \"strict\")\n"
	if code != 2 || out != want {
		t.Fatalf("code %d, output\n%s\nwant\n%s", code, out, want)
	}
}

func TestAFloorJSONInANestedModule(t *testing.T) {
	code, out := runFloor(t, floortest.Fixture(t, "nested-floor-json"), ledger.Embedded(), floortest.Env(t), "check")
	want := "floor v0.0.0-test · profile standard · " + floortest.Toolchain(t) + " · target linux/amd64\n\n" +
		"Result: ERROR (floor.json in sub is not read; only the root module's floor.json is)\n"
	if code != 2 || out != want {
		t.Fatalf("code %d, output\n%s\nwant\n%s", code, out, want)
	}
}

func TestNamedChecksRunWhatTheyNeed(t *testing.T) {
	code, out := runFloor(t, floortest.Fixture(t, "build-vet"), ledger.Embedded(), floortest.Env(t), "check", "test")
	if code != 1 || strings.Contains(out, "\ntidy ") || !strings.Contains(out, "\nbuild             FAIL") ||
		!strings.Contains(out, "\ntest              not run  0.0 s   the build failed\n") || !strings.Contains(out, "\nResult: FAIL (build)\n") {
		t.Fatalf("check test: code %d, output:\n%s", code, out)
	}
	code, out = runFloor(t, floortest.Fixture(t, "build-vet"), ledger.Embedded(), floortest.Env(t), "check", "tidy")
	if code != 0 || strings.Contains(out, "\nbuild ") || !strings.Contains(out, "\ntidy              ok") {
		t.Fatalf("check tidy: code %d, output:\n%s", code, out)
	}
}

func TestRunFromASubfolder(t *testing.T) {
	dir := floortest.Fixture(t, "build-compile")
	code, out := runFloor(t, filepath.Join(dir, "sub"), ledger.Embedded(), floortest.Env(t), "check")
	if want := "\n    " + filepath.Join("..", "main.go") + ":6:14  undefined: greeting\n"; code != 1 || !strings.Contains(out, want) {
		t.Fatalf("code %d, output:\n%s\nwant it to contain %q", code, out, want)
	}
}
