package osv

import (
	"context"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// castagnoli is the table of the CRC-32C that x-goog-hash gives.
var castagnoli = crc32.MakeTable(crc32.Castagnoli)

// refresh is one refresh, in these steps (6.4, The archive): make the
// cache folder; remove the temporary files of both kinds older than the time
// limit; with an archive on disk, send HEAD, and when the answer's CRC-32C
// equals the archive's, write the state file and stop; otherwise GET into a
// temporary file, refusing what the client refuses and a CRC-32C that cannot
// be used or differs from the body's; read every member through that open
// file; close it and rename it over the archive; then write the state file
// through its own temporary file and a rename. Any failure removes the
// temporary file and leaves the archive as it was.
//
// replaced: a download was read and renamed over the archive, and recs are
// its records; false with fail nil: the server's file equals the archive on
// disk. fail: the refresh failed and the archive is as it was; its Proxy is
// set only when a request was sent, and Load sets LastSuccess. stateErr: it
// succeeded and its time was not written. It is the last result, after fail,
// because a function's error goes last.
func refresh(ctx context.Context, s Source, c *client, now time.Time) (recs []record, replaced bool, fail *Failure, stateErr error) {
	limit := s.opts.withDefaults().totalTimeout
	ctx, cancel := context.WithTimeoutCause(ctx, limit, fmt.Errorf("the refresh took longer than %v", limit))
	defer cancel()
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return nil, false, &Failure{Cause: fmt.Errorf("the cache folder %s cannot be made: %w", s.Dir, err)}, nil
	}
	removeStale(s.Dir, now.Add(-limit))

	sent := false
	failed := func(err error) *Failure {
		f := &Failure{Cause: err}
		if sent {
			f.Proxy = c.proxyFor(s.Address)
		}
		return f
	}
	// requestErr is err of a request, or the time limit when the refresh's
	// context has ended: over HTTP/2 Go then says only "context deadline
	// exceeded".
	requestErr := func(err error) error {
		if ctx.Err() != nil {
			return context.Cause(ctx)
		}
		return err
	}

	archive := filepath.Join(s.Dir, "all.zip")
	if local, readable := fileCRC32C(archive); readable {
		sent = true
		h, err := c.head(ctx, s.Address)
		if err != nil {
			return nil, false, failed(requestErr(err)), nil
		}
		// An x-goog-hash that cannot be used makes a HEAD answer one with no
		// CRC-32C, and the GET follows: the spec's rule (6.4, The requests).
		if remote, found, err := crc32cOf(h); err == nil && found && remote == local {
			return nil, false, nil, writeState(s.Dir, now)
		}
	}

	tmp, err := os.CreateTemp(s.Dir, "all.zip.tmp-*")
	if err != nil {
		return nil, false, failed(fmt.Errorf("the cache folder %s cannot be written: %w", s.Dir, err)), nil
	}
	placed := false
	// The errors of this cleanup are dropped: the refresh's own cause is
	// already its Failure, and a file left behind is removed by a later
	// refresh (removeStale).
	defer func() {
		if !placed {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()
	sent = true
	sum := crc32.New(castagnoli)
	h, err := c.get(ctx, s.Address, io.MultiWriter(tmp, sum))
	if err != nil {
		return nil, false, failed(requestErr(err)), nil
	}
	remote, found, err := crc32cOf(h)
	if err != nil {
		return nil, false, failed(fmt.Errorf("the GET answer's x-goog-hash holds no CRC-32C gofloor can use: %w", err)), nil
	}
	if found && remote != sum.Sum32() {
		return nil, false, failed(fmt.Errorf("the body's CRC-32C %08x differs from the GET answer's %08x", sum.Sum32(), remote)), nil
	}
	info, err := tmp.Stat()
	if err == nil {
		recs, err = readArchive(tmp, info.Size())
	}
	if err != nil {
		return nil, false, failed(fmt.Errorf("the downloaded archive fails the reading: %w", err)), nil
	}
	err = tmp.Close()
	if err == nil {
		err = os.Rename(tmp.Name(), archive)
	}
	if err != nil {
		return nil, false, failed(fmt.Errorf("the downloaded archive cannot be put in place: %w", err)), nil
	}
	placed = true
	return recs, true, nil, writeState(s.Dir, now)
}

// fileCRC32C is the CRC-32C of the file at path; readable is false when it
// cannot be opened or read whole.
func fileCRC32C(path string) (sum uint32, readable bool) {
	f, err := os.Open(path)
	if err != nil {
		return 0, false
	}
	// a read only
	defer func() { _ = f.Close() }()
	h := crc32.New(castagnoli)
	if _, err := io.Copy(h, f); err != nil {
		return 0, false
	}
	return h.Sum32(), true
}

// removeStale removes each temporary file of dir, of the archive or of the
// state file, whose modification time is before cutoff (K4). It reports
// nothing: a file it leaves changes no result, and a later refresh tries again.
func removeStale(dir string, cutoff time.Time) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, "all.zip.tmp-") && !strings.HasPrefix(name, "state.json.tmp-") {
			continue
		}
		if info, err := e.Info(); err == nil && info.ModTime().Before(cutoff) {
			_ = os.Remove(filepath.Join(dir, name))
		}
	}
}
