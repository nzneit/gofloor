package copyloopvar

// Greeters returns one function for each name.
func Greeters(names []string) []func() string {
	var fns []func() string
	for _, name := range names {
		greeting := "hello, "
		name := name
		fns = append(fns, func() string { return greeting + name })
	}
	return fns
}
