package checks_test

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/tools"
)

// lintRows is a ledger with the lint rows of the recorded documents, in the order of 9.5.
func lintRows() *ledger.Ledger {
	l := &ledger.Ledger{Tools: []ledger.Tool{{Name: "golangci-lint", Module: "github.com/golangci/golangci-lint/v2", Package: "github.com/golangci/golangci-lint/v2/cmd/golangci-lint", Version: "v2.15.0", Toolchain: "go1.26.0"}}}
	for _, r := range []string{"errcheck", "gofumpt", "goimports", "nolintlint"} {
		l.Rows = append(l.Rows, ledger.Row{Rule: r, Check: "lint", Tool: "golangci-lint", Formatter: r == "gofumpt" || r == "goimports"})
	}
	return l
}

// recorded gives testdata/golangci/<name>.json.
func recorded(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "golangci", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// lintCase is one run of Lint on a module of files with the tag plan tags, golangci-lint answering
// reply(its arguments, beginning with "run"). It returns the result and the argument lists
// golangci-lint got.
func lintCase(t *testing.T, l *ledger.Ledger, files map[string]string, tags repo.TagPlan, reply func(args []string) tools.Output) (checks.Result, [][]string, string) {
	t.Helper()
	files["go.mod"] = "module example.com/m\n\ngo 1.26.0\n"
	r, err := repo.Load(floortest.WriteModule(t, files))
	if err != nil {
		t.Fatal(err)
	}
	var runs [][]string
	g := tools.Go{Dir: r.Modules[0].Dir, Toolchain: "go1.27.3", Exec: func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		if argv[0] == "go" {
			return tools.Output{Stdout: t.TempDir() + "\n"}
		}
		runs = append(runs, argv[1:])
		return reply(argv[1:])
	}}
	p := tools.Pinned{Dir: floortest.ToolsDir(t)}
	tool, _ := l.Tool("golangci-lint")
	folder := p.Folder(g, tool)
	placeFile(t, filepath.Join(folder, tool.Name+floortest.ExeSuffix()))
	res := checks.Lint.Run(context.Background(), checks.Input{
		Shared: checks.Shared{Ledger: l, Tools: p, CacheDir: t.TempDir()}, Module: r.Modules[0], Go: g, Tags: tags,
	})
	return res, runs, folder
}

// oneSet is the tag plan of a module whose files all compile with no tags.
var oneSet = repo.TagPlan{Sets: [][]string{{}}}

func TestLintRunsOncePerTagSet(t *testing.T) {
	_, runs, _ := lintCase(t, lintRows(), map[string]string{"a.go": "package p\n"}, repo.TagPlan{Sets: [][]string{{}, {"e2e"}, {"a", "b"}}},
		func([]string) tools.Output { return tools.Output{Stdout: recorded(t, "none")} })
	if len(runs) != 3 {
		t.Fatalf("runs %q", runs)
	}
	config := runs[0][2]
	want := [][]string{
		{"run", "--config", config, "./..."},
		{"run", "--config", config, "--build-tags", "e2e", "./..."},
		{"run", "--config", config, "--build-tags", "a,b", "./..."},
	}
	if !reflect.DeepEqual(runs, want) || !strings.HasPrefix(filepath.Base(config), "config-") {
		t.Errorf("runs %q, want %q", runs, want)
	}
}

func TestLintNoFinding(t *testing.T) {
	res, _, _ := lintCase(t, lintRows(), map[string]string{"a.go": "package p\n"}, oneSet, func([]string) tools.Output { return tools.Output{Stdout: recorded(t, "none")} })
	if res.Outcome != checks.OK || res.Note != "" || len(res.Groups) != 0 || len(res.Text) != 0 {
		t.Fatalf("%+v", res)
	}
}

// TestLintAFinding: a relative file name is joined to the module's folder.
func TestLintAFinding(t *testing.T) {
	res, dir, _ := lintAt(t, lintRows(), map[string]string{"errcheck.go": "package p\n"}, oneSet,
		func(string, []string) tools.Output { return tools.Output{Code: 1, Stdout: recorded(t, "errcheck")} })
	want := checks.Result{Outcome: checks.Fail, Note: "1 finding", Groups: []checks.Group{{
		Rule: "errcheck", Count: 1,
		Findings: []checks.Finding{{File: filepath.Join(dir, "errcheck.go"), Line: 7, Col: 14, Message: "Error return value of `os.WriteFile` is not checked"}},
	}}}
	if !reflect.DeepEqual(res, want) {
		t.Fatalf("%+v; want %+v", res, want)
	}
}

// TestTheFixableCount: m counts the findings of formatter rows (W24).
func TestTheFixableCount(t *testing.T) {
	res, _, _ := lintCase(t, lintRows(), map[string]string{"a.go": "package p\n"}, oneSet,
		func([]string) tools.Output { return tools.Output{Code: 1, Stdout: recorded(t, "formatters")} })
	var rules []string
	for _, g := range res.Groups {
		rules = append(rules, g.Rule)
	}
	if res.Note != "3 findings, 2 fixable with: go tool floor fix" || !slices.Equal(rules, []string{"errcheck", "gofumpt", "goimports"}) {
		t.Fatalf("note %q, groups %q", res.Note, rules)
	}
}

func TestAFindingOfTwoTagSetsIsKeptOnce(t *testing.T) {
	res, _, _ := lintCase(t, lintRows(), map[string]string{"a.go": "package p\n"}, repo.TagPlan{Sets: [][]string{{}, {"x"}}},
		func([]string) tools.Output { return tools.Output{Code: 1, Stdout: recorded(t, "errcheck")} })
	if res.Note != "1 finding" || res.Groups[0].Count != 1 {
		t.Fatalf("%+v", res)
	}
}

// TestLintRunsThatCouldNotRun: anything but exit 0 with no issue or exit 1 with issues is a run
// that could not run, shown with how it ended, what it printed and the tool's folder
// (5, rule 10; J12).
func TestLintRunsThatCouldNotRun(t *testing.T) {
	tests := []struct {
		name  string
		out   tools.Output
		first string
	}{
		{"exit 3", tools.Output{Code: 3, Stderr: "Error: can't load config: unsupported version of the configuration: \"\"\n"}, "golangci-lint run exited with 3:"},
		{"exit 1 and no document", tools.Output{Code: 1, Stderr: "build cache is disabled by GOLANGCI_LINT_CACHE=off, but required as of Go 1.12\n"}, "golangci-lint run printed what gofloor cannot read:"},
		{"exit 0 with issues", tools.Output{Code: 0, Stdout: "@@RECORDED errcheck@@"}, "golangci-lint run printed what gofloor cannot read:"},
		{"exit 1 with no issue", tools.Output{Code: 1, Stdout: "@@RECORDED none@@"}, "golangci-lint run printed what gofloor cannot read:"},
		{"two documents", tools.Output{Code: 0, Stdout: "@@RECORDED none@@@@RECORDED none@@"}, "golangci-lint run printed what gofloor cannot read:"},
		{"statistics after the document", tools.Output{Code: 0, Stdout: "@@RECORDED none@@0 issues.\n"}, "golangci-lint run printed what gofloor cannot read:"},
		{"killed", tools.Output{Code: -1, Err: errors.New("signal: killed")}, "golangci-lint run could not start or was stopped: signal: killed"},
	}
	for _, tt := range tests {
		out := tt.out
		out.Stdout = strings.NewReplacer("@@RECORDED errcheck@@", recorded(t, "errcheck"), "@@RECORDED none@@", recorded(t, "none")).Replace(out.Stdout)
		res, _, folder := lintCase(t, lintRows(), map[string]string{"a.go": "package p\n"}, oneSet, func([]string) tools.Output { return out })
		last := "The tool is in " + checks.Printable(folder) + "; removing that folder makes the next run build it again."
		if res.Outcome != checks.Error || res.Note != "golangci-lint could not run" || len(res.Text) < 2 || res.Text[0] != tt.first || res.Text[len(res.Text)-1] != last {
			t.Errorf("%s: %+v", tt.name, res)
		}
	}
}

// TestAnIssueThatIsNotARuleOfThisFloor: a type error, or a linter that is not a row, makes the run
// one that could not run, with the issue's text shown (5, rule 10; tried on go1.26.0 and go1.27.3).
func TestAnIssueThatIsNotARuleOfThisFloor(t *testing.T) {
	for name, wantLine := range map[string]string{"typecheck": "  typecheck: : # example.com/tc", "govet": "  govet: Error return value of `os.WriteFile` is not checked"} {
		res, _, _ := lintCase(t, lintRows(), map[string]string{"a.go": "package p\n"}, oneSet, func([]string) tools.Output { return tools.Output{Code: 1, Stdout: recorded(t, name)} })
		if res.Outcome != checks.Error || res.Text[0] != "golangci-lint run reported what is not a finding of a rule of this floor:" || res.Text[1] != wantLine {
			t.Errorf("%s: %+v", name, res)
		}
	}
}

func TestAFailureWinsOverARunThatCouldNotRun(t *testing.T) {
	res, _, _ := lintCase(t, lintRows(), map[string]string{"a.go": "package p\n"}, repo.TagPlan{Sets: [][]string{{}, {"x"}}}, func(args []string) tools.Output {
		if slices.Contains(args, "--build-tags") {
			return tools.Output{Code: 3, Stderr: "boom\n"}
		}
		return tools.Output{Code: 1, Stdout: recorded(t, "errcheck")}
	})
	if res.Outcome != checks.Fail || res.Note != "1 finding" || len(res.Text) == 0 || res.Text[0] != "golangci-lint run --build-tags x exited with 3:" {
		t.Fatalf("%+v", res)
	}
}

// TestASuppressionThatMatchesNothing: a report is a finding only when every set
// that compiles the file reports it (W13).
func TestASuppressionThatMatchesNothing(t *testing.T) {
	tags := repo.TagPlan{Sets: [][]string{{}, {"x"}}, Compiles: map[string][]int{"a.go": {0, 1}, "b.go": {0, 1}, "c.go": {0, 1}, "xonly.go": {1}}}
	res, _, _ := lintCase(t, lintRows(), map[string]string{"a.go": "package p\n", "b.go": "package p\n", "c.go": "package p\n", "xonly.go": "//go:build x\n\npackage p\n"}, tags,
		func(args []string) tools.Output {
			if slices.Contains(args, "--build-tags") {
				return tools.Output{Code: 1, Stdout: recorded(t, "tags-x")}
			}
			return tools.Output{Code: 1, Stdout: recorded(t, "tags-none")}
		})
	if res.Outcome != checks.Fail || len(res.Groups) != 1 || res.Groups[0].Rule != "nolintlint" || res.Groups[0].Count != 2 {
		t.Fatalf("%+v", res)
	}
	got := []string{filepath.Base(res.Groups[0].Findings[0].File), filepath.Base(res.Groups[0].Findings[1].File)}
	if !slices.Equal(got, []string{"c.go", "xonly.go"}) || res.Groups[0].Findings[1].Line != 10 || res.Groups[0].Findings[1].Col != 7 {
		t.Errorf("findings %+v", res.Groups[0].Findings)
	}
}

// TestTheScansFindingsAndTheGeneratedCount: a suppression with no reason is gofloor's own finding of
// nolintlint, and generated files are counted on the line (W10, W14).
func TestTheScansFindingsAndTheGeneratedCount(t *testing.T) {
	files := map[string]string{
		"x.go":   "package p\n\nimport \"os\"\n\nfunc F() {\n\tos.Remove(\"x\") //nolint:errcheck\n}\n",
		"gen.go": "// Code generated by x. DO NOT EDIT.\n\npackage p\n",
	}
	none := func([]string) tools.Output { return tools.Output{Stdout: recorded(t, "none")} }
	res, _, _ := lintCase(t, lintRows(), maps.Clone(files), oneSet, none)
	want := "suppression `//nolint:errcheck` gives no reason; the one form is //nolint:<rule> // <reason>, at the end of the line it is for"
	if res.Outcome != checks.Fail || res.Note != "1 finding; 1 generated file not linted" || res.Groups[0].Rule != "nolintlint" ||
		res.Groups[0].Findings[0].Message != want || res.Groups[0].Findings[0].Line != 6 || res.Groups[0].Findings[0].Col != 17 {
		t.Fatalf("%+v", res)
	}
	res, _, _ = lintCase(t, lintRows().Without("nolintlint"), maps.Clone(files), oneSet, none)
	if res.Outcome != checks.OK || res.Note != "1 generated file not linted" {
		t.Fatalf("without nolintlint: %+v", res)
	}
}

// TestLintWithNoCacheFolder: error, with the cause, and nothing run or written (W6).
func TestLintWithNoCacheFolder(t *testing.T) {
	ran := false
	res := checks.Lint.Run(context.Background(), checks.Input{
		Shared: checks.Shared{Ledger: lintRows(), Tools: tools.Pinned{Err: errors.New("neither $XDG_CACHE_HOME nor $HOME are defined")}},
		Module: &repo.Module{Path: ".", Dir: t.TempDir()}, Tags: oneSet,
		Go: tools.Go{Toolchain: "go1.27.3", Exec: func(context.Context, string, []string, []string) tools.Output { ran = true; return tools.Output{} }},
	})
	if res.Outcome != checks.Error || res.Note != "golangci-lint could not be had" || ran ||
		!slices.Equal(res.Text, []string{"golangci-lint could not be had: gofloor has no cache folder: neither $XDG_CACHE_HOME nor $HOME are defined"}) {
		t.Fatalf("%+v, ran %v", res, ran)
	}
}

// placeFile makes an empty file at path, with its folders.
func placeFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestLintStopsWhenTheToolCannotBeHad: an error of Pinned.Run ends the check at the first tag set,
// as a tool that could not be had, with the error's lines, and golangci-lint never runs. The tool's
// file is not placed, so Run builds it, and the stand-in go install exits 0 and makes nothing.
func TestLintStopsWhenTheToolCannotBeHad(t *testing.T) {
	r, err := repo.Load(floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/m\n\ngo 1.26.0\n", "a.go": "package p\n"}))
	if err != nil {
		t.Fatal(err)
	}
	installs, runs := 0, 0
	g := tools.Go{Dir: r.Modules[0].Dir, Toolchain: "go1.27.3", Exec: func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		switch {
		case argv[0] != "go":
			runs++
			return tools.Output{Stdout: recorded(t, "none")}
		case slices.Contains(argv, "install"):
			installs++
		}
		return tools.Output{}
	}}
	res := checks.Lint.Run(context.Background(), checks.Input{
		Shared: checks.Shared{Ledger: lintRows(), Tools: tools.Pinned{Dir: floortest.ToolsDir(t)}, CacheDir: t.TempDir()},
		Module: r.Modules[0], Go: g, Tags: repo.TagPlan{Sets: [][]string{{}, {"x"}}},
	})
	if res.Outcome != checks.Error || res.Note != "golangci-lint could not be had" || installs != 1 || runs != 0 || len(res.Text) != 2 ||
		res.Text[0] != "golangci-lint v2.15.0 could not be built with go1.27.3" ||
		!strings.HasPrefix(res.Text[1], "  ") || !strings.Contains(res.Text[1], "golangci-lint") {
		t.Fatalf("%+v, installs %d, runs %d", res, installs, runs)
	}
}

// issue is an issue of golangci-lint's document, with the fields lint reads.
type issue struct {
	FromLinter string
	Text       string
	Pos        struct {
		Filename     string
		Line, Column int
	}
	ExpectNoLint         bool
	ExpectedNoLintLinter string
}

// document is golangci-lint's document listing issues.
func document(t *testing.T, issues ...issue) string {
	t.Helper()
	b, err := json.Marshal(map[string]any{"Issues": append([]issue{}, issues...), "Report": map[string]any{"Linters": []any{}}})
	if err != nil {
		t.Fatal(err)
	}
	return string(b) + "\n"
}

// unused is nolintlint's report that the suppression at file:line:4 matches nothing for errcheck.
func unused(file string, line int) issue {
	is := issue{FromLinter: "nolintlint", Text: "directive `//nolint:errcheck // reason` is unused for linter \"errcheck\"", ExpectNoLint: true, ExpectedNoLintLinter: "errcheck"}
	is.Pos.Filename, is.Pos.Line, is.Pos.Column = file, line, 4
	return is
}

// lintAt is lintCase with reply also given the module's folder, for documents that name files
// absolutely, as golangci-lint does under gofloor's configuration. It returns the result, the
// module's folder and the tool's folder.
func lintAt(t *testing.T, l *ledger.Ledger, files map[string]string, tags repo.TagPlan, reply func(dir string, args []string) tools.Output) (checks.Result, string, string) {
	t.Helper()
	files["go.mod"] = "module example.com/m\n\ngo 1.26.0\n"
	r, err := repo.Load(floortest.WriteModule(t, files))
	if err != nil {
		t.Fatal(err)
	}
	dir := r.Modules[0].Dir
	g := tools.Go{Dir: dir, Toolchain: "go1.27.3", Exec: func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		if argv[0] == "go" {
			return tools.Output{Stdout: t.TempDir() + "\n"}
		}
		return reply(dir, argv[1:])
	}}
	p := tools.Pinned{Dir: floortest.ToolsDir(t)}
	tool, _ := l.Tool("golangci-lint")
	folder := p.Folder(g, tool)
	placeFile(t, filepath.Join(folder, tool.Name+floortest.ExeSuffix()))
	res := checks.Lint.Run(context.Background(), checks.Input{
		Shared: checks.Shared{Ledger: l, Tools: p, CacheDir: t.TempDir()}, Module: r.Modules[0], Go: g, Tags: tags,
	})
	return res, dir, folder
}

// folderLine is the last line after a run that could not run, for the tool's folder.
func folderLine(folder string) string {
	return "The tool is in " + checks.Printable(folder) + "; removing that folder makes the next run build it again."
}

// TestMatchesNothingWithAbsoluteNames: reports that name files absolutely under the module's
// folder are matched with Compiles by the slash path from that folder. sub/x.go, which the set x
// alone compiles, is reported by that set alone: a finding. free.go, absent from Compiles, takes
// every set: reported by both, a finding; one.go, reported by one set, is not.
func TestMatchesNothingWithAbsoluteNames(t *testing.T) {
	files := map[string]string{"a.go": "package p\n", "free.go": "package p\n", "one.go": "package p\n", "sub/x.go": "//go:build x\n\npackage sub\n"}
	tags := repo.TagPlan{Sets: [][]string{{}, {"x"}}, Compiles: map[string][]int{"a.go": {0, 1}, "sub/x.go": {1}}}
	res, dir, _ := lintAt(t, lintRows(), files, tags, func(dir string, args []string) tools.Output {
		if slices.Contains(args, "--build-tags") {
			return tools.Output{Code: 1, Stdout: document(t, unused(filepath.Join(dir, "sub", "x.go"), 5), unused(filepath.Join(dir, "free.go"), 3))}
		}
		return tools.Output{Code: 1, Stdout: document(t, unused(filepath.Join(dir, "free.go"), 3), unused(filepath.Join(dir, "one.go"), 3))}
	})
	if res.Outcome != checks.Fail || len(res.Groups) != 1 || res.Groups[0].Rule != "nolintlint" || res.Groups[0].Count != 2 {
		t.Fatalf("%+v", res)
	}
	got := []string{res.Groups[0].Findings[0].File, res.Groups[0].Findings[1].File}
	if want := []string{filepath.Join(dir, "free.go"), filepath.Join(dir, "sub", "x.go")}; !slices.Equal(got, want) {
		t.Errorf("findings in %q, want %q", got, want)
	}
}

// TestACandidateOutsideTheModule: a report that a suppression matches nothing in a file outside the
// module's folder makes the run one that could not run; none of its issues is read.
func TestACandidateOutsideTheModule(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "y.go")
	res, dir, folder := lintAt(t, lintRows(), map[string]string{"a.go": "package p\n"}, oneSet, func(dir string, args []string) tools.Output {
		errcheck := issue{FromLinter: "errcheck", Text: "Error return value is not checked"}
		errcheck.Pos.Filename, errcheck.Pos.Line = filepath.Join(dir, "a.go"), 1
		return tools.Output{Code: 1, Stdout: document(t, errcheck, unused(outside, 3), unused(filepath.Join(dir, "a.go"), 3))}
	})
	want := []string{"golangci-lint run reported a file outside the module:", "  " + checks.Printable(outside), folderLine(folder)}
	if res.Outcome != checks.Error || res.Note != "golangci-lint could not run" || len(res.Groups) != 0 || !slices.Equal(res.Text, want) {
		t.Fatalf("%+v; module in %s", res, dir)
	}
}

// TestAToolThatCannotBeHadAfterAFindingIsFail: a later tag set whose tool cannot be had is shown
// beside a finding of an earlier set, and the check fails (5, rule 10).
func TestAToolThatCannotBeHadAfterAFindingIsFail(t *testing.T) {
	r, err := repo.Load(floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/m\n\ngo 1.26.0\n", "a.go": "package p\n"}))
	if err != nil {
		t.Fatal(err)
	}
	var runs int
	g := tools.Go{Dir: r.Modules[0].Dir, Toolchain: "go1.27.3", Exec: func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		if argv[0] == "go" {
			if slices.Contains(argv, "env") {
				return tools.Output{Stdout: t.TempDir() + "\n"}
			}
			return tools.Output{}
		}
		runs++
		if runs == 1 {
			// The first set's run succeeds; the tool's file is removed so that the
			// second set's run builds it, and the stand-in go install makes nothing.
			if err := os.Remove(argv[0]); err != nil {
				t.Error(err)
			}
			return tools.Output{Code: 1, Stdout: recorded(t, "errcheck")}
		}
		return tools.Output{}
	}}
	p := tools.Pinned{Dir: floortest.ToolsDir(t)}
	l := lintRows()
	tool, _ := l.Tool("golangci-lint")
	folder := p.Folder(g, tool)
	placeFile(t, filepath.Join(folder, tool.Name+floortest.ExeSuffix()))
	res := checks.Lint.Run(context.Background(), checks.Input{
		Shared: checks.Shared{Ledger: l, Tools: p, CacheDir: t.TempDir()}, Module: r.Modules[0], Go: g,
		Tags: repo.TagPlan{Sets: [][]string{{}, {"x"}}},
	})
	first := "golangci-lint v2.15.0 could not be built with go1.27.3"
	// The error's line begins with the name this system's Go gives its lookup.
	statPrefix := "  " + floortest.StatOp() + " "
	if runs != 1 || res.Outcome != checks.Fail || res.Note != "1 finding" || len(res.Groups) != 1 || res.Groups[0].Rule != "errcheck" ||
		res.Groups[0].Count != 1 || len(res.Text) != 3 || res.Text[0] != first || !strings.HasPrefix(res.Text[1], statPrefix) || res.Text[2] != folderLine(folder) {
		t.Fatalf("%+v, %d runs; want a FAIL with the finding and the error's lines", res, runs)
	}
}

// TestACandidateOutsideTheModuleIsPrintedOnce: two reports for one file outside the module give its
// path once, and the paths are sorted.
func TestACandidateOutsideTheModuleIsPrintedOnce(t *testing.T) {
	base := t.TempDir()
	outside := filepath.Join(base, "b", "y.go")
	other := filepath.Join(base, "a", "x.go")
	res, _, folder := lintAt(t, lintRows(), map[string]string{"a.go": "package p\n"}, oneSet, func(string, []string) tools.Output {
		return tools.Output{Code: 1, Stdout: document(t, unused(outside, 3), unused(outside, 5), unused(other, 3))}
	})
	want := []string{
		"golangci-lint run reported a file outside the module:",
		"  " + checks.Printable(other), "  " + checks.Printable(outside), folderLine(folder),
	}
	if res.Outcome != checks.Error || res.Note != "golangci-lint could not run" || len(res.Groups) != 0 || !slices.Equal(res.Text, want) {
		t.Fatalf("%+v", res)
	}
}

// TestLintWithNoGolangciLint: a ledger that pins no golangci-lint is error, and nothing runs.
func TestLintWithNoGolangciLint(t *testing.T) {
	l := lintRows()
	l.Tools = nil
	ran := false
	res := checks.Lint.Run(context.Background(), checks.Input{
		Shared: checks.Shared{Ledger: l, Tools: tools.Pinned{Dir: floortest.ToolsDir(t)}, CacheDir: t.TempDir()},
		Module: &repo.Module{Path: ".", Dir: t.TempDir()}, Tags: oneSet,
		Go: tools.Go{Toolchain: "go1.27.3", Exec: func(context.Context, string, []string, []string) tools.Output { ran = true; return tools.Output{} }},
	})
	if res.Outcome != checks.Error || res.Note != "golangci-lint could not be had" || ran || !slices.Equal(res.Text, []string{"this ledger pins no golangci-lint"}) {
		t.Fatalf("%+v, ran %v", res, ran)
	}
}

// TestTheConfigurationCannotBeWritten: a cache folder that is not absolute (here empty, with no
// error for the tools) refuses the configuration; error, and nothing runs.
func TestTheConfigurationCannotBeWritten(t *testing.T) {
	ran := false
	res := checks.Lint.Run(context.Background(), checks.Input{
		Shared: checks.Shared{Ledger: lintRows(), Tools: tools.Pinned{Dir: floortest.ToolsDir(t)}},
		Module: &repo.Module{Path: ".", Dir: t.TempDir()}, Tags: oneSet,
		Go: tools.Go{Toolchain: "go1.27.3", Exec: func(context.Context, string, []string, []string) tools.Output { ran = true; return tools.Output{} }},
	})
	want := []string{`the lint configuration could not be written: gofloor's cache folder "" is not an absolute path`}
	if res.Outcome != checks.Error || res.Note != "golangci-lint could not run" || ran || !slices.Equal(res.Text, want) {
		t.Fatalf("%+v, ran %v", res, ran)
	}
}

// invalidPattern is a silencer that does not compile, which the test wants
// regexp.Compile to refuse.
var invalidPattern = "["

// TestASilencerThatIsNotARegularExpression: the scan's error is printed as "Fixed texts" builds it,
// with Go's own regexp error, under its note, and golangci-lint does not run.
func TestASilencerThatIsNotARegularExpression(t *testing.T) {
	l := lintRows()
	l.Rows = append(l.Rows, ledger.Row{Rule: "x", Check: "lint", Tool: "golangci-lint", Silencers: []string{invalidPattern}})
	_, compileErr := regexp.Compile(invalidPattern)
	if compileErr == nil {
		t.Fatal("regexp.Compile accepted " + invalidPattern)
	}
	res, runs, _ := lintCase(t, l, map[string]string{"a.go": "package p\n"}, oneSet, func([]string) tools.Output { return tools.Output{Stdout: recorded(t, "none")} })
	want := []string{checks.Printable("row x: silencer " + invalidPattern + " is not a regular expression: " + compileErr.Error())}
	if res.Outcome != checks.Error || res.Note != "the suppressions could not be read" || len(runs) != 0 || !slices.Equal(res.Text, want) {
		t.Fatalf("%+v, runs %q", res, runs)
	}
}

// TestTheGeneratedCountOnTheErrorNotes: the count of generated files follows the note of a run that
// could not run, and the note of a tool that could not be had.
func TestTheGeneratedCountOnTheErrorNotes(t *testing.T) {
	files := map[string]string{"a.go": "package p\n", "gen.go": "// Code generated by x. DO NOT EDIT.\n\npackage p\n"}
	res, _, _ := lintCase(t, lintRows(), maps.Clone(files), oneSet, func([]string) tools.Output { return tools.Output{Code: 3, Stderr: "boom\n"} })
	if res.Outcome != checks.Error || res.Note != "golangci-lint could not run; 1 generated file not linted" {
		t.Errorf("a run that could not run: %+v", res)
	}
	files["go.mod"] = "module example.com/m\n\ngo 1.26.0\n"
	r, err := repo.Load(floortest.WriteModule(t, files))
	if err != nil {
		t.Fatal(err)
	}
	// The tool's file is not placed, and the stand-in go install makes nothing.
	g := tools.Go{Dir: r.Modules[0].Dir, Toolchain: "go1.27.3", Exec: func(context.Context, string, []string, []string) tools.Output { return tools.Output{} }}
	res = checks.Lint.Run(context.Background(), checks.Input{
		Shared: checks.Shared{Ledger: lintRows(), Tools: tools.Pinned{Dir: floortest.ToolsDir(t)}, CacheDir: t.TempDir()},
		Module: r.Modules[0], Go: g, Tags: oneSet,
	})
	if res.Outcome != checks.Error || res.Note != "golangci-lint could not be had; 1 generated file not linted" {
		t.Errorf("a tool that could not be had: %+v", res)
	}
}

// TestARowIssueBesideAnIssueThatIsNotARule: one issue that is not a rule makes the whole run one that
// could not run, so the row's issue beside it is not a finding.
func TestARowIssueBesideAnIssueThatIsNotARule(t *testing.T) {
	errcheck := issue{FromLinter: "errcheck", Text: "Error return value is not checked"}
	errcheck.Pos.Filename, errcheck.Pos.Line = "a.go", 1
	govet := issue{FromLinter: "govet", Text: "printf: bad verb"}
	govet.Pos.Filename, govet.Pos.Line = "a.go", 2
	res, _, folder := lintCase(t, lintRows(), map[string]string{"a.go": "package p\n"}, oneSet, func([]string) tools.Output {
		return tools.Output{Code: 1, Stdout: document(t, errcheck, govet)}
	})
	want := []string{"golangci-lint run reported what is not a finding of a rule of this floor:", "  govet: printf: bad verb", folderLine(folder)}
	if res.Outcome != checks.Error || len(res.Groups) != 0 || !slices.Equal(res.Text, want) {
		t.Fatalf("%+v", res)
	}
}

// TestTheFolderLineAfterEachRunThatCouldNotRun: each run that could not run ends with the line that
// names the tool's folder.
func TestTheFolderLineAfterEachRunThatCouldNotRun(t *testing.T) {
	res, _, folder := lintCase(t, lintRows(), map[string]string{"a.go": "package p\n"}, repo.TagPlan{Sets: [][]string{{}, {"x"}}},
		func([]string) tools.Output { return tools.Output{Code: 3, Stderr: "boom\n"} })
	want := []string{
		"golangci-lint run exited with 3:", "  boom", folderLine(folder),
		"golangci-lint run --build-tags x exited with 3:", "  boom", folderLine(folder),
	}
	if res.Outcome != checks.Error || res.Note != "golangci-lint could not run" || !slices.Equal(res.Text, want) {
		t.Fatalf("%+v", res)
	}
}
