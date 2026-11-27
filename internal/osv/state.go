package osv

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"
)

// readState is the time of the last successful refresh that the state file at
// path records (K3). known is false when the file is absent or cannot be read,
// which counts as no state file (6.4, The reading).
func readState(path string) (last time.Time, known bool) {
	f, err := os.Open(path)
	if err != nil {
		return time.Time{}, false
	}
	// a read only
	defer func() { _ = f.Close() }()
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	var s struct {
		LastSuccess *string `json:"last_success"`
	}
	if err := dec.Decode(&s); err != nil || s.LastSuccess == nil {
		return time.Time{}, false
	}
	var rest json.RawMessage
	if err := dec.Decode(&rest); !errors.Is(err, io.EOF) {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, *s.LastSuccess)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

// writeState records last, in UTC to the second, as the last successful
// refresh in dir/state.json, so that a reader sees the old file or the new one
// and never a torn one (14, point 13); on an error the old file stays and
// nothing else is left in dir.
func writeState(dir string, last time.Time) error {
	content := "{\"last_success\": \"" + last.UTC().Format(time.RFC3339) + "\"}\n"
	tmp, err := os.CreateTemp(dir, "state.json.tmp-*")
	if err != nil {
		return err
	}
	_, err = tmp.WriteString(content)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), filepath.Join(dir, "state.json"))
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
	}
	return err
}

// due is whether a run must refresh (P2): true unless the archive exists and
// its last known successful refresh lies within the 24 hours up to now.
func due(archive bool, last time.Time, known bool, now time.Time) bool {
	if !archive || !known || last.After(now) {
		return true
	}
	return now.Sub(last) >= 24*time.Hour
}
