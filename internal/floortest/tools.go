package floortest

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

// FetchHint is the two commands that fetch the pinned tools' modules into the
// machine's module cache, with a network (not tried; G9). A second copy of the
// ledger's pins, kept because floortest imports nothing of gofloor.
const FetchHint = `The machine's module cache may lack a module of the pinned tools. With a network, these commands fetch them:
  go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 version
  go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 -version`

// The one build of the pinned tools in a test process (J31).
var (
	// running is set by RunTests before the tests run.
	running bool
	// once guards the build.
	once sync.Once
	// made is the folder Tools made for the build, which RunTests removes.
	made string
	// toolsDir is that folder, recorded once build returned; toolsErr is what
	// build returned, or why the folder could not be made.
	toolsDir string
	toolsErr error
)

// ToolProxy returns NAME=value entries for Env that let a Go command build
// gofloor's pinned tools with no network: GOPROXY names the download folder of
// the machine's module cache as one file proxy (T1c), and when the toolchain
// under test is not the running Go, PATH begins with a link to it, as
// ModuleProxy's does.
func ToolProxy(t testing.TB) []string {
	t.Helper()
	var env []string
	if tc := Toolchain(t); tc != runtime.Version() {
		env = append(env, "PATH="+linkToolchain(t, tc)+string(os.PathListSeparator)+os.Getenv("PATH"))
	}
	cmd := exec.Command("go", "env", "GOMODCACHE")
	cmd.Dir = t.TempDir()
	// GOTOOLCHAIN=local, so that this read looks no toolchain up.
	cmd.Env = Env(t, "GOTOOLCHAIN=local")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go env GOMODCACHE: %v", err)
	}
	u := filepath.ToSlash(filepath.Join(strings.TrimSpace(string(out)), "cache", "download"))
	if runtime.GOOS == "windows" {
		u = "/" + u // file:///C:/...
	}
	return append(env, "GOPROXY=file://"+u)
}

// Tools returns a folder holding the pinned tools for the toolchain under
// test, made and filled by build once for the test process, with Env and
// ToolProxy's variables; later calls return it. A failed build fails each
// caller with its error and FetchHint (G9). RunTests removes the folder at
// the end; in a test process whose TestMain did not call RunTests, Tools
// fails each caller.
func Tools(t testing.TB, build func(dir string, env []string) error) string {
	t.Helper()
	if !running {
		t.Fatalf("floortest.Tools needs floortest.RunTests in the package's TestMain, which removes the tools' folder")
	}
	// Computed outside the once, so that a skip or a failure of these helpers
	// ends the caller's own test and never the build.
	env := Env(t, ToolProxy(t)...)
	once.Do(func() {
		// Not t.TempDir, which is removed when the first caller's test ends.
		dir, err := os.MkdirTemp("", "gofloor-tools-")
		if err != nil {
			toolsErr = err
			return
		}
		made = dir
		toolsErr = build(dir, env)
		// Recorded only when build returned: a build that ended its goroutine
		// leaves no folder, and each caller fails.
		toolsDir = dir
	})
	if toolsErr != nil || toolsDir == "" {
		t.Fatalf("the pinned tools could not be built for %s with no network: %v\n%s", Toolchain(t), toolsErr, FetchHint)
	}
	return toolsDir
}

// RunTests runs m's tests, then removes the folder Tools made, and returns
// the exit code for os.Exit. A package that calls Tools calls it from its
// TestMain; Tools fails a test that runs without it.
func RunTests(m *testing.M) int {
	running = true
	code := m.Run()
	if made == "" {
		return code
	}
	// A folder left behind would stay in the temporary folder unseen, since
	// go test shows nothing of a package that passes; so it fails the process.
	if err := os.RemoveAll(made); err != nil {
		fmt.Fprintf(os.Stderr, "floortest: the pinned tools' folder could not be removed: %v\n", err)
		if code == 0 {
			code = 1
		}
	}
	return code
}
