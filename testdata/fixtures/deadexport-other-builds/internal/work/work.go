// Package work holds functions whose only callers are in builds the floor does not make.
package work

// Live is called by the program.
func Live() int { return 1 }

// ForWindows is called only from a file for Windows.
func ForWindows() int { return 2 }

// ForCgo is called only from a file that imports "C".
func ForCgo() int { return 3 }

// ForGenerator is called only from a generator behind //go:build ignore.
func ForGenerator() int { return 4 }
