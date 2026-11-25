package rename

import "strings"

// Apply replaces old with new in s.
func Apply(s, old, new string) string {
	return strings.ReplaceAll(s, old, new)
}
