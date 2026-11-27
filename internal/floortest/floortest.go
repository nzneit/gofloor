// Package floortest holds helpers for gofloor's own tests: the toolchain they
// check fixtures under, copies of the fixture modules with that toolchain
// written in, and an environment that keeps every Go command offline; and, for
// the OSV archive, zip archives of records, cache folders that hold one with a
// state time, the records of testdata/osv, an address that refuses every
// request, and a module proxy folder for the fixtures' dependencies. It also
// holds the proxy that builds the pinned tools with no network (ToolProxy),
// their one build for the test process (Tools, RunTests), a local Go
// vulnerability database (VulnDB), the listing of a folder's paths and files
// (Tree), the go lines of a hand-written go.mod (GoLines), the PATH entry that
// puts the toolchain under test first (ToolchainOnPath), the file:// address of
// a folder (FileURL), and the suffix of an executable's name on this host
// (ExeSuffix). Only tests import it.
package floortest

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// supported matches a go1.N.P toolchain of the releases gofloor supports. It
// is a second copy of the ledger's list, kept because floortest imports nothing
// of gofloor.
var supported = regexp.MustCompile(`^go1\.2[67]\.\d+$`)

// Toolchain returns the toolchain under test: FLOOR_TEST_TOOLCHAIN when it is
// not empty, else the Go running the tests. Fails the test unless it is a
// go1.N.P toolchain of Go 1.26 or 1.27, which needs no download when it is the
// running Go.
func Toolchain(tb testing.TB) string {
	tb.Helper()
	tc := os.Getenv("FLOOR_TEST_TOOLCHAIN")
	if tc == "" {
		tc = runtime.Version()
	}
	if !supported.MatchString(tc) {
		tb.Fatalf("the toolchain under test is %q (FLOOR_TEST_TOOLCHAIN=%q, the running Go %s); it must read go1.26.<n> or go1.27.<n>",
			tc, os.Getenv("FLOOR_TEST_TOOLCHAIN"), runtime.Version())
	}
	return tc
}

// ModuleRoot returns the folder of gofloor's own go.mod, found upward from the
// working folder.
func ModuleRoot(tb testing.TB) string {
	tb.Helper()
	dir, err := os.Getwd()
	if err != nil {
		tb.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			tb.Fatalf("no go.mod in the working folder or any folder above it")
		}
		dir = parent
	}
}

// ExeSuffix is the suffix of an executable's file name on this host: ".exe" on
// Windows, else "".
func ExeSuffix() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

// StatOp is the first word of the error Go's os.Stat gives for a file that is not
// there: "stat" on every system but Windows, where it is the name of the system's own
// lookup, "GetFileAttributesEx".
func StatOp() string {
	if runtime.GOOS == "windows" {
		return "GetFileAttributesEx"
	}
	return "stat"
}

// GoLines returns the lines of a hand-written go.mod after its module line, for
// the toolchain under test: the go line "go <version>" and, unless that names
// the toolchain under test, the toolchain line. go mod tidy removes a toolchain
// line equal to the go line, and go1.26.0 refuses such a go.mod with "go:
// updates to go.mod needed" (C15).
func GoLines(tb testing.TB, version string) string {
	tb.Helper()
	tc := Toolchain(tb)
	lines := "go " + version + "\n"
	if "go"+version != tc {
		lines += "\ntoolchain " + tc + "\n"
	}
	return lines
}

// Fixture copies testdata/fixtures/<name> into a new temporary folder and
// returns it, with "toolchain <Toolchain>" after the go line of every go.mod in
// the copy, unless that go line names the same toolchain (C15).
func Fixture(tb testing.TB, name string) string {
	tb.Helper()
	dir := tb.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join(ModuleRoot(tb), "testdata", "fixtures", name))); err != nil {
		tb.Fatal(err)
	}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() != "go.mod" {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		lines := strings.SplitAfter(string(data), "\n")
		for i, line := range lines {
			if v, ok := strings.CutPrefix(strings.TrimSuffix(line, "\n"), "go "); ok {
				lines[i] = GoLines(tb, v)
			}
		}
		return os.WriteFile(path, []byte(strings.Join(lines, "")), 0o644)
	})
	if err != nil {
		tb.Fatal(err)
	}
	return dir
}

// WriteModule writes files (slash path to content) into a new temporary
// folder, as they are, and returns the folder.
func WriteModule(tb testing.TB, files map[string]string) string {
	tb.Helper()
	dir := tb.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			tb.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			tb.Fatal(err)
		}
	}
	return dir
}

// ShortTempDir returns a folder whose path is short enough for a Unix socket's:
// made under the system's temporary folder and removed when the test that made
// it ends; a socket at <folder>/a.go has a path of at most 26 bytes under /tmp,
// 71 under the macOS runner's TMPDIR and 61 under the Windows runner's TEMP
// (G99).
func ShortTempDir(tb testing.TB) string {
	tb.Helper()
	dir, err := shortTempDir()
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

// shortTempDir makes the folder ShortTempDir returns, with the system's own
// error. It has no test parameter, so that it is not a test helper that
// usetesting would ask to call tb.TempDir; and tb.TempDir cannot serve
// ShortTempDir anyway, since it names its folder after the test, a path too
// long for a Unix socket.
func shortTempDir() (string, error) {
	return os.MkdirTemp("", "floor-")
}

// Tree returns each path under dir, dir itself included, mapped to "" for a
// folder and, for any other entry, to the content os.ReadFile gives, which for
// a symbolic link is the content of what it names. Fails tb on an error.
func Tree(tb testing.TB, dir string) map[string]string {
	tb.Helper()
	files := map[string]string{}
	if err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			files[p] = ""
			return err
		}
		data, err := os.ReadFile(p)
		files[p] = string(data)
		return err
	}); err != nil {
		tb.Fatal(err)
	}
	return files
}

// removed are the variables Env drops from this process's environment.
var removed = []string{
	"CI", "GOFLAGS", "GOTOOLCHAIN", "GOOS", "GOARCH", "GOAMD64", "CGO_ENABLED", "CC",
	"GOWORK", "GOEXPERIMENT", "GOFIPS140", "GOPRIVATE", "GONOPROXY",
}

// Env returns this process's environment without CI, GOFLAGS, GOTOOLCHAIN,
// GOOS, GOARCH, GOAMD64, CGO_ENABLED, CC, GOWORK, GOEXPERIMENT and GOFIPS140,
// and with GOPROXY=off and GOENV=off, so that no go env file is read; then each
// "NAME=value" in set replaces or adds that variable. GOPRIVATE and GONOPROXY
// are dropped too, since the Go command fetches the paths they match straight
// from version control whatever GOPROXY says.
func Env(tb testing.TB, set ...string) []string {
	tb.Helper()
	env := without(os.Environ(), removed...)
	for _, kv := range append([]string{"GOPROXY=off", "GOENV=off"}, set...) {
		name, _, ok := strings.Cut(kv, "=")
		if !ok || name == "" {
			tb.Fatalf("Env: %q is not NAME=value", kv)
		}
		env = append(without(env, name), kv)
	}
	return env
}

// without returns env without the entries that name one of names; names are
// compared without case on Windows, as its environment does.
func without(env []string, names ...string) []string {
	return slices.DeleteFunc(slices.Clone(env), func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return slices.ContainsFunc(names, func(n string) bool {
			return n == name || runtime.GOOS == "windows" && strings.EqualFold(n, name)
		})
	})
}
