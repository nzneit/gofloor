// Package settings holds the policy one run applies: a profile of section 6.1
// and the overrides that the root module's floor.json writes, checked by the
// rules of 6.3. It knows every key the file may hold.
package settings

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Policy is the policy of one run, from a profile and its overrides. Profile is
// "standard" or "strict"; GraceDays the grace period in days, 0 for none;
// Counts "called", "imported" or "required"; AllowUnverified whether
// compromised may be unverified (6.3), false in both profiles. CrapExempt: the
// folders of crap.exempt, each a slash path from the root module's folder, in
// the file's order; nil when there is none. Its reason is Reasons["crap"]
// (the crap design's 5.4). Reasons maps an object name such as "compromised"
// to the reason for its looser values.
type Policy struct {
	Profile         string
	GraceDays       int
	Counts          string
	AllowUnverified bool
	CrapExempt      []string
	Reasons         map[string]string
}

// countsOrder holds the values of Counts from the loosest to the tightest (6.1).
var countsOrder = []string{"called", "imported", "required"}

// ForProfile returns the values of the named profile with no overrides:
// standard is 14 days and "called", strict is 0 days and "required" (6.1).
// False for any other name.
func ForProfile(name string) (Policy, bool) {
	switch name {
	case "standard":
		return Policy{Profile: "standard", GraceDays: 14, Counts: "called"}, true
	case "strict":
		return Policy{Profile: "strict", GraceDays: 0, Counts: "required"}, true
	}
	return Policy{}, false
}

// object is one object that floor.json may hold. keys are its keys other than
// "reason", which every object has. apply sets the policy's fields from the
// object's values, judged against base, the profile's own values, and returns
// one phrase for each value looser than base, in the order of keys.
type object struct {
	name  string
	keys  []string
	apply func(p *Policy, base Policy, values map[string]json.RawMessage) (looser []string, err error)
}

// objects is every object floor.json may hold, in the order they are applied.
var objects = []object{
	{name: "vulnerabilities", keys: []string{"grace_days", "counts"}, apply: applyVulnerabilities},
	{name: "compromised", keys: []string{"allow_unverified"}, apply: applyCompromised},
	{name: "crap", keys: []string{"exempt"}, apply: applyCrap},
}

func applyVulnerabilities(p *Policy, base Policy, values map[string]json.RawMessage) ([]string, error) {
	var looser []string
	if raw, ok := values["grace_days"]; ok {
		n, err := strconv.Atoi(string(raw))
		if len(raw) == 0 || raw[0] < '0' || raw[0] > '9' || err != nil {
			return nil, refuse("vulnerabilities.grace_days must be a whole number from 0")
		}
		p.GraceDays = n
		if n > base.GraceDays {
			looser = append(looser, fmt.Sprintf("grace_days %d is looser than the %s profile's %d", n, base.Profile, base.GraceDays))
		}
	}
	if raw, ok := values["counts"]; ok {
		var s string
		if json.Unmarshal(raw, &s) != nil || !slices.Contains(countsOrder, s) {
			return nil, refuse(`vulnerabilities.counts must be "called", "imported" or "required"`)
		}
		p.Counts = s
		if slices.Index(countsOrder, s) < slices.Index(countsOrder, base.Counts) {
			looser = append(looser, fmt.Sprintf("counts %q is looser than the %s profile's %q", s, base.Profile, base.Counts))
		}
	}
	return looser, nil
}

func applyCompromised(p *Policy, base Policy, values map[string]json.RawMessage) ([]string, error) {
	raw, ok := values["allow_unverified"]
	if !ok {
		return nil, nil
	}
	switch string(raw) {
	case "true":
		p.AllowUnverified = true
		return []string{fmt.Sprintf("allow_unverified true is looser than the %s profile's false", base.Profile)}, nil
	case "false":
		p.AllowUnverified = false
		return nil, nil
	}
	return nil, refuse("compromised.allow_unverified must be true or false")
}

func applyCrap(p *Policy, base Policy, values map[string]json.RawMessage) ([]string, error) {
	raw, ok := values["exempt"]
	if !ok {
		return nil, nil
	}
	// A list of any values, so that null in the list is refused as a value
	// that is not a string, where a list of strings would read it as "".
	var list []any
	if json.Unmarshal(raw, &list) != nil {
		return nil, refuse("crap.exempt must be a list of strings")
	}
	exempt := make([]string, len(list))
	for i, v := range list {
		s, ok := v.(string)
		if !ok {
			return nil, refuse("crap.exempt must be a list of strings")
		}
		exempt[i] = s
	}
	for i, e := range exempt {
		if path.Clean(e) != e || e == "." || strings.HasPrefix(e, "/") || strings.Contains(e, `\`) || slices.Contains(strings.Split(e, "/"), "..") {
			return nil, refuse(`crap.exempt entry %q must be a folder's path from the root module's folder, written with slashes as path.Clean leaves it, not ".", with no ".." and no backslash`, e)
		}
		for _, f := range exempt[:i] {
			switch {
			case e == f:
				return nil, refuse("crap.exempt entry %q is listed twice", e)
			case strings.HasPrefix(e, f+"/"):
				return nil, refuse("crap.exempt entry %q lies inside the entry %q", e, f)
			case strings.HasPrefix(f, e+"/"):
				return nil, refuse("crap.exempt entry %q lies inside the entry %q", f, e)
			}
		}
	}
	if len(exempt) == 0 {
		return nil, nil
	}
	p.CrapExempt = exempt
	folders := "folders"
	if len(exempt) == 1 {
		folders = "folder"
	}
	return []string{fmt.Sprintf("exempt names %d %s, where the %s profile names none", len(exempt), folders, base.Profile)}, nil
}

// Parse returns the policy that the content of a floor.json gives. It reads the
// object crap, with the keys exempt and reason: exempt is a list of entries in
// the form of the crap design's 5.4, none twice and none inside another, and an
// entry needs the reason; each refusal is a message of V15. Every error message
// begins "floor.json: " and names the key at fault, or says what is wrong where
// no key is at fault (not valid JSON, not one object, text after it).
func Parse(data []byte) (Policy, error) {
	topKeys := []string{"profile"}
	for _, o := range objects {
		topKeys = append(topKeys, o.name)
	}
	top, err := readObject(data, "", topKeys, "the file must hold one JSON object")
	if err != nil {
		return Policy{}, err
	}

	profile := "standard"
	if raw, ok := top["profile"]; ok {
		if json.Unmarshal(raw, &profile) != nil {
			profile = ""
		}
	}
	base, ok := ForProfile(profile)
	if !ok {
		return Policy{}, refuse(`profile must be "standard" or "strict"`)
	}

	p := base
	for _, o := range objects {
		raw, ok := top[o.name]
		if !ok {
			continue
		}
		values, err := readObject(raw, o.name, append(slices.Clone(o.keys), "reason"), o.name+" must be an object")
		if err != nil {
			return Policy{}, err
		}
		looser, err := o.apply(&p, base, values)
		if err != nil {
			return Policy{}, err
		}
		rawReason, hasReason := values["reason"]
		var reason string
		if hasReason && json.Unmarshal(rawReason, &reason) != nil {
			return Policy{}, refuse("%s.reason must be a string", o.name)
		}
		switch {
		case len(looser) > 0 && !Visible(reason):
			return Policy{}, refuse("%s.reason is required, because %s", o.name, strings.Join(looser, " and "))
		case len(looser) == 0 && hasReason:
			return Policy{}, refuse("%s.reason is set, but no value in %s is looser than the %s profile", o.name, o.name, base.Profile)
		case len(looser) > 0:
			if p.Reasons == nil {
				p.Reasons = map[string]string{}
			}
			p.Reasons[o.name] = reason
		}
	}
	return p, nil
}

// Visible reports whether reason holds a character one can see: a letter, a
// number, a punctuation mark or a symbol that is not one of five characters
// that print blank (the Hangul fillers and the Braille blank). Spaces, format
// characters such as a zero-width space, and marks alone do not count, since a
// reason made only of them reads as "reason": "" in a diff. The five are not
// every character that prints blank: U+1D159, a symbol that usually prints
// blank, is still accepted alone.
func Visible(reason string) bool {
	return strings.ContainsFunc(reason, func(r rune) bool {
		switch r {
		case '\u115f', '\u1160', '\u3164', '\uffa0', '\u2800':
			return false
		}
		return unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsPunct(r) || unicode.IsSymbol(r)
	})
}

// readObject reads data as exactly one JSON object whose keys are among keys,
// none repeated and none null, and returns each key's raw value. path is the
// object's name, empty for the file itself, and is written before each key in
// a message; notObject is the message for a value that is not an object.
func readObject(data []byte, path string, keys []string, notObject string) (map[string]json.RawMessage, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	tok, err := dec.Token()
	if err != nil {
		return nil, notValid(err)
	}
	if tok != json.Delim('{') {
		return nil, refuse("%s", notObject)
	}
	values := map[string]json.RawMessage{}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, notValid(err)
		}
		key, ok := tok.(string) // inside an object the decoder gives only string keys
		if !ok {
			return nil, notValid(errors.New("an object key that is not a string"))
		}
		name := key
		if path != "" {
			name = path + "." + key
		}
		if !slices.Contains(keys, key) {
			return nil, refuse("unknown key %q", name)
		}
		if _, ok := values[key]; ok {
			return nil, refuse("key %q appears twice", name)
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, notValid(err)
		}
		if bytes.Equal(raw, []byte("null")) {
			return nil, refuse("%s must not be null", name)
		}
		values[key] = raw
	}
	if _, err := dec.Token(); err != nil {
		return nil, notValid(err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, refuse("text after the JSON object")
	}
	return values, nil
}

// notValid is the refusal for content the JSON decoder cannot read. The end
// of the content where a value is still due is reported as an unexpected end.
func notValid(err error) error {
	if errors.Is(err, io.EOF) {
		err = io.ErrUnexpectedEOF
	}
	return refuse("not valid JSON: %v", err)
}

// CheckExempt returns nil when each entry of p.CrapExempt has, among files, one
// at some depth below it whose base name does not end in _test.go; files are
// the slash paths, from the root module's folder, of the Go files the search
// found that the Go command may build. Else V15's error for the first entry
// with no such file.
func CheckExempt(p Policy, files []string) error {
	for _, e := range p.CrapExempt {
		if !slices.ContainsFunc(files, func(f string) bool {
			return strings.HasPrefix(f, e+"/") && !strings.HasSuffix(f, "_test.go")
		}) {
			return refuse("crap.exempt entry %q names no folder that holds a Go file that is not a test file", e)
		}
	}
	return nil
}

func refuse(format string, args ...any) error {
	return fmt.Errorf("floor.json: "+format, args...)
}

// Load returns the policy for the module whose folder is dir:
// ForProfile("standard") when dir holds no floor.json, else Parse of its
// content. A floor.json that cannot be read is an error, and so is one that is
// there and is not a regular file, as a link to a missing file is: reading a
// named pipe would never return (7, rule 7).
func Load(dir string) (Policy, error) {
	path := filepath.Join(dir, "floor.json")
	fi, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		// A link to a missing file is a floor.json that cannot be read, not
		// an absent one: only an absent entry gives the standard profile.
		if _, lerr := os.Lstat(path); errors.Is(lerr, fs.ErrNotExist) {
			p, _ := ForProfile("standard")
			return p, nil
		}
	}
	if err == nil && !fi.Mode().IsRegular() {
		return Policy{}, fmt.Errorf("floor.json: cannot read: %s: not a regular file", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Policy{}, fmt.Errorf("floor.json: cannot read: %w", err)
	}
	return Parse(data)
}
