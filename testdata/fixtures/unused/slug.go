package slug

import "strings"

// Make turns a title into a slug.
func Make(title string) string {
	return strings.ToLower(strings.ReplaceAll(title, " ", "-"))
}

func trimDashes(s string) string {
	return strings.Trim(s, "-")
}
