package osv

import (
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/osv/testdata/semver"
)

// shorthand reports whether s is valid for the oracle only as its shorthand vMAJOR or vMAJOR.MINOR,
// the oracle's one exception to SemVer 2.0.0 besides the "v".
func shorthand(s string) bool {
	return semver.IsValid("v"+s) && semver.Canonical("v"+s) != "v"+strings.SplitN(s, "+", 2)[0]
}

// corpus gives hand-chosen versions: semver.org's examples, pseudo-versions of the three forms on
// several timestamps and revisions, +incompatible, other build metadata, prereleases with numeric
// and alphanumeric identifiers, 20-digit numbers, and the invalid strings of invalid.
func corpus() []string {
	var out []string
	add := func(s ...string) { out = append(out, s...) }
	add("1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta", "1.0.0-beta", "1.0.0-beta.2",
		"1.0.0-beta.11", "1.0.0-rc.1", "1.0.0", "2.0.0", "2.1.0", "2.1.1",
		"1.0.0-alpha+001", "1.0.0+20130313144700", "1.0.0-beta+exp.sha.5114f85", "1.0.0+21AF26D3----117B344092BD")
	for _, ts := range []string{"00010101000000", "20191109021931", "20200722182040", "99991231235959"} {
		for _, rev := range []string{"000000000000", "daa7c04131f5", "012345abcdef", "ffffffffffff", "123456789012", "4c6e03c463141"} {
			seg := ts + "-" + rev
			for _, x := range []string{"0", "1", "2", "3", "17"} {
				add(x + ".0.0-" + seg) // form 1
			}
			for _, b := range []string{"0.0.1", "1.2.4", "2.0.1", "1.10.0"} {
				add(b + "-0." + seg) // form 2
			}
			for _, b := range []string{"1.2.3-pre", "1.2.3-rc.1", "0.0.0-alpha", "7.0.0-alpha2", "2.0.0-0"} {
				add(b + ".0." + seg) // form 3
			}
			add("2.0.1-"+seg+"+incompatible", "2.0.0-"+seg+"+incompatible", "3.1.1-0."+seg+"+incompatible")
		}
	}
	for _, b := range []string{"2.0.0", "2.0.1", "4.1.2", "1.0.0", "0.1.0", "2.0.0-rc.1", "10.0.0"} {
		add(b+"+incompatible", b+"+meta", b+"+build.1", b+"+001", b+"+security-01", b+"+a.b-c.d")
	}
	pres := []string{"0", "1", "2", "10", "11", "99999999999999999999", "a", "A", "Z", "z", "-", "--", "0a", "a0",
		"0-0", "-1", "1-", "alpha", "Alpha", "ALPHA", "alpha.0", "alpha.1", "alpha.-", "alpha.beta.gamma",
		"x.7.z.92", "rc1", "rc.1", "rc.10", "rc.9", "0.0.0", "1.2.3", "pre"}
	for _, b := range []string{"0.0.0", "1.0.0", "1.2.3", "1.2.4", "2.0.0"} {
		for _, p := range pres {
			add(b + "-" + p)
		}
	}
	add("0.0.0", "0.0.1", "0.1.0", "1.0.1", "1.1.0", "1.9.0", "1.10.0", "1.11.0", "9.0.0", "10.0.0",
		"99999999999999999999.0.0", "99999999999999999998.0.0", "0.99999999999999999999.0", "1.2.12345678901234567890")
	return append(out, invalid...)
}

// invalid are strings that are not SemVer 2.0.0. The last 18 are the distinct values of the
// archive of 2026-11-18 that SemVer does not read (verify-round5-versions.md, question 3; its
// out/oddities.txt), and the shorthands it held; the oracle reads some of them, such as "21",
// only as its shorthand, which shorthand tells apart.
var invalid = []string{"", "0", "1", "1.2", "0.46", "136", "4.0", "v1.0.0", "V1.0.0", "1.0.0.0", "1.0", "01.0.0",
	"1.01.0", "1.0.01", "1.0.0-01", "1.0.0-00", "1.0.0-alpha.01", "1.0.0-", "1.0.0+", "1.0.0-+", "1.0.0-a..b",
	"1.0.0+a..b", "1.0.0-a.", "1.0.0+a.", "1.0.0-.a", "1.0.0-alpha_beta", "1.0.0-ü", " 1.0.0", "1.0.0 ",
	"1.0.0\n", "-1.0.0", "1.-1.0", "1.0.-1", "+1.0.0", "1..0", "a.b.c", "1.0.0-alpha+beta+gamma",
	"1.0.0++", "1.0.0-a+", "*", "1.*", "1.0.x", "latest", "go1.21.0", "１.0.0",
	"0.4", "2.62", "3.4", "1.99", "0.93", "10.0", "6.5",
	"0.4.4.3", "0.9.1.3", "1.0.25.1", "1.07", "17.06.0-ce", "18.09.8", "19.03.0", "19.03.1", "19.03.11",
	"19.03.9", "2018-05-19", "21", "2.10-rc2", "2.1-beta.5", "3.0-beta1", "3.6.40.0.0-20260407035653-2f416e5253f1",
	"4.072", "9.6.0b1"}

// TestParseVersionAgreesWithTheOracle: parseVersion accepts exactly what the oracle accepts once
// "v" is added, less the oracle's shorthands (6.4, line 891).
func TestParseVersionAgreesWithTheOracle(t *testing.T) {
	for _, s := range corpus() {
		_, got := parseVersion(s)
		if want := semver.IsValid("v"+s) && !shorthand(s); got != want {
			t.Errorf("parseVersion(%q) ok = %v, want %v", s, got, want)
		}
	}
}

func TestParseVersionRefuses(t *testing.T) {
	for _, s := range invalid {
		if _, ok := parseVersion(s); ok {
			t.Errorf("parseVersion(%q) accepted a string that is not SemVer 2.0.0", s)
		}
	}
}

// TestCompareVersionsAgreesWithTheOracle: every ordered pair of the corpus's valid versions is
// ordered as the oracle orders it, which is the Go command's order (section 16, lines 1990 to
// 1994).
func TestCompareVersionsAgreesWithTheOracle(t *testing.T) {
	var valid []string
	var parsed []version
	for _, s := range corpus() {
		if v, ok := parseVersion(s); ok {
			valid, parsed = append(valid, s), append(parsed, v)
		}
	}
	for i := range valid {
		for j := range valid {
			if got, want := compareVersions(parsed[i], parsed[j]), semver.Compare("v"+valid[i], "v"+valid[j]); got != want {
				t.Errorf("compareVersions(%s, %s) = %d, oracle %d", valid[i], valid[j], got, want)
			}
		}
	}
}

func TestValidVersion(t *testing.T) {
	for v, want := range map[string]bool{"v1.0.0": true, "v0.0.0-00010101000000-000000000000": true, "v2.0.0+incompatible": true,
		"1.0.0": false, "v1.2": false, "V1.0.0": false, "": false} {
		if got := ValidVersion(v); got != want {
			t.Errorf("ValidVersion(%q) = %v, want %v", v, got, want)
		}
	}
}

func TestSemverOrgChainRises(t *testing.T) {
	chain := []string{"1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta", "1.0.0-beta", "1.0.0-beta.2",
		"1.0.0-beta.11", "1.0.0-rc.1", "1.0.0", "2.0.0", "2.1.0", "2.1.1"}
	for i := 1; i < len(chain); i++ {
		a, _ := parseVersion(chain[i-1])
		b, _ := parseVersion(chain[i])
		if compareVersions(a, b) >= 0 {
			t.Errorf("%s does not sort before %s", chain[i-1], chain[i])
		}
	}
}

// TestPseudoOrdering holds the module reference's claims on pseudo-versions (section 16, lines
// 1984 to 1989), under the comparator and the oracle alike.
func TestPseudoOrdering(t *testing.T) {
	const seg = "20191109021931-daa7c04131f5"
	const later = "20200101000000-000000000000"
	claims := []struct {
		a, b string
		want int
	}{
		{"1.2.4-0." + seg, "1.2.3", 1},
		{"1.2.4-0." + seg, "1.2.4", -1},
		{"1.2.4-0." + seg, "1.2.4-alpha", -1},
		{"1.2.4-0." + seg, "1.2.4-0", 1},
		{"1.2.4-0." + seg, "1.2.4-0.1", 1},
		{"1.2.4-0." + seg, "1.2.4-1", -1},
		{"1.2.3-pre.0." + seg, "1.2.3-pre", 1},
		{"1.2.3-pre.0." + seg, "1.2.3-pre.1", -1},
		{"1.2.3-pre.0." + seg, "1.2.3", -1},
		{"0.0.0-" + seg, "0.0.0", -1},
		{"0.0.0-" + seg, "0.0.0-0", 1},
		{"0.0.0-" + seg, "0.0.0-" + later, -1},
		{"1.2.4-0." + seg, "1.2.4-0." + later, -1},
		{"0.0.0-00010101000000-000000000000", "0.0.0-" + seg, -1},
		{"0.0.0-00010101000000-000000000000", "0.0.0-alpha", -1},
		{"2.0.0+incompatible", "2.0.0", 0},
		{"2.0.1-0." + seg + "+incompatible", "2.0.0+incompatible", 1},
	}
	for _, c := range claims {
		a, oka := parseVersion(c.a)
		b, okb := parseVersion(c.b)
		if !oka || !okb {
			t.Fatalf("%s or %s does not parse", c.a, c.b)
		}
		if got, or := compareVersions(a, b), semver.Compare("v"+c.a, "v"+c.b); got != c.want || or != c.want {
			t.Errorf("%s against %s: comparator %d, oracle %d, want %d", c.a, c.b, got, or, c.want)
		}
	}
}

// FuzzCompareVersions: for any two strings, parseVersion accepts what the oracle accepts less its
// shorthands, and two valid versions compare as the oracle compares them. A long run is not part of
// a task; go test runs the seeds only.
func FuzzCompareVersions(f *testing.F) {
	for _, s := range corpus() {
		f.Add(s, "1.0.0")
	}
	f.Add("0.0.0-00010101000000-000000000000", "0.0.0")
	f.Fuzz(func(t *testing.T, a, b string) {
		pa, oka := parseVersion(a)
		pb, okb := parseVersion(b)
		if want := semver.IsValid("v"+a) && !shorthand(a); oka != want {
			t.Fatalf("parseVersion(%q) ok = %v, want %v", a, oka, want)
		}
		if oka && okb {
			if got, want := compareVersions(pa, pb), semver.Compare("v"+a, "v"+b); got != want {
				t.Fatalf("compareVersions(%q, %q) = %d, oracle %d", a, b, got, want)
			}
		}
	})
}
