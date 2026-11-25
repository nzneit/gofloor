package mode

import (
	"os"
	"testing"
)

func TestCurrent(t *testing.T) {
	if err := os.Setenv("APP_MODE", "test"); err != nil {
		t.Fatal(err)
	}
	if got := Current(); got != "test" {
		t.Errorf("got %q", got)
	}
}
