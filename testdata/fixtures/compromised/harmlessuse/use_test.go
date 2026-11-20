package harmlessuse

import (
	"os"
	"testing"

	"example.com/harmless"
)

// TestGreet writes the file test-ran in its folder, the marker that the proof of rule 12 looks
// for: it exists only when this test ran.
func TestGreet(t *testing.T) {
	if err := os.WriteFile("test-ran", nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if Greet() != harmless.Hello() {
		t.Fatal("Greet differs from harmless.Hello")
	}
}
