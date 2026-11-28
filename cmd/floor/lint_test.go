package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/tools"
)

// golangciOf is the ledger's golangci-lint.
func golangciOf(t *testing.T) ledger.Tool {
	t.Helper()
	tool, ok := ledger.Embedded().Tool("golangci-lint")
	if !ok {
		t.Fatal("the ledger pins no golangci-lint")
	}
	return tool
}

// TestTheAssembledConfigurationIsValid: run ignores a key it does not know, so config verify checks
// the configuration of the ledger in use (8, mechanic 3; tried on go1.26.0 and go1.27.3).
func TestTheAssembledConfigurationIsValid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, checks.LintConfig(ledger.Embedded()), 0o644); err != nil {
		t.Fatal(err)
	}
	g := tools.Go{Dir: floortest.Fixture(t, "clean"), Toolchain: floortest.Toolchain(t), Env: floortest.Env(t)}
	out, err := tools.Pinned{Dir: builtTools(t)}.Run(context.Background(), g, golangciOf(t), "config", "verify", "--config", path)
	if err != nil || out.Code != 0 || out.Stdout != "" || out.Stderr != "" {
		t.Fatalf("config verify: %+v, %v", out, err)
	}
}

// TestAnAdoptersGolangciFileChangesNothing is Review Focus 3: with gofloor's own configuration
// no configuration file of the module is read (tried on go1.26.0 and go1.27.3).
func TestAnAdoptersGolangciFileChangesNothing(t *testing.T) {
	dir := floortest.Fixture(t, "errcheck")
	if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), []byte("version: \"2\"\nlinters:\n  default: none\n  enable:\n    - govet\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check")
	if code != 1 || !strings.Contains(out, "\n    errcheck.go:7:14  Error return value of `os.WriteFile` is not checked\n") || strings.Contains(out, "govet") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestNoUserCacheFolderStopsLint: lint is error with the cause, exit code 2 (W6).
func TestNoUserCacheFolderStopsLint(t *testing.T) {
	var out strings.Builder
	inv := testInvocation(t, "", floortest.Fixture(t, "clean"), ledger.Embedded(), floortest.Env(t), &out, "check", "lint")
	inv.cacheDirErr, inv.toolsDir = errors.New("neither $XDG_CACHE_HOME nor $HOME are defined"), ""
	code := run(context.Background(), inv)
	got := out.String()
	if code != 2 || !strings.Contains(got, "\nlint              error   0.0 s   golangci-lint could not be had\n") ||
		!strings.Contains(got, "\n  golangci-lint could not be had: gofloor has no cache folder: neither $XDG_CACHE_HOME nor $HOME are defined\n") ||
		lastLine(got) != "Result: ERROR (lint)" {
		t.Fatalf("code %d, output:\n%s", code, got)
	}
}

// TestAToolThatCannotBeBuilt: with no tool built and the module proxy off, lint is error with
// the Go command's output (4.4; tried on go1.27.3).
func TestAToolThatCannotBeBuilt(t *testing.T) {
	var out strings.Builder
	inv := testInvocation(t, floortest.CacheFolder(t, floortest.Records(t, "fixed"), testNow), floortest.Fixture(t, "clean"), ledger.Embedded(),
		floortest.Env(t), &out, "check", "lint")
	inv.toolsDir = floortest.ToolsDir(t)
	code := run(context.Background(), inv)
	got := out.String()
	if code != 2 || !strings.Contains(got, "golangci-lint could not be had") || !strings.Contains(got, "could not be built with "+floortest.Toolchain(t)) ||
		!strings.Contains(got, "module lookup disabled by GOPROXY=off") {
		t.Fatalf("code %d, output:\n%s", code, got)
	}
}

// TestTheFetchHintNamesThePins: floortest's second copy of the pins agrees with the ledger.
func TestTheFetchHintNamesThePins(t *testing.T) {
	hint := floortest.FetchHint
	for _, tool := range ledger.Embedded().Tools {
		if !strings.Contains(hint, "go run "+tool.Package+"@"+tool.Version+" ") {
			t.Errorf("FetchHint does not name %s@%s", tool.Package, tool.Version)
		}
	}
}

// TestOneSuppressionForTwoRulesOnOneLine is Review Focus 4: one suppression names both formatters
// that report one line; the run passes and counts it under each name
// (tried on go1.26.0 and go1.27.3).
func TestOneSuppressionForTwoRulesOnOneLine(t *testing.T) {
	spaced := "package main\n\nvar   spaced = 1%s\n\nvar _ = spaced\n"
	dir := floortest.Fixture(t, "clean")
	write := func(suppression string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "spaced.go"), []byte(fmt.Sprintf(spaced, suppression)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("")
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "lint")
	if code != 1 || !strings.Contains(out, "\n  gofumpt (1): ") || !strings.Contains(out, "\n  goimports (1): ") ||
		strings.Count(out, "\n    spaced.go:3:1  File is not properly formatted\n") != 2 {
		t.Fatalf("without the suppression: code %d, output:\n%s", code, out)
	}
	write(" //nolint:gofumpt,goimports // the spaces are this test's subject")
	code, out = runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "lint")
	if code != 0 || !strings.HasSuffix(out, "\nSuppressions in this repo: 2\n  gofumpt 1\n  goimports 1\nResult: PASS\n") {
		t.Fatalf("with the suppression: code %d, output:\n%s", code, out)
	}
}

// TestAHandWrittenFileThatSaysDoNotEditKeepsUnparam: unparam skips every function of a file whose
// first comment holds the phrase of a generated file's header, or the words do not edit in
// capitals, anywhere; so the row's silencer reports such a comment in a file that is not generated.
func TestAHandWrittenFileThatSaysDoNotEditKeepsUnparam(t *testing.T) {
	dir := floortest.Fixture(t, "unparam")
	path := filepath.Join(dir, "greet.go")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	header := "// Package greet says hello. DO NOT EDIT the greeting without asking.\n"
	if err := os.WriteFile(path, append([]byte(header), content...), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "lint")
	want := "\n    greet.go:1:1  comment `// Package greet says hello. DO NOT EDIT the greeting without asking.` silences unparam" +
		" outside //nolint; delete it, or suppress with //nolint:unparam // <reason> at the end of the line it is for\n"
	if code != 1 || !strings.Contains(out, want) || strings.Contains(out, "format - loud is unused") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}
