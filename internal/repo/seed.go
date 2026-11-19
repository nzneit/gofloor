package repo

import (
	"crypto/sha256"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
)

// Seed returns the shuffle seed of 5, rule 11: the same for the same go.mod,
// go.sum and Go files of m on every machine, and different when any of them
// changes. Never negative. Errors: a file that cannot be read.
func Seed(m *Module) (int64, error) {
	// The files are go.mod, go.sum when m has one, and every entry of
	// m.GoFiles, in sorted slash-path order. Each is hashed as its path's
	// length (8 bytes, big-endian), its path, its content's length (8 bytes,
	// big-endian) and its content (C3); the seed is the digest's first 8
	// bytes, big-endian, shifted right by 1 so that it is never negative.
	names := append([]string{"go.mod"}, m.GoFiles...)
	if m.HasGoSum {
		names = append(names, "go.sum")
	}
	slices.Sort(names)
	h := sha256.New()
	var n [8]byte
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(m.Dir, filepath.FromSlash(name)))
		if err != nil {
			return 0, err
		}
		binary.BigEndian.PutUint64(n[:], uint64(len(name)))
		h.Write(n[:])
		h.Write([]byte(name))
		binary.BigEndian.PutUint64(n[:], uint64(len(data)))
		h.Write(n[:])
		h.Write(data)
	}
	return int64(binary.BigEndian.Uint64(h.Sum(nil)[:8]) >> 1), nil
}
