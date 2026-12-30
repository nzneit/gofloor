package box

import "testing"

func TestMap(t *testing.T) {
	if got := (Box{N: 2}).Map[string](func(int) string { return "two" }); got != "two" {
		t.Fatalf("Map gave %q", got)
	}
}
