package repo

import (
	"errors"
	"os"
	"path/filepath"
)

// GitRoot returns the nearest folder at or above dir that holds an entry named
// .git, a folder, a file or a link, and true; dir itself included. False when
// the walk reaches the filesystem root with none (G71; H14, section 2). An
// error is returned, with no root, when dir cannot be made absolute or a folder
// on the walk cannot be inspected; the walk then stops and decides nothing.
func GitRoot(dir string) (root string, ok bool, err error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", false, err
	}
	for {
		_, err := os.Lstat(filepath.Join(abs, ".git"))
		switch {
		case err == nil:
			return abs, true, nil
		case !errors.Is(err, os.ErrNotExist):
			return "", false, err
		}
		parent := filepath.Dir(abs)
		if parent == abs {
			return "", false, nil
		}
		abs = parent
	}
}
