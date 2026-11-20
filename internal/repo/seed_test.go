package repo

import (
	"maps"
	"os"
	"path/filepath"
	"testing"
)

func TestSeed(t *testing.T) {
	files := map[string]string{
		"go.mod":   "module example.com/seed\n\ngo 1.26.0\n",
		"a.go":     "package seed\n",
		"sub/b.go": "package sub\n",
	}
	seedOf := func(files map[string]string) int64 {
		t.Helper()
		r, err := Load(writeTree(t, files))
		if err != nil {
			t.Fatal(err)
		}
		s, err := Seed(r.Modules[0])
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	if got := seedOf(files); got != 2023028137179116010 {
		t.Fatalf("Seed = %d, want 2023028137179116010", got)
	}
	more := maps.Clone(files)
	more["nested/go.mod"] = "module example.com/nested\n\ngo 1.26.0\n"
	more["nested/n.go"] = "package nested\n"
	more["testdata/t.go"] = "package t\n"
	more["_skip/s.go"] = "package skip\n"
	if got := seedOf(more); got != 2023028137179116010 {
		t.Errorf("nested modules or skipped folders changed the seed: %d", got)
	}
	changed := maps.Clone(files)
	changed["a.go"] = "package seed\n\n"
	if got := seedOf(changed); got != 491274762494242669 {
		t.Errorf("Seed after a change = %d, want 491274762494242669", got)
	}
	withSum := maps.Clone(files)
	withSum["go.sum"] = "example.com/x v1.0.0 h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=\n"
	if got := seedOf(withSum); got == 2023028137179116010 {
		t.Error("go.sum is not part of the seed")
	}
}

func TestSeedUnreadable(t *testing.T) {
	root := writeTree(t, map[string]string{
		"go.mod": "module example.com/seed\n\ngo 1.26.0\n",
		"a.go":   "package seed\n",
	})
	r, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, "a.go")); err != nil {
		t.Fatal(err)
	}
	if s, err := Seed(r.Modules[0]); err == nil {
		t.Errorf("Seed of a module whose Go file is gone = %d, want an error", s)
	}
}
