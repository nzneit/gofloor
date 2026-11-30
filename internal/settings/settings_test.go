package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseValid(t *testing.T) {
	spec := "Policy allows seven days for a fix that needs a regression run."
	tests := []struct {
		name, in string
		want     Policy
	}{
		{"empty object", `{}`, Policy{Profile: "standard", GraceDays: 14, Counts: "called"}},
		{"strict", `{"profile": "strict"}`, Policy{Profile: "strict", GraceDays: 0, Counts: "required"}},
		{
			"example of 6.3", `{"profile": "strict", "vulnerabilities": {"grace_days": 7, "reason": "` + spec + `"}}`,
			Policy{Profile: "strict", GraceDays: 7, Counts: "required", Reasons: map[string]string{"vulnerabilities": spec}},
		},
		{
			"tighter needs no reason", `{"vulnerabilities": {"grace_days": 3, "counts": "required"}}`,
			Policy{Profile: "standard", GraceDays: 3, Counts: "required"},
		},
		{
			"one reason for two looser values", `{"profile": "strict", "vulnerabilities": {"grace_days": 7, "counts": "called", "reason": "r"}}`,
			Policy{Profile: "strict", GraceDays: 7, Counts: "called", Reasons: map[string]string{"vulnerabilities": "r"}},
		},
		{
			"the setting with its reason", `{"compromised": {"allow_unverified": true, "reason": "MAL-2026-0000.json in the OSV archive is not valid JSON; reported upstream."}}`,
			Policy{
				Profile: "standard", GraceDays: 14, Counts: "called", AllowUnverified: true,
				Reasons: map[string]string{"compromised": "MAL-2026-0000.json in the OSV archive is not valid JSON; reported upstream."},
			},
		},
		{"the setting off needs no reason", `{"compromised": {"allow_unverified": false}}`, Policy{Profile: "standard", GraceDays: 14, Counts: "called"}},
		{"the object without the setting", `{"compromised": {}}`, Policy{Profile: "standard", GraceDays: 14, Counts: "called"}},
		{
			"the setting under strict", `{"profile": "strict", "compromised": {"allow_unverified": true, "reason": "r"}}`,
			Policy{Profile: "strict", GraceDays: 0, Counts: "required", AllowUnverified: true, Reasons: map[string]string{"compromised": "r"}},
		},
		{
			"two objects, two reasons", `{"vulnerabilities": {"grace_days": 21, "reason": "v"}, "compromised": {"allow_unverified": true, "reason": "c"}}`,
			Policy{Profile: "standard", GraceDays: 21, Counts: "called", AllowUnverified: true, Reasons: map[string]string{"vulnerabilities": "v", "compromised": "c"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse([]byte(tt.in))
			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Parse(%s) = %+v, %v; want %+v", tt.in, got, err, tt.want)
			}
		})
	}
}

func TestParseRefuses(t *testing.T) {
	tests := []struct{ in, want string }{
		{``, "floor.json: not valid JSON"},
		{`[]`, "floor.json: the file must hold one JSON object"},
		{`{} {}`, "floor.json: text after the JSON object"},
		{`{"colour": 1}`, `floor.json: unknown key "colour"`},
		{`{"vulnerabilities": {"grace": 3}}`, `floor.json: unknown key "vulnerabilities.grace"`},
		{`{"profile": "strict", "profile": "standard"}`, `floor.json: key "profile" appears twice`},
		{`{"vulnerabilities": {"counts": "called", "counts": "required"}}`, `floor.json: key "vulnerabilities.counts" appears twice`},
		{`{"profile": "lenient"}`, `floor.json: profile must be "standard" or "strict"`},
		{`{"profile": null}`, "floor.json: profile must not be null"},
		{`{"vulnerabilities": null}`, "floor.json: vulnerabilities must not be null"},
		{`{"vulnerabilities": {"reason": null}}`, "floor.json: vulnerabilities.reason must not be null"},
		{`{"vulnerabilities": {"reason": 5}}`, "floor.json: vulnerabilities.reason must be a string"},
		{`{"vulnerabilities": "x"}`, "floor.json: vulnerabilities must be an object"},
		{`{"vulnerabilities": {"grace_days": -1}}`, "floor.json: vulnerabilities.grace_days must be a whole number from 0"},
		{`{"vulnerabilities": {"grace_days": 7.5}}`, "floor.json: vulnerabilities.grace_days must be a whole number from 0"},
		{`{"vulnerabilities": {"grace_days": "7"}}`, "floor.json: vulnerabilities.grace_days must be a whole number from 0"},
		{`{"vulnerabilities": {"counts": "all"}}`, `floor.json: vulnerabilities.counts must be "called", "imported" or "required"`},
		{
			`{"vulnerabilities": {"grace_days": 21}}`,
			"floor.json: vulnerabilities.reason is required, because grace_days 21 is looser than the standard profile's 14",
		},
		{
			`{"vulnerabilities": {"grace_days": 21, "reason": "   "}}`,
			"floor.json: vulnerabilities.reason is required, because grace_days 21 is looser than the standard profile's 14",
		},
		{
			`{"profile": "strict", "vulnerabilities": {"grace_days": 7, "counts": "imported"}}`,
			`floor.json: vulnerabilities.reason is required, because grace_days 7 is looser than the strict profile's 0 and counts "imported" is looser than the strict profile's "required"`,
		},
		{
			`{"vulnerabilities": {"reason": "x"}}`,
			"floor.json: vulnerabilities.reason is set, but no value in vulnerabilities is looser than the standard profile",
		},
		{
			`{"vulnerabilities": {"reason": ""}}`,
			"floor.json: vulnerabilities.reason is set, but no value in vulnerabilities is looser than the standard profile",
		},
		{
			`{"vulnerabilities": {"grace_days": 14, "reason": "x"}}`,
			"floor.json: vulnerabilities.reason is set, but no value in vulnerabilities is looser than the standard profile",
		},
		{
			`{"compromised": {"allow_unverified": true}}`,
			"floor.json: compromised.reason is required, because allow_unverified true is looser than the standard profile's false",
		},
		{
			`{"compromised": {"allow_unverified": true, "reason": ""}}`,
			"floor.json: compromised.reason is required, because allow_unverified true is looser than the standard profile's false",
		},
		{
			`{"profile": "strict", "compromised": {"allow_unverified": true, "reason": " "}}`,
			"floor.json: compromised.reason is required, because allow_unverified true is looser than the strict profile's false",
		},
		{
			`{"compromised": {"allow_unverified": false, "reason": "x"}}`,
			"floor.json: compromised.reason is set, but no value in compromised is looser than the standard profile",
		},
		{
			`{"compromised": {"reason": "x"}}`,
			"floor.json: compromised.reason is set, but no value in compromised is looser than the standard profile",
		},
		{`{"compromised": {"allow_unverified": "true", "reason": "x"}}`, "floor.json: compromised.allow_unverified must be true or false"},
		{`{"compromised": {"allow_unverified": 1}}`, "floor.json: compromised.allow_unverified must be true or false"},
		{`{"compromised": {"allow_unverified": null}}`, "floor.json: compromised.allow_unverified must not be null"},
		{`{"compromised": {"allow": true}}`, `floor.json: unknown key "compromised.allow"`},
		{`{"compromised": null}`, "floor.json: compromised must not be null"},
		{`{"compromised": true}`, "floor.json: compromised must be an object"},
	}
	for _, tt := range tests {
		_, err := Parse([]byte(tt.in))
		// Every message is exact, except that "not valid JSON" is followed by ": " and the decoder's text.
		ok := err != nil && (err.Error() == tt.want ||
			(tt.want == "floor.json: not valid JSON" && strings.HasPrefix(err.Error(), tt.want+": ")))
		if !ok {
			t.Errorf("Parse(%s) error = %v, want %q", tt.in, err, tt.want)
		}
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	if got, err := Load(dir); err != nil || got.Profile != "standard" || got.GraceDays != 14 {
		t.Fatalf("Load with no floor.json = %+v, %v", got, err)
	}
	if err := os.Mkdir(filepath.Join(dir, "floor.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil || !strings.HasPrefix(err.Error(), "floor.json: cannot read") {
		t.Fatalf("Load of a floor.json that is a folder: %v", err)
	}
}

// TestLoadRefusesAFloorJSONThatIsNotARegularFile: a floor.json that is there and is not a regular
// file is one that cannot be read, as a link to a missing file is; reading one could wait forever, as
// on a named pipe (7, rule 7).
func TestLoadRefusesAFloorJSONThatIsNotARegularFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "floor.json")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	want := "floor.json: cannot read: " + path + ": not a regular file"
	if _, err := Load(dir); err == nil || err.Error() != want {
		t.Fatalf("Load of a floor.json that is a folder = %v, want %q", err, want)
	}
}

func TestLoadRefusesLinkToMissingFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.Symlink(filepath.Join(dir, "missing.json"), filepath.Join(dir, "floor.json")); err != nil {
		t.Skipf("cannot make a symbolic link here, so a floor.json that links to a missing file cannot be tried: %v", err)
	}
	if _, err := Load(dir); err == nil || !strings.HasPrefix(err.Error(), "floor.json: cannot read") {
		t.Fatalf("Load of a floor.json that links to a missing file: %v", err)
	}
}

// TestAReasonNeedsACharacterOneCanSee: a reason made only of characters that print nothing or look
// blank (a zero-width space, a Hangul filler, a combining grapheme joiner, a no-break space, and
// the like) reads as "reason": "" in a diff, so it is refused as an empty one is; one letter beside
// them is enough. The characters are written as escapes, so that this file holds none of them.
func TestAReasonNeedsACharacterOneCanSee(t *testing.T) {
	blanks := []string{"\t", "\u200b", "\u0301", "\u3164", "\u034f", "\u00a0", "\u115f", "\u1160", "\uffa0", "\u2800", "\ufeff", "\u2060"}
	objects := []struct{ object, looser, refusal string }{
		{
			"compromised", `"allow_unverified": true`,
			"floor.json: compromised.reason is required, because allow_unverified true is looser than the standard profile's false",
		},
		{
			"vulnerabilities", `"grace_days": 21`,
			"floor.json: vulnerabilities.reason is required, because grace_days 21 is looser than the standard profile's 14",
		},
	}
	for _, o := range objects {
		file := func(reason string) []byte {
			quoted, err := json.Marshal(reason)
			if err != nil {
				t.Fatal(err)
			}
			return []byte(`{"` + o.object + `": {` + o.looser + `, "reason": ` + string(quoted) + `}}`)
		}
		for _, blank := range blanks {
			if _, err := Parse(file(blank)); err == nil || err.Error() != o.refusal {
				t.Errorf("%s, a reason of %+q alone: %v; want %q", o.object, blank, err, o.refusal)
			}
		}
		beside := strings.Join(blanks, "") + "x"
		if p, err := Parse(file(beside)); err != nil || p.Reasons[o.object] != beside {
			t.Errorf("%s, one letter beside them: %+v, %v", o.object, p, err)
		}
	}
}

// TestVisible: each blank of TestAReasonNeedsACharacterOneCanSee alone holds no character one can
// see, and with x beside it the reason holds one.
func TestVisible(t *testing.T) {
	for _, blank := range []string{"\t", "\u200b", "\u0301", "\u3164", "\u034f", "\u00a0", "\u115f", "\u1160", "\uffa0", "\u2800", "\ufeff", "\u2060"} {
		if Visible(blank) {
			t.Errorf("Visible(%+q) = true, want false", blank)
		}
		if !Visible(blank + "x") {
			t.Errorf("Visible(%+q) = false, want true", blank+"x")
		}
	}
}

func TestParseTheCrapObject(t *testing.T) {
	const reason = "Programs run by hand against a cluster."
	standard, _ := ForProfile("standard")
	strict, _ := ForProfile("strict")
	with := func(p Policy, exempt ...string) Policy {
		p.CrapExempt, p.Reasons = exempt, map[string]string{"crap": reason}
		return p
	}
	tests := []struct {
		in   string
		want Policy
	}{
		{`{"crap": {"exempt": ["proofs"], "reason": "` + reason + `"}}`, with(standard, "proofs")},
		{`{"profile": "strict", "crap": {"exempt": ["proofs"], "reason": "` + reason + `"}}`, with(strict, "proofs")},
		{`{"crap": {"exempt": ["proofs", "tools/gen"], "reason": "` + reason + `"}}`, with(standard, "proofs", "tools/gen")},
		{`{"crap": {"exempt": ["proofs", "proofsx"], "reason": "` + reason + `"}}`, with(standard, "proofs", "proofsx")},
		{`{"crap": {"exempt": []}}`, standard},
		{`{"crap": {}}`, standard},
	}
	for _, tt := range tests {
		if got, err := Parse([]byte(tt.in)); err != nil || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Parse(%s) = %+v, %v; want %+v", tt.in, got, err, tt.want)
		}
	}
}

func TestParseRefusesACrapEntry(t *testing.T) {
	form := func(q string) string {
		return "floor.json: crap.exempt entry " + q + ` must be a folder's path from the root module's folder, written with slashes as path.Clean leaves it, not ".", with no ".." and no backslash`
	}
	tests := []struct{ in, want string }{
		{`{"crap": {"exempt": "proofs", "reason": "r"}}`, "floor.json: crap.exempt must be a list of strings"},
		{`{"crap": {"exempt": ["proofs", 1], "reason": "r"}}`, "floor.json: crap.exempt must be a list of strings"},
		{`{"crap": {"exempt": ["/proofs", 1], "reason": "r"}}`, "floor.json: crap.exempt must be a list of strings"},
		{`{"crap": {"exempt": ["proofs", null], "reason": "r"}}`, "floor.json: crap.exempt must be a list of strings"},
		{`{"crap": {"exempt": ["proofs", "proofs/"], "reason": "r"}}`, form(`"proofs/"`)},
		{`{"crap": {"exempt": [""]}}`, form(`""`)},
		{`{"crap": {"exempt": ["proofs/"]}}`, form(`"proofs/"`)},
		{`{"crap": {"exempt": ["./proofs"]}}`, form(`"./proofs"`)},
		{`{"crap": {"exempt": ["."]}}`, form(`"."`)},
		{`{"crap": {"exempt": [".."]}}`, form(`".."`)},
		{`{"crap": {"exempt": ["a/../b"]}}`, form(`"a/../b"`)},
		{`{"crap": {"exempt": ["../a"]}}`, form(`"../a"`)},
		{`{"crap": {"exempt": ["/proofs"]}}`, form(`"/proofs"`)},
		{`{"crap": {"exempt": ["a\\b"]}}`, form(`"a\\b"`)},
		{`{"crap": {"exempt": ["proofs", "proofs"], "reason": "r"}}`, `floor.json: crap.exempt entry "proofs" is listed twice`},
		{`{"crap": {"exempt": ["proofs", "proofs/cmd"], "reason": "r"}}`, `floor.json: crap.exempt entry "proofs/cmd" lies inside the entry "proofs"`},
		{`{"crap": {"exempt": ["proofs/cmd", "proofs"], "reason": "r"}}`, `floor.json: crap.exempt entry "proofs/cmd" lies inside the entry "proofs"`},
		{`{"crap": {"exempt": ["proofs"]}}`, "floor.json: crap.reason is required, because exempt names 1 folder, where the standard profile names none"},
		{`{"profile": "strict", "crap": {"exempt": ["proofs", "tools/gen"], "reason": " "}}`, "floor.json: crap.reason is required, because exempt names 2 folders, where the strict profile names none"},
		{`{"crap": {"exempt": [], "reason": "r"}}`, "floor.json: crap.reason is set, but no value in crap is looser than the standard profile"},
		{`{"crap": {"folders": ["proofs"]}}`, `floor.json: unknown key "crap.folders"`},
	}
	for _, tt := range tests {
		if _, err := Parse([]byte(tt.in)); err == nil || err.Error() != tt.want {
			t.Errorf("Parse(%s) error = %v, want %q", tt.in, err, tt.want)
		}
	}
}

func TestCheckExempt(t *testing.T) {
	files := []string{"proofs/main.go", "proofs/cmd/x/x.go", "proofsx/a.go", "tests/a_test.go", "sub/s.go"}
	const tail = " names no folder that holds a Go file that is not a test file"
	for entry, passes := range map[string]bool{
		"proofs": true, "proofs/cmd": true, "sub": true,
		"proof": false, "tests": false, "proofs/main.go": false, "docs": false, "Proofs": false,
	} {
		err := CheckExempt(Policy{CrapExempt: []string{entry}}, files)
		want := `floor.json: crap.exempt entry "` + entry + `"` + tail
		if passes && err != nil || !passes && (err == nil || err.Error() != want) {
			t.Errorf("CheckExempt(%q) = %v", entry, err)
		}
	}
	err := CheckExempt(Policy{CrapExempt: []string{"proofs", "docs", "tests"}}, files)
	if want := `floor.json: crap.exempt entry "docs"` + tail; err == nil || err.Error() != want {
		t.Errorf("three entries, the second and third without a file: %v; want %q", err, want)
	}
	if err := CheckExempt(Policy{}, nil); err != nil {
		t.Errorf("no entry: %v", err)
	}
}
