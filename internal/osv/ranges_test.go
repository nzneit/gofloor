package osv

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/osv/testdata/semver"
)

// sem is one SEMVER range with the given events, each a JSON object.
func sem(events ...string) string {
	return `{"type":"SEMVER","events":[` + strings.Join(events, ",") + `]}`
}

// list is a JSON list of the given ranges.
func list(ranges ...string) string { return "[" + strings.Join(ranges, ",") + "]" }

// raw gives s as a raw field, nil for "" (an absent field).
func raw(s string) json.RawMessage {
	if s == "" {
		return nil
	}
	return json.RawMessage(s)
}

const (
	zeroPseudo = "v0.0.0-00010101000000-000000000000"
	formOne    = "v0.0.0-20250101000000-abcdefabcdef"
)

func TestHandMadeRanges(t *testing.T) {
	C, N, U := covered, notCovered, unknown
	every := list(sem(`{"introduced":"0"}`))
	harmless := list(sem(`{"introduced":"1.1.0"}`, `{"fixed":"1.2.0"}`))
	other := list(sem(`{"introduced":"0"}`, `{"last_affected":"2.0.0"}`))
	listed := `["1.0.0","1.3.0"]`
	lastaff := list(sem(`{"introduced":"1.1.0"}`, `{"last_affected":"1.2.0"}`))
	limitV := list(sem(`{"introduced":"1.0.0"}`, `{"limit":"2.0.0"}`))
	limitStar := list(sem(`{"introduced":"1.0.0"}`, `{"limit":"*"}`))
	limitFixed := list(sem(`{"introduced":"1.0.0"}`, `{"fixed":"1.5.0"}`, `{"limit":"1.3.0"}`))
	limitTwoIntervals := list(sem(`{"introduced":"1.0.0"}`, `{"fixed":"1.5.0"}`, `{"introduced":"2.0.0"}`, `{"limit":"3.0.0"}`))
	twoLimits := list(sem(`{"introduced":"0"}`, `{"limit":"1.0.0"}`, `{"limit":"2.0.0"}`))
	limitContainsStar := list(sem(`{"introduced":"1.0.0"}`, `{"limit":"1.*"}`))
	limitBelowIntro := list(sem(`{"introduced":"2.0.0"}`, `{"limit":"1.0.0"}`))
	limitStarAndV := list(sem(`{"introduced":"0"}`, `{"limit":"1.0.0"}`, `{"limit":"*"}`))
	twoRanges := list(sem(`{"introduced":"1.0.0"}`, `{"fixed":"1.5.0"}`), sem(`{"introduced":"0.1.0"}`, `{"limit":"0.5.0"}`))
	listAndRange := list(sem(`{"introduced":"1.0.0"}`, `{"fixed":"2.0.0"}`))
	multi := list(sem(`{"introduced":"1.0.0"}`, `{"fixed":"1.0.2"}`, `{"introduced":"3.0.0"}`, `{"fixed":"3.2.5"}`))
	unsorted := list(sem(`{"fixed":"1.0.2"}`, `{"introduced":"3.0.0"}`, `{"fixed":"3.2.5"}`, `{"introduced":"1.0.0"}`))
	eco := `[{"type":"ECOSYSTEM","events":[{"introduced":"0"},{"fixed":"1.5.0"}]}]`
	git := `[{"type":"GIT","repo":"https://example.invalid/r","events":[{"introduced":"0"}]}]`
	lower := `[{"type":"semver","events":[{"introduced":"0"}]}]`
	unknownKind := list(sem(`{"introduced":"0"}`, `{"withdrawn":"1.0.0"}`))
	shorthandFixed := list(sem(`{"introduced":"0"}`, `{"fixed":"1.2"}`))
	withV := list(sem(`{"introduced":"0"}`, `{"fixed":"v1.2.0"}`))
	gitAndEvery := `[{"type":"GIT","events":[{"introduced":"abc"}]},` + sem(`{"introduced":"0"}`) + `]`
	badList := `["1.1","1.0.0"]`
	fixedZero := list(sem(`{"introduced":"0"}`, `{"fixed":"0"}`))
	noIntro := list(sem(`{"fixed":"1.0.0"}`))
	noEvents := list(sem())
	twoKeys := list(sem(`{"introduced":"0","fixed":"1.0.0"}`))
	fixedAndLast := list(sem(`{"introduced":"0"}`, `{"fixed":"2.0.0"}`, `{"last_affected":"1.0.0"}`))
	tieFixed := list(sem(`{"introduced":"1.0.0"}`, `{"fixed":"1.0.0"}`))
	tieFixedRev := list(sem(`{"fixed":"1.0.0"}`, `{"introduced":"1.0.0"}`))
	tieLast := list(sem(`{"introduced":"1.0.0"}`, `{"last_affected":"1.0.0"}`))
	tieLastRev := list(sem(`{"last_affected":"1.0.0"}`, `{"introduced":"1.0.0"}`))
	tieSameKind := list(sem(`{"introduced":"0"}`, `{"fixed":"1.0.0"}`, `{"fixed":"1.0.0"}`))
	tieUnderLimit := list(sem(`{"introduced":"1.0.0"}`, `{"fixed":"1.0.0"}`, `{"limit":"0.5.0"}`))
	buildFixed := list(sem(`{"introduced":"0"}`, `{"fixed":"11.0.6+security-01"}`))
	incompat := list(sem(`{"introduced":"2.0.0+incompatible"}`, `{"fixed":"2.5.0+incompatible"}`))
	pre := list(sem(`{"introduced":"1.0.0-alpha"}`, `{"fixed":"1.0.0-beta.2"}`))
	zeroFixed000 := list(sem(`{"introduced":"0"}`, `{"fixed":"0.0.0"}`))
	intro000 := list(sem(`{"introduced":"0.0.0"}`))
	rangesNotList := `{"type":"SEMVER"}`
	nonStringEvent := list(sem(`{"introduced":0}`))
	limitOnly := list(sem(`{"limit":"*"}`))
	const p2 = "-0.20200101000000-abcdefabcdef"
	tests := []struct {
		name, ranges, versions, gomod string
		want                          coverage
	}{
		{"every version: zero placeholder", every, "", zeroPseudo, C},
		{"every version: form 1 pseudo-version", every, "", formOne, C},
		{"every version: v0.0.0", every, "", "v0.0.0", C},
		{"every version: +incompatible", every, "", "v2.0.0+incompatible", C},
		{"every version: /v3 zero placeholder", every, "", "v3.0.0-00010101000000-000000000000", C},
		{"made-up archive: harmless 1.0.0", harmless, "", "v1.0.0", N},
		{"made-up archive: harmless 1.1.0", harmless, "", "v1.1.0", C},
		{"made-up archive: harmless 1.1.5", harmless, "", "v1.1.5", C},
		{"made-up archive: harmless 1.2.0", harmless, "", "v1.2.0", N},
		{"fixed: prerelease of fixed version", harmless, "", "v1.2.0-rc.1", C},
		{"fixed: prerelease of introduced version", harmless, "", "v1.1.0-rc.1", N},
		{"fixed: form 2 pseudo-version inside", harmless, "", "v1.1.1" + p2, C},
		{"fixed: form 2 pseudo-version after fixed", harmless, "", "v1.2.1" + p2, N},
		{"fixed: form 3 pseudo-version on 1.2.0-rc.1", harmless, "", "v1.2.0-rc.1.0.20200101000000-abcdefabcdef", C},
		{"made-up archive: other 1.0.0", other, "", "v1.0.0", C},
		{"made-up archive: other 2.0.0+incompatible", other, "", "v2.0.0+incompatible", C},
		{"made-up archive: other 2.0.1+incompatible", other, "", "v2.0.1+incompatible", N},
		{"last_affected: pseudo-version after it", other, "", "v2.0.1" + p2 + "+incompatible", N},
		{"made-up archive: listed 1.0.0", "", listed, "v1.0.0", C},
		{"made-up archive: listed 1.1.0", "", listed, "v1.1.0", N},
		{"made-up archive: listed 1.3.0", "", listed, "v1.3.0", C},
		{"made-up archive: listed 1.3.1", "", listed, "v1.3.1", N},
		{"made-up archive: lastaff 1.0.0", lastaff, "", "v1.0.0", N},
		{"made-up archive: lastaff 1.1.0", lastaff, "", "v1.1.0", C},
		{"made-up archive: lastaff 1.2.0", lastaff, "", "v1.2.0", C},
		{"made-up archive: lastaff 1.2.1", lastaff, "", "v1.2.1", N},
		{"limit 2.0.0: below introduced", limitV, "", "v0.9.0", N},
		{"limit 2.0.0: at introduced", limitV, "", "v1.0.0", C},
		{"limit 2.0.0: inside", limitV, "", "v1.9.9", C},
		{"limit 2.0.0: prerelease of limit", limitV, "", "v2.0.0-rc.1", C},
		{"limit 2.0.0: at limit", limitV, "", "v2.0.0", N},
		{"limit 2.0.0: above limit", limitV, "", "v3.0.0", N},
		{"limit *: below introduced", limitStar, "", "v0.9.0", N},
		{"limit *: far above", limitStar, "", "v99.0.0", C},
		{"limit below fixed: inside both", limitFixed, "", "v1.2.0", C},
		{"limit below fixed: at limit", limitFixed, "", "v1.3.0", N},
		{"limit below fixed: between limit and fixed", limitFixed, "", "v1.4.0", N},
		{"limit, two intervals: first", limitTwoIntervals, "", "v1.2.0", C},
		{"limit, two intervals: gap", limitTwoIntervals, "", "v1.6.0", N},
		{"limit, two intervals: second", limitTwoIntervals, "", "v2.5.0", C},
		{"limit, two intervals: at limit", limitTwoIntervals, "", "v3.0.0", N},
		{"two limits: below the higher", twoLimits, "", "v1.5.0", C},
		{"two limits: at the higher", twoLimits, "", "v2.0.0", N},
		{"limit containing *: infinity", limitContainsStar, "", "v5.0.0", C},
		{"limit below introduced: above both", limitBelowIntro, "", "v2.5.0", N},
		{"limit below introduced: below both", limitBelowIntro, "", "v0.5.0", N},
		{"limit * beside a limit: infinity wins", limitStarAndV, "", "v5.0.0", C},
		{"two ranges: first, limit of second does not apply", twoRanges, "", "v1.2.0", C},
		{"two ranges: second", twoRanges, "", "v0.3.0", C},
		{"two ranges: neither", twoRanges, "", "v0.7.0", N},
		{"list and range: list", listAndRange, `["0.5.0"]`, "v0.5.0", C},
		{"list and range: neither", listAndRange, `["0.5.0"]`, "v0.6.0", N},
		{"list and range: range", listAndRange, `["0.5.0"]`, "v1.5.0", C},
		{"list and range: fixed", listAndRange, `["0.5.0"]`, "v2.0.0", N},
		{"multiple intervals: first", multi, "", "v1.0.1", C},
		{"multiple intervals: first fixed", multi, "", "v1.0.2", N},
		{"multiple intervals: gap", multi, "", "v2.0.0", N},
		{"multiple intervals: second", multi, "", "v3.2.4", C},
		{"multiple intervals: second fixed", multi, "", "v3.2.5", N},
		{"unsorted events: first", unsorted, "", "v1.0.1", C},
		{"unsorted events: gap", unsorted, "", "v2.0.0", N},
		{"unsorted events: second", unsorted, "", "v3.0.0", C},
		{"ECOSYSTEM: inside", eco, "", "v1.4.0", C},
		{"ECOSYSTEM: fixed", eco, "", "v1.5.0", N},
		{"GIT range", git, "", "v1.0.0", U},
		{"lowercase range type", lower, "", "v1.0.0", U},
		{"unknown event kind", unknownKind, "", "v1.0.0", U},
		{"shorthand version in an event", shorthandFixed, "", "v1.0.0", U},
		{"version with v in an event", withV, "", "v1.0.0", U},
		{"unknown range beside a covering range", gitAndEvery, "", "v1.0.0", C},
		{"unknown list entry beside a matching one", "", badList, "v1.0.0", C},
		{"unknown list entry, no match", "", badList, "v1.2.0", U},
		{"fixed \"0\" is not special", fixedZero, "", "v1.0.0", U},
		{"no introduced event", noIntro, "", "v0.5.0", U},
		{"no events", noEvents, "", "v0.5.0", U},
		{"neither ranges nor versions", "", "", "v1.0.0", U}, // 6.4, lines 768 to 769; the prototype said not covered
		{"event with two kinds", twoKeys, "", "v0.5.0", U},
		{"fixed and last_affected in one range", fixedAndLast, "", "v1.5.0", U},
		{"tie introduced/fixed, record order", tieFixed, "", "v1.0.0", U},
		{"tie introduced/fixed, reversed order", tieFixedRev, "", "v1.0.0", U},
		{"tie introduced/last_affected, record order", tieLast, "", "v1.0.1", U},
		{"tie introduced/last_affected, reversed order", tieLastRev, "", "v1.0.1", U},
		{"tie of one kind: below", tieSameKind, "", "v0.5.0", C},
		{"tie of one kind: at it", tieSameKind, "", "v1.0.0", N},
		{"tie in a range whose limit excludes the version", tieUnderLimit, "", "v2.0.0", U},
		{"fixed with build metadata: same core", buildFixed, "", "v11.0.6", N},
		{"fixed with build metadata: below", buildFixed, "", "v11.0.5", C},
		{"+incompatible events: at introduced", incompat, "", "v2.0.0+incompatible", C},
		{"+incompatible events: inside", incompat, "", "v2.4.9+incompatible", C},
		{"+incompatible events: at fixed", incompat, "", "v2.5.0+incompatible", N},
		{"prereleases: alpha.1", pre, "", "v1.0.0-alpha.1", C},
		{"prereleases: alpha.beta", pre, "", "v1.0.0-alpha.beta", C},
		{"prereleases: beta", pre, "", "v1.0.0-beta", C},
		{"prereleases: beta.2", pre, "", "v1.0.0-beta.2", N},
		{"prereleases: beta.11", pre, "", "v1.0.0-beta.11", N},
		{"prereleases: release", pre, "", "v1.0.0", N},
		{"introduced 0, fixed 0.0.0: zero placeholder", zeroFixed000, "", zeroPseudo, C},
		{"introduced 0.0.0: zero placeholder", intro000, "", zeroPseudo, N},
		{"introduced 0.0.0: form 1 pseudo-version", intro000, "", formOne, N},
		{"list 2.0.0, go.mod +incompatible", "", `["2.0.0"]`, "v2.0.0+incompatible", C},
		{"list 2.0.0+incompatible, go.mod +incompatible", "", `["2.0.0+incompatible"]`, "v2.0.0+incompatible", C},
		{"ranges not a list", rangesNotList, "", "v1.0.0", U},
		{"versions not strings", "", `[1]`, "v1.0.0", U},
		{"event value not a string", nonStringEvent, "", "v1.0.0", U},
		{"limit only", limitOnly, "", "v1.0.0", U},
		{"go.mod version without v", every, "", "1.0.0", U},
		{"go.mod version not SemVer", every, "", "v1.2", U},
	}
	if len(tests) != 107 {
		t.Fatalf("%d cases, want 107", len(tests))
	}
	for _, tt := range tests {
		if got, _ := cover(raw(tt.ranges), raw(tt.versions), tt.gomod); got != tt.want {
			t.Errorf("%s: cover = %d, want %d", tt.name, got, tt.want)
		}
	}
}

// TestUnknownValuesAreNamed: the string cover returns names the first value gofloor does not know,
// in the words of "Fixed texts".
func TestUnknownValuesAreNamed(t *testing.T) {
	tests := []struct{ ranges, versions, gomod, want string }{
		{`[{"type":"GIT","events":[{"introduced":"0"}]}]`, "", "v1.0.0", `a range of type "GIT"`},
		{`[{"type":"semver","events":[{"introduced":"0"}]}]`, "", "v1.0.0", `a range of type "semver"`},
		{list(sem(`{"introduced":"0"}`, `{"withdrawn":"1.0.0"}`)), "", "v1.0.0", "an event that is not exactly one of introduced, fixed, last_affected or limit"},
		{list(sem(`{"introduced":"0","fixed":"1.0.0"}`)), "", "v0.5.0", "an event that is not exactly one of introduced, fixed, last_affected or limit"},
		{list(sem(`{"introduced":"0"}`, `{"fixed":"1.2"}`)), "", "v1.0.0", `the version "1.2", which is not SemVer 2.0.0`},
		{list(sem(`{"introduced":"0"}`, `{"fixed":"v1.2.0"}`)), "", "v1.0.0", `the version "v1.2.0", which is not SemVer 2.0.0`},
		{list(sem(`{"introduced":"0"}`, `{"fixed":"0"}`)), "", "v1.0.0", `the version "0", which is not SemVer 2.0.0`},
		{list(sem(`{"fixed":"1.0.0"}`)), "", "v0.5.0", "a range with no introduced event"},
		{list(sem()), "", "v0.5.0", "a range with no introduced event"},
		{list(sem(`{"limit":"*"}`)), "", "v1.0.0", "a range with no introduced event"},
		{list(sem(`{"introduced":"0"}`, `{"fixed":"2.0.0"}`, `{"last_affected":"1.0.0"}`)), "", "v1.5.0", "a range with both fixed and last_affected events"},
		{list(sem(`{"introduced":"1.0.0"}`, `{"fixed":"1.0.0"}`)), "", "v1.0.0", "a range with events of two kinds at one version"},
		{"", "", "v1.0.0", "an entry with neither ranges nor versions"},
		{"[]", "", "v1.0.0", "an entry with neither ranges nor versions"},     // P7
		{"null", "[]", "v1.0.0", "an entry with neither ranges nor versions"}, // P7
		{`{"type":"SEMVER"}`, "", "v1.0.0", "ranges that cannot be decoded"},  // not a list
		{list(sem(`{"introduced":0}`)), "", "v1.0.0", "a range that cannot be decoded"},
		{list("5"), "", "v1.0.0", "a range that cannot be decoded"},
		{"", `"1.0.0"`, "v1.0.0", "versions that cannot be decoded"}, // not a list
		{"", `[1]`, "v1.0.0", "a listed version that is not a string"},
		{"", `[null]`, "v1.0.0", "a listed version that is not a string"},
		{"", `["1.1","1.0.0"]`, "v1.2.0", `the version "1.1", which is not SemVer 2.0.0`},
		{list(sem(`{"introduced":"0"}`)), "", "1.0.0", `the required version "1.0.0", which is not v and SemVer 2.0.0`},
	}
	for _, tt := range tests {
		if got, why := cover(raw(tt.ranges), raw(tt.versions), tt.gomod); got != unknown || why != tt.want {
			t.Errorf("cover(%s, %s, %s) = %d, %q; want unknown, %q", tt.ranges, tt.versions, tt.gomod, got, why, tt.want)
		}
	}
	if _, why := cover(raw(list(sem(`{"introduced":"0"}`))), nil, "v1.0.0"); why != "" {
		t.Errorf("a covered version named %q", why)
	}
}

// TestRangesOutsideTheHandMadeSet: cases outside the 107 of TestHandMadeRanges. A range or a listed version that cannot
// be decoded is an unknown value of its own, and a range or a version beside it still covers (6.4,
// lines 783 to 788). A limit event takes no part in the tie rule (section 16, lines 1979 to 1982).
func TestRangesOutsideTheHandMadeSet(t *testing.T) {
	covering := sem(`{"introduced":"0"}`)
	missing := sem(`{"introduced":"1.1.0"}`, `{"fixed":"1.2.0"}`)
	tests := []struct {
		name, ranges, versions, gomod string
		want                          coverage
		why                           string
	}{
		{"a range that cannot be decoded beside one that covers", list("5", covering), "", "v1.0.0", covered, ""},
		{"a range that cannot be decoded beside one that does not cover", list("5", missing), "", "v1.0.0", unknown, "a range that cannot be decoded"},
		{"an event that is not a string beside a range that covers", list(sem(`{"introduced":0}`), covering), "", "v1.0.0", covered, ""},
		{"a null range beside one that does not cover", list("null", missing), "", "v1.0.0", unknown, "a range that cannot be decoded"},
		{"a listed version that is not a string beside one that covers", "", `[1,"1.0.0"]`, "v1.0.0", covered, ""},
		{"a listed version that is not a string, no match", "", `[1,"1.0.0"]`, "v2.0.0", unknown, "a listed version that is not a string"},
		{"introduced and limit at one version", list(sem(`{"introduced":"1.0.0"}`, `{"limit":"1.0.0"}`)), "", "v1.0.0", notCovered, ""},
	}
	for _, tt := range tests {
		if got, why := cover(raw(tt.ranges), raw(tt.versions), tt.gomod); got != tt.want || why != tt.why {
			t.Errorf("%s: cover = %d, %q; want %d, %q", tt.name, got, why, tt.want, tt.why)
		}
	}
}

// TestTheZeroOfOSVIsNotTheOraclesV0: introduced "0" sorts before every version; read as the
// oracle reads "v0", it would miss every v0.0.0 pseudo-version (6.4, lines 903 to 905).
func TestTheZeroOfOSVIsNotTheOraclesV0(t *testing.T) {
	for _, v := range []string{zeroPseudo, formOne, "v0.0.0-alpha"} {
		if semver.Compare(v, "v0") >= 0 {
			t.Errorf("the oracle puts %s at or above v0; the trap this test shows is gone", v)
		}
		if got, _ := cover(raw(list(sem(`{"introduced":"0"}`))), nil, v); got != covered {
			t.Errorf("introduced 0 does not cover %s", v)
		}
	}
}

func TestDescribe(t *testing.T) {
	tests := []struct {
		ranges, versions string
		every            bool
		text             string
	}{
		{list(sem(`{"introduced":"0"}`)), "", true, "introduced 0"},
		{list(sem(`{"introduced":"0"}`, `{"introduced":"1.0.0"}`)), "", true, "introduced 0, introduced 1.0.0"},
		{list(sem(`{"introduced":"0"}`, `{"fixed":"1.1.0"}`)), "", false, "introduced 0, fixed 1.1.0"},
		{list(sem(`{"introduced":"0"}`, `{"limit":"*"}`)), "", true, "introduced 0, limit *"},
		{list(sem(`{"introduced":"0"}`, `{"limit":"1.0.0"}`)), "", false, "introduced 0, limit 1.0.0"},
		{`[{"type":"ECOSYSTEM","events":[{"introduced":"0"}]}]`, "", true, "introduced 0"},
		{`[{"type":"GIT","events":[{"introduced":"0"}]}]`, "", false, "introduced 0"},
		{list(sem(`{"introduced":"1.0.0"}`, `{"fixed":"1.5.0"}`), sem(`{"introduced":"0.1.0"}`, `{"limit":"0.5.0"}`)), "", false,
			"introduced 1.0.0, fixed 1.5.0; introduced 0.1.0, limit 0.5.0"},
		{"", `["1.0.0","1.3.0"]`, false, "versions 1.0.0, 1.3.0"},
		{"", `[1,"1.0.0"]`, false, "versions 1.0.0"},
		{list(sem(`{"introduced":"1.0.0"}`, `{"fixed":"2.0.0"}`)), `["0.5.0"]`, false, "introduced 1.0.0, fixed 2.0.0; versions 0.5.0"},
		{`{"type":"SEMVER"}`, `["0.5.0"]`, false, "versions 0.5.0"},
		{list(sem(`{"introduced":"0"}`, `{"introduced":0}`)), "", false, "introduced 0"},
		{`[5]`, "", false, ""},
	}
	for _, tt := range tests {
		if every, text := describe(raw(tt.ranges), raw(tt.versions)); every != tt.every || text != tt.text {
			t.Errorf("describe(%s, %s) = %v, %q; want %v, %q", tt.ranges, tt.versions, every, text, tt.every, tt.text)
		}
	}
}

// TestRepeatedKeysInARange: a key that encoding/json would let the last of two win fails closed. A
// range with more than one key matching type or events cannot be decoded, and an event with a key
// given twice is not exactly one event (X1). A covering range beside
// it still wins, and a lone key in another case is that field.
func TestRepeatedKeysInARange(t *testing.T) {
	const ev = "an event that is not exactly one of introduced, fixed, last_affected or limit"
	tests := []struct {
		ranges, gomod string
		want          coverage
		why           string
	}{
		{`[{"type":"SEMVER","events":[{"introduced":"0","introduced":"2.0.0"}]}]`, "v1.0.0", unknown, ev},
		{`[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"99.0.0","fixed":"1.0.0"}]}]`, "v1.5.0", unknown, ev},
		{`[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"1.0.0","fixed":"99.0.0"}]}]`, "v1.5.0", unknown, ev},
		{`[{"type":"GIT","type":"SEMVER","events":[{"introduced":"0"}]}]`, "v1.0.0", unknown, "a range that cannot be decoded"},
		{`[{"type":"SEMVER","events":[{"introduced":"0"}],"Events":[]}]`, "v1.0.0", unknown, "a range that cannot be decoded"},
		{`[{"type":"SEMVER","events":[],"events":[{"introduced":"0"}]}]`, "v1.0.0", unknown, "a range that cannot be decoded"},
		{`[{"type":"SEMVER","type":"SEMVER","events":[{"introduced":"0"}]},{"type":"SEMVER","events":[{"introduced":"0"}]}]`, "v1.0.0", covered, ""},
		{`[{"TYPE":"SEMVER","Events":[{"introduced":"0"}]}]`, "v1.0.0", covered, ""},
	}
	for _, tt := range tests {
		if got, why := cover(raw(tt.ranges), nil, tt.gomod); got != tt.want || why != tt.why {
			t.Errorf("cover(%s, %s) = %d, %q; want %d, %q", tt.ranges, tt.gomod, got, why, tt.want, tt.why)
		}
	}

	describes := []struct {
		ranges string
		every  bool
		text   string
	}{
		{`[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"1.0.0","fixed":"2.0.0"}]}]`, false, "introduced 0"},
		{`[{"type":"SEMVER","type":"SEMVER","events":[{"introduced":"0"}]}]`, false, ""},
	}
	for _, tt := range describes {
		if every, text := describe(raw(tt.ranges), nil); every != tt.every || text != tt.text {
			t.Errorf("describe(%s) = %v, %q; want %v, %q", tt.ranges, every, text, tt.every, tt.text)
		}
	}
}
