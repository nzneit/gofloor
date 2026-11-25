package makezero

// Double returns each element of xs times two.
func Double(xs []int) []int {
	out := make([]int, len(xs))
	for _, x := range xs {
		out = append(out, x*2)
	}
	return out
}
