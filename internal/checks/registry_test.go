package checks_test

import (
	"slices"
	"testing"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/ledger"
)

// names gives the Name of each check of cs, in order.
func names(cs []checks.Check) []string {
	var out []string
	for _, c := range cs {
		out = append(out, c.Name)
	}
	return out
}

// TestEveryCheckHasItsRow fails when a check of All has no row in the ledger this version ships
// with: such a check would silently not run, and a rule with no row cannot ship (7, rule 5).
func TestEveryCheckHasItsRow(t *testing.T) {
	if got, want := names(checks.Enabled(ledger.Embedded())), names(checks.All()); !slices.Equal(got, want) {
		t.Fatalf("Enabled(Embedded()) = %v, All() = %v", got, want)
	}
}

func TestRegistry(t *testing.T) {
	if got := names(checks.All()); !slices.Equal(got, []string{"tidy", "compromised", "build", "lint", "deadexport", "vulnerabilities", "test", "crap"}) {
		t.Fatalf("All = %v", got)
	}
	l := ledger.Embedded()
	if got := names(checks.Enabled(l.Without("build"))); !slices.Equal(got, []string{"tidy", "compromised", "lint", "deadexport", "vulnerabilities", "test", "crap"}) {
		t.Fatalf("Enabled without build = %v", got)
	}
	if got := names(checks.Enabled(l.Without("crap"))); !slices.Equal(got, []string{"tidy", "compromised", "build", "lint", "deadexport", "vulnerabilities", "test"}) {
		t.Fatalf("Enabled without crap = %v", got)
	}
	if got := names(checks.Enabled(l.Without("deadexport"))); !slices.Equal(got, []string{"tidy", "compromised", "build", "lint", "vulnerabilities", "test", "crap"}) {
		t.Fatalf("Enabled without deadexport = %v", got)
	}
	tests := []struct {
		enabled []checks.Check
		args    []string
		want    []string
		err     string
	}{
		{checks.Enabled(l), nil, []string{"tidy", "compromised", "build", "lint", "deadexport", "vulnerabilities", "test", "crap"}, ""},
		{checks.Enabled(l), []string{"test"}, []string{"compromised", "build", "test"}, ""},
		{checks.Enabled(l), []string{"test", "tidy"}, []string{"tidy", "compromised", "build", "test"}, ""},
		{checks.Enabled(l), []string{"build", "build"}, []string{"build"}, ""},
		{checks.Enabled(l), []string{"compromised"}, []string{"compromised"}, ""},
		{checks.Enabled(l), []string{"lint"}, []string{"build", "lint"}, ""},
		{checks.Enabled(l), []string{"vulnerabilities"}, []string{"build", "vulnerabilities"}, ""},
		{checks.Enabled(l), []string{"nosuchcheck"}, nil, `unknown check "nosuchcheck"`},
		{checks.Enabled(l.Without("build")), []string{"test"}, []string{"compromised", "test"}, ""},
		{checks.Enabled(l.Without("compromised")), []string{"test"}, []string{"build", "test"}, ""},
		{checks.Enabled(l.Without("build")), []string{"build"}, nil, `check "build" is switched off in this ledger`},
		{checks.Enabled(l), []string{"crap"}, []string{"compromised", "build", "test", "crap"}, ""},
		{checks.Enabled(l.Without("crap")), []string{"crap"}, nil, `check "crap" is switched off in this ledger`},
		{checks.Enabled(l), []string{"deadexport"}, []string{"build", "deadexport"}, ""},
		{checks.Enabled(l.Without("deadexport")), []string{"deadexport"}, nil, `check "deadexport" is switched off in this ledger`},
	}
	enabled := checks.Enabled(l)
	if got, _ := checks.Select(enabled, nil); len(got) > 0 && &got[0] == &enabled[0] {
		t.Errorf("Select(enabled, nil) returns enabled itself, not a new slice")
	}
	for _, tt := range tests {
		got, err := checks.Select(tt.enabled, tt.args)
		if (err == nil) != (tt.err == "") || (err != nil && err.Error() != tt.err) || !slices.Equal(names(got), tt.want) {
			t.Errorf("Select(%v) = %v, %v; want %v, %q", tt.args, names(got), err, tt.want, tt.err)
		}
	}
}
