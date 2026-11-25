// Package ledger holds the rules this gofloor version ships with: for each
// rule, its check, the tool that finds it, the defect class, the reason and the
// fix that the report prints, its tool's settings, and the fixture its proofs
// use; the tools it pins; and the Go releases this version was proven with. A
// ledger is a value, never shared state.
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
// the order of the checks of section 5.
type Ledger struct {
	SupportedGoReleases []string `json:"supported_go_releases"`
	Tools               []Tool   `json:"tools"`
	Rows                []Row    `json:"rows"`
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

// Row is one rule. Tool is "go", "gofloor" or the Name of a Tool. Formatter: a
// lint rule that formats. Settings: its golangci-lint settings, as JSON.
// Silencers: regular expressions for comments other than //nolint that silence
// it (W15). Fixture is a slash path from gofloor's root; Expect, text its proof
// 1 shows. Fix is empty when the fix comes from the tool's output (9.2; 7, rule
// 5).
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
// 9.3. The copy shares no slice with l: SupportedGoReleases, Tools, and each
// row's Settings, Silencers and Expect are new slices, so l is unchanged
// whatever the caller does to it.
func (l *Ledger) Without(rule string) *Ledger {
	out := &Ledger{
		SupportedGoReleases: slices.Clone(l.SupportedGoReleases),
		Tools:               slices.Clone(l.Tools),
	}
	for _, r := range l.Rows {
		if r.Rule == rule {
			continue
		}
		r.Settings = slices.Clone(r.Settings)
		r.Silencers = slices.Clone(r.Silencers)
		r.Expect = slices.Clone(r.Expect)
		out.Rows = append(out.Rows, r)
	}
	return out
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
