//go:build unix

package tools

import (
	"io/fs"
	"os"
	"syscall"
)

// ownedByCurrentUser reports whether fi, a tools' folder or a tool's file, is
// owned by the user running gofloor.
func ownedByCurrentUser(fi fs.FileInfo) bool {
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == os.Getuid()
}
