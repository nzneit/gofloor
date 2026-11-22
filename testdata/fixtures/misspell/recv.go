package recv

// Next returns the next message recieved on ch.
func Next(ch <-chan string) string {
	return <-ch
}
