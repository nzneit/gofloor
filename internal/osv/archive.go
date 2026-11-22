package osv

import "time"

// State is what one run's loading gave: Ready (records to judge), Missing (no
// archive, and the refresh did not give one: the gap), CannotOpen and
// FailsReading (the archive in the cache folder cannot be opened, or fails the
// reading: error). The zero value is none of the four, so that an Archive
// nobody filled in is not Ready.
type State int

// The values of State, from 1; 0 has no name.
const (
	Ready        State = iota + 1 // records to judge
	Missing                       // no archive, and the refresh did not give one
	CannotOpen                    // the archive in the cache folder cannot be opened
	FailsReading                  // the archive in the cache folder fails the reading
)

// Failure is a refresh that failed in this run: why; the proxy its request
// used, as scheme, host and port, "" for none or when it failed before its
// first request; and the last successful refresh that the state file records,
// zero when it records none or a time later than the run's clock. As an
// Archive's Refresh with Missing it may also say why there is no archive when
// no refresh failed: then Cause is that reason and Proxy is "".
type Failure struct {
	Cause       error
	Proxy       string
	LastSuccess time.Time
}

// Archive is one run's loading of the archive, whose records only Judge reads.
// Address is where it comes from; Path the archive file, set only when the
// cache folder is used: empty with DirErr and with a Dir that Load refuses;
// Err why it cannot be opened or read; Refresh this run's failed refresh, nil
// when none failed, and with Missing it may also say why there is no archive
// when no refresh failed; StateErr why the refresh time could not be written,
// nil when it was.
type Archive struct {
	State         State
	Address, Path string
	Err           error
	Refresh       *Failure
	StateErr      error

	records []record
}

// Dep is one module version that a module's go.mod requires or replaces it
// with, the version with its "v", as go mod edit -json gives it.
type Dep struct {
	Path, Version string
}

// Report is one record that covers a dependency: its MAL- identifier, its
// member name, whether it covers every version, and what it covers as the
// record gives it (P10). Every is true when any entry of the record for that
// path covers every version; Covers is the text of the first entry that covers.
type Report struct {
	ID, Member string
	Every      bool
	Covers     string
}

// Covered is a dependency that records cover: its index in the deps given to
// Judge, and each record that covers it, in the archive's order, once per
// record.
type Covered struct {
	Dep     int
	Reports []Report
}

// Held is a record that keeps a module from a verdict: Unreadable when gofloor
// cannot read it, which concerns every module; else it holds a value gofloor
// does not know in an entry for one of the deps' modules. Why is the "Fixed
// texts" text.
type Held struct {
	Member     string
	Unreadable bool
	Why        string
}

// Verdict is what the records say of one module: the dependencies they cover,
// in the order of deps, and the records that hold it up, in the archive's
// order.
type Verdict struct {
	Covered []Covered
	Held    []Held
}

// Judge matches deps against the records of a Ready archive; empty for
// Missing, CannotOpen and FailsReading. It panics for an Archive whose State
// was never set, which only a mistake in gofloor makes. Module paths compare
// as exact strings. A record covers a dependency when one of its entries for
// that path covers its version; it holds the module up when, for one of the
// deps, an entry of it for that path leaves the version unknown and none
// covers it.
func (a *Archive) Judge(deps []Dep) Verdict {
	var v Verdict
	switch a.State {
	case Ready:
	case Missing, CannotOpen, FailsReading:
		return v
	default:
		panic("osv: Judge on an Archive whose State was never set")
	}
	reports := make([][]Report, len(deps))
	for _, r := range a.records {
		if r.problem != "" {
			v.Held = append(v.Held, Held{Member: r.member, Unreadable: true, Why: r.problem})
			continue
		}
		held := false
		for i, d := range deps {
			report, isCovered, isUnknown, detail := judgeDep(r, d)
			if isCovered {
				reports[i] = append(reports[i], report)
			} else if isUnknown && !held {
				held = true
				v.Held = append(v.Held, Held{
					Member: r.member,
					Why:    "holds a value this gofloor version does not know for " + d.Path + ": " + detail,
				})
			}
		}
	}
	for i, rs := range reports {
		if len(rs) > 0 {
			v.Covered = append(v.Covered, Covered{Dep: i, Reports: rs})
		}
	}
	return v
}

// judgeDep evaluates the entries of r whose module is d's path, in order. The
// first that covers d's version gives the report's text, its Every is true
// when any entry for that path covers every version, and an unknown value of
// another entry is then not named (P18). Otherwise isUnknown is true when an
// entry leaves the version unknown, and detail is the first such entry's text.
// A coverage that is neither covered nor notCovered counts as unknown, so that
// one no code sets fails closed.
func judgeDep(r record, d Dep) (report Report, isCovered, isUnknown bool, detail string) {
	for _, e := range r.entries {
		if e.module != d.Path {
			continue
		}
		c, text := cover(e.ranges, e.versions, d.Version)
		switch c {
		case covered:
			_, covers := describe(e.ranges, e.versions)
			return Report{ID: r.id, Member: r.member, Every: coversEvery(r, d.Path), Covers: covers}, true, false, ""
		case notCovered:
		default:
			if !isUnknown {
				isUnknown, detail = true, text
			}
		}
	}
	return Report{}, false, isUnknown, detail
}

// coversEvery reports whether describe finds that any entry of r for path
// covers every version.
func coversEvery(r record, path string) bool {
	for _, e := range r.entries {
		if e.module == path {
			if every, _ := describe(e.ranges, e.versions); every {
				return true
			}
		}
	}
	return false
}
