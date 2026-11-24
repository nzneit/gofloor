package tools_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/tools"
)

// TestMain runs the tests through floortest.RunTests, which removes the
// pinned tools' folder at the end; or, when this test binary is started as
// the stand-in go of TestGolangciLintsTargetIsTheToolchain, it is that
// stand-in and runs no test.
func TestMain(m *testing.M) {
	if log, ok := os.LookupEnv("FLOOR_TEST_STANDIN_LOG"); ok && strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe") == "go" {
		os.Exit(standInGo(log))
	}
	os.Exit(floortest.RunTests(m))
}

// standInGo appends to the file log the value of GOSECGOVERSION in this
// process's environment, then runs the go that FLOOR_TEST_REAL_GO names with
// this process's arguments and standard streams, and returns its exit code.
// It returns 1, saying why on standard error, when the line cannot be written
// or that go cannot run, so that the go command golangci-lint started fails.
func standInGo(log string) int {
	line := "GOSECGOVERSION unset"
	if v, ok := os.LookupEnv("GOSECGOVERSION"); ok {
		line = "GOSECGOVERSION=" + v
	}
	f, err := os.OpenFile(log, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
	if err == nil {
		_, err = f.WriteString(line + "\n")
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "stand-in go:", err)
		return 1
	}
	realGo := os.Getenv("FLOOR_TEST_REAL_GO")
	cmd := exec.Command(realGo, os.Args[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	// The environment is this process's, but for GOROOT: Pinned.Run gives the
	// tool the folder of the module's toolchain as GOROOT, and here that is
	// the fake folder that holds only this stand-in, where the real go would
	// find no standard library. The real go gets its own folder, two levels
	// above its file.
	env := []string{"GOROOT=" + filepath.Dir(filepath.Dir(realGo))}
	for _, e := range os.Environ() {
		if name, _, _ := strings.Cut(e, "="); name != "GOROOT" && !(runtime.GOOS == "windows" && strings.EqualFold(name, "GOROOT")) {
			env = append(env, e)
		}
	}
	cmd.Env = env
	err = cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &exit) && exit.ExitCode() >= 0:
		return exit.ExitCode()
	}
	fmt.Fprintln(os.Stderr, "stand-in go:", err)
	return 1
}

// builtTools gives the folder of the pinned tools for the toolchain under test,
// built once.
func builtTools(t *testing.T) string {
	t.Helper()
	return floortest.Tools(t, func(dir string, env []string) error {
		for _, tool := range ledger.Embedded().Tools {
			g := tools.Go{Dir: dir, Toolchain: floortest.Toolchain(t), Env: env}
			if _, err := tools.Build(context.Background(), g, dir, tool); err != nil {
				return err
			}
		}
		return nil
	})
}

// moduleGo gives the Go command of a new module whose go.mod names the
// toolchain under test as floortest.Fixture writes it.
func moduleGo(t *testing.T, env []string) tools.Go {
	t.Helper()
	tc := floortest.Toolchain(t)
	goLine := "go 1.26.0\n"
	if tc != "go1.26.0" {
		goLine += "\ntoolchain " + tc + "\n"
	}
	dir := floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/m\n\n" + goLine, "main.go": "package main\n\nfunc main() {}\n"})
	return tools.Go{Dir: dir, Toolchain: tc, Env: env}
}

// exe is the suffix of an executable on this host.
func exe() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

// standIn puts at path a symbolic link to this test binary, or on Windows,
// where a link may be refused, a copy of it, making path's folder first.
func standIn(t *testing.T, path string) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		data, err := os.ReadFile(self)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, path, string(data))
		return
	}
	if err := os.Symlink(self, path); err != nil {
		t.Fatal(err)
	}
}

// writeFile writes content to path, failing the test on an error.
func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// readFile returns what path holds, failing the test on an error.
func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
