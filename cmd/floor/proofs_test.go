package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/tools"
)

// raceRuns skips a test whose fixture needs the race detector on a host that cannot run it.
func raceRuns(t *testing.T) {
	t.Helper()
	h := repo.Host()
	g := tools.Go{Dir: t.TempDir(), Toolchain: floortest.Toolchain(t), Env: floortest.Env(t)}
	if !repo.RaceSupported(h) || (repo.RaceNeedsCgo(h) && !g.CCWorks(context.Background())) {
		t.Skipf("the race detector cannot run on this host (%s)", h)
	}
}

// ranAndPassed reports whether out holds a summary line of check that reads ok or gap; gap is
// what a host gives where the race detector cannot run, outside CI.
func ranAndPassed(out, check string) bool {
	return strings.Contains(out, fmt.Sprintf("\n%-18sok ", check)) || strings.Contains(out, fmt.Sprintf("\n%-18sgap ", check))
}

// lineOf gives the summary line of check in out, the output of a run of one module, without its
// newline; empty when out has none.
func lineOf(out, check string) string {
	prefix := fmt.Sprintf("%-18s", check)
	for line := range strings.SplitSeq(out, "\n") {
		if strings.HasPrefix(line, prefix) {
			return line
		}
	}
	return ""
}

func TestEveryRowHasItsFixture(t *testing.T) {
	for _, row := range ledger.Embedded().Rows {
		if _, err := os.Stat(filepath.Join(floortest.ModuleRoot(t), filepath.FromSlash(row.Fixture), "go.mod")); err != nil {
			t.Errorf("row %s: %v", row.Rule, err)
		}
	}
}

// TestRowProofs is proofs 1 and 2 of 9.3 for every row.
func TestRowProofs(t *testing.T) {
	l := ledger.Embedded()
	for _, row := range l.Rows {
		t.Run(row.Rule, func(t *testing.T) {
			t.Parallel()
			if row.Rule == "test" {
				raceRuns(t)
			}
			name := path.Base(row.Fixture)
			env := floortest.Env(t)
			// A fixture with a go.sum has dependencies, which only the module proxy holds.
			if _, err := os.Stat(filepath.Join(floortest.ModuleRoot(t), filepath.FromSlash(row.Fixture), "go.sum")); err == nil {
				env = floortest.Env(t, floortest.ModuleProxy(t)...)
			} else if !errors.Is(err, fs.ErrNotExist) {
				t.Fatal(err)
			}
			code, out := runFloor(t, floortest.Fixture(t, name), l, env, "check")
			if code != 1 || !strings.Contains(out, "\n  "+row.Rule+" (") || !strings.Contains(out, "): "+row.DefectClass+"\n") ||
				!strings.Contains(out, "\n    Why: "+row.Reason+"\n") {
				t.Errorf("proof 1: code %d, output:\n%s", code, out)
			}
			if row.Fix != "" && !strings.Contains(out, "\n    Fix: "+row.Fix+"\n") {
				t.Errorf("proof 1: output lacks the row's fix %q", row.Fix)
			}
			for _, e := range row.Expect {
				if !strings.Contains(out, e) {
					t.Errorf("proof 1: output lacks %q", e)
				}
			}
			// Proof 2: exit 0 alone would also hold if the other checks were absent or not run.
			code, out = runFloor(t, floortest.Fixture(t, name), l.Without(row.Rule), env, "check")
			if code != 0 || !strings.HasPrefix(lastLine(out), "Result: PASS") {
				t.Errorf("proof 2, with the row switched off: code %d, output:\n%s", code, out)
			}
			for _, other := range l.Rows {
				if other.Rule == row.Rule {
					continue
				}
				if !ranAndPassed(out, other.Check) {
					t.Errorf("proof 2, with the row switched off: check %s of row %s did not run and pass, output:\n%s", other.Check, other.Rule, out)
				}
			}
			if line := lineOf(out, row.Check); line != "" && !l.Without(row.Rule).HasCheck(row.Check) {
				t.Errorf("proof 2, with the row switched off: the summary holds %q, a line of a check with no row; output:\n%s", line, out)
			}
		})
	}
}

// TestProofOneAlone covers the fixtures that 9.3 proves by proof 1 alone (C8).
func TestProofOneAlone(t *testing.T) {
	tests := []struct {
		fixture, rule string
		expect        []string
	}{
		{"build-compile", "build", []string{"main.go:6:14  undefined: greeting"}},
		{"test-fail", "test", []string{"--- FAIL: TestAdd", "Add(2, 3) = -1, want 5", "Reproduce: env GOTOOLCHAIN="}},
		{"test-order", "test", []string{"ran after"}},
		{"nolintlint-unused", "nolintlint", []string{"main.go:13:25  directive `//nolint:errcheck // printing to the console cannot fail here` is unused for linter \"errcheck\""}},
	}
	for _, tt := range tests {
		t.Run(tt.fixture, func(t *testing.T) {
			t.Parallel()
			l := ledger.Embedded()
			row, ok := l.Row(tt.rule)
			if !ok {
				t.Fatalf("the ledger has no row %s", tt.rule)
			}
			code, out := runFloor(t, floortest.Fixture(t, tt.fixture), l, floortest.Env(t), "check")
			if code != 1 || !strings.Contains(out, "\n  "+tt.rule+" (") || !strings.Contains(out, "): "+row.DefectClass+"\n") ||
				!strings.Contains(out, "\n    Why: "+row.Reason+"\n") {
				t.Fatalf("code %d, output:\n%s", code, out)
			}
			for _, e := range tt.expect {
				if !strings.Contains(out, e) {
					t.Errorf("output lacks %q", e)
				}
			}
		})
	}
}

// TestALineOfManyTagsIsAnError proves the cap by proof 1 alone, as TestProofOneAlone's fixtures
// are: the module is stopped before any check, as a refused module is.
func TestALineOfManyTagsIsAnError(t *testing.T) {
	code, out := runFloor(t, floortest.Fixture(t, "many-tags"), ledger.Embedded(), floortest.Env(t), "check")
	const cause = "many.go: the build line names 17 tags, more than the 16 gofloor discovers in one line"
	if code != 2 || strings.Count(out, cause) != 1 ||
		lastLine(out) != "Result: ERROR (tidy, compromised, build, lint, deadexport, vulnerabilities, test, crap)" {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
	for _, name := range []string{"tidy", "compromised", "build", "lint", "deadexport", "vulnerabilities", "test", "crap"} {
		if !strings.Contains(out, fmt.Sprintf("\n%-18serror   0.0 s   build tags could not be discovered\n", name)) {
			t.Errorf("no error line for %s:\n%s", name, out)
		}
	}
}

func TestRefusals(t *testing.T) {
	tests := []struct{ goMod, cause, note string }{
		{
			"module example.com/r\n\ngo 1.25.0\n",
			"The go line names Go 1.25, a release this gofloor version was not proven with. Supported releases: 1.26, 1.27.", "Go release not supported",
		},
		{
			"module example.com/r\n",
			"go.mod has no go line, which the Go command reads as go 1.16, a release this gofloor version was not proven with. Supported releases: 1.26, 1.27.", "Go release not supported",
		},
		{
			"module example.com/r\n\ngo 1.27.0\n\ntoolchain go1.26.0\n",
			"The toolchain line go1.26.0 is older than the go line 1.27.0. For this repository's owners: remove the toolchain line, or raise it to go1.27.0 or later.",
			"toolchain line refused",
		},
		{
			"module example.com/r\n\ngo 1.26.0\n\ntoolchain default\n",
			"The toolchain line reads default. For this repository's owners: remove it, or write toolchain go1.26.0 or later.",
			"toolchain line refused",
		},
	}
	for _, tt := range tests {
		dir := floortest.WriteModule(t, map[string]string{"go.mod": tt.goMod, "main.go": "package main\n\nfunc main() {}\n"})
		code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check")
		if code != 2 || strings.Count(out, tt.cause) != 1 || lastLine(out) != "Result: ERROR (tidy, compromised, build, lint, deadexport, vulnerabilities, test, crap)" ||
			!strings.HasPrefix(out, "floor v0.0.0-test · profile standard · target linux/amd64\n") {
			t.Errorf("%q: code %d, output:\n%s", tt.goMod, code, out)
		}
		for _, name := range []string{"tidy", "compromised", "build", "lint", "deadexport", "vulnerabilities", "test", "crap"} {
			if !strings.Contains(out, fmt.Sprintf("\n%-18serror   0.0 s   %s\n", name, tt.note)) {
				t.Errorf("%q: no error line for %s", tt.goMod, name)
			}
		}
	}
}

func TestAToolchainThatCannotBeHad(t *testing.T) {
	dir := floortest.WriteModule(t, map[string]string{
		"go.mod":  "module example.com/missing\n\ngo 1.26.0\n\ntoolchain go1.26.99\n",
		"main.go": "package main\n\nfunc main() {}\n",
	})
	// An empty module cache of its own, so that the failed lookup writes nothing in the real one.
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t, "GOMODCACHE="+t.TempDir()), "check")
	if code != 2 || !strings.Contains(out, "\ntidy              error   0.0 s   toolchain go1.26.99 could not be had\n") ||
		!strings.Contains(out, "the toolchain go1.26.99 could not be had") || !strings.Contains(out, "toolchain not available") ||
		lastLine(out) != "Result: ERROR (tidy, compromised, build, lint, deadexport, vulnerabilities, test, crap)" {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

func TestNestedModules(t *testing.T) {
	code, out := runFloor(t, floortest.Fixture(t, "nested"), ledger.Embedded(), floortest.Env(t), "check")
	want := []string{
		"\n\n.\ntidy ", "\n\nempty\ntidy ", "\n\ntools\ntidy ",
		"\n\nSkipped folders\n" +
			"  .hidden: Go files not checked; the folder's name begins with a dot\n" +
			"  _old: Go files not checked; the folder's name begins with an underscore\n" +
			"  gen: Go files not checked; an ignore line in go.mod names it\n" +
			"  testdata/inner: module not checked; it is inside testdata, which is not searched\n",
	}
	if code != 0 {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
	for _, w := range want {
		if !strings.Contains(out, w) {
			t.Errorf("output lacks %q:\n%s", w, out)
		}
	}
	// Each module's summary is a block of its own, headed by its path.
	blocks := map[string]string{}
	for b := range strings.SplitSeq(out, "\n\n") {
		heading, _, _ := strings.Cut(b, "\n")
		blocks[heading] = b + "\n"
	}
	for _, module := range []string{".", "tools"} {
		if !strings.Contains(blocks[module], "\nbuild             ok ") || !ranAndPassed(blocks[module], "test") {
			t.Errorf("the block of module %s lacks build ok, or test ok or gap:\n%s", module, out)
		}
	}
	if w := "\nbuild             not run  0.0 s   no packages\nlint              not run  0.0 s   no packages\ndeadexport        not run  0.0 s   no packages\nvulnerabilities   not run  0.0 s   no packages\ntest              not run  0.0 s   no packages\n"; !strings.Contains(blocks["empty"], w) {
		t.Errorf("the block of module empty lacks %q:\n%s", w, out)
	}
}

func TestTheRaceGapIsNamed(t *testing.T) {
	if !repo.RaceNeedsCgo(repo.Host()) {
		t.Skip("on this host the race detector needs no C compiler, so its gap cannot be provoked (9.3)")
	}
	dir := floortest.Fixture(t, "clean")
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t, "CC=floor-no-such-cc"), "check")
	if code != 0 || !strings.Contains(out, "\ntest              gap ") ||
		!strings.Contains(out, "\n\nNot verified on this host\n  test: the race detector cannot run (no working C compiler), so the tests ran without it\n") ||
		lastLine(out) != "Result: PASS with gaps (test)" {
		t.Fatalf("outside CI: code %d, output:\n%s", code, out)
	}
	code, out = runFloor(t, dir, ledger.Embedded(), floortest.Env(t, "CC=floor-no-such-cc", "CI=true"), "check")
	if code != 2 || !strings.Contains(out, "\ntest              gap ") || lastLine(out) != "Result: ERROR (test)" {
		t.Fatalf("in CI: code %d, output:\n%s", code, out)
	}
}

func TestTheHostGapFixturePassesOnLinux(t *testing.T) {
	if h := repo.Host(); h.OS != "linux" {
		t.Skipf("the fixture builds only on Linux and this host is %s; TestTheHostGapIsNamed runs it here", h)
	}
	code, out := runFloor(t, floortest.Fixture(t, "host-gap"), ledger.Embedded(), floortest.Env(t), "check")
	// The host gap's text is refused, so a gap on the test line can only be the race gap.
	if code != 0 || strings.Contains(out, "does not build for this host") || !ranAndPassed(out, "test") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestTheHostGapIsNamed provokes the host gap of 5.1 (9.3): on another system, b's files are all
// for Linux and c does not compile, so the tests of 2 packages do not run, and a's Linux test file
// does not build there.
func TestTheHostGapIsNamed(t *testing.T) {
	h := repo.Host()
	if h.OS == "linux" {
		t.Skip("the fixture builds on Linux, so the host gap cannot be provoked here; the macOS and Windows jobs run it")
	}
	dir := floortest.Fixture(t, "host-gap")
	want := "the code does not build for this host (" + h.String() + "), so the tests of 2 packages did not run; " +
		"1 test file does not build for this host (" + h.String() + "), so its tests did not run"
	entry := func(out string) bool {
		return slices.ContainsFunc(strings.Split(out, "\n"), func(l string) bool {
			return strings.HasPrefix(l, "  test: ") && strings.HasSuffix(l, want) // the race gap may come first
		})
	}
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check")
	if code != 0 || !strings.Contains(out, "\ntest              gap ") || !entry(out) {
		t.Fatalf("outside CI: code %d, output:\n%s", code, out)
	}
	code, out = runFloor(t, dir, ledger.Embedded(), floortest.Env(t, "CI=true"), "check")
	if code != 2 || !entry(out) {
		t.Fatalf("in CI: code %d, output:\n%s", code, out)
	}
}

// TestTheRaceOrCgoGapIsNamed provokes the gap of R3, point 1 with the C compiler disabled (9.3): on
// every host the test run then has cgo off, so the test file of test-needs-cgo behind
// //go:build cgo runs nowhere here. On Linux and Windows the race gap comes first.
func TestTheRaceOrCgoGapIsNamed(t *testing.T) {
	const want = "1 test file needs the race detector or cgo, which the test run on this host does not have, so its tests did not run"
	entry := func(out string) bool {
		return slices.ContainsFunc(strings.Split(out, "\n"), func(l string) bool {
			return strings.HasPrefix(l, "  test: ") && strings.HasSuffix(l, want)
		})
	}
	dir := floortest.Fixture(t, "test-needs-cgo")
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t, "CC=floor-no-such-cc"), "check")
	if code != 0 || !strings.Contains(out, "\ntest              gap ") || !entry(out) || lastLine(out) != "Result: PASS with gaps (test)" {
		t.Fatalf("outside CI: code %d, output:\n%s", code, out)
	}
	code, out = runFloor(t, dir, ledger.Embedded(), floortest.Env(t, "CC=floor-no-such-cc", "CI=true"), "check")
	if code != 2 || !entry(out) || lastLine(out) != "Result: ERROR (test)" {
		t.Fatalf("in CI: code %d, output:\n%s", code, out)
	}
}

// firstRun reports whether the test run on this host has the race detector and cgo on, as test
// decides them (5, rule 6).
func firstRun(t *testing.T) (race, cgo bool) {
	t.Helper()
	h := repo.Host()
	g := tools.Go{Dir: t.TempDir(), Toolchain: floortest.Toolchain(t), Env: floortest.Env(t)}
	cgo = g.CCWorks(context.Background())
	return repo.RaceSupported(h) && (cgo || !repo.RaceNeedsCgo(h)), cgo
}

// TestTestsLeftOutOfTheFirstRunRunInTheSecond: a package whose files all build only without the
// race detector (test-norace) or only without cgo (test-nocgo), and a test file that builds only
// without the race detector beside other code (test-norace-file), are tested without them. A failing
// test there fails the check on every host. A passing one passes with the note where the first run
// has the race detector, and for test-nocgo cgo as well, so that no race gap makes the line a gap.
func TestTestsLeftOutOfTheFirstRunRunInTheSecond(t *testing.T) {
	tests := []struct {
		fixture, file, failing, pkg, passing string
		needsCgo                             bool // whether the passing variant also needs cgo in the first run
	}{
		{
			"test-norace", "slow/slow_test.go", "TestWithoutTheRaceDetector", "./slow",
			"//go:build !race\n\npackage slow\n\nimport \"testing\"\n\nfunc TestWithoutTheRaceDetector(t *testing.T) {}\n", false,
		},
		{
			"test-nocgo", "pure/pure_test.go", "TestWithoutCgo", "./pure",
			"//go:build !cgo\n\npackage pure\n\nimport \"testing\"\n\nfunc TestWithoutCgo(t *testing.T) {}\n", true,
		},
		{
			"test-norace-file", "allocs_test.go", "TestAllocs", ".",
			"//go:build !race\n\npackage add\n\nimport \"testing\"\n\nfunc TestAllocs(t *testing.T) {}\n", false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.fixture, func(t *testing.T) {
			t.Parallel()
			code, out := runFloor(t, floortest.Fixture(t, tt.fixture), ledger.Embedded(), floortest.Env(t), "check")
			reproduce := slices.ContainsFunc(strings.Split(out, "\n"), func(l string) bool {
				return strings.HasPrefix(l, "    Reproduce: env GOTOOLCHAIN=") && strings.HasSuffix(l, " "+tt.pkg)
			})
			// The report ends with "Rerun one check:" after a FAIL, and a host with a gap adds
			// "; gaps: test" to the result line.
			if code != 1 || !strings.Contains(out, "\ntest              FAIL ") || !strings.Contains(out, "--- FAIL: "+tt.failing) || !reproduce ||
				!strings.Contains(out, "\nResult: FAIL (test)") {
				t.Fatalf("with the failing test: code %d, output:\n%s", code, out)
			}
			race, cgo := firstRun(t)
			if !race || tt.needsCgo && !cgo {
				t.Skipf("the test run on this host (%s) lacks the race detector or cgo, so the passing variant would read gap or need no second run", repo.Host())
			}
			dir := floortest.Fixture(t, tt.fixture)
			if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(tt.file)), []byte(tt.passing), 0o644); err != nil {
				t.Fatal(err)
			}
			code, out = runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check")
			if code != 0 || !strings.Contains(out, "\ntest              ok ") ||
				!strings.Contains(out, "; 1 package tested without the race detector and cgo") || lastLine(out) != "Result: PASS" {
				t.Fatalf("with the passing test: code %d, output:\n%s", code, out)
			}
		})
	}
}

// TestAToolchainThatCannotBuildIsNotAFailure: with a C compiler that answers --version but cannot
// compile (CGO_CFLAGS=-nostdinc hides the C headers), runtime/cgo does not build; that is a test run
// that could not run, never a failure of the clean module's code (M7). The module is the clean
// fixture with one more file, which imports C: on a host whose race detector needs no cgo, darwin,
// the clean files alone build no C, and there is nothing to break.
func TestAToolchainThatCannotBuildIsNotAFailure(t *testing.T) {
	if g := (tools.Go{Dir: t.TempDir(), Toolchain: floortest.Toolchain(t), Env: floortest.Env(t)}); !g.CCWorks(context.Background()) {
		t.Skip("this host has no working C compiler, so the test run has cgo off and builds no C")
	}
	code, out := runFloor(t, floortest.Fixture(t, "clean-cgo"), ledger.Embedded(),
		floortest.Env(t, "CGO_CFLAGS=-nostdinc"), "check")
	if code != 2 || !strings.Contains(out, "\ntest              error ") ||
		!strings.Contains(out, "\n  go test could not build runtime/cgo, which is not part of this module:\n") || lastLine(out) != "Result: ERROR (test)" {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}
