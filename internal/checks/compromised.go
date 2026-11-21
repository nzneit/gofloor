package checks

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/nzneit/gofloor/internal/osv"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/tools"
)

// Compromised is the check that no dependency is a module reported as malicious
// (6.4). FAIL stops test: StopNote "a compromised dependency". Needs neither
// packages nor dependencies; reads go.mod with go mod edit -json, and panics
// when Shared.OSV is nil, which only a mistake in gofloor makes.
var Compromised = Check{Name: "compromised", StopNote: "a compromised dependency", Run: compromised}

// goModJSON is what compromised reads of go mod edit -json's output: go1.26.0
// prints null where go1.27.3 leaves a key out, and both read as an empty list
// here (tried on go1.26.0 and go1.27.3).
type goModJSON struct {
	Go      string
	Require []requirement
	Replace []replacement
}

// requirement is one Require of go mod edit -json.
type requirement struct {
	Path, Version string
	Indirect      bool
}

// replacement is one Replace of go mod edit -json; New has no Version for a
// folder.
type replacement struct {
	Old, New struct{ Path, Version string }
}

// dependency is one module version compromised matches: the requirement it
// comes from, the replace that applies to that requirement (nil for none), and
// whether the version is that replace's right side rather than the required
// one.
type dependency struct {
	req      requirement
	rep      *replacement
	replaced bool
}

// Some texts of "Fixed texts" that hold nothing from outside gofloor: the note
// of block N, the gap's note and Gap, the note of an output gofloor cannot
// read, the note and reason of the go line, the last line of a message, the
// line that the setting was not needed, and the first lines of block W. The
// other fixed texts are literals where they are used.
const (
	refreshNote   = "the archive's refresh failed, so the copy on disk was used"
	missingNote   = "no copy of the OSV archive, and its refresh failed"
	gapText       = "gofloor has no copy of the public OSV archive, and its refresh failed, so no dependency was checked"
	cannotReadGo  = "go mod edit -json printed what gofloor cannot read"
	goLineNote    = "go.mod has no go line or one below 1.17"
	goLineReason  = " compromised reads only go.mod, which lists every dependency only from go 1.17."
	doNotRun      = "Do not run the tests or the program before that."
	unneededText  = "compromised.allow_unverified in floor.json was not needed on this run. This repository's owners can remove the whole compromised object; a reason left without a looser value is refused."
	wayOutGap     = "Until a download succeeds, this repository's owners can let this check pass"
	wayOutRecord  = "Until the archive is corrected, this repository's owners can let this check pass"
	wayOutUnknown = "Until the archive is corrected or a gofloor release reads it, this repository's owners can let this check pass"
)

// compromised reads the module's requirements with go mod edit -json, loads
// the OSV archive and judges them. The outcome is decided in this order: a
// go.mod it cannot read, no archive, an archive that cannot be opened or fails
// the reading, a covered dependency, records that hold the module up, and ok.
func compromised(ctx context.Context, in Input) Result {
	if in.OSV == nil {
		panic("checks: compromised run with no OSV loader in Shared")
	}
	out := in.Go.Plain(ctx, "mod", "edit", "-json")
	if out.Code != 0 {
		r := couldNotRun("go mod edit -json", out)
		r.Text = goCommandText(r.Text)
		return r
	}
	mod, r, ok := readGoMod(out)
	if !ok {
		return r
	}
	var deps []osv.Dep
	var from []dependency
	for _, req := range mod.Require {
		rep := applies(mod.Replace, req)
		deps, from = append(deps, osv.Dep{Path: req.Path, Version: req.Version}), append(from, dependency{req: req, rep: rep})
		if rep != nil && rep.New.Version != "" {
			deps = append(deps, osv.Dep{Path: rep.New.Path, Version: rep.New.Version})
			from = append(from, dependency{req: req, rep: rep, replaced: true})
		}
	}

	a := in.OSV.Load(ctx)
	setting, reason := in.Policy.AllowUnverified, in.Policy.Reasons["compromised"]
	switch a.State {
	case osv.Missing:
		return archiveMissing(a, setting, reason, in.FloorJSON)
	case osv.CannotOpen, osv.FailsReading:
		return archiveBroken(a)
	}
	// Judge panics for a State that is none of the four, so no other State
	// reaches ok.
	v := a.Judge(deps)
	tail := append(blockN(a), blockT(a)...)
	switch {
	case len(v.Covered) > 0:
		gomod := filepath.Join(in.Module.Dir, "go.mod")
		// A go.mod that cannot be read gives findings with no line (P8).
		data, _ := os.ReadFile(gomod)
		findings := make([]Finding, 0, len(v.Covered))
		for _, c := range v.Covered {
			findings = append(findings, failing(gomod, data, from[c.Dep], c.Reports))
		}
		note := "1 dependency reported as malicious"
		if len(findings) > 1 {
			note = fmt.Sprintf("%d dependencies reported as malicious", len(findings))
		}
		text := []string{
			"If this code already ran on a machine, the secrets that machine could reach may be exposed.",
			"Tell whoever handles security for this repository.",
		}
		if len(v.Held) > 0 {
			text = append(append(text, blockR(v.Held, a.Address)...), blockS(v.Held))
		}
		return Result{Outcome: Fail, Note: withRefresh(note, a),
			Groups: []Group{{Rule: "compromised", Count: len(findings), Findings: findings}}, Text: append(text, tail...)}
	case len(v.Held) > 0:
		note := heldNote(v.Held)
		text := append(blockR(v.Held, a.Address), blockS(v.Held))
		if setting {
			return Result{Outcome: Unverified, Note: withRefresh(note, a), Text: append(text, tail...),
				Allowed: heldEntry(v.Held, note, reason), HeldUp: true}
		}
		first := wayOutUnknown
		for _, h := range v.Held {
			if h.Unreadable {
				first = wayOutRecord
			}
		}
		text = append(text, "Every other record was read and matched; none covers a dependency of this module.")
		text = append(append(append(text, blockW(first, in.FloorJSON, false)...), blockED()...), tail...)
		return Result{Outcome: Error, Note: withRefresh(note, a), Text: text, HeldUp: true}
	}
	r = Result{Note: withRefresh("", a), Text: tail}
	if setting {
		r.Unneeded = unneededText
	}
	return r
}

// readGoMod reads go mod edit -json's output; when it cannot, or when the go
// line or a version keeps the check from running, the Result says why and ok is
// false.
func readGoMod(out tools.Output) (mod goModJSON, r Result, ok bool) {
	if err := json.Unmarshal([]byte(out.Stdout), &mod); err != nil {
		return mod, cannotRead(err.Error(), out), false
	}
	if mod.Go == "" {
		return mod, Result{Outcome: Error, Note: goLineNote, Text: []string{"go.mod has no go line." + goLineReason}}, false
	}
	major, minor, isVersion := goNumbers(mod.Go)
	if !isVersion {
		return mod, cannotRead(`the go line "`+mod.Go+`" is not a Go version`, out), false
	}
	if c := compareNumbers(major, "1"); c < 0 || c == 0 && compareNumbers(minor, "17") < 0 {
		return mod, Result{Outcome: Error, Note: goLineNote,
			Text: []string{"The go line names Go " + Printable(mod.Go) + ", below 1.17." + goLineReason}}, false
	}
	for _, req := range mod.Require {
		if !osv.ValidVersion(req.Version) {
			return mod, cannotRead("the requirement "+req.Path+` has the version "`+req.Version+`", which is not v and SemVer 2.0.0`, out), false
		}
	}
	for _, rep := range mod.Replace {
		if rep.New.Version != "" && !osv.ValidVersion(rep.New.Version) {
			return mod, cannotRead("the replacement "+rep.New.Path+` has the version "`+rep.New.Version+`", which is not v and SemVer 2.0.0`, out), false
		}
	}
	return mod, Result{}, true
}

// cannotRead is the error of a go mod edit -json output that gofloor cannot
// read for cause, followed by each line the command printed with two spaces
// before it.
func cannotRead(cause string, out tools.Output) Result {
	text := append([]string{cannotReadGo + ": " + cause}, indented(out.Printed())...)
	return Result{Outcome: Error, Note: cannotReadGo, Text: goCommandText(text)}
}

// goCommandText is text, whose lines indented by two spaces are lines the Go
// command printed, as the output may print it: in such a line each leading tab
// after the two spaces is written as two spaces, as report writes a finding's
// message lines, and every line then goes through Printable.
func goCommandText(text []string) []string {
	out := make([]string, len(text))
	for i, line := range text {
		if printed, ok := strings.CutPrefix(line, "  "); ok {
			rest := strings.TrimLeft(printed, "\t")
			line = "  " + strings.Repeat("  ", len(printed)-len(rest)) + rest
		}
		out[i] = Printable(line)
	}
	return out
}

// goNumbers returns the first two numbers of the go value v, which must begin
// with two numbers joined by a dot; what follows them is not read.
func goNumbers(v string) (major, minor string, ok bool) {
	digits := func(s string) int {
		n := 0
		for n < len(s) && s[n] >= '0' && s[n] <= '9' {
			n++
		}
		return n
	}
	i := digits(v)
	if i == 0 || i == len(v) || v[i] != '.' {
		return "", "", false
	}
	j := digits(v[i+1:])
	if j == 0 {
		return "", "", false
	}
	return v[:i], v[i+1 : i+1+j], true
}

// compareNumbers compares two strings of decimal digits as numbers, of any
// length.
func compareNumbers(a, b string) int {
	a, b = strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")
	if len(a) != len(b) {
		return len(a) - len(b)
	}
	return strings.Compare(a, b)
}

// applies returns the replace that applies to req: the first whose left side
// names req's path with its version, else the first that names the path alone
// (P14); nil when none does.
func applies(replaces []replacement, req requirement) *replacement {
	for _, version := range []string{req.Version, ""} {
		for i, rep := range replaces {
			if rep.Old.Path == req.Path && rep.Old.Version == version {
				return &replaces[i]
			}
		}
	}
	return nil
}

// failing is the finding for one covered dependency, at the line of gomod
// (whose text is data) that requires it, or that replaces it when the covered
// version is the replacement's (P8), with the message of "Fixed texts".
func failing(gomod string, data []byte, d dependency, reports []osv.Report) Finding {
	var lines []string
	var line int
	path, version := d.req.Path, d.req.Version
	if d.replaced {
		path, version = d.rep.New.Path, d.rep.New.Version
		line = repo.ReplaceLine(data, d.rep.Old.Path, d.rep.Old.Version)
		lines = append(lines, replaceText(d.rep))
	} else {
		line = repo.RequireLine(data, d.req.Path)
		first := "require " + Printable(d.req.Path) + " " + Printable(d.req.Version)
		if d.req.Indirect {
			first += " // indirect"
		}
		lines = append(lines, first)
		if d.rep != nil {
			at := ""
			if n := repo.ReplaceLine(data, d.rep.Old.Path, d.rep.Old.Version); n != 0 {
				at = fmt.Sprintf(" (line %d)", n)
			}
			lines = append(lines, "A replace line applies to it"+at+": "+replaceText(d.rep))
		}
	}

	// The reports by MAL- identifier, in the order their records come.
	var ids []string
	byID := map[string][]osv.Report{}
	every := false
	for _, r := range reports {
		if _, seen := byID[r.ID]; !seen {
			ids = append(ids, r.ID)
		}
		byID[r.ID] = append(byID[r.ID], r)
		every = every || r.Every
	}
	for _, id := range ids {
		head := Printable(id) + " reports " + Printable(path) + " " + Printable(version) + " as malicious and covers"
		rs := byID[id]
		switch {
		case len(rs) == 1 && rs[0].Every:
			lines = append(lines, head+" every version.")
		case len(rs) == 1:
			lines = append(lines, head+": "+Printable(rs[0].Covers))
		default:
			parts := make([]string, len(rs))
			for i, r := range rs {
				covers := Printable(r.Covers)
				if r.Every {
					covers = "every version"
				}
				parts[i] = covers + " (in " + Printable(r.Member) + ")"
			}
			lines = append(lines, head+": "+strings.Join(parts, "; "))
		}
	}

	switch {
	case d.replaced:
		lines = append(lines, "Change or remove this replace line.")
	case every:
		lines = append(lines, "Remove the dependency.")
	case len(ids) == 1:
		lines = append(lines, "Move to a version that the report does not cover, or remove the dependency.")
	default:
		lines = append(lines, "Move to a version that these reports do not cover, or remove the dependency.")
	}
	if !d.replaced && d.req.Indirect {
		lines = append(lines, "Another dependency needs it; go mod why -m "+Printable(d.req.Path)+" names what leads to it.")
	}
	lines = append(lines, doNotRun)
	return Finding{File: gomod, Line: line, Message: strings.Join(lines, "\n")}
}

// replaceText is the replace line rep as a message gives it, with no version
// on a side that has none.
func replaceText(rep *replacement) string {
	side := func(path, version string) string {
		if version == "" {
			return Printable(path)
		}
		return Printable(path) + " " + Printable(version)
	}
	return "replace " + side(rep.Old.Path, rep.Old.Version) + " => " + side(rep.New.Path, rep.New.Version)
}

// archiveMissing is the archive's gap (5.1), or unverified with the setting: no
// archive, and a.Refresh says why: the refresh that failed or, when none
// failed, the user's cache folder that could not be found, a cache folder that
// Load refused, or the read that found no archive.
func archiveMissing(a *osv.Archive, setting bool, reason string, floorJSON bool) Result {
	cause := Printable(a.Refresh.Cause.Error())
	text := []string{
		"gofloor has no copy of the public OSV archive, and the refresh that would download it failed.",
		"  Archive: " + Printable(a.Address),
		"  Cause: " + cause,
		"  Proxy: " + proxy(a.Refresh.Proxy),
		"The cause may be the server, or this machine's network, proxy or cache folder. Do not change code to fix it.",
	}
	if setting {
		return Result{Outcome: Unverified, Note: missingNote, Text: append(text, blockT(a)...), HeldUp: true,
			Allowed: []string{
				"gofloor has no copy of the public OSV archive, and its refresh failed: " + cause,
				"Reason: " + Printable(reason),
				"Left unchecked: every dependency of this module.",
			}}
	}
	text = append(append(append(text, blockW(wayOutGap, floorJSON, true)...), blockED()...), blockT(a)...)
	return Result{Outcome: Gap, Note: missingNote, Gap: gapText, Text: text, HeldUp: true}
}

// archiveBroken is the error of an archive in the cache folder that cannot be
// opened or fails the reading, block B, setting or not (6.4, lines 815 to
// 818). A nil a.Refresh means this run's refresh found the same file on the
// server (P19).
func archiveBroken(a *osv.Archive) Result {
	what := "cannot be opened"
	if a.State == osv.FailsReading {
		what = "fails the reading"
	}
	text := []string{
		"The OSV archive in the cache folder " + what + ": " + Printable(a.Path),
		"  Error: " + Printable(a.Err.Error()),
	}
	if a.Refresh == nil {
		text = append(text, "The refresh that this run made found the same file on the server.")
	} else {
		text = append(text, "The refresh that this run made to replace it failed:",
			"  Cause: "+Printable(a.Refresh.Cause.Error()), "  Proxy: "+proxy(a.Refresh.Proxy))
	}
	text = append(text, "Removing that file makes the next run download the archive again; if that download fails, this check reports a gap. Do not change code to fix it.")
	return Result{Outcome: Error, Note: "the OSV archive in the cache folder " + what, Text: append(text, blockT(a)...), HeldUp: true}
}

// proxy is the proxy a failed refresh used as a text prints it, "none" for
// none.
func proxy(p string) string {
	if p == "" {
		return "none"
	}
	return Printable(p)
}

// withRefresh is note with the note of block N after it, joined by "; ", when
// a is an archive in use whose refresh failed; note alone otherwise.
func withRefresh(note string, a *osv.Archive) string {
	switch {
	case a.State != osv.Ready || a.Refresh == nil:
		return note
	case note == "":
		return refreshNote
	}
	return note + "; " + refreshNote
}

// blockN is block N, for an archive in use whose refresh failed; nil
// otherwise.
func blockN(a *osv.Archive) []string {
	if a.State != osv.Ready || a.Refresh == nil {
		return nil
	}
	last := "never, as far as this cache folder records"
	if !a.Refresh.LastSuccess.IsZero() {
		last = a.Refresh.LastSuccess.UTC().Format("2006-01-02 15:04") + " UTC"
	}
	return []string{
		"The OSV archive could not be refreshed, so the copy in the cache folder was used.",
		"  Cause: " + Printable(a.Refresh.Cause.Error()),
		"  Proxy: " + proxy(a.Refresh.Proxy),
		"  Last successful refresh: " + last,
	}
}

// blockT is block T, when the refresh could not record its time (6.4, lines
// 740 to 741); nil otherwise.
func blockT(a *osv.Archive) []string {
	if a.StateErr == nil {
		return nil
	}
	return []string{"gofloor could not record this refresh: " + Printable(a.StateErr.Error()) +
		". This run's result stands; a later run may refresh again before a day has passed."}
}

// unreadable counts the held records that gofloor cannot read.
func unreadable(held []osv.Held) int {
	n := 0
	for _, h := range held {
		if h.Unreadable {
			n++
		}
	}
	return n
}

// heldNote is the summary note of records that hold the module up.
func heldNote(held []osv.Held) string {
	u, n := unreadable(held), len(held)
	switch {
	case n == 1 && u == 1:
		return "a record in the public OSV archive cannot be read"
	case n == 1:
		return "a record in the public OSV archive holds a value this gofloor version does not know"
	case u == n:
		return fmt.Sprintf("%d records in the public OSV archive cannot be read", n)
	case u == 0:
		return fmt.Sprintf("%d records in the public OSV archive hold values this gofloor version does not know", n)
	}
	return fmt.Sprintf("%d records in the public OSV archive cannot be read or hold values this gofloor version does not know", n)
}

// blockR is block R: one line per held record, then the archive's address.
func blockR(held []osv.Held, address string) []string {
	var lines []string
	for _, h := range held {
		lines = append(lines, "The record "+Printable(h.Member)+" in the public OSV archive "+Printable(h.Why)+".")
	}
	return append(lines, "  Archive: "+Printable(address))
}

// blockS is block S, the line that says whose fault the held records are.
func blockS(held []osv.Held) string {
	u, n := unreadable(held), len(held)
	switch {
	case u == n:
		return "The problem is in the archive, not in this code. Do not change code to fix it."
	case u == 0 && n == 1:
		return "The record may be valid, and this gofloor version may not read it. Do not change code to fix it."
	case u == 0:
		return "These records may be valid, and this gofloor version may not read them. Do not change code to fix it."
	}
	return "For a record that cannot be read, the problem is in the archive, not in this code; a record that holds a value this gofloor version does not know may be valid. Do not change code to fix it."
}

// blockW is block W, the setting, after its first line first: the whole
// floor.json when the root module's folder has none, the object to set when it
// has one (K6), and for the gap the line on whom the setting is meant for.
func blockW(first string, floorJSON, gap bool) []string {
	lines := []string{first}
	if floorJSON {
		lines = append(lines, "as unverified by setting this object in the floor.json in the root module's folder:",
			`  "compromised": {`, `    "allow_unverified": true,`, `    "reason": ""`, "  }")
	} else {
		lines = append(lines, "as unverified by writing this floor.json in the root module's folder:",
			"  {", `    "compromised": {`, `      "allow_unverified": true,`, `      "reason": ""`, "    }", "  }")
	}
	lines = append(lines, `Write why between the quotes of "reason"; an empty reason is refused.`)
	if gap {
		lines = append(lines, "The setting is meant for the case where the server is at fault.")
	}
	return lines
}

// blockED is block E, what the setting changes, then block D, whose decision
// it is.
func blockED() []string {
	return []string{
		"A dependency that a readable report covers still fails. The tests run with or",
		"without the setting, since only a failure of this check stops them. While the",
		"setting is on, a malicious module named in a record that cannot be read, or any",
		"malicious module while gofloor has no copy of the archive, goes unnoticed apart from",
		"a line in every run's output, and a CI run with it passes.",
		"This is a decision for this repository's owners: an author reports this output and",
		"does not edit floor.json.",
	}
}

// heldEntry is the entry under "Not verified, allowed by floor.json" for
// records that hold the module up, whose summary note is note.
func heldEntry(held []osv.Held, note, reason string) []string {
	if len(held) == 1 {
		left := "Left unchecked: whether that record covers a dependency of this module."
		if held[0].Unreadable {
			left = "Left unchecked: whether that record names a dependency of this module."
		}
		return []string{"the record " + Printable(held[0].Member) + " in the public OSV archive " + Printable(held[0].Why),
			"Reason: " + Printable(reason), left}
	}
	members := make([]string, len(held))
	for i, h := range held {
		members[i] = Printable(h.Member)
	}
	return []string{note + ": " + strings.Join(members, ", "), "Reason: " + Printable(reason),
		"Left unchecked: whether those records name or cover a dependency of this module."}
}
