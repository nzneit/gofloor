package durationcheck

import "time"

// Backoff waits for the given number of seconds.
func Backoff(seconds time.Duration) {
	time.Sleep(seconds * time.Second)
}
