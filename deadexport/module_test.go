package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// writeModule writes files, by slash path, into a new t.TempDir() and returns the folder;
// adds a go.mod of "module example.com/m" and "go 1.26.0" unless files hold one.
func writeModule(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	all := map[string]string{"go.mod": "module example.com/m\n\ngo 1.26.0\n"}
	maps.Copy(all, files)
	for name, text := range all {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// judge runs run in dir with targetEnv(), -root=example.com/m unless flags give a -root, flags
// and "./...", and gives the document it printed; fails t unless it exits 0 and prints exactly
// one document.
func judge(t *testing.T, dir string, flags ...string) document {
	t.Helper()
	var args []string
	if !slices.ContainsFunc(flags, func(f string) bool { return strings.HasPrefix(f, "-root") }) {
		args = append(args, "-root=example.com/m")
	}
	args = append(slices.Concat(args, flags), "./...")
	var stdout, stderr bytes.Buffer
	if code := run(dir, targetEnv(), args, &stdout, &stderr); code != 0 {
		t.Fatalf("run %q exited %d; standard error:\n%s", args, code, stderr.String())
	}
	dec := json.NewDecoder(&stdout)
	dec.DisallowUnknownFields()
	var d document
	if err := dec.Decode(&d); err != nil {
		t.Fatalf("the document does not decode: %v", err)
	}
	var more json.RawMessage
	if err := dec.Decode(&more); !errors.Is(err, io.EOF) {
		t.Fatalf("more than one document: %v", err)
	}
	return d
}

// targetEnv is this process's environment with GOOS=linux, GOARCH=amd64, GOAMD64=v1,
// CGO_ENABLED=0, GOFLAGS=-buildvcs=false, GOWORK=off and GOPROXY=off, as gofloor runs the
// program, so that each test holds on every host (V21).
func targetEnv() []string {
	// os/exec keeps the last value of a name, so these win over the process's own.
	return append(os.Environ(),
		"GOOS=linux", "GOARCH=amd64", "GOAMD64=v1", "CGO_ENABLED=0",
		"GOFLAGS=-buildvcs=false", "GOWORK=off", "GOPROXY=off")
}

// found gives each finding of d as "<slash path from dir>:<line>:<col> <name>", in the
// document's order: the form the tests compare.
func found(d document, dir string) []string {
	lines := make([]string, 0, len(d.Findings))
	for _, f := range d.Findings {
		file := f.File
		if rel, err := filepath.Rel(dir, f.File); err == nil {
			file = filepath.ToSlash(rel)
		}
		lines = append(lines, fmt.Sprintf("%s:%d:%d %s", file, f.Line, f.Col, f.Name))
	}
	return lines
}
