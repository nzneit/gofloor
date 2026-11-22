package size

// Total adds up the sizes.
func Total(sizes []int64) int64 {
	var total int64
	for _, s := range sizes {
		total += int64(s)
	}
	return total
}
