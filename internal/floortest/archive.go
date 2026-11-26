package floortest

import (
	"archive/zip"
	"context"
	"hash/crc32"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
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
// so that a member can be damaged or state a CRC-32 of 0 (K9). Fails tb on an
// error.
func WriteArchive(tb testing.TB, path string, members []Member) {
	tb.Helper()
	f, err := os.Create(path)
	if err != nil {
		tb.Fatal(err)
	}
	// The close whose error would lose the archive's bytes is the one after
	// the zip writer's, checked below; this one releases the file when a
	// failure above stops the test first.
	defer func() { _ = f.Close() }()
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
			tb.Fatal(err)
		}
		data := m.Data
		if m.Damaged {
			if len(m.Data) == 0 {
				tb.Fatalf("member %s is Damaged but has no byte of Data to change", m.Name)
			}
			data = append([]byte(nil), m.Data...)
			data[0] ^= 1
		}
		if _, err := mw.Write(data); err != nil {
			tb.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		tb.Fatal(err)
	}
	if err := f.Close(); err != nil {
		tb.Fatal(err)
	}
}

// CacheFolder is a new temporary folder laid out as gofloor's cache
// folder: osv/all.zip of members (none for nil) and osv/state.json naming last
// as the last successful refresh (none for the zero time). Returns the folder
// the command joins "osv" to.
func CacheFolder(tb testing.TB, members []Member, last time.Time) string {
	tb.Helper()
	dir := tb.TempDir()
	osv := filepath.Join(dir, "osv")
	if err := os.MkdirAll(osv, 0o755); err != nil {
		tb.Fatal(err)
	}
	if members != nil {
		WriteArchive(tb, filepath.Join(osv, "all.zip"), members)
	}
	if !last.IsZero() {
		state := "{\"last_success\": \"" + last.UTC().Format(time.RFC3339) + "\"}\n"
		if err := os.WriteFile(filepath.Join(osv, "state.json"), []byte(state), 0o644); err != nil {
			tb.Fatal(err)
		}
	}
	return dir
}

// Records returns the files of testdata/osv/<set> of gofloor's module as
// archive members named by their file names: all of them in name order when
// names is empty, else those named, in the order given.
func Records(tb testing.TB, set string, names ...string) []Member {
	tb.Helper()
	dir := filepath.Join(ModuleRoot(tb), "testdata", "osv", set)
	if len(names) == 0 {
		entries, err := os.ReadDir(dir) // sorted by name
		if err != nil {
			tb.Fatal(err)
		}
		for _, e := range entries {
			names = append(names, e.Name())
		}
	}
	members := make([]Member, 0, len(names))
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			tb.Fatal(err)
		}
		members = append(members, Member{Name: name, Data: data})
	}
	return members
}

// RefusingAddress is an https address on 127.0.0.1 at a port where a
// listener was just opened and closed, so that a request there is refused at
// once (K11).
func RefusingAddress(tb testing.TB) string {
	tb.Helper()
	var lc net.ListenConfig
	l, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		tb.Fatal(err)
	}
	address := "https://" + l.Addr().String() + "/Go/all.zip"
	if err := l.Close(); err != nil {
		tb.Fatal(err)
	}
	return address
}
