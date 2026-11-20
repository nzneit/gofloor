package repo

import "testing"

func TestRacePlatforms(t *testing.T) {
	tests := []struct {
		p              Platform
		supported, cgo bool
	}{
		{Platform{"linux", "amd64"}, true, true},
		{Platform{"linux", "arm64"}, true, true},
		{Platform{"linux", "386"}, false, true},
		{Platform{"darwin", "arm64"}, true, false},
		{Platform{"windows", "amd64"}, true, true},
		{Platform{"windows", "arm64"}, false, true},
		{Platform{"freebsd", "amd64"}, true, true},
		{Platform{"plan9", "amd64"}, false, true},
	}
	for _, tt := range tests {
		if got := RaceSupported(tt.p); got != tt.supported {
			t.Errorf("RaceSupported(%v) = %v", tt.p, got)
		}
		if got := RaceNeedsCgo(tt.p); got != tt.cgo {
			t.Errorf("RaceNeedsCgo(%v) = %v", tt.p, got)
		}
	}
}
