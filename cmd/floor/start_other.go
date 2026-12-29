//go:build !unix

package main

import (
	"errors"
	"os"
	"os/exec"
)

// startFloor starts the program file with args after its name and exactly env,
// in the folder and on the streams of this process, and gives its exit code.
// On Unix file takes this process's place, so it returns only when file could
// not start, with the system's error. Elsewhere file is a child, and it waits.
func startFloor(file string, args, env []string) (int, error) {
	cmd := exec.Command(file, args...)
	cmd.Env, cmd.Stdin, cmd.Stdout, cmd.Stderr = env, os.Stdin, os.Stdout, os.Stderr
	err := cmd.Run()
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		return exit.ExitCode(), nil
	}
	return 0, err
}
