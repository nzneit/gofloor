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
		"vulnerabilities", "test",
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

// TestEveryRowNamesAKnownTool: a row's tool is the Go command, gofloor itself or a pinned tool
// (9.2; W1); the rows of tidy, build and test name the Go command, compromised gofloor; a lint row
// names golangci-lint and the vulnerabilities row govulncheck; and each lint row holds its fix.
func TestEveryRowNamesAKnownTool(t *testing.T) {
	l := Embedded()
	fixed := map[string]string{"tidy": "go", "compromised": "gofloor", "build": "go", "test": "go"}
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
