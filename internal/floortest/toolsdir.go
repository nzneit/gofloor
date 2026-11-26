package floortest

import (
	"os"
	"runtime"
	"testing"
)

// ToolsDir returns an empty folder for a test to give the pinned tools as
// their folder, or as the cache folder that holds it: t.TempDir(), made mode
// 0700 on Unix, as gofloor makes that folder. A temporary folder is made 0777,
// which a umask that lets group or others write leaves 0775, and the tools
// refuse a folder that others may write (8, "Where gofloor writes"). On Windows
// the mode is not set.
func ToolsDir(tb testing.TB) string {
	tb.Helper()
	dir := tb.TempDir()
	if runtime.GOOS == "windows" {
		return dir
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		tb.Fatalf("the tools' folder %s: %v", dir, err)
	}
	return dir
}
