// Package s holds suppressions of deadexport, four of which silence nothing.
package s

// Limit is a constant, at whose line no function stands.
const Limit = 4 //nolint:deadexport // no function stands at this line

// Called is called by the program.
func Called() int { return Limit } //nolint:deadexport // the program calls it

// ByE2E is called only from a file behind e2e, so the set none alone reports it.
func ByE2E() int { return 2 } //nolint:deadexport // only one tag set reports it

// NoReason is called by nothing.
func NoReason() int { return 3 } //nolint:deadexport

// Spread is called by nothing; gofumpt leaves its signature on three lines.
func Spread( //nolint:deadexport // kept for a build this floor does not make
	first, second int,
) int { //nolint:deadexport // at the opening brace, not at the name
	total := first + second
	return total
}
