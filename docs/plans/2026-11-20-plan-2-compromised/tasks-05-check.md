# Task 9: The check `compromised` and its texts

Read `README.md` first, its "Fixed texts" whole. Spec: 6.4 whole (lines 676 to 970), in particular
"The requirements" (lines 878 to 886), "Rule" and "Message" (lines 911 to 930), "When the archive
breaks" and "The way out, in the message" (lines 800 to 877); 7, the third example and the run with
the setting on (lines 1040 to 1100), rule 5 (lines 1145 to 1153); 5, rule 12 (lines 492 to 523);
14, point 20. Rulings C5 to C9, D7 and D8; trial T2 (the shapes of `go mod edit -json` under both
toolchains).

### Task 9: `compromised`, from `go mod edit -json` to a `checks.Result`

**Files:**
- Create: `internal/checks/compromised.go`
- Modify: `internal/checks/check.go` (`Shared`, the package comment)
- Modify: `internal/repo/gomod.go` (`RequireLine`, `ReplaceLine`, and the block rule that
  `ParseGoMod` shares with them, which corrects a defect of plan 1: README, "A defect of plan 1
  corrected here")
- Test: `internal/checks/compromised_test.go`, `internal/checks/printable_test.go`,
  `internal/repo/gomod_test.go`

**Interfaces:**
- Consumes: Task 1's `osv.ValidVersion`; Task 4's `osv.Archive`, `osv.State` and its values, `osv.Failure`, `osv.Dep`,
  `osv.Verdict`, `osv.Covered`, `osv.Report`, `osv.Held`, `Archive.Judge`; Task 6's `osv.Source`,
  `osv.NewLoader`, `Loader.Load`, `floortest.CacheFolder`, `floortest.RefusingAddress`; Task 3's
  `floortest.Member`, `floortest.WriteArchive`; Task 7's `Policy.AllowUnverified`; Task 8's
  `Result.Allowed`, `HeldUp`, `Unneeded`; plan 1's `tools.Go.Plain`, `couldNotRun`, `indented`,
  `repo.ParseGoMod`, `lineTokens`, `settings.ForProfile`, `floortest.WriteModule`,
  `floortest.ModuleRoot`, `floortest.Toolchain`, `floortest.Env`.
- Produces: `type Shared struct { Env []string; Exec tools.ExecFunc; Host repo.Platform; Dir string; Policy settings.Policy; OSV *osv.Loader; FloorJSON bool }`
  What every check of one run shares: the environment, how programs start, the
  host, the folder the command ran in, the policy, the one loading of the OSV
  archive (A3), and whether the root module's folder holds a floor.json (D8,
  K6). The runner passes it on unread.
- Produces: `var Compromised Check`
  The check that no dependency is a module reported as malicious (6.4). FAIL
  stops test: StopNote "a compromised dependency". Needs neither packages nor
  dependencies; reads go.mod with go mod edit -json, and panics when Shared.OSV
  is nil, which only a mistake in gofloor makes.
- Produces: `func printable(s string) string`
  s with each rune that strconv.IsPrint calls not printable written as Go
  writes it inside a quoted string, and each byte that is not valid UTF-8 as
  \xNN (P12, D7); a quote and a backslash are copied as they are. Text with
  none of these prints unchanged.
- Produces: `func RequireLine(data []byte, path string) int`
  (in `internal/repo`) The number of the first line of the go.mod text data
  that requires the module path, single or in a block; 0 when there is none or
  the text cannot be tokenized. Only for printing (C7).
- Produces: `func ReplaceLine(data []byte, path, version string) int`
  (in `internal/repo`) The number of the first replace line whose left side is
  path with version, or path alone when version is ""; 0 as for RequireLine.
- Produces: `func opensBlock(tokens []string) (verb string, ok bool)`
  (in `internal/repo`) Whether the tokens of one go.mod line open a block,
  "<verb> (" or "<verb>(" as the Go command reads both, and the block's verb.

- [ ] **Step 1: Write the failing tests**

`internal/repo/gomod_test.go`, add:

```go
func TestRequireAndReplaceLines(t *testing.T) {
	text := "module example.com/m\n\ngo 1.26.0\n\nrequire example.com/a v1.0.0\n\nrequire (\n" +
		"\texample.com/b v1.0.0 // indirect\n\t\"example.com/c\" v1.0.0\n)\n\n" +
		"replace example.com/a => ../a\n\nreplace (\n" +
		"\texample.com/b v1.0.0 => example.com/fork v1.2.4\n\texample.com/b => example.com/other v0.5.0\n)\n"
	for _, data := range []string{text, strings.ReplaceAll(text, "\n", "\r\n")} {
		for path, want := range map[string]int{"example.com/a": 5, "example.com/b": 8, "example.com/c": 9, "example.com/d": 0} {
			if got := RequireLine([]byte(data), path); got != want {
				t.Errorf("RequireLine(%s) = %d, want %d", path, got, want)
			}
		}
		for _, tt := range []struct {
			path, version string
			want          int
		}{{"example.com/a", "", 12}, {"example.com/b", "v1.0.0", 15}, {"example.com/b", "", 16}, {"example.com/a", "v1.0.0", 0}} {
			if got := ReplaceLine([]byte(data), tt.path, tt.version); got != tt.want {
				t.Errorf("ReplaceLine(%s, %q) = %d, want %d", tt.path, tt.version, got, tt.want)
			}
		}
	}
	if got := RequireLine([]byte("require \"example.com/a v1.0.0\n"), "example.com/a"); got != 0 {
		t.Errorf("RequireLine of a text with an open quote = %d, want 0", got)
	}
	// require( and replace( with no space: the Go command reads the verb and the parenthesis
	// (plan-2-review-trials.md, trial 7).
	noSpace := "module example.com/m\n\ngo 1.26.0\n\nrequire(\n\texample.com/a v1.0.0\n)\n\nreplace(\n\texample.com/a => ../a\n)\n"
	if got := RequireLine([]byte(noSpace), "example.com/a"); got != 6 {
		t.Errorf("RequireLine under require( = %d, want 6", got)
	}
	if got := ReplaceLine([]byte(noSpace), "example.com/a", ""); got != 10 {
		t.Errorf("ReplaceLine under replace( = %d, want 10", got)
	}
}
```

In `TestParseGoMod`, add the row:

```go
		{"ignore( with no space (trial 7)", "module m\nignore(\n\t./node_modules\n)\n", GoMod{Module: "m", Ignore: []string{"./node_modules"}}},
```

`internal/checks/printable_test.go`:

```go
package checks

import "testing"

// TestPrintable: the escapes are strconv's (plan-2-review-trials.md, trial 1, for the controls and
// for which runes strconv.IsPrint refuses; the rows of U+2028, U+202E, 0xff and U+00A0 tried by the
// reviser of this plan on go1.26.0 and go1.27.3, no report kept).
func TestPrintable(t *testing.T) {
	for in, want := range map[string]string{
		"MAL-2026-0000.json":  "MAL-2026-0000.json",
		`a "quoted" é`:        `a "quoted" é`,
		"a\nResult: PASS":     `a\nResult: PASS`,
		"\x1b[2J":             `\x1b[2J`,
		"tab\there":           `tab\there`,
		"\u0085":              `\u0085`,
		"\x7f":                `\x7f`,
		"a\u2028Result: PASS": `a\u2028Result: PASS`,
		"x\u202eSSAP":         `x\u202eSSAP`,
		"a\xffb":              `a\xffb`,
		"a\u00a0b":            `a\u00a0b`,
		`two \n characters`:   `two \n characters`, // ambiguous, not a forged line (P12)
	} {
		if got := printable(in); got != want {
			t.Errorf("printable(%q) = %q, want %q", in, got, want)
		}
	}
}
```

`internal/checks/compromised_test.go`:

```go
package checks_test

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"hash/crc32"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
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
	loader := osv.NewLoader(osv.Source{Dir: filepath.Join(cache, "osv"),
		Address: address, UserAgent: "gofloor/test", Now: func() time.Time { return now }})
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
// does the same), and a loopback address never goes through a proxy (verify-round5-http.md,
// item 3); a test outside osv cannot give the client a TLS test server's roots.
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
		"A dependency that a readable report covers still fails. The tests ran anyway, since",
		"only a failure of this check stops them. While the setting is on, a malicious module",
		"named in a record that cannot be read, or any malicious module while gofloor has no",
		"copy of the archive, goes unnoticed apart from a line in every run's output, and a",
		"CI run with it passes.",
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
	for _, line := range strings.Split(part, "\n") {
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
// at the require line (C7, C8), and block F once (5, rule 12).
func TestCompromisedFailsACoveredDependency(t *testing.T) {
	goMod, edit := oneRequire("v1.0.0")
	r, gomod, _ := runCompromised(t, run{goMod: goMod, edit: edit, members: []floortest.Member{madeUp}, last: now})
	want := checks.Result{Outcome: checks.Fail, Note: "1 dependency reported as malicious",
		Groups: []checks.Group{{Rule: "compromised", Count: 1, Findings: []checks.Finding{{File: gomod, Line: 5, Message: "require example.com/harmless v1.0.0\n" +
			"MAL-2026-0001 reports example.com/harmless v1.0.0 as malicious and covers: introduced 0, fixed 1.1.0\n" +
			"Move to a version that the report does not cover, or remove the dependency.\n" +
			"Do not run the tests or the program before that."}}}},
		Text: blockF}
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
			"Remove the dependency."}},
		{"two records name one identifier (7, rule 5)", []floortest.Member{madeUp, alias}, []string{
			"MAL-2026-0001 reports example.com/harmless v1.0.0 as malicious and covers: introduced 0, fixed 1.1.0 (in MAL-2026-0001.json); every version (in GO-2026-0007.json)",
			"Remove the dependency."}},
		{"two identifiers", []floortest.Member{madeUp, other}, []string{
			"MAL-2026-0001 reports example.com/harmless v1.0.0 as malicious and covers: introduced 0, fixed 1.1.0",
			"MAL-2026-0004 reports example.com/harmless v1.0.0 as malicious and covers: introduced 0, fixed 1.0.5",
			"Move to a version that these reports do not cover, or remove the dependency."}},
		{"two identifiers, one covering every version", []floortest.Member{madeUp, every}, []string{
			"MAL-2026-0001 reports example.com/harmless v1.0.0 as malicious and covers: introduced 0, fixed 1.1.0",
			"MAL-2026-0002 reports example.com/harmless v1.0.0 as malicious and covers every version.",
			"Remove the dependency."}},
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
// the file and line 0, and its message still names the module (C7, P8).
func TestCompromisedFindingWithNoLine(t *testing.T) {
	_, edit := oneRequire("v1.0.0")
	r, gomod, _ := runCompromised(t, run{goMod: "module example.com/m\n\ngo 1.26.0\n", edit: edit, members: []floortest.Member{madeUp}, last: now})
	if r.Outcome != checks.Fail || len(r.Groups) != 1 || r.Groups[0].Findings[0].File != gomod || r.Groups[0].Findings[0].Line != 0 ||
		!strings.HasPrefix(r.Groups[0].Findings[0].Message, "require example.com/harmless v1.0.0\n") {
		t.Fatalf("Compromised = %+v", r)
	}
}

// TestCompromisedMatchesAReplacement: C6 and P14; the finding points at the replace line when the
// covered version is the replacement's (C7).
func TestCompromisedMatchesAReplacement(t *testing.T) {
	const head = "module example.com/m\n\ngo 1.26.0\n\nrequire example.com/harmless v1.0.0\n\n"
	const req = `"Require":[{"Path":"example.com/harmless","Version":"v1.0.0"}]`
	tests := []struct {
		name, replace, replaceJSON string
		members                    []floortest.Member
		messages                   []string // one per finding, "" for none
		lines                      []int
	}{
		{"no version on the left", "replace example.com/harmless => example.com/fork v1.2.4\n",
			`[{"Old":{"Path":"example.com/harmless"},"New":{"Path":"example.com/fork","Version":"v1.2.4"}}]`,
			[]floortest.Member{fork}, []string{"replace example.com/harmless => example.com/fork v1.2.4\n" +
				"MAL-2026-0010 reports example.com/fork v1.2.4 as malicious and covers every version.\n" +
				"Change or remove this replace line.\nDo not run the tests or the program before that."}, []int{7}},
		{"the required version on the left", "replace example.com/harmless v1.0.0 => example.com/fork v1.2.4\n",
			`[{"Old":{"Path":"example.com/harmless","Version":"v1.0.0"},"New":{"Path":"example.com/fork","Version":"v1.2.4"}}]`,
			[]floortest.Member{fork}, []string{"replace example.com/harmless v1.0.0 => example.com/fork v1.2.4\n" +
				"MAL-2026-0010 reports example.com/fork v1.2.4 as malicious and covers every version.\n" +
				"Change or remove this replace line.\nDo not run the tests or the program before that."}, []int{7}},
		{"another version on the left", "replace example.com/harmless v1.9.9 => example.com/fork v1.2.4\n",
			`[{"Old":{"Path":"example.com/harmless","Version":"v1.9.9"},"New":{"Path":"example.com/fork","Version":"v1.2.4"}}]`,
			[]floortest.Member{fork}, nil, nil},
		{"a folder", "replace example.com/harmless => ../harmless\n",
			`[{"Old":{"Path":"example.com/harmless"},"New":{"Path":"../harmless"}}]`,
			[]floortest.Member{madeUp}, []string{"require example.com/harmless v1.0.0\n" +
				"A replace line applies to it (line 7): replace example.com/harmless => ../harmless\n" +
				"MAL-2026-0001 reports example.com/harmless v1.0.0 as malicious and covers: introduced 0, fixed 1.1.0\n" +
				"Move to a version that the report does not cover, or remove the dependency.\n" +
				"Do not run the tests or the program before that."}, []int{5}},
		{"a left side that no requirement names", "replace example.com/other => example.com/fork v1.2.4\n",
			`[{"Old":{"Path":"example.com/other"},"New":{"Path":"example.com/fork","Version":"v1.2.4"}}]`,
			[]floortest.Member{fork}, nil, nil},
		// The replace with no version comes first, so that taking the first match in file order fails.
		{"the versioned replace wins (P14)", "replace example.com/harmless => example.com/fork v1.2.4\n\nreplace example.com/harmless v1.0.0 => example.com/safe v1.0.0\n",
			`[{"Old":{"Path":"example.com/harmless"},"New":{"Path":"example.com/fork","Version":"v1.2.4"}},{"Old":{"Path":"example.com/harmless","Version":"v1.0.0"},"New":{"Path":"example.com/safe","Version":"v1.0.0"}}]`,
			[]floortest.Member{fork}, nil, nil},
		{"both versions covered", "replace example.com/harmless => example.com/fork v1.2.4\n",
			`[{"Old":{"Path":"example.com/harmless"},"New":{"Path":"example.com/fork","Version":"v1.2.4"}}]`,
			[]floortest.Member{madeUp, fork}, []string{"require example.com/harmless v1.0.0\n" +
				"A replace line applies to it (line 7): replace example.com/harmless => example.com/fork v1.2.4\n" +
				"MAL-2026-0001 reports example.com/harmless v1.0.0 as malicious and covers: introduced 0, fixed 1.1.0\n" +
				"Move to a version that the report does not cover, or remove the dependency.\n" +
				"Do not run the tests or the program before that.",
				"replace example.com/harmless => example.com/fork v1.2.4\n" +
					"MAL-2026-0010 reports example.com/fork v1.2.4 as malicious and covers every version.\n" +
					"Change or remove this replace line.\nDo not run the tests or the program before that."}, []int{5, 7}},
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
		if r.Outcome != checks.Fail || r.Groups[0].Count != len(tt.messages) || !slices.Equal(messages, tt.messages) || !slices.Equal(lines, tt.lines) {
			t.Errorf("%s: Compromised = %+v\nwant messages %q at lines %v", tt.name, r, tt.messages, tt.lines)
		}
	}
}

// TestCompromisedIndirectDependencyByAnAlias is Review Focus 4: a GO- record that names a MAL-
// identifier under aliases, for a requirement marked // indirect (C4 step 3, C8 (a)).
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

// TestCompromisedPlaceholderReplacedByAFolder is Review Focus 5 (verify-round5-versions.md,
// question 5): introduced 0 covers the placeholder, and the message gives both lines (6.4,
// lines 921 to 922).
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
// address (C9.5).
func TestCompromisedHeldUpByARecord(t *testing.T) {
	goMod, edit := oneRequire("v1.1.0")
	r, _, address := runCompromised(t, run{goMod: goMod, edit: edit, members: []floortest.Member{madeUp, notJSON}, last: now})
	want := checks.Result{Outcome: checks.Error, Note: "a record in the public OSV archive cannot be read",
		Text: specPart(t, "example3.txt", "compromised", address), HeldUp: true}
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
	want := checks.Result{Outcome: checks.Unverified, Note: "a record in the public OSV archive cannot be read",
		Text: specPart(t, "unverified.txt", "compromised", address), Allowed: allowed, HeldUp: true}
	if !reflect.DeepEqual(r, want) {
		t.Fatalf("Compromised =\n%+v\nwant\n%+v", r, want)
	}
}

func TestCompromisedHeldUpByAnUnknownValue(t *testing.T) {
	goMod, edit := oneRequire("v1.0.0")
	r, _, address := runCompromised(t, run{goMod: goMod, edit: edit, members: []floortest.Member{gitOnly}, last: now})
	why := `The record MAL-2026-0003.json in the public OSV archive holds a value this gofloor version does not know for example.com/harmless: a range of type "GIT".`
	text := append([]string{why, "  Archive: " + address,
		"The record may be valid, and this gofloor version may not read it. Do not change code to fix it.",
		"Every other record was read and matched; none covers a dependency of this module.",
		"Until the archive is corrected or a gofloor release reads it, this repository's owners can let this check pass"},
		append(append(slices.Clone(blockWFile), blockE...), blockD...)...)
	want := checks.Result{Outcome: checks.Error, Note: "a record in the public OSV archive holds a value this gofloor version does not know", Text: text, HeldUp: true}
	if !reflect.DeepEqual(r, want) {
		t.Fatalf("Compromised =\n%q\nwant\n%q", r.Text, want.Text)
	}
	r, _, _ = runCompromised(t, run{goMod: goMod, edit: edit, members: []floortest.Member{gitOnly}, last: now, setting: "r"})
	if r.Outcome != checks.Unverified || !slices.Equal(r.Allowed, []string{strings.TrimSuffix(strings.Replace(why, "The record", "the record", 1), "."),
		"Reason: r", "Left unchecked: whether that record covers a dependency of this module."}) {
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
		{"two it cannot read", []floortest.Member{notJSON, second}, "2 records in the public OSV archive cannot be read",
			"The problem is in the archive, not in this code. Do not change code to fix it.", corrected,
			"Left unchecked: whether those records name or cover a dependency of this module."},
		{"two unknown values", []floortest.Member{gitOnly, shorthand}, "2 records in the public OSV archive hold values this gofloor version does not know",
			"These records may be valid, and this gofloor version may not read them. Do not change code to fix it.",
			"Until the archive is corrected or a gofloor release reads it, this repository's owners can let this check pass",
			"Left unchecked: whether those records name or cover a dependency of this module."},
		{"both kinds", []floortest.Member{notJSON, gitOnly}, "2 records in the public OSV archive cannot be read or hold values this gofloor version does not know",
			"For a record that cannot be read, the problem is in the archive, not in this code; a record that holds a value this gofloor version does not know may be valid. Do not change code to fix it.",
			corrected, "Left unchecked: whether those records name or cover a dependency of this module."},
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
// record is still named; no entry, no pointer, and the setting changes nothing (6.4, lines 783 to
// 791 and 865 to 867).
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
// with the setting it is unverified with the cause alone (6.4, lines 855 to 864).
func TestCompromisedGap(t *testing.T) {
	goMod, edit := oneRequire("v1.0.0")
	r, _, address := runCompromised(t, run{goMod: goMod, edit: edit})
	if r.Outcome != checks.Gap || r.Note != "no copy of the OSV archive, and its refresh failed" || !r.HeldUp ||
		r.Gap != "gofloor has no copy of the public OSV archive, and its refresh failed, so no dependency was checked" || len(r.Text) < 6 {
		t.Fatalf("Compromised = %+v", r)
	}
	head := []string{"gofloor has no copy of the public OSV archive, and the refresh that would download it failed.", "  Archive: " + address}
	cause := r.Text[2]
	tail := append(append([]string{"  Proxy: none",
		"The cause may be the server, or this machine's network, proxy or cache folder. Do not change code to fix it.",
		"Until a download succeeds, this repository's owners can let this check pass"}, blockWFile...),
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

// TestCompromisedArchiveThatFailsTheReading: error, with or without the setting (6.4, lines 815 to
// 818); the refresh that B8 makes is refused.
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
// cover it (6.4, lines 815 to 818); block B names the file and the error, and the refresh that B8
// makes is refused.
func TestCompromisedArchiveThatCannotBeOpened(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("a file with mode 000 can be opened by root, and Windows ignores the mode, so a file that cannot be opened cannot be made here")
	}
	goMod, edit := oneRequire("v1.1.0")
	for _, setting := range []string{"", "r"} {
		cache := floortest.CacheFolder(t, []floortest.Member{madeUp}, now)
		path := filepath.Join(cache, "osv", "all.zip")
		// t.TempDir removes the file whatever its mode: removing a file needs only its folder's
		// write bit (plan-2-review-trials.md, trial 5).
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
// B8 makes finds by its HEAD that the server holds the same file; Refresh is then nil, and block B
// says so with no Cause and no Proxy line.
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
// adds block T, and the result stands (B9; 6.4, lines 740 to 741). A folder stands at state.json.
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

// TestCompromisedUsesTheArchiveWhenItsRefreshFails: B10, with a state file, without one, and with
// one whose time is later than the run's clock, which counts as absent (6.4, lines 739 to 740).
func TestCompromisedUsesTheArchiveWhenItsRefreshFails(t *testing.T) {
	goMod, edit := oneRequire("v1.1.0")
	for last, when := range map[time.Time]string{now.Add(-25 * time.Hour): "2026-11-19 11:00 UTC", {}: "never, as far as this cache folder records",
		now.Add(48 * time.Hour): "never, as far as this cache folder records"} {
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

// TestCompromisedWayOutWithAFloorJSON: the object to set, not a whole file (6.4, lines 840 to 843;
// D8), for a record and for the archive's gap.
func TestCompromisedWayOutWithAFloorJSON(t *testing.T) {
	goMod, edit := oneRequire("v1.1.0")
	object := []string{"as unverified by setting this object in the floor.json in the root module's folder:",
		`  "compromised": {`, `    "allow_unverified": true,`, `    "reason": ""`, "  }",
		`Write why between the quotes of "reason"; an empty reason is refused.`}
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

// TestCompromisedReadsGoMod: what go mod edit -json gives, under both toolchains' shapes (T2), and
// what keeps the check from running (C5, C9.1, P16).
func TestCompromisedReadsGoMod(t *testing.T) {
	goMod, edit := oneRequire("v1.0.0")
	nulls := `{"Module":{"Path":"example.com/m"},"Go":"1.26.0","Require":[{"Path":"example.com/harmless","Version":"v1.0.0"}],"Exclude":null,"Replace":null,"Retract":null,"Tool":null,"Ignore":null}`
	if r, _, _ := runCompromised(t, run{goMod: goMod, edit: nulls, members: []floortest.Member{madeUp}, last: now}); r.Outcome != checks.Fail {
		t.Errorf("go1.26.0's shape: Compromised = %+v", r)
	}
	// A go value whose first two numbers are 1.21 is not C5's, whatever follows them (S15).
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
		{"a version that is not SemVer (P16)", `{"Module":{"Path":"example.com/m"},"Go":"1.26.0","Require":[{"Path":"example.com/harmless","Version":"1.0.0"}]}`, 0,
			"go mod edit -json printed what gofloor cannot read",
			`go mod edit -json printed what gofloor cannot read: the requirement example.com/harmless has the version "1.0.0", which is not v and SemVer 2.0.0`},
		{"a replacement's version that is not SemVer (P16)", `{"Module":{"Path":"example.com/m"},"Go":"1.26.0","Require":[{"Path":"example.com/harmless","Version":"v1.0.0"}],` +
			`"Replace":[{"Old":{"Path":"example.com/harmless"},"New":{"Path":"example.com/fork","Version":"1.2.4"}}]}`, 0,
			"go mod edit -json printed what gofloor cannot read",
			`go mod edit -json printed what gofloor cannot read: the replacement example.com/fork has the version "1.2.4", which is not v and SemVer 2.0.0`},
		{"a go value that is not a Go version", `{"Module":{"Path":"example.com/m"},"Go":"x1.21"}`, 0,
			"go mod edit -json printed what gofloor cannot read",
			`go mod edit -json printed what gofloor cannot read: the go line "x1.21" is not a Go version`},
		{"no go line", `{"Module":{"Path":"example.com/m"}}`, 0, "go.mod has no go line or one below 1.17",
			"go.mod has no go line. compromised reads only go.mod, which lists every dependency only from go 1.17."},
		{"go 1.16", `{"Module":{"Path":"example.com/m"},"Go":"1.16"}`, 0, "go.mod has no go line or one below 1.17",
			"The go line names Go 1.16, below 1.17. compromised reads only go.mod, which lists every dependency only from go 1.17."},
		{"go 1.9, compared as numbers", `{"Module":{"Path":"example.com/m"},"Go":"1.9"}`, 0, "go.mod has no go line or one below 1.17",
			"The go line names Go 1.9, below 1.17. compromised reads only go.mod, which lists every dependency only from go 1.17."},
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

// TestCompromisedEscapesControlCharacters: D7, P12.
func TestCompromisedEscapesControlCharacters(t *testing.T) {
	goMod, edit := oneRequire("v1.1.0")
	bad := floortest.Member{Name: "MAL-\x1b[2J.json", Data: []byte("{")}
	r, _, _ := runCompromised(t, run{goMod: goMod, edit: edit, members: []floortest.Member{bad}, last: now, setting: "line one\nResult: PASS"})
	if r.Text[0] != `The record MAL-\x1b[2J.json in the public OSV archive is not valid JSON.` || r.Allowed[1] != `Reason: line one\nResult: PASS` {
		t.Fatalf("Text %q, Allowed %q", r.Text, r.Allowed)
	}
}

// TestCompromisedReadsGoModWithTheGoCommand: the real go mod edit -json, under the toolchain under
// test, on T2's go.mod with every directive; and the sixteenth go.mod of trial C, which it refuses.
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
		"every directive":     {goMod, checks.Fail, 10},
		"trial C's sixteenth": {"module example.invalid/probe\n\ngo 1.26.0\n\nrequire example.invalid/other v2.0.0\n", checks.Error, 0},
	} {
		dir := floortest.WriteModule(t, map[string]string{"go.mod": tt.goMod})
		loader := osv.NewLoader(osv.Source{Dir: filepath.Join(floortest.CacheFolder(t, []floortest.Member{evil}, now), "osv"),
			Address: floortest.RefusingAddress(t), UserAgent: "gofloor/test", Now: func() time.Time { return now }})
		r := checks.Compromised.Run(context.Background(), checks.Input{
			Shared: checks.Shared{OSV: loader}, Module: &repo.Module{Path: ".", Dir: dir},
			Go: tools.Go{Dir: dir, Toolchain: tc, Env: floortest.Env(t)}})
		if r.Outcome != tt.want || tt.line != 0 && r.Groups[0].Findings[0].Line != tt.line {
			t.Errorf("%s: Compromised = %+v", name, r)
		}
	}
}
```

In `TestCompromisedReadsGoModWithTheGoCommand`, line 10 is the `replace` line of
`example.invalid/direct v1.2.3`, whose replacement `example.invalid/fork v1.2.4` the record covers;
trial C's sixteenth go.mod gives `go mod edit -json` exit code 1 ("should be v0 or v1, not v2",
verify-round5-versions.md, question 4), so the check could not run.

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/checks/ ./internal/repo/`
Expected: FAIL, `undefined: RequireLine`, `undefined: printable` and `undefined: checks.Compromised`.

- [ ] **Step 3: Implement**, with the interface comments from the Interfaces block

`opensBlock`: true with the verb when the tokens are exactly `<verb>` and `(`, or exactly one
token that ends in `(` after a verb that is not empty; the Go command reads `require(` as the verb
and the parenthesis (plan-2-review-trials.md, trial 7: `go mod edit -json` accepts it). `ParseGoMod`
takes its block rule from `opensBlock` in place of `len(tokens) == 2 && tokens[1] == "("`, which
corrects its reading of `ignore(` (README, "A defect of plan 1 corrected here"); its interface
comment does not change. `RequireLine` and `ReplaceLine` scan the lines with `lineTokens` and the
same block rule; a `require` line matches when its first value is the path; a `replace` line when
its first value is the path and, with a version, its second value is that version, without one,
its second value is `=>`. A module required twice gives the first line for each requirement (P8).

`printable`: walk `s` with `utf8.DecodeRuneInString`; a byte that is not valid UTF-8 (`RuneError`
of size 1) is written `\xNN`, two lower-case hex digits; a rune for which `strconv.IsPrint` is
false is written as `strconv.QuoteRune(r)` without its two single quotes; every other rune,
the quote and the backslash included, is copied as it is (P12).

`compromised`, in the order of C9:

1. `in.Go.Plain(ctx, "mod", "edit", "-json")`, so that the author's `GOFLAGS` cannot hide a
   dependency (plan 1's "Deferred", row "6.4"). A code other than 0 is
   `couldNotRun("go mod edit -json", out)`. Decode standard output into
   `struct{ Go string; Require []struct{ Path, Version string; Indirect bool }; Replace []struct{ Old, New struct{ Path, Version string } } }`,
   which reads go1.26.0's `null` and go1.27.3's missing key alike (T2); an error is
   `go mod edit -json printed what gofloor cannot read: <error>`, then the printed lines with
   two spaces before each (`indented` of `Output.Printed`); no test holds the words of
   `<error>` (K13). Then the `go` value: missing is C5's error, `go.mod has no go line. ...`; a
   value that does not begin with two numbers joined by a dot is the same "cannot read" error,
   with the cause `the go line "<go>" is not a Go version`; otherwise its first two numbers,
   compared as numbers, below 1.17 are C5's error, `The go line names Go <go>, below 1.17. ...`,
   and anything after them is not read (`1.21rc1` is not C5's). `internal/repo` exports no
   reading of a go line (its `parseGoLine` is unexported and refuses `1.21rc1`), so the check
   reads these two numbers itself. Then each version: a requirement's or a replacement's version
   that is not `v` and SemVer 2.0.0, judged by Task 1's `osv.ValidVersion`, is the same "cannot
   read" error, with the cause
   `the requirement <path> has the version "<version>", which is not v and SemVer 2.0.0` or
   `the replacement <path> has the version "<version>", which is not v and SemVer 2.0.0` (P16;
   a replacement by a folder has no version and is not judged).
2. The dependencies (C6): each `Require` in order, at its version; when a `replace` applies to it
   (its left side names the path with the required version, else, if none does, the path alone,
   P14) and names a module version, that version too, right after it. A replace by a folder (no
   version) adds nothing. Keep, for each dependency, the requirement and the replace it came from.
3. `a := in.OSV.Load(ctx)`. `Missing` is the gap, or with the setting `unverified`; `CannotOpen`
   and `FailsReading` are `error`, setting or not. Each with its note, texts, `Gap`, `Allowed` and
   `HeldUp: true`, as "Fixed texts" gives them. Beside `CannotOpen` or `FailsReading`, a nil
   `a.Refresh` means that this run's refresh found the same file on the server (P19): block B
   then takes that form, with no `Cause:` or `Proxy:` line, and reads nothing of `a.Refresh`.
4. `v := a.Judge(deps)`. Covered dependencies are `FAIL`: one `Finding` each, in the group of rule
   `compromised`, `File` the module's `go.mod`, `Line` from `repo.RequireLine` or
   `repo.ReplaceLine` on its text (0 when the text cannot be read or no line is found), the
   message of "Fixed texts"; identifiers in the order their records come, one line each. `Text`:
   block F, then for held records blocks R and S.
5. Otherwise held records are `error` with blocks R, S, M, W, E, D, or `unverified` with R and S and
   the entry, `HeldUp: true`.
6. Otherwise `ok`, with `Unneeded` when the setting is on.

When the archive's State is `Ready`, a `Refresh` (the archive in use after a failed refresh,
B10) adds block N to `Text` and `the archive's refresh failed, so the copy on disk was used` to the
note, as the table "The texts of each outcome" gives them; with any other State, block N and that
note are never added. A `StateErr` adds block T. Every text from outside gofloor passes through
`printable` (P12). Block W has the file form when `in.FloorJSON` is false and the object form when
it is true (D8, K6); its first line is the one for records gofloor cannot read whenever one of the
held records cannot be read.

`check.go`: `Shared` gains the two fields; the package comment says that plan 3 adds `lint` and
`vulnerabilities`. `Compromised` is not yet in `All`; Task 11 registers it.

- [ ] **Step 4: Run the whole suite**

Run: `go test ./...`, then `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./...`, `gofmt -l .` and
`go vet ./...`
Expected: `ok` for every package under both toolchains; `gofmt` and `go vet` clean.

- [ ] **Step 5: Commit**

Message file: `Add the compromised check: requirements from go mod edit -json, matched against the OSV archive, with the way out of 6.4`,
a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| go mod edit -json exits with other than 0, prints what gofloor cannot read, names a go value that is not a Go version, or a version that is not SemVer (P16) | aggregate | the existing "could not run" outcome, error, exit code 2 (5, rule 10) | `TestCompromisedReadsGoMod`, `TestCompromisedReadsGoModWithTheGoCommand` |
| A go line below 1.17 or missing (C5) | expose | error with the cause, which tells the repository's owners to raise the go line | `TestCompromisedReadsGoMod` |
| No archive and a failed refresh | expose | the named gap; the setting makes it unverified (6.4) | `TestCompromisedGap` |
| An archive that cannot be opened or fails the reading | expose | error with the file, the error and the remedy; the setting does not cover it (6.4, lines 815 to 818) | `TestCompromisedArchiveThatFailsTheReading`, `TestCompromisedArchiveThatCannotBeOpened`, `TestCompromisedFindsTheSameBrokenFile` |
| A record that holds the module up, with no dependency covered | expose | error, or unverified with the setting, with the way out | `TestCompromisedHeldUpByARecord`, `TestCompromisedUnverifiedByARecord`, `TestCompromisedHeldUpByAnUnknownValue`, `TestCompromisedHeldUpBySeveralRecords` |
| A refresh that failed while an archive is in use; a state file not written | expose | printed under the check; the outcome stands (B9, B10) | `TestCompromisedUsesTheArchiveWhenItsRefreshFails`, `TestCompromisedStateFileThatCannotBeWritten` |
| A go.mod line that the scan cannot find | mask | the finding has the file and no line; the message names the module (C7, P8) | `TestCompromisedFindingWithNoLine`, `TestRequireAndReplaceLines` |
| Shared.OSV nil | crash | only a mistake in gofloor; this commit's tests always fill it | `-` |
| compromised.allow_unverified (a configuration parameter, Task 7) | default | false; read here only to choose unverified over gap or error | `TestCompromisedUnverifiedByARecord` |
| `require(`, `replace(` and `ignore(` with no space (plan 1's ParseGoMod read no block there) | represent | one block rule, opensBlock, for ParseGoMod and both line finders, which reads the form the Go command reads | `TestParseGoMod`, `TestRequireAndReplaceLines` |

Handlers callers must write: 0 (report and the runner read the result's fields)
```

```
git add internal/checks/compromised.go internal/checks/check.go internal/checks/compromised_test.go internal/checks/printable_test.go internal/repo/gomod.go internal/repo/gomod_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```
