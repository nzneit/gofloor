//go:build !unix

package tools

import "io/fs"

// ownedByCurrentUser reports whether fi is owned by the user running gofloor.
// On Windows, and on the systems Go does not call unix, the owner of the tools'
// folder and of a tool's file is not compared (8, "Where gofloor writes").
func ownedByCurrentUser(fs.FileInfo) bool { return true }
