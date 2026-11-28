package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/tools"
)

// vulnFixture is the row's fixture with the module proxy, and its environment.
func vulnFixture(t *testing.T) (string, []string) {
	t.Helper()
	return floortest.Fixture(t, "vulnerabilities"), floortest.Env(t, floortest.ModuleProxy(t)...)
}

// TestTheVariantsOfTheDatabase are the variants of the fixed database (9.3), each with a
// database of its own.
func TestTheVariantsOfTheDatabase(t *testing.T) {
	tests := []struct {
		name, record string
		code         int
		line, note   string
		want         []string
	}{
		{
			"inside its grace period", "GO-2026-0202.json", 0, "ok", "1 inside grace",
			[]string{"\n  GO-2026-0202  example.com/parser v1.4.0  warning  fails from 2026-11-24\n    Called from load.go:9\n    Fix: go get example.com/parser@v1.4.1\n"},
		},
		{
			"no published fix", "GO-2026-0203.json", 0, "ok", "1 with no published fix",
			[]string{"\n  GO-2026-0203  example.com/parser v1.4.0  no published fix\n    Called from load.go:9\n"},
		},
		{
			"no publication date", "GO-2026-0204.json", 2, "error", "an advisory has no publication date that gofloor can read",
			[]string{"\n  The advisory GO-2026-0204 for example.com/parser has no publication date that gofloor can read, so its grace period cannot be worked out.\n"},
		},
		{"only the module, under standard", "GO-2026-0206.json", 0, "ok", "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir, env := vulnFixture(t)
			code, out := runFloorDB(t, floortest.VulnDB(t, "variants", tt.record), testDates, dir, ledger.Embedded(), env, "check", "vulnerabilities")
			o, note := outcome(t, out, "vulnerabilities")
			if code != tt.code || o != tt.line || note != tt.note {
				t.Fatalf("code %d, output:\n%s", code, out)
			}
			for _, w := range tt.want {
				if !strings.Contains(out, w) {
					t.Errorf("output lacks %q", w)
				}
			}
		})
	}
}

// TestStrictCountsTheModuleWithNoGrace: under strict an advisory whose module alone is in the build
// counts and fails on the day it is published (6.1).
func TestStrictCountsTheModuleWithNoGrace(t *testing.T) {
	dir, env := vulnFixture(t)
	if err := os.WriteFile(filepath.Join(dir, "floor.json"), []byte(`{"profile": "strict"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	code, out := runFloorDB(t, floortest.VulnDB(t, "variants", "GO-2026-0206.json"), testDates, dir, ledger.Embedded(), env, "check", "vulnerabilities")
	want := fmt.Sprintf("\n    GO-2026-0206  example.com/parser v1.4.0  FAIL  past grace since 2026-11-19\n      Required at go.mod:%d\n      Fix: go get example.com/parser@v1.4.1\n",
		repo.RequireLine(data, "example.com/parser"))
	if code != 1 || !strings.Contains(out, want) {
		t.Fatalf("code %d, output:\n%s\nwant it to contain %q", code, out, want)
	}
}

// TestAStandardLibraryAdvisory: the fix is a toolchain line, and its date is read from the
// toolchain's module (6.2, rules 2 and 4).
func TestAStandardLibraryAdvisory(t *testing.T) {
	tc := floortest.Toolchain(t)
	minor, _, _ := strings.Cut(strings.TrimPrefix(tc, "go1."), ".")
	dir := floortest.WriteModule(t, map[string]string{
		"go.mod":   "module example.com/title\n\n" + floortest.GoLines(t, "1.26.0"),
		"title.go": "// Package title writes titles.\npackage title\n\nimport \"strings\"\n\n// Of returns s in title case.\nfunc Of(s string) string {\n\treturn strings.ToTitle(s)\n}\n",
	})
	code, out := runFloorDB(t, floortest.VulnDB(t, "variants", "GO-2026-0205.json"), testDates, dir, ledger.Embedded(), floortest.Env(t), "check", "vulnerabilities")
	want := "\n    GO-2026-0205  stdlib v" + strings.TrimPrefix(tc, "go") + "  FAIL  past grace since 2026-06-15\n      Called from title.go:8\n      Fix: go get toolchain@go1." + minor + ".50\n"
	if code != 1 || !strings.Contains(out, want) {
		t.Fatalf("code %d, output:\n%s\nwant it to contain %q", code, out, want)
	}
}

// TestAFixedVersionWhoseDateCannotBeRead: the clock starts at the publication, and the line says so
// (6.2, rule 2).
func TestAFixedVersionWhoseDateCannotBeRead(t *testing.T) {
	dir, env := vulnFixture(t)
	none := func(context.Context, tools.Go, string, string) (time.Time, bool) { return time.Time{}, false }
	code, out := runFloorDB(t, floortest.VulnDB(t, "default"), none, dir, ledger.Embedded(), env, "check", "vulnerabilities")
	if code != 1 || !strings.Contains(out, "\n      The clock starts at the publication on 2026-01-05: the date of example.com/parser@v1.4.1 could not be read.\n") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestACallInAnExternalTestPackage: with -test govulncheck reads an external test package, so a call
// that only lib_test.go makes is a called finding, and it fails under standard (6.2, rule 5; W20).
func TestACallInAnExternalTestPackage(t *testing.T) {
	fixture, env := vulnFixture(t)
	sum, err := os.ReadFile(filepath.Join(fixture, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	dir := floortest.WriteModule(t, map[string]string{
		"go.mod":      "module example.com/lib\n\n" + floortest.GoLines(t, "1.26.0") + "\nrequire example.com/parser v1.4.0\n",
		"go.sum":      string(sum),
		"lib.go":      "// Package lib holds nothing that calls the parser.\npackage lib\n\n// Name is the package's name.\nconst Name = \"lib\"\n",
		"lib_test.go": "package lib_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/parser\"\n)\n\nfunc TestParse(t *testing.T) {\n\tif len(parser.Parse(\"a b\")) != 2 {\n\t\tt.Fatal(\"want two fields\")\n\t}\n}\n",
	})
	code, out := runFloorDB(t, floortest.VulnDB(t, "default"), testDates, dir, ledger.Embedded(), env, "check", "vulnerabilities")
	o, _ := outcome(t, out, "vulnerabilities")
	if code != 1 || o != "FAIL" || !strings.Contains(out, "\n    GO-2026-0201  example.com/parser v1.4.0  FAIL  past grace since 2026-01-19\n      Called from lib_test.go:10\n") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestTheDatabasesGapIsNamed is the gap's proof of 9.3 (W23): the real address, which the test takes
// from checks.GoVulnDB, made unreachable by a local proxy address that refuses.
func TestTheDatabasesGapIsNamed(t *testing.T) {
	proxy := floortest.RefusingAddress(t)
	for _, ci := range []bool{false, true} {
		env := floortest.Env(t, "HTTPS_PROXY="+proxy, "https_proxy="+proxy, "NO_PROXY=", "no_proxy=")
		if ci {
			env = append(env, "CI=true")
		}
		code, out := runFloorDB(t, checks.GoVulnDB, testDates, floortest.Fixture(t, "clean"), ledger.Embedded(), env, "check", "vulnerabilities")
		o, note := outcome(t, out, "vulnerabilities")
		if o != "gap" || note != "the vulnerability database could not be reached" ||
			!strings.Contains(out, "\nNot verified on this host\n  vulnerabilities: the Go vulnerability database could not be reached, so no advisory was checked\n") ||
			!strings.Contains(out, "\n    govulncheck: fetching vulnerabilities: Get \""+checks.GoVulnDB+"/index/modules.json.gz\": proxyconnect tcp: ") {
			t.Fatalf("CI %v: code %d, output:\n%s", ci, code, out)
		}
		if want := map[bool]int{false: 0, true: 2}[ci]; code != want {
			t.Errorf("CI %v: code %d, want %d", ci, code, want)
		}
	}
}
