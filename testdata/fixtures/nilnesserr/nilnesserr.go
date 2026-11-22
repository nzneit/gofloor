package nilnesserr

import (
	"os"
	"strconv"
)

// ReadPort reads a port number from the file at path.
func ReadPort(path string) (int, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	port, perr := strconv.Atoi(string(b))
	if perr != nil {
		return 0, err
	}
	return port, nil
}
