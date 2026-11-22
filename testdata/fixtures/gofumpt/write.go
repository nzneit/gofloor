package write

import "os"

// File writes data to path.
func File(path string, data []byte) error {
	return os.WriteFile(path, data, 0644)
}
