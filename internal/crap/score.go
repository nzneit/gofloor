package crap

import (
	"math/big"
	"sort"
)

// refused reports whether a unit of b branches, s statements and r of them run
// is refused: b² × (s − r)³ + b × s³ ≥ 30 × s³, and b ≥ 30 when s is 0, in exact
// whole numbers of any size (4.4). Needs 0 ≤ r ≤ s.
func refused(b, s, r int) bool {
	if s == 0 {
		return b >= 30
	}
	three := big.NewInt(3)
	bb := big.NewInt(int64(b))
	cube := new(big.Int).Exp(big.NewInt(int64(s)), three, nil)
	left := new(big.Int).Exp(big.NewInt(int64(s-r)), three, nil)
	left.Mul(left, bb).Mul(left, bb)
	left.Add(left, new(big.Int).Mul(bb, cube))
	right := new(big.Int).Mul(big.NewInt(30), cube)
	return left.Cmp(right) >= 0
}

// needed gives the smallest r for which refused(b, s, r) is false, for
// 1 ≤ b < 30 and s ≥ 1; it is at most s (4.4).
func needed(b, s int) int {
	return sort.Search(s+1, func(r int) bool { return !refused(b, s, r) })
}
