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
	if want := []string{"tidy", "build", "test"}; !slices.Equal(rules, want) {
		t.Fatalf("rules = %v, want %v", rules, want)
	}
}

func TestRowsOfTheGoCommandAreComplete(t *testing.T) {
	for _, r := range Embedded().Rows {
		if r.Check == "" || r.DefectClass == "" || r.Reason == "" || r.Fixture == "" || len(r.Expect) == 0 {
			t.Errorf("row %q lacks a field: %+v", r.Rule, r)
		}
		if r.Tool != "go" || r.Version != "" || r.Toolchain != "" {
			t.Errorf("row %q: tool %q, version %q, toolchain %q; a row of the Go command names no version (9.2)",
				r.Rule, r.Tool, r.Version, r.Toolchain)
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
	off := l.Without("build")
	if _, ok := off.Row("build"); ok || off.HasCheck("build") {
		t.Fatal("Without(build) kept the build row")
	}
	if len(off.Rows) != len(l.Rows)-1 {
		t.Fatalf("Without(build) left %d rows of %d, want %d", len(off.Rows), len(l.Rows), len(l.Rows)-1)
	}
	if !l.HasCheck("build") || len(l.Rows) != 3 {
		t.Fatal("Without changed the ledger it was called on")
	}
}

func TestParseRefusesUnknownFields(t *testing.T) {
	_, err := Parse([]byte(`{"supported_go_releases":["1.26"],"rows":[{"rule":"x","colour":"red"}]}`))
	if err == nil {
		t.Fatal("Parse accepted an unknown field")
	}
}
