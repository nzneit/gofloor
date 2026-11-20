package counter

import "testing"

func TestCounter(t *testing.T) {
	n := 0
	done := make(chan struct{})
	go func() {
		n++
		close(done)
	}()
	n++
	<-done
	if n == 0 {
		t.Fatal("n is zero")
	}
}
