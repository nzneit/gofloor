package tools_test

import (
	"context"
	"debug/buildinfo"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/tools"
)

// TestBothToolsBuildAndRun: built with no network under the toolchain under test, each tool runs;
// golangci-lint names the Go that built it, and debug/buildinfo.ReadFile of each tool's file gives
// GoVersion equal to the toolchain under test (T1; H8, finding 7: govulncheck's Go: line names the
// Go on its PATH).
func TestBothToolsBuildAndRun(t *testing.T) {
	tc := floortest.Toolchain(t)
	p := tools.Pinned{Dir: builtTools(t)}
	l := ledger.Embedded()
	golangci, _ := l.Tool("golangci-lint")
	vuln, _ := l.Tool("govulncheck")
	g := moduleGo(t, floortest.Env(t))
	out, err := p.Run(context.Background(), g, golangci, "version")
	if err != nil || out.Code != 0 || !strings.Contains(out.Stdout, "golangci-lint has version 2.15.0 built with "+tc) {
		t.Errorf("golangci-lint version: %+v, %v", out, err)
	}
	out, err = p.Run(context.Background(), g, vuln, "-version")
	if err != nil || out.Code != 0 || !strings.Contains(out.Stdout, "Scanner: govulncheck@v1.10.0") {
		t.Errorf("govulncheck -version: %+v, %v", out, err)
	}
	for _, tool := range []ledger.Tool{golangci, vuln} {
		file := filepath.Join(p.Folder(g, tool), tool.Name+exe())
		if bi, err := buildinfo.ReadFile(file); err != nil || bi.GoVersion != tc {
			t.Errorf("%s: built with %+v, %v; want %s", tool.Name, bi, err, tc)
		}
	}
}

// TestABuildWithNoProxyFails: with GOPROXY=off a tool that is not built cannot be had, though its
// modules are cached: go install asks whether the module is deprecated (T1c). This is the case that
// G7 names.
func TestABuildWithNoProxyFails(t *testing.T) {
	golangci, _ := ledger.Embedded().Tool("golangci-lint")
	g := moduleGo(t, floortest.Env(t))
	_, err := tools.Build(context.Background(), g, t.TempDir(), golangci)
	if err == nil || !strings.Contains(err.Error(), "module lookup disabled by GOPROXY=off") {
		t.Fatalf("err %v", err)
	}
}

// TestEachToolsToolchainIsItsModuleFilesGoLine is the test of 9.2: a row's toolchain is the go line
// of its tool's module file (H6, item 9; G55).
func TestEachToolsToolchainIsItsModuleFilesGoLine(t *testing.T) {
	for _, tool := range ledger.Embedded().Tools {
		g := tools.Go{Dir: t.TempDir(), Toolchain: floortest.Toolchain(t), Env: floortest.Env(t, floortest.ToolProxy(t)...)}
		out := g.Plain(context.Background(), "list", "-m", "-f", "{{.GoVersion}}", tool.Module+"@"+tool.Version)
		got, ok := repo.ToolchainOf(strings.TrimSpace(out.Stdout))
		if out.Code != 0 || !ok || got != tool.Toolchain {
			t.Errorf("%s: go list printed %+v; the ledger says %s", tool.Name, out, tool.Toolchain)
		}
	}
}

// TestGolangciLintsTargetIsTheToolchain is the test of 8, mechanic 2 (G54): for each go.mod form
// gofloor accepts and this machine can run, the target golangci-lint takes equals the toolchain
// gofloor sets. The target is seen as GOSECGOVERSION in the environment of the go commands
// golangci-lint starts after its first (H2, item 8), recorded by a stand-in go: this test binary,
// put first on PATH through a fake answer to go env GOROOT. The Go command's own choice is plan 1's
// TestChoiceMatchesTheGoCommand.
func TestGolangciLintsTargetIsTheToolchain(t *testing.T) {
	tc := floortest.Toolchain(t)
	p := tools.Pinned{Dir: builtTools(t)}
	golangci, _ := ledger.Embedded().Tool("golangci-lint")
	realRoot := tools.Go{Dir: t.TempDir(), Toolchain: tc, Env: floortest.Env(t)}.Plain(context.Background(), "env", "GOROOT")
	if realRoot.Code != 0 {
		t.Fatalf("go env GOROOT: %+v", realRoot)
	}
	realGo := filepath.Join(strings.TrimSpace(realRoot.Stdout), "bin", "go"+exe())
	fakeRoot := t.TempDir()
	standIn(t, filepath.Join(fakeRoot, "bin", "go"+exe())) // a link to, or on Windows a copy of, os.Executable()
	config := filepath.Join(t.TempDir(), "config.json")
	writeFile(t, config, `{"version":"2","run":{"allow-parallel-runners":true},"linters":{"default":"none","enable":["errcheck"]},"output":{"formats":{"json":{"path":"stdout"}},"show-stats":false}}`)
	minor, patch, _ := strings.Cut(strings.TrimPrefix(tc, "go1."), ".")
	goMods := []string{"module m\n\ngo " + strings.TrimPrefix(tc, "go") + "\n"}
	if tc != "go1.26.0" {
		goMods = append(goMods, "module m\n\ngo 1.26.0\n\ntoolchain "+tc+"\n")
	}
	if patch == "0" {
		goMods = append(goMods, "module m\n\ngo 1."+minor+"\n")
	}
	for _, goMod := range goMods {
		gm, err := repo.ParseGoMod([]byte(goMod))
		if err != nil {
			t.Fatal(err)
		}
		choice := repo.ChooseToolchain(gm, ledger.Embedded().SupportedGoReleases)
		log := filepath.Join(t.TempDir(), "log")
		dir := floortest.WriteModule(t, map[string]string{"go.mod": goMod, "main.go": "package main\n\nfunc main() {}\n"})
		g := tools.Go{Dir: dir, Toolchain: choice.Toolchain, Env: floortest.Env(t, "FLOOR_TEST_STANDIN_LOG="+log, "FLOOR_TEST_REAL_GO="+realGo),
			Exec: func(ctx context.Context, d string, env []string, argv []string) tools.Output {
				if slices.Equal(argv, []string{"go", "env", "GOROOT"}) {
					return tools.Output{Stdout: fakeRoot + "\n"}
				}
				return tools.RealExec(ctx, d, env, argv)
			}}
		out, err := p.Run(context.Background(), g, golangci, "run", "--config", config, "./...")
		if err != nil || out.Code != 0 {
			t.Fatalf("%q: golangci-lint run: %+v, %v", goMod, out, err)
		}
		var targets []string
		for _, line := range strings.Split(readFile(t, log), "\n") {
			if v, ok := strings.CutPrefix(line, "GOSECGOVERSION="); ok {
				targets = append(targets, v)
			}
		}
		if len(targets) == 0 {
			t.Fatalf("%q: no go command that golangci-lint started recorded a target; log:\n%s", goMod, readFile(t, log))
		}
		for _, v := range targets {
			if got, ok := repo.ToolchainOf(v); !ok || got != choice.Toolchain {
				t.Errorf("%q: golangci-lint's target %q, gofloor's toolchain %s", goMod, v, choice.Toolchain)
			}
		}
	}
}

// TestFetchHintNamesEachPin: FetchHint repeats the ledger's pins, so each tool's package, an @ and
// its version stand in it.
func TestFetchHintNamesEachPin(t *testing.T) {
	for _, tool := range ledger.Embedded().Tools {
		if pin := tool.Package + "@" + tool.Version; !strings.Contains(floortest.FetchHint, pin) {
			t.Errorf("FetchHint does not name %s:\n%s", pin, floortest.FetchHint)
		}
	}
}

// TestGolangciLintNamesFilesThroughTheModulesLink: in a module reached through a symbolic link,
// with this process's PWD naming another folder, golangci-lint's absolute file names lie under the
// link's path, the form in which gofloor names the module's folder.
func TestGolangciLintNamesFilesThroughTheModulesLink(t *testing.T) {
	p := tools.Pinned{Dir: builtTools(t)}
	golangci, _ := ledger.Embedded().Tool("golangci-lint")
	g := moduleGo(t, floortest.Env(t, "PWD="+t.TempDir()))
	writeFile(t, filepath.Join(g.Dir, "main.go"), "package main\n\nimport \"os\"\n\nfunc main() {\n\tos.Remove(\"x\")\n}\n")
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(g.Dir, link); err != nil {
		t.Skipf("a symbolic link cannot be made here (%v), so a module reached through one cannot be tried", err)
	}
	g.Dir = link
	config := filepath.Join(t.TempDir(), "config.json")
	writeFile(t, config, `{"version":"2","run":{"allow-parallel-runners":true},"linters":{"default":"none","enable":["errcheck"]},"output":{"formats":{"json":{"path":"stdout"}},"show-stats":false,"path-mode":"abs"}}`)
	out, err := p.Run(context.Background(), g, golangci, "run", "--config", config, "./...")
	if err != nil || out.Code != 1 {
		t.Fatalf("golangci-lint run: %+v, %v", out, err)
	}
	var doc struct {
		Issues []struct {
			FromLinter string
			Pos        struct{ Filename string }
		}
	}
	if err := json.Unmarshal([]byte(out.Stdout), &doc); err != nil || len(doc.Issues) != 1 || doc.Issues[0].FromLinter != "errcheck" {
		t.Fatalf("document %q: %+v, %v", out.Stdout, doc, err)
	}
	if got, want := doc.Issues[0].Pos.Filename, filepath.Join(link, "main.go"); got != want {
		t.Errorf("Pos.Filename %q, want %q, under the link", got, want)
	}
}
