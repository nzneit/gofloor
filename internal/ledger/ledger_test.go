package ledger

import (
	"slices"
	"testing"
)

func TestEmbeddedParses(t *testing.T) {
	l := Embedded()
	if want := []string{"1.26", "1.27"}; !slices.Equal(l.SupportedGoReleases, want) {
		t.Fatalf("SupportedGoReleases = %v, want %v", l.SupportedGoReleases, want)
	}
	var rules []string
	for _, r := range l.Rows {
		rules = append(rules, r.Rule)
	}
	if want := []string{"tidy", "compromised", "build", "test"}; !slices.Equal(rules, want) {
		t.Fatalf("rules = %v, want %v", rules, want)
	}
}

// TestRowsWithoutAPinnedToolAreComplete: the rows of tidy, build and test name the Go command, the
// row of compromised names gofloor itself, and none holds a pinned version or a toolchain (9.2).
func TestRowsWithoutAPinnedToolAreComplete(t *testing.T) {
	tool := map[string]string{"tidy": "go", "compromised": "gofloor", "build": "go", "test": "go"}
	for _, r := range Embedded().Rows {
		if r.Check == "" || r.DefectClass == "" || r.Reason == "" || r.Fixture == "" || len(r.Expect) == 0 {
			t.Errorf("row %q lacks a field: %+v", r.Rule, r)
		}
		if r.Tool != tool[r.Rule] || r.Version != "" || r.Toolchain != "" {
			t.Errorf("row %q: tool %q, version %q, toolchain %q; want tool %q and no version (9.2)", r.Rule, r.Tool, r.Version, r.Toolchain, tool[r.Rule])
		}
	}
}

func TestRowAndWithout(t *testing.T) {
	l := Embedded()
	if r, ok := l.Row("tidy"); !ok || r.Fix != "go tool floor fix" {
		t.Fatalf("Row(tidy) = %+v, %v", r, ok)
	}
	if _, ok := l.Row("nope"); ok {
		t.Fatal("Row(nope) found a row")
	}
	rows := len(l.Rows)
	off := l.Without("build")
	if _, ok := off.Row("build"); ok || off.HasCheck("build") {
		t.Fatal("Without(build) kept the build row")
	}
	if len(off.Rows) != rows-1 {
		t.Fatalf("Without(build) left %d rows of %d, want %d", len(off.Rows), rows, rows-1)
	}
	if !l.HasCheck("build") {
		t.Fatal("Without changed the ledger it was called on: it lost the build row")
	}
	if len(l.Rows) != rows {
		t.Fatalf("Without changed the ledger it was called on: %d rows, had %d", len(l.Rows), rows)
	}
}

func TestParseRefusesUnknownFields(t *testing.T) {
	_, err := Parse([]byte(`{"supported_go_releases":["1.26"],"rows":[{"rule":"x","colour":"red"}]}`))
	if err == nil {
		t.Fatal("Parse accepted an unknown field")
	}
}
