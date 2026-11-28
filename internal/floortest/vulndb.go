package floortest

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// VulnDB returns the file:// address of a new folder laid out as a Go
// vulnerability database (tried on go1.26.0 and go1.27.3), holding the
// advisories of testdata/vulndb/<set>, all or the files named, with the index
// and db.json that govulncheck reads.
func VulnDB(tb testing.TB, set string, names ...string) string {
	tb.Helper()
	return vulnDB(tb, filepath.Join(ModuleRoot(tb), "testdata", "vulndb", set), names...)
}

// vulnDB is VulnDB for the advisories of the folder src. The index gives each
// module the last fixed event of its ranges, which govulncheck takes as the
// highest fix: it keeps an advisory for a module version only when that
// version is below the index's fixed, or the index has none. So an advisory
// whose last fixed event might not be its highest fix fails tb, naming the file
// and the cause: a module whose fixed events, in file order, do not ascend
// (each compared as dot-separated whole numbers, which a fixed version in this
// suite's advisories must be; the helper refuses a prerelease), a range whose
// type is not SEMVER, and any fix given beside a range that ends with an
// introduced, whatever the introduced's version.
func vulnDB(tb testing.TB, src string, names ...string) string {
	tb.Helper()
	if len(names) == 0 {
		entries, err := os.ReadDir(src) // sorted by name
		if err != nil {
			tb.Fatal(err)
		}
		for _, e := range entries {
			names = append(names, e.Name())
		}
	}
	// vuln is one entry of index/modules.json; Fixed, the highest fix, is left
	// out when the module's ranges have no fixed event.
	type vuln struct {
		ID       string `json:"id"`
		Modified string `json:"modified"`
		Fixed    string `json:"fixed,omitempty"`
	}
	type module struct {
		Path  string `json:"path"`
		Vulns []vuln `json:"vulns"`
	}
	dir := tb.TempDir()
	write := func(name string, data []byte) {
		tb.Helper()
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			tb.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			tb.Fatal(err)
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
			tb.Fatal(err)
		}
		var adv struct {
			ID       string `json:"id"`
			Modified string `json:"modified"`
			Affected []struct {
				Package struct {
					Name string `json:"name"`
				} `json:"package"`
				Ranges []struct {
					Type   string `json:"type"`
					Events []struct {
						Introduced string `json:"introduced"`
						Fixed      string `json:"fixed"`
					} `json:"events"`
				} `json:"ranges"`
			} `json:"affected"`
		}
		if err := json.Unmarshal(data, &adv); err != nil {
			tb.Fatalf("%s: %v", name, err)
		}
		modified, err := time.Parse(time.RFC3339, adv.Modified)
		if err != nil || adv.ID == "" {
			tb.Fatalf("%s: the id %q or the modified %q cannot be used: %v", name, adv.ID, adv.Modified, err)
		}
		if latestText == "" || modified.After(latest) {
			latest, latestText = modified, adv.Modified
		}
		write("ID/"+adv.ID+".json", data)
		// One entry for each module the advisory names, with the last fixed
		// event of all that module's ranges, which the checks below make its
		// highest fix.
		var order []string
		fixed := map[string]string{}
		for _, a := range adv.Affected {
			path := a.Package.Name
			if _, ok := fixed[path]; !ok {
				order = append(order, path)
				fixed[path] = ""
			}
			open := "" // the version a range ends with an introduced for
			for _, r := range a.Ranges {
				if r.Type != "SEMVER" {
					tb.Fatalf("%s: a range of %s is of type %q, and the index can be built from SEMVER ranges alone", name, path, r.Type)
				}
				for _, e := range r.Events {
					if e.Fixed == "" {
						continue
					}
					if !wholeNumbers.MatchString(e.Fixed) {
						tb.Fatalf("%s: the fixed version %q of %s is not dot-separated whole numbers, which a fixed version in this suite's advisories must be; the helper refuses a prerelease", name, e.Fixed, path)
					}
					if fixed[path] != "" && !versionBelow(fixed[path], e.Fixed) {
						tb.Fatalf("%s: the fixed versions of %s do not ascend (%s after %s), so the last of them may not be the highest fix", name, path, e.Fixed, fixed[path])
					}
					fixed[path] = e.Fixed
				}
				if n := len(r.Events); n > 0 && r.Events[n-1].Introduced != "" {
					open = r.Events[n-1].Introduced
				}
			}
			// A range that ends with an introduced leaves that version and
			// every later one affected, which an index that keeps a fix from
			// any of the module's ranges cannot say.
			if open != "" && fixed[path] != "" {
				tb.Fatalf("%s: a range of %s ends with the introduced %q and the module has a fix %s, so the index's one fixed version cannot hold both", name, path, open, fixed[path])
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
		tb.Helper()
		data, err := json.Marshal(v)
		if err != nil {
			tb.Fatal(err)
		}
		return data
	}
	write("index/modules.json", marshal(index))
	write("index/db.json", marshal(struct {
		Modified string `json:"modified"`
	}{latestText}))
	abs, err := filepath.Abs(dir)
	if err != nil {
		tb.Fatal(err)
	}
	return FileURL(abs)
}

// wholeNumbers matches a version of dot-separated whole numbers, such as
// 1.26.50.
var wholeNumbers = regexp.MustCompile(`^[0-9]+(\.[0-9]+)*$`)

// versionBelow reports whether the version a is below b, both matching
// wholeNumbers, comparing their numbers in order; a version that is a
// prefix of the other is below it.
func versionBelow(a, b string) bool {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		x, y := strings.TrimLeft(as[i], "0"), strings.TrimLeft(bs[i], "0")
		if len(x) != len(y) {
			return len(x) < len(y)
		}
		if x != y {
			return x < y
		}
	}
	return len(as) < len(bs)
}
