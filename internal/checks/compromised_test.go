package checks_test

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/osv"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/settings"
	"github.com/nzneit/gofloor/internal/tools"
)

var now = time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)

// record is an archive member holding one record with id, the extra top-level fields extra (each
// ending in a comma, or ""), and one Go entry for module with the given events.
func record(name, id, extra, module, events string) floortest.Member {
	return floortest.Member{Name: name, Data: []byte(`{"id":"` + id + `",` + extra + `"affected":[{"package":{"ecosystem":"Go","name":"` +
		module + `"},"ranges":[{"type":"SEMVER","events":[` + events + `]}]}]}`)}
}

var (
	madeUp  = record("MAL-2026-0001.json", "MAL-2026-0001", "", "example.com/harmless", `{"introduced":"0"},{"fixed":"1.1.0"}`)
	every   = record("MAL-2026-0002.json", "MAL-2026-0002", "", "example.com/harmless", `{"introduced":"0"}`)
	fork    = record("MAL-2026-0010.json", "MAL-2026-0010", "", "example.com/fork", `{"introduced":"0"}`)
	notJSON = floortest.Member{Name: "MAL-2026-0000.json", Data: []byte(`{"id": "MAL-2026-0000", "affected": [`)}
	gitOnly = floortest.Member{Name: "MAL-2026-0003.json", Data: []byte(`{"id":"MAL-2026-0003","affected":[{"package":{"ecosystem":"Go","name":"example.com/harmless"},"ranges":[{"type":"GIT","events":[{"introduced":"0"}]}]}]}`)}
)

// oneRequire is the go.mod of a module that requires example.com/harmless at version, on line 5,
// and what go mod edit -json prints for it under go1.27.3.
func oneRequire(version string) (string, string) {
	return "module example.com/m\n\ngo 1.26.0\n\nrequire example.com/harmless " + version + "\n",
		`{"Module":{"Path":"example.com/m"},"Go":"1.26.0","Require":[{"Path":"example.com/harmless","Version":"` + version + `"}]}`
}

// run is one run of compromised in a module of its own.
type run struct {
	goMod, edit string             // the go.mod text, and what go mod edit -json prints for it
	code        int                // go mod edit -json's exit code
	members     []floortest.Member // the archive; nil for none
	last        time.Time          // the state file's time; zero for none
	cache       string             // a cache folder the test made, in place of members and last; "" for none
	address     string             // the archive's address; "" for one that refuses
	setting     string             // the reason of compromised.allow_unverified true; "" for the setting off
	floorJSON   bool
}

// runCompromised runs compromised as the runner would, on an archive in a cache folder of its own
// whose refresh is refused unless r names an address, and gives the result, the module's go.mod
// path and the archive's address.
func runCompromised(t *testing.T, r run) (checks.Result, string, string) {
	t.Helper()
	dir := floortest.WriteModule(t, map[string]string{"go.mod": r.goMod})
	address, cache := r.address, r.cache
	if address == "" {
		address = floortest.RefusingAddress(t)
	}
	if cache == "" {
		cache = floortest.CacheFolder(t, r.members, r.last)
	}
	loader := osv.NewLoader(osv.Source{
		Dir:     filepath.Join(cache, "osv"),
		Address: address, UserAgent: "gofloor/test", Now: func() time.Time { return now },
	})
	policy, _ := settings.ForProfile("standard")
	if r.setting != "" {
		policy.AllowUnverified, policy.Reasons = true, map[string]string{"compromised": r.setting}
	}
	exec := func(_ context.Context, d string, env, argv []string) tools.Output {
		if d != dir || !slices.Equal(argv, []string{"go", "mod", "edit", "-json"}) || !slices.Contains(env, "GOFLAGS=-buildvcs=false") {
			t.Errorf("ran %q in %s with %q; want go mod edit -json in Plain's environment", argv, d, env)
		}
		return tools.Output{Stdout: r.edit, Code: r.code}
	}
	in := checks.Input{
		Shared: checks.Shared{Policy: policy, OSV: loader, FloorJSON: r.floorJSON},
		Module: &repo.Module{Path: ".", Dir: dir},
		Go:     tools.Go{Dir: dir, Toolchain: "go1.27.3", Exec: exec},
	}
	return checks.Compromised.Run(context.Background(), in), filepath.Join(dir, "go.mod"), address
}

// plainServer starts a plain-HTTP test server with h and gives the archive's address on it. The
// client takes such an address as it takes any (osv's TestTheClientSendsItsUserAgentAndNoAcceptEncoding
// does the same), and a loopback address never goes through a proxy (osv's
// TestTheClientTakesItsProxyFromTheEnvironment holds that); a test outside osv cannot give the
// client a TLS test server's roots.
func plainServer(t *testing.T, h http.HandlerFunc) string {
	t.Helper()
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	return ts.URL + "/Go/all.zip"
}

// googHash is the x-goog-hash value the server gives for b.
func googHash(b []byte) string {
	var sum [4]byte
	binary.BigEndian.PutUint32(sum[:], crc32.Checksum(b, crc32.MakeTable(crc32.Castagnoli)))
	return "crc32c=" + base64.StdEncoding.EncodeToString(sum[:])
}

// Blocks of "Fixed texts", as Text lines.
var (
	blockF = []string{
		"If this code already ran on a machine, the secrets that machine could reach may be exposed.",
		"Tell whoever handles security for this repository.",
	}
	blockWFile = []string{
		"as unverified by writing this floor.json in the root module's folder:",
		"  {", `    "compromised": {`, `      "allow_unverified": true,`, `      "reason": ""`, "    }", "  }",
		`Write why between the quotes of "reason"; an empty reason is refused.`,
	}
	blockE = []string{
		"A dependency that a readable report covers still fails. The tests run with or",
		"without the setting, since only a failure of this check stops them. While the",
		"setting is on, a malicious module named in a record that cannot be read, or any",
		"malicious module while gofloor has no copy of the archive, goes unnoticed apart from",
		"a line in every run's output, and a CI run with it passes.",
	}
	blockD = []string{
		"This is a decision for this repository's owners: an author reports this output and",
		"does not edit floor.json.",
	}
)

// specPart gives, from the expected output internal/report/testdata/<file>, the lines of the part
// headed heading without their first two spaces, with the spec's archive address, read from the
// part's "Archive:" line, replaced by address: no test source names the real address.
func specPart(t *testing.T, file, heading, address string) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(floortest.ModuleRoot(t), "internal", "report", "testdata", file))
	if err != nil {
		t.Fatal(err)
	}
	_, rest, ok := strings.Cut(string(b), "\n"+heading+"\n")
	if !ok {
		t.Fatalf("%s has no part headed %q", file, heading)
	}
	part, _, _ := strings.Cut(rest, "\n\n")
	var lines []string
	for line := range strings.SplitSeq(part, "\n") {
		lines = append(lines, strings.TrimPrefix(line, "  "))
	}
	for i, line := range lines {
		if spec, ok := strings.CutPrefix(line, "  Archive: "); ok {
			lines[i] = "  Archive: " + address
			for j := range lines {
				lines[j] = strings.ReplaceAll(lines[j], spec, address)
			}
		}
	}
	return lines
}

// TestCompromisedDeclares: compromised reads only go.mod, so neither a module with no packages nor a
// failed fetch keeps it from running (5, rule 7; 8, mechanic 2), and its FAIL stops test (5, rule 12).
func TestCompromisedDeclares(t *testing.T) {
	c := checks.Compromised
	if c.Name != "compromised" || c.NeedsPackages || c.NeedsDependencies || len(c.After) != 0 || c.StopNote != "a compromised dependency" {
		t.Fatalf("Compromised = %+v", c)
	}
}

func TestCompromisedPassesWhenNoRecordCovers(t *testing.T) {
	goMod, edit := oneRequire("v1.1.0")
	r, _, _ := runCompromised(t, run{goMod: goMod, edit: edit, members: []floortest.Member{madeUp}, last: now})
	if !reflect.DeepEqual(r, checks.Result{}) {
		t.Fatalf("Compromised = %+v, want ok with nothing more", r)
	}
}

// TestCompromisedFailsACoveredDependency: the message of 6.4 for a report that covers some versions,
// at the require line (P8, P10), and block F once (5, rule 12).
func TestCompromisedFailsACoveredDependency(t *testing.T) {
	goMod, edit := oneRequire("v1.0.0")
	r, gomod, _ := runCompromised(t, run{goMod: goMod, edit: edit, members: []floortest.Member{madeUp}, last: now})
	want := checks.Result{
		Outcome: checks.Fail, Note: "1 dependency reported as malicious",
		Groups: []checks.Group{{Rule: "compromised", Count: 1, Findings: []checks.Finding{{File: gomod, Line: 5, Message: "require example.com/harmless v1.0.0\n" +
			"MAL-2026-0001 reports example.com/harmless v1.0.0 as malicious and covers: introduced 0, fixed 1.1.0\n" +
			"Move to a version that the report does not cover, or remove the dependency.\n" +
			"Do not run the tests or the program before that."}}}},
		Text: blockF,
	}
	if !reflect.DeepEqual(r, want) {
		t.Fatalf("Compromised =\n%+v\nwant\n%+v", r, want)
	}
}

func TestCompromisedReportsOfOneAndOfSeveralIdentifiers(t *testing.T) {
	goMod, edit := oneRequire("v1.0.0")
	alias := record("GO-2026-0007.json", "GO-2026-0007", `"aliases":["MAL-2026-0001"],`, "example.com/harmless", `{"introduced":"0"}`)
	other := record("MAL-2026-0004.json", "MAL-2026-0004", "", "example.com/harmless", `{"introduced":"0"},{"fixed":"1.0.5"}`)
	tests := []struct {
		name    string
		members []floortest.Member
		lines   []string // the message's lines after its first
	}{
		{"every version", []floortest.Member{every}, []string{
			"MAL-2026-0002 reports example.com/harmless v1.0.0 as malicious and covers every version.",
			"Remove the dependency.",
		}},
		{"two records name one identifier (7, rule 5)", []floortest.Member{madeUp, alias}, []string{
			"MAL-2026-0001 reports example.com/harmless v1.0.0 as malicious and covers: introduced 0, fixed 1.1.0 (in MAL-2026-0001.json); every version (in GO-2026-0007.json)",
			"Remove the dependency.",
		}},
		{"two identifiers", []floortest.Member{madeUp, other}, []string{
			"MAL-2026-0001 reports example.com/harmless v1.0.0 as malicious and covers: introduced 0, fixed 1.1.0",
			"MAL-2026-0004 reports example.com/harmless v1.0.0 as malicious and covers: introduced 0, fixed 1.0.5",
			"Move to a version that these reports do not cover, or remove the dependency.",
		}},
		{"two identifiers, one covering every version", []floortest.Member{madeUp, every}, []string{
			"MAL-2026-0001 reports example.com/harmless v1.0.0 as malicious and covers: introduced 0, fixed 1.1.0",
			"MAL-2026-0002 reports example.com/harmless v1.0.0 as malicious and covers every version.",
			"Remove the dependency.",
		}},
	}
	for _, tt := range tests {
		r, _, _ := runCompromised(t, run{goMod: goMod, edit: edit, members: tt.members, last: now})
		want := strings.Join(append(append([]string{"require example.com/harmless v1.0.0"}, tt.lines...), "Do not run the tests or the program before that."), "\n")
		if r.Outcome != checks.Fail || len(r.Groups) != 1 || r.Groups[0].Findings[0].Message != want {
			t.Errorf("%s: Compromised = %+v\nwant the message\n%s", tt.name, r, want)
		}
	}
}

// TestCompromisedFindingWithNoLine: when the scan finds no line for a requirement, the finding has
// the file and line 0, and its message still names the module (P8).
func TestCompromisedFindingWithNoLine(t *testing.T) {
	_, edit := oneRequire("v1.0.0")
	r, gomod, _ := runCompromised(t, run{goMod: "module example.com/m\n\ngo 1.26.0\n", edit: edit, members: []floortest.Member{madeUp}, last: now})
	if r.Outcome != checks.Fail || len(r.Groups) != 1 || r.Groups[0].Findings[0].File != gomod || r.Groups[0].Findings[0].Line != 0 ||
		!strings.HasPrefix(r.Groups[0].Findings[0].Message, "require example.com/harmless v1.0.0\n") {
		t.Fatalf("Compromised = %+v", r)
	}
}

// TestCompromisedMatchesAReplacement: P14; the finding points at the replace line when the
// covered version is the replacement's (P8).
func TestCompromisedMatchesAReplacement(t *testing.T) {
	const head = "module example.com/m\n\ngo 1.26.0\n\nrequire example.com/harmless v1.0.0\n\n"
	const req = `"Require":[{"Path":"example.com/harmless","Version":"v1.0.0"}]`
	tests := []struct {
		name, replace, replaceJSON string
		members                    []floortest.Member
		messages                   []string // one per finding, "" for none
		lines                      []int
	}{
		{
			"no version on the left", "replace example.com/harmless => example.com/fork v1.2.4\n",
			`[{"Old":{"Path":"example.com/harmless"},"New":{"Path":"example.com/fork","Version":"v1.2.4"}}]`,
			[]floortest.Member{fork},
			[]string{"replace example.com/harmless => example.com/fork v1.2.4\n" +
				"MAL-2026-0010 reports example.com/fork v1.2.4 as malicious and covers every version.\n" +
				"Change or remove this replace line.\nDo not run the tests or the program before that."},
			[]int{7},
		},
		{
			"the required version on the left", "replace example.com/harmless v1.0.0 => example.com/fork v1.2.4\n",
			`[{"Old":{"Path":"example.com/harmless","Version":"v1.0.0"},"New":{"Path":"example.com/fork","Version":"v1.2.4"}}]`,
			[]floortest.Member{fork},
			[]string{"replace example.com/harmless v1.0.0 => example.com/fork v1.2.4\n" +
				"MAL-2026-0010 reports example.com/fork v1.2.4 as malicious and covers every version.\n" +
				"Change or remove this replace line.\nDo not run the tests or the program before that."},
			[]int{7},
		},
		{
			"another version on the left", "replace example.com/harmless v1.9.9 => example.com/fork v1.2.4\n",
			`[{"Old":{"Path":"example.com/harmless","Version":"v1.9.9"},"New":{"Path":"example.com/fork","Version":"v1.2.4"}}]`,
			[]floortest.Member{fork},
			nil, nil,
		},
		{
			"a folder", "replace example.com/harmless => ../harmless\n",
			`[{"Old":{"Path":"example.com/harmless"},"New":{"Path":"../harmless"}}]`,
			[]floortest.Member{madeUp},
			[]string{"require example.com/harmless v1.0.0\n" +
				"A replace line applies to it (line 7): replace example.com/harmless => ../harmless\n" +
				"MAL-2026-0001 reports example.com/harmless v1.0.0 as malicious and covers: introduced 0, fixed 1.1.0\n" +
				"Move to a version that the report does not cover, or remove the dependency.\n" +
				"Do not run the tests or the program before that."},
			[]int{5},
		},
		{
			"a left side that no requirement names", "replace example.com/other => example.com/fork v1.2.4\n",
			`[{"Old":{"Path":"example.com/other"},"New":{"Path":"example.com/fork","Version":"v1.2.4"}}]`,
			[]floortest.Member{fork},
			nil, nil,
		},
		// The replace with no version comes first, so that taking the first match in file order fails.
		{
			"the versioned replace wins (P14)", "replace example.com/harmless => example.com/fork v1.2.4\n\nreplace example.com/harmless v1.0.0 => example.com/safe v1.0.0\n",
			`[{"Old":{"Path":"example.com/harmless"},"New":{"Path":"example.com/fork","Version":"v1.2.4"}},{"Old":{"Path":"example.com/harmless","Version":"v1.0.0"},"New":{"Path":"example.com/safe","Version":"v1.0.0"}}]`,
			[]floortest.Member{fork},
			nil, nil,
		},
		{
			"a replace line the scan does not find", "",
			`[{"Old":{"Path":"example.com/harmless"},"New":{"Path":"../harmless"}}]`,
			[]floortest.Member{madeUp},
			[]string{"require example.com/harmless v1.0.0\n" +
				"A replace line applies to it: replace example.com/harmless => ../harmless\n" +
				"MAL-2026-0001 reports example.com/harmless v1.0.0 as malicious and covers: introduced 0, fixed 1.1.0\n" +
				"Move to a version that the report does not cover, or remove the dependency.\n" +
				"Do not run the tests or the program before that."},
			[]int{5},
		},
		{
			"both versions covered", "replace example.com/harmless => example.com/fork v1.2.4\n",
			`[{"Old":{"Path":"example.com/harmless"},"New":{"Path":"example.com/fork","Version":"v1.2.4"}}]`,
			[]floortest.Member{madeUp, fork},
			[]string{
				"require example.com/harmless v1.0.0\n" +
					"A replace line applies to it (line 7): replace example.com/harmless => example.com/fork v1.2.4\n" +
					"MAL-2026-0001 reports example.com/harmless v1.0.0 as malicious and covers: introduced 0, fixed 1.1.0\n" +
					"Move to a version that the report does not cover, or remove the dependency.\n" +
					"Do not run the tests or the program before that.",
				"replace example.com/harmless => example.com/fork v1.2.4\n" +
					"MAL-2026-0010 reports example.com/fork v1.2.4 as malicious and covers every version.\n" +
					"Change or remove this replace line.\nDo not run the tests or the program before that.",
			},
			[]int{5, 7},
		},
	}
	for _, tt := range tests {
		edit := `{"Module":{"Path":"example.com/m"},"Go":"1.26.0",` + req + `,"Replace":` + tt.replaceJSON + `}`
		r, _, _ := runCompromised(t, run{goMod: head + tt.replace, edit: edit, members: tt.members, last: now})
		if tt.messages == nil {
			if r.Outcome != checks.OK {
				t.Errorf("%s: Compromised = %+v, want ok", tt.name, r)
			}
			continue
		}
		var messages []string
		var lines []int
		if len(r.Groups) == 1 {
			for _, f := range r.Groups[0].Findings {
				messages, lines = append(messages, f.Message), append(lines, f.Line)
			}
		}
		note := "1 dependency reported as malicious"
		if len(tt.messages) > 1 {
			note = fmt.Sprintf("%d dependencies reported as malicious", len(tt.messages))
		}
		if r.Outcome != checks.Fail || r.Note != note || r.Groups[0].Count != len(tt.messages) || !slices.Equal(messages, tt.messages) || !slices.Equal(lines, tt.lines) {
			t.Errorf("%s: Compromised = %+v\nwant the note %q and messages %q at lines %v", tt.name, r, note, tt.messages, tt.lines)
		}
	}
}

// TestCompromisedIndirectDependencyByAnAlias is Review Focus 4: a GO- record that names a MAL-
// identifier under aliases, for a requirement marked // indirect (6.4, Which records count; P9).
func TestCompromisedIndirectDependencyByAnAlias(t *testing.T) {
	goMod := "module example.com/m\n\ngo 1.26.0\n\nrequire example.com/harmless v1.0.0 // indirect\n"
	edit := `{"Module":{"Path":"example.com/m"},"Go":"1.26.0","Require":[{"Path":"example.com/harmless","Version":"v1.0.0","Indirect":true}]}`
	alias := record("GO-2026-0007.json", "GO-2026-0007", `"aliases":["MAL-2026-0007"],`, "example.com/harmless", `{"introduced":"0"}`)
	r, _, _ := runCompromised(t, run{goMod: goMod, edit: edit, members: []floortest.Member{alias}, last: now})
	want := "require example.com/harmless v1.0.0 // indirect\n" +
		"MAL-2026-0007 reports example.com/harmless v1.0.0 as malicious and covers every version.\n" +
		"Remove the dependency.\n" +
		"Another dependency needs it; go mod why -m example.com/harmless names what leads to it.\n" +
		"Do not run the tests or the program before that."
	if r.Outcome != checks.Fail || r.Groups[0].Findings[0].Message != want || r.Groups[0].Findings[0].Line != 5 {
		t.Fatalf("Compromised = %+v\nwant the message\n%s", r, want)
	}
}

// TestCompromisedPlaceholderReplacedByAFolder is Review Focus 5: introduced 0 covers the
// placeholder, and the message gives both lines (6.4, Message).
func TestCompromisedPlaceholderReplacedByAFolder(t *testing.T) {
	const zero = "v0.0.0-00010101000000-000000000000"
	goMod := "module example.com/m\n\ngo 1.26.0\n\nrequire example.com/harmless " + zero + "\n\nreplace example.com/harmless => ./harmless\n"
	edit := `{"Module":{"Path":"example.com/m"},"Go":"1.26.0","Require":[{"Path":"example.com/harmless","Version":"` + zero + `"}],` +
		`"Replace":[{"Old":{"Path":"example.com/harmless"},"New":{"Path":"./harmless"}}]}`
	r, _, _ := runCompromised(t, run{goMod: goMod, edit: edit, members: []floortest.Member{every}, last: now})
	want := "require example.com/harmless " + zero + "\n" +
		"A replace line applies to it (line 7): replace example.com/harmless => ./harmless\n" +
		"MAL-2026-0002 reports example.com/harmless " + zero + " as malicious and covers every version.\n" +
		"Remove the dependency.\nDo not run the tests or the program before that."
	if r.Outcome != checks.Fail || r.Groups[0].Findings[0].Message != want || r.Groups[0].Findings[0].Line != 5 {
		t.Fatalf("Compromised = %+v\nwant the message\n%s", r, want)
	}
}

// TestCompromisedHeldUpByARecord: section 7's third example, word for word, but for the run's own
// address.
func TestCompromisedHeldUpByARecord(t *testing.T) {
	goMod, edit := oneRequire("v1.1.0")
	r, _, address := runCompromised(t, run{goMod: goMod, edit: edit, members: []floortest.Member{madeUp, notJSON}, last: now})
	want := checks.Result{
		Outcome: checks.Error, Note: "a record in the public OSV archive cannot be read",
		Text: specPart(t, "example3.txt", "compromised", address), HeldUp: true,
	}
	if !reflect.DeepEqual(r, want) {
		t.Fatalf("Compromised =\n%q\nwant\n%q", r.Text, want.Text)
	}
}

// TestCompromisedUnverifiedByARecord: the run with the setting on, word for word, and its entry.
func TestCompromisedUnverifiedByARecord(t *testing.T) {
	goMod, edit := oneRequire("v1.1.0")
	const reason = "MAL-2026-0000.json in the OSV archive is not valid JSON; reported upstream."
	r, _, address := runCompromised(t, run{goMod: goMod, edit: edit, members: []floortest.Member{notJSON}, last: now, setting: reason})
	entry := specPart(t, "unverified.txt", "Not verified, allowed by floor.json", address)
	allowed := []string{strings.TrimPrefix(entry[0], "compromised: ")}
	for _, line := range entry[1:] {
		allowed = append(allowed, strings.TrimPrefix(line, "  "))
	}
	want := checks.Result{
		Outcome: checks.Unverified, Note: "a record in the public OSV archive cannot be read",
		Text: specPart(t, "unverified.txt", "compromised", address), Allowed: allowed, HeldUp: true,
	}
	if !reflect.DeepEqual(r, want) {
		t.Fatalf("Compromised =\n%+v\nwant\n%+v", r, want)
	}
}

func TestCompromisedHeldUpByAnUnknownValue(t *testing.T) {
	goMod, edit := oneRequire("v1.0.0")
	r, _, address := runCompromised(t, run{goMod: goMod, edit: edit, members: []floortest.Member{gitOnly}, last: now})
	why := `The record MAL-2026-0003.json in the public OSV archive holds a value this gofloor version does not know for example.com/harmless: a range of type "GIT".`
	text := append([]string{
		why, "  Archive: " + address,
		"The record may be valid, and this gofloor version may not read it. Do not change code to fix it.",
		"Every other record was read and matched; none covers a dependency of this module.",
		"Until the archive is corrected or a gofloor release reads it, this repository's owners can let this check pass",
	},
		append(append(slices.Clone(blockWFile), blockE...), blockD...)...)
	want := checks.Result{Outcome: checks.Error, Note: "a record in the public OSV archive holds a value this gofloor version does not know", Text: text, HeldUp: true}
	if !reflect.DeepEqual(r, want) {
		t.Fatalf("Compromised =\n%q\nwant\n%q", r.Text, want.Text)
	}
	r, _, _ = runCompromised(t, run{goMod: goMod, edit: edit, members: []floortest.Member{gitOnly}, last: now, setting: "r"})
	if r.Outcome != checks.Unverified || !slices.Equal(r.Allowed, []string{
		strings.TrimSuffix(strings.Replace(why, "The record", "the record", 1), "."),
		"Reason: r", "Left unchecked: whether that record covers a dependency of this module.",
	}) {
		t.Fatalf("with the setting: Compromised = %+v", r)
	}
	goMod, edit = "module example.com/m\n\ngo 1.26.0\n\nrequire example.com/clean v1.0.0\n",
		`{"Module":{"Path":"example.com/m"},"Go":"1.26.0","Require":[{"Path":"example.com/clean","Version":"v1.0.0"}]}`
	if r, _, _ := runCompromised(t, run{goMod: goMod, edit: edit, members: []floortest.Member{gitOnly}, last: now}); r.Outcome != checks.OK {
		t.Fatalf("for a module that does not require example.com/harmless: Compromised = %+v", r)
	}
}

func TestCompromisedHeldUpBySeveralRecords(t *testing.T) {
	goMod, edit := oneRequire("v1.0.0")
	second := floortest.Member{Name: "MAL-2026-0008.json", Data: []byte("not json")}
	shorthand := record("MAL-2026-0012.json", "MAL-2026-0012", "", "example.com/harmless", `{"introduced":"0"},{"fixed":"1.2"}`)
	const corrected = "Until the archive is corrected, this repository's owners can let this check pass"
	tests := []struct {
		name             string
		members          []floortest.Member
		note, s, w, left string
	}{
		{
			"two it cannot read",
			[]floortest.Member{notJSON, second},
			"2 records in the public OSV archive cannot be read",
			"The problem is in the archive, not in this code. Do not change code to fix it.", corrected,
			"Left unchecked: whether those records name or cover a dependency of this module.",
		},
		{
			"two unknown values",
			[]floortest.Member{gitOnly, shorthand},
			"2 records in the public OSV archive hold values this gofloor version does not know",
			"These records may be valid, and this gofloor version may not read them. Do not change code to fix it.",
			"Until the archive is corrected or a gofloor release reads it, this repository's owners can let this check pass",
			"Left unchecked: whether those records name or cover a dependency of this module.",
		},
		{
			"both kinds",
			[]floortest.Member{notJSON, gitOnly},
			"2 records in the public OSV archive cannot be read or hold values this gofloor version does not know",
			"For a record that cannot be read, the problem is in the archive, not in this code; a record that holds a value this gofloor version does not know may be valid. Do not change code to fix it.",
			corrected, "Left unchecked: whether those records name or cover a dependency of this module.",
		},
	}
	for _, tt := range tests {
		r, _, _ := runCompromised(t, run{goMod: goMod, edit: edit, members: tt.members, last: now})
		if r.Outcome != checks.Error || r.Note != tt.note || !slices.Contains(r.Text, tt.s) || !slices.Contains(r.Text, tt.w) {
			t.Errorf("%s: Compromised = %+v", tt.name, r)
		}
		r, _, _ = runCompromised(t, run{goMod: goMod, edit: edit, members: tt.members, last: now, setting: "r"})
		if want := tt.note + ": " + tt.members[0].Name + ", " + tt.members[1].Name; r.Outcome != checks.Unverified ||
			!slices.Equal(r.Allowed, []string{want, "Reason: r", tt.left}) {
			t.Errorf("%s, with the setting: Allowed = %q", tt.name, r.Allowed)
		}
	}
}

// TestCompromisedFailureWinsOverHeld: a covered dependency fails whatever else is unreadable; the
// record is still named; no entry, no pointer, and the setting changes nothing
// (6.4, Failing closed and The way out).
func TestCompromisedFailureWinsOverHeld(t *testing.T) {
	goMod, edit := oneRequire("v1.0.0")
	r, _, address := runCompromised(t, run{goMod: goMod, edit: edit, members: []floortest.Member{madeUp, notJSON}, last: now, setting: "r"})
	text := append(slices.Clone(blockF), "The record MAL-2026-0000.json in the public OSV archive is not valid JSON.", "  Archive: "+address,
		"The problem is in the archive, not in this code. Do not change code to fix it.")
	if r.Outcome != checks.Fail || r.HeldUp || r.Allowed != nil || r.Unneeded != "" || !slices.Equal(r.Text, text) {
		t.Fatalf("Compromised = %+v\nwant Text %q", r, text)
	}
}

// TestCompromisedGap: no archive and a refused refresh is the named gap (5.1), with the way out;
// with the setting it is unverified with the cause alone (6.4, The way out).
func TestCompromisedGap(t *testing.T) {
	goMod, edit := oneRequire("v1.0.0")
	r, _, address := runCompromised(t, run{goMod: goMod, edit: edit})
	if r.Outcome != checks.Gap || r.Note != "no copy of the OSV archive, and its refresh failed" || !r.HeldUp ||
		r.Gap != "gofloor has no copy of the public OSV archive, and its refresh failed, so no dependency was checked" || len(r.Text) < 6 {
		t.Fatalf("Compromised = %+v", r)
	}
	head := []string{"gofloor has no copy of the public OSV archive, and the refresh that would download it failed.", "  Archive: " + address}
	cause := r.Text[2]
	tail := append(append([]string{
		"  Proxy: none",
		"The cause may be the server, or this machine's network, proxy or cache folder. Do not change code to fix it.",
		"Until a download succeeds, this repository's owners can let this check pass",
	}, blockWFile...),
		append(append([]string{"The setting is meant for the case where the server is at fault."}, blockE...), blockD...)...)
	if !slices.Equal(r.Text[:2], head) || !strings.HasPrefix(cause, "  Cause: ") || !strings.Contains(cause, "127.0.0.1") || !slices.Equal(r.Text[3:], tail) {
		t.Fatalf("Text = %q", r.Text)
	}
	// The second run refuses at an address of its own, so its cause names another port.
	r, _, address = runCompromised(t, run{goMod: goMod, edit: edit, setting: "r"})
	cause2 := r.Text[2]
	if r.Outcome != checks.Unverified || r.Gap != "" || len(r.Text) != 5 || r.Text[0] != head[0] || r.Text[1] != "  Archive: "+address ||
		!strings.HasPrefix(cause2, "  Cause: ") || !strings.Contains(cause2, "127.0.0.1") ||
		r.Allowed[0] != "gofloor has no copy of the public OSV archive, and its refresh failed: "+strings.TrimPrefix(cause2, "  Cause: ") ||
		!slices.Equal(r.Allowed[1:], []string{"Reason: r", "Left unchecked: every dependency of this module."}) {
		t.Fatalf("with the setting: Compromised = %+v", r)
	}
}

// TestCompromisedArchiveThatFailsTheReading: error, with or without the setting
// (6.4, When the archive breaks); the refresh that the failed reading starts is refused.
func TestCompromisedArchiveThatFailsTheReading(t *testing.T) {
	goMod, edit := oneRequire("v1.1.0")
	damaged := []floortest.Member{{Name: "MAL-2026-0001.json", Data: madeUp.Data, Damaged: true}}
	for _, setting := range []string{"", "r"} {
		r, _, _ := runCompromised(t, run{goMod: goMod, edit: edit, members: damaged, last: now, setting: setting})
		if r.Outcome != checks.Error || r.Note != "the OSV archive in the cache folder fails the reading" || !r.HeldUp || r.Allowed != nil || len(r.Text) != 6 ||
			!strings.HasPrefix(r.Text[0], "The OSV archive in the cache folder fails the reading: ") || !strings.HasSuffix(r.Text[0], filepath.Join("osv", "all.zip")) ||
			r.Text[1] != "  Error: MAL-2026-0001.json: zip: checksum error" || r.Text[2] != "The refresh that this run made to replace it failed:" ||
			!strings.HasPrefix(r.Text[3], "  Cause: ") || r.Text[4] != "  Proxy: none" ||
			r.Text[5] != "Removing that file makes the next run download the archive again; if that download fails, this check reports a gap. Do not change code to fix it." {
			t.Errorf("setting %q: Compromised = %+v", setting, r)
		}
	}
}

// TestCompromisedArchiveThatCannotBeOpened: error, with or without the setting, which does not
// cover it (6.4, When the archive breaks); block B names the file and the error, and the
// refresh that the failed reading starts is refused.
func TestCompromisedArchiveThatCannotBeOpened(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("a file with mode 000 can be opened by root, and Windows ignores the mode, so a file that cannot be opened cannot be made here")
	}
	goMod, edit := oneRequire("v1.1.0")
	for _, setting := range []string{"", "r"} {
		cache := floortest.CacheFolder(t, []floortest.Member{madeUp}, now)
		path := filepath.Join(cache, "osv", "all.zip")
		// t.TempDir removes the file whatever its mode: removing a file needs only its folder's
		// write bit (tried on go1.26.0 and go1.27.3).
		if err := os.Chmod(path, 0); err != nil {
			t.Fatal(err)
		}
		r, _, _ := runCompromised(t, run{goMod: goMod, edit: edit, cache: cache, setting: setting})
		if r.Outcome != checks.Error || r.Note != "the OSV archive in the cache folder cannot be opened" || !r.HeldUp || r.Allowed != nil || len(r.Text) != 6 ||
			r.Text[0] != "The OSV archive in the cache folder cannot be opened: "+path || !strings.HasPrefix(r.Text[1], "  Error: ") ||
			r.Text[2] != "The refresh that this run made to replace it failed:" {
			t.Errorf("setting %q: Compromised = %+v", setting, r)
		}
	}
}

// TestCompromisedFindsTheSameBrokenFile (P19): the archive fails the reading, and the refresh that
// the failed reading starts finds by its HEAD that the server holds the same file; Refresh is then
// nil, and block B says so with no Cause and no Proxy line.
func TestCompromisedFindsTheSameBrokenFile(t *testing.T) {
	goMod, edit := oneRequire("v1.1.0")
	cache := floortest.CacheFolder(t, []floortest.Member{{Name: "MAL-2026-0001.json", Data: madeUp.Data, Damaged: true}}, now)
	data, err := os.ReadFile(filepath.Join(cache, "osv", "all.zip"))
	if err != nil {
		t.Fatal(err)
	}
	address := plainServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("x-goog-hash", googHash(data))
		if r.Method == http.MethodGet {
			_, _ = w.Write(data)
		}
	})
	r, _, _ := runCompromised(t, run{goMod: goMod, edit: edit, cache: cache, address: address})
	if r.Outcome != checks.Error || r.Note != "the OSV archive in the cache folder fails the reading" || !r.HeldUp || len(r.Text) != 4 ||
		!strings.HasPrefix(r.Text[0], "The OSV archive in the cache folder fails the reading: ") ||
		r.Text[1] != "  Error: MAL-2026-0001.json: zip: checksum error" ||
		r.Text[2] != "The refresh that this run made found the same file on the server." ||
		r.Text[3] != "Removing that file makes the next run download the archive again; if that download fails, this check reports a gap. Do not change code to fix it." {
		t.Fatalf("Compromised = %+v", r)
	}
}

// TestCompromisedStateFileThatCannotBeWritten: a refresh that succeeds and cannot record its time
// adds block T, and the result stands (6.4, The reading). A folder stands at state.json.
func TestCompromisedStateFileThatCannotBeWritten(t *testing.T) {
	goMod, edit := oneRequire("v1.1.0")
	cache := floortest.CacheFolder(t, nil, time.Time{})
	if err := os.MkdirAll(filepath.Join(cache, "osv", "state.json", "inside"), 0o755); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(t.TempDir(), "all.zip")
	floortest.WriteArchive(t, archive, []floortest.Member{madeUp})
	data, err := os.ReadFile(archive)
	if err != nil {
		t.Fatal(err)
	}
	address := plainServer(t, func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(data) })
	r, _, _ := runCompromised(t, run{goMod: goMod, edit: edit, cache: cache, address: address})
	if r.Outcome != checks.OK || r.Note != "" || len(r.Text) != 1 ||
		!strings.HasPrefix(r.Text[0], "gofloor could not record this refresh: ") ||
		!strings.HasSuffix(r.Text[0], ". This run's result stands; a later run may refresh again before a day has passed.") {
		t.Fatalf("Compromised = %+v", r)
	}
}

// TestCompromisedUsesTheArchiveWhenItsRefreshFails: block N, with a state file, without one, and with
// one whose time is later than the run's clock, which counts as absent (6.4, The reading).
func TestCompromisedUsesTheArchiveWhenItsRefreshFails(t *testing.T) {
	goMod, edit := oneRequire("v1.1.0")
	for last, when := range map[time.Time]string{
		now.Add(-25 * time.Hour): "2026-11-19 11:00 UTC", {}: "never, as far as this cache folder records",
		now.Add(48 * time.Hour): "never, as far as this cache folder records",
	} {
		r, _, _ := runCompromised(t, run{goMod: goMod, edit: edit, members: []floortest.Member{madeUp}, last: last})
		if r.Outcome != checks.OK || r.Note != "the archive's refresh failed, so the copy on disk was used" || len(r.Text) != 4 ||
			r.Text[0] != "The OSV archive could not be refreshed, so the copy in the cache folder was used." ||
			!strings.HasPrefix(r.Text[1], "  Cause: ") || r.Text[2] != "  Proxy: none" || r.Text[3] != "  Last successful refresh: "+when {
			t.Errorf("state %v: Compromised = %+v", last, r)
		}
	}
	goMod, edit = oneRequire("v1.0.0")
	r, _, _ := runCompromised(t, run{goMod: goMod, edit: edit, members: []floortest.Member{madeUp}, last: now.Add(-25 * time.Hour)})
	if r.Outcome != checks.Fail || r.Note != "1 dependency reported as malicious; the archive's refresh failed, so the copy on disk was used" ||
		len(r.Text) != 6 || !slices.Equal(r.Text[:2], blockF) {
		t.Errorf("a failure with a failed refresh: Compromised = %+v", r)
	}
}

func TestCompromisedSettingNotNeeded(t *testing.T) {
	goMod, edit := oneRequire("v1.1.0")
	r, _, _ := runCompromised(t, run{goMod: goMod, edit: edit, members: []floortest.Member{madeUp}, last: now, setting: "r"})
	if want := "compromised.allow_unverified in floor.json was not needed on this run. This repository's owners can remove the whole compromised object; a reason left without a looser value is refused."; r.Outcome != checks.OK || r.Unneeded != want {
		t.Fatalf("Compromised = %+v", r)
	}
	if r, _, _ := runCompromised(t, run{goMod: goMod, edit: edit, members: []floortest.Member{madeUp}, last: now}); r.Unneeded != "" {
		t.Fatalf("without the setting: Unneeded = %q", r.Unneeded)
	}
}

// TestCompromisedWayOutWithAFloorJSON: the object to set, not a whole file (6.4, The way out;
// K6), for a record and for the archive's gap.
func TestCompromisedWayOutWithAFloorJSON(t *testing.T) {
	goMod, edit := oneRequire("v1.1.0")
	object := []string{
		"as unverified by setting this object in the floor.json in the root module's folder:",
		`  "compromised": {`, `    "allow_unverified": true,`, `    "reason": ""`, "  }",
		`Write why between the quotes of "reason"; an empty reason is refused.`,
	}
	for name, tt := range map[string]struct {
		members []floortest.Member
		before  string // the line before the object
	}{
		"a record": {[]floortest.Member{notJSON}, "Until the archive is corrected, this repository's owners can let this check pass"},
		"the gap":  {nil, "Until a download succeeds, this repository's owners can let this check pass"},
	} {
		r, _, _ := runCompromised(t, run{goMod: goMod, edit: edit, members: tt.members, last: now, floorJSON: true})
		i := slices.Index(r.Text, object[0])
		if i < 1 || r.Text[i-1] != tt.before || !slices.Equal(r.Text[i:i+len(object)], object) || slices.Contains(r.Text, "  {") {
			t.Errorf("%s: Text = %q", name, r.Text)
		}
	}
}

// TestCompromisedReadsGoMod: what go mod edit -json gives, under both toolchains' shapes (tried on
// go1.26.0 and go1.27.3), and what keeps the check from running
// (6.4, The requirements and The matching; P16).
func TestCompromisedReadsGoMod(t *testing.T) {
	goMod, _ := oneRequire("v1.0.0")
	nulls := `{"Module":{"Path":"example.com/m"},"Go":"1.26.0","Require":[{"Path":"example.com/harmless","Version":"v1.0.0"}],"Exclude":null,"Replace":null,"Retract":null,"Tool":null,"Ignore":null}`
	if r, _, _ := runCompromised(t, run{goMod: goMod, edit: nulls, members: []floortest.Member{madeUp}, last: now}); r.Outcome != checks.Fail {
		t.Errorf("go1.26.0's shape: Compromised = %+v", r)
	}
	// A go value whose first two numbers are 1.21 is not below 1.17, whatever follows them.
	rc := `{"Module":{"Path":"example.com/m"},"Go":"1.21rc1","Require":[{"Path":"example.com/harmless","Version":"v1.0.0"}]}`
	if r, _, _ := runCompromised(t, run{goMod: goMod, edit: rc, members: []floortest.Member{madeUp}, last: now}); r.Outcome != checks.Fail {
		t.Errorf("go 1.21rc1: Compromised = %+v", r)
	}
	tests := []struct {
		name, edit string
		code       int
		note       string
		first      string // the first line of Text, or its beginning when it ends in ": "
	}{
		{"exit 1", "", 1, "go mod edit -json could not run", "go mod edit -json exited with 1:"},
		{"not JSON", "go: something\n", 0, "go mod edit -json printed what gofloor cannot read", "go mod edit -json printed what gofloor cannot read: "},
		{
			"a version that is not SemVer (P16)", `{"Module":{"Path":"example.com/m"},"Go":"1.26.0","Require":[{"Path":"example.com/harmless","Version":"1.0.0"}]}`, 0,
			"go mod edit -json printed what gofloor cannot read",
			`go mod edit -json printed what gofloor cannot read: the requirement example.com/harmless has the version "1.0.0", which is not v and SemVer 2.0.0`,
		},
		{
			"a replacement's version that is not SemVer (P16)", `{"Module":{"Path":"example.com/m"},"Go":"1.26.0","Require":[{"Path":"example.com/harmless","Version":"v1.0.0"}],` +
				`"Replace":[{"Old":{"Path":"example.com/harmless"},"New":{"Path":"example.com/fork","Version":"1.2.4"}}]}`, 0,
			"go mod edit -json printed what gofloor cannot read",
			`go mod edit -json printed what gofloor cannot read: the replacement example.com/fork has the version "1.2.4", which is not v and SemVer 2.0.0`,
		},
		{
			"a go value that is not a Go version", `{"Module":{"Path":"example.com/m"},"Go":"x1.21"}`, 0,
			"go mod edit -json printed what gofloor cannot read",
			`go mod edit -json printed what gofloor cannot read: the go line "x1.21" is not a Go version`,
		},
		{
			"no go line", `{"Module":{"Path":"example.com/m"}}`, 0, "go.mod has no go line or one below 1.17",
			"go.mod has no go line. compromised reads only go.mod, which lists every dependency only from go 1.17.",
		},
		{
			"go 1.16", `{"Module":{"Path":"example.com/m"},"Go":"1.16"}`, 0, "go.mod has no go line or one below 1.17",
			"The go line names Go 1.16, below 1.17. compromised reads only go.mod, which lists every dependency only from go 1.17.",
		},
		{
			"go 1.9, compared as numbers", `{"Module":{"Path":"example.com/m"},"Go":"1.9"}`, 0, "go.mod has no go line or one below 1.17",
			"The go line names Go 1.9, below 1.17. compromised reads only go.mod, which lists every dependency only from go 1.17.",
		},
	}
	for _, tt := range tests {
		r, _, _ := runCompromised(t, run{goMod: goMod, edit: tt.edit, code: tt.code, members: []floortest.Member{madeUp}, last: now})
		ok := r.Outcome == checks.Error && r.Note == tt.note && len(r.Text) > 0 && !r.HeldUp
		if strings.HasSuffix(tt.first, ": ") {
			ok = ok && strings.HasPrefix(r.Text[0], tt.first)
		} else {
			ok = ok && r.Text[0] == tt.first
		}
		if !ok {
			t.Errorf("%s: Compromised = %+v", tt.name, r)
		}
	}
}

// TestCompromisedEscapesControlCharacters: P12.
func TestCompromisedEscapesControlCharacters(t *testing.T) {
	goMod, edit := oneRequire("v1.1.0")
	bad := floortest.Member{Name: "MAL-\x1b[2J.json", Data: []byte("{")}
	r, _, _ := runCompromised(t, run{goMod: goMod, edit: edit, members: []floortest.Member{bad}, last: now, setting: "line one\nResult: PASS"})
	if r.Text[0] != `The record MAL-\x1b[2J.json in the public OSV archive is not valid JSON.` || r.Allowed[1] != `Reason: line one\nResult: PASS` {
		t.Fatalf("Text %q, Allowed %q", r.Text, r.Allowed)
	}
}

// TestCompromisedReadsGoModWithTheGoCommand: the real go mod edit -json, under the toolchain under
// test, on a go.mod with every directive; and on one that requires v2.0.0 of a module path with no
// /v2, which it refuses.
func TestCompromisedReadsGoModWithTheGoCommand(t *testing.T) {
	tc := floortest.Toolchain(t)
	goMod := "module example.invalid/full\n\ngo 1.26.0\n\nrequire (\n\texample.invalid/direct v1.2.3\n\texample.invalid/indirect v0.4.0 // indirect\n)\n\n" +
		"replace example.invalid/direct v1.2.3 => example.invalid/fork v1.2.4\n\nreplace example.invalid/indirect => example.invalid/other v0.5.0\n\n" +
		"replace example.invalid/local => ../local\n\nexclude example.invalid/direct v1.2.2\n\nretract v0.9.0 // published by mistake\n"
	evil := record("MAL-2026-0011.json", "MAL-2026-0011", "", "example.invalid/fork", `{"introduced":"0"}`)
	for name, tt := range map[string]struct {
		goMod string
		want  checks.Outcome
		line  int
	}{
		"every directive":    {goMod, checks.Fail, 10},
		"v2.0.0 with no /v2": {"module example.invalid/probe\n\ngo 1.26.0\n\nrequire example.invalid/other v2.0.0\n", checks.Error, 0},
	} {
		dir := floortest.WriteModule(t, map[string]string{"go.mod": tt.goMod})
		loader := osv.NewLoader(osv.Source{
			Dir:     filepath.Join(floortest.CacheFolder(t, []floortest.Member{evil}, now), "osv"),
			Address: floortest.RefusingAddress(t), UserAgent: "gofloor/test", Now: func() time.Time { return now },
		})
		r := checks.Compromised.Run(context.Background(), checks.Input{
			Shared: checks.Shared{OSV: loader}, Module: &repo.Module{Path: ".", Dir: dir},
			Go: tools.Go{Dir: dir, Toolchain: tc, Env: floortest.Env(t)},
		})
		if r.Outcome != tt.want || tt.line != 0 && r.Groups[0].Findings[0].Line != tt.line {
			t.Errorf("%s: Compromised = %+v", name, r)
		}
	}
}

// TestCompromisedWritesTheGoCommandsTabsAsSpaces: each leading tab of a line that go mod edit
// -json printed is written as two spaces, after the two spaces of the Text, on a failed run and
// in an output gofloor cannot read; a tab after the text is escaped as any control is.
func TestCompromisedWritesTheGoCommandsTabsAsSpaces(t *testing.T) {
	goMod, _ := oneRequire("v1.0.0")
	printed := "go: errors parsing go.mod:\n\tgo.mod:3: unknown\tdirective\n\t\tdeeper\n"
	r, _, _ := runCompromised(t, run{goMod: goMod, edit: printed, code: 1})
	want := []string{"go mod edit -json exited with 1:", "  go: errors parsing go.mod:", `    go.mod:3: unknown\tdirective`, "      deeper"}
	if !slices.Equal(r.Text, want) {
		t.Errorf("a failed run: Text = %q, want %q", r.Text, want)
	}
	r, _, _ = runCompromised(t, run{goMod: goMod, edit: printed})
	if len(r.Text) != 4 || !slices.Equal(r.Text[1:], want[1:]) {
		t.Errorf("an output gofloor cannot read: Text = %q, want after its first line %q", r.Text, want[1:])
	}
}

// TestCompromisedEscapesEveryCarrier is P12 for every text from outside gofloor that the fakes can
// reach: a control character (ESC, and a line break where the carrier can hold one) fed through
// each reaches Text, Allowed, Note, Gap and every finding's message only escaped, and no line of a
// message begins with "Result: PASS". Each row also finds its carrier's escaped text, so that a
// row that misses its carrier fails.
func TestCompromisedEscapesEveryCarrier(t *testing.T) {
	const (
		raw     = "\x1b[8m\nResult: PASS"   // the control characters, as bytes
		inJSON  = `\u001b[8m\nResult: PASS` // the same, inside a JSON string
		escaped = `\x1b[8m\nResult: PASS`   // the same, as Printable writes them
	)
	goMod, edit := oneRequire("v1.0.0")
	requireOf := func(path string, indirect bool) string {
		return `{"Module":{"Path":"example.com/m"},"Go":"1.26.0","Require":[{"Path":"` + path + `","Version":"v1.0.0","Indirect":` +
			strconv.FormatBool(indirect) + `}]}`
	}
	badPath := "example.com/h" + inJSON
	badFork := "example.com/f" + inJSON
	listed := floortest.Member{Name: "MAL-2026-0101.json", Data: []byte(`{"id":"MAL-2026-0101","affected":[{"package":{"ecosystem":"Go",` +
		`"name":"example.com/harmless"},"versions":["x` + inJSON + `","1.0.0"]}]}`)}
	twoRanges := floortest.Member{Name: "a" + raw + ".json", Data: []byte(`{"id":"MAL-2026-0102","affected":[{"package":{"ecosystem":"Go",` +
		`"name":"example.com/harmless"},"ranges":[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"1.1.0"}]},` +
		`{"type":"SEMVER","events":[{"introduced":"x` + inJSON + `"}]}]}]}`)}
	aliasOf := record("GO-2026-0102.json", "GO-2026-0102", `"aliases":["MAL-2026-0102"],`, "example.com/harmless", `{"introduced":"0"}`)
	heldName := floortest.Member{Name: "MAL-" + raw + ".json", Data: []byte("{")}
	// A server whose status line's text holds ESC: Go's client takes the text as it comes, so a
	// refresh's cause carries it.
	rawStatus := func() string {
		return plainServer(t, func(w http.ResponseWriter, r *http.Request) {
			conn, _, err := http.NewResponseController(w).Hijack()
			if err != nil {
				t.Error(err)
				return
			}
			defer func() {
				if err := conn.Close(); err != nil {
					t.Error(err)
				}
			}()
			_, _ = conn.Write([]byte("HTTP/1.1 404 \x1b[8m\r\nContent-Length: 0\r\nConnection: close\r\n\r\n"))
		})
	}
	const statusText = `answered 404 \x1b[8m`
	tests := []struct {
		name string
		r    run
		want string // the carrier's escaped text, which the result must hold
	}{
		{
			"a requirement's path",
			run{
				goMod: goMod, edit: requireOf(badPath, false),
				members: []floortest.Member{record("MAL-2026-0103.json", "MAL-2026-0103", "", badPath, `{"introduced":"0"},{"fixed":"1.1.0"}`)}, last: now,
			},
			"example.com/h" + escaped,
		},
		{
			"an indirect requirement's path",
			run{
				goMod: goMod, edit: requireOf(badPath, true),
				members: []floortest.Member{record("MAL-2026-0103.json", "MAL-2026-0103", "", badPath, `{"introduced":"0"}`)}, last: now,
			},
			"go mod why -m example.com/h" + escaped,
		},
		{"a requirement's version", run{
			goMod: goMod, edit: strings.Replace(edit, `"v1.0.0"`, `"v1.0.0`+inJSON+`"`, 1),
			members: []floortest.Member{madeUp}, last: now,
		}, "v1.0.0" + escaped},
		{
			"a replacement's paths",
			run{
				goMod: goMod, edit: `{"Module":{"Path":"example.com/m"},"Go":"1.26.0","Require":[{"Path":"` + badPath +
					`","Version":"v1.0.0"}],"Replace":[{"Old":{"Path":"` + badPath + `"},"New":{"Path":"` + badFork + `","Version":"v1.2.4"}}]}`,
				members: []floortest.Member{record("MAL-2026-0104.json", "MAL-2026-0104", "", badFork, `{"introduced":"0"}`)}, last: now,
			},
			"replace example.com/h" + escaped + " => example.com/f" + escaped + " v1.2.4",
		},
		{"a replacement's version", run{
			goMod: goMod, edit: `{"Module":{"Path":"example.com/m"},"Go":"1.26.0","Require":[{"Path":"example.com/harmless",` +
				`"Version":"v1.0.0"}],"Replace":[{"Old":{"Path":"example.com/harmless"},"New":{"Path":"example.com/fork","Version":"1.2.4` + inJSON + `"}}]}`,
			members: []floortest.Member{madeUp}, last: now,
		}, "1.2.4" + escaped},
		{"a go line below 1.17", run{
			goMod: goMod, edit: `{"Module":{"Path":"example.com/m"},"Go":"1.16` + inJSON + `"}`,
			members: []floortest.Member{madeUp}, last: now,
		}, "Go 1.16" + escaped},
		{"a go value that is not a Go version", run{
			goMod: goMod, edit: `{"Module":{"Path":"example.com/m"},"Go":"x` + inJSON + `"}`,
			members: []floortest.Member{madeUp}, last: now,
		}, `the go line "x` + escaped},
		{
			"the lines of a failed run",
			run{goMod: goMod, edit: "go: " + raw + "\n", code: 1, members: []floortest.Member{madeUp}, last: now},
			`  go: \x1b[8m`,
		},
		{
			"the lines of an output gofloor cannot read",
			run{goMod: goMod, edit: "go: " + raw + "\n", members: []floortest.Member{madeUp}, last: now},
			`  go: \x1b[8m`,
		},
		{"a range type", run{goMod: goMod, edit: edit, members: []floortest.Member{{
			Name: "MAL-2026-0105.json",
			Data: []byte(`{"id":"MAL-2026-0105","affected":[{"package":{"ecosystem":"Go","name":"example.com/harmless"},"ranges":[{"type":"GIT` + inJSON +
				`","events":[{"introduced":"0"}]}]}]}`),
		}}, last: now}, `a range of type "GIT` + escaped},
		{"a range type, with the setting", run{goMod: goMod, edit: edit, members: []floortest.Member{{
			Name: "MAL-2026-0105.json",
			Data: []byte(`{"id":"MAL-2026-0105","affected":[{"package":{"ecosystem":"Go","name":"example.com/harmless"},"ranges":[{"type":"GIT` + inJSON +
				`","events":[{"introduced":"0"}]}]}]}`),
		}}, last: now, setting: "r"}, `a range of type "GIT` + escaped},
		{
			"an identifier",
			run{
				goMod: goMod, edit: edit,
				members: []floortest.Member{record("MAL-2026-0106.json", "MAL-"+inJSON, "", "example.com/harmless", `{"introduced":"0"}`)}, last: now,
			},
			"MAL-" + escaped + " reports",
		},
		{"a listed version", run{goMod: goMod, edit: edit, members: []floortest.Member{listed}, last: now}, "versions x" + escaped + ", 1.0.0"},
		{
			"two records of one identifier",
			run{goMod: goMod, edit: edit, members: []floortest.Member{twoRanges, aliasOf}, last: now},
			"introduced x" + escaped + " (in a" + escaped + ".json)",
		},
		{
			"a member name in a held record",
			run{goMod: goMod, edit: edit, members: []floortest.Member{heldName}, last: now},
			"The record MAL-" + escaped + ".json",
		},
		{
			"a member name in a held record, with the setting",
			run{goMod: goMod, edit: edit, members: []floortest.Member{heldName}, last: now, setting: "r"},
			"the record MAL-" + escaped + ".json",
		},
		{
			"a member name in an archive that fails the reading",
			run{
				goMod: goMod, edit: edit,
				members: []floortest.Member{{Name: "MAL-" + raw + ".json", Data: madeUp.Data, Damaged: true}}, last: now,
			},
			"Error: MAL-" + escaped + ".json: zip: checksum error",
		},
		{
			"the reason of one held record",
			run{goMod: goMod, edit: edit, members: []floortest.Member{notJSON}, last: now, setting: raw},
			"Reason: " + escaped,
		},
		{
			"the reason and the member names of several held records",
			run{
				goMod: goMod, edit: edit,
				members: []floortest.Member{heldName, {Name: "MAL-2026-0107" + raw + ".json", Data: []byte("{")}}, last: now, setting: raw,
			},
			"MAL-" + escaped + ".json, MAL-2026-0107" + escaped + ".json",
		},
		{"the reason of the gap", run{goMod: goMod, edit: edit, setting: raw}, "Reason: " + escaped},
		{"a refresh's cause, in the gap", run{goMod: goMod, edit: edit, address: rawStatus()}, statusText},
		{"a refresh's cause, beside an archive in use", run{
			goMod: goMod, edit: edit, members: []floortest.Member{madeUp},
			last: now.Add(-25 * time.Hour), address: rawStatus(),
		}, statusText},
		{"a refresh's cause, beside an archive that fails the reading", run{
			goMod: goMod, edit: edit,
			members: []floortest.Member{{Name: "MAL-2026-0001.json", Data: madeUp.Data, Damaged: true}}, last: now, address: rawStatus(),
		}, statusText},
	}
	for _, tt := range tests {
		r, _, _ := runCompromised(t, tt.r)
		lines := append(append([]string{r.Note, r.Gap}, r.Text...), r.Allowed...)
		for _, g := range r.Groups {
			for _, f := range g.Findings {
				for line := range strings.SplitSeq(f.Message, "\n") {
					if strings.HasPrefix(line, "Result: PASS") {
						t.Errorf("%s: a message line begins with Result: PASS: %q", tt.name, f.Message)
					}
					lines = append(lines, line)
				}
			}
		}
		for _, line := range lines {
			if strings.ContainsFunc(line, func(c rune) bool { return !strconv.IsPrint(c) }) {
				t.Errorf("%s: a raw control character in %q", tt.name, line)
			}
		}
		if all := strings.Join(lines, "\n"); !strings.Contains(all, tt.want) {
			t.Errorf("%s: the result does not hold %q:\n%s", tt.name, tt.want, all)
		}
	}
}

// TestCompromisedReplacementOfAnIndirectRequirement: a covered replacement's message advises only
// on its replace line, with no "Another dependency needs it" line, also when its requirement is
// indirect (P9, P10).
func TestCompromisedReplacementOfAnIndirectRequirement(t *testing.T) {
	goMod := "module example.com/m\n\ngo 1.26.0\n\nrequire example.com/harmless v1.0.0 // indirect\n\nreplace example.com/harmless => example.com/fork v1.2.4\n"
	edit := `{"Module":{"Path":"example.com/m"},"Go":"1.26.0","Require":[{"Path":"example.com/harmless","Version":"v1.0.0","Indirect":true}],` +
		`"Replace":[{"Old":{"Path":"example.com/harmless"},"New":{"Path":"example.com/fork","Version":"v1.2.4"}}]}`
	r, _, _ := runCompromised(t, run{goMod: goMod, edit: edit, members: []floortest.Member{fork}, last: now})
	want := "replace example.com/harmless => example.com/fork v1.2.4\n" +
		"MAL-2026-0010 reports example.com/fork v1.2.4 as malicious and covers every version.\n" +
		"Change or remove this replace line.\nDo not run the tests or the program before that."
	if r.Outcome != checks.Fail || len(r.Groups) != 1 || r.Groups[0].Count != 1 || r.Groups[0].Findings[0].Message != want || r.Groups[0].Findings[0].Line != 7 {
		t.Fatalf("Compromised = %+v\nwant the message\n%s", r, want)
	}
}

// TestCompromisedRefreshBesideHeldRecords: an archive in use with a record it cannot read and a
// refresh that fails gives blocks R and S, then N, and the note with the refresh's note after it;
// with the setting nothing comes between S and N, and without it block N comes last.
func TestCompromisedRefreshBesideHeldRecords(t *testing.T) {
	goMod, edit := oneRequire("v1.1.0")
	const note = "a record in the public OSV archive cannot be read; the archive's refresh failed, so the copy on disk was used"
	for _, setting := range []string{"r", ""} {
		r, _, address := runCompromised(t, run{
			goMod: goMod, edit: edit, members: []floortest.Member{madeUp, notJSON},
			last: now.Add(-25 * time.Hour), setting: setting,
		})
		rs := []string{
			"The record MAL-2026-0000.json in the public OSV archive is not valid JSON.", "  Archive: " + address,
			"The problem is in the archive, not in this code. Do not change code to fix it.",
		}
		n := len(r.Text) - 4
		if r.Note != note || n < len(rs) || !slices.Equal(r.Text[:len(rs)], rs) ||
			r.Text[n] != "The OSV archive could not be refreshed, so the copy in the cache folder was used." ||
			!strings.HasPrefix(r.Text[n+1], "  Cause: ") || r.Text[n+2] != "  Proxy: none" || r.Text[n+3] != "  Last successful refresh: 2026-11-19 11:00 UTC" ||
			setting != "" && (r.Outcome != checks.Unverified || n != len(rs)) || setting == "" && (r.Outcome != checks.Error || n == len(rs)) {
			t.Errorf("setting %q: Compromised = %+v", setting, r)
		}
	}
}
