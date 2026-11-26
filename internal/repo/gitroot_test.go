package repo

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGitRootWalksUp(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{root, sub} {
		if got, ok := GitRoot(dir); !ok || got != root {
			t.Errorf("GitRoot(%s) = %q, %v; want %q", dir, got, ok, root)
		}
	}
	// A .git that is a file, as a linked worktree has (H14, section 2).
	if err := os.Remove(filepath.Join(root, ".git")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".git"), []byte("gitdir: /elsewhere\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, ok := GitRoot(sub); !ok || got != root {
		t.Errorf("with a .git file: %q, %v", got, ok)
	}
}

// TestGitRootWithoutARepository skips when a folder above the temporary folder
// holds .git, since then the walk must find that one instead of none.
func TestGitRootWithoutARepository(t *testing.T) {
	dir := t.TempDir()
	for p := dir; ; p = filepath.Dir(p) {
		if _, err := os.Lstat(filepath.Join(p, ".git")); err == nil {
			t.Skipf("a .git above the temporary folder (%s) makes this case impossible here", p)
		}
		if filepath.Dir(p) == p {
			break
		}
	}
	if got, ok := GitRoot(dir); ok || got != "" {
		t.Errorf("GitRoot(%s) = %q, %v; want \"\", false", dir, got, ok)
	}
}
