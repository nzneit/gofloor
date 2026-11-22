package mode

import "os"

// Current returns the APP_MODE variable.
func Current() string {
	return os.Getenv("APP_MODE")
}
