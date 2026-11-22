package reach2

import "os"

// TwoAtFirst has the next line's literal in the column of the block comment.
func TwoAtFirst(di string) {
	os.Remove("x") /* a */ //nolint:errcheck // reason
	os.Remove(di + "/y")
}

// TwoAtSecond has the next line's literal in the column of the suppression.
func TwoAtSecond(abcdefghij string) {
	os.Remove("x") /* a */ //nolint:errcheck // reason
	os.Remove(abcdefghij + "/y")
}

// TwoControl has the next line's literal in neither column.
func TwoControl(dir string) {
	os.Remove("x") /* a */ //nolint:errcheck // reason
	os.Remove(dir + "/y")
}
