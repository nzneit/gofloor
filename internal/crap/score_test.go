package crap

import (
	"math/big"
	"testing"
)

// TestTheLimitAtItsExactPoints: at each exact point of 4.4 the score is 30, which refuses.
func TestTheLimitAtItsExactPoints(t *testing.T) {
	for _, s := range []int{1, 7, 1000} {
		if !refused(5, s, 0) || refused(5, s, 1) {
			t.Errorf("5 branches, %d statements: refused at 0 %v, at 1 %v", s, refused(5, s, 0), refused(5, s, 1))
		}
	}
	for _, p := range []struct{ b, s, r int }{{12, 2, 1}, {18, 3, 2}, {25, 5, 4}} { // 30 at s·k and r·k
		for _, k := range []int{1, 3, 100} {
			s, r := p.s*k, p.r*k
			if !refused(p.b, s, r-1) || !refused(p.b, s, r) || refused(p.b, s, r+1) {
				t.Errorf("%d branches, %d statements: wrong about %d, %d or %d run", p.b, s, r-1, r, r+1)
			}
		}
	}
}

// TestTheLimitBeyond64Bits: s³ above 2⁶³, at the exact points and far from them, against both
// sides of 4.4 worked out by hand.
func TestTheLimitBeyond64Bits(t *testing.T) {
	for _, c := range []struct { // left is b²(s − r)³ + b·s³, right 30·s³
		b, s, r     int
		left, right string
		want        bool
	}{
		{12, 10000000, 5000000, "30000000000000000000000", "30000000000000000000000", true},
		{12, 10000000, 5000001, "29999989200002159999856", "30000000000000000000000", false},
		{25, 5000000, 4000000, "3750000000000000000000", "3750000000000000000000", true},
		{25, 5000000, 4000001, "3749998125001874999375", "3750000000000000000000", false},
		{12, 5000000, 0, "19500000000000000000000", "3750000000000000000000", true},
		{12, 5000000, 5000000, "1500000000000000000000", "3750000000000000000000", false},
		{25, 5000000, 0, "81250000000000000000000", "3750000000000000000000", true},
		{25, 5000000, 5000000, "3125000000000000000000", "3750000000000000000000", false},
	} {
		left, _ := new(big.Int).SetString(c.left, 10)
		right, _ := new(big.Int).SetString(c.right, 10)
		if (left.Cmp(right) >= 0) != c.want || right.Cmp(new(big.Int).Lsh(big.NewInt(1), 63)) <= 0 {
			t.Fatalf("the hand arithmetic of %+v is wrong", c)
		}
		if got := refused(c.b, c.s, c.r); got != c.want {
			t.Errorf("refused(%d, %d, %d) = %v, want %v", c.b, c.s, c.r, got, c.want)
		}
	}
}

// TestAUnitWithNoStatement: with no statement only 30 branches or more refuse (4.4).
func TestAUnitWithNoStatement(t *testing.T) {
	if refused(1, 0, 0) || refused(29, 0, 0) || !refused(30, 0, 0) {
		t.Errorf("refused at 1, 29, 30 branches: %v, %v, %v", refused(1, 0, 0), refused(29, 0, 0), refused(30, 0, 0))
	}
}

// TestFourBranchesAreNeverRefused: up to 4 branches nothing refuses a unit with statements, not
// even none of them run (4.4's table).
func TestFourBranchesAreNeverRefused(t *testing.T) {
	for _, s := range []int{1, 1000} {
		if refused(4, s, 0) {
			t.Errorf("refused(4, %d, 0) = true, want false", s)
		}
	}
}

// TestNeeded: the Fixed texts' examples, V19's fixture and the table of 4.4 at s = 1000.
func TestNeeded(t *testing.T) {
	for _, c := range []struct{ b, s, want int }{
		{9, 27, 10},
		{25, 65, 53},
		{6, 11, 2},
		{5, 1, 1},
		{5, 1000, 1},
		{6, 1000, 127},
		{8, 1000, 300},
		{10, 1000, 416},
		{15, 1000, 595},
		{20, 1000, 708},
		{25, 1000, 801},
		{29, 1000, 895},
	} {
		if got := needed(c.b, c.s); got != c.want {
			t.Errorf("needed(%d, %d) = %d, want %d", c.b, c.s, got, c.want)
		}
	}
}
