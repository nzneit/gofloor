// Package ledger holds the rules this gofloor version ships with: for each
// rule, its check, the tool that finds it, the defect class, the reason and the
// fix that the report prints, its tool's settings, and the fixture its proofs
// use; the tools it pins; the programs it builds from its own source; and the
// Go releases this version was proven with. A ledger is a value, never shared
// state.
package ledger

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"slices"
)

//go:embed ledger.json
var embedded []byte

// Ledger is a set of rules, the pinned tools that find them, and the Go
// releases they were proven with.
//
// SupportedGoReleases are minor lines such as "1.26", oldest first; Rows are in
// the order of the checks of section 5. Programs are the programs this version
// builds from its own source, which the table of tools does not list.
type Ledger struct {
	SupportedGoReleases []string  `json:"supported_go_releases"`
	Tools               []Tool    `json:"tools"`
	Programs            []Program `json:"programs"`
	Rows                []Row     `json:"rows"`
}

// Tool is one tool that gofloor builds with the Go command: the name rows give
// it, its module, the package go install builds, the version, and the toolchain
// the go line of its module file names, such as "go1.26.0" (9.2; W1). Name must
// be the base name of Package, which is the name of the built file.
type Tool struct {
	Name      string `json:"name"`
	Module    string `json:"module"`
	Package   string `json:"package"`
	Version   string `json:"version"`
	Toolchain string `json:"toolchain"`
}

// Program is a program gofloor builds from its own source, not a pinned tool
// (the deadexport design, 6.1): its name, the module of the library it is built
// on and the version its go.mod requires, and its go line as a toolchain such
// as "go1.26.0".
type Program struct {
	Name      string `json:"name"`
	Module    string `json:"module"`
	Version   string `json:"version"`
	Toolchain string `json:"toolchain"`
}

// Row is one rule. Tool is "go", "gofloor" or the Name of a Tool. Formatter: a
// lint rule that formats. Settings: its golangci-lint settings, as JSON.
// Silencers: regular expressions for comments other than //nolint that silence
// it (W15). Fixture is a slash path from gofloor's root; Expect, text its proof
// 1 shows. Fix is empty when the fix comes from the tool's output (9.2; 7, rule
// 5). Evidence is one row's numbers: the day of the measurement and the same
// two repositories for every row. Nil is a row that has none, which a test
// rules out (9.2).
type Row struct {
	Rule        string          `json:"rule"`
	Check       string          `json:"check"`
	Tool        string          `json:"tool"`
	DefectClass string          `json:"defect_class"`
	Reason      string          `json:"reason"`
	Fix         string          `json:"fix"`
	Formatter   bool            `json:"formatter,omitempty"`
	Settings    json.RawMessage `json:"settings,omitempty"`
	Silencers   []string        `json:"silencers,omitempty"`
	Fixture     string          `json:"fixture"`
	Expect      []string        `json:"expect"`
	Evidence    *Evidence       `json:"evidence"`
}

// Evidence holds the day, `YYYY-MM-DD`, and one entry for each repository of
// 9.1 point 4, in that order: the first adopter, then the canary (U18).
type Evidence struct {
	Date  string         `json:"date"`
	Repos []RepoEvidence `json:"repos"`
}

// RepoEvidence is one repository's cells for one row: Name as U18 says, the
// commit measured, the toolchain line written beside it; Findings and Read are
// set for a lint row, Time for a row of another check, and all three for the
// rows crap and deadexport (the crap design's 7.1; the deadexport design's
// 7.1); a cell that does not apply is nil.
type RepoEvidence struct {
	Name      string       `json:"name"`
	Commit    string       `json:"commit"`
	Toolchain string       `json:"toolchain"`
	Findings  *Measurement `json:"findings,omitempty"`
	Time      *Measurement `json:"time,omitempty"`
	Read      *ReadSample  `json:"read_sample,omitempty"`
}

// Measurement is a number, or the sentence that says why it was not measured;
// exactly one of the two is set, and a measured zero is Number with 0 (9.2). A
// time is in milliseconds.
type Measurement struct {
	Number      *int   `json:"number,omitempty"`
	NotMeasured string `json:"not_measured,omitempty"`
}

// ReadSample is how many of a row's first ten findings were read, and how many
// of them the row's fix would repair or, for the row crap, name a function
// where tests or a split are the right answer (the crap design's 7.1; V22); or
// the sentence (9.2).
type ReadSample struct {
	Read        *int   `json:"read,omitempty"`
	WouldFix    *int   `json:"would_fix,omitempty"`
	NotMeasured string `json:"not_measured,omitempty"`
}

// Embedded returns the rules this version ships with. Each call gives a new
// value, which the caller may change without affecting any other call. Panics
// if those rules do not parse, which a test rules out.
func Embedded() *Ledger {
	l, err := Parse(embedded)
	if err != nil {
		panic("ledger: the embedded ledger.json does not parse: " + err.Error())
	}
	return l
}

// Parse reads a ledger file; an unknown field, a value of the wrong type or
// text after the object is an error.
func Parse(data []byte) (*Ledger, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var l Ledger
	if err := dec.Decode(&l); err != nil {
		return nil, err
	}
	// One value alone: a tail left by a hand edit or a merge would otherwise
	// drop rows or tools in silence.
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("text after the JSON object")
	}
	return &l, nil
}

// Tool returns the tool named name; false when this ledger pins none of that
// name.
func (l *Ledger) Tool(name string) (Tool, bool) {
	for _, t := range l.Tools {
		if t.Name == name {
			return t, true
		}
	}
	return Tool{}, false
}

// Row returns the row named rule; false when this ledger has none.
func (l *Ledger) Row(rule string) (Row, bool) {
	for _, r := range l.Rows {
		if r.Rule == rule {
			return r, true
		}
	}
	return Row{}, false
}

// Without returns a copy with the row named rule removed: "switched off" of
// 9.3. The copy shares no slice or number with l: SupportedGoReleases, Tools,
// Programs, and each row's Settings, Silencers, Expect and Evidence are new
// values, so l is unchanged whatever the caller does to it.
func (l *Ledger) Without(rule string) *Ledger {
	out := &Ledger{
		SupportedGoReleases: slices.Clone(l.SupportedGoReleases),
		Tools:               slices.Clone(l.Tools),
		Programs:            slices.Clone(l.Programs),
	}
	for _, r := range l.Rows {
		if r.Rule == rule {
			continue
		}
		r.Settings = slices.Clone(r.Settings)
		r.Silencers = slices.Clone(r.Silencers)
		r.Expect = slices.Clone(r.Expect)
		r.Evidence = r.Evidence.clone()
		out.Rows = append(out.Rows, r)
	}
	return out
}

// clone returns a copy of e that shares no slice or pointer with it; a nil e
// stays nil.
func (e *Evidence) clone() *Evidence {
	if e == nil {
		return nil
	}
	out := &Evidence{Date: e.Date, Repos: make([]RepoEvidence, len(e.Repos))}
	for i, re := range e.Repos {
		out.Repos[i] = re
		out.Repos[i].Findings = re.Findings.clone()
		out.Repos[i].Time = re.Time.clone()
		out.Repos[i].Read = re.Read.clone()
	}
	return out
}

// clone returns a copy of m whose number, when set, is a new number.
func (m *Measurement) clone() *Measurement {
	if m == nil {
		return nil
	}
	return &Measurement{Number: cloneInt(m.Number), NotMeasured: m.NotMeasured}
}

// clone returns a copy of r whose two numbers, when set, are new numbers.
func (r *ReadSample) clone() *ReadSample {
	if r == nil {
		return nil
	}
	return &ReadSample{Read: cloneInt(r.Read), WouldFix: cloneInt(r.WouldFix), NotMeasured: r.NotMeasured}
}

// cloneInt returns a copy of the number p points to; nil stays nil.
func cloneInt(p *int) *int {
	if p == nil {
		return nil
	}
	n := *p
	return &n
}

// HasCheck reports whether at least one row belongs to the check named check.
func (l *Ledger) HasCheck(check string) bool {
	for _, r := range l.Rows {
		if r.Check == check {
			return true
		}
	}
	return false
}
