package clean

import "strings"

// Name returns the name without surrounding spaces.
func Name(s string) string {
	strings.TrimSpace(s)
	return s
}
