package floortest

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// VulnDB returns the file:// address of a new folder laid out as a Go vulnerability database
// (H5, section 1), holding the advisories of testdata/vulndb/<set>, all or the
// files named, with the index and db.json that govulncheck reads.
func VulnDB(t testing.TB, set string, names ...string) string {
	t.Helper()
	src := filepath.Join(ModuleRoot(t), "testdata", "vulndb", set)
	if len(names) == 0 {
		entries, err := os.ReadDir(src) // sorted by name
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			names = append(names, e.Name())
		}
	}
	// vuln is one entry of index/modules.json; Fixed is left out when the
	// module's ranges have no fixed event.
	type vuln struct {
		ID       string `json:"id"`
		Modified string `json:"modified"`
		Fixed    string `json:"fixed,omitempty"`
	}
	type module struct {
		Path  string `json:"path"`
		Vulns []vuln `json:"vulns"`
	}
	dir := t.TempDir()
	write := func(name string, data []byte) {
		t.Helper()
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	modules := map[string]*module{}
	// latest is the latest modified time, and latestText its text as the
	// advisory gives it.
	var latest time.Time
	latestText := ""
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(src, name))
		if err != nil {
			t.Fatal(err)
		}
		var adv struct {
			ID       string `json:"id"`
			Modified string `json:"modified"`
			Affected []struct {
				Package struct {
					Name string `json:"name"`
				} `json:"package"`
				Ranges []struct {
					Events []struct {
						Fixed string `json:"fixed"`
					} `json:"events"`
				} `json:"ranges"`
			} `json:"affected"`
		}
		if err := json.Unmarshal(data, &adv); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		modified, err := time.Parse(time.RFC3339, adv.Modified)
		if err != nil || adv.ID == "" {
			t.Fatalf("%s: the id %q or the modified %q cannot be used: %v", name, adv.ID, adv.Modified, err)
		}
		if latestText == "" || modified.After(latest) {
			latest, latestText = modified, adv.Modified
		}
		write("ID/"+adv.ID+".json", data)
		// One entry for each module the advisory names, with the last fixed
		// event of all that module's ranges.
		var order []string
		fixed := map[string]string{}
		for _, a := range adv.Affected {
			path := a.Package.Name
			if _, ok := fixed[path]; !ok {
				order = append(order, path)
				fixed[path] = ""
			}
			for _, r := range a.Ranges {
				for _, e := range r.Events {
					if e.Fixed != "" {
						fixed[path] = e.Fixed
					}
				}
			}
		}
		for _, path := range order {
			if modules[path] == nil {
				modules[path] = &module{Path: path}
			}
			modules[path].Vulns = append(modules[path].Vulns, vuln{ID: adv.ID, Modified: adv.Modified, Fixed: fixed[path]})
		}
	}
	index := []module{}
	for _, path := range slices.Sorted(maps.Keys(modules)) {
		index = append(index, *modules[path])
	}
	marshal := func(v any) []byte {
		t.Helper()
		data, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	write("index/modules.json", marshal(index))
	write("index/db.json", marshal(struct {
		Modified string `json:"modified"`
	}{latestText}))
	abs, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	return fileURL(abs)
}
