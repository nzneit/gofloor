package floortest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// FetchHint is the two commands that fetch the pinned tools' modules into the
// machine's module cache, with a network (not tried; J30). A second copy of
// the ledger's pins, kept because floortest imports nothing of gofloor.
const FetchHint = `The machine's module cache may lack a module of the pinned tools. With a network, these commands fetch them:
  go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 version
  go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 -version`

// The one build of the pinned tools in a test process (J31).
var (
	// running is set by RunTests before the tests run.
	running bool
	// once guards the build.
	once sync.Once
	// toolsDir is the folder Tools made for the build, which RunTests removes.
	toolsDir string
	// toolsErr is what build returned, or why the folder could not be made,
	// or, while build has not returned, that it did not.
	toolsErr error
)

// ToolProxy returns NAME=value entries for Env that let a Go command build
// gofloor's pinned tools with no network: GOPROXY names the download folder of
// the machine's module cache as one file proxy (tried on go1.27.3), and when
// the toolchain under test is not the running Go, PATH begins with a link to
// it, as ModuleProxy's does.
func ToolProxy(tb testing.TB) []string {
	tb.Helper()
	cache := machineModCache(tb)
	env := toolchainFirst(tb, func(testing.TB) string { return cache })
	return append(env, "GOPROXY="+fileURL(filepath.Join(cache, "cache", "download")))
}

// Tools returns a folder holding the pinned tools for the toolchain under
// test, made and filled by build once for the test process, with Env and
// ToolProxy's variables; later calls return it. A failed build fails each
// caller with its error and FetchHint (J30). RunTests removes the folder at
// the end; in a test process whose TestMain did not call RunTests, Tools
// fails each caller.
func Tools(tb testing.TB, build func(dir string, env []string) error) string {
	tb.Helper()
	if !running {
		tb.Fatalf("floortest.Tools needs floortest.RunTests in the package's TestMain, which removes the tools' folder")
	}
	// Computed outside the once, so that a skip or a failure of these helpers
	// ends the caller's own test and never the build.
	env := Env(tb, ToolProxy(tb)...)
	once.Do(func() {
		// Not t.TempDir, which is removed when the first caller's test ends.
		dir, err := os.MkdirTemp("", "gofloor-tools-") //nolint:usetesting // the folder must outlive the first caller's test; RunTests removes it
		if err != nil {
			toolsErr = err
			return
		}
		toolsDir = dir
		// Replaced when build returns: a build that ends its goroutine, as a
		// call of t.Fatalf in it does, leaves this cause for each later caller.
		toolsErr = errors.New("the build did not return: it ended its goroutine")
		toolsErr = build(dir, env)
	})
	if toolsErr != nil {
		tb.Fatalf("the pinned tools could not be built for %s with no network: %v\n%s", Toolchain(tb), toolsErr, FetchHint)
	}
	return toolsDir
}

// RunTests runs m's tests, then removes the folder Tools made, and returns
// the exit code for os.Exit. A package that calls Tools calls it from its
// TestMain; Tools fails a test that runs without it.
func RunTests(m *testing.M) int {
	running = true
	code := m.Run()
	if toolsDir == "" {
		return code
	}
	// A file that has just run can refuse its removal for a moment, as on
	// Windows, so the removal is tried again for up to 2 s, as the testing
	// package does for its own folders.
	deadline := time.Now().Add(2 * time.Second)
	err := os.RemoveAll(toolsDir)
	for err != nil && time.Now().Before(deadline) {
		time.Sleep(100 * time.Millisecond)
		err = os.RemoveAll(toolsDir)
	}
	// A folder left behind would stay in the temporary folder unseen, since
	// go test shows nothing of a package that passes; so it fails the process.
	if err != nil {
		fmt.Fprintf(os.Stderr, "floortest: the pinned tools' folder could not be removed: %v\n", err)
		if code == 0 {
			code = 1
		}
	}
	return code
}
