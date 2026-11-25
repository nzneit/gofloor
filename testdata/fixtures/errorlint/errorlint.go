package errorlint

import (
	"fmt"
	"os"
)

// Load reads the file at path.
func Load(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("load %s: %v", path, err)
	}
	return b, nil
}
