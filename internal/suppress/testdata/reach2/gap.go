package reach2

import "os"

// StmtGap removes two files; an empty line follows the suppressed line.
func StmtGap(di string) {
	os.Remove("x") //nolint:errcheck // the first removal may fail

	os.Remove(di + "/y")
}

type pairGap struct {
	a int //nolint:unused // kept for the wire format

	bb int // the second value
}

const (
	g1 = 1 //nolint:unused // kept for the next release

	g2 = 2 // the second constant
)

// Gap returns the type, so that only its fields are unused.
func Gap() any { return pairGap{} }
