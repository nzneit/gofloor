package errcheck

import "os"

// Save writes data to path.
func Save(path string, data []byte) {
	os.WriteFile(path, data, 0o600)
}
