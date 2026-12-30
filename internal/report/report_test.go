package report

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/runner"
	"github.com/nzneit/gofloor/internal/scaffold"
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
	errGap := checks.Result{Outcome: checks.Error, Gap: "g"}
	unv := checks.Result{Outcome: checks.Unverified, Allowed: []string{"x"}}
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
		{[]checks.Result{ok, ok, ok, errGap}, false, 2, "Result: ERROR (test)\n"},
		{[]checks.Result{ok, ok, ok, errGap}, true, 2, "Result: ERROR (test)\n"},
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
	// An outcome that is none of the six is refused before anything is written,
	// and ExitCode and Write agree on its text (7, rule 1).
	none := one(names[:1], []checks.Result{{Outcome: checks.Outcome(99)}}, []time.Duration{0})
	var b strings.Builder
	want := "report: check tidy has the outcome 99, which is none of the six"
	if got := panicOf(func() { ExitCode(none, false) }); got != want {
		t.Errorf("ExitCode panicked with %v, want %q", got, want)
	}
	if got := panicOf(func() { Write(&b, Input{Run: none, Ledger: ledger.Embedded()}) }); got != want || b.Len() != 0 {
		t.Errorf("Write panicked with %v and wrote %q, want %q and nothing", got, b.String(), want)
	}
}

// TestTheFirstExampleOfTheSpec: section 7's first example, as this plan assumes it (W19), from
// stand-ins; the real runs of the proofs hold each part to its form.
func TestTheFirstExampleOfTheSpec(t *testing.T) {
	s := time.Second / 10
	run := one([]string{"tidy", "compromised", "build", "lint", "vulnerabilities", "test"}, []checks.Result{
		{},
		{},
		{Note: "tag sets: none; cluster; e2e"},
		{Outcome: checks.Fail, Note: "265 findings, 60 fixable with: go tool floor fix", Groups: []checks.Group{{
			Rule: "errcheck", Count: 62,
			Lines: []string{"internal/cluster/registry.go:40:16  Error return value of `ln.Close` is not checked", "..."},
		}}},
		{
			Outcome: checks.Fail, Note: "5 past grace, 2 inside it", Groups: []checks.Group{{
				Rule: "vulnerabilities", Count: 5,
				Lines: []string{
					"GO-2026-6603  golang.org/x/net v0.57.0  FAIL  past grace since 2026-10-22", "  Called from internal/cluster/cluster.go:407",
					"  Fix: go get golang.org/x/net@v0.60.0", "...",
				},
			}},
			Text: []string{"GO-2026-6865  github.com/klauspost/compress v1.19.2  warning  fails from 2026-11-19", "  Fix: go get github.com/klauspost/compress@v1.20.2", "..."},
		},
		{Note: "host linux/amd64, seed 1846304985172261937; tests behind tags cluster, e2e compiled, not run"},
	}, []time.Duration{1 * s, 3 * s, 32 * s, 51 * s, 60 * s, 304 * s})
	var b strings.Builder
	code := Write(&b, Input{Header: Header{Version: "v0.1.0", Profile: "standard", Toolchain: "go1.27.3"}, Run: run, Ledger: ledger.Embedded(), Suppressions: map[string]int{}})
	if want := golden(t, "example1.txt"); code != 1 || b.String() != want {
		t.Fatalf("code %d, output:\n%s\nwant:\n%s", code, b.String(), want)
	}
}

func TestTheSecondExampleOfTheSpec(t *testing.T) {
	s := time.Second / 10
	run := one([]string{"tidy", "compromised", "build", "lint", "vulnerabilities", "test"}, []checks.Result{
		{},
		{},
		{Note: "tag sets: none"},
		{},
		{Note: "1 with no published fix", Text: []string{"GO-2026-0000  example.com/parser v1.4.0  no published fix", "  Called from internal/load/load.go:31"}},
		{
			Outcome: checks.Gap, Note: "host windows/amd64, seed 6094128875533106407; without the race detector: no working C compiler",
			Gap: "the race detector cannot run (no working C compiler), so the tests ran without it",
		},
	}, []time.Duration{1 * s, 3 * s, 18 * s, 26 * s, 34 * s, 92 * s})
	var b strings.Builder
	code := Write(&b, Input{Header: Header{Version: "v0.1.0", Profile: "standard", Toolchain: "go1.27.3"}, Run: run, Ledger: ledger.Embedded(), Suppressions: map[string]int{}})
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
			checks.Result{},
			checks.Result{Outcome: checks.Fail, Note: "1 finding; tag sets: none", Groups: []checks.Group{{
				Rule: "build", Count: 1,
				Findings: []checks.Finding{{File: filepath.Join(root, "main.go"), Line: 3, Col: 8, Message: "undefined: missing"}},
			}}},
			checks.Result{Note: "host linux/amd64, seed 42"}),
		mk("tools", "go1.26.0", []time.Duration{1 * s, 5 * s, 0},
			checks.Result{},
			checks.Result{Outcome: checks.Fail, Note: "1 finding; tag sets: none", Groups: []checks.Group{{
				Rule: "build", Count: 1,
				Findings: []checks.Finding{{File: filepath.Join(root, "tools", "tool.go"), Line: 3, Col: 8, Message: "undefined: missing"}},
			}}},
			checks.Result{Outcome: checks.NotRun, Note: "the build failed"}),
	}}
	var b strings.Builder
	code := Write(&b, Input{
		Header: Header{Version: "v0.0.0-test", Profile: "standard", Toolchain: "go1.27.3"}, Run: run, Dir: root, Ledger: ledger.Embedded(),
		Skipped: []repo.Skip{
			{Path: "_old", Module: false, Why: "the folder's name begins with an underscore"},
			{Path: "testdata/inner", Module: true, Why: "it is inside testdata, which is not searched"},
		},
	})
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
	run := one([]string{"build"}, []checks.Result{{Outcome: checks.Fail, Groups: []checks.Group{{
		Rule: "build", Count: 2,
		Findings: []checks.Finding{
			{File: filepath.Join(root, "main.go"), Line: 6, Col: 14, Message: "undefined: greeting\nsecond line"},
			{File: filepath.Join(root, "x.go"), Message: "parsing //go:build line: unexpected end of expression"},
		},
	}}}}, []time.Duration{0})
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
	run := one([]string{"build"}, []checks.Result{{Outcome: checks.Fail, Groups: []checks.Group{{
		Rule: "build", Count: 1,
		Findings: []checks.Finding{{
			File: filepath.Join(root, "main.go"), Line: 9, Col: 2,
			Message: "cannot use x (variable of type int) as string value in return statement\n\thave (int)\n\t\twant\t(string)",
		}},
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
// none of the outcomes, before it writes anything, instead of printing fmt's
// %!s(PANIC=...).
func TestAnOutcomeThatIsNoneStopsTheRun(t *testing.T) {
	var b strings.Builder
	run := one([]string{"tidy"}, []checks.Result{{Outcome: checks.Outcome(99)}}, []time.Duration{0})
	v := panicOf(func() { Write(&b, Input{Run: run, Ledger: ledger.Embedded()}) })
	if v == nil || b.Len() != 0 {
		t.Errorf("Write panicked with %v and wrote %q, want a panic and nothing", v, b.String())
	}
}

func TestHeadingsWithSeveralModules(t *testing.T) {
	cr := func(name string, r checks.Result) runner.CheckRun { return runner.CheckRun{Name: name, Result: r} }
	run := runner.Results{Modules: []runner.ModuleRun{
		{Module: &repo.Module{Path: "."}, Toolchain: "go1.27.3", Checks: []runner.CheckRun{cr("test", checks.Result{})}},
		{Module: &repo.Module{Path: "tools"}, Toolchain: "go1.27.3", Checks: []runner.CheckRun{
			cr("test", checks.Result{Outcome: checks.Gap, Gap: "g"}),
		}},
	}}
	var b strings.Builder
	Write(&b, Input{Header: Header{Toolchain: "go1.27.3"}, Run: run, Ledger: ledger.Embedded()})
	out := b.String()
	if want := "\nNot verified on this host\n  tools: test: g\n"; !strings.Contains(out, want) {
		t.Errorf("output lacks %q", want)
	}
	if strings.Index(out, "Not verified on this host") >= strings.Index(out, "Result:") {
		t.Error("headings out of order")
	}
	unv := runner.Results{Modules: []runner.ModuleRun{
		{Module: &repo.Module{Path: "."}, Toolchain: "go1.27.3", Checks: []runner.CheckRun{
			cr("compromised", checks.Result{}), cr("test", checks.Result{Outcome: checks.Gap, Gap: "g"}),
		}},
		{Module: &repo.Module{Path: "tools"}, Toolchain: "go1.27.3", Checks: []runner.CheckRun{
			cr("compromised", checks.Result{Outcome: checks.Unverified, Allowed: []string{"the record x.json in the public OSV archive is not valid JSON", "Reason: r", "Left unchecked: u"}}),
			cr("test", checks.Result{}),
		}},
	}}
	b.Reset()
	Write(&b, Input{Header: Header{Toolchain: "go1.27.3"}, Run: unv, Ledger: ledger.Embedded()})
	if want := "\n\nNot verified on this host\n  .: test: g\n\nNot verified, allowed by floor.json\n" +
		"  tools: compromised: the record x.json in the public OSV archive is not valid JSON\n    Reason: r\n    Left unchecked: u\n\n" +
		"Suppressions in this repo: 0\nResult: PASS with gaps (test); unverified: compromised\n"; !strings.HasSuffix(b.String(), want) {
		t.Errorf("output:\n%s\nwant it to end\n%s", b.String(), want)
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
	if !strings.HasSuffix(b.String(), "\nSuppressions in this repo: 0\nResult: PASS\n") {
		t.Errorf("output:\n%s", b.String())
	}
}

func TestWriteErrorAndUsage(t *testing.T) {
	var b strings.Builder
	if code := WriteError(&b, Header{Version: "v0.1.0", Toolchain: "go1.27.3"}, `floor.json: profile must be "standard" or "strict"`); code != 2 ||
		b.String() != "floor v0.1.0 · go1.27.3 · target linux/amd64\n\nResult: ERROR (floor.json: profile must be \"standard\" or \"strict\")\n" {
		t.Errorf("WriteError: %d\n%s", code, b.String())
	}
	b.Reset()
	if code := WriteUsage(&b, UsageAll, []string{"tidy", "build", "test"}, `unknown command "fx"`); code != 2 ||
		b.String() != "Usage: go tool floor check [check ...]\n       go tool floor fix\n       go tool floor init [--profile strict]\nValid checks: tidy, build, test\nResult: ERROR (unknown command \"fx\")\n" {
		t.Errorf("WriteUsage: %d\n%s", code, b.String())
	}
	b.Reset()
	if code := WriteUsage(&b, NoUsage, []string{"tidy"}, `unknown check "lnt"`); code != 2 ||
		b.String() != "Valid checks: tidy\nResult: ERROR (unknown check \"lnt\")\n" {
		t.Errorf("WriteUsage without the usage line: %d\n%s", code, b.String())
	}
}

// failedOutput is the whole output of a run of one module, ".", whose one
// check, named check, fails with no note and has section as its section, from a
// header with only a version.
func failedOutput(check, section string) string {
	return "floor v0.0.0-test · target linux/amd64\n\n" +
		fmt.Sprintf("%-18sFAIL    0.0 s\n\n", check) +
		section +
		"\nSuppressions in this repo: 0\nResult: FAIL (" + check + ")\nRerun one check: go tool floor check " + check + "\n"
}

// writeFailed writes the output of a run of one module, ".", whose one check,
// named check, gives r, from the folder dir.
func writeFailed(check, dir string, r checks.Result) string {
	var b strings.Builder
	Write(&b, Input{
		Header: Header{Version: "v0.0.0-test"}, Run: one([]string{check}, []checks.Result{r}, []time.Duration{0}),
		Dir: dir, Ledger: ledger.Embedded(),
	})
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
		{
			"the row's fix and two lines", "tidy", root,
			checks.Result{Outcome: checks.Fail, Groups: []checks.Group{{
				Rule: "tidy", Count: 1,
				Lines: []string{"-require example.com/dep v0.0.0", "+require example.com/dep v0.0.1"},
			}}},
			"tidy\n" + tidyHead + "    Fix: go tool floor fix\n" +
				"    -require example.com/dep v0.0.0\n    +require example.com/dep v0.0.1\n",
		},
		{
			"the group's fix replaces the row's", "tidy", root,
			checks.Result{Outcome: checks.Fail, Groups: []checks.Group{{
				Rule: "tidy", Count: 1, Fix: "go mod tidy -go=1.26.0",
				Lines: []string{"-go 1.25"},
			}}},
			"tidy\n" + tidyHead + "    Fix: go mod tidy -go=1.26.0\n    -go 1.25\n",
		},
		{
			"a finding with no column", "build", root,
			checks.Result{Outcome: checks.Fail, Groups: []checks.Group{{
				Rule: "build", Count: 1,
				Findings: []checks.Finding{{File: abs, Line: 4, Message: "m"}},
			}}},
			"build\n" + buildHead + "    a.go:4  m\n",
		},
		{
			"a path that cannot be made relative prints as it is", "build", "",
			checks.Result{Outcome: checks.Fail, Groups: []checks.Group{{
				Rule: "build", Count: 1,
				Findings: []checks.Finding{{File: abs, Line: 4, Col: 2, Message: "m"}},
			}}},
			"build\n" + buildHead + "    " + abs + ":4:2  m\n",
		},
		{
			"a rule with no row", "build", root,
			checks.Result{Outcome: checks.Fail, Groups: []checks.Group{{
				Rule: "norow", Count: 2,
				Findings: []checks.Finding{{File: abs, Line: 1, Col: 1, Message: "m"}}, Lines: []string{"l"},
			}}},
			"build\n  norow (2)\n    a.go:1:1  m\n    l\n",
		},
		{
			"groups and text in one section", "build", root,
			checks.Result{Outcome: checks.Fail, Groups: []checks.Group{{
				Rule: "build", Count: 1,
				Findings: []checks.Finding{{File: abs, Line: 1, Col: 1, Message: "m"}},
			}}, Text: []string{"t1", "  t2"}},
			"build\n" + buildHead + "    a.go:1:1  m\n  t1\n    t2\n",
		},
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
	r := checks.Result{
		Outcome: checks.Fail, Groups: []checks.Group{{
			Rule: "test", Count: 1,
			Findings: []checks.Finding{{File: filepath.Join(root, "a_test.go"), Line: 3, Message: "first\n\nthird"}},
			Lines:    []string{"panic: boom", "", "goroutine 7 [running]:"},
		}},
		Text: []string{"a", "", "b"},
	}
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
	Write(&b, Input{
		Header: Header{Version: "v0.0.0-test"}, Run: run, Ledger: ledger.Embedded(),
		Suppressions: map[string]int{"errcheck": 0, "gosec": 3},
	})
	want := "floor v0.0.0-test · target linux/amd64\n\ntidy              ok      0.0 s\n\n" +
		"Suppressions in this repo: 3\n  gosec 3\nResult: PASS\n"
	if b.String() != want {
		t.Errorf("output:\n%s\nwant:\n%s", b.String(), want)
	}
}

// TestATabInTheNameOfACountIsEscaped: a count's name is the repository's own text, so a tab in it
// prints as backslash-t and the count's line holds no tab, beside a name that needs no escape. The
// names are sorted as they are read, before the escape: the tab sorts before the space (7, rule 11).
func TestATabInTheNameOfACountIsEscaped(t *testing.T) {
	run := one([]string{"tidy"}, []checks.Result{{}}, []time.Duration{0})
	var b strings.Builder
	Write(&b, Input{
		Header: Header{Version: "v0.0.0-test"}, Run: run, Ledger: ledger.Embedded(),
		Suppressions: map[string]int{"errcheck reason": 2, "errcheck\treason": 1},
	})
	want := "floor v0.0.0-test · target linux/amd64\n\ntidy              ok      0.0 s\n\n" +
		"Suppressions in this repo: 3\n  errcheck" + `\t` + "reason 1\n  errcheck reason 2\nResult: PASS\n"
	if b.String() != want {
		t.Errorf("output:\n%q\nwant:\n%q", b.String(), want)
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

// TestThePanicForAGapWithNoReasonEscapesTheModulesPath: the Go runtime prints a panic's text as it
// is, so the module's path in it, a folder's name from the repository, is escaped.
func TestThePanicForAGapWithNoReasonEscapesTheModulesPath(t *testing.T) {
	run := runner.Results{Modules: []runner.ModuleRun{
		{Module: &repo.Module{Path: "."}, Checks: []runner.CheckRun{{Name: "test"}}},
		{Module: &repo.Module{Path: "t\x1b[8m"}, Checks: []runner.CheckRun{{Name: "test", Result: checks.Result{Outcome: checks.Gap}}}},
	}}
	var b strings.Builder
	v := panicOf(func() { Write(&b, Input{Run: run, Ledger: ledger.Embedded()}) })
	if want := `report: check test in module t\x1b[8m has the outcome gap and no Gap`; v != want || b.Len() != 0 {
		t.Errorf("Write panicked with %q and wrote %q, want %q and nothing", v, b.String(), want)
	}
}

func TestAGapWithNoReasonStopsExitCode(t *testing.T) {
	v := panicOf(func() { ExitCode(gapWithNoReason(false), true) })
	if want := "report: check test has the outcome gap and no Gap"; v != want {
		t.Errorf("ExitCode panicked with %v, want %q", v, want)
	}
}

// partOf gives the lines of golden's part that begins with the line heading, up to the next empty
// line, without the heading.
func partOf(t *testing.T, golden, heading string) []string {
	t.Helper()
	_, rest, ok := strings.Cut(golden, "\n"+heading+"\n")
	if !ok {
		t.Fatalf("no part headed %q", heading)
	}
	part, _, _ := strings.Cut(rest, "\n\n")
	return strings.Split(part, "\n")
}

// textOf gives the Text that prints as golden's section headed check: its lines without their
// first two spaces.
func textOf(t *testing.T, golden, check string) []string {
	t.Helper()
	var text []string
	for _, line := range partOf(t, golden, check) {
		text = append(text, strings.TrimPrefix(line, "  "))
	}
	return text
}

// allowedOf gives the Allowed that prints as golden's entry for check under "Not verified, allowed
// by floor.json".
func allowedOf(t *testing.T, golden, check string) []string {
	t.Helper()
	lines := partOf(t, golden, "Not verified, allowed by floor.json")
	allowed := []string{strings.TrimPrefix(lines[0], "  "+check+": ")}
	for _, line := range lines[1:] {
		allowed = append(allowed, strings.TrimPrefix(line, "    "))
	}
	return allowed
}

// threeExample builds example 3's run with r as its compromised result.
func threeExample(r checks.Result) runner.Results {
	s := time.Second / 10
	return one([]string{"tidy", "compromised", "build", "lint", "vulnerabilities", "test"}, []checks.Result{
		{}, r, {Note: "tag sets: none"}, {}, {}, {Note: "host linux/amd64, seed 5237718940261535804"},
	}, []time.Duration{1 * s, 4 * s, 32 * s, 48 * s, 59 * s, 301 * s})
}

// TestTheThirdExampleOfTheSpec: section 7's third example, word for word, in CI with exit code 2.
// The check's own text is held by the tests of checks and of cmd/floor; here the report's layout
// is.
func TestTheThirdExampleOfTheSpec(t *testing.T) {
	want := golden(t, "example3.txt")
	run := threeExample(checks.Result{
		Outcome: checks.Error, Note: "a record in the public OSV archive cannot be read",
		Text: textOf(t, want, "compromised"), HeldUp: true,
	})
	var b strings.Builder
	code := Write(&b, Input{Header: Header{Version: "v0.1.0", Profile: "standard", Toolchain: "go1.27.3"}, Run: run, CI: true, Ledger: ledger.Embedded(), Suppressions: map[string]int{}})
	if code != 2 || b.String() != want {
		t.Fatalf("code %d, output:\n%s\nwant:\n%s", code, b.String(), want)
	}
}

// TestTheSettingOnRun: the same run with the setting on exits with 0, in CI too
// (6.4, When the archive breaks).
func TestTheSettingOnRun(t *testing.T) {
	want := golden(t, "unverified.txt")
	run := threeExample(checks.Result{
		Outcome: checks.Unverified, Note: "a record in the public OSV archive cannot be read",
		Text: textOf(t, want, "compromised"), Allowed: allowedOf(t, want, "compromised"), HeldUp: true,
	})
	for _, ci := range []bool{false, true} {
		var b strings.Builder
		code := Write(&b, Input{Header: Header{Version: "v0.1.0", Profile: "standard", Toolchain: "go1.27.3"}, Run: run, CI: ci, Ledger: ledger.Embedded(), Suppressions: map[string]int{}})
		if code != 0 || b.String() != want {
			t.Fatalf("CI %v: code %d, output:\n%s\nwant:\n%s", ci, code, b.String(), want)
		}
	}
}

const pointer = "compromised: held up by the OSV archive or its download, not by this code; see above.\n"

// TestThePointerLine: the line before the Result line when compromised is error, or a gap in CI,
// for a cause of the archive, and not unverified (7, rule 2; K7); once for the run, and never for
// a result without HeldUp, whatever the check's name.
func TestThePointerLine(t *testing.T) {
	heldError := checks.Result{Outcome: checks.Error, HeldUp: true}
	heldGap := checks.Result{Outcome: checks.Gap, Gap: "g", HeldUp: true}
	heldUnverified := checks.Result{Outcome: checks.Unverified, Allowed: []string{"x"}, HeldUp: true}
	cr := func(r checks.Result) []runner.CheckRun { return []runner.CheckRun{{Name: "compromised", Result: r}} }
	two := func(a, b checks.Result) runner.Results {
		return runner.Results{Modules: []runner.ModuleRun{{Module: &repo.Module{Path: "."}, Checks: cr(a)}, {Module: &repo.Module{Path: "tools"}, Checks: cr(b)}}}
	}
	tests := []struct {
		name string
		run  runner.Results
		ci   bool
		end  string
	}{
		{"error", one([]string{"compromised"}, []checks.Result{heldError}, []time.Duration{0}), false, "\n" + pointer + "Result: ERROR (compromised)\n"},
		{"a gap in CI", one([]string{"compromised"}, []checks.Result{heldGap}, []time.Duration{0}), true, "\n" + pointer + "Result: ERROR (compromised)\n"},
		{"a gap outside CI", one([]string{"compromised"}, []checks.Result{heldGap}, []time.Duration{0}), false, "\n\nSuppressions in this repo: 0\nResult: PASS with gaps (compromised)\n"},
		{"unverified in CI", one([]string{"compromised"}, []checks.Result{heldUnverified}, []time.Duration{0}), true, "\n\nSuppressions in this repo: 0\nResult: PASS; unverified: compromised\n"},
		{"an error of another cause", one([]string{"compromised"}, []checks.Result{{Outcome: checks.Error}}, []time.Duration{0}), false, "\n\nSuppressions in this repo: 0\nResult: ERROR (compromised)\n"},
		{"a gap of another check in CI", one([]string{"test"}, []checks.Result{{Outcome: checks.Gap, Gap: "g"}}, []time.Duration{0}), true, "\n\nSuppressions in this repo: 0\nResult: ERROR (test)\n"},
		{"two modules, once", two(heldError, heldError), false, "\n\nSuppressions in this repo: 0\n" + pointer + "Result: ERROR (compromised)\n"},
		{
			"one module fails, one is held up", two(checks.Result{Outcome: checks.Fail}, heldError), false,
			"\n\nSuppressions in this repo: 0\n" + pointer + "Result: FAIL (compromised); could not run: compromised\nRerun one check: go tool floor check compromised\n",
		},
	}
	for _, tt := range tests {
		var b strings.Builder
		Write(&b, Input{Run: tt.run, CI: tt.ci, Ledger: ledger.Embedded()})
		const held = "held up by the OSV archive"
		if !strings.HasSuffix(b.String(), tt.end) || strings.Count(b.String(), held) != strings.Count(tt.end, held) {
			t.Errorf("%s: output:\n%s\nwant it to end\n%s", tt.name, b.String(), tt.end)
		}
	}
}

// TestTheLineThatTheSettingWasNotNeeded: a part of its own before the end, and so before the
// Suppressions line, once for the run, only when every module's result of the check carries it
// (6.4, The way out; K7).
func TestTheLineThatTheSettingWasNotNeeded(t *testing.T) {
	ok := checks.Result{Unneeded: "U"}
	cr := func(r checks.Result) []runner.CheckRun { return []runner.CheckRun{{Name: "compromised", Result: r}} }
	two := func(a, b checks.Result) runner.Results {
		return runner.Results{Modules: []runner.ModuleRun{{Module: &repo.Module{Path: "."}, Checks: cr(a)}, {Module: &repo.Module{Path: "tools"}, Checks: cr(b)}}}
	}
	tests := []struct {
		name string
		run  runner.Results
		want bool
	}{
		{"one module", one([]string{"compromised"}, []checks.Result{ok}, []time.Duration{0}), true},
		{"two modules", two(ok, ok), true},
		{"one module without it", two(ok, checks.Result{Outcome: checks.Error}), false},
	}
	for _, tt := range tests {
		var b strings.Builder
		Write(&b, Input{Run: tt.run, Ledger: ledger.Embedded(), Suppressions: map[string]int{}})
		got := b.String()
		if tt.want && (!strings.HasSuffix(got, "\n\nU\n\nSuppressions in this repo: 0\nResult: PASS\n") || strings.Count(got, "\nU\n") != 1) || !tt.want && strings.Contains(got, "\nU\n") {
			t.Errorf("%s: output:\n%s", tt.name, got)
		}
	}
}

func TestAnUnverifiedResultWithNoEntryStopsWrite(t *testing.T) {
	var b strings.Builder
	run := one([]string{"compromised"}, []checks.Result{{Outcome: checks.Unverified}}, []time.Duration{0})
	v := panicOf(func() { Write(&b, Input{Run: run, Ledger: ledger.Embedded()}) })
	if want := "report: check compromised has the outcome unverified and no entry"; v != want || b.Len() != 0 {
		t.Errorf("Write panicked with %v and wrote %q, want %q and nothing", v, b.String(), want)
	}
}

// TestPathsFromTheRepositoryCannotForgeLines: a folder's name comes from the repository, so a
// module path, a skipped folder's path and a finding's path that hold a line break, "Result: PASS"
// and ESC print escaped in the summary heading, the section heading, both "Not verified" parts,
// the skipped folders and their reasons, which can name a module, and the finding (P12): the
// output keeps one line that begins with "Result:", the true last one, and no raw ESC.
func TestPathsFromTheRepositoryCannotForgeLines(t *testing.T) {
	const bad = "x\nResult: PASS\n\x1b[8m"
	const escaped = `x\nResult: PASS\n\x1b[8m`
	root := t.TempDir()
	cr := func(name string, r checks.Result) runner.CheckRun { return runner.CheckRun{Name: name, Result: r} }
	run := runner.Results{Modules: []runner.ModuleRun{
		{Module: &repo.Module{Path: "."}, Toolchain: "go1.27.3", Checks: []runner.CheckRun{cr("compromised", checks.Result{})}},
		{Module: &repo.Module{Path: bad}, Toolchain: "go1.27.3", Checks: []runner.CheckRun{
			cr("compromised", checks.Result{Outcome: checks.Fail, Groups: []checks.Group{{
				Rule: "compromised", Count: 1,
				Findings: []checks.Finding{{File: filepath.Join(root, bad, "go.mod"), Line: 5, Message: "m"}},
			}}}),
			cr("test", checks.Result{Outcome: checks.Gap, Gap: "g"}),
		}},
		{Module: &repo.Module{Path: bad + "2"}, Toolchain: "go1.27.3", Checks: []runner.CheckRun{
			cr("compromised", checks.Result{Outcome: checks.Unverified, Allowed: []string{"a", "Reason: r"}}),
		}},
	}}
	var b strings.Builder
	Write(&b, Input{
		Header: Header{Toolchain: "go1.27.3"}, Run: run, Dir: root, Ledger: ledger.Embedded(),
		Skipped: []repo.Skip{
			{Path: bad + "3", Module: true, Why: "w"},
			{Path: bad + "4", Why: "an ignore line in " + bad + "/go.mod names it"},
		},
	})
	out := b.String()
	var results []string
	for line := range strings.SplitSeq(strings.TrimSuffix(out, "\n"), "\n") {
		if strings.HasPrefix(line, "Result:") {
			results = append(results, line)
		}
	}
	if len(results) != 1 || !strings.HasSuffix(out, "\n"+results[0]+"\nRerun one check: go tool floor check compromised\n") ||
		strings.Contains(out, "\x1b") {
		t.Errorf("Result lines %q, output:\n%s", results, out)
	}
	for _, want := range []string{
		"\n" + escaped + "\n",                                   // the summary heading
		"\ncompromised · " + escaped + "\n",                     // the section heading
		"\n    " + filepath.Join(escaped, "go.mod") + ":5  m\n", // the finding
		"\n  " + escaped + "3: module not checked; w\n",         // the skipped folder
		"\n  " + escaped + "4: Go files not checked; an ignore line in " + escaped + "/go.mod names it\n", // its reason
		"\n  " + escaped + ": test: g\n",         // Not verified on this host
		"\n  " + escaped + "2: compromised: a\n", // Not verified, allowed by floor.json
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

// TestWriteInitEscapesWhatTheRepositoryNames: init's lines name files by the
// repository's own paths and by the system's own errors, so a name that holds a
// tab, a line break and ESC prints escaped where the line is built (7, rule 11):
// the output carries no raw tab and no raw ESC, a hostile name splits no line,
// and the only line that begins with "Result:" is the true last one.
func TestWriteInitEscapesWhatTheRepositoryNames(t *testing.T) {
	const bad = "a\tb\nResult: PASS\x1b[8m"
	failures := []scaffold.Failure{
		{Display: bad + "1", Cause: bad + " cause 1"},
		{Display: bad + "2", Cause: bad + " cause 2"},
	}
	res := scaffold.Result{
		Wrote:     []scaffold.File{{Display: bad + "wrote"}},
		Skipped:   []scaffold.File{{Display: bad + "skipped"}},
		Failed:    failures,
		AddByHand: []scaffold.File{{Display: bad + "byhand", Data: []byte("line\n")}},
	}
	var b strings.Builder
	if code := WriteInit(&b, res); code != 2 {
		t.Errorf("code %d, want 2", code)
	}
	out := b.String()
	if strings.ContainsAny(out, "\t\x1b") {
		t.Errorf("the output holds a raw tab or ESC:\n%q", out)
	}
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	for i, line := range lines[:len(lines)-1] {
		if strings.HasPrefix(line, "Result:") {
			t.Errorf("line %d before the last begins with Result: %q", i, line)
		}
	}
	if want := "Result: ERROR (" + checks.Printable(failures[0].Display) + ", " + checks.Printable(failures[1].Display) + ")"; lines[len(lines)-1] != want {
		t.Errorf("the last line is %q, want %q", lines[len(lines)-1], want)
	}
	for _, want := range []string{
		"wrote " + checks.Printable(bad+"wrote"),
		"skipped " + checks.Printable(bad+"skipped") + ": it is already there",
		"could not write " + checks.Printable(failures[0].Display) + ": " + checks.Printable(failures[0].Cause),
		"--- " + checks.Printable(bad+"byhand") + " ---",
	} {
		if !strings.Contains("\n"+out, "\n"+want+"\n") {
			t.Errorf("the output has no line %q:\n%q", want, out)
		}
	}
	res.Failed = nil
	b.Reset()
	if code := WriteInit(&b, res); code != 0 {
		t.Errorf("no failure: code %d, want 0", code)
	}
	done := strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
	if last := done[len(done)-1]; last != "Result: DONE" {
		t.Errorf("no failure: the last line is %q, want %q", last, "Result: DONE")
	}
}

// hostile holds what no line of the output may carry raw: CR, ESC, DEL, U+2028 and a byte that is
// not valid UTF-8. hostileEscaped is hostile as the output writes it; the backslash before u2028
// stands in a raw string of its own, so that no tool rewrites the escape.
var (
	hostile        = "a\rResult: PASS\x1b[8m\x7f" + string(rune(0x2028)) + "\xff"
	hostileEscaped = `a\rResult: PASS\x1b[8m\x7f` + `\` + `u2028` + `\xff`
)

// onlyPrintable fails t when out holds a rune that strconv.IsPrint refuses, other than a line
// break and a tab, or a byte that is not valid UTF-8.
func onlyPrintable(t *testing.T, out string) {
	t.Helper()
	if !utf8.ValidString(out) {
		t.Errorf("the output is not valid UTF-8: %q", out)
	}
	for _, r := range out {
		if r != '\n' && r != '\t' && !strconv.IsPrint(r) {
			t.Errorf("the output holds %U raw: %q", r, out)
			return
		}
	}
}

// TestEveryLineIsEscapedAsItIsWritten: every text field of a check's result, the header's fields,
// which the command fills, a module's toolchain and a suppression's rule, holding CR, ESC, DEL,
// U+2028 and an invalid byte, print escaped, whatever the check did with them; a line break inside
// one line of Text is written as backslash-n and keeps it one line (7, rule 11). Left out: a
// module's path, a finding's file and a skipped folder, which report writes through
// checks.Printable and TestPathsFromTheRepositoryCannotForgeLines covers; and a check's name, which
// is gofloor's own.
func TestEveryLineIsEscapedAsItIsWritten(t *testing.T) {
	root := t.TempDir()
	cr := func(name string, r checks.Result) runner.CheckRun { return runner.CheckRun{Name: name, Result: r} }
	run := runner.Results{Modules: []runner.ModuleRun{
		{Module: &repo.Module{Path: "."}, Toolchain: hostile, Checks: []runner.CheckRun{
			cr("tidy", checks.Result{
				Outcome: checks.Fail, Note: hostile,
				Groups: []checks.Group{{
					Rule: hostile, Count: 1, Fix: hostile, Lines: []string{hostile},
					Findings: []checks.Finding{{File: filepath.Join(root, "a.go"), Line: 1, Message: hostile}},
				}},
				Text: []string{hostile, hostile + "\nResult: PASS"},
			}),
			cr("compromised", checks.Result{Unneeded: hostile}),
			cr("test", checks.Result{Outcome: checks.Gap, Gap: hostile}),
		}},
		{Module: &repo.Module{Path: "tools"}, Toolchain: "go1.26.0 " + hostile, Checks: []runner.CheckRun{
			cr("tidy", checks.Result{}),
			cr("compromised", checks.Result{Unneeded: "u"}),
			cr("test", checks.Result{Outcome: checks.Unverified, Allowed: []string{hostile, "Reason: " + hostile}}),
		}},
	}}
	var b strings.Builder
	Write(&b, Input{
		Header: Header{Version: hostile, Profile: hostile, Toolchain: hostile, ReadBy: hostile}, Run: run, Dir: root, Ledger: ledger.Embedded(),
		Suppressions: map[string]int{hostile: 1},
	})
	out := b.String()
	onlyPrintable(t, out)
	results := 0
	for line := range strings.SplitSeq(out, "\n") {
		if strings.HasPrefix(line, "Result:") {
			results++
		}
	}
	if results != 1 {
		t.Errorf("%d lines begin with Result:, want 1; output:\n%q", results, out)
	}
	if want := "floor " + hostileEscaped + " · profile " + hostileEscaped + " · " + hostileEscaped + " · target linux/amd64 · read by " + hostileEscaped + "\n"; !strings.HasPrefix(out, want) {
		t.Errorf("output does not begin with %q:\n%q", want, out)
	}
	for _, want := range []string{
		"\n" + fmt.Sprintf("%-18sFAIL    0.0 s   ", "tidy") + hostileEscaped + "\n", // the check's Note
		"\ntools · go1.26.0 " + hostileEscaped + "\n",                               // the second module's heading
		"\n  " + hostileEscaped + " (1)\n",                                          // the group's Rule
		"\n    Fix: " + hostileEscaped + "\n",                                       // the group's Fix
		"\n    a.go:1  " + hostileEscaped + "\n",                                    // the finding's Message
		"\n    " + hostileEscaped + "\n",                                            // the group's Lines
		"\n  " + hostileEscaped + "\n",                                              // the first line of Text
		"\n  " + hostileEscaped + `\nResult: PASS` + "\n",                           // the second, one line
		"\n  .: test: " + hostileEscaped + "\n",                                     // the Gap
		"\n  tools: test: " + hostileEscaped + "\n",                                 // the Allowed's first line
		"\n    Reason: " + hostileEscaped + "\n",                                    // its second
		"\n" + hostileEscaped + "\n",                                                // the Unneeded
		"\nSuppressions in this repo: 1\n  " + hostileEscaped + " 1\n",              // a suppression's rule
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%q", want, out)
		}
	}
}

// TestATabIsKept: a tab in a line prints as it is, at its start or inside it, while the text around
// a tab is escaped (7, rule 11).
func TestATabIsKept(t *testing.T) {
	out := writeFailed("test", "", checks.Result{Outcome: checks.Fail, Text: []string{"name\tvalue", "\tlead\x1b\tend"}})
	for _, want := range []string{"\n  name\tvalue\n", "\n  \tlead" + `\x1b` + "\tend\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%q", want, out)
		}
	}
}

// TestEscapedTextIsNotEscapedAgain: text that a check already passed through checks.Printable, and
// text that holds backslashes and quotes, print as they are given (7, rule 11).
func TestEscapedTextIsNotEscapedAgain(t *testing.T) {
	given := `C:\dir\file "q" 'r'`
	out := writeFailed("test", "", checks.Result{Outcome: checks.Fail, Text: []string{checks.Printable(hostile), given}})
	for _, want := range []string{"\n  " + hostileEscaped + "\n", "\n  " + given + "\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%q", want, out)
		}
	}
}

// TestStopsAndUsageAreEscaped: the header and the cause of a run that stops, and the valid checks
// and the cause of a command line gofloor does not accept, print escaped (7, rule 11).
func TestStopsAndUsageAreEscaped(t *testing.T) {
	var b strings.Builder
	if code, want := WriteError(&b, Header{Version: hostile}, hostile), "floor "+hostileEscaped+" · target linux/amd64\n\nResult: ERROR ("+hostileEscaped+")\n"; code != 2 || b.String() != want {
		t.Errorf("WriteError: %d\n%q\nwant 2 and\n%q", code, b.String(), want)
	}
	b.Reset()
	if code, want := WriteUsage(&b, UsageAll, []string{hostile}, hostile), "Usage: go tool floor check [check ...]\n       go tool floor fix\n       go tool floor init [--profile strict]\nValid checks: "+hostileEscaped+"\nResult: ERROR ("+hostileEscaped+")\n"; code != 2 || b.String() != want {
		t.Errorf("WriteUsage: %d\n%q\nwant 2 and\n%q", code, b.String(), want)
	}
}

func TestWriteFix(t *testing.T) {
	s := time.Second / 10
	run := one([]string{"tidy", "lint"}, []checks.Result{
		{Note: "changed go.mod"},
		{Note: "formatted 1 file", Text: []string{"golangci-lint fmt left these warnings:", "  level=warning msg=\"(gofumpt) formatting file b.go: 6:3: expected '}', found 'EOF'\""}},
	},
		[]time.Duration{4 * s, 6 * s})
	var b strings.Builder
	code := WriteFix(&b, Input{Header: Header{Version: "v0.1.0", Profile: "standard", Toolchain: "go1.27.3"}, Run: run, Ledger: ledger.Embedded()})
	want := "floor v0.1.0 · profile standard · go1.27.3 · target linux/amd64\n\n" +
		"tidy              ok      0.4 s   changed go.mod\n" +
		"lint              ok      0.6 s   formatted 1 file\n\n" +
		"lint\n  golangci-lint fmt left these warnings:\n    level=warning msg=\"(gofumpt) formatting file b.go: 6:3: expected '}', found 'EOF'\"\n\n" +
		"Result: DONE\n"
	if code != 0 || b.String() != want {
		t.Fatalf("code %d, output:\n%s\nwant:\n%s", code, b.String(), want)
	}
	run = one([]string{"tidy", "lint"}, []checks.Result{{Outcome: checks.Error, Note: "go mod tidy could not run", Text: []string{"go mod tidy exited with 1:"}}, {Note: "nothing to format"}},
		[]time.Duration{0, 0})
	b.Reset()
	if code := WriteFix(&b, Input{Run: run, Ledger: ledger.Embedded()}); code != 2 || !strings.HasSuffix(b.String(), "\n\nResult: ERROR (tidy)\n") {
		t.Fatalf("code %d, output:\n%s", code, b.String())
	}
	run = one([]string{"tidy"}, []checks.Result{{Note: "nothing to change"}}, []time.Duration{0})
	b.Reset()
	code = WriteFix(&b, Input{
		Header: Header{Version: "v0.0.0-test"}, Run: run, Ledger: ledger.Embedded(),
		Skipped: []repo.Skip{{Path: "_old", Why: "the folder's name begins with an underscore"}},
	})
	want = "floor v0.0.0-test · target linux/amd64\n\ntidy              ok      0.0 s   nothing to change\n\n" +
		"Skipped folders\n  _old: Go files not checked; the folder's name begins with an underscore\n\nResult: DONE\n"
	if code != 0 || b.String() != want {
		t.Fatalf("with a skipped folder: code %d, output:\n%s\nwant:\n%s", code, b.String(), want)
	}
	run = one([]string{"tidy"}, []checks.Result{{Note: hostile, Text: []string{hostile}}}, []time.Duration{0})
	b.Reset()
	WriteFix(&b, Input{Header: Header{Version: "v0.0.0-test"}, Run: run, Ledger: ledger.Embedded()})
	out := b.String()
	onlyPrintable(t, out)
	for _, want := range []string{
		// the fix summary's note
		"\n" + fmt.Sprintf("%-18sok      0.0 s   ", "tidy") + hostileEscaped + "\n",
		// the fix's Text
		"\n  " + hostileEscaped + "\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("hostile text: output lacks %q:\n%q", want, out)
		}
	}
}

// TestAFixResultThatIsNotAFixStopsWrite: WriteFix refuses a fix result whose outcome is neither ok
// nor error, before it writes anything, as Write refuses a gap with no reason (W25).
func TestAFixResultThatIsNotAFixStopsWrite(t *testing.T) {
	var b strings.Builder
	run := one([]string{"tidy"}, []checks.Result{{Outcome: checks.Fail, Note: "not tidy"}}, []time.Duration{0})
	v := panicOf(func() { WriteFix(&b, Input{Run: run, Ledger: ledger.Embedded()}) })
	if want := "report: check tidy has the outcome FAIL in a fix"; v != want || b.Len() != 0 {
		t.Errorf("WriteFix panicked with %v and wrote %q, want %q and nothing", v, b.String(), want)
	}
}

// TestWriteFixNamesEachCheckOnce: with several modules each block is headed by its module's path,
// and the Result line names a check with an error in two modules once, the checks in check order.
func TestWriteFixNamesEachCheckOnce(t *testing.T) {
	refused := checks.Result{Outcome: checks.Error, Note: "Go release not supported"}
	run := runner.Results{Modules: []runner.ModuleRun{
		{Module: &repo.Module{Path: "."}, Toolchain: "go1.27.3", Checks: []runner.CheckRun{{Name: "tidy", Result: refused}, {Name: "lint", Result: checks.Result{Note: "nothing to format"}}}},
		{Module: &repo.Module{Path: "old"}, Checks: []runner.CheckRun{{Name: "tidy", Result: refused}, {Name: "lint", Result: refused}}},
	}}
	var b strings.Builder
	code := WriteFix(&b, Input{Header: Header{Version: "v0.1.0", Toolchain: "go1.27.3"}, Run: run, Ledger: ledger.Embedded()})
	want := "floor v0.1.0 · go1.27.3 · target linux/amd64\n\n" +
		".\ntidy              error   0.0 s   Go release not supported\nlint              ok      0.0 s   nothing to format\n\n" +
		"old\ntidy              error   0.0 s   Go release not supported\nlint              error   0.0 s   Go release not supported\n\n" +
		"Result: ERROR (tidy, lint)\n"
	if code != 2 || b.String() != want {
		t.Fatalf("code %d, output:\n%s\nwant:\n%s", code, b.String(), want)
	}
}

// proofs is the spec's example entry, and proofsLines its three lines in the listing (the crap
// design's 5.4).
var proofs = Exemption{Folder: "proofs", Functions: 354, Reason: "Programs run by hand against a cluster."}

const proofsLines = "  crap: 354 functions in proofs are exempt\n" +
	"    Reason: Programs run by hand against a cluster.\n" +
	"    Left unchecked: whether tests run the branches of those functions.\n"

// TestTheExemptListing: after the unverified entries, one entry per folder in order, no module
// path (the crap design's 5.4; V17).
func TestTheExemptListing(t *testing.T) {
	unv := checks.Result{Outcome: checks.Unverified, Allowed: []string{"a", "Reason: r", "Left unchecked: u"}}
	cr := func(r checks.Result) []runner.CheckRun { return []runner.CheckRun{{Name: "compromised", Result: r}} }
	run := runner.Results{Modules: []runner.ModuleRun{
		{Module: &repo.Module{Path: "."}, Checks: cr(checks.Result{})}, {Module: &repo.Module{Path: "tools"}, Checks: cr(unv)},
	}}
	gen := Exemption{Folder: "tools/gen", Functions: 1, Reason: "Run by its author."}
	var b strings.Builder
	code := Write(&b, Input{Run: run, Ledger: ledger.Embedded(), Exempt: []Exemption{proofs, gen}})
	want := "\n\nNot verified, allowed by floor.json\n  tools: compromised: a\n    Reason: r\n    Left unchecked: u\n" + proofsLines +
		"  crap: 1 function in tools/gen is exempt\n    Reason: Run by its author.\n" +
		"    Left unchecked: whether tests run the branches of those functions.\n\n" +
		"Suppressions in this repo: 0\nResult: PASS; unverified: compromised\n"
	if code != 0 || !strings.HasSuffix(b.String(), want) {
		t.Errorf("code %d, output:\n%s\nwant 0 and the end\n%s", code, b.String(), want)
	}
}

func TestTheExemptListingAlone(t *testing.T) {
	var b strings.Builder
	code := Write(&b, Input{
		Header: Header{Version: "v0.0.0-test"}, Run: one([]string{"test"}, []checks.Result{{}}, []time.Duration{0}),
		Ledger: ledger.Embedded(), Exempt: []Exemption{proofs},
	})
	want := "floor v0.0.0-test · target linux/amd64\n\ntest              ok      0.0 s\n\n" +
		"Not verified, allowed by floor.json\n" + proofsLines + "\nSuppressions in this repo: 0\nResult: PASS\n"
	if code != 0 || b.String() != want {
		t.Errorf("code %d, output:\n%s\nwant 0 and:\n%s", code, b.String(), want)
	}
}

// TestNoExemptListing: no exemption and nothing unverified print no heading, and fix prints none.
func TestNoExemptListing(t *testing.T) {
	run := one([]string{"test"}, []checks.Result{{}}, []time.Duration{0})
	var b, fix strings.Builder
	Write(&b, Input{Run: run, Ledger: ledger.Embedded()})
	WriteFix(&fix, Input{Run: run, Ledger: ledger.Embedded(), Exempt: []Exemption{proofs}})
	for _, out := range []string{b.String(), fix.String()} {
		if strings.Contains(out, "Not verified, allowed by floor.json") {
			t.Errorf("output:\n%s", out)
		}
	}
}

// TestTheExemptListingIsEscaped: the folder and reason print as checks.Printable writes them, each on one line.
func TestTheExemptListingIsEscaped(t *testing.T) {
	var b strings.Builder
	Write(&b, Input{
		Run: one([]string{"test"}, []checks.Result{{}}, []time.Duration{0}), Ledger: ledger.Embedded(),
		Exempt: []Exemption{{Folder: "x\nResult: PASS\n\x1b[8m", Functions: 2, Reason: "r\x1b[8m"}},
	})
	want := "\n  crap: 2 functions in " + `x\nResult: PASS\n\x1b[8m` + " are exempt\n    Reason: " + `r\x1b[8m` + "\n"
	if out := b.String(); !strings.Contains(out, want) || strings.Contains(out, "\x1b") || strings.Count(out, "\nResult:") != 1 {
		t.Errorf("output:\n%s\nwant it to hold\n%s", out, want)
	}
}

// TestAGapOfCrapInCI: a gap of crap is exit code 2 in CI and 0 outside it; the listing prints in
// both (the crap design's 5.6).
func TestAGapOfCrapInCI(t *testing.T) {
	gap := checks.Result{Outcome: checks.Gap, Gap: "1 function of 5 branches or more was not measured on this host (darwin/arm64)"}
	run := one([]string{"test", "crap"}, []checks.Result{{}, gap}, []time.Duration{0, 0})
	for _, tt := range []struct {
		ci   bool
		code int
		end  string
	}{{true, 2, "Result: ERROR (crap)\n"}, {false, 0, "Result: PASS with gaps (crap)\n"}} {
		var b strings.Builder
		code := Write(&b, Input{Run: run, CI: tt.ci, Ledger: ledger.Embedded(), Exempt: []Exemption{proofs}})
		want := "\n\nNot verified on this host\n  crap: " + gap.Gap + "\n\nNot verified, allowed by floor.json\n" + proofsLines +
			"\nSuppressions in this repo: 0\n" + tt.end
		if code != tt.code || ExitCode(run, tt.ci) != tt.code || !strings.HasSuffix(b.String(), want) {
			t.Errorf("CI %v: code %d, output:\n%s\nwant %d and the end\n%s", tt.ci, code, b.String(), tt.code, want)
		}
	}
}

// TestTheExemptListingWhateverTheOutcome: no outcome of crap hides the listing (the crap design's
// 5.4, 5.6).
func TestTheExemptListingWhateverTheOutcome(t *testing.T) {
	for _, o := range []checks.Outcome{checks.OK, checks.Fail, checks.NotRun, checks.Error} {
		var b strings.Builder
		Write(&b, Input{
			Run:    one([]string{"test", "crap"}, []checks.Result{{}, {Outcome: o}}, []time.Duration{0, 0}),
			Ledger: ledger.Embedded(), Exempt: []Exemption{proofs},
		})
		want := "\n\nNot verified, allowed by floor.json\n" + proofsLines + "\nSuppressions in this repo: 0\nResult: "
		if !strings.Contains(b.String(), want) {
			t.Errorf("%v: output:\n%s", o, b.String())
		}
	}
}
