//go:build unix

package main

import (
	"io/fs"
	"syscall"
)

// startFloor starts the program file with args after its name and exactly env,
// in the folder and on the streams of this process, and gives its exit code.
// On Unix file takes this process's place, so it returns only when file could
// not start, with the system's error. Elsewhere file is a child, and it waits.
func startFloor(file string, args, env []string) (int, error) {
	return 0, &fs.PathError{Op: "exec", Path: file, Err: syscall.Exec(file, append([]string{file}, args...), env)}
}
