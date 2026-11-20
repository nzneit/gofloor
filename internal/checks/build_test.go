package checks_test

import (
	"context"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/tools"
)

// goMod returns the text of a go.mod for module with the go line go 1.26.0 and, as floortest.Fixture
// writes it (C15), the line toolchain <the toolchain under test> unless that toolchain is go1.26.0:
// go mod tidy removes a toolchain line equal to the go line, and go1.26.0 refuses such a go.mod
// with "go: updates to go.mod needed".
func goMod(t *testing.T, module string) string {
	t.Helper()
	text := "module " + module + "\n\ngo 1.26.0\n"
	if tc := floortest.Toolchain(t); tc != "go1.26.0" {
		text += "\ntoolchain " + tc + "\n"
	}
	return text
}

func TestBuildPassesOnTheCleanModule(t *testing.T) {
	r := checks.Build.Run(context.Background(), input(t, floortest.Fixture(t, "clean"), floortest.Env(t)))
	if r.Outcome != checks.OK || r.Note != "tag sets: none; integration" {
		t.Fatalf("Build = %+v", r)
	}
}

func TestBuildWritesNothingInTheModule(t *testing.T) {
	dir := floortest.Fixture(t, "clean")
	// list gives each path under dir and, for a file, its content.
	list := func() map[string]string {
		files := map[string]string{}
		if err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				files[p] = ""
				return err
			}
			data, err := os.ReadFile(p)
			files[p] = string(data)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return files
	}
	before := list()
	r := checks.Build.Run(context.Background(), input(t, dir, floortest.Env(t)))
	if r.Outcome != checks.OK {
		t.Fatalf("Build = %+v", r)
	}
	if after := list(); !maps.Equal(before, after) {
		t.Fatalf("build changed the module's files:\nbefore %q\nafter  %q", before, after)
	}
}

func TestBuildReportsAVetFinding(t *testing.T) {
	dir := floortest.Fixture(t, "build-vet")
	r := checks.Build.Run(context.Background(), input(t, dir, floortest.Env(t)))
	if r.Outcome != checks.Fail || r.Note != "2 findings; tag sets: none" || len(r.Groups) != 1 {
		t.Fatalf("Build = %+v", r)
	}
	g := r.Groups[0]
	f0, f1 := g.Findings[0], g.Findings[1]
	if g.Rule != "build" || g.Count != 2 ||
		f0.File != filepath.Join(dir, "main.go") || f0.Line != 19 || f0.Col != 13 || !strings.HasPrefix(f0.Message, "show passes lock by value") ||
		f1.Line != 26 || f1.Col != 7 || !strings.HasPrefix(f1.Message, "call of show copies lock value") {
		t.Fatalf("group = %+v", g)
	}
}

func TestBuildReportsACompileError(t *testing.T) {
	dir := floortest.Fixture(t, "build-compile")
	r := checks.Build.Run(context.Background(), input(t, dir, floortest.Env(t)))
	want := checks.Finding{File: filepath.Join(dir, "main.go"), Line: 6, Col: 14, Message: "undefined: greeting"}
	if r.Outcome != checks.Fail || r.Note != "1 finding; tag sets: none" || !reflect.DeepEqual(r.Groups[0].Findings, []checks.Finding{want}) {
		t.Fatalf("Build = %+v", r)
	}
}

func TestBuildRunsEachTagSetAndMergesFindings(t *testing.T) {
	in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
	in.Tags = repo.TagPlan{Sets: [][]string{{}, {"x", "y"}}}
	var argvs [][]string
	in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		argvs = append(argvs, argv)
		if argv[1] == "vet" {
			return tools.Output{Code: 1, Stderr: "# example.com/clean\n./main.go:3:2: the same finding\n"}
		}
		return tools.Output{}
	}
	r := checks.Build.Run(context.Background(), in)
	want := [][]string{
		{"go", "build", "-o", os.DevNull, "./..."},
		{"go", "vet", "./..."},
		{"go", "build", "-o", os.DevNull, "-tags", "x,y", "./..."},
		{"go", "vet", "-tags", "x,y", "./..."},
	}
	if !reflect.DeepEqual(argvs, want) {
		t.Fatalf("commands = %q, want %q", argvs, want)
	}
	if r.Outcome != checks.Fail || len(r.Groups[0].Findings) != 1 || r.Note != "1 finding; tag sets: none; x,y" {
		t.Fatalf("Build = %+v", r)
	}
}

func TestBuildRunsOnlyTheSetsOfThePlan(t *testing.T) {
	in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
	in.Tags = repo.TagPlan{Sets: [][]string{{"x"}}}
	var argvs [][]string
	in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		argvs = append(argvs, argv)
		return tools.Output{}
	}
	r := checks.Build.Run(context.Background(), in)
	want := [][]string{{"go", "build", "-o", os.DevNull, "-tags", "x", "./..."}, {"go", "vet", "-tags", "x", "./..."}}
	if !reflect.DeepEqual(argvs, want) || r.Outcome != checks.OK || r.Note != "tag sets: x" {
		t.Fatalf("commands %q, Build = %+v", argvs, r)
	}
}

func TestBuildWithoutPackages(t *testing.T) {
	in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
	in.Tags = repo.TagPlan{Uncompiled: 1}
	started := false
	in.Go.Exec = func(context.Context, string, []string, []string) tools.Output { started = true; return tools.Output{} }
	r := checks.Build.Run(context.Background(), in)
	if started || r.Outcome != checks.NotRun || r.Note != "no packages; 1 file not compiled for linux/amd64" {
		t.Fatalf("started %v, Build = %+v", started, r)
	}
}

// TestBuildReadsEachShapeOfFailure feeds the texts the Go command printed on 2026-11-19, the same
// under go1.27.3 and go1.26.0, for a malformed build line, an import cycle and two packages in
// one folder (M7), and the other shapes of a position line. The Go command names a file with a
// malformed build line by its base name only, so a name that no file or several files of the
// clean module carry gives no finding. @MODULE@ stands for the module's folder.
func TestBuildReadsEachShapeOfFailure(t *testing.T) {
	tests := []struct {
		stderr   string
		findings []checks.Finding // File relative to the module folder
		lines    []string
	}{
		{"main.go: parsing //go:build line: unexpected end of expression\n",
			[]checks.Finding{{File: "main.go", Message: "parsing //go:build line: unexpected end of expression"}}, nil},
		{"x.go: parsing //go:build line: unexpected end of expression\n",
			nil, []string{"x.go: parsing //go:build line: unexpected end of expression"}},
		{"package example.com/cycle/a\n\timports example.com/cycle/b from a.go\n\timports example.com/cycle/a from b.go: import cycle not allowed\n",
			nil, []string{"package example.com/cycle/a", "  imports example.com/cycle/b from a.go", "  imports example.com/cycle/a from b.go: import cycle not allowed"}},
		{"package example.com/testcycle/a\n\timports example.com/testcycle/b from a_test.go\n\timports example.com/testcycle/a from b.go: import cycle not allowed in test\n",
			nil, []string{"package example.com/testcycle/a", "  imports example.com/testcycle/b from a_test.go", "  imports example.com/testcycle/a from b.go: import cycle not allowed in test"}},
		{"found packages a (a.go) and b (b.go) in /m/twopkg\n",
			nil, []string{"found packages a (a.go) and b (b.go) in /m/twopkg"}},
		{"./main.go:11:14: not enough arguments in call to greeting\n\thave ()\n\twant (string)\n",
			[]checks.Finding{{File: "main.go", Line: 11, Col: 14, Message: "not enough arguments in call to greeting\n\thave ()\n\twant (string)"}}, nil},
		{"@MODULE@/other/x.go:3:2: undefined: y\n",
			[]checks.Finding{{File: "other/x.go", Line: 3, Col: 2, Message: "undefined: y"}}, nil},
		{"./main.go:3: missing return\n",
			[]checks.Finding{{File: "main.go", Line: 3, Message: "missing return"}}, nil},
		{"vet: ./main.go:3:2: undefined: y\n",
			[]checks.Finding{{File: "main.go", Line: 3, Col: 2, Message: "undefined: y"}}, nil},
		{"./main.go:3:2: undefined: y\n./main.go:13:2: too many errors\n",
			[]checks.Finding{{File: "main.go", Line: 3, Col: 2, Message: "undefined: y"}}, []string{"./main.go:13:2: too many errors"}},
		{"./main.go:3:2: undefined: y\n./main.go:4:2: internal compiler error: panic: boom\n",
			[]checks.Finding{{File: "main.go", Line: 3, Col: 2, Message: "undefined: y"}}, []string{"./main.go:4:2: internal compiler error: panic: boom"}},
	}
	for _, tt := range tests {
		in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
		in.Tags = repo.TagPlan{Sets: [][]string{{}}}
		stderr := strings.ReplaceAll(tt.stderr, "@MODULE@", in.Module.Dir)
		in.Go.Exec = func(context.Context, string, []string, []string) tools.Output {
			return tools.Output{Code: 1, Stderr: stderr}
		}
		r := checks.Build.Run(context.Background(), in)
		for i := range tt.findings {
			tt.findings[i].File = filepath.Join(in.Module.Dir, tt.findings[i].File)
		}
		if r.Outcome != checks.Fail || r.Note != "1 finding; tag sets: none" || r.Groups[0].Count != 1 ||
			!reflect.DeepEqual(r.Groups[0].Findings, tt.findings) || !slices.Equal(r.Groups[0].Lines, tt.lines) {
			t.Errorf("Build with %q = %+v", tt.stderr, r)
		}
	}
}

func TestBuildReportsAnImportCycle(t *testing.T) {
	dir := floortest.WriteModule(t, map[string]string{
		"go.mod": goMod(t, "example.com/cycle"),
		"a/a.go": "package a\n\nimport _ \"example.com/cycle/b\"\n",
		"b/b.go": "package b\n\nimport _ \"example.com/cycle/a\"\n",
	})
	r := checks.Build.Run(context.Background(), input(t, dir, floortest.Env(t)))
	if r.Outcome != checks.Fail || r.Groups[0].Count != 1 || !slices.Contains(r.Groups[0].Lines, "package example.com/cycle/a") {
		t.Fatalf("Build = %+v", r)
	}
}

// TestBuildReadsACompilerCrashAsCouldNotRun: a crashed compiler is not a defect of the code (M7).
func TestBuildReadsACompilerCrashAsCouldNotRun(t *testing.T) {
	in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
	in.Tags = repo.TagPlan{Sets: [][]string{{}}}
	in.Go.Exec = func(context.Context, string, []string, []string) tools.Output {
		return tools.Output{Code: 1, Stderr: "# example.com/clean\n./main.go:4:2: internal compiler error: panic: boom\n\ngoroutine 1 [running]:\n"}
	}
	r := checks.Build.Run(context.Background(), in)
	if r.Outcome != checks.Error || r.Note != "go build could not run" || !slices.Contains(r.Text, "  ./main.go:4:2: internal compiler error: panic: boom") {
		t.Fatalf("Build = %+v", r)
	}
}

// TestBuildShowsACommandThatCouldNotRunBesideFindings: when one tag set gives a finding, a command of
// another that could not run still shows how it ended and what it printed (5, rule 10).
func TestBuildShowsACommandThatCouldNotRunBesideFindings(t *testing.T) {
	in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
	in.Tags = repo.TagPlan{Sets: [][]string{{}, {"x"}, {"y"}}}
	in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		switch {
		case slices.Contains(argv, "x"):
			return tools.Output{Code: 2, Stderr: "go: something\n"}
		case slices.Contains(argv, "y"):
			return tools.Output{Code: -1, Err: errors.New("signal: killed")}
		}
		return tools.Output{Code: 1, Stderr: "./main.go:3:2: undefined: y\n"}
	}
	r := checks.Build.Run(context.Background(), in)
	want := []string{
		"go build -o " + os.DevNull + " -tags x ./... exited with 2:",
		"  go: something",
		"go build -o " + os.DevNull + " -tags y ./... could not start or was stopped: signal: killed",
	}
	if r.Outcome != checks.Fail || r.Note != "1 finding; tag sets: none; x; y" || !slices.Equal(r.Groups[0].Lines, want) {
		t.Fatalf("Build = %+v", r)
	}
}

func TestBuildReportsAnImportCycleClosedByATest(t *testing.T) {
	dir := floortest.WriteModule(t, map[string]string{
		"go.mod":      goMod(t, "example.com/testcycle"),
		"a/a.go":      "package a\n",
		"a/a_test.go": "package a\n\nimport _ \"example.com/testcycle/b\"\n",
		"b/b.go":      "package b\n\nimport _ \"example.com/testcycle/a\"\n",
	})
	r := checks.Build.Run(context.Background(), input(t, dir, floortest.Env(t)))
	if r.Outcome != checks.Fail || r.Groups[0].Count != 1 ||
		!slices.Contains(r.Groups[0].Lines, "  imports example.com/testcycle/a from b.go: import cycle not allowed in test") {
		t.Fatalf("Build = %+v", r)
	}
}

func TestBuildReportsAMalformedBuildLineInASubfolder(t *testing.T) {
	dir := floortest.WriteModule(t, map[string]string{
		"go.mod":   goMod(t, "example.com/badsub"),
		"a.go":     "package p\n",
		"sub/x.go": "//go:build linux &&\n\npackage sub\n",
	})
	r := checks.Build.Run(context.Background(), input(t, dir, floortest.Env(t)))
	want := checks.Finding{File: filepath.Join(dir, "sub", "x.go"), Message: "parsing //go:build line: unexpected end of expression"}
	if r.Outcome != checks.Fail || !reflect.DeepEqual(r.Groups[0].Findings, []checks.Finding{want}) {
		t.Fatalf("Build = %+v", r)
	}
}

// TestBuildDoesNotGuessWhichFileHasAMalformedBuildLine: two files share the base name the Go command
// prints, so build names neither and shows the line as printed.
func TestBuildDoesNotGuessWhichFileHasAMalformedBuildLine(t *testing.T) {
	dir := floortest.WriteModule(t, map[string]string{
		"go.mod":    goMod(t, "example.com/badtwo"),
		"a.go":      "package p\n",
		"sub1/x.go": "//go:build linux &&\n\npackage sub1\n",
		"sub2/x.go": "//go:build linux &&\n\npackage sub2\n",
	})
	r := checks.Build.Run(context.Background(), input(t, dir, floortest.Env(t)))
	if r.Outcome != checks.Fail || r.Groups[0].Count != 1 || r.Groups[0].Findings != nil ||
		!slices.Equal(r.Groups[0].Lines, []string{"x.go: parsing //go:build line: unexpected end of expression"}) {
		t.Fatalf("Build = %+v", r)
	}
}

func TestBuildReportsAMalformedBuildLine(t *testing.T) {
	dir := floortest.WriteModule(t, map[string]string{
		"go.mod": goMod(t, "example.com/badbuild"),
		"a.go":   "package p\n",
		"x.go":   "//go:build linux &&\n\npackage p\n",
	})
	r := checks.Build.Run(context.Background(), input(t, dir, floortest.Env(t)))
	want := checks.Finding{File: filepath.Join(dir, "x.go"), Message: "parsing //go:build line: unexpected end of expression"}
	if r.Outcome != checks.Fail || !reflect.DeepEqual(r.Groups[0].Findings, []checks.Finding{want}) {
		t.Fatalf("Build = %+v", r)
	}
}

func TestBuildCouldNotRun(t *testing.T) {
	for _, out := range []tools.Output{
		{Code: 1, Stderr: "go: example.com/x@v1.0.0: dial tcp: lookup proxy.golang.org: no such host\n"},
		{Code: 2, Stderr: "go: unknown flag -o\n"},
	} {
		in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
		in.Go.Exec = func(context.Context, string, []string, []string) tools.Output { return out }
		r := checks.Build.Run(context.Background(), in)
		if r.Outcome != checks.Error || r.Note != "go build could not run" || !strings.HasPrefix(r.Text[0], "go build -o ") {
			t.Errorf("Build with %+v = %+v", out, r)
		}
	}
	// gofloor found packages and the Go command did not: the two disagree, which must be loud (M6).
	in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
	in.Go.Exec = func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		if argv[1] == "vet" {
			return tools.Output{Code: 1, Stderr: "no packages to vet\n"}
		}
		return tools.Output{}
	}
	if r := checks.Build.Run(context.Background(), in); r.Outcome != checks.Error || r.Note != "go vet could not run" {
		t.Errorf("Build when go vet sees no packages = %+v", r)
	}
}

func TestBuildNoteCountsTheFilesNoTagSetCompiles(t *testing.T) {
	for n, want := range map[int]string{1: "tag sets: none; 1 file not compiled for linux/amd64", 3: "tag sets: none; 3 files not compiled for linux/amd64"} {
		in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
		in.Tags = repo.TagPlan{Sets: [][]string{{}}, Uncompiled: n}
		in.Go.Exec = func(context.Context, string, []string, []string) tools.Output { return tools.Output{} }
		if r := checks.Build.Run(context.Background(), in); r.Note != want {
			t.Errorf("Note = %q, want %q", r.Note, want)
		}
	}
}
