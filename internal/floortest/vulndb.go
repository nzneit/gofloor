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
		names = advisoryNames(tb, src)
	}
	dir := tb.TempDir()
	modules := map[string]*indexModule{}
	// latest is the latest modified time, and latestText its text as the
	// advisory gives it.
	var latest time.Time
	latestText := ""
	for _, name := range names {
		adv, data, modified := readAdvisory(tb, src, name)
		if latestText == "" || modified.After(latest) {
			latest, latestText = modified, adv.Modified
		}
		writeFile(tb, dir, "ID/"+adv.ID+".json", data)
		order, fixed := highestFixes(tb, name, adv)
		for _, path := range order {
			if modules[path] == nil {
				modules[path] = &indexModule{Path: path}
			}
			modules[path].Vulns = append(modules[path].Vulns, indexVuln{ID: adv.ID, Modified: adv.Modified, Fixed: fixed[path]})
		}
	}
	writeIndex(tb, dir, modules, latestText)
	abs, err := filepath.Abs(dir)
	if err != nil {
		tb.Fatal(err)
	}
	return FileURL(abs)
}

// indexVuln is one entry of index/modules.json; Fixed, the highest fix, is
// left out when the module's ranges have no fixed event.
type indexVuln struct {
	ID       string `json:"id"`
	Modified string `json:"modified"`
	Fixed    string `json:"fixed,omitempty"`
}

// indexModule is one module of index/modules.json, with the entries of the
// advisories that name it.
type indexModule struct {
	Path  string      `json:"path"`
	Vulns []indexVuln `json:"vulns"`
}

// advisory is the part of an advisory's JSON that vulnDB reads.
type advisory struct {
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

// advisoryNames gives the names of the entries of the folder src, sorted by
// name.
func advisoryNames(tb testing.TB, src string) []string {
	tb.Helper()
	entries, err := os.ReadDir(src) // sorted by name
	if err != nil {
		tb.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

// writeFile gives the folder dir the file name, a slash-separated path below
// it, holding data, and makes the folders above the file that are missing.
func writeFile(tb testing.TB, dir, name string, data []byte) {
	tb.Helper()
	path := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		tb.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		tb.Fatal(err)
	}
}

// readAdvisory gives the advisory in the file name of the folder src, its
// bytes as the file holds them, and its modified time, failing tb when the
// file cannot be read or decoded or its id or modified time cannot be used.
func readAdvisory(tb testing.TB, src, name string) (adv advisory, data []byte, modified time.Time) {
	tb.Helper()
	data, err := os.ReadFile(filepath.Join(src, name))
	if err != nil {
		tb.Fatal(err)
	}
	if err := json.Unmarshal(data, &adv); err != nil {
		tb.Fatalf("%s: %v", name, err)
	}
	modified, err = time.Parse(time.RFC3339, adv.Modified)
	if err != nil || adv.ID == "" {
		tb.Fatalf("%s: the id %q or the modified %q cannot be used: %v", name, adv.ID, adv.Modified, err)
	}
	return adv, data, modified
}

// highestFixes gives the modules adv names, in the order it first names them,
// and the last fixed event of each module's ranges, "" for none, failing tb,
// with the advisory's file name, when that event might not be the module's
// highest fix.
func highestFixes(tb testing.TB, name string, adv advisory) (order []string, fixed map[string]string) {
	tb.Helper()
	// One entry for each module the advisory names, with the last fixed
	// event of all that module's ranges, which the checks below make its
	// highest fix.
	fixed = map[string]string{}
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
	return order, fixed
}

// marshalJSON gives v encoded as JSON.
func marshalJSON(tb testing.TB, v any) []byte {
	tb.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		tb.Fatal(err)
	}
	return data
}

// writeIndex gives the folder dir the files index/modules.json, listing
// modules sorted by path ([] for none), and index/db.json, whose modified is
// the text modified.
func writeIndex(tb testing.TB, dir string, modules map[string]*indexModule, modified string) {
	tb.Helper()
	index := []indexModule{}
	for _, path := range slices.Sorted(maps.Keys(modules)) {
		index = append(index, *modules[path])
	}
	writeFile(tb, dir, "index/modules.json", marshalJSON(tb, index))
	writeFile(tb, dir, "index/db.json", marshalJSON(tb, struct {
		Modified string `json:"modified"`
	}{modified}))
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
