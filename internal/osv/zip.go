package osv

import (
	"archive/zip"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
)

// readArchive reads every member of the zip in r, in the zip's order, to its
// end, and keeps the records readRecord does not ignore. The error, which
// names the member when there is one, says the zip cannot be read: not a zip,
// a size or checksum that does not match, a stated CRC-32 that differs from
// the bytes read (B5), a zip with no member, which would pass every
// dependency.
func readArchive(r io.ReaderAt, size int64) ([]record, error) {
	z, err := zip.NewReader(r, size)
	// ErrInsecurePath comes with a usable reader, and a member's name is only
	// printed, never used as a path.
	if err != nil && !errors.Is(err, zip.ErrInsecurePath) {
		return nil, err
	}
	if len(z.File) == 0 {
		return nil, errors.New("the archive holds no record")
	}
	var recs []record
	for _, f := range z.File {
		data, err := readMember(f)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.Name, err)
		}
		// archive/zip does not check a stated CRC-32 of 0 with no data
		// descriptor (P5), so every member is compared here.
		if crc32.ChecksumIEEE(data) != f.CRC32 {
			return nil, fmt.Errorf("%s: %w", f.Name, zip.ErrChecksum)
		}
		if rec, keep := readRecord(f.Name, data); keep {
			recs = append(recs, rec)
		}
	}
	return recs, nil
}

// readMember reads f to its end. Its bytes are nil whenever the error is not:
// io.ReadAll returns a damaged member's bytes with zip.ErrChecksum.
func readMember(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(rc)
	if cerr := rc.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return nil, err
	}
	return data, nil
}

// readArchiveFile returns the records of the archive file at path that matter
// to a run, or why the zip cannot be read; the file is closed before it
// returns. opened is false when the file could not be opened; err then wraps
// the system's error, so that a missing file is fs.ErrNotExist.
func readArchiveFile(path string) (recs []record, opened bool, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, true, err
	}
	recs, err = readArchive(f, info.Size())
	return recs, true, err
}
