package osv

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

var clock = time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)

func TestReadState(t *testing.T) {
	tests := []struct {
		name, content string
		want          time.Time
		known         bool
	}{
		{"a time in UTC", `{"last_success": "2026-11-20T12:00:00Z"}`, clock, true},
		{"a time with an offset", `{"last_success": "2026-11-20T07:00:00-05:00"}`, clock, true},
		{"cut short", `{"last_success": "2026-11`, time.Time{}, false},
		{"empty", ``, time.Time{}, false},
		{"no key", `{}`, time.Time{}, false},
		{"null", `{"last_success": null}`, time.Time{}, false},
		{"a number", `{"last_success": 5}`, time.Time{}, false},
		{"not RFC 3339", `{"last_success": "yesterday"}`, time.Time{}, false},
		{"an unknown key (K3)", `{"last_success": "2026-11-20T12:00:00Z", "sha256": "ab"}`, time.Time{}, false},
		{"text after it", `{"last_success": "2026-11-20T12:00:00Z"} {}`, time.Time{}, false},
	}
	for _, tt := range tests {
		path := filepath.Join(t.TempDir(), "state.json")
		if err := os.WriteFile(path, []byte(tt.content), 0o644); err != nil {
			t.Fatal(err)
		}
		if got, known := readState(path); known != tt.known || !got.Equal(tt.want) {
			t.Errorf("%s: readState = %v, %v; want %v, %v", tt.name, got, known, tt.want, tt.known)
		}
	}
	if _, known := readState(filepath.Join(t.TempDir(), "state.json")); known {
		t.Error("a missing state file was read")
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "state.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, known := readState(filepath.Join(dir, "state.json")); known {
		t.Error("a folder at the state file's path was read")
	}
}

// TestWriteState: the file names the time in UTC to the second, and no temporary file is left,
// also when the rename fails because a folder stands at the path.
func TestWriteState(t *testing.T) {
	dir := t.TempDir()
	if err := writeState(dir, clock.Add(500*time.Millisecond).In(time.FixedZone("x", 3600))); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "state.json")); err != nil || string(b) != "{\"last_success\": \"2026-11-20T12:00:00Z\"}\n" {
		t.Errorf("state.json = %q, %v", b, err)
	}
	blocked := t.TempDir()
	if err := os.MkdirAll(filepath.Join(blocked, "state.json", "inside"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeState(blocked, clock); err == nil {
		t.Error("writeState over a folder returned no error")
	}
	for _, d := range []string{dir, blocked} {
		if left, _ := filepath.Glob(filepath.Join(d, "state.json.tmp-*")); len(left) != 0 {
			t.Errorf("temporary files left: %q", left)
		}
	}
}

func TestDue(t *testing.T) {
	tests := []struct {
		name    string
		archive bool
		last    time.Time
		known   bool
		want    bool
	}{
		{"no archive", false, clock, true, true},
		{"no state", true, time.Time{}, false, true},
		{"refreshed just now", true, clock, true, false},
		{"23 h 59 min ago", true, clock.Add(-23*time.Hour - 59*time.Minute), true, false},
		{"24 h ago", true, clock.Add(-24 * time.Hour), true, true},
		{"in the future (Review Focus 3)", true, clock.Add(time.Minute), true, true},
	}
	for _, tt := range tests {
		if got := due(tt.archive, tt.last, tt.known, clock); got != tt.want {
			t.Errorf("%s: due = %v, want %v", tt.name, got, tt.want)
		}
	}
}
