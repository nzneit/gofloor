package conf

import "os"

// Load reads the the config file at path.
func Load(path string) ([]byte, error) {
	return os.ReadFile(path)
}
