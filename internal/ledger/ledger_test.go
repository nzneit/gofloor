package ledger

import (
	"regexp"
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
	want := []string{
		"tidy", "compromised", "build",
		"errcheck", "gofumpt", "modernize", "noctx", "thelper", "forcetypeassert", "predeclared",
		"unparam", "staticcheck", "errorlint", "musttag", "exhaustive", "dupword", "errchkjson",
		"gocritic", "ineffassign", "nilerr", "bodyclose", "makezero", "unused", "wastedassign",
		"recvcheck", "copyloopvar", "durationcheck", "gocheckcompilerdirectives", "goimports",
		"misspell", "nilnesserr", "nolintlint", "reassign", "unconvert", "usetesting",
		"deadexport", "vulnerabilities", "test", "crap",
	}
	if !slices.Equal(rules, want) {
		t.Fatalf("rules = %v, want %v", rules, want)
	}
}

// TestTheToolsArePinned holds the pins of section 3 and the go line of each tool's module file
// (4.1; 9.2; tried on go1.26.0 and go1.27.3).
func TestTheToolsArePinned(t *testing.T) {
	want := []Tool{
		{Name: "golangci-lint", Module: "github.com/golangci/golangci-lint/v2", Package: "github.com/golangci/golangci-lint/v2/cmd/golangci-lint", Version: "v2.15.0", Toolchain: "go1.26.0"},
		{Name: "govulncheck", Module: "golang.org/x/vuln", Package: "golang.org/x/vuln/cmd/govulncheck", Version: "v1.10.0", Toolchain: "go1.26.0"},
	}
	if got := Embedded().Tools; !slices.Equal(got, want) {
		t.Fatalf("Tools = %+v, want %+v", got, want)
	}
	if tool, ok := Embedded().Tool("govulncheck"); !ok || tool.Version != "v1.10.0" {
		t.Errorf("Tool(govulncheck) = %+v, %v", tool, ok)
	}
	if _, ok := Embedded().Tool("go"); ok {
		t.Error("Tool(go) found a pinned tool")
	}
}

// TestTheProgramIsRecorded holds the record of the program gofloor builds from its own source: its
// name, the module of the library it is built on, the version its go.mod requires and its go line as
// a toolchain (the deadexport design, 6.1; V19).
func TestTheProgramIsRecorded(t *testing.T) {
	want := []Program{{Name: "deadexport", Module: "golang.org/x/tools", Version: "v0.53.0", Toolchain: "go1.26.0"}}
	if got := Embedded().Programs; !slices.Equal(got, want) {
		t.Fatalf("Programs = %+v, want %+v", got, want)
	}
}

// TestEveryRowNamesAKnownTool: a row's tool is the Go command, gofloor itself or a pinned tool
// (9.2; W1); the rows of tidy, build and test name the Go command, compromised, crap and deadexport
// gofloor; a lint row names golangci-lint and the vulnerabilities row govulncheck; and each lint
// row holds its fix.
func TestEveryRowNamesAKnownTool(t *testing.T) {
	l := Embedded()
	fixed := map[string]string{"tidy": "go", "compromised": "gofloor", "build": "go", "test": "go", "crap": "gofloor", "deadexport": "gofloor"}
	byCheck := map[string]string{"lint": "golangci-lint", "vulnerabilities": "govulncheck"}
	for _, r := range l.Rows {
		if r.Check == "" || r.DefectClass == "" || r.Reason == "" || r.Fixture == "" || len(r.Expect) == 0 {
			t.Errorf("row %q lacks a field: %+v", r.Rule, r)
		}
		if want, ok := fixed[r.Rule]; ok && r.Tool != want {
			t.Errorf("row %q: tool %q, want %q", r.Rule, r.Tool, want)
		}
		if want, ok := byCheck[r.Check]; ok && r.Tool != want {
			t.Errorf("row %q: tool %q, want %q", r.Rule, r.Tool, want)
		}
		if r.Check == "lint" && r.Fix == "" {
			t.Errorf("row %q has no fix", r.Rule)
		}
		if _, pinned := l.Tool(r.Tool); !pinned && r.Tool != "go" && r.Tool != "gofloor" {
			t.Errorf("row %q names the tool %q, which this ledger does not pin", r.Rule, r.Tool)
		}
	}
}

// TestEverySilencerCompiles: a row's patterns are Go regular expressions (J35).
func TestEverySilencerCompiles(t *testing.T) {
	for _, r := range Embedded().Rows {
		for _, p := range r.Silencers {
			if _, err := regexp.Compile(p); err != nil {
				t.Errorf("row %q: %v", r.Rule, err)
			}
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
	off.Tools[0].Version = "changed"
	if l.Tools[0].Version != "v2.15.0" {
		t.Fatalf("Without's copy shares its tools: l.Tools[0].Version = %q, want %q", l.Tools[0].Version, "v2.15.0")
	}
	off.Programs[0].Version = "changed"
	if l.Programs[0].Version != "v0.53.0" {
		t.Fatalf("Without's copy shares its programs: l.Programs[0].Version = %q, want %q", l.Programs[0].Version, "v0.53.0")
	}
	releases, expect := slices.Clone(l.SupportedGoReleases), l.Rows[0].Expect[0]
	off.SupportedGoReleases[0] = "9.99"
	off.Rows[0].Expect[0] = "changed"
	if !slices.Equal(l.SupportedGoReleases, releases) {
		t.Errorf("Without's copy shares its releases: they became %v", l.SupportedGoReleases)
	}
	if l.Rows[0].Expect[0] != expect {
		t.Errorf("Without's copy shares a row's expect: the first became %q", l.Rows[0].Expect[0])
	}

	p, err := Parse([]byte(`{"supported_go_releases":["1.26"],"tools":[],"rows":[{"rule":"x","check":"lint","settings":{"a":1},"silencers":["^//x"]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	copied := p.Without("y")
	copied.Rows[0].Settings[0] = 'X'
	copied.Rows[0].Silencers[0] = "changed"
	if got := string(p.Rows[0].Settings); got != `{"a":1}` {
		t.Errorf("Without's copy shares a row's settings: they became %s", got)
	}
	if got := p.Rows[0].Silencers[0]; got != "^//x" {
		t.Errorf("Without's copy shares a row's silencers: the first became %q", got)
	}
	if copied.Rows[0].Evidence != nil {
		t.Errorf("Without's copy gave a row without evidence one: %+v", copied.Rows[0].Evidence)
	}

	lint := slices.IndexFunc(l.Rows, func(r Row) bool { return r.Check == "lint" })
	offLint := slices.IndexFunc(off.Rows, func(r Row) bool { return r.Rule == l.Rows[lint].Rule })
	findings, sentence := *l.Rows[lint].Evidence.Repos[0].Findings.Number, l.Rows[lint].Evidence.Repos[0].Read.NotMeasured
	*off.Rows[offLint].Evidence.Repos[0].Findings.Number = 0
	off.Rows[offLint].Evidence.Repos[0].Read.NotMeasured = "changed"
	if *l.Rows[lint].Evidence.Repos[0].Findings.Number != findings {
		t.Errorf("Without's copy shares a row's findings: the first lint row's became %d, had %d", *l.Rows[lint].Evidence.Repos[0].Findings.Number, findings)
	}
	if l.Rows[lint].Evidence.Repos[0].Read.NotMeasured != sentence {
		t.Errorf("Without's copy shares a row's read sample: the first lint row's became %q", l.Rows[lint].Evidence.Repos[0].Read.NotMeasured)
	}

	// A ledger of the test's own with a number in every cell: no cell of the copy shares a
	// number's address with the ledger it was made from.
	one, two, three := 1, 2, 3
	own := &Ledger{Rows: []Row{{Rule: "x", Check: "lint", Evidence: &Evidence{Repos: []RepoEvidence{
		{Findings: &Measurement{Number: &one}, Read: &ReadSample{Read: &two, WouldFix: &three}},
		{Time: &Measurement{Number: &one}},
		{},
	}}}}}
	copyOfOwn := own.Without("none")
	*copyOfOwn.Rows[0].Evidence.Repos[0].Findings.Number = 0
	*copyOfOwn.Rows[0].Evidence.Repos[0].Read.Read = 0
	*copyOfOwn.Rows[0].Evidence.Repos[0].Read.WouldFix = 0
	*copyOfOwn.Rows[0].Evidence.Repos[1].Time.Number = 0
	if one != 1 || two != 2 || three != 3 {
		t.Errorf("Without's copy shares a cell's number: %d, %d, %d; want 1, 2, 3", one, two, three)
	}
	if c := copyOfOwn.Rows[0].Evidence.Repos[2]; c.Findings != nil || c.Time != nil || c.Read != nil {
		t.Errorf("Without's copy made a cell where the ledger has none: %+v", c)
	}
}

func TestParseRefusesUnknownFields(t *testing.T) {
	for _, data := range []string{
		`{"supported_go_releases":["1.26"],"rows":[{"rule":"x","colour":"red"}]}`,
		`{"supported_go_releases":["1.26"],"rows":[{"rule":"x","version":"v1.0.0"}]}`,
	} {
		if _, err := Parse([]byte(data)); err == nil {
			t.Errorf("Parse accepted an unknown field: %s", data)
		}
	}
}

// TestParseRefusesTextAfterTheObject: a ledger file holds one JSON value; a tail left by an edit would
// otherwise drop rows or tools in silence.
func TestParseRefusesTextAfterTheObject(t *testing.T) {
	if _, err := Parse([]byte(`{"supported_go_releases":["1.26"]} {"rows":[]}`)); err == nil {
		t.Fatal("Parse accepted text after the object")
	}
}

// TestEveryRowHasEvidence: every row holds the day and the two repositories, and every cell is a
// number or the sentence that says why, never a default (9.1, point 4).
func TestEveryRowHasEvidence(t *testing.T) {
	repos := []string{"rollproof", "github/gh-actions-lock"}
	for _, r := range Embedded().Rows {
		e := r.Evidence
		if e == nil || !regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`).MatchString(e.Date) {
			t.Errorf("row %q: evidence %+v", r.Rule, e)
			continue
		}
		if len(e.Repos) != len(repos) {
			t.Errorf("row %q: %d repositories", r.Rule, len(e.Repos))
			continue
		}
		for i, re := range e.Repos {
			if re.Name != repos[i] || re.Commit == "" || re.Toolchain == "" {
				t.Errorf("row %q: repository %d is %+v", r.Rule, i, re)
			}
			switch r.Check {
			case "lint":
				if re.Findings == nil || re.Read == nil || re.Time != nil || !measured(re.Findings) || !measuredRead(re.Read) {
					t.Errorf("row %q: a lint row's cells are %+v", r.Rule, re)
				}
			case "crap", "deadexport":
				if re.Findings == nil || re.Read == nil || re.Time == nil || !measured(re.Findings) || !measuredRead(re.Read) || !measured(re.Time) {
					t.Errorf("row %q: the row %s's cells are %+v", r.Rule, r.Check, re)
				}
			default:
				if re.Time == nil || re.Findings != nil || re.Read != nil || !measured(re.Time) {
					t.Errorf("row %q: another row's cells are %+v", r.Rule, re)
				}
			}
		}
	}
}

// measured: exactly one of a number and a sentence, and the number is not negative.
func measured(m *Measurement) bool {
	return m.Number != nil && m.NotMeasured == "" && *m.Number >= 0 || m.Number == nil && m.NotMeasured != ""
}

// measuredRead: exactly one of two numbers and a sentence; the numbers are not negative, and no
// more would be fixed than were read.
func measuredRead(r *ReadSample) bool {
	return r.Read != nil && r.WouldFix != nil && r.NotMeasured == "" && *r.Read >= 0 && *r.WouldFix >= 0 && *r.WouldFix <= *r.Read ||
		r.Read == nil && r.WouldFix == nil && r.NotMeasured != ""
}

// TestMeasuredAndMeasuredRead: a cell is a number or the sentence that says why, never both and
// never neither, and a number is not negative; a read sample's two numbers obey the same rule, and
// no more would be fixed than were read.
func TestMeasuredAndMeasuredRead(t *testing.T) {
	n := func(v int) *int { return &v }
	for _, c := range []struct {
		name string
		got  bool
		want bool
	}{
		{"read sample 5/2", measuredRead(&ReadSample{Read: n(5), WouldFix: n(2)}), true},
		{"read sample 0/0, a measured zero", measuredRead(&ReadSample{Read: n(0), WouldFix: n(0)}), true},
		{"read sample with the sentence alone", measuredRead(&ReadSample{NotMeasured: "why"}), true},
		{"read sample 0/-1, a negative would-fix", measuredRead(&ReadSample{Read: n(0), WouldFix: n(-1)}), false},
		{"read sample -1/-1", measuredRead(&ReadSample{Read: n(-1), WouldFix: n(-1)}), false},
		{"read sample 2/5, more fixed than read", measuredRead(&ReadSample{Read: n(2), WouldFix: n(5)}), false},
		{"read sample with read alone", measuredRead(&ReadSample{Read: n(5)}), false},
		{"read sample 5/2 with the sentence", measuredRead(&ReadSample{Read: n(5), WouldFix: n(2), NotMeasured: "why"}), false},
		{"the zero read sample", measuredRead(&ReadSample{}), false},
		{"measurement 3", measured(&Measurement{Number: n(3)}), true},
		{"measurement 0, a measured zero", measured(&Measurement{Number: n(0)}), true},
		{"measurement with the sentence alone", measured(&Measurement{NotMeasured: "why"}), true},
		{"measurement -1", measured(&Measurement{Number: n(-1)}), false},
		{"measurement 1 with the sentence", measured(&Measurement{Number: n(1), NotMeasured: "why"}), false},
		{"the zero measurement", measured(&Measurement{}), false},
	} {
		if c.got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, c.got, c.want)
		}
	}
}
