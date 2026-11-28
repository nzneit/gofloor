package osv

import (
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// record is one member of the archive that matters to a run: member is its
// name in the zip. problem, when set, says why gofloor cannot read it, in the
// words of "Fixed texts", and the record concerns every module. Otherwise the
// record counts: id is its MAL- identifier, entries its Go entries.
type record struct {
	member, problem, id string
	entries             []goEntry
}

// goEntry is one entry of a record for the Go ecosystem: the module it names
// and its two fields as the record gives them, nil when absent; decoded only
// when a module of the run requires that module (6.4, Failing closed).
type goEntry struct {
	module           string
	ranges, versions json.RawMessage
}

// readRecord reads one member as 6.4 (Which records count and Failing closed),
// P6 and P13 say, in that order: valid JSON, id and aliases, whether it counts,
// withdrawn, then affected and its Go entries. False means the member is a
// record that does not count, or a withdrawn one, and is ignored whole; a
// member that is not valid JSON is a record with a problem, never ignored.
func readRecord(member string, data []byte) (record, bool) {
	unread := func(why string) (record, bool) { return record{member: member, problem: why}, true }

	// Step 1. A pointer, since null decodes into a struct with no error.
	var top *struct {
		ID        counted `json:"id"`
		Aliases   counted `json:"aliases"`
		Withdrawn counted `json:"withdrawn"`
		Affected  counted `json:"affected"`
	}
	if err := json.Unmarshal(data, &top); err != nil {
		if _, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
			return unread("is not a JSON object")
		}
		return unread("is not valid JSON")
	}
	if top == nil {
		return unread("is not a JSON object")
	}
	if why := repeated(keyed{"id", top.ID}, keyed{"aliases", top.Aliases}); why != "" {
		return unread(why)
	}

	// Step 2. Pointers, since null decodes into a string or a slice with no error.
	var id *string
	if top.ID.n == 1 {
		if json.Unmarshal(top.ID.raw, &id) != nil {
			return unread("has an id that is not a string")
		}
	}
	if id == nil {
		return unread("has no id")
	}
	var aliases *[]*string
	if top.Aliases.n == 1 && json.Unmarshal(top.Aliases.raw, &aliases) != nil {
		return unread("has aliases that are not a list of strings")
	}
	var names []string
	if aliases != nil {
		for _, a := range *aliases {
			if a == nil {
				return unread("has aliases that are not a list of strings")
			}
			names = append(names, *a)
		}
	}

	// Step 3.
	mal := ""
	for _, name := range append([]string{*id}, names...) {
		if strings.HasPrefix(name, "MAL-") {
			mal = name
			break
		}
	}
	if mal == "" {
		return record{}, false
	}
	if why := repeated(keyed{"withdrawn", top.Withdrawn}, keyed{"affected", top.Affected}); why != "" {
		return unread(why)
	}

	// Step 4. A withdrawal dated in the future counts too, so that no clock
	// enters the reading (P6). Only the exact key withdrawn is gofloor's
	// field: one that matches it in another case is read as no withdrawn, since
	// withdrawn is the one field whose presence removes a whole record.
	if top.Withdrawn.n == 1 && hasExactKey(data, "withdrawn") {
		var withdrawn *string
		if json.Unmarshal(top.Withdrawn.raw, &withdrawn) != nil {
			return unread("has a withdrawn value that is not an RFC 3339 time")
		}
		if withdrawn != nil {
			if _, err := time.Parse(time.RFC3339, *withdrawn); err != nil {
				return unread("has a withdrawn value that is not an RFC 3339 time")
			}
			return record{}, false
		}
	}

	// Step 5.
	var affected *[]json.RawMessage
	if top.Affected.n == 1 && json.Unmarshal(top.Affected.raw, &affected) != nil {
		return unread("has an affected value that is not a list")
	}
	var entries []goEntry
	if affected != nil {
		for _, raw := range *affected {
			e, isGo, why := readEntry(raw)
			if why != "" {
				return unread(why)
			}
			if isGo {
				entries = append(entries, e)
			}
		}
	}
	return record{member: member, id: mal, entries: entries}, true
}

// readEntry reads one element of affected. isGo is true for an entry of the
// exact ecosystem Go; why, when set, is the problem that makes the record one
// gofloor cannot read. An entry with no package, absent or null, names no
// ecosystem and gives neither.
func readEntry(raw json.RawMessage) (e goEntry, isGo bool, why string) {
	var entry *struct {
		Package  counted `json:"package"`
		Ranges   counted `json:"ranges"`
		Versions counted `json:"versions"`
	}
	if json.Unmarshal(raw, &entry) != nil || entry == nil {
		return goEntry{}, false, "has an affected entry that is not an object"
	}
	if why := repeated(keyed{"package", entry.Package}, keyed{"ranges", entry.Ranges}, keyed{"versions", entry.Versions}); why != "" {
		return goEntry{}, false, why
	}
	if entry.Package.n == 0 {
		return goEntry{}, false, ""
	}
	var pkg *struct {
		Ecosystem counted `json:"ecosystem"`
		Name      counted `json:"name"`
	}
	if json.Unmarshal(entry.Package.raw, &pkg) != nil {
		return goEntry{}, false, "has an affected package that is not an object"
	}
	if pkg == nil {
		return goEntry{}, false, ""
	}
	if why := repeated(keyed{"ecosystem", pkg.Ecosystem}, keyed{"name", pkg.Name}); why != "" {
		return goEntry{}, false, why
	}
	var ecosystem *string
	if pkg.Ecosystem.n == 0 || json.Unmarshal(pkg.Ecosystem.raw, &ecosystem) != nil || ecosystem == nil {
		return goEntry{}, false, "has an affected package whose ecosystem is not a string"
	}
	if *ecosystem != "Go" {
		return goEntry{}, false, ""
	}
	var name *string
	if pkg.Name.n == 0 || json.Unmarshal(pkg.Name.raw, &name) != nil || name == nil {
		return goEntry{}, false, "has a Go entry whose module name is not a string"
	}
	return goEntry{module: *name, ranges: entry.Ranges.raw, versions: entry.Versions.raw}, true, ""
}

// hasExactKey reports whether the JSON object in data holds key, as JSON
// gives it after unescaping. An object that does not decode into a map holds
// no key; readRecord calls it only on data that decoded as an object, so that
// case is not reached.
func hasExactKey(data []byte, key string) bool {
	var keys map[string]json.RawMessage
	if json.Unmarshal(data, &keys) != nil {
		return false
	}
	_, ok := keys[key]
	return ok
}

// keyed is one field of a record with its lower-case name.
type keyed struct {
	name  string
	field counted
}

// repeated returns the problem of the first of fields, in order, that more
// than one key matched (P13), or "" when none.
func repeated(fields ...keyed) string {
	for _, f := range fields {
		if f.field.n > 1 {
			return `has the key "` + f.name + `" more than once`
		}
	}
	return ""
}
