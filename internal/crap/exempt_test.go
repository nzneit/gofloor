package crap

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/repo"
)

// withProofs writes a root module example.com/m and a nested module proofs: 4 units below tools
// (a file that does not parse and a test file add none), 1 below p and 1 below pkg, 3 in proofs.
func withProofs(t *testing.T) (root, proofs *repo.Module) {
	t.Helper()
	two := src(fn("F(x int) int", 2), "var V = func() {}\n")
	r, err := repo.Load(floortest.WriteModule(t, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.26.0\n",
		"p/a.go": src(fn("A(x int) int", 2)), "pkg/z.go": src(fn("Z(x int) int", 2)), "tools/x.go": two, "tools/x_windows.go": src(fn("W(x int) int", 2)),
		"tools/sub/y.go": src(fn("Y(x int) int", 2)), "tools/bad.go": "package p\n\nfunc {\n", "tools/x_test.go": two,
		"proofs/go.mod": "module example.com/m/proofs\n\ngo 1.26.0\n", "proofs/main.go": two, "proofs/cmd/c.go": src(fn("C(x int) int", 2)),
	}))
	if err != nil || len(r.Modules) != 2 {
		t.Fatalf("Load = %+v, %v", r, err)
	}
	return r.Modules[0], r.Modules[1]
}

// dangling makes rel, among m's files, a link to no file, and gives its path.
func dangling(t *testing.T, m *repo.Module, rel string) string {
	t.Helper()
	if err := os.Symlink("missing.go", at(m, rel)); err != nil {
		t.Skipf("this system refuses a symbolic link: %v", err)
	}
	m.GoFiles = append(m.GoFiles, rel)
	return at(m, rel)
}

// TestExemptAgreesWithJudge: the count of the listing is the count of the line (6.2).
func TestExemptAgreesWithJudge(t *testing.T) {
	agree := func(m *repo.Module, folder string, files []string, want int) {
		n, err := Exempt(m, []string{folder})
		v, jerr := Judge(Input{Module: m, Files: files, OnTarget: true, Exempt: []string{folder}})
		if err != nil || jerr != nil || n[folder] != want || v.Counts.Exempt != want {
			t.Errorf("%s: Exempt %v, %v; Judge %+v, %v; want %d", folder, n, err, v.Counts, jerr, want)
		}
	}
	root, proofs := withProofs(t)
	agree(root, "tools", []string{"p/a.go", "pkg/z.go", "tools/bad.go", "tools/sub/y.go", "tools/x.go"}, 4)
	agree(proofs, "proofs", []string{"cmd/c.go", "main.go"}, 3)
}

// TestExemptCountsEachFolder: one entry for each folder, 0 for one that holds no unit (V13), and
// for one that differs from a folder by case alone (5.4).
func TestExemptCountsEachFolder(t *testing.T) {
	root, _ := withProofs(t)
	got, err := Exempt(root, []string{"tools", "p", "proofs", "Tools"})
	if want := map[string]int{"tools": 4, "p": 1, "proofs": 0, "Tools": 0}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Exempt = %v, %v", got, err)
	}
}

// TestExemptWithNoFolderReadsNothing: V13; a file outside every folder is not read.
func TestExemptWithNoFolderReadsNothing(t *testing.T) {
	root, _ := withProofs(t)
	dangling(t, root, "p/b.go")
	if got, err := Exempt(root, nil); err != nil || len(got) != 0 {
		t.Errorf("Exempt with no folder = %v, %v", got, err)
	}
	if got, err := Exempt(root, []string{"tools"}); err != nil || !reflect.DeepEqual(got, map[string]int{"tools": 4}) {
		t.Errorf("Exempt of tools = %v, %v", got, err)
	}
}

// TestExemptStopsOnAFileItCannotRead: the run stops before the checks (5.4).
func TestExemptStopsOnAFileItCannotRead(t *testing.T) {
	root, _ := withProofs(t)
	link := dangling(t, root, "tools/b.go")
	if got, err := Exempt(root, []string{"tools"}); err == nil || !strings.Contains(err.Error(), link) || got != nil {
		t.Errorf("Exempt = %v, %v", got, err)
	}
}
