package repo_test

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/repo"
)

const pathA, pathB, pathC = "example.com/r/internal/a", "example.com/r/internal/b", "example.com/r/n/internal/c"

// importing returns a file of package main that imports each of paths as _.
func importing(paths ...string) string {
	var b strings.Builder
	b.WriteString("package main\n\nimport (\n")
	for _, p := range paths {
		fmt.Fprintf(&b, "\t_ %q\n", p)
	}
	b.WriteString(")\n")
	return b.String()
}

// repoOf loads the repository of the module example.com/r with internal/a/a.go, its nested module
// n, example.com/r/n, with n/internal/c/c.go, and files written over them.
func repoOf(t *testing.T, files map[string]string) *repo.Repo {
	t.Helper()
	all := map[string]string{
		"go.mod":            "module example.com/r\n\ngo 1.26.0\n",
		"internal/a/a.go":   "package a\n",
		"n/go.mod":          "module example.com/r/n\n\ngo 1.26.0\n",
		"n/internal/c/c.go": "package c\n",
	}
	maps.Copy(all, files)
	r, err := repo.Load(floortest.WriteModule(t, all))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// TestInternalImports: an internal package of a module, by the test of the deadexport design's
// section 4.1, that another module of the repository imports, under the module that owns its path.
func TestInternalImports(t *testing.T) {
	for _, c := range []struct {
		name  string
		files map[string]string
		want  map[string][]string
	}{
		{"a nested module imports the root's", map[string]string{"n/main.go": importing(pathA)}, map[string][]string{".": {pathA}}},
		{
			"once each, sorted",
			map[string]string{"n/main.go": importing(pathB, pathA), "n/x.go": importing(pathA)},
			map[string][]string{".": {pathA, pathB}},
		},
		{"its own, and no element internal", map[string]string{"main.go": importing(pathA), "n/main.go": importing("example.com/r/internalx")}, nil},
		{"no module of r owns it", map[string]string{"n/main.go": importing("fmt", "other.example/internal/x")}, nil},
		{"the longest module path", map[string]string{"main.go": importing(pathC)}, map[string][]string{"n": {pathC}}},
		{"the root's path decides (4.1)", map[string]string{
			"internal/x/go.mod":           "module example.com/r/internal/x\n\ngo 1.26.0\n",
			"internal/x/shared/shared.go": "package shared\n",
			"main.go":                     importing("example.com/r/internal/x/shared"),
		}, map[string][]string{"internal/x": {"example.com/r/internal/x/shared"}}},
		{"internal stands above the root module: API (4.1)", map[string]string{
			"go.mod":           "module corp.example/internal/billing\n\ngo 1.26.0\n",
			"client/client.go": "package client\n",
			"n/main.go":        importing("corp.example/internal/billing/client"),
		}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := repo.InternalImports(repoOf(t, c.files)); !reflect.DeepEqual(got, c.want) {
				t.Errorf("InternalImports = %v, want %v", got, c.want)
			}
		})
	}
}

// TestAnImportInATaggedTestFileCounts: every Go file that gofloor searches counts, a test file
// behind a tag too (the deadexport design's section 4.2, item 4; Review Focus 5).
func TestAnImportInATaggedTestFileCounts(t *testing.T) {
	r := repoOf(t, map[string]string{"n/e2e_test.go": "//go:build e2e\n\n" + importing(pathA)})
	if got, want := repo.InternalImports(r), map[string][]string{".": {pathA}}; !reflect.DeepEqual(got, want) {
		t.Errorf("InternalImports = %v, want %v", got, want)
	}
}

// TestAFileThatDoesNotParseIsSkipped: a file whose import block does not parse, or that cannot be
// read, imports nothing (the deadexport design's section 6.3; V11); a body that does not parse is
// not read.
func TestAFileThatDoesNotParseIsSkipped(t *testing.T) {
	r := repoOf(t, map[string]string{
		"n/block.go": "package main\n\nimport (\n\t_ \"" + pathA + "\"\n\t_ \"unterminated\n)\n",
		"n/body.go":  importing(pathB) + "\nfunc main() {\n",
		"n/gone.go":  importing("example.com/r/internal/z"),
	})
	gone := filepath.Join(r.Modules[1].Dir, "gone.go")
	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(gone, 0o755); err != nil {
		t.Fatal(err)
	}
	if got, want := repo.InternalImports(r), map[string][]string{".": {pathB}}; !reflect.DeepEqual(got, want) {
		t.Errorf("InternalImports = %v, want %v", got, want)
	}
}

// TestAModuleWithNoPathOwnsNothing: a module whose go.mod cannot be read owns no package, and its
// files still count as importers; when it is the root, nothing is internal by the root's path (V26).
func TestAModuleWithNoPathOwnsNothing(t *testing.T) {
	r := repoOf(t, map[string]string{
		"n/go.mod":  "module example.com/r/n\n\ngo 1.26.0\n\ngo 1.27.0\n",
		"main.go":   importing(pathC),
		"n/main.go": importing(pathA),
	})
	if r.Modules[1].GoModErr == nil {
		t.Fatal("n's go.mod was read")
	}
	if got, want := repo.InternalImports(r), map[string][]string{".": {pathA}}; !reflect.DeepEqual(got, want) {
		t.Errorf("InternalImports = %v, want %v", got, want)
	}
	r = repoOf(t, map[string]string{
		"go.mod":                      "module example.com/r\n\ngo 1.26.0\n\ngo 1.27.0\n",
		"internal/x/go.mod":           "module example.com/r/internal/x\n\ngo 1.26.0\n",
		"internal/x/shared/shared.go": "package shared\n",
		"n/main.go":                   importing("example.com/r/internal/x/shared"),
	})
	if got := repo.InternalImports(r); got != nil {
		t.Errorf("InternalImports with the root's path not known = %v, want nil", got)
	}
}
