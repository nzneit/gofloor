package checks_test

import (
	"context"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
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
// reply(args after "run"). It returns the result and the argument lists golangci-lint got.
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
	p := tools.Pinned{Dir: t.TempDir()}
	tool, _ := l.Tool("golangci-lint")
	folder := p.Folder(g, tool)
	placeFile(t, filepath.Join(folder, tool.Name+exeSuffix()))
	res := checks.Lint.Run(context.Background(), checks.Input{
		Shared: checks.Shared{Ledger: l, Tools: p, CacheDir: t.TempDir()}, Module: r.Modules[0], Go: g, Tags: tags})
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
	want := [][]string{{"run", "--config", config, "./..."}, {"run", "--config", config, "--build-tags", "e2e", "./..."},
		{"run", "--config", config, "--build-tags", "a,b", "./..."}}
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

// TestLintAFinding: a relative file name is joined to the module's folder (G14).
func TestLintAFinding(t *testing.T) {
	res, _, _ := lintCase(t, lintRows(), map[string]string{"errcheck.go": "package p\n"}, oneSet,
		func([]string) tools.Output { return tools.Output{Code: 1, Stdout: recorded(t, "errcheck")} })
	want := checks.Result{Outcome: checks.Fail, Note: "1 finding", Groups: []checks.Group{{Rule: "errcheck", Count: 1,
		Findings: []checks.Finding{{Line: 7, Col: 14, Message: "Error return value of `os.WriteFile` is not checked"}}}}}
	if len(res.Groups) == 1 && len(res.Groups[0].Findings) == 1 {
		want.Groups[0].Findings[0].File = res.Groups[0].Findings[0].File
	}
	if !reflect.DeepEqual(res, want) || filepath.Base(res.Groups[0].Findings[0].File) != "errcheck.go" || !filepath.IsAbs(res.Groups[0].Findings[0].File) {
		t.Fatalf("%+v", res)
	}
}

// TestTheFixableCount: m counts the findings of formatter rows (G15, G40).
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
// that could not run, shown with how it ended, what it printed and the tool's folder (5, rule 10;
// G7; G13).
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
// one that could not run, with the issue's text shown (G13; H2, item 2).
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

// TestASuppressionThatMatchesNothing is H3, section 7: a report is a finding only when every set
// that compiles the file reports it (G19).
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
// nolintlint, and generated files are counted on the line (G18, G20, G21).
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

// TestLintWithNoCacheFolder is G6: error, with the cause, and nothing run or written.
func TestLintWithNoCacheFolder(t *testing.T) {
	ran := false
	res := checks.Lint.Run(context.Background(), checks.Input{
		Shared: checks.Shared{Ledger: lintRows(), Tools: tools.Pinned{Err: errors.New("neither $XDG_CACHE_HOME nor $HOME are defined")}},
		Module: &repo.Module{Path: ".", Dir: t.TempDir()}, Tags: oneSet,
		Go: tools.Go{Toolchain: "go1.27.3", Exec: func(context.Context, string, []string, []string) tools.Output { ran = true; return tools.Output{} }}})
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

// exeSuffix is the suffix of a built tool's file on this system: ".exe" on Windows, else "".
func exeSuffix() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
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
		Shared: checks.Shared{Ledger: lintRows(), Tools: tools.Pinned{Dir: t.TempDir()}, CacheDir: t.TempDir()},
		Module: r.Modules[0], Go: g, Tags: repo.TagPlan{Sets: [][]string{{}, {"x"}}}})
	if res.Outcome != checks.Error || res.Note != "golangci-lint could not be had" || installs != 1 || runs != 0 || len(res.Text) != 2 ||
		res.Text[0] != "golangci-lint v2.15.0 could not be built with go1.27.3" ||
		!strings.HasPrefix(res.Text[1], "  ") || !strings.Contains(res.Text[1], "golangci-lint") {
		t.Fatalf("%+v, installs %d, runs %d", res, installs, runs)
	}
}
