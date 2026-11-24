package checks_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/tools"
)

// input loads the module in dir and gives a check what the runner would: its toolchain, its Go
// command with env, and its tag plan.
func input(t *testing.T, dir string, env []string) checks.Input {
	t.Helper()
	r, err := repo.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	m := r.Modules[0]
	c := repo.ChooseToolchain(m.GoMod, ledger.Embedded().SupportedGoReleases)
	if c.Toolchain == "" {
		t.Fatalf("module refused: %q", c.Refusals)
	}
	return checks.Input{
		Shared: checks.Shared{Env: env, Host: repo.Host(), Dir: dir},
		Module: m,
		Go:     tools.Go{Dir: m.Dir, Toolchain: c.Toolchain, Env: env},
		Tags:   repo.DiscoverTags(m, c.Toolchain),
	}
}

func TestTidyPassesOnTheCleanModule(t *testing.T) {
	dir := floortest.Fixture(t, "clean")
	r := checks.Tidy.Run(context.Background(), input(t, dir, floortest.Env(t)))
	if r.Outcome != checks.OK || r.Note != "" || len(r.Groups) != 0 {
		t.Fatalf("Tidy = %+v", r)
	}
}

func TestTidyFailsOnARequirementNoPackageImports(t *testing.T) {
	dir := floortest.Fixture(t, "tidy")
	r := checks.Tidy.Run(context.Background(), input(t, dir, floortest.Env(t)))
	if r.Outcome != checks.Fail || r.Note != "go.mod not tidy, fixable with: go tool floor fix" {
		t.Fatalf("Tidy = %+v", r)
	}
	g := r.Groups[0]
	if g.Rule != "tidy" || g.Count != 1 || !slices.Contains(g.Lines, "diff current/go.mod tidy/go.mod") || !slices.Contains(g.Lines, "-require example.com/dep v0.0.0") {
		t.Fatalf("group = %+v", g)
	}
}

func TestTidyCouldNotRun(t *testing.T) {
	tests := []struct {
		out   tools.Output
		first string
	}{
		{tools.Output{Code: 1, Stderr: "go: updates to go.mod needed\n"}, "go mod tidy -diff exited with 1:"},
		{tools.Output{Code: 2, Stderr: "flag provided but not defined: -diff\n"}, "go mod tidy -diff exited with 2:"},
		{tools.Output{Code: -1, Err: errors.New("signal: killed")}, "go mod tidy -diff could not start or was stopped: signal: killed"},
		{tools.Output{Code: 0, Stdout: "x\n"}, "go mod tidy -diff exited with 0:"},
	}
	for _, tt := range tests {
		in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
		in.Go.Exec = func(context.Context, string, []string, []string) tools.Output { return tt.out }
		r := checks.Tidy.Run(context.Background(), in)
		if r.Outcome != checks.Error || r.Note != "go mod tidy -diff could not run" || r.Text[0] != tt.first {
			t.Errorf("Tidy with %+v = %+v", tt.out, r)
		}
	}
	in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
	in.Go.Exec = func(context.Context, string, []string, []string) tools.Output {
		return tools.Output{Code: 1, Stderr: "go: updates to go.mod needed\n"}
	}
	if r := checks.Tidy.Run(context.Background(), in); !slices.Equal(r.Text, []string{"go mod tidy -diff exited with 1:", "  go: updates to go.mod needed"}) {
		t.Errorf("Text = %q", r.Text)
	}
	// An empty line that the command printed stays an empty line, with no spaces.
	in.Go.Exec = func(context.Context, string, []string, []string) tools.Output {
		return tools.Output{Code: 2, Stderr: "go: first\n\ngo: second\n"}
	}
	if r := checks.Tidy.Run(context.Background(), in); !slices.Equal(r.Text, []string{"go mod tidy -diff exited with 2:", "  go: first", "", "  go: second"}) {
		t.Errorf("Text with an empty line = %q", r.Text)
	}
}

// TestTidyNamesTheFilesOfItsDiff reads which files a diff names from its headers, and takes a diff
// that begins with no header the Go command writes as one that could not run.
func TestTidyNamesTheFilesOfItsDiff(t *testing.T) {
	sum := "diff current/go.sum tidy/go.sum\n--- current/go.sum\n+++ tidy/go.sum\n@@ -1 +0,0 @@\n-x v1.0.0 h1:=\n\n"
	mod := "diff current/go.mod tidy/go.mod\n--- current/go.mod\n+++ tidy/go.mod\n@@ -1 +0,0 @@\n-require x v1.0.0\n"
	tests := []struct {
		stdout  string
		outcome checks.Outcome
		note    string
		count   int
	}{
		{sum, checks.Fail, "go.sum not tidy, fixable with: go tool floor fix", 1},
		{mod + sum, checks.Fail, "go.mod and go.sum not tidy, fixable with: go tool floor fix", 2},
		{"diff current/go.work tidy/go.work\n", checks.Error, "go mod tidy -diff could not run", 0},
	}
	for _, tt := range tests {
		in := input(t, floortest.Fixture(t, "clean"), floortest.Env(t))
		in.Go.Exec = func(context.Context, string, []string, []string) tools.Output {
			return tools.Output{Code: 1, Stdout: tt.stdout}
		}
		r := checks.Tidy.Run(context.Background(), in)
		if r.Outcome != tt.outcome || r.Note != tt.note {
			t.Errorf("Tidy with %q = %+v", tt.stdout, r)
			continue
		}
		if tt.outcome != checks.Fail {
			continue
		}
		if len(r.Groups) != 1 || len(r.Groups[0].Lines) == 0 {
			t.Errorf("Tidy with %q gave the groups %+v; want one with lines", tt.stdout, r.Groups)
			continue
		}
		if g := r.Groups[0]; g.Count != tt.count || g.Lines[len(g.Lines)-1] == "" {
			t.Errorf("Tidy with %q gave the groups %+v; want one of count %d with no empty line at the end", tt.stdout, r.Groups, tt.count)
		}
	}
}

func TestTidyFix(t *testing.T) {
	tests := []struct {
		name          string
		writeMod      bool
		writeSum      bool
		code          int
		outcome       checks.Outcome
		note, textTop string
	}{
		{"nothing to change", false, false, 0, checks.OK, "nothing to change", ""},
		{"go.mod", true, false, 0, checks.OK, "changed go.mod", ""},
		{"go.sum", false, true, 0, checks.OK, "changed go.sum", ""},
		{"both", true, true, 0, checks.OK, "changed go.mod and go.sum", ""},
		{"a failure", false, false, 1, checks.Error, "go mod tidy could not run", "go mod tidy exited with 1:"},
	}
	for _, tt := range tests {
		dir := floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/m\n\ngo 1.26.0\n"})
		var argv []string
		g := tools.Go{Dir: dir, Toolchain: "go1.27.3", Exec: func(_ context.Context, _ string, _ []string, a []string) tools.Output {
			argv = a
			if tt.writeMod {
				_ = os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/m\n\ngo 1.26.0\n\nrequire example.com/x v1.0.0\n"), 0o644)
			}
			if tt.writeSum {
				_ = os.WriteFile(filepath.Join(dir, "go.sum"), []byte("example.com/x v1.0.0/go.mod h1:x=\n"), 0o644)
			}
			return tools.Output{Code: tt.code, Stderr: "go: downloading example.com/x v1.0.0\n"}
		}}
		res := checks.Tidy.Fix(context.Background(), checks.Input{Module: &repo.Module{Path: ".", Dir: dir}, Go: g})
		if !slices.Equal(argv, []string{"go", "mod", "tidy"}) || res.Outcome != tt.outcome || res.Note != tt.note ||
			(tt.textTop == "") != (len(res.Text) == 0) || (tt.textTop != "" && res.Text[0] != tt.textTop) {
			t.Errorf("%s: ran %q, %+v", tt.name, argv, res)
		}
	}
	// A go.mod that is a symbolic link is left as it is: go mod tidy would write through it (tried
	// on go1.26.0 and go1.27.3).
	dir := floortest.WriteModule(t, map[string]string{"real.mod": "module example.com/m\n\ngo 1.26.0\n"})
	if err := os.Symlink("real.mod", filepath.Join(dir, "go.mod")); err != nil {
		t.Skipf("this system refuses a symbolic link: %v", err)
	}
	g := tools.Go{Dir: dir, Toolchain: "go1.27.3", Exec: func(context.Context, string, []string, []string) tools.Output {
		t.Fatal("go mod tidy ran on a go.mod that is a symbolic link")
		return tools.Output{}
	}}
	res := checks.Tidy.Fix(context.Background(), checks.Input{Module: &repo.Module{Path: ".", Dir: dir}, Go: g})
	if res.Outcome != checks.OK || res.Note != "go.mod left as it is (not a regular file)" || len(res.Text) != 0 {
		t.Fatalf("a go.mod that is a symbolic link: %+v", res)
	}
}
