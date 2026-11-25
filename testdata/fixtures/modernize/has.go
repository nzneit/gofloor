package has

// Name reports whether names holds want.
func Name(names []string, want string) bool {
	for _, n := range names {
		if n == want {
			return true
		}
	}
	return false
}
