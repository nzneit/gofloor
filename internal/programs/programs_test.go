package programs

import (
	"encoding/json"
	"errors"
	"flag"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/tools"
)

// update writes the copy again from the nested module when the test runs with -update (V3).
var update = flag.Bool("update", false, "write testdata/deadexport from the nested module deadexport/")

// theCopy is the folder of the copy, from this package's folder.
var theCopy = filepath.Join("testdata", "deadexport")

// moduleFiles gives each regular file below dir by slash path, with its content; with renamed, a
// go.mod and a go.sum at dir's root are given as go.mod.txt and go.sum.txt (V2).
func moduleFiles(t *testing.T, dir string, renamed bool) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(rel)
		if renamed && (name == "go.mod" || name == "go.sum") {
			name += ".txt"
		}
		data, err := os.ReadFile(p)
		files[name] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// goOutput gives what go prints on standard output with args, run in t.TempDir() under
// floortest.Env(t, "GOTOOLCHAIN=local"), so that it looks no toolchain up and reaches no network.
// Fails t, with what go printed on standard error, when it does not exit 0.
func goOutput(t *testing.T, args ...string) []byte {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", args...)
	cmd.Dir = t.TempDir()
	cmd.Env = floortest.Env(t, "GOTOOLCHAIN=local")
	out, err := cmd.Output()
	if err != nil {
		var stderr []byte
		if exit, ok := errors.AsType[*exec.ExitError](err); ok {
			stderr = exit.Stderr
		}
		t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, stderr)
	}
	return out
}

// requirements gives the version of each module that the go.mod text at path requires, as
// go mod edit -json <path made absolute> prints them, run in t.TempDir() under
// floortest.Env(t, "GOTOOLCHAIN=local"); it reads a file of any name (run on 2026-12-11).
func requirements(t *testing.T, path string) map[string]string {
	t.Helper()
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	var mod struct {
		Require []struct {
			Path    string `json:"Path"`
			Version string `json:"Version"`
		} `json:"Require"`
	}
	if err := json.Unmarshal(goOutput(t, "mod", "edit", "-json", abs), &mod); err != nil {
		t.Fatalf("go mod edit -json %s: %v", abs, err)
	}
	versions := map[string]string{}
	for _, r := range mod.Require {
		versions[r.Path] = r.Version
	}
	return versions
}

// TestTheCopyIsTheNestedModule holds the copy equal to the nested module deadexport/, file for file,
// with its go.mod and go.sum named go.mod.txt and go.sum.txt; with -update it writes the copy again
// (D11; V2, V3).
func TestTheCopyIsTheNestedModule(t *testing.T) {
	want := moduleFiles(t, filepath.Join(floortest.ModuleRoot(t), "deadexport"), true)
	if *update {
		if err := os.RemoveAll(theCopy); err != nil {
			t.Fatal(err)
		}
		for name, content := range want {
			p := filepath.Join(theCopy, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return
	}
	got := moduleFiles(t, theCopy, false)
	var differ []string
	for name := range maps.Keys(want) {
		if g, ok := got[name]; !ok || g != want[name] {
			differ = append(differ, name)
		}
	}
	for name := range maps.Keys(got) {
		if _, ok := want[name]; !ok {
			differ = append(differ, name)
		}
	}
	if len(differ) > 0 {
		slices.Sort(differ)
		t.Fatalf("testdata/deadexport differs from deadexport/ in %s; write it with:\n  go test ./internal/programs -run TestTheCopyIsTheNestedModule -update", strings.Join(differ, ", "))
	}
}

// TestTheCopyBuildsVetsAndPassesItsTests builds DeadExport() as an adopter's gofloor does, runs it on
// the row's module (trial 13), where it finds Farewell alone, and then runs go vet and the program's
// own tests on the copy, under the toolchain under test (D11 (b); T1).
func TestTheCopyBuildsVetsAndPassesItsTests(t *testing.T) {
	env := floortest.Env(t, floortest.ToolProxy(t)...)
	tc := floortest.Toolchain(t)
	d := floortest.ToolsDir(t)
	file, err := tools.Pinned{Dir: d}.BuildEmbedded(t.Context(), tools.Go{Dir: d, Toolchain: tc, Env: env}, DeadExport())
	if err != nil {
		t.Fatal(err)
	}
	mod := floortest.WriteModule(t, map[string]string{
		"go.mod": "module example.com/deadexport\n\n" + floortest.GoLines(t, "1.26.0"),
		"main.go": `package main

import (
	"fmt"

	"example.com/deadexport/internal/greet"
)

func main() {
	fmt.Println(greet.Greeting("floor"))
}
`,
		"internal/greet/greet.go": `// Package greet builds the lines the program prints.
package greet

// Greeting returns the line the program prints.
func Greeting(name string) string {
	return "hello, " + name
}

// Farewell returns the line the program was meant to print on exit. Nothing
// calls it: the call in main was forgotten.
func Farewell(name string) string {
	return "goodbye, " + name
}
`,
		"internal/greet/greet_test.go": `package greet

import "testing"

func TestGreeting(t *testing.T) {
	if got := Greeting("floor"); got != "hello, floor" {
		t.Errorf("Greeting(%q) = %q, want %q", "floor", got, "hello, floor")
	}
}
`,
	})
	out, err := tools.Go{Dir: mod, Toolchain: tc, Env: env}.RunTool(t.Context(), file, "-tags=", "-root=example.com/deadexport", "./...")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Findings []struct {
			Name string `json:"name"`
			Line int    `json:"line"`
			Col  int    `json:"col"`
		} `json:"findings"`
	}
	if out.Code != 0 {
		t.Fatalf("deadexport exited with %d:\n%s", out.Code, strings.Join(out.Printed(), "\n"))
	}
	if err := json.Unmarshal([]byte(out.Stdout), &doc); err != nil {
		t.Fatalf("deadexport printed what does not decode: %v\n%s", err, out.Stdout)
	}
	if len(doc.Findings) != 1 || doc.Findings[0].Name != "Farewell" || doc.Findings[0].Line != 11 || doc.Findings[0].Col != 6 {
		t.Errorf("deadexport found %+v, want Farewell at 11:6 alone:\n%s", doc.Findings, out.Stdout)
	}

	work := t.TempDir()
	if err := os.CopyFS(work, DeadExport().Source); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"go.mod", "go.sum"} {
		if err := os.Rename(filepath.Join(work, name+".txt"), filepath.Join(work, name)); err != nil {
			t.Fatal(err)
		}
	}
	g := tools.Go{Dir: work, Toolchain: tc, Env: env}
	for _, args := range [][]string{{"vet", "./..."}, {"test", "./..."}} {
		if out := g.Plain(t.Context(), args...); out.Code != 0 {
			t.Errorf("go %s on the copy exited with %d:\n%s", strings.Join(args, " "), out.Code, strings.Join(out.Printed(), "\n"))
		}
	}
}

// TestDeadExportIsTheCopy holds DeadExport()'s name, its toolchain and its files: every file of the
// copy, so that the embed left none out (V2).
func TestDeadExportIsTheCopy(t *testing.T) {
	e := DeadExport()
	if e.Name != "deadexport" || e.Toolchain != "go1.26.0" {
		t.Errorf("DeadExport() is %q with %q, want deadexport with go1.26.0", e.Name, e.Toolchain)
	}
	var files []string
	err := fs.WalkDir(e.Source, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files = append(files, p)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	if want := slices.Sorted(maps.Keys(moduleFiles(t, theCopy, false))); !slices.Equal(files, want) {
		t.Errorf("DeadExport().Source holds %q, want the copy's %q", files, want)
	}
	for _, name := range []string{"go.mod.txt", "go.sum.txt", "main.go"} {
		if !slices.Contains(files, name) {
			t.Errorf("DeadExport().Source holds no %s: %q", name, files)
		}
	}
}

// TestTheLedgerRecordsTheProgram holds the ledger's record of the program equal to the x/tools
// version that go.mod.txt requires and its go line (6.1; V19).
func TestTheLedgerRecordsTheProgram(t *testing.T) {
	want := []ledger.Program{{
		Name:      "deadexport",
		Module:    "golang.org/x/tools",
		Version:   requirements(t, filepath.Join(theCopy, "go.mod.txt"))["golang.org/x/tools"],
		Toolchain: DeadExport().Toolchain,
	}}
	if got := ledger.Embedded().Programs; !slices.Equal(got, want) {
		t.Errorf("the ledger records %+v, want %+v", got, want)
	}
}

// TestTheProgramIsCheckedUnderTheRootsToolchain holds go.mod.txt's toolchain line equal to that of
// gofloor's go.mod, and its go line at 1.26.0, so that gofloor's floor checks the nested module
// under the toolchain it checks gofloor under (V1).
func TestTheProgramIsCheckedUnderTheRootsToolchain(t *testing.T) {
	read := func(p string) repo.GoMod {
		t.Helper()
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		gm, err := repo.ParseGoMod(data)
		if err != nil {
			t.Fatalf("%s: %v", p, err)
		}
		return gm
	}
	root := read(filepath.Join(floortest.ModuleRoot(t), "go.mod"))
	program := read(filepath.Join(theCopy, "go.mod.txt"))
	if root.Toolchain == "" || program.Toolchain != root.Toolchain {
		t.Errorf("go.mod.txt names the toolchain %q and gofloor's go.mod %q; they must be one, and not empty (V1)", program.Toolchain, root.Toolchain)
	}
	if program.Go != "1.26.0" {
		t.Errorf("go.mod.txt's go line is %q, want 1.26.0", program.Go)
	}
}

// TestTheProofsFetchTheProgramsModules holds the versions of the three modules the program requires
// equal to those govulncheck's go.mod requires, which the proofs' fetch of the pinned tools brings
// into the module cache (V23; SPEC point 1).
func TestTheProofsFetchTheProgramsModules(t *testing.T) {
	cache := strings.TrimSpace(string(goOutput(t, "env", "GOMODCACHE")))
	govulncheck, ok := ledger.Embedded().Tool("govulncheck")
	if !ok {
		t.Fatal("the ledger pins no govulncheck")
	}
	fetched := requirements(t, filepath.Join(cache, "cache", "download", "golang.org", "x", "vuln", "@v", govulncheck.Version+".mod"))
	program := requirements(t, filepath.Join(theCopy, "go.mod.txt"))
	if len(program) != 3 {
		t.Errorf("go.mod.txt requires %v, want three modules", program)
	}
	for _, m := range []string{"golang.org/x/tools", "golang.org/x/mod", "golang.org/x/sync"} {
		if program[m] != "" && program[m] == fetched[m] {
			continue
		}
		t.Errorf("go.mod.txt requires %s %q and govulncheck %s requires %q: the step \"Fetch the pinned tools' modules\" of .github/workflows/proofs.yml no longer brings the program's modules (SPEC point 1)",
			m, program[m], govulncheck.Version, fetched[m])
	}
}

// TestTheProgramHoldsGofloorsInternalTest holds the program's isInternal and its table equal to
// gofloor's, byte for byte: the two places apply one test, and each table holds its own body, so
// the two would drift together unseen (V27). The doc comments differ by design and are not
// compared.
func TestTheProgramHoldsGofloorsInternalTest(t *testing.T) {
	root := floortest.ModuleRoot(t)
	gofloor, program := filepath.Join(root, "internal", "repo"), filepath.Join(root, "internal", "programs", theCopy)
	for _, c := range []struct {
		part                string
		ours, copied        string // the two files
		ourFunc, copiedFunc string // the function in each
		pick                func(*ast.FuncDecl) (token.Pos, token.Pos, bool)
	}{
		{"isInternal's body", filepath.Join(gofloor, "imports.go"), filepath.Join(program, "candidates.go"), "isInternal", "isInternal", bodyOf},
		{"its table", filepath.Join(gofloor, "isinternal_test.go"), filepath.Join(program, "candidates_test.go"), "TestIsInternal", "TestTheInternalTest", tableOf},
	} {
		ours, copied := sourceOf(t, c.ours, c.ourFunc, c.pick), sourceOf(t, c.copied, c.copiedFunc, c.pick)
		if ours != copied {
			t.Errorf("%s differs between %s and %s; the two must change together (V27):\n%s\n\n%s", c.part, c.ours, c.copied, ours, copied)
		}
	}
}

// bodyOf gives the span of fn's body, from its opening brace to its closing one.
func bodyOf(fn *ast.FuncDecl) (start, end token.Pos, ok bool) {
	if fn.Body == nil {
		return 0, 0, false
	}
	return fn.Body.Lbrace, fn.Body.Rbrace + 1, true
}

// tableOf gives the span of the expression of fn's first range statement.
func tableOf(fn *ast.FuncDecl) (start, end token.Pos, ok bool) {
	ast.Inspect(fn, func(n ast.Node) bool {
		if r, isRange := n.(*ast.RangeStmt); isRange && !ok {
			start, end, ok = r.X.Pos(), r.X.End(), true
		}
		return !ok
	})
	return start, end, ok
}

// sourceOf gives the bytes of the file at p that pick finds in its function named name with no
// receiver. Fails t when the file does not parse or pick finds nothing.
func sourceOf(t *testing.T, p, name string, pick func(*ast.FuncDecl) (token.Pos, token.Pos, bool)) string {
	t.Helper()
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, p, data, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	for _, decl := range f.Decls {
		fn, isFunc := decl.(*ast.FuncDecl)
		if !isFunc || fn.Recv != nil || fn.Name.Name != name {
			continue
		}
		if start, end, ok := pick(fn); ok {
			return string(data[fset.Position(start).Offset:fset.Position(end).Offset])
		}
	}
	t.Fatalf("%s holds no func %s with the part the test compares", p, name)
	return ""
}
