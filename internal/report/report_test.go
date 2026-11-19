package report

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/runner"
)

// one builds a run of one module, ".", under go1.27.3, whose checks are names[i] with results[i]
// and took[i].
func one(names []string, results []checks.Result, took []time.Duration) runner.Results {
	m := runner.ModuleRun{Module: &repo.Module{Path: "."}, Toolchain: "go1.27.3"}
	for i, name := range names {
		m.Checks = append(m.Checks, runner.CheckRun{Name: name, Result: results[i], Took: took[i]})
	}
	return runner.Results{Modules: []runner.ModuleRun{m}}
}

// golden gives the content of testdata/<name> and fails t when it cannot be read.
func golden(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSummaryLine(t *testing.T) {
	s := time.Second / 10
	tests := []struct {
		name string
		r    checks.Result
		took time.Duration
		want string
	}{
		{"tidy", checks.Result{Outcome: checks.OK}, 1 * s, "tidy              ok      0.1 s"},
		{"test", checks.Result{Outcome: checks.OK, Note: "host linux/amd64, seed 1"}, 304 * s, "test              ok     30.4 s   host linux/amd64, seed 1"},
		{"vulnerabilities", checks.Result{Outcome: checks.Fail, Note: "5 past grace, 2 inside it"}, 60 * s, "vulnerabilities   FAIL    6.0 s   5 past grace, 2 inside it"},
		{"compromised", checks.Result{Outcome: checks.Error, Note: "x"}, 4 * s, "compromised       error   0.4 s   x"},
		{"compromised", checks.Result{Outcome: checks.Unverified, Note: "x"}, 4 * s, "compromised       unverified  0.4 s   x"},
		{"test", checks.Result{Outcome: checks.Gap, Note: "x"}, 92 * s, "test              gap     9.2 s   x"},
		{"test", checks.Result{Outcome: checks.NotRun, Note: "the build failed"}, 0, "test              not run  0.0 s   the build failed"},
	}
	for _, tt := range tests {
		if got := summaryLine(tt.name, tt.r, tt.took); got != tt.want {
			t.Errorf("summaryLine = %q\nwant          %q", got, tt.want)
		}
	}
}

func TestExitCodeAndResult(t *testing.T) {
	ok, fail, errr := checks.Result{}, checks.Result{Outcome: checks.Fail}, checks.Result{Outcome: checks.Error}
	gap := checks.Result{Outcome: checks.Gap, Gap: "g"}
	failGap := checks.Result{Outcome: checks.Fail, Gap: "g"}
	unv := checks.Result{Outcome: checks.Unverified}
	notRun := checks.Result{Outcome: checks.NotRun, Note: "no packages"}
	names := []string{"tidy", "compromised", "build", "test"}
	tests := []struct {
		rs   []checks.Result
		ci   bool
		code int
		end  string
	}{
		{[]checks.Result{ok, ok, ok, ok}, false, 0, "Result: PASS\n"},
		{[]checks.Result{ok, ok, fail, ok}, false, 1, "Result: FAIL (build)\nRerun one check: go tool floor check build\n"},
		{[]checks.Result{errr, ok, ok, ok}, false, 2, "Result: ERROR (tidy)\n"},
		{[]checks.Result{ok, ok, ok, gap}, false, 0, "Result: PASS with gaps (test)\n"},
		{[]checks.Result{ok, ok, ok, gap}, true, 2, "Result: ERROR (test)\n"},
		{[]checks.Result{errr, ok, fail, failGap}, false, 1, "Result: FAIL (build, test); gaps: test; could not run: tidy\nRerun one check: go tool floor check build\n"},
		{[]checks.Result{ok, ok, fail, gap}, true, 1, "Result: FAIL (build); gaps: test\nRerun one check: go tool floor check build\n"},
		{[]checks.Result{ok, unv, ok, ok}, true, 0, "Result: PASS; unverified: compromised\n"},
		{[]checks.Result{errr, unv, ok, ok}, false, 2, "Result: ERROR (tidy); unverified: compromised\n"},
		{[]checks.Result{ok, ok, notRun, notRun}, true, 0, "Result: PASS\n"},
		{[]checks.Result{ok, unv, ok, gap}, false, 0, "Result: PASS with gaps (test); unverified: compromised\n"},
	}
	for i, tt := range tests {
		run := one(names, tt.rs, make([]time.Duration, 4))
		var b strings.Builder
		code := Write(&b, Input{Run: run, CI: tt.ci, Ledger: ledger.Embedded()})
		if code != tt.code || ExitCode(run, tt.ci) != tt.code || !strings.HasSuffix(b.String(), "\n"+tt.end) {
			t.Errorf("case %d: code %d, output ends\n%s\nwant %d and\n%s", i, code, b.String(), tt.code, tt.end)
		}
	}
}

func TestTheSecondExampleOfTheSpec(t *testing.T) {
	s := time.Second / 10
	run := one([]string{"tidy", "compromised", "build", "lint", "vulnerabilities", "test"}, []checks.Result{
		{}, {}, {Note: "tag sets: none"}, {},
		{Note: "1 with no published fix", Text: []string{"GO-2026-0000  example.com/parser v1.4.0  no published fix", "  Called from internal/load/load.go:31"}},
		{Outcome: checks.Gap, Note: "host windows/amd64, seed 6094128875533106407; without the race detector: no working C compiler",
			Gap: "the race detector cannot run (no working C compiler), so the tests ran without it"},
	}, []time.Duration{1 * s, 3 * s, 18 * s, 26 * s, 34 * s, 92 * s})
	var b strings.Builder
	code := Write(&b, Input{Header: Header{"v0.1.0", "standard", "go1.27.3"}, Run: run, Ledger: ledger.Embedded(), Suppressions: map[string]int{}})
	if want := golden(t, "example2.txt"); code != 0 || b.String() != want {
		t.Fatalf("code %d, output:\n%s\nwant:\n%s", code, b.String(), want)
	}
}

func TestTwoModules(t *testing.T) {
	s := time.Second / 10
	root := t.TempDir()
	mk := func(path, toolchain string, took []time.Duration, rs ...checks.Result) runner.ModuleRun {
		m := runner.ModuleRun{Module: &repo.Module{Path: path, Dir: filepath.Join(root, path)}, Toolchain: toolchain}
		for i, name := range []string{"tidy", "build", "test"} {
			m.Checks = append(m.Checks, runner.CheckRun{Name: name, Result: rs[i], Took: took[i]})
		}
		return m
	}
	run := runner.Results{Modules: []runner.ModuleRun{
		mk(".", "go1.27.3", []time.Duration{1 * s, 10 * s, 20 * s},
			checks.Result{}, checks.Result{Note: "tag sets: none"}, checks.Result{Note: "host linux/amd64, seed 42"}),
		mk("tools", "go1.26.0", []time.Duration{1 * s, 5 * s, 0},
			checks.Result{},
			checks.Result{Outcome: checks.Fail, Note: "1 finding; tag sets: none", Groups: []checks.Group{{Rule: "build", Count: 1,
				Findings: []checks.Finding{{File: filepath.Join(root, "tools", "tool.go"), Line: 3, Col: 8, Message: "undefined: missing"}}}}},
			checks.Result{Outcome: checks.NotRun, Note: "the build failed"}),
	}}
	var b strings.Builder
	code := Write(&b, Input{Header: Header{"v0.0.0-test", "standard", "go1.27.3"}, Run: run, Dir: root, Ledger: ledger.Embedded(),
		Skipped: []repo.Skip{
			{Path: "_old", Module: false, Why: "the folder's name begins with an underscore"},
			{Path: "testdata/inner", Module: true, Why: "it is inside testdata, which is not searched"},
		}})
	got := b.String()
	if runtime.GOOS == "windows" {
		got = strings.ReplaceAll(got, `\`, "/")
	}
	if want := golden(t, "two-modules.txt"); code != 1 || got != want {
		t.Fatalf("code %d, output:\n%s\nwant:\n%s", code, got, want)
	}
}

func TestFindingsAreRelativeToTheRunFolder(t *testing.T) {
	root := t.TempDir()
	run := one([]string{"build"}, []checks.Result{{Outcome: checks.Fail, Groups: []checks.Group{{Rule: "build", Count: 2,
		Findings: []checks.Finding{
			{File: filepath.Join(root, "main.go"), Line: 6, Col: 14, Message: "undefined: greeting\nsecond line"},
			{File: filepath.Join(root, "x.go"), Message: "parsing //go:build line: unexpected end of expression"},
		}}}}}, []time.Duration{0})
	var b strings.Builder
	Write(&b, Input{Run: run, Dir: filepath.Join(root, "sub"), Ledger: ledger.Embedded()})
	for _, want := range []string{
		"    " + filepath.Join("..", "main.go") + ":6:14  undefined: greeting\n      second line\n",
		"    " + filepath.Join("..", "x.go") + "  parsing //go:build line: unexpected end of expression\n",
	} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("output:\n%s\nwant it to contain\n%s", b.String(), want)
		}
	}
}

// TestLeadingTabsOfLaterLines follows the controller's ruling 3: the compiler's
// continuation lines begin with a tab, and each leading tab prints as two spaces.
func TestLeadingTabsOfLaterLines(t *testing.T) {
	root := t.TempDir()
	run := one([]string{"build"}, []checks.Result{{Outcome: checks.Fail, Groups: []checks.Group{{Rule: "build", Count: 1,
		Findings: []checks.Finding{{File: filepath.Join(root, "main.go"), Line: 9, Col: 2,
			Message: "cannot use x (variable of type int) as string value in return statement\n\thave (int)\n\t\twant\t(string)"}},
	}}}}, []time.Duration{0})
	var b strings.Builder
	Write(&b, Input{Run: run, Dir: root, Ledger: ledger.Embedded()})
	want := "    main.go:9:2  cannot use x (variable of type int) as string value in return statement\n" +
		"        have (int)\n" +
		"          want\t(string)\n"
	if !strings.Contains(b.String(), want) {
		t.Errorf("output:\n%s\nwant it to contain\n%s", b.String(), want)
	}
}

// TestAnOutcomeThatIsNoneStopsTheRun follows the controller's ruling 4: a value
// that is no outcome panics instead of printing fmt's %!s(PANIC=...).
func TestAnOutcomeThatIsNoneStopsTheRun(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Write did not panic on an outcome that is none")
		}
	}()
	run := one([]string{"tidy"}, []checks.Result{{Outcome: checks.Outcome(99)}}, []time.Duration{0})
	Write(&strings.Builder{}, Input{Run: run, Ledger: ledger.Embedded()})
}

func TestHeadingsWithSeveralModules(t *testing.T) {
	cr := func(name string, r checks.Result) runner.CheckRun { return runner.CheckRun{Name: name, Result: r} }
	run := runner.Results{Modules: []runner.ModuleRun{
		{Module: &repo.Module{Path: "."}, Toolchain: "go1.27.3", Checks: []runner.CheckRun{cr("test", checks.Result{})}},
		{Module: &repo.Module{Path: "tools"}, Toolchain: "go1.27.3", Checks: []runner.CheckRun{
			cr("test", checks.Result{Outcome: checks.Gap, Gap: "g"})}},
	}}
	var b strings.Builder
	Write(&b, Input{Header: Header{Toolchain: "go1.27.3"}, Run: run, Ledger: ledger.Embedded()})
	out := b.String()
	if want := "\nNot verified on this host\n  tools: test: g\n"; !strings.Contains(out, want) {
		t.Errorf("output lacks %q", want)
	}
	if !(strings.Index(out, "Not verified on this host") < strings.Index(out, "Result:")) {
		t.Error("headings out of order")
	}
}

func TestSuppressionsLine(t *testing.T) {
	run := one([]string{"tidy"}, []checks.Result{{}}, []time.Duration{0})
	var b strings.Builder
	Write(&b, Input{Run: run, Ledger: ledger.Embedded(), Suppressions: map[string]int{"gosec": 1, "errcheck": 2}})
	if !strings.HasSuffix(b.String(), "\nSuppressions in this repo: 3\n  errcheck 2\n  gosec 1\nResult: PASS\n") {
		t.Errorf("output:\n%s", b.String())
	}
	b.Reset()
	Write(&b, Input{Run: run, Ledger: ledger.Embedded()})
	if strings.Contains(b.String(), "Suppressions") {
		t.Error("a run that counted nothing printed a suppressions line")
	}
}

func TestWriteErrorAndUsage(t *testing.T) {
	var b strings.Builder
	if code := WriteError(&b, Header{Version: "v0.1.0", Toolchain: "go1.27.3"}, `floor.json: profile must be "standard" or "strict"`); code != 2 ||
		b.String() != "floor v0.1.0 · go1.27.3 · target linux/amd64\n\nResult: ERROR (floor.json: profile must be \"standard\" or \"strict\")\n" {
		t.Errorf("WriteError: %d\n%s", code, b.String())
	}
	b.Reset()
	if code := WriteUsage(&b, true, []string{"tidy", "build", "test"}, `unknown command "fix"`); code != 2 ||
		b.String() != "Usage: go tool floor check [check ...]\nValid checks: tidy, build, test\nResult: ERROR (unknown command \"fix\")\n" {
		t.Errorf("WriteUsage: %d\n%s", code, b.String())
	}
}
