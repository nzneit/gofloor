package scaffold

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitWritesEveryFile(t *testing.T) {
	dir := t.TempDir()
	res := Init(dir, dir, dir, true)
	want := []string{"AGENTS.md", "CLAUDE.md", ".gitattributes", "floor.json", ".github/workflows/floor.yml", ".github/dependabot.yml"}
	if len(res.Wrote) != len(want) || len(res.Skipped) != 0 || len(res.Failed) != 0 {
		t.Fatalf("Init = %+v", res)
	}
	for i, p := range want {
		if res.Wrote[i].Display != p {
			t.Errorf("entry %d is %q, want %q", i, res.Wrote[i].Display, p)
		}
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(p)))
		if err != nil {
			t.Fatal(err)
		}
		if i < 4 && string(data) != []string{AgentsMD, ClaudeMD, GitAttributes, FloorJSON}[i] {
			t.Errorf("%s does not hold the text of %d", p, i)
		}
	}
}

// TestInitFromASubfolder: a command that ran in a folder below the module writes the files at the
// module and names them from that folder (rule 6).
func TestInitFromASubfolder(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	res := Init(root, root, filepath.Join(root, "sub"), true)
	want := []string{"../AGENTS.md", "../CLAUDE.md", "../.gitattributes", "../floor.json", "../.github/workflows/floor.yml", "../.github/dependabot.yml"}
	if len(res.Wrote) != len(want) || len(res.Skipped) != 0 || len(res.Failed) != 0 {
		t.Fatalf("Init = %+v", res)
	}
	for i, p := range want {
		if res.Wrote[i].Display != p {
			t.Errorf("entry %d is %q, want %q", i, res.Wrote[i].Display, p)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "AGENTS.md")); err != nil {
		t.Errorf("the files are not at the module's folder: %v", err)
	}
}

func TestInitASecondTimeSkipsEveryFile(t *testing.T) {
	dir := t.TempDir()
	if res := Init(dir, dir, dir, true); len(res.Wrote) != 6 {
		t.Fatalf("the first Init = %+v, want six files written", res)
	}
	changed := filepath.Join(dir, "AGENTS.md")
	if err := os.WriteFile(changed, []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	res := Init(dir, dir, dir, true)
	want := []string{"AGENTS.md", "CLAUDE.md", ".gitattributes", "floor.json", ".github/workflows/floor.yml", ".github/dependabot.yml"}
	if len(res.Wrote) != 0 || len(res.Failed) != 0 || len(res.Skipped) != len(want) {
		t.Fatalf("the second Init = %+v, want six skipped and none written", res)
	}
	for i, p := range want {
		if res.Skipped[i].Display != p {
			t.Errorf("entry %d is %q, want %q", i, res.Skipped[i].Display, p)
		}
	}
	if data, err := os.ReadFile(changed); err != nil || string(data) != "changed\n" {
		t.Errorf("the second Init overwrote AGENTS.md: %q, %v", data, err)
	}
	if err := os.Remove(changed); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "agents.md")
	if err := os.WriteFile(target, []byte("linked\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, changed); err != nil {
		t.Skipf("this system refuses a symbolic link at a file's path: %v", err)
	}
	res = Init(dir, dir, dir, true)
	if len(res.Wrote) != 0 || len(res.Failed) != 0 || len(res.Skipped) != len(want) {
		t.Fatalf("the third Init = %+v, want six skipped and none written", res)
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "linked\n" {
		t.Errorf("the third Init wrote through the link at AGENTS.md: %q, %v", data, err)
	}
}

func TestInitOnlyWritesWhatIsAbsent(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, ".gitattributes"), 0o755); err != nil {
		t.Fatal(err)
	}
	res := Init(dir, dir, dir, true)
	if len(res.Wrote) != 5 || len(res.Skipped) != 0 || len(res.Failed) != 1 {
		t.Fatalf("Init = %+v, want five written and one failed", res)
	}
	if got := res.Failed[0].Display; got != ".gitattributes" {
		t.Errorf("the failure is %q, want .gitattributes", got)
	}
	if res.Failed[0].Cause == "" {
		t.Error("the failure's Cause is empty, want the system's error")
	}
	want := []string{"AGENTS.md", "CLAUDE.md", "floor.json", ".github/workflows/floor.yml", ".github/dependabot.yml"}
	for i, p := range want {
		if res.Wrote[i].Display != p {
			t.Errorf("entry %d is %q, want %q", i, res.Wrote[i].Display, p)
		}
	}
}

func TestInitBelowTheGitRoot(t *testing.T) {
	root := t.TempDir()
	module := filepath.Join(root, "sub")
	if err := os.Mkdir(module, 0o755); err != nil {
		t.Fatal(err)
	}
	res := Init(module, root, root, true)
	if len(res.Wrote) != 4 || len(res.Skipped) != 0 || len(res.Failed) != 0 || len(res.AddByHand) != 2 {
		t.Fatalf("Init = %+v, want four written and two to add by hand", res)
	}
	for i, p := range []string{"sub/AGENTS.md", "sub/CLAUDE.md", "sub/.gitattributes", "sub/floor.json"} {
		if res.Wrote[i].Display != p {
			t.Errorf("entry %d is %q, want %q", i, res.Wrote[i].Display, p)
		}
	}
	for i, p := range []string{".github/workflows/floor.yml", ".github/dependabot.yml"} {
		if res.AddByHand[i].Display != p {
			t.Errorf("the add-by-hand entry %d is %q, want %q", i, res.AddByHand[i].Display, p)
		}
	}
	workflow := string(res.AddByHand[0].Data)
	for _, want := range []string{`        working-directory: "sub"`, `go-version-file: "sub/go.mod"`} {
		if !strings.Contains(workflow, want) {
			t.Errorf("the workflow lacks %q:\n%s", want, workflow)
		}
	}
	dependabot := string(res.AddByHand[1].Data)
	for _, want := range []string{
		"  - package-ecosystem: gomod\n    directory: \"/sub\"\n",
		"  - package-ecosystem: github-actions\n    directory: \"/\"\n",
	} {
		if !strings.Contains(dependabot, want) {
			t.Errorf("the Dependabot text lacks %q:\n%s", want, dependabot)
		}
	}
	if _, err := os.Stat(filepath.Join(root, ".github")); err == nil || !errors.Is(err, os.ErrNotExist) {
		t.Errorf("<gitRoot>/.github exists or cannot be read: %v", err)
	}
}

func TestInitInAModuleAboveTheGitRoot(t *testing.T) {
	module := t.TempDir()
	gitRoot := filepath.Join(module, "inner")
	if err := os.Mkdir(gitRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	res := Init(module, gitRoot, module, true)
	if len(res.Wrote) != 4 || len(res.Skipped) != 0 || len(res.Failed) != 0 || len(res.AddByHand) != 2 {
		t.Fatalf("Init = %+v, want four written and two to add by hand", res)
	}
	for i, p := range []string{"AGENTS.md", "CLAUDE.md", ".gitattributes", "floor.json"} {
		if res.Wrote[i].Display != p {
			t.Errorf("entry %d is %q, want %q", i, res.Wrote[i].Display, p)
		}
	}
	workflow := string(res.AddByHand[0].Data)
	for _, want := range []string{`working-directory: ".."`, `go-version-file: "../go.mod"`} {
		if !strings.Contains(workflow, want) {
			t.Errorf("the workflow lacks %q:\n%s", want, workflow)
		}
	}
	if dependabot := string(res.AddByHand[1].Data); !strings.Contains(dependabot, `directory: "/.."`) {
		t.Errorf("the Dependabot text lacks %q:\n%s", `directory: "/.."`, dependabot)
	}
	if _, err := os.Stat(filepath.Join(gitRoot, ".github")); err == nil || !errors.Is(err, os.ErrNotExist) {
		t.Errorf("<gitRoot>/.github exists or cannot be read: %v", err)
	}
}

// TestInitInAModulePathThatNeedsQuoting: a module path that holds a quote and a backslash is one
// YAML double-quoted scalar in both texts, with both escaped, and no folder is made (Z20).
func TestInitInAModulePathThatNeedsQuoting(t *testing.T) {
	const path = `a"b\c`
	for text, wants := range map[string][]string{
		string(Workflow(false, path)): {`working-directory: "a\"b\\c"`, `go-version-file: "a\"b\\c/go.mod"`},
		string(Dependabot(path)):      {`directory: "/a\"b\\c"`},
	} {
		for _, want := range wants {
			if !strings.Contains(text, want) {
				t.Errorf("the text lacks %q:\n%s", want, text)
			}
		}
	}
}

// readFile returns the bytes of the file under the package's folder and fails t when it cannot.
func readFile(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestTheWorkflowAndDependabotTexts: what Workflow and Dependabot build at the git root is the
// fixed text, and the strict and the nested forms differ from it in the lines of difference
// and in no other (Z28).
func TestTheWorkflowAndDependabotTexts(t *testing.T) {
	std, dep := readFile(t, "testdata/workflow.yml"), readFile(t, "testdata/dependabot.yml")
	if string(Workflow(false, "")) != std || string(Dependabot("")) != dep {
		t.Errorf("the texts at the git root are not the fixed texts:\n%s\n%s", Workflow(false, ""), Dependabot(""))
	}
	const weekly, daily = "    - cron: '23 6 * * 1'", "    - cron: '23 6 * * *'"
	if strings.Count(std, weekly) != 1 || strings.Replace(std, weekly, daily, 1) != string(Workflow(true, "")) {
		t.Errorf("the strict text differs from the standard text in another line than the cron line:\n%s", Workflow(true, ""))
	}
	const nested = "    defaults:\n      run:\n        working-directory: \"sub\"\n"
	for _, strict := range []bool{false, true} {
		got := strings.Replace(string(Workflow(strict, "sub")), nested, "", 1)
		if got == string(Workflow(strict, "sub")) || strings.Replace(got, `go-version-file: "sub/go.mod"`, "go-version-file: go.mod", 1) != string(Workflow(strict, "")) {
			t.Errorf("the nested text differs from the text at the git root in other lines than the four lines the nested form changes (strict %v):\n%s", strict, Workflow(strict, "sub"))
		}
	}
	if strings.Replace(string(Dependabot("sub")), `    directory: "/sub"`, `    directory: "/"`, 1) != dep {
		t.Errorf("the nested Dependabot text differs from the text at the git root in another line than the gomod directory:\n%s", Dependabot("sub"))
	}
}

// TestAYamlScalarKeepsItsLine: a module path that holds a line break, a tab or a
// carriage return is one double-quoted scalar, so each text keeps one line per
// line and no name can start a line of its choosing at column 0.
func TestAYamlScalarKeepsItsLine(t *testing.T) {
	path := "a\nb\tc\rd"
	workflow := string(Workflow(false, path))
	for _, want := range []string{
		`working-directory: "a\nb\tc\rd"`,
		`go-version-file: "a\nb\tc\rd/go.mod"`,
	} {
		if !strings.Contains(workflow, want) {
			t.Errorf("the workflow lacks %q:\n%q", want, workflow)
		}
	}
	dependabot := string(Dependabot("a\nb"))
	if want := `directory: "/a\nb"`; !strings.Contains(dependabot, want) {
		t.Errorf("the Dependabot file lacks %q:\n%q", want, dependabot)
	}
	for name, text := range map[string]string{"the workflow": workflow, "the Dependabot file": dependabot} {
		if strings.ContainsAny(text, "\t\r") {
			t.Errorf("%s holds a raw tab or carriage return:\n%q", name, text)
		}
	}
}

// TestTheInstructionFileNamesCrap: the item of the check crap is the instruction file's last, each
// line as the crap design's section 9 gives it (V21).
func TestTheInstructionFileNamesCrap(t *testing.T) {
	const tail = "  code to fix it. Report the output.\n" +
		"- `crap` names a function with too many branches for the share of it that tests\n" +
		"  run. Add tests that run those branches and check their results, or split the\n" +
		"  function. From 30 branches, split it.\n"
	if !strings.HasSuffix(AgentsMD, tail) {
		t.Errorf("AgentsMD does not end with the item of crap after its last item:\n%s", AgentsMD)
	}
}
