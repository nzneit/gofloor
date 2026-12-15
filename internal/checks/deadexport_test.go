package checks_test

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/programs"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/runner"
	"github.com/nzneit/gofloor/internal/suppress"
	"github.com/nzneit/gofloor/internal/tools"
)

// dxInput is input, with the embedded ledger and RootModule example.com/twosets, on a copy of
// testdata/deadexport/module whose go.mod is goMod's for example.com/twosets, files written into it,
// and " //nolint:deadexport // r" appended to each line "<slash path>:<line>" of at.
func dxInput(t *testing.T, files map[string]string, at ...string) checks.Input {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("testdata", "deadexport", "module"))); err != nil {
		t.Fatal(err)
	}
	files = maps.Clone(files)
	if files == nil {
		files = map[string]string{}
	}
	files["go.mod"] = goMod(t, "example.com/twosets")
	for name, content := range files {
		writeFile(t, filepath.Join(dir, filepath.FromSlash(name)), content)
	}
	for _, place := range at {
		name, line, ok := strings.Cut(place, ":")
		n, err := strconv.Atoi(line)
		if !ok || err != nil {
			t.Fatalf("dxInput: %q is not <slash path>:<line>", place)
		}
		path := filepath.Join(dir, filepath.FromSlash(name))
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(string(data), "\n")
		lines[n-1] += " //nolint:deadexport // r"
		writeFile(t, path, strings.Join(lines, "\n"))
	}
	in := input(t, dir, floortest.Env(t))
	in.Ledger = ledger.Embedded()
	in.RootModule = "example.com/twosets"
	return in
}

// writeFile writes content at path, with its folders.
func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// dxRun places an empty file deadexport (.exe on Windows) at EmbeddedFolder(in.Go,
// programs.DeadExport()) of a floortest.ToolsDir, as lintCase places golangci-lint, runs DeadExport
// on in, go env GOROOT answered with a folder and each run by reply, and gives the runs' arguments.
func dxRun(t *testing.T, in checks.Input, reply func(args []string) tools.Output) (checks.Result, [][]string) {
	t.Helper()
	var runs [][]string
	in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		if argv[0] == "go" {
			return tools.Output{Stdout: t.TempDir() + "\n"}
		}
		runs = append(runs, argv[1:])
		return reply(argv[1:])
	}
	in.Tools = tools.Pinned{Dir: floortest.ToolsDir(t)}
	folder := in.Tools.EmbeddedFolder(in.Go, programs.DeadExport())
	if folder == "" {
		t.Fatal("dxRun: no folder for the program")
	}
	placeFile(t, filepath.Join(folder, "deadexport"+floortest.ExeSuffix()))
	return checks.DeadExport.Run(context.Background(), in), runs
}

// dirString matches a JSON string that begins with {{dir}}, the rest of it in group 1.
var dirString = regexp.MustCompile(`"\{\{dir\}\}([^"]*)"`)

// rootsField matches a document's roots.
var rootsField = regexp.MustCompile(`"roots":[0-9]+`)

// withDir gives doc, a recorded document, with each JSON string "{{dir}}<rest>" written as the JSON
// string of filepath.Join(in.Module.Dir, filepath.FromSlash(<rest>)).
func withDir(t *testing.T, in checks.Input, doc string) string {
	t.Helper()
	return dirString.ReplaceAllStringFunc(doc, func(s string) string {
		rest := dirString.FindStringSubmatch(s)[1]
		b, err := json.Marshal(filepath.Join(in.Module.Dir, filepath.FromSlash(rest)))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	})
}

// recordedDX gives testdata/deadexport/<name>.
func recordedDX(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "deadexport", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// dxReply answers -tags= with testdata/deadexport/none.json and -tags=e2e with e2e.json, exit 0, a
// JSON string "{{dir}}<rest>" written as the JSON string of filepath.Join(in.Module.Dir,
// filepath.FromSlash(<rest>)), and roots[i], when given, in place of set i's recorded roots.
func dxReply(t *testing.T, in checks.Input, roots ...int) func(args []string) tools.Output {
	t.Helper()
	docs := []string{withDir(t, in, recordedDX(t, "none.json")), withDir(t, in, recordedDX(t, "e2e.json"))}
	for i, n := range roots {
		docs[i] = rootsField.ReplaceAllString(docs[i], `"roots":`+strconv.Itoa(n))
	}
	return func(args []string) tools.Output {
		switch args[0] {
		case "-tags=":
			return tools.Output{Stdout: docs[0]}
		case "-tags=e2e":
			return tools.Output{Stdout: docs[1]}
		}
		t.Errorf("dxReply: a run with %q", args)
		return tools.Output{Code: -1, Err: errors.New("no such set")}
	}
}

// failing answers -tags=<set> with out, and any other run as reply does.
func failing(reply func([]string) tools.Output, set string, out tools.Output) func([]string) tools.Output {
	return func(args []string) tools.Output {
		if args[0] == "-tags="+set {
			return out
		}
		return reply(args)
	}
}

// dxLoad is load.txt as standard error, exit 1, {{dir}} written as in.Module.Dir.
func dxLoad(t *testing.T, in checks.Input) tools.Output {
	t.Helper()
	return tools.Output{Code: 1, Stderr: strings.ReplaceAll(recordedDX(t, "load.txt"), "{{dir}}", in.Module.Dir)}
}

// dxLoadText is the Text of dxLoad's run of the set e2e.
func dxLoadText(t *testing.T, in checks.Input) []string {
	t.Helper()
	text := []string{"deadexport -tags=e2e exited with 1:"}
	for _, line := range dxLoad(t, in).Printed() {
		text = append(text, "  "+line)
	}
	return checks.GoCommandText(text)
}

// dead is the finding of name at 5:6 of file, a slash path.
func dead(in checks.Input, file, name string) checks.Finding {
	return checks.Finding{
		File: filepath.Join(in.Module.Dir, filepath.FromSlash(file)), Line: 5, Col: 6,
		Message: name + " is dead: no program, test or exported API of this module reaches it",
	}
}

// unusedAt is the nolintlint finding of a dxInput suppression at line and col of file, a slash path.
func unusedAt(in checks.Input, file string, line, col int) checks.Finding {
	return checks.Finding{
		File: filepath.Join(in.Module.Dir, filepath.FromSlash(file)), Line: line, Col: col,
		Message: "directive `//nolint:deadexport // r` is unused for linter \"deadexport\"",
	}
}

// allThree is the group deadexport of E2EDead, Dead and PlainDead.
func allThree(in checks.Input) checks.Group {
	return checks.Group{Rule: "deadexport", Count: 3, Findings: []checks.Finding{
		dead(in, "internal/greet/e2e.go", "E2EDead"),
		dead(in, "internal/greet/greet.go", "Dead"),
		dead(in, "internal/greet/plain.go", "PlainDead"),
	}}
}

// TestDeadExportRunsOncePerSet (6.3; trial 3; V12): one run for each tag set, with the root and the
// module's imported packages, a finding kept only when every set that compiles its file reported
// it, and each judged function counted once.
func TestDeadExportRunsOncePerSet(t *testing.T) {
	in := dxInput(t, nil)
	in.Imported = map[string][]string{
		".":     {"example.com/twosets/internal/a", "example.com/twosets/internal/b"},
		"tools": {"example.com/twosets/tools/internal/c"},
	}
	res, runs := dxRun(t, in, dxReply(t, in))
	rest := []string{"-root=example.com/twosets", "-api=example.com/twosets/internal/a", "-api=example.com/twosets/internal/b", "./..."}
	want := [][]string{append([]string{"-tags="}, rest...), append([]string{"-tags=e2e"}, rest...)}
	if !slices.EqualFunc(runs, want, slices.Equal) {
		t.Errorf("runs %q, want %q", runs, want)
	}
	sameResult(t, "two sets", res, checks.Result{
		Outcome: checks.Fail, Note: "3 findings; 5 functions judged, 2 internal packages another module imports",
		Groups: []checks.Group{allThree(in)},
	})

	// The check passes Shared's value and reads no go.mod for it (V26).
	in.RootModule = "example.com/elsewhere"
	_, runs = dxRun(t, in, dxReply(t, in))
	if len(runs) != 2 {
		t.Fatalf("runs %q", runs)
	}
	for _, args := range runs {
		if args[1] != "-root=example.com/elsewhere" {
			t.Errorf("run %q: want -root=example.com/elsewhere second", args)
		}
	}
}

// TestTheNoteOfDeadexport (5.1; V7, V13): the note of a module nothing can call into, with and
// without files not compiled for the target; not when a set's roots are not zero or not known.
func TestTheNoteOfDeadexport(t *testing.T) {
	const (
		c = "; no program, test or API that this floor builds calls into this module"
		f = "3 findings; 5 functions judged"
	)
	for n, want := range []string{f + c, f + c + " (1 file not compiled for linux/amd64)", f + c + " (2 files not compiled for linux/amd64)"} {
		in := dxInput(t, nil)
		in.Tags.Uncompiled = n
		if res, _ := dxRun(t, in, dxReply(t, in, 0, 0)); res.Note != want {
			t.Errorf("Uncompiled %d: note %q, want %q", n, res.Note, want)
		}
	}
	in := dxInput(t, nil)
	in.Tags.Uncompiled = 2
	if res, _ := dxRun(t, in, dxReply(t, in, 0, 4)); res.Note != f {
		t.Errorf("roots 0 and 4: note %q, want %q", res.Note, f)
	}
	if res, _ := dxRun(t, in, failing(dxReply(t, in, 0), "e2e", dxLoad(t, in))); res.Note != "1 finding; 4 functions judged" {
		t.Errorf("e2e could not run: note %q", res.Note)
	}

	in = dxInput(t, nil)
	in.Tags = repo.TagPlan{Sets: [][]string{{}}}
	in.Imported = map[string][]string{".": {"example.com/twosets/internal/greet"}}
	one := withDir(t, in, `{"judged":[{"file":"{{dir}}/internal/greet/greet.go","line":3,"col":6}],"roots":1,"findings":[]}`)
	res, _ := dxRun(t, in, func([]string) tools.Output { return tools.Output{Stdout: one} })
	sameResult(t, "one set", res, checks.Result{Outcome: checks.OK, Note: "1 function judged, 1 internal package another module imports"})
}

// TestDeadexportSuppressions (5.3): a suppression at a kept finding's line silences it; one at a
// line with no kept finding, in a file whose compiling sets all ran, is a finding of nolintlint.
func TestDeadexportSuppressions(t *testing.T) {
	silencing := []string{"internal/greet/e2e.go:5", "internal/greet/greet.go:5", "internal/greet/plain.go:5"}
	in := dxInput(t, nil, silencing...)
	res, _ := dxRun(t, in, dxReply(t, in))
	sameResult(t, "silenced", res, checks.Result{Outcome: checks.OK, Note: "5 functions judged"})

	in = dxInput(t, map[string]string{"internal/greet/w_windows.go": "package greet\n"},
		append(silencing, "internal/greet/greet.go:3", "internal/greet/greet.go:7", "main.go:1", "internal/greet/w_windows.go:1")...)
	res, _ = dxRun(t, in, dxReply(t, in))
	sameResult(t, "unused", res, checks.Result{Outcome: checks.Fail, Note: "4 findings; 5 functions judged", Groups: []checks.Group{{
		Rule: "nolintlint", Count: 4, Findings: []checks.Finding{
			unusedAt(in, "internal/greet/greet.go", 3, 17), unusedAt(in, "internal/greet/greet.go", 7, 18),
			unusedAt(in, "internal/greet/w_windows.go", 1, 15), unusedAt(in, "main.go", 1, 14),
		},
	}}})
}

// TestNoUnusedSuppressionInAGeneratedFileOrWithNolintlintOff (5.3).
func TestNoUnusedSuppressionInAGeneratedFileOrWithNolintlintOff(t *testing.T) {
	off := dxInput(t, nil, "internal/greet/greet.go:3")
	off.Ledger = ledger.Embedded().Without("nolintlint")
	generated := dxInput(t, map[string]string{"internal/greet/gen.go": "// Code generated by hand. DO NOT EDIT.\n\npackage greet //nolint:deadexport // r\n"})
	for name, in := range map[string]checks.Input{"nolintlint off": off, "generated": generated} {
		res, _ := dxRun(t, in, dxReply(t, in))
		sameResult(t, name, res, checks.Result{Outcome: checks.Fail, Note: "3 findings; 5 functions judged", Groups: []checks.Group{allThree(in)}})
	}
}

// TestNoUnusedSuppressionWhenTheCheckIsNotRun (5.3, 5.4): a failed build stops deadexport, which
// then reports nothing.
func TestNoUnusedSuppressionWhenTheCheckIsNotRun(t *testing.T) {
	in := dxInput(t, nil, "internal/greet/greet.go:3")
	e := func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		if argv[0] != "go" {
			t.Errorf("a run of %q", argv)
			return tools.Output{Code: -1, Err: errors.New("not go")}
		}
		return tools.Output{Stdout: "go version " + in.Go.Toolchain + " " + runtime.GOOS + "/" + runtime.GOARCH + "\n"}
	}
	build := checks.Check{Name: "build", StopNote: "the build failed", Run: func(context.Context, checks.Input) checks.Result {
		return checks.Result{Outcome: checks.Fail}
	}}
	r := runner.Run(context.Background(), runner.Input{
		Repo: &repo.Repo{Modules: []*repo.Module{in.Module}}, Checks: []checks.Check{build, checks.DeadExport},
		Shared: checks.Shared{Ledger: ledger.Embedded(), Exec: e}, Supported: ledger.Embedded().SupportedGoReleases,
	})
	if len(r.Modules) != 1 || len(r.Modules[0].Checks) != 2 {
		t.Fatalf("%+v", r)
	}
	sameResult(t, "build failed", r.Modules[0].Checks[1].Result, checks.Result{Outcome: checks.NotRun, Note: "the build failed"})
}

// TestARunThatCouldNotRunBesideAFinding (5.5): its lines are shown beside the group, and the check
// fails; e2e compiles Dead's file, so Dead is not kept.
func TestARunThatCouldNotRunBesideAFinding(t *testing.T) {
	in := dxInput(t, nil)
	res, _ := dxRun(t, in, failing(dxReply(t, in), "e2e", dxLoad(t, in)))
	sameResult(t, "beside", res, checks.Result{
		Outcome: checks.Fail, Note: "1 finding; 4 functions judged",
		Groups: []checks.Group{{Rule: "deadexport", Count: 1, Findings: []checks.Finding{dead(in, "internal/greet/plain.go", "PlainDead")}}},
		Text:   dxLoadText(t, in),
	})
}

// TestASuppressionInAFileOfASetThatCouldNotRunIsNotJudged (5.3).
func TestASuppressionInAFileOfASetThatCouldNotRunIsNotJudged(t *testing.T) {
	in := dxInput(t, nil, "internal/greet/greet.go:3", "internal/greet/plain.go:3")
	res, _ := dxRun(t, in, failing(dxReply(t, in), "e2e", dxLoad(t, in)))
	sameResult(t, "not judged", res, checks.Result{
		Outcome: checks.Fail, Note: "2 findings; 4 functions judged",
		Groups: []checks.Group{
			{Rule: "deadexport", Count: 1, Findings: []checks.Finding{dead(in, "internal/greet/plain.go", "PlainDead")}},
			{Rule: "nolintlint", Count: 1, Findings: []checks.Finding{unusedAt(in, "internal/greet/plain.go", 3, 15)}},
		},
		Text: dxLoadText(t, in),
	})
}

// TestARunThatCouldNotRunAlone (5.5; 5.3): with no kept finding that no suppression silences, a run
// that could not run is an error, and the unused suppression is not reported.
func TestARunThatCouldNotRunAlone(t *testing.T) {
	in := dxInput(t, nil, "internal/greet/plain.go:5", "internal/greet/plain.go:3")
	res, _ := dxRun(t, in, failing(dxReply(t, in), "e2e", dxLoad(t, in)))
	sameResult(t, "alone", res, checks.Result{Outcome: checks.Error, Note: "the analysis program could not run", Text: dxLoadText(t, in)})
}

// dxDoc is a document of the program as a test changes it: a field set to nil is left out.
type dxDoc struct {
	Judged   []map[string]any `json:"judged,omitempty"`
	Roots    any              `json:"roots,omitempty"`
	Findings []map[string]any `json:"findings,omitempty"`
	Extra    any              `json:"extra,omitempty"`
}

// noneWith is none.json's reply decoded into a dxDoc, changed by f and encoded again.
func noneWith(t *testing.T, in checks.Input, f func(d *dxDoc)) string {
	t.Helper()
	var d dxDoc
	if err := json.Unmarshal([]byte(dxReply(t, in)([]string{"-tags="}).Stdout), &d); err != nil {
		t.Fatal(err)
	}
	f(&d)
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestADocumentGofloorCannotRead (V9, V15, V16): set none's run could not run, beside e2e's kept
// E2EDead; a finding outside the module makes the check an error whatever else stands.
func TestADocumentGofloorCannotRead(t *testing.T) {
	in := dxInput(t, nil)
	none := dxReply(t, in)([]string{"-tags="}).Stdout
	elsewhere := filepath.Join(t.TempDir(), "x.go")
	const unreadable = "deadexport printed what gofloor cannot read:"
	tests := []struct {
		name  string
		out   tools.Output
		first string
	}{
		{"twice", tools.Output{Stdout: none + none}, unreadable},
		{"then words", tools.Output{Stdout: none + "0 findings\n"}, unreadable},
		{"nothing", tools.Output{}, unreadable},
		{"extra", tools.Output{Stdout: noneWith(t, in, func(d *dxDoc) { d.Extra = 1 })}, unreadable},
		{"no judged", tools.Output{Stdout: noneWith(t, in, func(d *dxDoc) { d.Judged = nil })}, unreadable},
		{"no roots", tools.Output{Stdout: noneWith(t, in, func(d *dxDoc) { d.Roots = nil })}, unreadable},
		{"no findings", tools.Output{Stdout: noneWith(t, in, func(d *dxDoc) { d.Findings = nil })}, unreadable},
		{"negative roots", tools.Output{Stdout: noneWith(t, in, func(d *dxDoc) { d.Roots = -1 })}, unreadable},
		{"relative file", tools.Output{Stdout: noneWith(t, in, func(d *dxDoc) { d.Findings[0]["file"] = "internal/greet/greet.go" })}, unreadable},
		{"line 0", tools.Output{Stdout: noneWith(t, in, func(d *dxDoc) { d.Judged[0]["line"] = 0 })}, unreadable},
		{"col 0", tools.Output{Stdout: noneWith(t, in, func(d *dxDoc) { d.Findings[0]["col"] = 0 })}, unreadable},
		{"no name", tools.Output{Stdout: noneWith(t, in, func(d *dxDoc) { d.Findings[0]["name"] = "" })}, unreadable},
		{"judged outside", tools.Output{Stdout: noneWith(t, in, func(d *dxDoc) { d.Judged[0]["file"] = elsewhere })}, "deadexport reported a file outside the module:"},
		{"exit 1", tools.Output{Code: 1, Stdout: none}, "deadexport exited with 1:"},
		{"exit 2", tools.Output{Code: 2, Stderr: "flag provided but not defined: -x\n"}, "deadexport exited with 2:"},
		{"killed", tools.Output{Code: -1, Err: errors.New("signal: killed")}, "deadexport could not start or was stopped: signal: killed"},
	}
	want := []checks.Group{{Rule: "deadexport", Count: 1, Findings: []checks.Finding{dead(in, "internal/greet/e2e.go", "E2EDead")}}}
	for _, tt := range tests {
		res, _ := dxRun(t, in, failing(dxReply(t, in), "", tt.out))
		if res.Outcome != checks.Fail || !slices.EqualFunc(res.Groups, want, sameGroup) || len(res.Text) == 0 || res.Text[0] != tt.first {
			t.Errorf("%s: %#v; want FAIL, %#v and Text[0] %q", tt.name, res, want, tt.first)
		}
		if tt.name == "judged outside" && (len(res.Text) != 2 || res.Text[1] != "  "+checks.Printable(elsewhere)) {
			t.Errorf("%s: Text %q", tt.name, res.Text)
		}
	}

	res, _ := dxRun(t, in, failing(dxReply(t, in), "", tools.Output{Stdout: noneWith(t, in, func(d *dxDoc) { d.Findings[0]["file"] = elsewhere })}))
	sameResult(t, "finding outside", res, checks.Result{
		Outcome: checks.Error, Note: "the analysis program could not run",
		Text: []string{"deadexport reported a file outside the module:", "  " + checks.Printable(elsewhere)},
	})
}

// sameGroup reports whether a and b are equal.
func sameGroup(a, b checks.Group) bool {
	return a.Rule == b.Rule && a.Count == b.Count && slices.Equal(a.Findings, b.Findings) && slices.Equal(a.Lines, b.Lines) && a.Fix == b.Fix
}

// TestDeadExportWhenTheProgramCannotBeHad (V5): an error of the build ends the check, with its lines.
func TestDeadExportWhenTheProgramCannotBeHad(t *testing.T) {
	in := dxInput(t, nil)
	in.Tools = tools.Pinned{Err: errors.New("neither $XDG_CACHE_HOME nor $HOME are defined")}
	in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		t.Errorf("a run of %q", argv)
		return tools.Output{Code: -1, Err: errors.New("no run")}
	}
	sameResult(t, "no cache folder", checks.DeadExport.Run(context.Background(), in), checks.Result{
		Outcome: checks.Error, Note: "the analysis program could not be had",
		Text: []string{"deadexport could not be had: gofloor has no cache folder: neither $XDG_CACHE_HOME nor $HOME are defined"},
	})

	in.Tools = tools.Pinned{Dir: floortest.ToolsDir(t)}
	in.Go.Exec = func(context.Context, string, []string, []string) tools.Output {
		return tools.Output{Code: 1, Stderr: "boom\n"}
	}
	sameResult(t, "build failed", checks.DeadExport.Run(context.Background(), in), checks.Result{
		Outcome: checks.Error, Note: "the analysis program could not be had",
		Text: []string{"deadexport could not be built with " + in.Go.Toolchain, "  boom"},
	})
}

// TestDeadExportWhenTheSuppressionsCannotBeRead: suppress.Places' error ends the check before any run.
func TestDeadExportWhenTheSuppressionsCannotBeRead(t *testing.T) {
	in := dangling(t, "b.go")
	_, err := suppress.Places(in.Module, "deadexport")
	if err == nil {
		t.Fatal("Places read a dangling link")
	}
	res, runs := dxRun(t, in, func(args []string) tools.Output {
		t.Errorf("a run of %q", args)
		return tools.Output{Code: -1, Err: errors.New("no run")}
	})
	if len(runs) != 0 {
		t.Errorf("runs %q", runs)
	}
	sameResult(t, "dangling", res, checks.Result{Outcome: checks.Error, Note: "the suppressions could not be read", Text: []string{checks.Printable(err.Error())}})
}

// TestARunThatCannotStart: an error of RunTool is that set's run that could not run, with its
// first line after the command's name and its other lines; the other sets still run.
func TestARunThatCannotStart(t *testing.T) {
	in := dxInput(t, nil)
	in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		if argv[0] != "go" {
			t.Errorf("a run of %q", argv)
		}
		return tools.Output{Code: 1, Stderr: "go: boom\n"}
	}
	in.Tools = tools.Pinned{Dir: floortest.ToolsDir(t)}
	placeFile(t, filepath.Join(in.Tools.EmbeddedFolder(in.Go, programs.DeadExport()), "deadexport"+floortest.ExeSuffix()))
	cause := " could not start or was stopped: the toolchain " + in.Go.Toolchain + " gave no folder of its own"
	sameResult(t, "no GOROOT", checks.DeadExport.Run(context.Background(), in), checks.Result{
		Outcome: checks.Error, Note: "the analysis program could not run",
		Text: []string{"deadexport" + cause, "  go: boom", "deadexport -tags=e2e" + cause, "  go: boom"},
	})
}
