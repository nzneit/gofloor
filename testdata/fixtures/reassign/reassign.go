package reassign

import (
	"errors"
	"os"
)

func init() {
	os.ErrNotExist = errors.New("file not found")
}
