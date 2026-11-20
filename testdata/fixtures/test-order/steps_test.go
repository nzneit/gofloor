package steps

import "testing"

var step int

func check(t *testing.T, n int) {
	t.Helper()
	if step != n-1 {
		t.Fatalf("step %d ran after %d steps, want %d", n, step, n-1)
	}
	step = n
}

func TestStep1(t *testing.T) { check(t, 1) }
func TestStep2(t *testing.T) { check(t, 2) }
func TestStep3(t *testing.T) { check(t, 3) }
func TestStep4(t *testing.T) { check(t, 4) }
func TestStep5(t *testing.T) { check(t, 5) }
func TestStep6(t *testing.T) { check(t, 6) }
func TestStep7(t *testing.T) { check(t, 7) }
func TestStep8(t *testing.T) { check(t, 8) }
