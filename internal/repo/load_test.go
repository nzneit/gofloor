package repo

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// writeTree writes files (slash path -> content) under a new temporary folder and returns it.
func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestLoad(t *testing.T) {
	root := writeTree(t, map[string]string{
		"go.mod":            "module example.com/root\n\ngo 1.26.0\n\nignore ./gen\n\nignore build\n",
		"go.sum":            "",
		"floor.json":        "{}",
		"main.go":           "package main\n",
		"_util.go":          "package main\n",
		"a/a.go":            "package a\n",
		"a/build/b.go":      "package build\n",
		"gen/gen.go":        "package gen\n",
		"_old/old.go":       "package old\n",
		"_old/inner/go.mod": "module example.com/inner\n\ngo 1.26.0\n",
		".git/HEAD":         "ref: refs/heads/main\n",
		".hidden/h.go":      "package hidden\n",
		"testdata/x.go":     "package x\n",
		"testdata/m/go.mod": "module example.com/m\n\ngo 1.26.0\n",
		"vendor/v/v.go":     "package v\n",
		"tools/go.mod":      "module example.com/root/tools\n\ngo 1.26.0\n\nignore ./skipme\n",
		"tools/tools.go":    "package tools\n",
		"tools/floor.json":  "{}",
		"tools/skipme/s.go": "package skipme\n",
		"empty/go.mod":      "module example.com/root/empty\n\ngo 1.26.0\n",
		"docs/notes.txt":    "notes\n",
	})
	r, err := Load(filepath.Join(root, "a"))
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, m := range r.Modules {
		paths = append(paths, m.Path)
	}
	if want := []string{".", "empty", "tools"}; !slices.Equal(paths, want) {
		t.Fatalf("module paths = %v, want %v", paths, want)
	}
	rm, em, tm := r.Modules[0], r.Modules[1], r.Modules[2]
	if rm.Dir != root || !rm.HasGoSum || !rm.HasFloorJSON {
		t.Errorf("root module = %+v", rm)
	}
	if want := []string{"_util.go", "a/a.go", "main.go"}; !slices.Equal(rm.GoFiles, want) {
		t.Errorf("root GoFiles = %v, want %v", rm.GoFiles, want)
	}
	if !slices.Equal(tm.GoFiles, []string{"tools.go"}) || !tm.HasFloorJSON || tm.HasGoSum {
		t.Errorf("tools module = %+v", tm)
	}
	if len(em.GoFiles) != 0 {
		t.Errorf("empty module GoFiles = %v", em.GoFiles)
	}
	want := []Skip{
		{".hidden", false, "the folder's name begins with a dot"},
		{"_old", false, "the folder's name begins with an underscore"},
		{"_old/inner", true, "it is inside _old, which is not searched"},
		{"a/build", false, "an ignore line in go.mod names it"},
		{"gen", false, "an ignore line in go.mod names it"},
		{"testdata/m", true, "it is inside testdata, which is not searched"},
		{"tools/skipme", false, "an ignore line in tools/go.mod names it"},
	}
	if !reflect.DeepEqual(r.Skipped, want) {
		t.Errorf("Skipped =\n%v\nwant\n%v", r.Skipped, want)
	}
}

func TestLoadFromANestedModuleFolder(t *testing.T) {
	root := writeTree(t, map[string]string{
		"go.mod": "module example.com/root\n\ngo 1.26.0\n", "main.go": "package main\n",
		"tools/go.mod": "module example.com/root/tools\n\ngo 1.26.0\n", "tools/t.go": "package tools\n",
	})
	r, err := Load(filepath.Join(root, "tools"))
	if err != nil || len(r.Modules) != 1 || r.Modules[0].Dir != filepath.Join(root, "tools") || r.Modules[0].Path != "." {
		t.Fatalf("Load(tools) = %+v, %v; want the tools module alone as the root module", r, err)
	}
}

// skipIfGoModAbove skips t when a folder at or above dir holds a go.mod.
func skipIfGoModAbove(t *testing.T, dir string) {
	t.Helper()
	for d := dir; ; {
		path := filepath.Join(d, "go.mod")
		if fi, err := os.Stat(path); err == nil && !fi.IsDir() {
			t.Skipf("a go.mod above the temporary folder (%s) makes this case impossible here", path)
		}
		parent := filepath.Dir(d)
		if parent == d {
			return
		}
		d = parent
	}
}

func TestLoadWithoutGoMod(t *testing.T) {
	dir := t.TempDir()
	skipIfGoModAbove(t, dir)
	_, err := Load(dir)
	if err == nil || !strings.Contains(err.Error(), "no go.mod in ") {
		t.Fatalf("Load in a folder with no go.mod above: %v", err)
	}
}

func TestLoadKeepsAModuleWhoseGoModCannotBeParsed(t *testing.T) {
	root := writeTree(t, map[string]string{
		"go.mod": "module example.com/root\n\ngo 1.26.0\n", "main.go": "package main\n",
		"bad/go.mod": "module example.com/root/bad\n\ngo 1.26.0\n\ngo 1.27.0\n", "bad/b.go": "package bad\n",
	})
	r, err := Load(root)
	if err != nil || len(r.Modules) != 2 || r.Modules[1].GoModErr == nil {
		t.Fatalf("Load = %+v, %v; want the bad module listed with GoModErr", r, err)
	}
	if got := r.Modules[1].GoModErr.Error(); !strings.HasPrefix(got, "line ") {
		t.Errorf("GoModErr = %q, want the parser's own error, which begins with \"line \"", got)
	}
}

// makeUnreadable takes every permission from each folder of rels, slash paths
// under root, and gives them back when t ends. It skips t where that does not
// stop a read of the folder.
func makeUnreadable(t *testing.T, root string, rels ...string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("permission bits do not stop a read of a folder on Windows")
	}
	for _, rel := range rels {
		dir := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.Chmod(dir, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := os.Chmod(dir, 0o700); err != nil {
				t.Error(err)
			}
		})
		if _, err := os.ReadDir(dir); err == nil {
			t.Skipf("the folder %s can still be read at mode 0, as it can for root", dir)
		}
	}
}

func TestLoadListsAnUnreadableSkippedFolder(t *testing.T) {
	root := writeTree(t, map[string]string{
		"go.mod": "module example.com/root\n\ngo 1.26.0\n", "a.go": "package a\n",
		".data/x.txt": "x\n", "_old/b.go": "package old\n", "_old/priv/c.go": "package priv\n",
	})
	makeUnreadable(t, root, ".data", "_old/priv")
	r, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []Skip{
		{".data", false, "the folder's name begins with a dot, and it cannot be read"},
		{"_old", false, "the folder's name begins with an underscore"},
		{"_old/priv", false, "it is inside _old, which is not searched, and it cannot be read"},
	}
	if !reflect.DeepEqual(r.Skipped, want) {
		t.Errorf("Skipped =\n%v\nwant\n%v", r.Skipped, want)
	}
}

func TestLoadStopsOnAnUnreadableSearchedFolder(t *testing.T) {
	root := writeTree(t, map[string]string{
		"go.mod": "module example.com/root\n\ngo 1.26.0\n", "a.go": "package a\n", "pkg/b.go": "package pkg\n",
	})
	makeUnreadable(t, root, "pkg")
	if r, err := Load(root); err == nil {
		t.Fatalf("Load = %+v, nil; want the error of the folder pkg, which cannot be read", r)
	}
}

func TestBuildFiles(t *testing.T) {
	m := &Module{GoFiles: []string{"_x.go", ".h.go", "a.go", "sub/_y.go", "sub/b_test.go", "sub/.z.go"}}
	if got, want := m.BuildFiles(), []string{"a.go", "sub/b_test.go"}; !slices.Equal(got, want) {
		t.Fatalf("BuildFiles = %q, want %q", got, want)
	}
}
