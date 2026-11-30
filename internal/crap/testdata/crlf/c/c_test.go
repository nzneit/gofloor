package c

import "testing"

func TestGrade(t *testing.T) {
	Empty()
	if got := Grade(-1); got != "negative" {
		t.Errorf("Grade(-1) = %q, want %q", got, "negative")
	}
}
