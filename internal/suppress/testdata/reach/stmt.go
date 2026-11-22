package reach

import "os"

// Stmt removes two files; the suppression is for the first line only.
func Stmt(di string) {
	os.Remove("x") //nolint:errcheck // the first removal may fail
	os.Remove(di + "/y")
}

// StmtControl is Stmt with the next line's literal one column further.
func StmtControl(dir string) {
	os.Remove("x") //nolint:errcheck // the first removal may fail
	os.Remove(dir + "/y")
}
