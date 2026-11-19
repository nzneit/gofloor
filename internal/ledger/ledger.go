// Package ledger holds the rules this gofloor version ships with: for each
// rule, its check, the tool that finds it, the defect class, the reason and the
// fix that the report prints, and the fixture its proofs use; and the Go
// releases this version was proven with. A ledger is a value, never shared
// state.
package ledger

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"slices"
)

//go:embed ledger.json
var embedded []byte

// Ledger is a set of rules and the Go releases they were proven with.
//
// SupportedGoReleases are minor lines such as "1.26", oldest first. Rows are in
// the order of the checks of section 5.
type Ledger struct {
	SupportedGoReleases []string `json:"supported_go_releases"`
	Rows                []Row    `json:"rows"`
}

// Row is one rule. Tool is "go" for the Go command; Version and Toolchain stay
// empty for it (9.2). Fix is empty when the fix comes from the tool's output.
// Fixture is a slash path from gofloor's module root; Expect is text its proof
// 1 output must contain.
type Row struct {
	Rule        string   `json:"rule"`
	Check       string   `json:"check"`
	Tool        string   `json:"tool"`
	Version     string   `json:"version,omitempty"`
	Toolchain   string   `json:"toolchain,omitempty"`
	DefectClass string   `json:"defect_class"`
	Reason      string   `json:"reason"`
	Fix         string   `json:"fix"`
	Fixture     string   `json:"fixture"`
	Expect      []string `json:"expect"`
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

// Parse reads a ledger file; an unknown field or a value of the wrong type is
// an error.
func Parse(data []byte) (*Ledger, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var l Ledger
	if err := dec.Decode(&l); err != nil {
		return nil, err
	}
	return &l, nil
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
// 9.3. l is unchanged.
func (l *Ledger) Without(rule string) *Ledger {
	out := &Ledger{SupportedGoReleases: slices.Clone(l.SupportedGoReleases)}
	for _, r := range l.Rows {
		if r.Rule == rule {
			continue
		}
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
