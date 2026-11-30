package crap

import (
	"cmp"
	"fmt"
	"go/ast"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"

	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/suppress"
)

// Place is a suppression's place as suppress.Places gives it, so that the
// check hands that list on unchanged (6.2).
type Place = suppress.Place

// Input is what the check has: the module; Files, the slash paths from the
// module's folder of the files the floor's build compiles (TagPlan.Untagged);
// the profile's path, empty when no run started; whether the host is
// linux/amd64; the folders of crap.exempt from the root module's folder; and
// where a suppression names crap (suppress.Places).
type Input struct {
	Module   *repo.Module
	Files    []string
	Profile  string
	OnTarget bool
	Exempt   []string
	Nolint   []Place
}

// Verdict is what the check prints: the refused units no suppression
// silences, with their messages; the suppressions of crap that stand at no
// judged unit of 5 branches or more; off the target, the units of 5 branches
// or more not measured there; and the counts of the line. Each list is in file,
// line, column order, and nil when it holds nothing.
type Verdict struct {
	Findings   []Finding
	Unused     []Place
	Unmeasured []Finding
	Counts     Counts
}

// Finding is one unit to print: its file, absolute; the line and column where
// it stands; and its message, one of the Fixed texts' (5.2, 5.6).
type Finding struct {
	File      string
	Line, Col int
	Message   string
}

// Counts are the units of the files Judge reads, each counted under the first
// bucket of 4.5 that applies, or as judged; a file that does not parse adds
// nothing. Judged includes the units off the target that go to Unmeasured
// (5.1).
type Counts struct {
	Judged, Exempt, Generated, LineDirective, OutsideBuild int
}

// Judge reads the Go files of a module that are not test files, and the profile
// of the measuring run, and gives what the check prints. Files names those the
// floor's build compiles. The error is one of 6.2's five; an empty Profile,
// which the check gives when it starts no run, is none.
func Judge(in Input) (Verdict, error) {
	prof, err := profileAt(in.Profile)
	if err != nil {
		return Verdict{}, err
	}
	files, err := readFiles(in.Module, func(string) bool { return true })
	if err != nil {
		return Verdict{}, err
	}
	judged, counts, err := buckets(in, files)
	if err != nil {
		return Verdict{}, err
	}
	v := Verdict{Counts: counts}
	for _, f := range judged {
		blocks, named := prof[in.Module.GoMod.Module+"/"+f.path]
		findings, unmeasured, err := gradeFile(f, blocks, named, in.OnTarget)
		if err != nil {
			return Verdict{}, err
		}
		v.Findings = append(v.Findings, findings...)
		v.Unmeasured = append(v.Unmeasured, unmeasured...)
	}
	v.Findings, v.Unused = silence(v.Findings, in.Nolint, judged)
	byPlace := func(a, b Finding) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Col, b.Col))
	}
	slices.SortFunc(v.Findings, byPlace)
	slices.SortFunc(v.Unmeasured, byPlace)
	slices.SortFunc(v.Unused, func(a, b Place) int {
		return byPlace(Finding{File: a.File, Line: a.Line, Col: a.Col}, Finding{File: b.File, Line: b.Line, Col: b.Col})
	})
	return v, nil
}

// profileAt gives the profile at name, read by readProfile, or an empty one
// when name is empty (no run started). The error is opening's as it is, or
// readProfile's after name and ": " (6.2, errors 1 and 2).
func profileAt(name string) (profile, error) {
	if name == "" {
		return profile{}, nil
	}
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	p, err := readProfile(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return p, nil
}

// judgedFile is a judged file with its units in source order.
type judgedFile struct {
	moduleFile
	units []unit
}

// buckets gives the judged files among files, with their units, and the counts
// of 4.5: each file's units go to the first bucket that applies, in the order
// exempt, generated, touched by a line directive, outside the build (not in
// in.Files), else judged. The error is the parser's for a file of in.Files
// outside every exempt folder that does not parse (6.2, error 3); any other file
// that does not parse adds nothing.
func buckets(in Input, files []moduleFile) ([]judgedFile, Counts, error) {
	// touched holds each file that holds a directive, and each path that a
	// directive's base name, or the base name of the file Go gives one of a
	// file's units (positionFiles), gives in the folder of that file.
	touched := map[string]bool{}
	unitsIn := make([][]unit, len(files))
	for i, f := range files {
		if f.file == nil {
			continue
		}
		unitsIn[i] = unitsOf(f.fset, f.file)
		names := directiveFiles(f.file, filepath.Dir(f.abs))
		if len(names) > 0 {
			touched[f.path] = true
		}
		for _, name := range append(names, positionFiles(f, unitsIn[i])...) {
			touched[path.Join(path.Dir(f.path), name)] = true
		}
	}
	build := map[string]bool{}
	for _, p := range in.Files {
		build[p] = true
	}
	var c Counts
	var judged []judgedFile
	for i, f := range files {
		units := unitsIn[i]
		switch inBuild := build[f.path]; {
		case underAny(f.fromRoot, in.Exempt):
			c.Exempt += len(units)
		case f.file == nil:
			if inBuild {
				return nil, Counts{}, f.parseErr
			}
		case ast.IsGenerated(f.file):
			c.Generated += len(units)
		case touched[f.path]:
			c.LineDirective += len(units)
		case !inBuild:
			c.OutsideBuild += len(units)
		default:
			c.Judged += len(units)
			judged = append(judged, judgedFile{f, units})
		}
	}
	return judged, c, nil
}

// gradeFile gives the findings of f, a judged file, and off the target its
// units not measured; named tells whether the profile names f, and blocks are
// f's blocks there (4.3 to 4.5; 5.2). The error is a block with a statement
// that begins in no unit (6.2, error 4), or a unit of more than one branch with
// no statement in a named file (error 5).
func gradeFile(f judgedFile, blocks []block, named, onTarget bool) (findings, unmeasured []Finding, err error) {
	stmts, ran, err := assign(f, blocks)
	if err != nil {
		return nil, nil, err
	}
	for i, u := range f.units {
		b, s, r := u.branches, stmts[i], ran[i]
		found := Finding{File: f.abs, Line: u.at.line, Col: u.at.col}
		switch {
		case named && s == 0 && b > 1:
			return nil, nil, fmt.Errorf("%s:%d:%d: %s has %d branches and no block in the profile", f.abs, u.at.line, u.at.col, u.name, b)
		case named && !refused(b, s, r), !named && b < 5:
			continue
		case !named && !onTarget:
			found.Message = fmt.Sprintf("%s has %d branches; not measured on this host", u.name, b)
			unmeasured = append(unmeasured, found)
			continue
		case b >= 30:
			found.Message = fmt.Sprintf("%s has %d branches; from 30 branches no test clears it: split it", u.name, b)
		case named:
			noun := "statements"
			if s == 1 {
				noun = "statement"
			}
			found.Message = fmt.Sprintf("%s has %d branches; tests run %d of its %d %s and must run at least %d", u.name, b, r, s, noun, needed(b, s))
		default:
			found.Message = fmt.Sprintf("%s has %d branches; no test binary wrote coverage for its file", u.name, b)
		}
		findings = append(findings, found)
	}
	return findings, unmeasured, nil
}

// assign gives, for each unit of f, the statements of the blocks whose from
// lies in its span, and those of them that ran; a block with no statement is
// passed over (V33). The error is a block with a statement whose from lies in
// no unit (6.2, error 4).
func assign(f judgedFile, blocks []block) (stmts, ran []int, err error) {
	stmts, ran = make([]int, len(f.units)), make([]int, len(f.units))
	before := func(a, b position) bool { return a.line < b.line || a.line == b.line && a.col < b.col }
	for _, b := range blocks {
		if b.stmts == 0 {
			continue
		}
		// The units are in source order and apart: the last one that begins
		// at or before the block's from is the only one that can hold it.
		i := sort.Search(len(f.units), func(i int) bool { return before(b.from, f.units[i].from) }) - 1
		if i < 0 || before(f.units[i].to, b.from) {
			return nil, nil, fmt.Errorf("%s:%d:%d: a block of the profile begins outside every function", f.abs, b.from.line, b.from.col)
		}
		stmts[i] += b.stmts
		if b.ran {
			ran[i] += b.stmts
		}
	}
	return stmts, ran, nil
}

// silence gives findings less those at the file and line of a place (5.3),
// and the places at whose file and line no judged unit of 5 branches or more
// stands, in their order.
func silence(findings []Finding, places []Place, judged []judgedFile) (kept []Finding, unused []Place) {
	type fileLine struct {
		file string
		line int
	}
	stands := map[fileLine]bool{}
	for _, f := range judged {
		for _, u := range f.units {
			if u.branches >= 5 {
				stands[fileLine{f.abs, u.at.line}] = true
			}
		}
	}
	silenced := map[fileLine]bool{}
	for _, p := range places {
		silenced[fileLine{p.File, p.Line}] = true
		if !stands[fileLine{p.File, p.Line}] {
			unused = append(unused, p)
		}
	}
	for _, f := range findings {
		if !silenced[fileLine{f.File, f.Line}] {
			kept = append(kept, f)
		}
	}
	return kept, unused
}
