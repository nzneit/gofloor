package osv

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
)

// ready reads an archive of members and gives it as a Ready Archive.
func ready(t *testing.T, members ...floortest.Member) *Archive {
	t.Helper()
	recs, _, err := readArchiveFile(writeArchive(t, members...))
	if err != nil {
		t.Fatal(err)
	}
	return &Archive{State: Ready, records: recs}
}

// member gives a member named name holding data.
func member(name, data string) floortest.Member {
	return floortest.Member{Name: name, Data: []byte(data)}
}

// goRecord is a record with id, the extra top-level fields extra (each ending in a comma, or ""),
// and one Go entry for module with ranges.
func goRecord(id, extra, module, ranges string) string {
	return `{"id":"` + id + `",` + extra + `"affected":[{"package":{"ecosystem":"Go","name":"` + module + `"},"ranges":` + ranges + `}]}`
}

// TestJudgeTheMatching: the made-up archive and the 15 go.mod versions of 6.4, The matching, give
// osv-scanner's answers (a sixteenth, example.invalid/other v2.0.0, is refused by go mod edit
// -json, which checks' TestCompromisedReadsGoModWithTheGoCommand holds).
func TestJudgeTheMatching(t *testing.T) {
	var members []floortest.Member
	for i := 1; i <= 4; i++ {
		name := "MAL-0000-000" + string(rune('0'+i)) + ".json"
		data, err := os.ReadFile(filepath.Join("testdata", "matching", name))
		if err != nil {
			t.Fatal(err)
		}
		members = append(members, floortest.Member{Name: name, Data: data})
	}
	a := ready(t, members...)
	tests := []struct{ path, version, id string }{
		{"example.invalid/harmless", "v1.0.0", ""},
		{"example.invalid/harmless", "v1.1.0", "MAL-0000-0001"},
		{"example.invalid/harmless", "v1.1.5", "MAL-0000-0001"},
		{"example.invalid/harmless", "v1.2.0", ""},
		{"example.invalid/other", "v1.0.0", "MAL-0000-0002"},
		{"example.invalid/other", "v2.0.0+incompatible", "MAL-0000-0002"},
		{"example.invalid/other", "v2.0.1+incompatible", ""},
		{"example.invalid/listed", "v1.0.0", "MAL-0000-0003"},
		{"example.invalid/listed", "v1.1.0", ""},
		{"example.invalid/listed", "v1.3.0", "MAL-0000-0003"},
		{"example.invalid/listed", "v1.3.1", ""},
		{"example.invalid/lastaff", "v1.0.0", ""},
		{"example.invalid/lastaff", "v1.1.0", "MAL-0000-0004"},
		{"example.invalid/lastaff", "v1.2.0", "MAL-0000-0004"},
		{"example.invalid/lastaff", "v1.2.1", ""},
	}
	for _, tt := range tests {
		v := a.Judge([]Dep{{tt.path, tt.version}})
		got := ""
		if len(v.Covered) == 1 && len(v.Covered[0].Reports) == 1 {
			got = v.Covered[0].Reports[0].ID
		}
		if got != tt.id || len(v.Held) != 0 || len(v.Covered) > 1 || (tt.id == "" && len(v.Covered) != 0) {
			t.Errorf("%s %s: %+v, want %q", tt.path, tt.version, v, tt.id)
		}
	}
}

func TestJudge(t *testing.T) {
	every := `[{"type":"SEMVER","events":[{"introduced":"0"}]}]`
	someVersions := `[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"1.1.0"}]}]`
	git := `[{"type":"GIT","events":[{"introduced":"0"}]}]`
	a := ready(t,
		member("MAL-2026-0000.json", `{"id":"MAL-2026-0000",`),
		member("MAL-2026-0001.json", goRecord("MAL-2026-0001", "", "example.com/harmless", someVersions)),
		member("GO-2026-0007.json", goRecord("GO-2026-0007", `"aliases":["MAL-2026-0001"],`, "example.com/harmless", every)),
		member("MAL-2026-0003.json", goRecord("MAL-2026-0003", "", "example.com/other", git)),
		member("MAL-2026-0004.json", goRecord("MAL-2026-0004", "", "example.com/fork", git)),
		member("MAL-2026-0005.json", `{"id":"MAL-2026-0005","affected":[{"package":{"ecosystem":"Go","name":"example.com/harmless"},"ranges":`+git+`},{"package":{"ecosystem":"Go","name":"example.com/harmless"},"ranges":`+every+`}]}`))
	got := a.Judge([]Dep{{"example.com/harmless", "v1.0.0"}, {"example.com/fork", "v1.2.4"}, {"example.com/clean", "v1.0.0"}})
	want := Verdict{
		Covered: []Covered{{Dep: 0, Reports: []Report{
			{ID: "MAL-2026-0001", Member: "MAL-2026-0001.json", Every: false, Covers: "introduced 0, fixed 1.1.0"},
			{ID: "MAL-2026-0001", Member: "GO-2026-0007.json", Every: true, Covers: "introduced 0"},
			{ID: "MAL-2026-0005", Member: "MAL-2026-0005.json", Every: true, Covers: "introduced 0"},
		}}},
		Held: []Held{
			{Member: "MAL-2026-0000.json", Unreadable: true, Why: "is not valid JSON"},
			{Member: "MAL-2026-0004.json", Unreadable: false, Why: `holds a value this gofloor version does not know for example.com/fork: a range of type "GIT"`},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Judge =\n%+v\nwant\n%+v", got, want)
	}
	// An unreadable record concerns a module with no requirements too; an unknown value for a
	// module nobody requires concerns nobody.
	if v := a.Judge(nil); len(v.Covered) != 0 || !reflect.DeepEqual(v.Held, want.Held[:1]) {
		t.Errorf("Judge(nil) = %+v", v)
	}
	if v := (&Archive{State: FailsReading, records: a.records}).Judge([]Dep{{"example.com/harmless", "v1.0.0"}}); len(v.Covered)+len(v.Held) != 0 {
		t.Errorf("Judge on an archive that is not ready = %+v", v)
	}
}

// TestJudgeStates: an Archive whose State was never set is none of the four, and Judge stops on
// it; Missing and CannotOpen give the empty verdict as FailsReading does.
func TestJudgeStates(t *testing.T) {
	a := ready(t, member("MAL-2026-0000.json", `{"id":"MAL-2026-0000",`))
	for _, s := range []State{Missing, CannotOpen, FailsReading} {
		if v := (&Archive{State: s, records: a.records}).Judge(nil); len(v.Covered)+len(v.Held) != 0 {
			t.Errorf("Judge with State %d = %+v", s, v)
		}
	}
	defer func() {
		if got := recover(); got != "osv: Judge on an Archive whose State was never set" {
			t.Errorf("Judge on an Archive{} panicked with %v", got)
		}
	}()
	(&Archive{}).Judge(nil)
}

// TestJudgeOrderAndEvery: rules of Judge that TestJudge does not hold.
func TestJudgeOrderAndEvery(t *testing.T) {
	every := `[{"type":"SEMVER","events":[{"introduced":"0"}]}]`
	someVersions := `[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"1.1.0"}]}]`
	git := `[{"type":"GIT","events":[{"introduced":"0"}]}]`
	// entry is one Go entry for module with ranges; malRecord is a record with id and entries.
	entry := func(module, ranges string) string {
		return `{"package":{"ecosystem":"Go","name":"` + module + `"},"ranges":` + ranges + `}`
	}
	malRecord := func(id string, entries ...string) floortest.Member {
		return member(id+".json", `{"id":"`+id+`","affected":[`+strings.Join(entries, ",")+`]}`)
	}
	unknownFor := func(module string) string {
		return `holds a value this gofloor version does not know for ` + module + `: a range of type "GIT"`
	}
	tests := []struct {
		name    string
		members []floortest.Member
		deps    []Dep
		want    Verdict
	}{
		{
			"two records hold one module up, each named, in the archive's order",
			[]floortest.Member{
				malRecord("MAL-2026-0101", entry("example.com/a", git)),
				malRecord("MAL-2026-0102", entry("example.com/a", git)),
			},
			[]Dep{{"example.com/a", "v1.0.0"}},
			Verdict{Held: []Held{
				{Member: "MAL-2026-0101.json", Why: unknownFor("example.com/a")},
				{Member: "MAL-2026-0102.json", Why: unknownFor("example.com/a")},
			}},
		},
		{
			"each covered dependency at its index, a record that covers two under each",
			[]floortest.Member{
				malRecord("MAL-2026-0201", entry("example.com/second", every)),
				malRecord("MAL-2026-0202", entry("example.com/first", every), entry("example.com/second", every)),
			},
			[]Dep{{"example.com/first", "v1.0.0"}, {"example.com/second", "v1.0.0"}},
			Verdict{Covered: []Covered{
				{Dep: 0, Reports: []Report{
					{ID: "MAL-2026-0202", Member: "MAL-2026-0202.json", Every: true, Covers: "introduced 0"},
				}},
				{Dep: 1, Reports: []Report{
					{ID: "MAL-2026-0201", Member: "MAL-2026-0201.json", Every: true, Covers: "introduced 0"},
					{ID: "MAL-2026-0202", Member: "MAL-2026-0202.json", Every: true, Covers: "introduced 0"},
				}},
			}},
		},
		{
			"one record covers one dependency and holds the module up for another",
			[]floortest.Member{
				malRecord("MAL-2026-0301", entry("example.com/c1", every), entry("example.com/c2", git)),
			},
			[]Dep{{"example.com/c1", "v1.0.0"}, {"example.com/c2", "v1.0.0"}},
			Verdict{
				Covered: []Covered{{Dep: 0, Reports: []Report{
					{ID: "MAL-2026-0301", Member: "MAL-2026-0301.json", Every: true, Covers: "introduced 0"},
				}}},
				Held: []Held{{Member: "MAL-2026-0301.json", Why: unknownFor("example.com/c2")}},
			},
		},
		{
			"every version from a later entry, the text from the first that covers",
			[]floortest.Member{
				malRecord("MAL-2026-0401", entry("example.com/d", someVersions), entry("example.com/d", every)),
			},
			[]Dep{{"example.com/d", "v1.0.0"}},
			Verdict{Covered: []Covered{{Dep: 0, Reports: []Report{
				{ID: "MAL-2026-0401", Member: "MAL-2026-0401.json", Every: true, Covers: "introduced 0, fixed 1.1.0"},
			}}}},
		},
	}
	for _, tt := range tests {
		if got := ready(t, tt.members...).Judge(tt.deps); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: Judge =\n%+v\nwant\n%+v", tt.name, got, tt.want)
		}
	}
}
