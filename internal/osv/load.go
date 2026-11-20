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
// not be found; Address is the archive's URL; UserAgent goes on every request;
// Now is the run's clock, nil for time.Now. Tests in osv also set its options.
type Source struct {
	Dir                string
	DirErr             error
	Address, UserAgent string
	Now                func() time.Time

	opts clientOptions
}

// Loader is one run's access to the archive, shared by its modules (A3).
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
// reading fails and no refresh was made (B8); the first call does the work and
// every later call returns the same Archive. Never fails: the Archive's State,
// Err, Refresh and StateErr say what happened.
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
	path := filepath.Join(s.Dir, "all.zip")
	a := &Archive{Address: s.Address, Path: path}
	if s.DirErr != nil {
		a.State = Missing
		a.Refresh = &Failure{Cause: fmt.Errorf("the user's cache folder could not be found: %w", s.DirErr)}
		return a
	}
	last, known := readState(filepath.Join(s.Dir, "state.json"))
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
			if known && !last.After(now) {
				fail.LastSuccess = last
			}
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
			a.State = Missing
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
