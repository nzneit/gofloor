package repo

import (
	"os"
	"path/filepath"
)

// GitRoot returns the nearest folder at or above dir that holds an entry named
// .git, a folder, a file or a link, and true; dir itself included. False when
// the walk reaches the filesystem root with none (G71; H14, section 2).
func GitRoot(dir string) (string, bool) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", false
	}
	for {
		if _, err := os.Lstat(filepath.Join(abs, ".git")); err == nil {
			return abs, true
		}
		parent := filepath.Dir(abs)
		if parent == abs {
			return "", false
		}
		abs = parent
	}
}
