package osv

import (
	"archive/zip"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
)

// The limits of the reading, on the uncompressed sizes that the zip states:
// one member, and all members together. When these limits were set, the real
// archive held 9,981 members and 28,664,009 uncompressed bytes in all, so one
// record is a few kilobytes; the limits leave room for growth and stop an
// archive that would make a run read gigabytes into memory. They are
// variables only so that a test can lower them and restore them.
var (
	maxMemberSize  uint64 = 16 << 20 // 16777216 bytes
	maxRecordsSize uint64 = 1 << 30  // 1073741824 bytes
)

// readArchive reads every member of the zip in r, in the zip's order, to its
// end, and keeps the records readRecord does not ignore. The error, which
// names the member when there is one, says the zip cannot be read: not a zip,
// a size or checksum that does not match, a stated CRC-32 that differs from
// the bytes read (P5), a zip with no member, which would pass every
// dependency, a member above maxMemberSize, or members whose sizes add up to
// more than maxRecordsSize.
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
	var total uint64
	for _, f := range z.File {
		if f.UncompressedSize64 > maxMemberSize {
			return nil, fmt.Errorf("%s: larger than %d bytes", f.Name, maxMemberSize)
		}
		if total += f.UncompressedSize64; total > maxRecordsSize {
			return nil, fmt.Errorf("the archive's records add up to more than %d bytes", maxRecordsSize)
		}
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

// readMember reads f to its end, and no further than one byte past its stated
// size: a member that gives more than it states is zip.ErrFormat, which
// archive/zip itself returns first, so that limit is a second guard. Its bytes
// are nil whenever the error is not: io.ReadAll returns a damaged member's
// bytes with zip.ErrChecksum.
func readMember(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(rc, int64(f.UncompressedSize64)+1))
	if err == nil && uint64(len(data)) > f.UncompressedSize64 {
		err = zip.ErrFormat
	}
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
	// the file has been read
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return nil, true, err
	}
	recs, err = readArchive(f, info.Size())
	return recs, true, err
}
