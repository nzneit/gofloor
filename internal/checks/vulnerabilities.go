package checks

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/tools"
)

// Vulnerabilities is the check that no advisory that counts is past its grace period, once for
// each tag set (6; 5, rule 3): govulncheck's findings, the profile's two dials, the
// grace clock, and the named gap when the Go database cannot be reached.
var Vulnerabilities = Check{Name: "vulnerabilities", NeedsPackages: true, NeedsDependencies: true, After: []string{"build"}, Run: vulnerabilities}

// The notes and texts of vulnerabilities that are not counts ("Fixed texts",
// "vulnerabilities").
const (
	vulnNotHad   = "govulncheck could not be had"
	vulnNotRun   = "govulncheck could not run"
	vulnNoDate   = "an advisory has no publication date that gofloor can read"
	vulnGapNote  = "the vulnerability database could not be reached"
	vulnGapEntry = "the Go vulnerability database could not be reached, so no advisory was checked"
	vulnGapCause = "The cause is in this machine's network, its proxy or the database's server, not in this code. Do not change code to fix it."
)

// vulnerabilities runs govulncheck once for each tag set of in.Tags, merges the
// runs it can read, and judges each advisory whose level the policy counts by
// the grace clock. An advisory past grace is FAIL, with the warnings, the
// advisories with no published fix, those whose date cannot be read and the
// texts of the runs that could not run or were the gap beside it, in that
// order; else a run that could not run, or an advisory whose date cannot be
// read, is error; else a run that was the gap is the gap; else ok. A run that
// was the gap sets Gap whatever the outcome. A tool that could not be had ends
// the check with error, but for one that could not be had after a run was read:
// its lines are shown beside the advisories, which make the check fail (5, rule
// 10).
func vulnerabilities(ctx context.Context, in Input) Result {
	tool, ok := in.Ledger.Tool("govulncheck")
	if !ok {
		return Result{Outcome: Error, Note: vulnNotHad, Text: []string{"this ledger pins no govulncheck"}}
	}
	// Without a cache folder nothing is written.
	if in.Tools.Err != nil {
		return Result{
			Outcome: Error, Note: vulnNotHad,
			Text: []string{Printable("govulncheck could not be had: gofloor has no cache folder: " + in.Tools.Err.Error())},
		}
	}

	var merged vulnRun
	var runText []string // the texts of the runs that could not run or were the gap, in tag-set order
	var gaps [][]string  // each different text of a run that was the gap
	notRun := false
	read := false // whether a run was read
	for _, set := range in.Tags.Sets {
		command := "govulncheck"
		args := []string{"-format", "json", "-db", in.VulnDB, "-test"}
		if len(set) != 0 {
			tags := strings.Join(set, ",")
			command += " -tags " + tags
			args = append(args, "-tags", tags)
		}
		out, err := in.Tools.Run(ctx, in.Go, tool, append(args, "./...")...)
		if err != nil {
			if !read {
				return Result{Outcome: Error, Note: vulnNotHad, Text: GoCommandText(strings.Split(err.Error(), "\n"))}
			}
			notRun = true
			runText = append(append(runText, GoCommandText(strings.Split(err.Error(), "\n"))...),
				"The tool is in "+Printable(in.Tools.Folder(in.Go, tool))+"; removing that folder makes the next run build it again.")
			break
		}
		var text []string
		switch {
		case out.Code == 0:
			r, err := readVulnRun(out.Stdout, in.Module.GoMod.Module)
			if err == nil {
				merged.merge(r)
				read = true
				continue
			}
			text = append([]string{command + " printed what gofloor cannot read: " + err.Error()}, indented(out.Printed())...)
		// Code -1 is a file that could not start or a signal: never the gap.
		case out.Code != -1 && unreachable(out, in.VulnDB):
			text = GoCommandText(append(append([]string{"govulncheck could not reach the Go vulnerability database:"},
				indented(tools.Output{Stderr: out.Stderr}.Printed())...), vulnGapCause))
			// The same words from several tag sets are shown once.
			if !slices.ContainsFunc(gaps, func(g []string) bool { return slices.Equal(g, text) }) {
				gaps = append(gaps, text)
				runText = append(runText, text...)
			}
			continue
		default:
			text = couldNotRun(command, out).Text
		}
		notRun = true
		runText = append(append(runText, GoCommandText(text)...),
			"The tool is in "+Printable(in.Tools.Folder(in.Go, tool))+"; removing that folder makes the next run build it again.")
	}

	least := countedLevel(in.Policy.Counts)
	gomod := filepath.Join(in.Module.Dir, "go.mod")
	data, _ := os.ReadFile(gomod) // unread, it gives no line, and the require line names the file alone
	now := in.Now()
	var past, warnings, unfixed, undated []string
	failing, inside, noFixes := 0, 0, 0
	for _, a := range merged.advisories {
		// An advisory that does not count is neither printed nor counted.
		if a.level < least {
			continue
		}
		j := judge(ctx, in, now, a, merged.published[a.id])
		switch j.state {
		case pastGrace:
			failing++
			past = append(past, advisoryLines(in, gomod, data, a, j)...)
		case insideGrace:
			inside++
			warnings = append(warnings, advisoryLines(in, gomod, data, a, j)...)
		case noFix:
			noFixes++
			unfixed = append(unfixed, advisoryLines(in, gomod, data, a, j)...)
		case noDate:
			undated = append(undated, "The advisory "+Printable(a.id)+" for "+Printable(a.module)+
				" has no publication date that gofloor can read, so its grace period cannot be worked out.")
		}
	}
	res := Result{Text: slices.Concat(warnings, unfixed, undated, runText)}
	if len(gaps) != 0 {
		res.Gap = vulnGapEntry
	}
	switch {
	case failing != 0:
		res.Outcome, res.Note = Fail, vulnCountNote(failing, inside, noFixes)
		res.Groups = []Group{{Rule: "vulnerabilities", Count: failing, Lines: past}}
	case notRun:
		res.Outcome, res.Note = Error, vulnNotRun
	case len(undated) != 0:
		res.Outcome, res.Note = Error, vulnNoDate
	case len(gaps) != 0:
		res.Outcome, res.Note = Gap, vulnGapNote
	default:
		res.Outcome, res.Note = OK, vulnCountNote(0, inside, noFixes)
	}
	return res
}

// countedLevel returns the lowest level that counts under the policy's Counts
// (6.1): levelCalled for "called", levelImported for "imported", and
// levelRequired, which counts every advisory, for "required" and any other
// value.
func countedLevel(counts string) level {
	switch counts {
	case "called":
		return levelCalled
	case "imported":
		return levelImported
	}
	return levelRequired
}

// vulnCountNote returns the note of "Fixed texts": "<n> past grace", "<m> inside
// it" ("<m> inside grace" when n is 0) and "<k> with no published fix", those
// that are not 0, joined by ", ".
func vulnCountNote(n, m, k int) string {
	var parts []string
	if n != 0 {
		parts = append(parts, fmt.Sprintf("%d past grace", n))
	}
	if m != 0 && n != 0 {
		parts = append(parts, fmt.Sprintf("%d inside it", m))
	} else if m != 0 {
		parts = append(parts, fmt.Sprintf("%d inside grace", m))
	}
	if k != 0 {
		parts = append(parts, fmt.Sprintf("%d with no published fix", k))
	}
	return strings.Join(parts, ", ")
}

// advisoryLines returns the lines of advisory a judged j, which is not noDate
// ("Fixed texts", "vulnerabilities"): its first line; each call site's line
// when it is called with call sites, else the require line of gomod, whose
// text is data, for a module that is not stdlib; the clock line when there is
// one; the Fix: line when it has a fixed version. Each value of the
// repository or of govulncheck goes through Printable.
func advisoryLines(in Input, gomod string, data []byte, a advisory, j judgement) []string {
	first := Printable(a.id) + "  " + Printable(a.module) + " " + Printable(a.version)
	switch j.state {
	case pastGrace:
		first += "  FAIL  past grace since " + j.fails.Format(time.DateOnly)
	case insideGrace:
		first += "  warning  fails from " + j.fails.Format(time.DateOnly)
	default:
		first += "  no published fix"
	}
	lines := []string{first}
	switch {
	case a.level == levelCalled && len(a.calls) != 0:
		for _, c := range a.calls {
			path := relative(in.Dir, abs(in.Module.Dir, filepath.FromSlash(c.file)))
			lines = append(lines, "  Called from "+Printable(path)+":"+strconv.Itoa(c.line))
		}
	case a.module != "stdlib":
		path := Printable(relative(in.Dir, gomod))
		if n := repo.RequireLine(data, a.module); n != 0 {
			lines = append(lines, "  Required at "+path+":"+strconv.Itoa(n))
		} else {
			lines = append(lines, "  Required in "+path)
		}
	}
	if j.clock != "" {
		lines = append(lines, j.clock)
	}
	switch {
	case a.fixed == "":
	case a.module == "stdlib" && stableRelease.MatchString(a.fixed):
		lines = append(lines, "  Fix: go get toolchain@go"+Printable(a.fixed[1:]))
	case a.module == "stdlib":
		lines = append(lines, "  Fix: raise the toolchain line to a stable Go release that holds the fix (govulncheck names "+Printable(a.fixed)+")")
	default:
		lines = append(lines, "  Fix: go get "+Printable(a.module)+"@"+Printable(a.fixed))
	}
	return lines
}

// GoVulnDB is the Go vulnerability database, the address main gives every run: the one
// address for which govulncheck tells a database it could not reach from one
// that answered with an error (W17, J23).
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
// code is reached) (6.1).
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
// run is one that could not run (4.4).
func readVulnRun(stdout, checked string) (vulnRun, error) {
	r := vulnRun{published: map[string]string{}}
	dec := json.NewDecoder(strings.NewReader(stdout))
	for n := 1; ; n++ {
		key, value, err := readVulnMessage(dec)
		if errors.Is(err, errNoMessage) && n == 1 {
			return vulnRun{}, errors.New("no message")
		}
		if errors.Is(err, errNoMessage) {
			break
		}
		if err != nil {
			return vulnRun{}, fmt.Errorf("message %d: %w", n, err)
		}
		switch key {
		case "config", "SBOM", "progress":
		case "osv":
			var osv struct {
				ID        string `json:"id"`
				Published string `json:"published"`
			}
			if err := json.Unmarshal(value, &osv); err != nil {
				return vulnRun{}, fmt.Errorf("message %d: osv: %w", n, err)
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
				return vulnRun{}, fmt.Errorf("message %d: finding: %w", n, err)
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

// errNoMessage is what readVulnMessage returns when dec holds nothing but
// white space: the end of the stream, which a message's reading cannot give.
var errNoMessage = errors.New("no more messages")

// readVulnMessage reads the next value of dec, which must be an object with
// exactly one key, and returns the key and its value. err is errNoMessage when
// dec holds nothing but white space; any other error says what the value is.
func readVulnMessage(dec *json.Decoder) (key string, value json.RawMessage, err error) {
	t, err := dec.Token()
	if err == io.EOF {
		return "", nil, errNoMessage
	}
	if err != nil {
		return "", nil, fmt.Errorf("not JSON: %w", err)
	}
	if t != json.Delim('{') {
		return "", nil, errors.New("not a JSON object")
	}
	keys := 0
	for dec.More() {
		k, err := dec.Token()
		if err != nil {
			return "", nil, fmt.Errorf("not JSON: %w", err)
		}
		if err := dec.Decode(&value); err != nil {
			return "", nil, fmt.Errorf("not JSON: %w", err)
		}
		key, _ = k.(string)
		keys++
	}
	if _, err := dec.Token(); err != nil {
		return "", nil, fmt.Errorf("not JSON: %w", err)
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
// `govulncheck: fetching vulnerabilities: Get "` (W17).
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
