# Tasks 1 and 2: SemVer and its oracle; one entry against one version

Read `README.md` first. Spec: 6.4 "The matching" (lines 887 to 910) and "Failing closed", the
bullet "Unknown values" (lines 761 to 771); section 16, lines 1972 to 2028. Trials:
`verify-round5-versions.md` (questions 1, 2 and 4, "Test cases the plan should carry"), whose
prototype is `.superpowers/spec-review/evidence/round5-versions/cmp/osvmatch.go`: evidence and a
source of cases, not code to copy.

### Task 1: SemVer 2.0.0 without `v`, against a copy of `golang.org/x/mod/semver`

**Files:**
- Create: `internal/osv/doc.go`
- Create: `internal/osv/semver.go`
- Create: `internal/osv/testdata/semver/semver.go`, `internal/osv/testdata/semver/LICENSE` (copies)
- Test: `internal/osv/semver_test.go`

**Interfaces:**
- Consumes: nothing.
- Produces: `module internal/osv`
  The OSV archive for Go that gofloor keeps in its cache folder: its refresh
  from the public file at most once a day, the reading of every record, and the
  judgement of one module's dependencies against the records that count, those
  whose id or an alias begins with MAL-. Keeps nothing between runs but the
  archive and the time of its last successful refresh.
- Produces: `type version struct`
  A SemVer 2.0.0 version, its build metadata dropped, since precedence ignores
  it: the three numbers of its core as decimal text, and its prerelease
  identifiers, nil for a release.
- Produces: `func parseVersion(s string) (version, bool)`
  Reads s as a SemVer 2.0.0 version with no "v" in front, by the grammar of
  semver.org; false for any other string, the oracle's shorthands such as
  "1.2" included.
- Produces: `func compareVersions(a, b version) int`
  -1, 0 or +1 as a sorts before, with or after b by SemVer 2.0.0 precedence
  (semver.org, item 11): numbers of any length, a release after its
  prereleases.
- Produces: `func ValidVersion(v string) bool`
  Whether v, a version as go.mod writes it, is "v" followed by SemVer 2.0.0,
  the form every requirement that go mod edit -json gives has (P16).

- [ ] **Step 1: Copy the oracle into the test data**

The tests compare the comparator with `golang.org/x/mod/semver` at v0.43.0, the version whose file
equals the Go command's vendored copy (verify-round5-versions.md, "Setup"). Reading the module cache
is allowed; nothing is written there. The copy keeps the BSD licence's notice beside it (6.4,
lines 907 to 909). First run `go env GOMODCACHE`; below, `<that folder>` is the folder it prints,
written out in full in each command.

```
go env GOMODCACHE
mkdir -p internal/osv/testdata/semver
cp <that folder>/golang.org/x/mod@v0.43.0/semver/semver.go internal/osv/testdata/semver/semver.go
cp <that folder>/golang.org/x/mod@v0.43.0/LICENSE internal/osv/testdata/semver/LICENSE
chmod 644 internal/osv/testdata/semver/semver.go internal/osv/testdata/semver/LICENSE
sha256sum internal/osv/testdata/semver/semver.go
```

Expected: `58528919e1a4a35f2bf95c7dbe2124c8aa8d151ca8f5dbe87f70058f7bb35a0d`. The file is not
edited. It sits under `testdata`, so `./...` and `go build` never compile it; a test imports it as
`github.com/nzneit/gofloor/internal/osv/testdata/semver`, which T3 tried under both toolchains.
`gofmt -l .` walks `testdata` (T3) and the copy is gofmt-clean there.

- [ ] **Step 2: Write the failing tests in `internal/osv/semver_test.go`**

The corpus is the trial's `generated()` (verify-round5-versions.md, "Test cases the plan should
carry"), without its random parts, which the fuzz target replaces.

```go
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
```

- [ ] **Step 3: Run the tests to see them fail**

Run: `go test ./internal/osv/`
Expected: FAIL, `undefined: parseVersion`.

- [ ] **Step 4: Implement `doc.go` and `semver.go`**, with the interface comments from the Interfaces
  block

`doc.go` holds only the package comment. `parseVersion`: the build metadata, after the first `+`,
must be dot-separated non-empty identifiers of `[0-9A-Za-z-]` and is then dropped; in what remains,
the prerelease, after the first `-`, is the same, and a numeric identifier in it has no leading
zero; the core is exactly three dot-separated non-empty runs of the bytes `0` to `9`, none with a
leading zero, of any length. `compareVersions`: numbers compare by length, then byte by byte; a
release sorts after any prerelease of its core; prerelease identifiers compare one by one, two
numeric ones by value, a numeric one before an alphanumeric one, two alphanumeric ones byte by byte;
when one list is a prefix of the other, the shorter sorts first. The trial's comparator did this in
77 lines (section 16, lines 2006 to 2012). `ValidVersion`: a leading lower-case `v` and
`parseVersion` of the rest.

- [ ] **Step 5: Run the whole suite**

Run: `go test ./...`, then `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./...`, `gofmt -l .` and
`go vet ./...`
Expected: `ok` for every package under both toolchains; `gofmt` prints nothing; `go vet` is clean.

- [ ] **Step 6: Commit**

Message file: `Add internal/osv with a SemVer 2.0.0 comparator held to a copy of x/mod/semver`, a blank
line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| `parseVersion` returns false for a string that is not SemVer 2.0.0 | expose | a caller tells a version it can order from one it cannot; ValidVersion returns that answer as its own | `TestParseVersionRefuses`, `TestValidVersion` |

Handlers callers must write: 1 (a version that cannot be ordered)
```

```
git add internal/osv
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 2: One Go entry's `ranges` and `versions` against one version

**Files:**
- Create: `internal/osv/ranges.go`
- Test: `internal/osv/ranges_test.go`

**Interfaces:**
- Consumes: Task 1's `version`, `parseVersion`, `compareVersions`; the oracle package.
- Produces: `type coverage int`
  What one Go entry says of one version: notCovered, covered, or unknown when a
  value that decides it is one gofloor does not know (6.4, Failing closed).
- Produces: `func cover(ranges, versions json.RawMessage, gomod string) (coverage, string)`
  Whether the entry with these raw fields covers gomod, a go.mod version with
  its "v"; nil means the field is absent. A range or list value that covers
  wins over an unknown value elsewhere in the entry. With unknown, the string
  names the first value gofloor does not know (Fixed texts); else it is empty.
- Produces: `func describe(ranges, versions json.RawMessage) (every bool, text string)`
  What the entry covers, as a message prints it (P10): every is true when one
  range covers every version; text gives the ranges' events and the listed
  versions as the record gives them, leaving out what cannot be decoded.

- [ ] **Step 1: Write the failing tests in `internal/osv/ranges_test.go`**

The 107 cases are the trial's `handCases()` (`evidence/round5-versions/cmp/ranges_test.go`), with
one correction (C1): an entry with neither `ranges` nor `versions` is `unknown`, where the
prototype followed the pseudo-code. An empty `ranges` or `versions` string in a row means the field
is absent.

```go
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
		{"trial C harmless 1.0.0", harmless, "", "v1.0.0", N},
		{"trial C harmless 1.1.0", harmless, "", "v1.1.0", C},
		{"trial C harmless 1.1.5", harmless, "", "v1.1.5", C},
		{"trial C harmless 1.2.0", harmless, "", "v1.2.0", N},
		{"fixed: prerelease of fixed version", harmless, "", "v1.2.0-rc.1", C},
		{"fixed: prerelease of introduced version", harmless, "", "v1.1.0-rc.1", N},
		{"fixed: form 2 pseudo-version inside", harmless, "", "v1.1.1" + p2, C},
		{"fixed: form 2 pseudo-version after fixed", harmless, "", "v1.2.1" + p2, N},
		{"fixed: form 3 pseudo-version on 1.2.0-rc.1", harmless, "", "v1.2.0-rc.1.0.20200101000000-abcdefabcdef", C},
		{"trial C other 1.0.0", other, "", "v1.0.0", C},
		{"trial C other 2.0.0+incompatible", other, "", "v2.0.0+incompatible", C},
		{"trial C other 2.0.1+incompatible", other, "", "v2.0.1+incompatible", N},
		{"last_affected: pseudo-version after it", other, "", "v2.0.1" + p2 + "+incompatible", N},
		{"trial C listed 1.0.0", "", listed, "v1.0.0", C},
		{"trial C listed 1.1.0", "", listed, "v1.1.0", N},
		{"trial C listed 1.3.0", "", listed, "v1.3.0", C},
		{"trial C listed 1.3.1", "", listed, "v1.3.1", N},
		{"trial C lastaff 1.0.0", lastaff, "", "v1.0.0", N},
		{"trial C lastaff 1.1.0", lastaff, "", "v1.1.0", C},
		{"trial C lastaff 1.2.0", lastaff, "", "v1.2.0", C},
		{"trial C lastaff 1.2.1", lastaff, "", "v1.2.1", N},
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
		{"neither ranges nor versions", "", "", "v1.0.0", U}, // C1: the prototype said not covered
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
		t.Fatalf("%d cases, want the trial's 107", len(tests))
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

// TestRangesBeyondTheTrial: cases outside the trial's 107. A range or a listed version that cannot
// be decoded is an unknown value of its own, and a range or a version beside it still covers (6.4,
// lines 783 to 788). A limit event takes no part in the tie rule (section 16, lines 1979 to 1982).
func TestRangesBeyondTheTrial(t *testing.T) {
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
```

In the last two rows of `TestDescribe`, an event whose value is not a string is left out, and its
range then does not count for "every version"; a range that is not an object is left out whole.
In the rows of `introduced 0` with a `limit`, a limit that contains `*` bounds nothing, so the
range covers every version; any other limit does not. In the row of `[1,"1.0.0"]`, a listed
version that is not a string is left out alone.

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/osv/ -run 'TestHandMadeRanges|TestUnknownValuesAreNamed|TestRangesBeyondTheTrial|TestTheZeroOfOSVIsNotTheOraclesV0|TestDescribe'`
Expected: FAIL, `undefined: cover`.

- [ ] **Step 3: Implement `internal/osv/ranges.go`**, with the interface comments from the Interfaces
  block

`cover` works in this order, and its string names the first unknown value met:

1. `gomod` must begin with `v` and the rest must parse; else `unknown` with
   `the required version "<gomod>", which is not v and SemVer 2.0.0` (P16 makes this unreachable
   from the check).
2. Each of `ranges` and `versions` that is nil, `null` or `[]` counts as absent; when both are
   absent, `unknown` with `an entry with neither ranges nor versions` (C1, P7).
3. `versions` must decode as a JSON list (`[]json.RawMessage`), else that field is unknown
   (`versions that cannot be decoded`). Each element is read on its own: one that is `null` or
   does not decode into a string is unknown (`a listed version that is not a string`); a string
   that does not parse is unknown (`the version "<v>", which is not SemVer 2.0.0`); a value of
   equal precedence to the version covers it (6.4, line 905 to 906).
4. `ranges` must decode as a JSON list (`[]json.RawMessage`), else unknown (`ranges that cannot be
   decoded`). Each element is read on its own into
   `struct{ Type string; Events []map[string]string }`; an element that is `null` or not an
   object, whose `type` is not a string, whose `events` is not a list, or one of whose events is
   `null` or not an object of string values, is an unknown value of that range alone (`a range that
   cannot be decoded`), and the other ranges are still evaluated. `null` decodes into a struct, a
   string or a map with no error (plan-2-review-trials.md, trial 4, "Surprises" 4), so it is
   checked apart. Each range that decodes, in order: a type other than `SEMVER` or `ECOSYSTEM` is
   unknown (`a range of type "<type>"`); an event that is not a map of exactly one of
   `introduced`, `fixed`, `last_affected`, `limit` is unknown (the event text); a value that is
   neither `introduced` `"0"` nor a `limit` that contains `*` must parse (the version text); a range
   with no `introduced` event, or with both `fixed` and `last_affected`, is unknown. The `limit`
   events are kept out of what follows but the gate: after a stable sort of the range's
   `introduced`, `fixed` and `last_affected` events by version, with `introduced` `"0"` before
   every version, two of these events of different kinds at one version (not `"0"`) are unknown
   (`a range with events of two kinds at one version`). Then the range's `limit` events gate it: it
   applies only when it has none, when one contains `*`, or when the version sorts below one of
   them. Then the schema's pseudo-code walks the sorted events: `introduced` sets covered when the
   version is at or above it (`"0"` always), `fixed` clears it at or above, `last_affected` clears
   it above (section 16, lines 1979 to 1982).
5. Any covering list value or range gives `covered` at once, whatever is unknown elsewhere (6.4,
   lines 783 to 788); otherwise `unknown` when anything was unknown, else `notCovered`.

`describe`: decode `ranges` as a list of raw values, each range as
`struct{ Type string; Events []json.RawMessage }` and each event as `map[string]string` with
exactly one key, so that what does not decode is left out alone (a range, or one event); for each
range left, its events in
record order as `<kind> <value>`; join as "Fixed texts" says. `versions` decodes as a list of raw
values, each into a string; a field that is not a list, or an element that is `null` or does not
decode into a string, is left out. `every` is true when a
range of type `SEMVER` or `ECOSYSTEM`, each of whose events is one of the four kinds with a string
value, has `introduced` `"0"`, no `fixed` and no `last_affected` event, and either no `limit`
event or one that contains `*` (P10).

- [ ] **Step 4: Run the whole suite**

Run: `go test ./...`, then `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./...`, `gofmt -l .` and
`go vet ./...`
Expected: `ok` for every package under both toolchains; `gofmt` and `go vet` clean.

- [ ] **Step 5: Commit**

Message file: `Evaluate an OSV entry's ranges and versions against a go.mod version, failing closed on values gofloor does not know`,
a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| A value of an entry that decides coverage and that gofloor does not know | expose | cover returns unknown with that value's text, so that a caller can tell "covers nothing" from "cannot say" and name the value | `TestUnknownValuesAreNamed`, `TestRangesBeyondTheTrial` |
| An entry with neither ranges nor versions (C1, P7); a ranges or versions field that is not a list; a range or a listed version that cannot be decoded | aggregate | folded into the unknown value above; a covering range or version beside it still wins | `TestHandMadeRanges`, `TestUnknownValuesAreNamed`, `TestRangesBeyondTheTrial` |
| A range or event that describe cannot decode | mask | left out of the text; describe only words what the entry covers, and cover judges the same fields | `TestDescribe` |

Handlers callers must write: 1 (the unknown value)
```

```
git add internal/osv/ranges.go internal/osv/ranges_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```
