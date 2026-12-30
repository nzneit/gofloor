package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
)

// startVar is set in the two processes of TestStartFloor: to first in the one the test starts, and
// to second in the floor that one starts.
const startVar = "FLOOR_TEST_START"

// beTheFloorOfStartTest makes this process, when startVar is set, one of the two floors of
// TestStartFloor, and does not return: the first starts this same program as the second, which
// prints its process ID and its arguments and exits with 7. It panics in a process that has the
// arguments of the second and not its environment, which would start one more, and so on without end.
func beTheFloorOfStartTest() {
	if len(os.Args) > 1 && os.Args[1] == "check" && os.Getenv(startVar) != "second" {
		panic("startFloor did not pass on the environment it was given")
	}
	switch os.Getenv(startVar) {
	case "first":
		exe, err := os.Executable()
		if err != nil {
			panic(err)
		}
		env := slices.DeleteFunc(os.Environ(), func(kv string) bool { return strings.HasPrefix(kv, startVar+"=") })
		code, err := startFloor(exe, []string{"check", "a b"}, append(env, startVar+"=second"))
		if err != nil {
			panic(err)
		}
		os.Exit(code)
	case "second":
		fmt.Printf("%d %q\n", os.Getpid(), os.Args[1:])
		os.Exit(7)
	}
}

// TestStartFloor: the program started gets the arguments, the environment and standard output, and
// its exit code comes back; on Unix it has the process ID of the one that started it, whose place it
// takes.
func TestStartFloor(t *testing.T) {
	var out, stderr strings.Builder
	cmd := exec.CommandContext(t.Context(), ownFile(t))
	cmd.Env, cmd.Stdout, cmd.Stderr = append(os.Environ(), startVar+"=first"), &out, &stderr
	err := cmd.Run()
	pid, args, _ := strings.Cut(out.String(), " ")
	if cmd.ProcessState.ExitCode() != 7 || args != `["check" "a b"]`+"\n" {
		t.Fatalf("%v, output %q, standard error:\n%s", err, out.String(), stderr.String())
	}
	started, inPlace := fmt.Sprint(cmd.Process.Pid), runtime.GOOS != "windows"
	if (pid == started) != inPlace {
		t.Errorf("process %s started, process %s answered", started, pid)
	}
}

// TestStartFloorFails: a file that is not there, and one that is no program, give the system's
// error with the file's name, and this process goes on.
func TestStartFloorFails(t *testing.T) {
	text := filepath.Join(t.TempDir(), "text"+floortest.ExeSuffix())
	if err := os.WriteFile(text, []byte("no program\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{text + "-not-there", text} {
		if code, err := startFloor(file, nil, os.Environ()); code != 0 || err == nil || !strings.Contains(err.Error(), filepath.Base(file)) {
			t.Errorf("%s: code %d, %v", file, code, err)
		}
	}
}
