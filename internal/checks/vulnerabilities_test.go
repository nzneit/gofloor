package checks_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/settings"
	"github.com/nzneit/gofloor/internal/tools"
)

// adv is one advisory of a fake govulncheck run: an osv message and one finding at the level,
// called through file:line of the module example.com/m when the level is "called"; an empty file
// gives a called finding with no frame in the module.
type adv struct {
	id, module, version, fixed, published, level, file string
	line                                               int
}

// vulnStream gives govulncheck's output for advs, one message to a line: for each an osv message,
// whose published is 0001-01-01T00:00:00Z when adv's published is empty, as govulncheck writes a
// missing one (tried on go1.26.0 and go1.27.3), and left out when it is the word absent; then its
// finding.
// It begins with a config message, as govulncheck's stream does, so that a run with no advisory is a
// stream of one message.
func vulnStream(advs ...adv) string {
	var b strings.Builder
	b.WriteString("{\"config\":{}}\n")
	line := func(v any) {
		data, err := json.Marshal(v)
		if err != nil {
			panic(err)
		}
		b.Write(data)
		b.WriteString("\n")
	}
	for _, a := range advs {
		osv := map[string]string{"id": a.id}
		switch a.published {
		case "":
			osv["published"] = "0001-01-01T00:00:00Z"
		case "absent":
		default:
			osv["published"] = a.published
		}
		line(map[string]any{"osv": osv})
		first := map[string]any{"module": a.module, "version": a.version}
		switch a.level {
		case "called":
			first["package"], first["function"] = a.module, "F"
		case "imported":
			first["package"] = a.module
		}
		trace := []any{first}
		if a.level == "called" && a.file != "" {
			trace = append(trace, map[string]any{
				"module": "example.com/m", "package": "example.com/m", "function": "main",
				"position": map[string]any{"filename": a.file, "line": a.line},
			})
		}
		finding := map[string]any{"osv": a.id, "trace": trace}
		if a.fixed != "" {
			finding["fixed_version"] = a.fixed
		}
		line(map[string]any{"finding": finding})
	}
	return b.String()
}

// vulnCase runs Vulnerabilities on a module example.com/m whose go.mod is the three lines
// "module example.com/m", "go 1.26.0" and "require example.com/parser v1.4.0", the last on line 5,
// with the policy, the clock now and dates, govulncheck answering every run with out, VulnDB
// file:///db and Dir the module's folder.
func vulnCase(t *testing.T, policy settings.Policy, now time.Time, dates checks.DateLookup, out tools.Output) checks.Result {
	t.Helper()
	res, _, _ := vulnCheck(t, policy, now, dates, "file:///db", oneSet, func([]string) tools.Output { return out })
	return res
}

// vulnCheck runs Vulnerabilities as vulnCase describes, with the database address, the tag plan
// tags and govulncheck answering reply(its arguments). It returns the result, the argument lists
// govulncheck got and the folder of the tool.
func vulnCheck(t *testing.T, policy settings.Policy, now time.Time, dates checks.DateLookup, address string, tags repo.TagPlan,
	reply func(args []string) tools.Output,
) (checks.Result, [][]string, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/m\n\ngo 1.26.0\n\nrequire example.com/parser v1.4.0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m := &repo.Module{Path: ".", Dir: dir, GoMod: repo.GoMod{Module: "example.com/m", Go: "1.26.0"}}
	var runs [][]string
	g := tools.Go{Dir: dir, Toolchain: "go1.27.3", Exec: func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		if argv[0] == "go" {
			return tools.Output{Stdout: t.TempDir() + "\n"}
		}
		runs = append(runs, argv[1:])
		return reply(argv[1:])
	}}
	p := tools.Pinned{Dir: floortest.ToolsDir(t)}
	l := vulnLedger()
	tool, _ := l.Tool("govulncheck")
	folder := p.Folder(g, tool)
	placeFile(t, filepath.Join(folder, tool.Name+floortest.ExeSuffix()))
	res := checks.Vulnerabilities.Run(context.Background(), checks.Input{
		Shared: checks.Shared{
			Dir: dir, Policy: policy, Ledger: l, Tools: p, CacheDir: t.TempDir(), VulnDB: address,
			Now: func() time.Time { return now }, Dates: dates,
		},
		Module: m, Go: g, Tags: tags,
	})
	return res, runs, folder
}

// vulnLedger is a ledger that pins govulncheck alone.
func vulnLedger() *ledger.Ledger {
	return &ledger.Ledger{Tools: []ledger.Tool{{Name: "govulncheck", Module: "golang.org/x/vuln", Package: "golang.org/x/vuln/cmd/govulncheck", Version: "v1.10.0", Toolchain: "go1.26.0"}}}
}

// standard and strict are the profiles' policies; importedCounts is standard with Counts "imported"
// (6.1); noon is 2026-11-20 12:00 UTC.
var (
	standard, _    = settings.ForProfile("standard")
	strict, _      = settings.ForProfile("strict")
	importedCounts = func() settings.Policy { p := standard; p.Counts = "imported"; return p }()
	noon           = time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
)

// on gives a DateLookup that knows one module version and answers false for every other.
func on(module, version string, at time.Time) checks.DateLookup {
	return func(_ context.Context, _ tools.Go, m, v string) (time.Time, bool) {
		if m == module && v == version {
			return at, true
		}
		return time.Time{}, false
	}
}

// noLookup gives a DateLookup that fails t when it is called.
func noLookup(t *testing.T) checks.DateLookup {
	t.Helper()
	return func(_ context.Context, _ tools.Go, m, v string) (time.Time, bool) {
		t.Errorf("the date of %s@%s was asked", m, v)
		return time.Time{}, false
	}
}

// TestTheGraceClock: each row is one advisory under one policy (6.1, 6.2; 7, rule 5).
func TestTheGraceClock(t *testing.T) {
	jan4 := time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)
	parser := func(published, level string) adv {
		return adv{"GO-2026-0201", "example.com/parser", "v1.4.0", "v1.4.1", published, level, "load.go", 9}
	}
	called := "  Called from load.go:9"
	fix := "  Fix: go get example.com/parser@v1.4.1"
	tests := []struct {
		name    string
		policy  settings.Policy
		dates   checks.DateLookup
		a       adv
		outcome checks.Outcome
		note    string
		lines   []string // the group's Lines when FAIL, else Text
	}{
		{
			"past grace", standard, on("example.com/parser", "v1.4.1", jan4), parser("2026-01-05T00:00:00Z", "called"), checks.Fail, "1 past grace",
			[]string{"GO-2026-0201  example.com/parser v1.4.0  FAIL  past grace since 2026-01-19", called, fix},
		},
		{
			"inside grace", standard, on("example.com/parser", "v1.4.1", jan4), parser("2026-11-10T00:00:00Z", "called"), checks.OK, "1 inside grace",
			[]string{"GO-2026-0201  example.com/parser v1.4.0  warning  fails from 2026-11-24", called, fix},
		},
		{
			"a late fix gets the period", standard, on("example.com/parser", "v1.4.1", time.Date(2026, 11, 15, 8, 0, 0, 0, time.UTC)), parser("2026-01-05T00:00:00Z", "called"), checks.OK, "1 inside grace",
			[]string{"GO-2026-0201  example.com/parser v1.4.0  warning  fails from 2026-11-29", called, fix},
		},
		{
			"a fixed version dated after the clock", standard, on("example.com/parser", "v1.4.1", time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)), parser("2026-01-05T00:00:00Z", "called"), checks.Fail, "1 past grace",
			[]string{
				"GO-2026-0201  example.com/parser v1.4.0  FAIL  past grace since 2026-01-19", called,
				"  The clock starts at the publication on 2026-01-05: the date of example.com/parser@v1.4.1 lies after this run's clock.", fix,
			},
		},
		{
			"a fixed version whose date cannot be read", standard, on("", "", time.Time{}), parser("2026-01-05T00:00:00Z", "called"), checks.Fail, "1 past grace",
			[]string{
				"GO-2026-0201  example.com/parser v1.4.0  FAIL  past grace since 2026-01-19", called,
				"  The clock starts at the publication on 2026-01-05: the date of example.com/parser@v1.4.1 could not be read.", fix,
			},
		},
		{
			"the UTC day", standard, on("example.com/parser", "v1.4.1", jan4), parser("2026-11-05T23:30:00-02:00", "called"), checks.Fail, "1 past grace",
			[]string{"GO-2026-0201  example.com/parser v1.4.0  FAIL  past grace since 2026-11-20", called, fix},
		},
		{
			"no published fix", standard, on("", "", time.Time{}),
			adv{"GO-2026-0203", "example.com/parser", "v1.4.0", "", "2026-11-01T00:00:00Z", "called", "load.go", 9},
			checks.OK, "1 with no published fix",
			[]string{"GO-2026-0203  example.com/parser v1.4.0  no published fix", called},
		},
		{"required does not count under standard", standard, on("example.com/parser", "v1.4.1", jan4), parser("2026-11-19T00:00:00Z", "required"), checks.OK, "", nil},
		{
			"strict counts it with no grace", strict, on("example.com/parser", "v1.4.1", jan4), parser("2026-11-19T00:00:00Z", "required"), checks.Fail, "1 past grace",
			[]string{"GO-2026-0201  example.com/parser v1.4.0  FAIL  past grace since 2026-11-19", "  Required at go.mod:5", fix},
		},
		{"a called advisory with no call site in the module", standard, on("example.com/parser", "v1.4.1", jan4), adv{"GO-2026-0201", "example.com/parser", "v1.4.0", "v1.4.1", "2026-01-05T00:00:00Z", "called", "", 0}, checks.Fail, "1 past grace", []string{"GO-2026-0201  example.com/parser v1.4.0  FAIL  past grace since 2026-01-19", "  Required at go.mod:5", fix}},
		{
			"imported counts under a policy that counts imported", importedCounts, on("example.com/parser", "v1.4.1", jan4), parser("2026-01-05T00:00:00Z", "imported"), checks.Fail, "1 past grace",
			[]string{"GO-2026-0201  example.com/parser v1.4.0  FAIL  past grace since 2026-01-19", "  Required at go.mod:5", fix},
		},
		{"required does not count under a policy that counts imported", importedCounts, on("example.com/parser", "v1.4.1", jan4), parser("2026-01-05T00:00:00Z", "required"), checks.OK, "", nil},
		{
			"the standard library at imported", importedCounts, on("golang.org/toolchain", "v0.0.1-go1.27.4.linux-amd64", jan4),
			adv{"GO-2026-0205", "stdlib", "v1.27.3", "v1.27.4", "2026-01-05T00:00:00Z", "imported", "", 0},
			checks.Fail, "1 past grace",
			[]string{"GO-2026-0205  stdlib v1.27.3  FAIL  past grace since 2026-01-19", "  Fix: go get toolchain@go1.27.4"},
		},
		{
			"the standard library", standard, on("golang.org/toolchain", "v0.0.1-go1.27.4.linux-amd64", time.Date(2026, 5, 28, 0, 0, 0, 0, time.UTC)),
			adv{"GO-2026-0205", "stdlib", "v1.27.3", "v1.27.4", "2026-06-01T00:00:00Z", "called", "load.go", 9},
			checks.Fail, "1 past grace",
			[]string{"GO-2026-0205  stdlib v1.27.3  FAIL  past grace since 2026-06-15", called, "  Fix: go get toolchain@go1.27.4"},
		},
		{"a standard library fix that is not a stable release", standard, noLookup(t), adv{"GO-2026-0205", "stdlib", "v1.27.3", "v1.28.0-rc.1", "2026-06-01T00:00:00Z", "called", "load.go", 9}, checks.Fail, "1 past grace", []string{"GO-2026-0205  stdlib v1.27.3  FAIL  past grace since 2026-06-15", called, "  The clock starts at the publication on 2026-06-01: the fix, v1.28.0-rc.1, is not a stable Go release, and gofloor reads no date for it.", "  Fix: raise the toolchain line to a stable Go release that holds the fix (govulncheck names v1.28.0-rc.1)"}},
	}
	for _, tt := range tests {
		res := vulnCase(t, tt.policy, noon, tt.dates, tools.Output{Stdout: vulnStream(tt.a)})
		got := res.Text
		if res.Outcome == checks.Fail {
			got = res.Groups[0].Lines
		}
		if res.Outcome != tt.outcome || res.Note != tt.note || !slices.Equal(got, tt.lines) {
			t.Errorf("%s: %+v; want %v, %q, %q", tt.name, res, tt.outcome, tt.note, tt.lines)
		}
	}
}

func TestAnAdvisoryWhoseDateCannotBeRead(t *testing.T) {
	jan4 := time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)
	broken := adv{"GO-2026-0204", "example.com/parser", "v1.4.0", "v1.4.1", "", "called", "load.go", 9}
	absent := broken
	absent.published = "absent"
	text := "The advisory GO-2026-0204 for example.com/parser has no publication date that gofloor can read, so its grace period cannot be worked out."
	for _, a := range []adv{broken, absent} { // the zero time, as govulncheck writes it; the field left out
		res := vulnCase(t, standard, noon, on("example.com/parser", "v1.4.1", jan4), tools.Output{Stdout: vulnStream(a)})
		if res.Outcome != checks.Error || res.Note != "an advisory has no publication date that gofloor can read" || !slices.Contains(res.Text, text) {
			t.Fatalf("published %q: %+v", a.published, res)
		}
	}
	failing := adv{"GO-2026-0201", "example.com/parser", "v1.4.0", "v1.4.1", "2026-01-05T00:00:00Z", "called", "load.go", 9}
	res := vulnCase(t, standard, noon, on("example.com/parser", "v1.4.1", jan4), tools.Output{Stdout: vulnStream(broken, failing)})
	if res.Outcome != checks.Fail || res.Note != "1 past grace" || !slices.Contains(res.Text, text) {
		t.Fatalf("with a failing advisory: %+v", res)
	}
}

func TestTheNoteCountsEachState(t *testing.T) {
	jan4 := time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)
	advs := []adv{
		{"GO-2026-0201", "example.com/parser", "v1.4.0", "v1.4.1", "2026-01-05T00:00:00Z", "called", "load.go", 9},
		{"GO-2026-0202", "example.com/parser", "v1.4.0", "v1.4.1", "2026-11-10T00:00:00Z", "called", "load.go", 9},
		{"GO-2026-0203", "example.com/parser", "v1.4.0", "", "2026-11-01T00:00:00Z", "called", "load.go", 9},
	}
	warning := []string{
		"GO-2026-0202  example.com/parser v1.4.0  warning  fails from 2026-11-24",
		"  Called from load.go:9", "  Fix: go get example.com/parser@v1.4.1",
	}
	unfixed := []string{"GO-2026-0203  example.com/parser v1.4.0  no published fix", "  Called from load.go:9"}
	res := vulnCase(t, standard, noon, on("example.com/parser", "v1.4.1", jan4), tools.Output{Stdout: vulnStream(advs...)})
	if res.Outcome != checks.Fail || res.Note != "1 past grace, 1 inside it, 1 with no published fix" || res.Groups[0].Count != 1 ||
		!slices.Equal(res.Text, slices.Concat(warning, unfixed)) {
		t.Fatalf("%+v; want the warning's lines then the no-fix advisory's %q", res, slices.Concat(warning, unfixed))
	}
}

// TestAFailingRunBesideAFinding: a tag set that exits 3 beside a tag set with an advisory past grace is
// FAIL, with the run's lines in Text (5, rule 10).
func TestAFailingRunBesideAFinding(t *testing.T) {
	jan4 := time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)
	failing := adv{"GO-2026-0201", "example.com/parser", "v1.4.0", "v1.4.1", "2026-01-05T00:00:00Z", "called", "load.go", 9}
	res, _, folder := vulnCheck(t, standard, noon, on("example.com/parser", "v1.4.1", jan4), "file:///db", repo.TagPlan{Sets: [][]string{{}, {"x"}}},
		func(args []string) tools.Output {
			if slices.Contains(args, "-tags") {
				return tools.Output{Code: 3, Stderr: "boom\n"}
			}
			return tools.Output{Stdout: vulnStream(failing)}
		})
	want := []string{"govulncheck -tags x exited with 3:", "  boom", folderLine(folder)}
	if res.Outcome != checks.Fail || res.Note != "1 past grace" || len(res.Groups) != 1 || res.Groups[0].Count != 1 ||
		!slices.Equal(res.Text, want) {
		t.Fatalf("%+v; want the run's lines %q", res, want)
	}
}

// TestTheGapAndTheRunsThatCouldNotRun: with the real address the words of net/http are the gap;
// any other failure could not run (5.1; 6.2, rule 6; W17).
func TestTheGapAndTheRunsThatCouldNotRun(t *testing.T) {
	refused := "govulncheck: fetching vulnerabilities: Get \"" + checks.GoVulnDB + "/index/modules.json.gz\": proxyconnect tcp: dial tcp 127.0.0.1:1: connect: connection refused\n"
	res := vulnCaseAt(t, checks.GoVulnDB, tools.Output{Code: 1, Stdout: "{\"config\":{}}\n", Stderr: refused})
	if res.Outcome != checks.Gap || res.Note != "the vulnerability database could not be reached" ||
		res.Gap != "the Go vulnerability database could not be reached, so no advisory was checked" ||
		res.Text[0] != "govulncheck could not reach the Go vulnerability database:" || res.Text[1] != "  "+strings.TrimSuffix(refused, "\n") {
		t.Fatalf("%+v", res)
	}
	res = vulnCaseAt(t, "file:///db", tools.Output{Code: 1, Stdout: "{\"config\":{}}\n", Stderr: refused})
	if res.Outcome != checks.Error || res.Note != "govulncheck could not run" || res.Text[0] != "govulncheck exited with 1:" {
		t.Fatalf("another address: %+v", res)
	}
}

// TestRunsThatDisagreeOnAPublication: the runs of two tag sets give one called advisory with a
// fixed version two different published values; the merged advisory has no date gofloor can read.
func TestRunsThatDisagreeOnAPublication(t *testing.T) {
	jan4 := time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)
	a := adv{"GO-2026-0201", "example.com/parser", "v1.4.0", "v1.4.1", "2026-01-05T00:00:00Z", "called", "load.go", 9}
	b := a
	b.published = "2026-01-06T00:00:00Z"
	res, runs, _ := vulnCheck(t, standard, noon, on("example.com/parser", "v1.4.1", jan4), "file:///db", repo.TagPlan{Sets: [][]string{{}, {"x"}}},
		func(args []string) tools.Output {
			if slices.Contains(args, "-tags") {
				return tools.Output{Stdout: vulnStream(b)}
			}
			return tools.Output{Stdout: vulnStream(a)}
		})
	text := "The advisory GO-2026-0201 for example.com/parser has no publication date that gofloor can read, so its grace period cannot be worked out."
	if len(runs) != 2 || res.Outcome != checks.Error || res.Note != "an advisory has no publication date that gofloor can read" || !slices.Equal(res.Text, []string{text}) {
		t.Fatalf("%+v, runs %q", res, runs)
	}
}

// TestARequireLineThatIsNotFound: an advisory of a module that go.mod does not require names
// go.mod with no line.
func TestARequireLineThatIsNotFound(t *testing.T) {
	a := adv{"GO-2026-0206", "example.com/other", "v0.1.0", "", "2026-11-01T00:00:00Z", "required", "", 0}
	res := vulnCase(t, strict, noon, noLookup(t), tools.Output{Stdout: vulnStream(a)})
	if res.Outcome != checks.OK || res.Note != "1 with no published fix" ||
		!slices.Equal(res.Text, []string{"GO-2026-0206  example.com/other v0.1.0  no published fix", "  Required in go.mod"}) {
		t.Fatalf("%+v", res)
	}
}

// TestTheLastDayOfGrace: an advisory fails from 00:00 UTC on the day its clock starts plus the
// grace days, and not one second before (6.2, rule 2).
func TestTheLastDayOfGrace(t *testing.T) {
	jan4 := time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)
	a := adv{"GO-2026-0201", "example.com/parser", "v1.4.0", "v1.4.1", "2026-11-06T13:00:00Z", "called", "load.go", 9}
	tests := []struct {
		now     time.Time
		outcome checks.Outcome
		note    string
		first   string
	}{
		{time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC), checks.Fail, "1 past grace", "GO-2026-0201  example.com/parser v1.4.0  FAIL  past grace since 2026-11-20"},
		{time.Date(2026, 11, 19, 23, 59, 59, 0, time.UTC), checks.OK, "1 inside grace", "GO-2026-0201  example.com/parser v1.4.0  warning  fails from 2026-11-20"},
	}
	for _, tt := range tests {
		res := vulnCase(t, standard, tt.now, on("example.com/parser", "v1.4.1", jan4), tools.Output{Stdout: vulnStream(a)})
		lines := res.Text
		if res.Outcome == checks.Fail {
			lines = res.Groups[0].Lines
		}
		if res.Outcome != tt.outcome || res.Note != tt.note || len(lines) == 0 || lines[0] != tt.first {
			t.Errorf("at %v: %+v; want %v, %q, %q", tt.now, res, tt.outcome, tt.note, tt.first)
		}
	}
}

// TestMoreOfTheClock: an imported advisory, which standard does not count; a late fix of the
// standard library; the standard library's clock line; and the UTC day of a publication written
// with an offset (6.1, 6.2).
func TestMoreOfTheClock(t *testing.T) {
	jan4 := time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)
	called := "  Called from load.go:9"
	stdlib := func(published string) adv {
		return adv{"GO-2026-0205", "stdlib", "v1.27.3", "v1.27.4", published, "called", "load.go", 9}
	}
	tests := []struct {
		name    string
		dates   checks.DateLookup
		a       adv
		outcome checks.Outcome
		note    string
		lines   []string // the group's Lines when FAIL, else Text
	}{
		{
			"imported does not count under standard", on("example.com/parser", "v1.4.1", jan4),
			adv{"GO-2026-0201", "example.com/parser", "v1.4.0", "v1.4.1", "2026-01-05T00:00:00Z", "imported", "", 0},
			checks.OK, "", nil,
		},
		{
			"a late fix of the standard library gets the period", on("golang.org/toolchain", "v0.0.1-go1.27.4.linux-amd64", time.Date(2026, 11, 15, 8, 0, 0, 0, time.UTC)),
			stdlib("2026-01-05T00:00:00Z"), checks.OK, "1 inside grace",
			[]string{"GO-2026-0205  stdlib v1.27.3  warning  fails from 2026-11-29", called, "  Fix: go get toolchain@go1.27.4"},
		},
		{
			"a standard library fix whose date cannot be read", on("", "", time.Time{}), stdlib("2026-06-01T00:00:00Z"), checks.Fail, "1 past grace",
			[]string{
				"GO-2026-0205  stdlib v1.27.3  FAIL  past grace since 2026-06-15", called,
				"  The clock starts at the publication on 2026-06-01: the date of go1.27.4 could not be read.", "  Fix: go get toolchain@go1.27.4",
			},
		},
		{
			"the clock line names the publication's UTC day", on("", "", time.Time{}),
			adv{"GO-2026-0201", "example.com/parser", "v1.4.0", "v1.4.1", "2026-01-05T23:30:00-02:00", "called", "load.go", 9},
			checks.Fail, "1 past grace",
			[]string{
				"GO-2026-0201  example.com/parser v1.4.0  FAIL  past grace since 2026-01-20", called,
				"  The clock starts at the publication on 2026-01-06: the date of example.com/parser@v1.4.1 could not be read.",
				"  Fix: go get example.com/parser@v1.4.1",
			},
		},
	}
	for _, tt := range tests {
		res := vulnCase(t, standard, noon, tt.dates, tools.Output{Stdout: vulnStream(tt.a)})
		got := res.Text
		if res.Outcome == checks.Fail {
			got = res.Groups[0].Lines
		}
		if res.Outcome != tt.outcome || res.Note != tt.note || !slices.Equal(got, tt.lines) {
			t.Errorf("%s: %+v; want %v, %q, %q", tt.name, res, tt.outcome, tt.note, tt.lines)
		}
	}
}

// TestAnAdvisoryWithNoOsvMessage: a finding whose advisory has no osv message has no publication
// gofloor can read.
func TestAnAdvisoryWithNoOsvMessage(t *testing.T) {
	jan4 := time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)
	stream := "{\"config\":{}}\n" +
		"{\"finding\":{\"osv\":\"GO-2026-0207\",\"fixed_version\":\"v1.4.1\",\"trace\":[" +
		"{\"module\":\"example.com/parser\",\"version\":\"v1.4.0\",\"package\":\"example.com/parser\",\"function\":\"F\"}," +
		"{\"module\":\"example.com/m\",\"package\":\"example.com/m\",\"function\":\"main\",\"position\":{\"filename\":\"load.go\",\"line\":9}}]}}\n"
	res, _, _ := vulnCheck(t, standard, noon, on("example.com/parser", "v1.4.1", jan4), "file:///db", oneSet,
		func([]string) tools.Output { return tools.Output{Stdout: stream} })
	text := "The advisory GO-2026-0207 for example.com/parser has no publication date that gofloor can read, so its grace period cannot be worked out."
	if res.Outcome != checks.Error || res.Note != "an advisory has no publication date that gofloor can read" || !slices.Equal(res.Text, []string{text}) {
		t.Fatalf("%+v", res)
	}
}

// gapOut is a run of govulncheck that could not reach the Go vulnerability database.
func gapOut() tools.Output {
	return tools.Output{
		Code: 1, Stdout: "{\"config\":{}}\n",
		Stderr: "govulncheck: fetching vulnerabilities: Get \"" + checks.GoVulnDB + "/index/modules.json.gz\": dial tcp: connection refused\n",
	}
}

// TestAGapBesideAFailure: a tag set that is the gap, beside a tag set with an advisory past grace,
// is FAIL with the gap's entry set and its text shown.
func TestAGapBesideAFailure(t *testing.T) {
	jan4 := time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)
	failing := adv{"GO-2026-0201", "example.com/parser", "v1.4.0", "v1.4.1", "2026-01-05T00:00:00Z", "called", "load.go", 9}
	res, _, _ := vulnCheck(t, standard, noon, on("example.com/parser", "v1.4.1", jan4), checks.GoVulnDB, repo.TagPlan{Sets: [][]string{{}, {"x"}}},
		func(args []string) tools.Output {
			if slices.Contains(args, "-tags") {
				return gapOut()
			}
			return tools.Output{Stdout: vulnStream(failing)}
		})
	if res.Outcome != checks.Fail || res.Note != "1 past grace" || res.Gap != "the Go vulnerability database could not be reached, so no advisory was checked" ||
		!slices.Contains(res.Text, "govulncheck could not reach the Go vulnerability database:") {
		t.Fatalf("%+v", res)
	}
}

// TestAToolThatCannotBeHadAfterAnAdvisoryIsFail: a later tag set whose tool cannot be had is shown
// beside an advisory of an earlier set, and the check fails (5, rule 10).
func TestAToolThatCannotBeHadAfterAnAdvisoryIsFail(t *testing.T) {
	jan4 := time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)
	failing := adv{"GO-2026-0201", "example.com/parser", "v1.4.0", "v1.4.1", "2026-01-05T00:00:00Z", "called", "load.go", 9}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/m\n\ngo 1.26.0\n\nrequire example.com/parser v1.4.0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m := &repo.Module{Path: ".", Dir: dir, GoMod: repo.GoMod{Module: "example.com/m", Go: "1.26.0"}}
	var runs int
	g := tools.Go{Dir: dir, Toolchain: "go1.27.3", Exec: func(_ context.Context, _ string, _ []string, argv []string) tools.Output {
		if argv[0] == "go" {
			if slices.Contains(argv, "env") {
				return tools.Output{Stdout: t.TempDir() + "\n"}
			}
			return tools.Output{}
		}
		runs++
		if runs == 1 {
			// The first set's run succeeds; the tool's file is removed so that the
			// second set's run builds it, and the stand-in go install makes nothing.
			if err := os.Remove(argv[0]); err != nil {
				t.Error(err)
			}
			return tools.Output{Stdout: vulnStream(failing)}
		}
		return tools.Output{}
	}}
	p := tools.Pinned{Dir: floortest.ToolsDir(t)}
	l := vulnLedger()
	tool, _ := l.Tool("govulncheck")
	folder := p.Folder(g, tool)
	placeFile(t, filepath.Join(folder, tool.Name+floortest.ExeSuffix()))
	res := checks.Vulnerabilities.Run(context.Background(), checks.Input{
		Shared: checks.Shared{
			Dir: dir, Policy: standard, Ledger: l, Tools: p, CacheDir: t.TempDir(), VulnDB: "file:///db",
			Now: func() time.Time { return noon }, Dates: on("example.com/parser", "v1.4.1", jan4),
		},
		Module: m, Go: g, Tags: repo.TagPlan{Sets: [][]string{{}, {"x"}}},
	})
	lines := []string{
		"GO-2026-0201  example.com/parser v1.4.0  FAIL  past grace since 2026-01-19",
		"  Called from load.go:9", "  Fix: go get example.com/parser@v1.4.1",
	}
	first := "govulncheck v1.10.0 could not be built with go1.27.3"
	// The error's line begins with the name this system's Go gives its lookup.
	statPrefix := "  " + floortest.StatOp() + " "
	if runs != 1 || res.Outcome != checks.Fail || res.Note != "1 past grace" || len(res.Groups) != 1 ||
		!slices.Equal(res.Groups[0].Lines, lines) || len(res.Text) != 3 || res.Text[0] != first ||
		!strings.HasPrefix(res.Text[1], statPrefix) || res.Text[2] != folderLine(folder) {
		t.Fatalf("%+v, %d runs; want a FAIL with the advisory and the error's lines", res, runs)
	}
}

// TestTheSameGapFromTwoTagSets: two tag sets that are the gap with the same words show its text once.
func TestTheSameGapFromTwoTagSets(t *testing.T) {
	res, runs, _ := vulnCheck(t, standard, noon, noLookup(t), checks.GoVulnDB, repo.TagPlan{Sets: [][]string{{}, {"x"}}},
		func([]string) tools.Output { return gapOut() })
	want := []string{
		"govulncheck could not reach the Go vulnerability database:", "  " + strings.TrimSuffix(gapOut().Stderr, "\n"),
		"The cause is in this machine's network, its proxy or the database's server, not in this code. Do not change code to fix it.",
	}
	if len(runs) != 2 || res.Outcome != checks.Gap || !slices.Equal(res.Text, want) {
		t.Fatalf("%+v, runs %q", res, runs)
	}
}

// TestARunThatCouldNotRunBesideAnUndatedAdvisory: both are error; the note is the run's, and the
// advisory's sentence comes before the run's text.
func TestARunThatCouldNotRunBesideAnUndatedAdvisory(t *testing.T) {
	jan4 := time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)
	undated := adv{"GO-2026-0204", "example.com/parser", "v1.4.0", "v1.4.1", "", "called", "load.go", 9}
	res, _, _ := vulnCheck(t, standard, noon, on("example.com/parser", "v1.4.1", jan4), "file:///db", repo.TagPlan{Sets: [][]string{{}, {"x"}}},
		func(args []string) tools.Output {
			if slices.Contains(args, "-tags") {
				return tools.Output{Code: 3, Stderr: "boom\n"}
			}
			return tools.Output{Stdout: vulnStream(undated)}
		})
	text := "The advisory GO-2026-0204 for example.com/parser has no publication date that gofloor can read, so its grace period cannot be worked out."
	if res.Outcome != checks.Error || res.Note != "govulncheck could not run" || len(res.Text) < 2 || res.Text[0] != text || res.Text[1] != "govulncheck -tags x exited with 3:" {
		t.Fatalf("%+v", res)
	}
}

// vulnCaseAt is vulnCase with the standard policy, noon, no dates and the address given.
func vulnCaseAt(t *testing.T, address string, out tools.Output) checks.Result {
	t.Helper()
	res, _, _ := vulnCheck(t, standard, noon, noLookup(t), address, oneSet, func([]string) tools.Output { return out })
	return res
}

// TestVulnerabilitiesRunsThatCouldNotRun: a run whose file could not start is never read and never
// the gap, even with the real address and the gap's words; a stream gofloor cannot read could not
// run. Each text ends with the tool's folder (5, rule 10).
func TestVulnerabilitiesRunsThatCouldNotRun(t *testing.T) {
	refused := "govulncheck: fetching vulnerabilities: Get \"" + checks.GoVulnDB + "/index/modules.json.gz\": dial tcp: connection refused\n"
	// The words after gofloor's "not JSON: " are Go's own decoder's; a later Go may reword them.
	_, tokenErr := json.NewDecoder(strings.NewReader("not JSON\n")).Token()
	if tokenErr == nil {
		t.Fatal("the decoder read not JSON")
	}
	notJSON := "govulncheck -tags a,b printed what gofloor cannot read: message 1: not JSON: " + tokenErr.Error()
	tests := []struct {
		name  string
		tags  []string
		out   tools.Output
		first string
		whole bool
	}{
		{
			"could not start", nil,
			tools.Output{Code: -1, Err: errors.New("fork/exec govulncheck: permission denied"), Stdout: vulnStream(), Stderr: refused},
			"govulncheck could not start or was stopped: fork/exec govulncheck: permission denied", false,
		},
		{"not JSON", []string{"a", "b"}, tools.Output{Stdout: "not JSON\n"}, notJSON, true},
		{"no message", nil, tools.Output{}, "govulncheck printed what gofloor cannot read: no message", false},
	}
	for _, tt := range tests {
		res, _, folder := vulnCheck(t, standard, noon, noLookup(t), checks.GoVulnDB, repo.TagPlan{Sets: [][]string{tt.tags}}, func([]string) tools.Output { return tt.out })
		last := "The tool is in " + checks.Printable(folder) + "; removing that folder makes the next run build it again."
		if res.Outcome != checks.Error || res.Note != "govulncheck could not run" || res.Gap != "" || len(res.Text) < 2 || res.Text[0] != tt.first || res.Text[len(res.Text)-1] != last {
			t.Errorf("%s: %+v", tt.name, res)
		}
		if tt.whole {
			if want := []string{tt.first, "  not JSON", last}; !slices.Equal(res.Text, want) {
				t.Errorf("%s: Text %q, want %q", tt.name, res.Text, want)
			}
		}
	}
}

// TestVulnerabilitiesWhenTheToolCannotBeHad: a ledger with no govulncheck, no cache folder and an
// error of Pinned.Run each end the check as a tool that could not be had, and govulncheck never
// runs.
func TestVulnerabilitiesWhenTheToolCannotBeHad(t *testing.T) {
	tests := []struct {
		name   string
		ledger *ledger.Ledger
		tools  tools.Pinned
		text   []string
	}{
		{"no govulncheck", &ledger.Ledger{}, tools.Pinned{Dir: floortest.ToolsDir(t)}, []string{"this ledger pins no govulncheck"}},
		{
			"no cache folder", vulnLedger(),
			tools.Pinned{Err: errors.New("neither $XDG_CACHE_HOME nor $HOME are defined")},
			[]string{"govulncheck could not be had: gofloor has no cache folder: neither $XDG_CACHE_HOME nor $HOME are defined"},
		},
		{"a relative tools' folder", vulnLedger(), tools.Pinned{Dir: "tools"}, []string{"govulncheck could not be had: the tools' folder \"tools\" is not an absolute path"}},
	}
	for _, tt := range tests {
		ran := false
		res := checks.Vulnerabilities.Run(context.Background(), checks.Input{
			Shared: checks.Shared{Policy: standard, Ledger: tt.ledger, Tools: tt.tools, VulnDB: "file:///db", Now: func() time.Time { return noon }, Dates: noLookup(t)},
			Module: &repo.Module{Path: ".", Dir: t.TempDir()}, Tags: oneSet,
			Go: tools.Go{Toolchain: "go1.27.3", Exec: func(context.Context, string, []string, []string) tools.Output { ran = true; return tools.Output{} }},
		})
		if res.Outcome != checks.Error || res.Note != "govulncheck could not be had" || ran || !slices.Equal(res.Text, tt.text) {
			t.Errorf("%s: %+v, ran %v", tt.name, res, ran)
		}
	}
}

// vulnRuns runs Vulnerabilities as vulnCase does, with the tag plan tags and govulncheck answering
// every run with vulnStream(), and gives the argument lists govulncheck got.
func vulnRuns(t *testing.T, tags repo.TagPlan) [][]string {
	t.Helper()
	res, runs, _ := vulnCheck(t, standard, noon, noLookup(t), "file:///db", tags, func([]string) tools.Output { return tools.Output{Stdout: vulnStream()} })
	if res.Outcome != checks.OK || res.Note != "" {
		t.Fatalf("not a clean run: %+v", res)
	}
	return runs
}

// TestVulnerabilitiesRunsOncePerTagSet: one run of govulncheck for each tag set, with the test files
// and the set's tags before ./... (5, rule 3; 6.2, rule 5).
func TestVulnerabilitiesRunsOncePerTagSet(t *testing.T) {
	runs := vulnRuns(t, repo.TagPlan{Sets: [][]string{{}, {"e2e"}, {"a", "b"}}})
	base := []string{"-format", "json", "-db", "file:///db", "-test"}
	want := [][]string{
		append(slices.Clone(base), "./..."),
		append(slices.Clone(base), "-tags", "e2e", "./..."),
		append(slices.Clone(base), "-tags", "a,b", "./..."),
	}
	if !reflect.DeepEqual(runs, want) {
		t.Fatalf("runs %q, want %q", runs, want)
	}
}
