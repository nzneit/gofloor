package osv

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Source is where one run's archive comes from and is kept: Dir holds all.zip and
// state.json, and is empty when DirErr says why the user's cache folder could
// not be found; Load refuses a Dir that is not an absolute path, the empty one
// included, as the gap, and reads and writes nothing then. Address is the
// archive's URL; UserAgent goes on every request; Now is the run's clock, nil
// for time.Now. Tests in osv also set its options.
type Source struct {
	Dir                string
	DirErr             error
	Address, UserAgent string
	Now                func() time.Time

	opts clientOptions
}

// Loader is one run's access to the archive, shared by its modules (K8).
type Loader struct {
	s       Source
	c       *client
	once    sync.Once
	archive *Archive
}

// NewLoader is a Loader for s, which has made no request and read nothing yet.
func NewLoader(s Source) *Loader {
	return &Loader{s: s, c: newClient(s.UserAgent, s.opts)}
}

// Load refreshes the archive when due and reads it, refreshing once more when the
// reading fails and no refresh was made (14, point 8: at most one refresh in a
// run); the first call does the work and every later call returns the same
// Archive. Never fails: the Archive's State, Err, Refresh and StateErr say what
// happened, and Missing always comes with Refresh set.
func (l *Loader) Load(ctx context.Context) *Archive {
	l.once.Do(func() { l.archive = l.load(ctx) })
	return l.archive
}

// load is Load's work, done once. Every path sets the State it means.
func (l *Loader) load(ctx context.Context) *Archive {
	s := l.s
	now := time.Now()
	if s.Now != nil {
		now = s.Now()
	}
	a := &Archive{Address: s.Address}
	if s.DirErr != nil {
		missing(a, fmt.Errorf("the user's cache folder could not be found: %w", s.DirErr), time.Time{})
		return a
	}
	// A folder that is not absolute would be read and written inside the
	// folder the run is in, which in an adopter's repository a pull request
	// writes.
	if !filepath.IsAbs(s.Dir) {
		missing(a, fmt.Errorf("gofloor's cache folder %q is not an absolute path", s.Dir), time.Time{})
		return a
	}
	path := filepath.Join(s.Dir, "all.zip")
	a.Path = path
	last, known := readState(filepath.Join(s.Dir, "state.json"))
	success := lastSuccess(last, known, now)
	exists := func() bool {
		_, err := os.Lstat(path)
		return err == nil
	}
	refreshed := false
	// refreshOnce makes this run's refresh and reports whether it replaced
	// the archive, whose records a then holds as Ready.
	refreshOnce := func() bool {
		refreshed = true
		recs, replaced, stateErr, fail := refresh(ctx, s, l.c, now)
		if fail != nil {
			fail.LastSuccess = success
			a.Refresh = fail
			return false
		}
		a.StateErr = stateErr
		if replaced {
			a.State, a.records = Ready, recs
		}
		return replaced
	}
	if due(exists(), last, known, now) && refreshOnce() {
		return a
	}
	for {
		recs, opened, err := readArchiveFile(path)
		switch {
		case err == nil:
			a.State, a.records = Ready, recs
		case !exists():
			missing(a, err, success)
		case !refreshed:
			if refreshOnce() {
				return a
			}
			continue
		case !opened:
			a.State, a.Err = CannotOpen, err
		default:
			a.State, a.Err = FailsReading, err
		}
		return a
	}
}

// lastSuccess is the LastSuccess of a failed refresh: last when the state file
// records it and it is not later than the run's clock, zero otherwise (6.4,
// lines 739 to 740).
func lastSuccess(last time.Time, known bool, now time.Time) time.Time {
	if known && !last.After(now) {
		return last
	}
	return time.Time{}
}

// missing sets a's State to Missing, the gap, and keeps Load's promise that
// Missing comes with Refresh set: when no refresh failed in this run, Refresh
// becomes a Failure caused by cause, with no proxy and with success as its
// LastSuccess. In the read loop that case is an archive that another process
// removed between this run's Lstat and its read; no test of Load reaches it
// without a race, so its test calls missing directly.
func missing(a *Archive, cause error, success time.Time) {
	a.State = Missing
	if a.Refresh == nil {
		a.Refresh = &Failure{Cause: cause, LastSuccess: success}
	}
}
