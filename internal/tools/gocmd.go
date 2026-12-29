// Package tools runs programs for gofloor: the Go command under one exact
// toolchain, in the environment a check needs, and the pinned tools that it
// builds with the Go command; it tells an exit code apart from a program that
// could not start or a tool that could not be had.
package tools

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Output is what one run of a program gave. Code is its exit code, or -1 when
// it could not start or a signal stopped it, and Err then says why. A non-zero
// Code alone is not an error.
type Output struct {
	Stdout, Stderr string
	Code           int
	Err            error
}

// Printed returns what the program printed as lines, standard error first and
// then standard output, without the empty lines at the end of either.
func (o Output) Printed() []string {
	var lines []string
	for _, s := range []string{o.Stderr, o.Stdout} {
		var own []string
		for line := range strings.Lines(s) {
			own = append(own, strings.TrimSuffix(line, "\n"))
		}
		for len(own) > 0 && own[len(own)-1] == "" {
			own = own[:len(own)-1]
		}
		lines = append(lines, own...)
	}
	return lines
}

// ExecFunc starts argv[0] with the rest of argv in folder dir with exactly
// env, waits for it, and gives what it printed. Tests pass a fake.
type ExecFunc func(ctx context.Context, dir string, env []string, argv []string) Output

// RealExec is the ExecFunc that starts a real process; argv[0] is looked up on
// this process's PATH, where go tool and go test put their own Go first.
func RealExec(ctx context.Context, dir string, env []string, argv []string) Output {
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = dir
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	out := Output{Stdout: stdout.String(), Stderr: stderr.String()}
	var exit *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exit) && exit.ExitCode() >= 0:
		out.Code = exit.ExitCode()
	default:
		// It could not start, or a signal stopped it (ExitCode is then -1).
		out.Code, out.Err = -1, err
	}
	return out
}

// Go is the Go command for one module: run in Dir under exactly Toolchain, on
// top of the machine's environment Env, with the variables every mode sets in
// place of Env's: GOTOOLCHAIN=Toolchain, GOWORK=off, GOFLAGS=-buildvcs=false,
// GOEXPERIMENT="," and GOFIPS140=off (M1), and PWD=Dir, so that the Go command
// names Dir as gofloor does. ToolFile is no mode: it sets only the variables its
// comment names. A nil Exec means RealExec.
type Go struct {
	Dir, Toolchain string
	Env            []string
	Exec           ExecFunc
}

// Plain runs go with args, adding only the variables every mode sets: for
// tidy, version and the fetch.
func (g Go) Plain(ctx context.Context, args ...string) Output {
	return g.run(ctx, g.env(), args)
}

// Analyse runs go with args for the target, with GOOS=linux, GOARCH=amd64,
// GOAMD64=v1 and CGO_ENABLED=0 in place of whatever Env holds (5, rule 5).
func (g Go) Analyse(ctx context.Context, args ...string) Output {
	return g.run(ctx, g.env("GOOS=linux", "GOARCH=amd64", "GOAMD64=v1", "CGO_ENABLED=0"), args)
}

// OnHost runs go with args for this host: GOOS and GOARCH are the host's,
// CGO_ENABLED is 1 when cgo is true, else 0, and GOAMD64=v1 and GOARM64=v8.0,
// the lowest levels of amd64 and arm64, each in place of whatever Env holds
// (section 5, rule 6; section 8). The level variables of other architectures,
// such as GORISCV64, GOPPC64, GOARM and GO386, pass through as Env holds them.
func (g Go) OnHost(ctx context.Context, cgo bool, args ...string) Output {
	return g.run(ctx, g.hostEnv(cgo), args)
}

// Probe returns nil only when go version printed exactly
// "go version <Toolchain> <os>/<arch>" for this host (8, mechanic 2).
// Otherwise the error's first line says the toolchain could not be had, and
// its other lines are what go version printed, standard error first.
func (g Go) Probe(ctx context.Context) error {
	out := g.Plain(ctx, "version")
	if out.Code == 0 && out.Stdout == "go version "+g.Toolchain+" "+runtime.GOOS+"/"+runtime.GOARCH+"\n" {
		return nil
	}
	return failure("the toolchain "+g.Toolchain+" could not be had", out)
}

// CCWorks returns true when the host has a working C compiler: the words of go
// env CC, split as the Go command splits them, run with --version, exit 0
// within 30 seconds (C10). Both commands get OnHost's environment with cgo on.
func (g Go) CCWorks(ctx context.Context) bool {
	env := g.hostEnv(true)
	out := g.run(ctx, env, []string{"env", "CC"})
	if out.Code != 0 {
		return false
	}
	words, err := splitQuoted(out.Stdout)
	if err != nil || len(words) == 0 {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	return g.exec()(ctx, g.Dir, env, append(words, "--version")).Code == 0
}

// Fetch fetches the module's dependencies into the module cache and writes
// nothing in the module's folder. It returns nil when the Go command exits 0.
// Otherwise the error's first line reads "the dependencies of this module
// could not be fetched", and its other lines are what the Go command printed,
// standard error first, or the system's error when the temporary folder
// cannot be made or made absolute, or go.mod or go.sum cannot be read or
// copied (M2). The error holds paths as the system gives them; the caller
// escapes them, and a line break in a path splits a line.
func (g Go) Fetch(ctx context.Context) error {
	const cause = "the dependencies of this module could not be fetched"
	// Plain go mod download writes go.sum in the module's folder (M2), so it
	// reads a copy of go.mod and go.sum in a temporary folder through
	// -modfile, which takes its go.sum from beside the copy of go.mod.
	tmp, err := os.MkdirTemp("", "gofloor-fetch-")
	if err != nil {
		return failure(cause, Output{Code: -1, Err: err})
	}
	// A folder left behind in the system's temporary folder changes nothing
	// gofloor reports, so a failure to remove it is not one.
	defer func(dir string) { _ = os.RemoveAll(dir) }(tmp)
	// A relative TMPDIR gives a relative folder, which the Go command, run in
	// the module's folder, would read from there.
	if tmp, err = filepath.Abs(tmp); err != nil {
		return failure(cause, Output{Code: -1, Err: err})
	}
	for _, name := range []string{"go.mod", "go.sum"} {
		data, err := os.ReadFile(filepath.Join(g.Dir, name))
		if name == "go.sum" && errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err == nil {
			err = os.WriteFile(filepath.Join(tmp, name), data, 0o644)
		}
		if err != nil {
			return failure(cause, Output{Code: -1, Err: err})
		}
	}
	out := g.Plain(ctx, "mod", "download", "-modfile="+filepath.Join(tmp, "go.mod"))
	if out.Code == 0 {
		return nil
	}
	return failure(cause, out)
}

// NoPathError is ToolFile's error when the Go command exits with 0 and prints
// no absolute path, as it can while another Go command builds the same tool:
// the caller may ask again.
type NoPathError struct{ error }

// ToolFile has the Go command build pkg, a tool that the module of g.Dir pins,
// under g.Toolchain, and returns the file's absolute path; pkg does not run.
// The Go command gets g.Env but for GOTOOLCHAIN, an empty GOROOT and PWD, so
// that it finds the pin as the go tool that a person runs does. The error says
// that there is no file, then what the Go command printed.
func (g Go) ToolFile(ctx context.Context, pkg string) (string, error) {
	env := g.with([]string{"GOTOOLCHAIN=" + g.Toolchain, "GOROOT=", "PWD=" + g.Dir})
	out := g.run(ctx, env, []string{"tool", "-n", pkg})
	file := strings.TrimSuffix(out.Stdout, "\n")
	if out.Code == 0 && filepath.IsAbs(file) {
		return file, nil
	}
	err := failure("go tool -n "+pkg+" gave no file under "+g.Toolchain, out)
	if out.Code == 0 {
		return "", NoPathError{err}
	}
	return "", err
}

// exec returns g.Exec, or RealExec when it is nil.
func (g Go) exec() ExecFunc {
	if g.Exec == nil {
		return RealExec
	}
	return g.Exec
}

// run runs go with args in g.Dir with exactly env.
func (g Go) run(ctx context.Context, env []string, args []string) Output {
	return g.exec()(ctx, g.Dir, env, append([]string{"go"}, args...))
}

// hostEnv is the environment of OnHost.
func (g Go) hostEnv(cgo bool) []string {
	enabled := "CGO_ENABLED=0"
	if cgo {
		enabled = "CGO_ENABLED=1"
	}
	return g.env("GOOS="+runtime.GOOS, "GOARCH="+runtime.GOARCH, enabled, "GOAMD64=v1", "GOARM64=v8.0")
}

// env returns g.Env without the entries whose names every mode sets or own
// sets, followed by the variables every mode sets and then own.
func (g Go) env(own ...string) []string {
	// The Go command takes its working folder from os.Getwd: on Unix, that
	// returns PWD when PWD names that folder, and else the path with symbolic
	// links resolved; on Windows it never reads PWD. os/exec sets PWD only for
	// a nil environment. So PWD names g.Dir, and the Go command names that
	// folder as gofloor spells it, a symbolic link included.
	return g.with(append([]string{
		"GOTOOLCHAIN=" + g.Toolchain, "GOWORK=off", "GOFLAGS=-buildvcs=false",
		"GOEXPERIMENT=,", "GOFIPS140=off", "PWD=" + g.Dir,
	}, own...))
}

// with returns g.Env without the entries whose names set sets, followed by set.
func (g Go) with(set []string) []string {
	env := make([]string, 0, len(g.Env)+len(set))
	for _, e := range g.Env {
		if !setsName(set, name(e)) {
			env = append(env, e)
		}
	}
	return append(env, set...)
}

// setsName reports whether one of the entries of set names n; names are
// compared without case on Windows, as its environment does.
func setsName(set []string, n string) bool {
	for _, s := range set {
		if name(s) == n || runtime.GOOS == "windows" && strings.EqualFold(name(s), n) {
			return true
		}
	}
	return false
}

// name returns the name of the environment entry e, the text before its first
// "=".
func name(e string) string {
	n, _, _ := strings.Cut(e, "=")
	return n
}

// failure returns an error whose first line is first and whose other lines
// are each line out printed (Output.Printed), with two spaces before it,
// followed by out.Err when the program could not start or a signal stopped it.
func failure(first string, out Output) error {
	var b strings.Builder
	b.WriteString(first)
	for _, line := range out.Printed() {
		b.WriteString("\n  " + line)
	}
	if out.Err != nil {
		b.WriteString("\n  " + out.Err.Error())
	}
	return errors.New(b.String())
}

// splitQuoted splits s into words as the Go command splits the value of CC
// (cmd/internal/quoted.Split): words are separated by spaces, tabs and line
// endings, and a word that begins with a double or a single quote runs to the
// next such quote, without escapes. Errors: a quote left open.
func splitQuoted(s string) ([]string, error) {
	var words []string
	for {
		s = strings.TrimLeft(s, " \t\n\r")
		if s == "" {
			return words, nil
		}
		if q := s[0]; q == '"' || q == '\'' {
			end := strings.IndexByte(s[1:], q)
			if end < 0 {
				return nil, fmt.Errorf("unterminated %c string", q)
			}
			words = append(words, s[1:1+end])
			s = s[2+end:]
			continue
		}
		end := strings.IndexAny(s, " \t\n\r")
		if end < 0 {
			end = len(s)
		}
		words = append(words, s[:end])
		s = s[end:]
	}
}
