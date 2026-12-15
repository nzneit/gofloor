package checks

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nzneit/gofloor/internal/programs"
	"github.com/nzneit/gofloor/internal/suppress"
	"github.com/nzneit/gofloor/internal/tools"
)

// DeadExport is the check that no exported function or method that only its
// module can call is reached by none of the module's programs, tests and
// exported API (4). A failed or not run build stops it; it repairs nothing;
// it writes only its analysis program, built in the tools' folder (6.1, 6.3).
// Every bare section number in this file is one of the dead exports design,
// docs/specs/2026-12-09-dead-exports-design.md.
var DeadExport = Check{Name: "deadexport", NeedsPackages: true, NeedsDependencies: true, After: []string{"build"}, Run: deadExport}

// deadExportNotRun is the note of a check whose analysis program could not run
// ("Fixed texts", "Errors").
const deadExportNotRun = "the analysis program could not run"

// deadExportPlace is a position in a run's document, JSON file, line, col, and
// name, which a finding has and a judged position has not.
type deadExportPlace struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Col  int    `json:"col"`
	Name string `json:"name"`
}

// deadExportDocument is one run's document (6.2), JSON judged, roots and
// findings.
type deadExportDocument struct {
	Judged   []deadExportPlace `json:"judged"`
	Roots    int               `json:"roots"`
	Findings []deadExportPlace `json:"findings"`
}

// deadExportAt is a position by the slash path of its file from the module's
// folder, its line and its column.
type deadExportAt struct {
	file      string
	line, col int
}

// deadExportLine is a line by the slash path of its file from the module's
// folder.
type deadExportLine struct {
	file string
	line int
}

// deadExportRuns is what deadExport gathers from its runs, one for each tag
// set.
type deadExportRuns struct {
	ran      []bool                           // the sets whose run was read
	judged   map[deadExportAt]bool            // over every set that ran
	reported []map[deadExportAt]bool          // by set
	found    map[deadExportAt]deadExportPlace // a document's place of each reported position
	roots    bool                             // a set that ran printed roots other than 0
	text     []string                         // the lines of each run that could not run
	outside  bool                             // a finding's file is outside the module (V9)
}

// deadExport builds the analysis program, reads the places of deadexport's
// suppressions, runs the program once for each tag set with in's RootModule
// as -root and its imported packages as -api, keeps each finding that every
// set compiling its file reported, holds the suppressions against them, and
// gives the result of 5.5, the groups deadexport and nolintlint, and the note
// of 5.1 (V5 to V7, V12, V13, V26).
func deadExport(ctx context.Context, in Input) Result {
	file, err := in.Tools.BuildEmbedded(ctx, in.Go, programs.DeadExport())
	if err != nil {
		return Result{Outcome: Error, Note: "the analysis program could not be had", Text: GoCommandText(strings.Split(err.Error(), "\n"))}
	}
	places, err := suppress.Places(in.Module, "deadexport")
	if err != nil {
		return Result{Outcome: Error, Note: "the suppressions could not be read", Text: []string{Printable(err.Error())}}
	}
	runs := deadExportRunSets(ctx, in, file)
	dead, unused := deadExportJudge(in, runs, places)
	return deadExportResult(in, runs, dead, unused)
}

// deadExportRunSets runs the program at file once for each set of in.Tags,
// whatever the others gave, and gathers what each run that could be read
// printed, and the text of each that could not (6.3, step 3).
func deadExportRunSets(ctx context.Context, in Input, file string) *deadExportRuns {
	runs := &deadExportRuns{
		ran:      make([]bool, len(in.Tags.Sets)),
		judged:   map[deadExportAt]bool{},
		reported: make([]map[deadExportAt]bool, len(in.Tags.Sets)),
		found:    map[deadExportAt]deadExportPlace{},
	}
	var api []string
	for _, p := range in.Imported[in.Module.Path] {
		api = append(api, "-api="+p)
	}
	for i, set := range in.Tags.Sets {
		command := deadExportCommand(set)
		args := append(append([]string{"-tags=" + strings.Join(set, ","), "-root=" + in.RootModule}, api...), "./...")
		out, err := in.Go.RunTool(ctx, file, args...)
		if err != nil {
			lines := strings.Split(err.Error(), "\n")
			text := append([]string{fmt.Sprintf("%s could not start or was stopped: %s", command, lines[0])}, lines[1:]...)
			runs.text = append(runs.text, GoCommandText(text)...)
			continue
		}
		doc, text, outside := readDeadExportRun(command, out, in.Module.Dir)
		if text != nil {
			runs.text = append(runs.text, GoCommandText(text)...)
			runs.outside = runs.outside || outside
			continue
		}
		runs.read(in.Module.Dir, i, doc)
	}
	return runs
}

// read keeps the document of set i's run, in the module's folder dir, whose
// files readDeadExportRun found inside dir.
func (r *deadExportRuns) read(dir string, i int, doc deadExportDocument) {
	r.ran[i] = true
	r.roots = r.roots || doc.Roots != 0
	r.reported[i] = map[deadExportAt]bool{}
	for _, p := range doc.Judged {
		r.judged[deadExportPosition(dir, p)] = true
	}
	for _, p := range doc.Findings {
		at := deadExportPosition(dir, p)
		r.reported[i][at] = true
		if _, ok := r.found[at]; !ok {
			r.found[at] = p
		}
	}
}

// deadExportPosition gives p's position by its slash path from dir, which
// readDeadExportRun found it inside.
func deadExportPosition(dir string, p deadExportPlace) deadExportAt {
	file, _ := moduleSlashPath(dir, p.File)
	return deadExportAt{file: file, line: p.Line, col: p.Col}
}

// deadExportJudge gives the kept findings that no suppression silences, and
// the suppressions of places that silence none, the latter only while the
// ledger holds the row nolintlint, each sorted (6.3, steps 4 and 5).
func deadExportJudge(in Input, runs *deadExportRuns, places []suppress.Place) (dead, unused []Finding) {
	// A finding is kept only when every set that compiles its file ran and
	// reported it (4.3).
	kept := map[deadExportLine][]Finding{}
	for at, p := range runs.found {
		if in.Tags.InEverySet(at.file, func(i int) bool { return runs.ran[i] && runs.reported[i][at] }) {
			line := deadExportLine{file: at.file, line: at.line}
			kept[line] = append(kept[line], Finding{
				File: p.File, Line: p.Line, Col: p.Col,
				Message: Printable(p.Name) + " is dead: no program, test or exported API of this module reaches it",
			})
		}
	}
	silenced := map[deadExportLine]bool{}
	_, nolintlint := in.Ledger.Row("nolintlint")
	for _, p := range places {
		file, _ := moduleSlashPath(in.Module.Dir, p.File) // Places reads the module's own files
		line := deadExportLine{file: file, line: p.Line}
		if kept[line] != nil {
			silenced[line] = true
			continue
		}
		// A suppression in a file that a set which could not run compiles is not
		// judged (5.3).
		if nolintlint && in.Tags.InEverySet(file, func(i int) bool { return runs.ran[i] }) {
			unused = append(unused, Finding{
				File: p.File, Line: p.Line, Col: p.Col,
				Message: "directive `" + Printable(p.Text) + "` is unused for linter \"deadexport\"",
			})
		}
	}
	for line, fs := range kept {
		if !silenced[line] {
			dead = append(dead, fs...)
		}
	}
	slices.SortFunc(dead, compareFindings)
	slices.SortFunc(unused, compareFindings)
	return dead, unused
}

// deadExportResult gives the result of 5.5 for runs, with dead, the kept
// findings no suppression silences, and unused, the suppressions that silence
// none (6.3, step 6): error for a finding outside the module whatever else
// stands (V9); FAIL with a group deadexport, the runs' texts beside it; error
// for a run that could not run; FAIL with a group nolintlint; else ok.
func deadExportResult(in Input, runs *deadExportRuns, dead, unused []Finding) Result {
	var groups []Group
	if dead != nil {
		groups = append(groups, Group{Rule: "deadexport", Count: len(dead), Findings: dead})
	}
	if unused != nil {
		groups = append(groups, Group{Rule: "nolintlint", Count: len(unused), Findings: unused})
	}
	noRoot := !runs.roots && !slices.Contains(runs.ran, false)
	note := deadExportNote(len(dead)+len(unused), len(runs.judged), len(in.Imported[in.Module.Path]), in.Tags.Uncompiled, noRoot)
	switch {
	case runs.outside:
		return Result{Outcome: Error, Note: deadExportNotRun, Text: runs.text}
	case dead != nil:
		return Result{Outcome: Fail, Note: note, Groups: groups, Text: runs.text}
	case runs.text != nil:
		return Result{Outcome: Error, Note: deadExportNotRun, Text: runs.text}
	case unused != nil:
		return Result{Outcome: Fail, Note: note, Groups: groups}
	}
	return Result{Outcome: OK, Note: note}
}

// deadExportNote gives the note of 5.1 ("Fixed texts", "The summary line"):
// the findings of both groups when there are some, the positions judged, the
// internal packages another module imports when there are some, and, when no
// set has a root (noRoot), that nothing this floor builds calls into the
// module, with the files not compiled for the target when there are some
// (V7, V12, V13).
func deadExportNote(findings, judged, imported, uncompiled int, noRoot bool) string {
	note := ""
	if findings != 0 {
		note = fmt.Sprintf("%d %s; ", findings, plural(findings, "finding", "findings"))
	}
	note += fmt.Sprintf("%d %s judged", judged, plural(judged, "function", "functions"))
	if imported != 0 {
		note += fmt.Sprintf(", %d %s another module imports", imported, plural(imported, "internal package", "internal packages"))
	}
	if !noRoot {
		return note
	}
	note += "; no program, test or API that this floor builds calls into this module"
	if uncompiled != 0 {
		note += fmt.Sprintf(" (%d %s not compiled for linux/amd64)", uncompiled, plural(uncompiled, "file", "files"))
	}
	return note
}

// deadExportCommand gives a run's name in the text: "deadexport", then
// " -tags=" and the set joined by commas when the set is not empty (V6).
func deadExportCommand(set []string) string {
	if len(set) == 0 {
		return "deadexport"
	}
	return "deadexport -tags=" + strings.Join(set, ",")
}

// readDeadExportRun gives the document of one run, named command in the text,
// when it exited 0 with a document V16 accepts that names no file outside the
// module's folder dir, and nil text. Else the text says why the run could not
// run: how it ended, that its output is not a document gofloor reads, or each
// file outside (V9); outside is true when a finding's file is outside dir,
// which makes the check error whatever else stands (V9).
func readDeadExportRun(command string, out tools.Output, dir string) (doc deadExportDocument, text []string, outside bool) {
	if out.Code != 0 {
		return deadExportDocument{}, couldNotRun(command, out).Text, false
	}
	doc, ok := readDeadExportDocument(out.Stdout)
	if !ok {
		return deadExportDocument{}, append([]string{command + " printed what gofloor cannot read:"}, indented(out.Printed())...), false
	}
	seen := map[string]bool{}
	var files []string
	for i, p := range slices.Concat(doc.Judged, doc.Findings) {
		if _, inside := moduleSlashPath(dir, p.File); inside {
			continue
		}
		outside = outside || i >= len(doc.Judged)
		if !seen[p.File] {
			seen[p.File] = true
			files = append(files, p.File)
		}
	}
	if files == nil {
		return doc, nil, false
	}
	slices.Sort(files)
	text = []string{command + " reported a file outside the module:"}
	for _, file := range files {
		text = append(text, "  "+file)
	}
	return deadExportDocument{}, text, outside
}

// readDeadExportDocument reads the program's standard output as V16 accepts
// it: exactly one JSON object with judged, roots and findings and no other
// field, nothing after it but white space, roots not negative, each file
// absolute, each line and col from 1, and each finding's name not empty. ok is
// false for anything else.
func readDeadExportDocument(stdout string) (doc deadExportDocument, ok bool) {
	// Pointers tell a missing field from a zero.
	var raw struct {
		Judged   *[]deadExportPlace `json:"judged"`
		Roots    *int               `json:"roots"`
		Findings *[]deadExportPlace `json:"findings"`
	}
	dec := json.NewDecoder(strings.NewReader(stdout))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&raw); err != nil {
		return deadExportDocument{}, false
	}
	if _, err := dec.Token(); err != io.EOF {
		return deadExportDocument{}, false
	}
	if raw.Judged == nil || raw.Roots == nil || raw.Findings == nil || *raw.Roots < 0 {
		return deadExportDocument{}, false
	}
	doc = deadExportDocument{Judged: *raw.Judged, Roots: *raw.Roots, Findings: *raw.Findings}
	placed := func(p deadExportPlace) bool { return filepath.IsAbs(p.File) && p.Line >= 1 && p.Col >= 1 }
	if !slices.ContainsFunc(doc.Judged, func(p deadExportPlace) bool { return !placed(p) }) &&
		!slices.ContainsFunc(doc.Findings, func(p deadExportPlace) bool { return !placed(p) || p.Name == "" }) {
		return doc, true
	}
	return deadExportDocument{}, false
}
