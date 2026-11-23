package checks

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/tools"
)

// govulncheckOut gives testdata/govulncheck/<name>.
func govulncheckOut(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "govulncheck", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestReadVulnRun(t *testing.T) {
	site := []callSite{{file: "internal/greet/greet.go", line: 12}}
	tests := []struct {
		file, checked string
		want          []advisory
	}{
		{"called.json", "example.com/fxcalled", []advisory{
			{id: "GO-2026-0001", module: "example.com/harmless", version: "v1.0.0", fixed: "v1.1.0", level: levelCalled, calls: site},
			{id: "GO-2026-0002", module: "example.com/harmless", version: "v1.0.0", level: levelRequired},
			{id: "GO-2026-0003", module: "stdlib", version: "v1.27.3", fixed: "v1.27.4", level: levelCalled, calls: site},
		}},
		{"imported.json", "example.com/fximported", []advisory{
			{id: "GO-2026-0001", module: "example.com/harmless", version: "v1.0.0", fixed: "v1.1.0", level: levelImported},
			{id: "GO-2026-0002", module: "example.com/harmless", version: "v1.0.0", level: levelRequired},
			{id: "GO-2026-0003", module: "stdlib", version: "v1.27.3", fixed: "v1.27.4", level: levelRequired},
		}},
		{"reqonly.json", "example.com/fxreqonly", []advisory{
			{id: "GO-2026-0003", module: "stdlib", version: "v1.27.3", fixed: "v1.27.4", level: levelRequired},
		}},
	}
	for _, tt := range tests {
		r, err := readVulnRun(govulncheckOut(t, tt.file), tt.checked)
		if err != nil || !reflect.DeepEqual(r.advisories, tt.want) {
			t.Errorf("%s: %+v, %v; want %+v", tt.file, r.advisories, err, tt.want)
		}
		if tt.file == "called.json" && (r.published["GO-2026-0001"] != "2026-03-02T10:00:00Z" || r.published["GO-2026-0003"] != "2026-05-10T15:30:00Z") {
			t.Errorf("published %v", r.published)
		}
	}
}

func TestAStreamGofloorCannotRead(t *testing.T) {
	for _, stdout := range []string{
		"not JSON",
		`{"config":{},"SBOM":{}}`,
		`{"verdict":{}}`,
		`[]`,
		`{"finding":{"osv":"GO-2026-0001","trace":[]}}`,
		`{"osv":{"id":"GO-2026-0001"}}` + "\n" + `{"finding":`,
	} {
		if _, err := readVulnRun(stdout, "example.com/m"); err == nil {
			t.Errorf("%q read with no error", stdout)
		}
	}
}

// TestUnreachable takes each distinct line of H5's table of section 6 that ends with exit code 1:
// only the words that net/http gives a failed request, with the real address, are the database that
// could not be reached (G24); a 404, 500 or 403 status, unreadable data and a missing file could
// not run.
func TestUnreachable(t *testing.T) {
	gap := map[string]bool{"unreachable.txt": true, "proxy-refused.txt": true, "proxy-forbidden.txt": true, "proxy-bad-gateway.txt": true}
	entries, err := os.ReadDir(filepath.Join("testdata", "govulncheck", "stderr"))
	if err != nil || len(entries) != 13 {
		t.Fatalf("%d files, %v", len(entries), err)
	}
	for _, e := range entries {
		out := tools.Output{Code: 1, Stdout: "{\"config\":{}}\n", Stderr: govulncheckOut(t, filepath.Join("stderr", e.Name()))}
		if got := unreachable(out, GoVulnDB); got != gap[e.Name()] {
			t.Errorf("%s with the real address: %v", e.Name(), got)
		}
		if unreachable(out, "file:///db") {
			t.Errorf("%s with another address: a gap", e.Name())
		}
	}
}

func TestMerge(t *testing.T) {
	r := vulnRun{published: map[string]string{"GO-1": "2026-01-01T00:00:00Z"}, advisories: []advisory{
		{id: "GO-1", module: "m", version: "v1.0.0", fixed: "v1.0.1", level: levelImported}}}
	r.merge(vulnRun{published: map[string]string{"GO-2": "2026-02-01T00:00:00Z"}, advisories: []advisory{
		{id: "GO-1", module: "m", version: "v1.0.0", fixed: "v1.0.1", level: levelCalled, calls: []callSite{{"b.go", 3}, {"a.go", 9}}},
		{id: "GO-2", module: "m", version: "v1.0.0", level: levelRequired}}})
	r.merge(vulnRun{advisories: []advisory{{id: "GO-1", module: "m", version: "v1.0.0", fixed: "v1.0.1", level: levelRequired, calls: []callSite{{"a.go", 9}}}}})
	want := []advisory{
		{id: "GO-1", module: "m", version: "v1.0.0", fixed: "v1.0.1", level: levelCalled, calls: []callSite{{"a.go", 9}, {"b.go", 3}}},
		{id: "GO-2", module: "m", version: "v1.0.0", level: levelRequired},
	}
	if !reflect.DeepEqual(r.advisories, want) || len(r.published) != 2 {
		t.Fatalf("%+v", r)
	}
}

// calledWithACopy gives called.json with a second copy of its first osv message
// at its end, the copy's published value replaced by published.
func calledWithACopy(t *testing.T, published string) string {
	t.Helper()
	s := govulncheckOut(t, "called.json")
	start := strings.Index(s, "{\n  \"osv\": {")
	if start < 0 {
		t.Fatal("called.json holds no osv message")
	}
	n := strings.Index(s[start:], "\n}\n")
	if n < 0 {
		t.Fatal("called.json's first osv message has no end")
	}
	osv := s[start : start+n+len("\n}\n")]
	const old = `"published": "2026-05-10T15:30:00Z"`
	if !strings.Contains(osv, `"id": "GO-2026-0003"`) || strings.Count(osv, old) != 1 {
		t.Fatalf("called.json's first osv message is not GO-2026-0003's:\n%s", osv)
	}
	return s + strings.Replace(osv, old, `"published": "`+published+`"`, 1)
}

// TestAnAdvisoryPrintedTwice: the real database prints some advisories twice,
// as two equal copies; a stream with one osv message given twice reads as the
// stream with it once.
func TestAnAdvisoryPrintedTwice(t *testing.T) {
	once, err := readVulnRun(govulncheckOut(t, "called.json"), "example.com/fxcalled")
	if err != nil {
		t.Fatal(err)
	}
	twice, err := readVulnRun(calledWithACopy(t, "2026-05-10T15:30:00Z"), "example.com/fxcalled")
	if err != nil || !reflect.DeepEqual(twice, once) {
		t.Errorf("with GO-2026-0003's osv message twice: %+v, %v; want %+v", twice, err, once)
	}
}

// TestTwoPublicationsOfOneAdvisory: two osv messages with the same id and
// different published values are an error, numbered by the second copy, so
// that no date is chosen in silence.
func TestTwoPublicationsOfOneAdvisory(t *testing.T) {
	r, err := readVulnRun(calledWithACopy(t, "2026-05-11T15:30:00Z"), "example.com/fxcalled")
	if err == nil || !strings.HasPrefix(err.Error(), "15th message: ") {
		t.Errorf("with GO-2026-0003 published twice, on two dates: %+v, %v; want the error of the 15th message", r, err)
	}
}

// TestAMessageValueGofloorCannotRead: a message with one known key whose value
// is not what the reading takes is an error too.
func TestAMessageValueGofloorCannotRead(t *testing.T) {
	for _, stdout := range []string{
		`{}`,
		`{"osv":[]}`,
		`{"osv":{"id":"GO-2026-0001","published":7}}`,
		`{"finding":5}`,
		`{"finding":{"osv":"GO-2026-0001","trace":[{"module":"m","position":{"line":"5"}}]}}`,
	} {
		if r, err := readVulnRun(stdout, "example.com/m"); err == nil || !strings.HasPrefix(err.Error(), "1th message: ") {
			t.Errorf("%q: %+v, %v; want the error of the 1th message", stdout, r, err)
		}
	}
}

// TestACalledFindingWithNoFrameInTheModule: a called finding whose trace leaves
// the checked module out gives the level called and no call site.
func TestACalledFindingWithNoFrameInTheModule(t *testing.T) {
	stdout := `{"finding":{"osv":"GO-2026-0001","fixed_version":"v1.1.0","trace":[` +
		`{"module":"example.com/harmless","version":"v1.0.0","package":"example.com/harmless","function":"Hello","position":{"filename":"harmless.go","line":5}},` +
		`{"module":"example.com/other","version":"v0.1.0","package":"example.com/other","function":"Run","position":{"filename":"other.go","line":8}}]}}`
	r, err := readVulnRun(stdout, "example.com/m")
	want := []advisory{{id: "GO-2026-0001", module: "example.com/harmless", version: "v1.0.0", fixed: "v1.1.0", level: levelCalled}}
	if err != nil || !reflect.DeepEqual(r.advisories, want) {
		t.Errorf("%+v, %v; want %+v", r.advisories, err, want)
	}
}
