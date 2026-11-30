package osv

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
)

// coverage is what one Go entry says of one version: notCovered, covered, or
// unknown when a value that decides it is one gofloor does not know (6.4,
// Failing closed).
type coverage int

// unknown is the zero coverage, so that a coverage never set fails closed.
const (
	unknown    coverage = iota // a value that decides it is one gofloor does not know
	notCovered                 // the entry does not cover the version
	covered                    // a range or a listed version covers the version
)

// The texts of the unknown values that are not built from a value (Fixed texts).
const (
	neitherText         = "an entry with neither ranges nor versions"
	versionsListText    = "versions that cannot be decoded"
	listedNotStringText = "a listed version that is not a string"
	rangesListText      = "ranges that cannot be decoded"
	rangeText           = "a range that cannot be decoded"
	eventText           = "an event that is not exactly one of introduced, fixed, last_affected or limit"
	noIntroducedText    = "a range with no introduced event"
	fixedAndLastText    = "a range with both fixed and last_affected events"
	tieText             = "a range with events of two kinds at one version"
)

// versionText names a version that does not parse as SemVer 2.0.0.
func versionText(s string) string {
	return `the version "` + s + `", which is not SemVer 2.0.0`
}

// cover reports whether the entry with these raw fields covers gomod, a go.mod
// version with its "v"; nil means the field is absent. A range or list value
// that covers wins over an unknown value elsewhere in the entry. With unknown,
// the string names the first value gofloor does not know (Fixed texts); else it
// is empty.
func cover(ranges, versions json.RawMessage, gomod string) (coverage, string) {
	rest, ok := strings.CutPrefix(gomod, "v")
	var want version
	if ok {
		want, ok = parseVersion(rest)
	}
	if !ok {
		return unknown, `the required version "` + gomod + `", which is not v and SemVer 2.0.0`
	}

	rangeList, rangesOK := decodeList(ranges)
	versionList, versionsOK := decodeList(versions)
	if rangesOK && len(rangeList) == 0 && versionsOK && len(versionList) == 0 {
		return unknown, neitherText
	}

	// Whether a value was unknown is a flag of its own, so that an unknown
	// value with an empty text still gives unknown. Every text that reaches
	// note is non-empty today, so no test tells this from the text as the flag.
	isUnknown, why := false, ""
	note := func(text string) {
		if !isUnknown {
			isUnknown, why = true, text
		}
	}
	if !versionsOK {
		note(versionsListText)
	}
	for _, raw := range versionList {
		var s *string
		if json.Unmarshal(raw, &s) != nil || s == nil {
			note(listedNotStringText)
			continue
		}
		v, ok := parseVersion(*s)
		if !ok {
			note(versionText(*s))
			continue
		}
		if compareVersions(v, want) == 0 {
			return covered, ""
		}
	}
	if !rangesOK {
		note(rangesListText)
	}
	for _, raw := range rangeList {
		switch c, text := coverRange(raw, want); c {
		case covered:
			return covered, ""
		case unknown:
			note(text)
		case notCovered:
			// Nothing: the range does not cover the version, so the next one is
			// tried, as the code does for every range that does not.
		}
	}
	if isUnknown {
		return unknown, why
	}
	return notCovered, ""
}

// decodeList decodes field as a JSON list of raw values; an absent field and
// null give an empty list. ok is false when field is not a list.
func decodeList(field json.RawMessage) (list []json.RawMessage, ok bool) {
	if len(field) == 0 {
		return nil, true
	}
	if json.Unmarshal(field, &list) != nil {
		return nil, false
	}
	return list, true
}

// decodeRange reads one element of ranges: its type and its events as raw
// values. ok is false when the element is null or not an object, when no key
// or more than one matches type or events (P13), when type is null or not a
// string, or when events is null or not a list.
func decodeRange(raw json.RawMessage) (typ string, events []json.RawMessage, ok bool) {
	var fields *struct {
		Type   counted `json:"type"`
		Events counted `json:"events"`
	}
	if json.Unmarshal(raw, &fields) != nil || fields == nil || fields.Type.n != 1 || fields.Events.n != 1 {
		return "", nil, false
	}
	// Pointers, since null decodes into a string or a slice with no error.
	var t *string
	var list *[]json.RawMessage
	if json.Unmarshal(fields.Type.raw, &t) != nil || t == nil ||
		json.Unmarshal(fields.Events.raw, &list) != nil || list == nil {
		return "", nil, false
	}
	return *t, *list, true
}

// eventPair is one key of an event object with its value.
type eventPair struct{ kind, value string }

// decodeEvent reads one event object key by key, so that a key given twice
// gives two pairs, where a map would keep the last. ok is false when raw is
// null or not an object, or when a value is not a JSON string; {} gives no
// pair.
func decodeEvent(raw json.RawMessage) ([]eventPair, bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil, false
	}
	var pairs []eventPair
	for dec.More() {
		k, err := dec.Token()
		if err != nil {
			return nil, false
		}
		v, err := dec.Token()
		if err != nil {
			return nil, false
		}
		kind, isKey := k.(string)
		value, isString := v.(string)
		if !isKey || !isString {
			return nil, false
		}
		pairs = append(pairs, eventPair{kind, value})
	}
	if t, err := dec.Token(); err != nil || t != json.Delim('}') {
		return nil, false
	}
	return pairs, true
}

// event is one introduced, fixed, last_affected or limit event of a range.
type event struct {
	kind string
	// zero marks introduced "0", which sorts before every version; star marks
	// a limit that contains "*", which is infinity. Neither has a v.
	zero, star bool
	v          version
}

// coverRange reports whether one element of ranges covers want, as the OSV
// schema's pseudo-code evaluates it (section 16), and with unknown the text of
// the first value of the range that gofloor does not know.
func coverRange(raw json.RawMessage, want version) (coverage, string) {
	events, limits, text, ok := rangeEvents(raw)
	if !ok {
		return unknown, text
	}
	if text, ok = kindsText(events); !ok {
		return unknown, text
	}
	if sortEvents(events) {
		return unknown, tieText
	}
	return evaluateRange(events, limits, want), ""
}

// rangeEvents reads one element of ranges into its introduced, fixed and
// last_affected events and, apart, its limit events, each in the record's
// order. ok is false when the element, its type, an event or a version is one
// gofloor does not know; text then names the first such value (Fixed texts).
func rangeEvents(raw json.RawMessage) (events, limits []event, text string, ok bool) {
	typ, rawEvents, ok := decodeRange(raw)
	if !ok {
		return nil, nil, rangeText, false
	}
	pairs := make([][]eventPair, len(rawEvents))
	for i, rawEvent := range rawEvents {
		if pairs[i], ok = decodeEvent(rawEvent); !ok {
			return nil, nil, rangeText, false
		}
	}

	if typ != "SEMVER" && typ != "ECOSYSTEM" {
		return nil, nil, `a range of type "` + typ + `"`, false
	}
	for _, p := range pairs {
		if len(p) != 1 {
			return nil, nil, eventText, false
		}
		kind, value := p[0].kind, p[0].value
		e := event{kind: kind}
		switch kind {
		case "introduced":
			e.zero = value == "0"
		case "fixed", "last_affected":
			// Nothing to mark: the value is a version, read below.
		case "limit":
			e.star = strings.Contains(value, "*")
		default:
			return nil, nil, eventText, false
		}
		if !e.zero && !e.star {
			v, ok := parseVersion(value)
			if !ok {
				return nil, nil, versionText(value), false
			}
			e.v = v
		}
		if kind == "limit" {
			limits = append(limits, e)
		} else {
			events = append(events, e)
		}
	}
	return events, limits, "", true
}

// kindsText reports whether the kinds of a range's events are ones the OSV
// schema allows together: at least one introduced event, and not both fixed and
// last_affected events. When they are not, ok is false and text names why.
func kindsText(events []event) (text string, ok bool) {
	var hasIntroduced, hasFixed, hasLast bool
	for _, e := range events {
		switch e.kind {
		case "introduced":
			hasIntroduced = true
		case "fixed":
			hasFixed = true
		case "last_affected":
			hasLast = true
		}
	}
	if !hasIntroduced {
		return noIntroducedText, false
	}
	if hasFixed && hasLast {
		return fixedAndLastText, false
	}
	return "", true
}

// sortEvents sorts a range's events in place by version, introduced "0" first
// and events at one version in the record's order. tie is true when two events
// of different kinds stand at one version, which the schema leaves undefined.
func sortEvents(events []event) (tie bool) {
	slices.SortStableFunc(events, func(a, b event) int {
		switch {
		case a.zero && b.zero:
			return 0
		case a.zero:
			return -1
		case b.zero:
			return 1
		}
		return compareVersions(a.v, b.v)
	})
	for i := 1; i < len(events); i++ {
		a, b := events[i-1], events[i]
		if !a.zero && !b.zero && a.kind != b.kind && compareVersions(a.v, b.v) == 0 {
			return true
		}
	}
	return false
}

// evaluateRange reports whether a range whose events are sorted and checked
// covers want: notCovered when the range has limits and none lies above want,
// else as the events, walked in order, leave want affected or not.
func evaluateRange(events, limits []event, want version) coverage {
	if len(limits) > 0 && !slices.ContainsFunc(limits, func(l event) bool {
		return l.star || compareVersions(want, l.v) < 0
	}) {
		return notCovered
	}

	affected := false
	for _, e := range events {
		switch e.kind {
		case "introduced":
			if e.zero || compareVersions(want, e.v) >= 0 {
				affected = true
			}
		case "fixed":
			if compareVersions(want, e.v) >= 0 {
				affected = false
			}
		case "last_affected":
			if compareVersions(want, e.v) > 0 {
				affected = false
			}
		}
	}
	if affected {
		return covered
	}
	return notCovered
}

// describe gives what the entry covers, as a message prints it (P10): every is
// true when one range covers every version; text gives the ranges' events and
// the listed versions as the record gives them, leaving out what cannot be
// decoded.
func describe(ranges, versions json.RawMessage) (every bool, text string) {
	var parts []string
	var rangeList []json.RawMessage
	if len(ranges) > 0 && json.Unmarshal(ranges, &rangeList) != nil {
		rangeList = nil
	}
	for _, raw := range rangeList {
		typ, rawEvents, ok := decodeRange(raw)
		if !ok {
			continue
		}
		var words []string
		whole := true // each event is one of the four kinds with a string value
		var zero, fixedOrLast, limited, star bool
		for _, rawEvent := range rawEvents {
			p, ok := decodeEvent(rawEvent)
			if !ok || len(p) != 1 {
				whole = false
				continue
			}
			kind, value := p[0].kind, p[0].value
			words = append(words, kind+" "+value)
			switch kind {
			case "introduced":
				zero = zero || value == "0"
			case "fixed", "last_affected":
				fixedOrLast = true
			case "limit":
				limited = true
				star = star || strings.Contains(value, "*")
			default:
				whole = false
			}
		}
		if (typ == "SEMVER" || typ == "ECOSYSTEM") && whole && zero && !fixedOrLast && (!limited || star) {
			every = true
		}
		if len(words) > 0 {
			parts = append(parts, strings.Join(words, ", "))
		}
	}

	var listed []string
	var versionList []json.RawMessage
	if len(versions) > 0 && json.Unmarshal(versions, &versionList) != nil {
		versionList = nil
	}
	for _, raw := range versionList {
		var s *string
		if json.Unmarshal(raw, &s) == nil && s != nil {
			listed = append(listed, *s)
		}
	}
	if len(listed) > 0 {
		parts = append(parts, "versions "+strings.Join(listed, ", "))
	}
	return every, strings.Join(parts, "; ")
}
