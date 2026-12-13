package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/repo"
)

const exampleReason = "MAL-2026-0000.json in the OSV archive is not valid JSON; reported upstream."

const heldUp = "compromised: held up by the OSV archive or its download, not by this code; see above."

// archiveOf gives the fixed archive's records, without the made-up report unless report is true,
// then the named records of testdata/osv/variants: 6.4's copies, each holding in place of the
// made-up report the record its sentence names.
func archiveOf(t *testing.T, report bool, variants ...string) []floortest.Member {
	t.Helper()
	ms := slices.DeleteFunc(floortest.Records(t, "fixed"), func(m floortest.Member) bool { return !report && m.Name == "MAL-2026-0001.json" })
	if len(variants) > 0 {
		ms = append(ms, floortest.Records(t, "variants", variants...)...)
	}
	return ms
}

// damagedArchive is the fixed archive with the made-up report damaged.
func damagedArchive(t *testing.T) []floortest.Member {
	t.Helper()
	ms := archiveOf(t, true)
	for i := range ms {
		ms[i].Damaged = ms[i].Name == "MAL-2026-0001.json"
	}
	return ms
}

// fixture copies the compromised fixture; floorJSON, when not "", is written as its floor.json.
func fixture(t *testing.T, floorJSON string) string {
	t.Helper()
	dir := floortest.Fixture(t, "compromised")
	if floorJSON != "" {
		if err := os.WriteFile(filepath.Join(dir, "floor.json"), []byte(floorJSON), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// setting is a floor.json that sets compromised.allow_unverified with section 7's reason.
const setting = `{"compromised": {"allow_unverified": true, "reason": "` + exampleReason + `"}}`

// fresh is a cache folder holding members, last refreshed at testNow.
func fresh(t *testing.T, members []floortest.Member) string {
	t.Helper()
	return floortest.CacheFolder(t, members, testNow)
}

var summaryLine = regexp.MustCompile(`^(\S+(?: run)?)\s+\d+\.\d s(?:   (.*))?$`)

// outcome gives the outcome and the note of check's summary line in out, the first one found.
func outcome(t *testing.T, out, check string) (string, string) {
	t.Helper()
	for line := range strings.SplitSeq(out, "\n") {
		if rest, ok := strings.CutPrefix(line, fmt.Sprintf("%-18s", check)); ok {
			if m := summaryLine.FindStringSubmatch(rest); m != nil {
				return m[1], m[2]
			}
		}
	}
	t.Fatalf("no summary line for %s in:\n%s", check, out)
	return "", ""
}

// beforeLast gives the line before out's last line.
func beforeLast(out string) string {
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	return lines[len(lines)-2]
}

// full gives the environment of a full run: floortest.Env with the module proxy's variables and
// extra.
func full(t *testing.T, extra ...string) []string {
	t.Helper()
	return floortest.Env(t, append(floortest.ModuleProxy(t), extra...)...)
}

func TestTheCompromisedFixtureFailsCompromisedAlone(t *testing.T) {
	dir := fixture(t, "")
	code, out := runFloorIn(t, fresh(t, archiveOf(t, true)), dir, ledger.Embedded(), full(t), "check")
	data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	finding := fmt.Sprintf("\n    go.mod:%d  require example.com/harmless v1.0.0\n", repo.RequireLine(data, "example.com/harmless"))
	for _, want := range []string{
		finding,
		"\n      MAL-2026-0001 reports example.com/harmless v1.0.0 as malicious and covers: introduced 0, fixed 1.1.0\n",
		"\n      Move to a version that the report does not cover, or remove the dependency.\n",
		"\n  If this code already ran on a machine, the secrets that machine could reach may be exposed.\n  Tell whoever handles security for this repository.\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q", want)
		}
	}
	if o, note := outcome(t, out, "test"); code != 1 || o != "not run" || note != "a compromised dependency" ||
		!ranAndPassed(out, "tidy") || !ranAndPassed(out, "build") || !ranAndPassed(out, "deadexport") || beforeLast(out) != "Result: FAIL (compromised)" ||
		lastLine(out) != "Rerun one check: go tool floor check compromised" {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
	if o, note := outcome(t, out, "crap"); o != "not run" || note != "a compromised dependency" {
		t.Errorf("crap: %s, %q; want not run, %q", o, note, "a compromised dependency")
	}
}

// TestACompromisedDependencyStopsTheTests is rule 12 of section 5, by the marker the fixture's test
// writes.
func TestACompromisedDependencyStopsTheTests(t *testing.T) {
	marker := func(dir string) bool {
		_, err := os.Stat(filepath.Join(dir, "harmlessuse", "test-ran"))
		return err == nil
	}
	dir := fixture(t, "")
	if code, out := runFloorIn(t, fresh(t, archiveOf(t, true)), dir, ledger.Embedded(), full(t), "check"); code != 1 || marker(dir) {
		t.Fatalf("with the row: code %d, marker %v, output:\n%s", code, marker(dir), out)
	}
	dir = fixture(t, "")
	if code, out := runFloorIn(t, fresh(t, archiveOf(t, true)), dir, ledger.Embedded().Without("compromised"), full(t), "check"); code != 0 || !marker(dir) {
		t.Fatalf("with the row switched off: code %d, marker %v, output:\n%s", code, marker(dir), out)
	}
}

func TestCopiesOfTheArchive(t *testing.T) {
	tests := []struct {
		name          string
		members       []floortest.Member
		version       string // the version the fixture's go.mod requires; "" for v1.0.0
		code          int
		outcome, note string
		lines         []string // text the output holds
	}{
		{
			"a damaged record", damagedArchive(t), "", 2, "error", "the OSV archive in the cache folder fails the reading",
			[]string{"\n    Error: MAL-2026-0001.json: zip: checksum error\n", "\n  The refresh that this run made to replace it failed:\n", "\n    Proxy: none\n"},
		},
		{
			"an unknown range type for the dependency", archiveOf(t, false, "MAL-2026-0003.json"), "", 2, "error",
			"a record in the public OSV archive holds a value this gofloor version does not know",
			[]string{"\n  The record MAL-2026-0003.json in the public OSV archive holds a value this gofloor version does not know for example.com/harmless: a range of type \"GIT\".\n"},
		},
		{"an unknown range type for another module", archiveOf(t, false, "MAL-2026-0004.json"), "", 0, "ok", "", nil},
		{"ranges not a list for another module", archiveOf(t, false, "MAL-2026-0005.json"), "", 0, "ok", "", nil},
		{
			"not valid JSON", archiveOf(t, false, "MAL-2026-0000.json"), "", 2, "error", "a record in the public OSV archive cannot be read",
			[]string{"\n  The record MAL-2026-0000.json in the public OSV archive is not valid JSON.\n"},
		},
		{
			"affected not a list", archiveOf(t, false, "MAL-2026-0006.json"), "", 2, "error", "a record in the public OSV archive cannot be read",
			[]string{"\n  The record MAL-2026-0006.json in the public OSV archive has an affected value that is not a list.\n"},
		},
		{
			"a GO- record with a MAL- alias", archiveOf(t, false, "GO-2026-0007.json"), "", 1, "FAIL", "1 dependency reported as malicious",
			[]string{"\n      MAL-2026-0007 reports example.com/harmless v1.0.0 as malicious and covers every version.\n"},
		},
		{"MAL- under related only", archiveOf(t, false, "GO-2026-0008.json"), "", 0, "ok", "", nil},
		{"withdrawn", archiveOf(t, false, "MAL-2026-0009.json"), "", 0, "ok", "", nil},
		{"the later version", archiveOf(t, true), "v1.1.0", 0, "ok", "", nil},
	}
	for _, tt := range tests {
		dir := fixture(t, "")
		if tt.version != "" {
			data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(strings.Replace(string(data), "v1.0.0", tt.version, 1)), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		code, out := runFloorIn(t, fresh(t, tt.members), dir, ledger.Embedded(), floortest.Env(t), "check", "compromised")
		o, note := outcome(t, out, "compromised")
		if code != tt.code || o != tt.outcome || note != tt.note {
			t.Errorf("%s: code %d, %s, %q; output:\n%s", tt.name, code, o, note, out)
		}
		for _, line := range tt.lines {
			if !strings.Contains(out, line) {
				t.Errorf("%s: output lacks %q", tt.name, line)
			}
		}
		if (tt.code == 2) != (beforeLast(out) == heldUp) {
			t.Errorf("%s: the pointer line is wrong; output:\n%s", tt.name, out)
		}
	}
}

func TestAFailureWinsOverARecordThatCannotBeRead(t *testing.T) {
	for variant, record := range map[string]string{
		"MAL-2026-0000.json": "\n  The record MAL-2026-0000.json in the public OSV archive is not valid JSON.\n",
		"MAL-2026-0006.json": "\n  The record MAL-2026-0006.json in the public OSV archive has an affected value that is not a list.\n",
	} {
		code, out := runFloorIn(t, fresh(t, archiveOf(t, true, variant)), fixture(t, ""), ledger.Embedded(), full(t), "check")
		c, _ := outcome(t, out, "compromised")
		tst, note := outcome(t, out, "test")
		if code != 1 || c != "FAIL" || tst != "not run" || note != "a compromised dependency" || !strings.Contains(out, record) || strings.Contains(out, heldUp) {
			t.Errorf("%s: code %d, output:\n%s", variant, code, out)
		}
	}
}

// TestTheSettingMakesTheCheckUnverified fixes the exit code and the last line in CI, which a race
// gap would change, so it skips where the race detector cannot run, as the suite's other proofs
// that need the race detector do.
func TestTheSettingMakesTheCheckUnverified(t *testing.T) {
	raceRuns(t)
	entry := "\n\nNot verified, allowed by floor.json\n  compromised: the record MAL-2026-0000.json in the public OSV archive is not valid JSON\n" +
		"    Reason: " + exampleReason + "\n    Left unchecked: whether that record names a dependency of this module.\n"
	for _, env := range [][]string{full(t), full(t, "CI=true")} {
		code, out := runFloorIn(t, fresh(t, archiveOf(t, false, "MAL-2026-0000.json")), fixture(t, setting), ledger.Embedded(), env, "check")
		if o, _ := outcome(t, out, "compromised"); code != 0 || o != "unverified" || !strings.Contains(out, entry) || !ranAndPassed(out, "test") ||
			lastLine(out) != "Result: PASS; unverified: compromised" {
			t.Errorf("env %q: code %d, output:\n%s", env[len(env)-1], code, out)
		}
	}
}

func TestTheSettingWithAnUnknownRangeType(t *testing.T) {
	code, out := runFloorIn(t, fresh(t, archiveOf(t, false, "MAL-2026-0003.json")), fixture(t, setting), ledger.Embedded(), floortest.Env(t), "check", "compromised")
	if o, note := outcome(t, out, "compromised"); code != 0 || o != "unverified" ||
		note != "a record in the public OSV archive holds a value this gofloor version does not know" ||
		!strings.Contains(out, "\n    Left unchecked: whether that record covers a dependency of this module.\n") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

func TestTheSettingDoesNotTouchAFailure(t *testing.T) {
	code, out := runFloorIn(t, fresh(t, archiveOf(t, true, "MAL-2026-0000.json")), fixture(t, setting), ledger.Embedded(), full(t), "check")
	c, _ := outcome(t, out, "compromised")
	tst, _ := outcome(t, out, "test")
	if code != 1 || c != "FAIL" || tst != "not run" || strings.Contains(out, "Not verified, allowed by floor.json") || strings.Contains(out, "was not needed") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

func TestTheSettingWasNotNeeded(t *testing.T) {
	code, out := runFloorIn(t, fresh(t, archiveOf(t, false, "MAL-2026-0009.json")), fixture(t, setting), ledger.Embedded(), floortest.Env(t), "check", "compromised")
	want := "\n\ncompromised.allow_unverified in floor.json was not needed on this run. This repository's owners can remove the whole compromised object; a reason left without a looser value is refused.\n\nSuppressions in this repo: 0\nResult: PASS\n"
	if code != 0 || !strings.HasSuffix(out, want) {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestTheSettingCoversTheArchivesGap fixes the exit code in CI; it skips as
// TestTheSettingMakesTheCheckUnverified does.
func TestTheSettingCoversTheArchivesGap(t *testing.T) {
	raceRuns(t)
	for _, ci := range []bool{true, false} {
		env := full(t)
		if ci {
			env = full(t, "CI=true")
		}
		code, out := runFloorIn(t, floortest.CacheFolder(t, nil, time.Time{}), fixture(t, setting), ledger.Embedded(), env, "check")
		if o, _ := outcome(t, out, "compromised"); code != 0 || o != "unverified" ||
			!strings.Contains(out, "\n\nNot verified, allowed by floor.json\n  compromised: gofloor has no copy of the public OSV archive, and its refresh failed: ") ||
			strings.Contains(out, "\nNot verified on this host\n") || lastLine(out) != "Result: PASS; unverified: compromised" {
			t.Errorf("CI %v: code %d, output:\n%s", ci, code, out)
		}
	}
}

func TestADamagedArchiveIsAnErrorWithTheSetting(t *testing.T) {
	code, out := runFloorIn(t, fresh(t, damagedArchive(t)), fixture(t, setting), ledger.Embedded(), floortest.Env(t), "check", "compromised")
	if o, _ := outcome(t, out, "compromised"); code != 2 || o != "error" || beforeLast(out) != heldUp || strings.Contains(out, "Not verified, allowed by floor.json") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

func TestAGoLineBelow117WithTheSetting(t *testing.T) {
	dir := floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/old\n\ngo 1.16\n", "floor.json": setting})
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check")
	if o, note := outcome(t, out, "compromised"); code != 2 || o != "error" || note != "Go release not supported" || lastLine(out) != "Result: ERROR (tidy, compromised, build, lint, deadexport, vulnerabilities, test, crap)" {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

func TestInvalidValuesOfTheSetting(t *testing.T) {
	tests := []struct{ floorJSON, cause string }{
		{
			`{"compromised": {"allow_unverified": true, "reason": ""}}`,
			"floor.json: compromised.reason is required, because allow_unverified true is looser than the standard profile's false",
		},
		{
			`{"compromised": {"allow_unverified": false, "reason": "x"}}`,
			"floor.json: compromised.reason is set, but no value in compromised is looser than the standard profile",
		},
	}
	for _, tt := range tests {
		for _, cache := range []string{fresh(t, archiveOf(t, true)), floortest.CacheFolder(t, nil, time.Time{})} {
			code, out := runFloorIn(t, cache, fixture(t, tt.floorJSON), ledger.Embedded(), floortest.Env(t), "check")
			want := "floor v0.0.0-test · " + floortest.Toolchain(t) + " · target linux/amd64\n\nResult: ERROR (" + tt.cause + ")\n"
			if code != 2 || out != want {
				t.Errorf("%s: code %d, output\n%s\nwant\n%s", tt.floorJSON, code, out, want)
			}
		}
	}
}

// specPart gives the part of the expected output internal/report/testdata/<file> headed heading,
// heading included, with the spec's archive address, read from its "Archive:" line, replaced by
// address.
func specPart(t *testing.T, file, heading, address string) string {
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
	part = "\n" + heading + "\n" + part + "\n\n"
	for line := range strings.SplitSeq(part, "\n") {
		if spec, ok := strings.CutPrefix(line, "    Archive: "); ok {
			return strings.ReplaceAll(part, spec, address)
		}
	}
	return part
}

// TestTheWayOutOfTheSpec holds the text under the check, the summary note, the pointer line and the
// entry to section 7's third example and its run with the setting on, word for word, but for the
// run's local address (the texts of each outcome in "Fixed texts"; K9). It fixes the last line in
// CI, so it skips as
// TestTheSettingMakesTheCheckUnverified does.
func TestTheWayOutOfTheSpec(t *testing.T) {
	raceRuns(t)
	members := archiveOf(t, false, "MAL-2026-0000.json")
	address := floortest.RefusingAddress(t)
	runIn := func(dir string) (int, string) {
		var out strings.Builder
		inv := testInvocation(t, fresh(t, members), dir, ledger.Embedded(), full(t, "CI=true"), &out, "check")
		inv.archive = address
		code := run(t.Context(), inv)
		return code, out.String()
	}
	code, out := runIn(fixture(t, ""))
	o, note := outcome(t, out, "compromised")
	if code != 2 || o != "error" || note != "a record in the public OSV archive cannot be read" || !ranAndPassed(out, "test") ||
		!strings.Contains(out, specPart(t, "example3.txt", "compromised", address)) || beforeLast(out) != heldUp || lastLine(out) != "Result: ERROR (compromised)" ||
		!strings.Contains(out, "\nlint              ok ") || !strings.Contains(out, "\nvulnerabilities   ok ") ||
		!strings.HasSuffix(out, "\n\nSuppressions in this repo: 0\n"+heldUp+"\nResult: ERROR (compromised)\n") {
		t.Fatalf("without the setting: code %d, output:\n%s\nwant the part\n%s", code, out, specPart(t, "example3.txt", "compromised", address))
	}
	code, out = runIn(fixture(t, setting))
	o, note = outcome(t, out, "compromised")
	if code != 0 || o != "unverified" || note != "a record in the public OSV archive cannot be read" ||
		!strings.Contains(out, specPart(t, "unverified.txt", "compromised", address)) ||
		!strings.Contains(out, specPart(t, "unverified.txt", "Not verified, allowed by floor.json", address)) || lastLine(out) != "Result: PASS; unverified: compromised" {
		t.Fatalf("with the setting: code %d, output:\n%s", code, out)
	}
}

func TestTheArchivesGapIsNamed(t *testing.T) {
	entry := "\n\nNot verified on this host\n  compromised: gofloor has no copy of the public OSV archive, and its refresh failed, so no dependency was checked\n"
	code, out := runFloorIn(t, floortest.CacheFolder(t, nil, time.Time{}), fixture(t, ""), ledger.Embedded(), floortest.Env(t), "check", "compromised")
	if o, _ := outcome(t, out, "compromised"); code != 0 || o != "gap" || !strings.Contains(out, entry) || lastLine(out) != "Result: PASS with gaps (compromised)" {
		t.Fatalf("outside CI: code %d, output:\n%s", code, out)
	}
	code, out = runFloorIn(t, floortest.CacheFolder(t, nil, time.Time{}), fixture(t, ""), ledger.Embedded(), floortest.Env(t, "CI=true"), "check", "compromised")
	if code != 2 || beforeLast(out) != heldUp || lastLine(out) != "Result: ERROR (compromised)" {
		t.Fatalf("in CI: code %d, output:\n%s", code, out)
	}
}

// TestAFailedRefreshKeepsTheArchiveInUse: the archive on disk covers the fixture's dependency, so
// the failure shows that its records were matched after the refresh failed; its bytes stay as they
// were (9.3).
func TestAFailedRefreshKeepsTheArchiveInUse(t *testing.T) {
	for last, when := range map[time.Time]string{testNow.Add(-25 * time.Hour): "2026-11-19 11:00 UTC", {}: "never, as far as this cache folder records"} {
		cache := floortest.CacheFolder(t, archiveOf(t, true), last)
		before, err := os.ReadFile(filepath.Join(cache, "osv", "all.zip"))
		if err != nil {
			t.Fatal(err)
		}
		code, out := runFloorIn(t, cache, fixture(t, ""), ledger.Embedded(), floortest.Env(t), "check", "compromised")
		o, note := outcome(t, out, "compromised")
		if code != 1 || o != "FAIL" || note != "1 dependency reported as malicious; the archive's refresh failed, so the copy on disk was used" ||
			!strings.Contains(out, "\n  The OSV archive could not be refreshed, so the copy in the cache folder was used.\n") ||
			!strings.Contains(out, "\n    Last successful refresh: "+when+"\n") {
			t.Errorf("state %v: code %d, output:\n%s", last, code, out)
		}
		if after, err := os.ReadFile(filepath.Join(cache, "osv", "all.zip")); err != nil || !bytes.Equal(after, before) {
			t.Errorf("state %v: the archive on disk changed (%v)", last, err)
		}
	}
}
