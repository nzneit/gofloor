package nilerr

import "os"

// Load reads the file at path.
func Load(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, nil
	}
	return b, nil
}
