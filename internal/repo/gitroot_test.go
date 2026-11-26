package repo

import (
	"os"
	"path/filepath"
	"runtime"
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
		if got, ok, err := GitRoot(dir); err != nil || !ok || got != root {
			t.Errorf("GitRoot(%s) = %q, %v, %v; want %q, true, nil", dir, got, ok, err, root)
		}
	}
	// A .git that is a file, as a linked worktree has (H14, section 2).
	if err := os.Remove(filepath.Join(root, ".git")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".git"), []byte("gitdir: /elsewhere\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, ok, err := GitRoot(sub); err != nil || !ok || got != root {
		t.Errorf("with a .git file: %q, %v, %v", got, ok, err)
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
	if got, ok, err := GitRoot(dir); err != nil || ok || got != "" {
		t.Errorf("GitRoot(%s) = %q, %v, %v; want \"\", false, nil", dir, got, ok, err)
	}
}

// TestGitRootStopsWhereItCannotLook: a folder on the walk that cannot be
// searched stops the walk with its error, so that no repository above it is
// taken for the module's.
func TestGitRootStopsWhereItCannotLook(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("root can search a folder with mode 000, and Windows ignores the mode, so a folder that cannot be searched cannot be made here")
	}
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	locked := filepath.Join(root, "locked")
	sub := filepath.Join(locked, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(locked, 0o755); err != nil {
			t.Errorf("restoring the mode of %s: %v", locked, err)
		}
	})
	if got, ok, err := GitRoot(sub); err == nil || ok || got != "" {
		t.Errorf("GitRoot(%s) = %q, %v, %v; want \"\", false and the system's error", sub, got, ok, err)
	}
}

// TestGitRootAcceptsALink: a .git that is a symbolic link to a folder is a root
// (Z5).
func TestGitRootAcceptsALink(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	if err := os.Mkdir(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "gitdir")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(repo, ".git")); err != nil {
		t.Skipf("this system refuses a symbolic link: %v", err)
	}
	if got, ok, err := GitRoot(repo); err != nil || !ok || got != repo {
		t.Errorf("GitRoot(%s) = %q, %v, %v; want %q, true, nil", repo, got, ok, err, repo)
	}
}
