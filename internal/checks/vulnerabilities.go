package checks

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/nzneit/gofloor/internal/tools"
)

// GoVulnDB is the Go vulnerability database, the address main gives every run: the one
// address for which govulncheck tells a database it could not reach from one
// that answered with an error (H5, section 6; G24, J23).
const GoVulnDB = "https://vuln.go.dev"

// advisory is one advisory for one module as runs of govulncheck found it: its ID, the
// module and version as govulncheck names them ("stdlib" for the standard
// library), the fixed version, "" for none, the highest level of its findings,
// and the call sites in the checked module.
type advisory struct {
	id, module, version, fixed string
	level                      level
	calls                      []callSite
}

// level is how far an advisory reaches the code, narrowest last: levelRequired (only its
// module is in the build), levelImported (its package is), levelCalled (its
// code is reached) (6.1; H5, section 3).
type level int

// The levels, each higher than the one before it.
const (
	levelRequired level = iota
	levelImported
	levelCalled
)

// callSite is where the checked module calls toward the vulnerable code: the file, a slash
// path from the module's folder as govulncheck gives it, and the line.
type callSite struct {
	file string
	line int
}

// vulnRun is one or more runs read: the published field of each advisory's osv message by
// ID, as written, and the advisories, sorted by ID, then module.
type vulnRun struct {
	published  map[string]string
	advisories []advisory
}

// vulnFinding is the part of a finding message that gofloor reads.
type vulnFinding struct {
	OSV   string      `json:"osv"`
	Fixed string      `json:"fixed_version"`
	Trace []vulnFrame `json:"trace"`
}

// vulnFrame is one frame of a finding's trace; Position is zero when the frame
// has none, and then the frame gives no call site.
type vulnFrame struct {
	Module   string `json:"module"`
	Version  string `json:"version"`
	Package  string `json:"package"`
	Function string `json:"function"`
	Position struct {
		Filename string `json:"filename"`
		Line     int    `json:"line"`
	} `json:"position"`
}

// readVulnRun reads the output of a govulncheck run that exited with 0, for the module
// whose path is checked. The error says what gofloor cannot read; with it the
// run is one that could not run (G24).
func readVulnRun(stdout, checked string) (vulnRun, error) {
	r := vulnRun{published: map[string]string{}}
	dec := json.NewDecoder(strings.NewReader(stdout))
	for n := 1; ; n++ {
		key, value, err := readVulnMessage(dec)
		if err == io.EOF && n == 1 {
			return vulnRun{}, errors.New("no message")
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return vulnRun{}, fmt.Errorf("message %d: %v", n, err)
		}
		switch key {
		case "config", "SBOM", "progress":
		case "osv":
			var osv struct {
				ID        string `json:"id"`
				Published string `json:"published"`
			}
			if err := json.Unmarshal(value, &osv); err != nil {
				return vulnRun{}, fmt.Errorf("message %d: osv: %v", n, err)
			}
			// An ID can come twice: the real database prints some advisories twice,
			// as two equal copies. Two osv messages with the same id and the same
			// published read as one; with different published values they are an
			// error, since the grace clock counts from published.
			if first, ok := r.published[osv.ID]; ok && first != osv.Published {
				return vulnRun{}, fmt.Errorf("message %d: a second osv message for %q, published %q where the first says %q", n, osv.ID, osv.Published, first)
			}
			r.published[osv.ID] = osv.Published
		case "finding":
			var f vulnFinding
			if err := json.Unmarshal(value, &f); err != nil {
				return vulnRun{}, fmt.Errorf("message %d: finding: %v", n, err)
			}
			if len(f.Trace) == 0 {
				return vulnRun{}, fmt.Errorf("message %d: a finding of %q with an empty trace", n, f.OSV)
			}
			r.add(findingAdvisory(f, checked))
		default:
			return vulnRun{}, fmt.Errorf("message %d: the unknown key %q", n, key)
		}
	}
	r.sort()
	return r, nil
}

// readVulnMessage reads the next value of dec, which must be an object with
// exactly one key, and returns the key and its value. err is io.EOF when dec
// holds nothing but white space; any other error says what the value is.
func readVulnMessage(dec *json.Decoder) (key string, value json.RawMessage, err error) {
	t, err := dec.Token()
	if err == io.EOF {
		return "", nil, io.EOF
	}
	if err != nil {
		return "", nil, fmt.Errorf("not JSON: %v", err)
	}
	if t != json.Delim('{') {
		return "", nil, errors.New("not a JSON object")
	}
	keys := 0
	for dec.More() {
		k, err := dec.Token()
		if err != nil {
			return "", nil, fmt.Errorf("not JSON: %v", err)
		}
		if err := dec.Decode(&value); err != nil {
			return "", nil, fmt.Errorf("not JSON: %v", err)
		}
		key, _ = k.(string)
		keys++
	}
	if _, err := dec.Token(); err != nil {
		return "", nil, fmt.Errorf("not JSON: %v", err)
	}
	if keys != 1 {
		return "", nil, fmt.Errorf("an object with %d keys, not one", keys)
	}
	return key, value, nil
}

// findingAdvisory returns the advisory that one finding with a non-empty trace
// gives: the module, version and level of its first frame, and as its call site
// the first frame after the first whose module is checked and whose position
// has a file name and a line of 1 or more, if there is one. A frame of the
// checked module without such a position is passed over.
func findingAdvisory(f vulnFinding, checked string) advisory {
	first := f.Trace[0]
	a := advisory{id: f.OSV, module: first.Module, version: first.Version, fixed: f.Fixed, level: levelRequired}
	switch {
	case first.Function != "":
		a.level = levelCalled
	case first.Package != "":
		a.level = levelImported
	}
	for _, fr := range f.Trace[1:] {
		if fr.Module == checked && fr.Position.Filename != "" && fr.Position.Line >= 1 {
			a.calls = []callSite{{file: fr.Position.Filename, line: fr.Position.Line}}
			break
		}
	}
	return a
}

// unreachable reports whether a run that did not exit with 0 is the database that could not be
// reached: address is GoVulnDB and a line of standard error holds
// `govulncheck: fetching vulnerabilities: Get "` (G24).
func unreachable(out tools.Output, address string) bool {
	return address == GoVulnDB && strings.Contains(out.Stderr, `govulncheck: fetching vulnerabilities: Get "`)
}

// merge adds b to r: advisories by ID and module, each with the highest level and
// every call site once, and the published fields. An ID whose published fields
// differ between the runs gets the published field "", from which no date can be
// read, and keeps it on every later merge.
func (r *vulnRun) merge(b vulnRun) {
	if r.published == nil {
		r.published = map[string]string{}
	}
	for id, p := range b.published {
		if have, ok := r.published[id]; ok && have != p {
			p = ""
		}
		r.published[id] = p
	}
	for _, a := range b.advisories {
		r.add(a)
	}
	r.sort()
}

// add merges a into the advisory of r with its ID and module, or appends it
// when r has none: the higher level, the first non-empty fixed version, and
// each call site once, sorted by file and line. r is unsorted afterwards.
func (r *vulnRun) add(a advisory) {
	i := slices.IndexFunc(r.advisories, func(o advisory) bool { return o.id == a.id && o.module == a.module })
	if i < 0 {
		a.calls = slices.Clone(a.calls)
		r.advisories = append(r.advisories, a)
		i = len(r.advisories) - 1
	} else {
		o := &r.advisories[i]
		o.level = max(o.level, a.level)
		if o.fixed == "" {
			o.fixed = a.fixed
		}
		for _, c := range a.calls {
			if !slices.Contains(o.calls, c) {
				o.calls = append(o.calls, c)
			}
		}
	}
	slices.SortFunc(r.advisories[i].calls, func(x, y callSite) int {
		return cmp.Or(strings.Compare(x.file, y.file), cmp.Compare(x.line, y.line))
	})
}

// sort puts the advisories of r in order of ID, then module.
func (r *vulnRun) sort() {
	slices.SortFunc(r.advisories, func(x, y advisory) int {
		return cmp.Or(strings.Compare(x.id, y.id), strings.Compare(x.module, y.module))
	})
}
