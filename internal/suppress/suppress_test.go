package suppress

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/repo"
)

// load writes files and a go.mod into a new folder and gives its root module.
func load(t *testing.T, files map[string]string) *repo.Module {
	t.Helper()
	files["go.mod"] = "module example.com/p\n\ngo 1.26.0\n"
	r, err := repo.Load(floortest.WriteModule(t, files))
	if err != nil {
		t.Fatal(err)
	}
	return r.Modules[0]
}

// TestTheFiltersGrammar takes each form of the filter's grammar: whether golangci-lint's filter
// honours the comment, and the names it reads (W9).
func TestTheFiltersGrammar(t *testing.T) {
	tests := []struct {
		text  string
		ok    bool
		every bool
		names []string
	}{
		{"//nolint:errcheck // reason", true, false, []string{"errcheck"}},                   // f01
		{"//nolint:errcheck", true, false, []string{"errcheck"}},                             // f02
		{"//nolint:errcheck //", true, false, []string{"errcheck"}},                          // f03
		{"//nolint:errcheck//reason", true, false, []string{"errcheck"}},                     // f05
		{"//nolint", true, true, nil},                                                        // f06
		{"//nolint // reason", true, true, nil},                                              // f07
		{"//nolint:all // reason", true, true, nil},                                          // f08
		{"// nolint:errcheck // reason", true, false, []string{"errcheck"}},                  // f09
		{"//nolint: errcheck // reason", true, false, []string{"errcheck"}},                  // f10
		{"//nolint:errcheck,unused // reason", true, false, []string{"errcheck", "unused"}},  // f11
		{"//nolint:errcheck, unused // reason", true, false, []string{"errcheck", "unused"}}, // f12
		{"//NOLINT:errcheck // reason", false, false, nil},                                   // f13
		{"//nolint:ERRCHECK // reason", true, false, []string{"errcheck"}},                   // f14
		{"/* nolint:errcheck */", false, false, nil},                                         // f15
		{"/*nolint:errcheck*/", false, false, nil},                                           // f17
		{"//\tnolint:errcheck // reason", false, false, nil},                                 // f18
		{"///nolint:errcheck // reason", true, false, []string{"errcheck"}},                  // f19
		{"//nolint:errcheck reason", true, false, []string{"errcheck reason"}},               // f20
		{"//nolint errcheck // reason", true, true, nil},                                     // f21
		{"//nolint:errcheck,all // reason", true, true, nil},                                 // f22
		{"//nolint:all,errcheck // reason", true, true, nil},                                 // M-60: the prefix reads all first
		{"//nolint:allfoo // reason", true, true, nil},                                       // f23
		{"//nolint:errcheck,nolintlint", true, false, []string{"errcheck", "nolintlint"}},    // f24
		{"//nolint:errcheck, // reason", true, false, []string{"errcheck"}},                  // f25
		{"//  nolint:errcheck // reason", true, false, []string{"errcheck"}},                 // f26
		{"//nolint:errcheck /* reason */", true, false, []string{"errcheck /* reason */"}},   // f27
		{"//nolint: all // reason", true, true, nil},                                         // f28
		{"//nolint:errcheck\t// reason", true, false, []string{"errcheck"}},                  // f29
		{"///nolint", true, true, nil},                                                       // f32
		{"//// nolint:all", true, true, nil},                                                 // f33
		{"//nolint:errcheck // reason //nolint:unused", true, false, []string{"errcheck"}},   // f34
		{"//nolint:errcheck:unused // reason", true, false, []string{"errcheck:unused"}},     // f35
		{"//nolint:Errcheck // reason", true, false, []string{"errcheck"}},                   // f36
		{"//nolintfoo", false, false, nil},
		{"//nolint:", true, false, nil},
	}
	for _, tt := range tests {
		d, ok := parseDirective(tt.text)
		if ok != tt.ok || d.every != tt.every || !slices.Equal(d.names, tt.names) {
			t.Errorf("parseDirective(%q) = %+v, %v; want every %v, names %q, %v", tt.text, d, ok, tt.every, tt.names, tt.ok)
		}
	}
}

// TestScanCounts: every suppression of a file that is not generated counts, whatever its build
// constraint; text in a string or inside a block comment does not; a file under testdata or
// with a name that begins _ or . is not read (J3; W16).
func TestScanCounts(t *testing.T) {
	m := load(t, map[string]string{
		"a.go": "package p\n\nimport \"os\"\n\nfunc A() {\n\tos.Remove(\"a\") //nolint:errcheck // reason\n\t//nolint // reason\n\tos.Remove(\"b\")\n" +
			"\tos.Remove(\"c\") //nolint:errcheck,unused,errcheck // reason\n\tos.Remove(\"d\") //nolint:ERRCHECK, // reason\n}\n",
		"w_windows.go":   "package p\n\nimport \"os\"\n\nfunc W() { os.Remove(\"w\") //nolint:errcheck // reason\n}\n",
		"s.go":           "package p\n\nvar S = \"//nolint:errcheck // reason\"\n\nvar R = `\n//nolint:errcheck // reason\n`\n\n/* //nolint:errcheck // reason */\n",
		"gen.go":         "// Code generated by x. DO NOT EDIT.\n\npackage p\n\nfunc G() {} //nolint:errcheck\n",
		"_old.go":        "package p //nolint:errcheck // reason\n",
		"n_cgo.go":       "package p\n\nimport \"C\"\n\nvar N = 1 //nolint:errcheck // reason\n",
		"n_ignore.go":    "//go:build ignore\n\npackage p //nolint:errcheck // reason\n",
		"testdata/td.go": "package p //nolint:errcheck // reason\n",
		"b.go":           "package p\n\n/*\n//nolint:errcheck // reason\n//nolint\n*/\n",
	})
	res, err := Scan(m, ledger.Embedded())
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]int{"errcheck": 6, "unused": 1, "all": 1}; !maps.Equal(res.Counts, want) {
		t.Errorf("Counts = %v, want %v", res.Counts, want)
	}
	if !slices.Equal(res.Generated, []string{"gen.go"}) {
		t.Errorf("Generated = %q", res.Generated)
	}
}

// TestTheGeneratedFiles takes the generated-file headers, under strict (W14).
func TestTheGeneratedFiles(t *testing.T) {
	m := load(t, map[string]string{
		"g_strict.go":   "// Code generated by x. DO NOT EDIT.\n\npackage p\n",
		"g_midgroup.go": "// Copyright line.\n// Code generated by x. DO NOT EDIT.\n\npackage p\n",
		"g_block.go":    "/*\n// Code generated by x. DO NOT EDIT.\n*/\n\npackage p\n",
		"g_nodot.go":    "// Code generated by x. DO NOT EDIT\n\npackage p\n",
		"g_lax.go":      "// This file is generated; do not edit by hand.\n\npackage p\n",
		"g_autogen.go":  "// autogenerated file\n\npackage p\n",
		"g_after.go":    "package p\n\n// Code generated by x. DO NOT EDIT.\n",
		"g_broken.go":   "// Code generated by x. DO NOT EDIT.\n\npackage\n",
	})
	res, err := Scan(m, ledger.Embedded())
	if err != nil || !slices.Equal(res.Generated, []string{"g_block.go", "g_midgroup.go", "g_strict.go"}) {
		t.Fatalf("Generated = %q, %v", res.Generated, err)
	}
}

// TestScanStopsOnAFileItCannotRead: a count that leaves a file out would be a wrong count (W16).
func TestScanStopsOnAFileItCannotRead(t *testing.T) {
	m := load(t, map[string]string{"b.go": "package p\n"})
	if err := os.Symlink("missing.go", filepath.Join(m.Dir, "a.go")); err != nil {
		t.Skipf("this system refuses a symbolic link: %v", err)
	}
	m.GoFiles = append([]string{"a.go"}, m.GoFiles...)
	_, err := Scan(m, ledger.Embedded())
	if err == nil || !strings.Contains(err.Error(), filepath.Join(m.Dir, "a.go")) {
		t.Fatalf("err %v", err)
	}
}

// TestScanStopsOnAFileThatIsNotRegular: a build file that is not a regular file, such as a folder
// standing where a Go file should be, is not read: the scan gives the error that names it, so that
// the count's stop gives exit code 2 before the checks (7, rule 7; W16).
func TestScanStopsOnAFileThatIsNotRegular(t *testing.T) {
	m := load(t, map[string]string{"b.go": "package p\n"})
	if err := os.Mkdir(filepath.Join(m.Dir, "a.go"), 0o755); err != nil {
		t.Fatal(err)
	}
	m.GoFiles = append([]string{"a.go"}, m.GoFiles...)
	_, err := Scan(m, ledger.Embedded())
	if want := filepath.Join(m.Dir, "a.go") + ": not a regular file"; err == nil || err.Error() != want {
		t.Fatalf("err = %v, want %q", err, want)
	}
}
