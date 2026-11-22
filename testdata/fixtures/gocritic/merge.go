package merge

// Both returns a followed by b.
func Both(a, b []string) []string {
	all := append(a, b...)
	return all
}
