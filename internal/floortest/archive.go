package floortest

import (
	"archive/zip"
	"hash/crc32"
	"os"
	"testing"
)

// Member is one member of an archive a test writes: its name, its bytes;
// Damaged has one byte of the stored bytes changed after the CRC-32 of Data is
// stated; ZeroCRC states a CRC-32 of 0 for the true bytes.
type Member struct {
	Name             string
	Data             []byte
	Damaged, ZeroCRC bool
}

// WriteArchive writes members, in order, as a zip at path, each stored
// uncompressed with its CRC-32 and sizes in its header and no data descriptor,
// the way trial T5 made its cases. Fails t on an error.
func WriteArchive(t testing.TB, path string, members []Member) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := zip.NewWriter(f)
	for _, m := range members {
		h := &zip.FileHeader{
			Name:               m.Name,
			Method:             zip.Store,
			CRC32:              crc32.ChecksumIEEE(m.Data),
			CompressedSize64:   uint64(len(m.Data)),
			UncompressedSize64: uint64(len(m.Data)),
		}
		if m.ZeroCRC {
			h.CRC32 = 0
		}
		// CreateRaw, since CreateHeader always sets the data-descriptor flag.
		mw, err := w.CreateRaw(h)
		if err != nil {
			t.Fatal(err)
		}
		data := m.Data
		if m.Damaged {
			if len(m.Data) == 0 {
				t.Fatalf("member %s is Damaged but has no byte of Data to change", m.Name)
			}
			data = append([]byte(nil), m.Data...)
			data[0] ^= 1
		}
		if _, err := mw.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}
