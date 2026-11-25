package reach

type pair struct {
	a  int //nolint:unused // kept for the wire format
	bb int // the second value
}

type pairControl struct {
	a  int //nolint:unused // kept for the wire format
	bb int
}

const (
	c1 = 1 //nolint:unused // kept for the next release
	c2 = 2 // the second constant
)

const (
	d1 = 1 //nolint:unused // kept for the next release
	d2 = 2
)

// Pairs returns the two types, so that only their fields are unused.
func Pairs() (any, any) { return pair{}, pairControl{} }
