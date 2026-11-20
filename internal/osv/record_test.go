package osv

import (
	"slices"
	"testing"
)

// harmlessEntry is an affected list with one Go entry for example.com/harmless.
const harmlessEntry = `[{"package":{"ecosystem":"Go","name":"example.com/harmless"},"ranges":[{"type":"SEMVER","events":[{"introduced":"0"}]}]}]`

// TestReadRecord holds the steps of C4, in order; each row marked P6 or P13 is a decision for the
// maintainer. The rows of repeated keys are plan-2-review-trials.md, trial 4, "What each reading
// catches", column (c).
func TestReadRecord(t *testing.T) {
	tests := []struct {
		name, data string
		counts     bool     // readRecord's bool
		problem    string   // "" for a record gofloor can read
		id         string   // for a record that counts
		modules    []string // its Go entries' modules
	}{
		{"cut short", `{"id":"MAL-1",`, true, "is not valid JSON", "", nil},
		{"empty", ``, true, "is not valid JSON", "", nil},
		{"text after the value", `{"id":"MAL-1"} x`, true, "is not valid JSON", "", nil},
		{"a list", `[1]`, true, "is not a JSON object", "", nil},
		{"a string", `"MAL-1"`, true, "is not a JSON object", "", nil},
		{"null", `null`, true, "is not a JSON object", "", nil},
		{"id twice (P13)", `{"id":"MAL-1","id":"GO-1"}`, true, `has the key "id" more than once`, "", nil},
		{"id, then Id (P13)", `{"id":"MAL-1","Id":"GO-2"}`, true, `has the key "id" more than once`, "", nil},
		{"aliases, then Aliases (P13)", `{"id":"GO-1","aliases":["MAL-1"],"Aliases":[]}`, true, `has the key "aliases" more than once`, "", nil},
		{"a lone ID (P13)", `{"ID":"MAL-1","affected":` + harmlessEntry + `}`, true, "", "MAL-1", []string{"example.com/harmless"}},
		{"a key gofloor does not read, twice (P13)", `{"id":"MAL-1","summary":"a","summary":"b"}`, true, "", "MAL-1", nil},
		{"no id (P6)", `{}`, true, "has no id", "", nil},
		{"null id (P6)", `{"id":null}`, true, "has no id", "", nil},
		{"id a number", `{"id":5}`, true, "has an id that is not a string", "", nil},
		{"aliases a string", `{"id":"GO-1","aliases":"MAL-1"}`, true, "has aliases that are not a list of strings", "", nil},
		{"aliases holding null", `{"id":"GO-1","aliases":[null]}`, true, "has aliases that are not a list of strings", "", nil},
		{"aliases through U+017F (P13)", `{"id":"GO-1","aliaſes":["MAL-1"]}`, true, "", "MAL-1", nil},
		{"aliases null (P6)", `{"id":"GO-1","aliases":null}`, false, "", "", nil},
		{"not MAL-", `{"id":"GO-1","affected":"x"}`, false, "", "", nil},
		{"MAL- under related only", `{"id":"GO-1","related":["MAL-8"],"affected":` + harmlessEntry + `}`, false, "", "", nil},
		{"MAL- by id", `{"id":"MAL-1","affected":` + harmlessEntry + `}`, true, "", "MAL-1", []string{"example.com/harmless"}},
		{"MAL- by alias", `{"id":"GO-1","aliases":["MAL-7"],"affected":` + harmlessEntry + `}`, true, "", "MAL-7", []string{"example.com/harmless"}},
		{"the first MAL- alias", `{"id":"GO-1","aliases":["GHSA-x","MAL-2","MAL-3"]}`, true, "", "MAL-2", nil},
		{"id wins over an alias", `{"id":"MAL-1","aliases":["MAL-2"]}`, true, "", "MAL-1", nil},
		{"withdrawn", `{"id":"MAL-1","withdrawn":"2026-11-01T00:00:00Z","affected":` + harmlessEntry + `}`, false, "", "", nil},
		{"withdrawn in the future (P6)", `{"id":"MAL-1","withdrawn":"2099-01-01T00:00:00Z","affected":` + harmlessEntry + `}`, false, "", "", nil},
		{"withdrawn null", `{"id":"MAL-1","withdrawn":null}`, true, "", "MAL-1", nil},
		{"withdrawn not a time (P6)", `{"id":"MAL-1","withdrawn":"yesterday"}`, true, "has a withdrawn value that is not an RFC 3339 time", "", nil},
		{"withdrawn a number (P6)", `{"id":"MAL-1","withdrawn":5}`, true, "has a withdrawn value that is not an RFC 3339 time", "", nil},
		{"withdrawn not a time, not counting", `{"id":"GO-1","withdrawn":"yesterday"}`, false, "", "", nil},
		{"withdrawn null, then Withdrawn a time (P13)", `{"id":"MAL-1","withdrawn":null,"Withdrawn":"2026-11-01T00:00:00Z"}`, true, `has the key "withdrawn" more than once`, "", nil},
		{"a lone WITHDRAWN does not withdraw", `{"id":"MAL-1","WITHDRAWN":"2026-11-01T00:00:00Z","affected":` + harmlessEntry + `}`, true, "", "MAL-1", []string{"example.com/harmless"}},
		{"a lone Withdrawn is not read", `{"id":"MAL-1","Withdrawn":"yesterday"}`, true, "", "MAL-1", nil},
		{"withdrawn with an escaped letter is withdrawn", `{"id":"MAL-1","withdr\u0061wn":"2026-11-01T00:00:00Z","affected":` + harmlessEntry + `}`, false, "", "", nil},
		{"affected twice (P13)", `{"id":"MAL-1","affected":` + harmlessEntry + `,"affected":[]}`, true, `has the key "affected" more than once`, "", nil},
		{"affected twice, not counting (P13)", `{"id":"GO-1","affected":[],"affected":[]}`, false, "", "", nil},
		{"affected absent (P6)", `{"id":"MAL-1"}`, true, "", "MAL-1", nil},
		{"affected null (P6)", `{"id":"MAL-1","affected":null}`, true, "", "MAL-1", nil},
		{"affected empty (P6)", `{"id":"MAL-1","affected":[]}`, true, "", "MAL-1", nil},
		{"affected an object", `{"id":"MAL-1","affected":{"package":{}}}`, true, "has an affected value that is not a list", "", nil},
		{"an entry not an object", `{"id":"MAL-1","affected":["x"]}`, true, "has an affected entry that is not an object", "", nil},
		{"an entry null", `{"id":"MAL-1","affected":[null]}`, true, "has an affected entry that is not an object", "", nil},
		{"an entry with package, then Package (P13)", `{"id":"MAL-1","affected":[{"package":{"ecosystem":"Go","name":"example.com/harmless"},"Package":{"ecosystem":"Go","name":"example.com/other"}}]}`, true, `has the key "package" more than once`, "", nil},
		{"an entry with ranges, then Ranges (P13)", `{"id":"MAL-1","affected":[{"package":{"ecosystem":"Go","name":"example.com/harmless"},"ranges":[{"type":"SEMVER","events":[{"introduced":"0"}]}],"Ranges":[]}]}`, true, `has the key "ranges" more than once`, "", nil},
		{"an entry with versions, then Versions (P13)", `{"id":"MAL-1","affected":[{"package":{"ecosystem":"Go","name":"example.com/harmless"},"versions":["1.0.0"],"Versions":[]}]}`, true, `has the key "versions" more than once`, "", nil},
		{"a package with name, then Name (P13)", `{"id":"MAL-1","affected":[{"package":{"ecosystem":"Go","name":"example.com/harmless","Name":"example.com/other"}}]}`, true, `has the key "name" more than once`, "", nil},
		{"a package of another ecosystem with name, then Name (P13)", `{"id":"MAL-1","affected":[{"package":{"ecosystem":"npm","name":"x","Name":"y"}}]}`, true, `has the key "name" more than once`, "", nil},
		{"a package with ecosystem, then Ecosystem (P13)", `{"id":"MAL-1","affected":[{"package":{"ecosystem":"Go","Ecosystem":"npm","name":"example.com/harmless"}}]}`, true, `has the key "ecosystem" more than once`, "", nil},
		{"an entry with no package (P6)", `{"id":"MAL-1","affected":[{}]}`, true, "", "MAL-1", nil},
		{"package null (P6)", `{"id":"MAL-1","affected":[{"package":null}]}`, true, "", "MAL-1", nil},
		{"package a string", `{"id":"MAL-1","affected":[{"package":"Go"}]}`, true, "has an affected package that is not an object", "", nil},
		{"no ecosystem", `{"id":"MAL-1","affected":[{"package":{"name":"x"}}]}`, true, "has an affected package whose ecosystem is not a string", "", nil},
		{"ecosystem a number", `{"id":"MAL-1","affected":[{"package":{"ecosystem":7,"name":"x"}}]}`, true, "has an affected package whose ecosystem is not a string", "", nil},
		{"ecosystem null", `{"id":"MAL-1","affected":[{"package":{"ecosystem":null,"name":"x"}}]}`, true, "has an affected package whose ecosystem is not a string", "", nil},
		{"another ecosystem, name not read", `{"id":"MAL-1","affected":[{"package":{"ecosystem":"npm","name":5}}]}`, true, "", "MAL-1", nil},
		{"Go is the exact string", `{"id":"MAL-1","affected":[{"package":{"ecosystem":"go","name":"x"}}]}`, true, "", "MAL-1", nil},
		{"Go entry with no name", `{"id":"MAL-1","affected":[{"package":{"ecosystem":"Go"}}]}`, true, "has a Go entry whose module name is not a string", "", nil},
		{"Go entry, name a number", `{"id":"MAL-1","affected":[{"package":{"ecosystem":"Go","name":5}}]}`, true, "has a Go entry whose module name is not a string", "", nil},
		{"Go entry, name null", `{"id":"MAL-1","affected":[{"package":{"ecosystem":"Go","name":null}}]}`, true, "has a Go entry whose module name is not a string", "", nil},
		{"ranges kept raw", `{"id":"MAL-1","affected":[{"package":{"ecosystem":"Go","name":"example.com/harmless"},"ranges":"x"}]}`, true, "", "MAL-1", []string{"example.com/harmless"}},
		{"unknown fields ignored", `{"id":"MAL-1","database_specific":{"deep":[1,2]},"affected":` + harmlessEntry + `}`, true, "", "MAL-1", []string{"example.com/harmless"}},
	}
	for _, tt := range tests {
		r, counts := readRecord("m.json", []byte(tt.data))
		var modules []string
		for _, e := range r.entries {
			modules = append(modules, e.module)
		}
		if counts != tt.counts || r.problem != tt.problem || (counts && r.member != "m.json") ||
			(tt.problem == "" && r.id != tt.id) || !slices.Equal(modules, tt.modules) {
			t.Errorf("%s: readRecord = %+v, %v; want counts %v, problem %q, id %q, modules %q", tt.name, r, counts, tt.counts, tt.problem, tt.id, tt.modules)
		}
	}
	r, _ := readRecord("m.json", []byte(`{"id":"MAL-1","affected":[{"package":{"ecosystem":"Go","name":"a"},"ranges":[1],"versions":["1.0.0"]}]}`))
	if string(r.entries[0].ranges) != "[1]" || string(r.entries[0].versions) != `["1.0.0"]` {
		t.Errorf("raw fields = %s, %s", r.entries[0].ranges, r.entries[0].versions)
	}
}
