package main

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/scaffold"
)

// settingLine is the last line before the result of every run of init that reaches the files.
const settingLine = "To make the job floor required before a merge is a setting of the repository, which gofloor cannot make."

// noGitRootAbove skips t when a folder at or above dir holds .git: init would
// take that folder as the git root and print its two repository files for it,
// not write them at the module's folder.
func noGitRootAbove(t *testing.T, dir string) {
	t.Helper()
	for p := dir; ; p = filepath.Dir(p) {
		if _, err := os.Lstat(filepath.Join(p, ".git")); err == nil {
			t.Skipf("a .git at or above %s makes this case impossible here", p)
		}
		if filepath.Dir(p) == p {
			break
		}
	}
}

func TestInitWritesTheStartingFiles(t *testing.T) {
	dir := floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/r\n\n" + floortest.GoLines(t, "1.26.0")})
	noGitRootAbove(t, dir)
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "init")
	want := "wrote AGENTS.md\nwrote CLAUDE.md\nwrote .gitattributes\nwrote .github/workflows/floor.yml\nwrote .github/dependabot.yml\n\n" +
		"To make the job floor required before a merge is a setting of the repository, which gofloor cannot make.\n\nResult: DONE\n"
	if code != 0 || out != want {
		t.Fatalf("code %d, output\n%q\nwant\n%q", code, out, want)
	}
}

func TestInitStrictWritesTheSettings(t *testing.T) {
	dir := floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/r\n\n" + floortest.GoLines(t, "1.26.0")})
	noGitRootAbove(t, dir)
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "init", "--profile", "strict")
	want := "wrote AGENTS.md\nwrote CLAUDE.md\nwrote .gitattributes\nwrote floor.json\n" +
		"wrote .github/workflows/floor.yml\nwrote .github/dependabot.yml\n\n" +
		settingLine + "\n\nResult: DONE\n"
	if code != 0 || out != want {
		t.Fatalf("code %d, output\n%q\nwant\n%q", code, out, want)
	}
	data, err := os.ReadFile(filepath.Join(dir, "floor.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != scaffold.FloorJSON {
		t.Errorf("floor.json reads\n%q\nwant\n%q", data, scaffold.FloorJSON)
	}
}

func TestInitTakesNoArgument(t *testing.T) {
	usage := "       go tool floor init [--profile strict]\nValid checks: tidy, compromised, build, lint, deadexport, vulnerabilities, test, crap\n"
	tests := []struct{ args, want string }{
		{"init x", usage + "Result: ERROR (init takes no argument: \"x\")\n"},
		{"init strict", usage + "Result: ERROR (init takes no argument: \"strict\")\n"},
		{"init --profile strict extra", usage + "Result: ERROR (init takes no argument: \"extra\")\n"},
		{"init --profile", usage + "Result: ERROR (--profile takes one value, strict)\n"},
		{"init --profile standard", usage + "Result: ERROR (--profile names strict only: \"standard\")\n"},
		{"init -x", usage + "Result: ERROR (unknown flag \"-x\")\n"},
		{"init --profile=strict", usage + "Result: ERROR (unknown flag \"--profile=strict\")\n"},
	}
	for _, tt := range tests {
		if code, out := runFloor(t, t.TempDir(), ledger.Embedded(), floortest.Env(t), strings.Fields(tt.args)...); code != 2 || out != tt.want {
			t.Errorf("%s: code %d, output\n%q\nwant\n%q", tt.args, code, out, tt.want)
		}
	}
}

func TestInitTwiceSkipsEveryFile(t *testing.T) {
	dir := floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/r\n\n" + floortest.GoLines(t, "1.26.0")})
	noGitRootAbove(t, dir)
	wrote := "wrote AGENTS.md\nwrote CLAUDE.md\nwrote .gitattributes\nwrote .github/workflows/floor.yml\nwrote .github/dependabot.yml\n\n" +
		settingLine + "\n\nResult: DONE\n"
	if code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "init"); code != 0 || out != wrote {
		t.Fatalf("the first run: code %d, output\n%q\nwant\n%q", code, out, wrote)
	}
	before := floortest.Tree(t, dir)
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "init")
	want := "skipped AGENTS.md: it is already there\n" +
		"skipped CLAUDE.md: it is already there\n" +
		"skipped .gitattributes: it is already there\n" +
		"skipped .github/workflows/floor.yml: it is already there\n" +
		"skipped .github/dependabot.yml: it is already there\n\n" +
		settingLine + "\n\nResult: DONE\n"
	if code != 0 || out != want {
		t.Fatalf("the second run: code %d, output\n%q\nwant\n%q", code, out, want)
	}
	if after := floortest.Tree(t, dir); !maps.Equal(before, after) {
		t.Errorf("the second run changed the module's files:\nbefore %q\nafter  %q", before, after)
	}
}

func TestInitWhenAFolderStandsAtAFilePath(t *testing.T) {
	dir := floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/r\n\n" + floortest.GoLines(t, "1.26.0")})
	noGitRootAbove(t, dir)
	path := filepath.Join(dir, "AGENTS.md")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatalf("this system refuses a folder at a file's path: %v", err)
	}
	// The cause is this system's own error for the same call init makes.
	_, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err == nil {
		t.Fatal("a folder at the file's path can be opened for writing")
	}
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "init")
	want := "wrote CLAUDE.md\nwrote .gitattributes\nwrote .github/workflows/floor.yml\nwrote .github/dependabot.yml\n" +
		"could not write AGENTS.md: " + checks.Printable(err.Error()) + "\n\n" +
		settingLine + "\n\nResult: ERROR (AGENTS.md)\n"
	if code != 2 || out != want {
		t.Fatalf("code %d, output\n%q\nwant\n%q", code, out, want)
	}
}

func TestInitWritesTheFilesWhenTheGoModCannotBeRead(t *testing.T) {
	dir := floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/r\n\ngo 1.26.0\ngo 1.27.0\n"})
	noGitRootAbove(t, dir)
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "init")
	want := "wrote AGENTS.md\nwrote CLAUDE.md\nwrote .gitattributes\nwrote .github/workflows/floor.yml\nwrote .github/dependabot.yml\n\n" +
		settingLine + "\n\nResult: DONE\n"
	if code != 0 || out != want {
		t.Fatalf("code %d, output\n%q\nwant\n%q", code, out, want)
	}
}

func TestInitInAModuleBelowTheGitRoot(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".github", "workflows"), 0o755); err != nil {
		t.Fatal(err)
	}
	goMod := "module example.com/r\n\n" + floortest.GoLines(t, "1.26.0")
	sub := filepath.Join(root, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out := runFloor(t, sub, ledger.Embedded(), floortest.Env(t), "init")
	want := "wrote AGENTS.md\nwrote CLAUDE.md\nwrote .gitattributes\n\n" +
		"The module is not at the root of the git repository. Add these files by hand, at the root:\n\n" +
		"--- .github/workflows/floor.yml ---\n" + strings.TrimSuffix(string(scaffold.Workflow(false, "sub")), "\n") + "\n\n" +
		"--- .github/dependabot.yml ---\n" + strings.TrimSuffix(string(scaffold.Dependabot("sub")), "\n") + "\n\n" +
		settingLine + "\n\nResult: DONE\n"
	if code != 0 || out != want {
		t.Fatalf("code %d, output\n%q\nwant\n%q", code, out, want)
	}
	wantTree := map[string]string{
		root:                           "",
		sub:                            "",
		filepath.Join(root, ".git"):    "",
		filepath.Join(root, ".github"): "",
		filepath.Join(root, ".github", "workflows"): "",
		filepath.Join(sub, "go.mod"):                goMod,
		filepath.Join(sub, "AGENTS.md"):             scaffold.AgentsMD,
		filepath.Join(sub, "CLAUDE.md"):             scaffold.ClaudeMD,
		filepath.Join(sub, ".gitattributes"):        scaffold.GitAttributes,
	}
	if got := floortest.Tree(t, root); !maps.Equal(wantTree, got) {
		t.Errorf("the tree is\n%q\nwant\n%q", got, wantTree)
	}
}

func TestInitDoesNotOverwriteTheSettings(t *testing.T) {
	const settings = "{\n  \"profile\": \"standard\"\n}\n"
	dir := floortest.WriteModule(t, map[string]string{
		"go.mod":     "module example.com/r\n\n" + floortest.GoLines(t, "1.26.0"),
		"floor.json": settings,
	})
	noGitRootAbove(t, dir)
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "init", "--profile", "strict")
	want := "wrote AGENTS.md\nwrote CLAUDE.md\nwrote .gitattributes\n" +
		"wrote .github/workflows/floor.yml\nwrote .github/dependabot.yml\n" +
		"skipped floor.json: it is already there\n\n" +
		settingLine + "\n\nResult: DONE\n"
	if code != 0 || out != want {
		t.Fatalf("code %d, output\n%q\nwant\n%q", code, out, want)
	}
	data, err := os.ReadFile(filepath.Join(dir, "floor.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != settings {
		t.Errorf("floor.json reads\n%q\nwant it unchanged\n%q", data, settings)
	}
}
