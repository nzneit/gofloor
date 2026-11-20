package osv

import (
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

	why := ""
	note := func(text string) {
		if why == "" {
			why = text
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
		}
	}
	if why != "" {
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
	// Pointers, since null decodes into a struct, a string or a map with no
	// error: a nil one is a value that is absent or null, which this range
	// cannot be read with.
	var r *struct {
		Type   *string
		Events *[]map[string]*string
	}
	if json.Unmarshal(raw, &r) != nil || r == nil || r.Type == nil || r.Events == nil {
		return unknown, rangeText
	}
	for _, m := range *r.Events {
		if m == nil {
			return unknown, rangeText
		}
		for _, value := range m {
			if value == nil {
				return unknown, rangeText
			}
		}
	}

	if t := *r.Type; t != "SEMVER" && t != "ECOSYSTEM" {
		return unknown, `a range of type "` + t + `"`
	}
	var events, limits []event
	var hasIntroduced, hasFixed, hasLast bool
	for _, m := range *r.Events {
		if len(m) != 1 {
			return unknown, eventText
		}
		for kind, value := range m {
			e := event{kind: kind}
			switch kind {
			case "introduced":
				hasIntroduced = true
				e.zero = *value == "0"
			case "fixed":
				hasFixed = true
			case "last_affected":
				hasLast = true
			case "limit":
				e.star = strings.Contains(*value, "*")
			default:
				return unknown, eventText
			}
			if !e.zero && !e.star {
				v, ok := parseVersion(*value)
				if !ok {
					return unknown, versionText(*value)
				}
				e.v = v
			}
			if kind == "limit" {
				limits = append(limits, e)
			} else {
				events = append(events, e)
			}
		}
	}
	if !hasIntroduced {
		return unknown, noIntroducedText
	}
	if hasFixed && hasLast {
		return unknown, fixedAndLastText
	}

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
			return unknown, tieText
		}
	}

	if len(limits) > 0 && !slices.ContainsFunc(limits, func(l event) bool {
		return l.star || compareVersions(want, l.v) < 0
	}) {
		return notCovered, ""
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
		return covered, ""
	}
	return notCovered, ""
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
		var r struct {
			Type   string
			Events []json.RawMessage
		}
		if json.Unmarshal(raw, &r) != nil {
			continue
		}
		var words []string
		whole := true // each event is one of the four kinds with a string value
		var zero, fixedOrLast, limited, star bool
		for _, rawEvent := range r.Events {
			var m map[string]*string
			if json.Unmarshal(rawEvent, &m) != nil || len(m) != 1 {
				whole = false
				continue
			}
			for kind, value := range m {
				if value == nil {
					whole = false
					continue
				}
				words = append(words, kind+" "+*value)
				switch kind {
				case "introduced":
					zero = zero || *value == "0"
				case "fixed", "last_affected":
					fixedOrLast = true
				case "limit":
					limited = true
					star = star || strings.Contains(*value, "*")
				default:
					whole = false
				}
			}
		}
		if (r.Type == "SEMVER" || r.Type == "ECOSYSTEM") && whole && zero && !fixedOrLast && (!limited || star) {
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
