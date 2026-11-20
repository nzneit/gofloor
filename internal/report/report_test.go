package report

import (
	"fmt"
	"os"
	"path/filepath"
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
	// Only the finding's path has the host's separator; headings and skip
	// paths are slash paths on every host.
	want := strings.Replace(golden(t, "two-modules.txt"), "    tools/tool.go:", "    "+filepath.Join("tools", "tool.go")+":", 1)
	if code != 1 || got != want {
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

// TestLeadingTabsOfLaterLines: the compiler's continuation lines begin with a
// tab, and each leading tab of a later line of a message prints as two spaces;
// a tab after the text prints as it is.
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

// TestAnOutcomeThatIsNoneStopsTheRun: Write panics on a result whose Outcome is
// none of the outcomes, instead of printing fmt's %!s(PANIC=...).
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
	b.Reset()
	if code := WriteUsage(&b, false, []string{"tidy"}, `unknown check "lnt"`); code != 2 ||
		b.String() != "Valid checks: tidy\nResult: ERROR (unknown check \"lnt\")\n" {
		t.Errorf("WriteUsage without the usage line: %d\n%s", code, b.String())
	}
}

// failedOutput is the whole output of a run of one module, ".", whose one
// check, check, fails with no note and has section as its section, from a
// header with only a version.
func failedOutput(check, section string) string {
	return "floor v0.0.0-test · target linux/amd64\n\n" +
		fmt.Sprintf("%-18sFAIL    0.0 s\n\n", check) +
		section +
		"\nResult: FAIL (" + check + ")\nRerun one check: go tool floor check " + check + "\n"
}

// writeFailed writes the output of a run of one module, ".", whose one check,
// check, gives r, from the folder dir.
func writeFailed(check, dir string, r checks.Result) string {
	var b strings.Builder
	Write(&b, Input{Header: Header{Version: "v0.0.0-test"}, Run: one([]string{check}, []checks.Result{r}, []time.Duration{0}),
		Dir: dir, Ledger: ledger.Embedded()})
	return b.String()
}

func TestSectionLayout(t *testing.T) {
	root := t.TempDir()
	abs := filepath.Join(root, "a.go")
	buildHead := "  build (1): the code does not compile or does not pass go vet\n" +
		"    Why: code that does not compile cannot ship, and vet's findings are mistakes that compile.\n"
	tidyHead := "  tidy (1): go.mod or go.sum does not match the code\n" +
		"    Why: a module file that differs from the code builds differently on another machine.\n"
	tests := []struct {
		name, check, dir string
		r                checks.Result
		section          string
	}{
		{"the row's fix and two lines", "tidy", root,
			checks.Result{Outcome: checks.Fail, Groups: []checks.Group{{Rule: "tidy", Count: 1,
				Lines: []string{"-require example.com/dep v0.0.0", "+require example.com/dep v0.0.1"}}}},
			"tidy\n" + tidyHead + "    Fix: go tool floor fix\n" +
				"    -require example.com/dep v0.0.0\n    +require example.com/dep v0.0.1\n"},
		{"the group's fix replaces the row's", "tidy", root,
			checks.Result{Outcome: checks.Fail, Groups: []checks.Group{{Rule: "tidy", Count: 1, Fix: "go mod tidy -go=1.26.0",
				Lines: []string{"-go 1.25"}}}},
			"tidy\n" + tidyHead + "    Fix: go mod tidy -go=1.26.0\n    -go 1.25\n"},
		{"a finding with no column", "build", root,
			checks.Result{Outcome: checks.Fail, Groups: []checks.Group{{Rule: "build", Count: 1,
				Findings: []checks.Finding{{File: abs, Line: 4, Message: "m"}}}}},
			"build\n" + buildHead + "    a.go:4  m\n"},
		{"a path that cannot be made relative prints as it is", "build", "",
			checks.Result{Outcome: checks.Fail, Groups: []checks.Group{{Rule: "build", Count: 1,
				Findings: []checks.Finding{{File: abs, Line: 4, Col: 2, Message: "m"}}}}},
			"build\n" + buildHead + "    " + abs + ":4:2  m\n"},
		{"a rule with no row", "build", root,
			checks.Result{Outcome: checks.Fail, Groups: []checks.Group{{Rule: "norow", Count: 2,
				Findings: []checks.Finding{{File: abs, Line: 1, Col: 1, Message: "m"}}, Lines: []string{"l"}}}},
			"build\n  norow (2)\n    a.go:1:1  m\n    l\n"},
		{"groups and text in one section", "build", root,
			checks.Result{Outcome: checks.Fail, Groups: []checks.Group{{Rule: "build", Count: 1,
				Findings: []checks.Finding{{File: abs, Line: 1, Col: 1, Message: "m"}}}}, Text: []string{"t1", "  t2"}},
			"build\n" + buildHead + "    a.go:1:1  m\n  t1\n    t2\n"},
	}
	for _, tt := range tests {
		if got, want := writeFailed(tt.check, tt.dir, tt.r), failedOutput(tt.check, tt.section); got != want {
			t.Errorf("%s: output:\n%s\nwant:\n%s", tt.name, got, want)
		}
	}
}

// TestAnEmptyLinePrintsEmpty: an empty line of a group's Lines, of Text or of a
// finding's message prints with no spaces, as Go's panic output has one before
// its goroutine line.
func TestAnEmptyLinePrintsEmpty(t *testing.T) {
	root := t.TempDir()
	r := checks.Result{Outcome: checks.Fail, Groups: []checks.Group{{Rule: "test", Count: 1,
		Findings: []checks.Finding{{File: filepath.Join(root, "a_test.go"), Line: 3, Message: "first\n\nthird"}},
		Lines:    []string{"panic: boom", "", "goroutine 7 [running]:"}}},
		Text: []string{"a", "", "b"}}
	want := failedOutput("test", "test\n"+
		"  test (1): a test fails, races or depends on the order of tests\n"+
		"    Why: a failing test, a data race or an order dependence is a defect that otherwise ships.\n"+
		"    a_test.go:3  first\n\n      third\n"+
		"    panic: boom\n\n    goroutine 7 [running]:\n"+
		"  a\n\n  b\n")
	if got := writeFailed("test", root, r); got != want {
		t.Errorf("output:\n%q\nwant:\n%q", got, want)
	}
}

func TestASuppressionRuleCountedZeroIsNotListed(t *testing.T) {
	run := one([]string{"tidy"}, []checks.Result{{}}, []time.Duration{0})
	var b strings.Builder
	Write(&b, Input{Header: Header{Version: "v0.0.0-test"}, Run: run, Ledger: ledger.Embedded(),
		Suppressions: map[string]int{"errcheck": 0, "gosec": 3}})
	want := "floor v0.0.0-test · target linux/amd64\n\ntidy              ok      0.0 s\n\n" +
		"Suppressions in this repo: 3\n  gosec 3\nResult: PASS\n"
	if b.String() != want {
		t.Errorf("output:\n%s\nwant:\n%s", b.String(), want)
	}
}

// gapWithNoReason is a run whose check test, in the module tools when several
// is true, has the outcome gap and an empty Gap.
func gapWithNoReason(several bool) runner.Results {
	bad := runner.CheckRun{Name: "test", Result: checks.Result{Outcome: checks.Gap, Note: "x"}}
	if !several {
		return runner.Results{Modules: []runner.ModuleRun{{Module: &repo.Module{Path: "."}, Checks: []runner.CheckRun{bad}}}}
	}
	return runner.Results{Modules: []runner.ModuleRun{
		{Module: &repo.Module{Path: "."}, Checks: []runner.CheckRun{{Name: "test"}}},
		{Module: &repo.Module{Path: "tools"}, Checks: []runner.CheckRun{bad}},
	}}
}

// panicOf runs f and returns what it panicked with, nil when it did not.
func panicOf(f func()) (v any) {
	defer func() { v = recover() }()
	f()
	return nil
}

func TestAGapWithNoReasonStopsWrite(t *testing.T) {
	var b strings.Builder
	v := panicOf(func() { Write(&b, Input{Run: gapWithNoReason(true), Ledger: ledger.Embedded()}) })
	if want := "report: check test in module tools has the outcome gap and no Gap"; v != want {
		t.Errorf("Write panicked with %v, want %q", v, want)
	}
	if b.Len() != 0 {
		t.Errorf("Write wrote before it panicked:\n%s", b.String())
	}
}

func TestAGapWithNoReasonStopsExitCode(t *testing.T) {
	v := panicOf(func() { ExitCode(gapWithNoReason(false), true) })
	if want := "report: check test has the outcome gap and no Gap"; v != want {
		t.Errorf("ExitCode panicked with %v, want %q", v, want)
	}
}
