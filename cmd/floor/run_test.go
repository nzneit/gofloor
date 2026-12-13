package main

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"maps"
	"net"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/crap"
	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/settings"
	"github.com/nzneit/gofloor/internal/tools"
)

// testNow is the clock of every run in these tests; the state file that runFloor writes names it,
// so that no run refreshes unless its test asks for one (9.3).
var testNow = time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)

// testInvocationWithoutTools gives the invocation of a test run with every seam filled as
// testInvocation does but the pinned tools' folder, which stays empty: it is for a test whose
// check needs no tool.
func testInvocationWithoutTools(t *testing.T, cache, dir string, l *ledger.Ledger, env []string, out io.Writer, args ...string) invocation {
	t.Helper()
	return invocation{
		args: args, dir: dir, env: env, stdout: out, ledger: l, version: "v0.0.0-test", cacheDir: cache,
		archive: floortest.RefusingAddress(t), now: func() time.Time { return testNow },
		vulnDB: floortest.VulnDB(t, "default"), dates: testDates,
	}
}

// testInvocation gives the invocation of a test run with every seam filled as the suite
// needs it: the cache folder given, an archive address that refuses, the fixed clock, the built
// tools, the suite's default vulnerability database and the fixed dates. A test that needs another
// value changes that field of the result.
func testInvocation(t *testing.T, cache, dir string, l *ledger.Ledger, env []string, out io.Writer, args ...string) invocation {
	t.Helper()
	inv := testInvocationWithoutTools(t, cache, dir, l, env, out, args...)
	inv.toolsDir = builtTools(t)
	return inv
}

// testDates is the date lookup of every run in these tests: the dates of the fixed versions that the
// suite's databases name, and false for any other.
func testDates(_ context.Context, _ tools.Go, module, version string) (time.Time, bool) {
	at, ok := map[string]time.Time{
		"example.com/parser@v1.4.1":                         time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC),
		"golang.org/toolchain@v0.0.1-go1.26.50.linux-amd64": time.Date(2026, 5, 28, 0, 0, 0, 0, time.UTC),
		"golang.org/toolchain@v0.0.1-go1.27.50.linux-amd64": time.Date(2026, 5, 28, 0, 0, 0, 0, time.UTC),
	}[module+"@"+version]
	return at, ok
}

// runFloorIn runs floor in dir with the ledger l and the environment env, with cache as gofloor's
// cache folder and the other seams as testInvocation fills them.
func runFloorIn(t *testing.T, cache, dir string, l *ledger.Ledger, env []string, args ...string) (int, string) {
	t.Helper()
	var out strings.Builder
	code := run(context.Background(), testInvocation(t, cache, dir, l, env, &out, args...))
	return code, out.String()
}

// runFloor runs floor as runFloorIn does, in a cache folder of the test's own that holds the fixed
// archive, last refreshed at testNow (K9; 9.3).
func runFloor(t *testing.T, dir string, l *ledger.Ledger, env []string, args ...string) (int, string) {
	t.Helper()
	return runFloorIn(t, floortest.CacheFolder(t, floortest.Records(t, "fixed"), testNow), dir, l, env, args...)
}

// runFloorDB runs floor as runFloor does, with db as the vulnerability database's address and dates
// as the date lookup.
func runFloorDB(t *testing.T, db string, dates checks.DateLookup, dir string, l *ledger.Ledger, env []string, args ...string) (int, string) {
	t.Helper()
	var out strings.Builder
	inv := testInvocation(t, floortest.CacheFolder(t, floortest.Records(t, "fixed"), testNow), dir, l, env, &out, args...)
	inv.vulnDB, inv.dates = db, dates
	code := run(context.Background(), inv)
	return code, out.String()
}

// lastLine gives the last line of out, without its newline.
func lastLine(out string) string {
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	return lines[len(lines)-1]
}

// TestCheckOnTheCleanModule is proof 3 of 9.3: the clean module passes with every row on.
func TestCheckOnTheCleanModule(t *testing.T) {
	code, out := runFloor(t, floortest.Fixture(t, "clean"), ledger.Embedded(), floortest.Env(t), "check")
	header := "floor v0.0.0-test · profile standard · " + floortest.Toolchain(t) + " · target linux/amd64\n\n"
	if code != 0 || !strings.HasPrefix(out, header) || !strings.HasPrefix(lastLine(out), "Result: PASS") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
	for _, p := range []string{"\ntidy              ok", "\ncompromised       ok", "\nbuild             ok", "\nlint              ok", "\ndeadexport        ok", "\nvulnerabilities   ok", "\ncrap              ok"} {
		if !strings.Contains(out, p) {
			t.Errorf("output lacks %q", p)
		}
	}
	if strings.Contains(out, "could not be refreshed") {
		t.Errorf("a run with a fresh state file refreshed, output:\n%s", out)
	}
	if !ranAndPassed(out, "test") {
		t.Errorf("test did not run and pass, output:\n%s", out)
	}
}

// TestACheckWritesNothingInTheModule: a run of every check on the clean module leaves each path
// under the module's folder and each file's content as they were, and writes the lint
// configuration into the cache folder's lint folder, its one file (section 8, "Where gofloor
// writes").
func TestACheckWritesNothingInTheModule(t *testing.T) {
	dir := floortest.Fixture(t, "clean")
	before := floortest.Tree(t, dir)
	cache := floortest.CacheFolder(t, floortest.Records(t, "fixed"), testNow)
	code, out := runFloorIn(t, cache, dir, ledger.Embedded(), floortest.Env(t), "check")
	if code != 0 {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
	if after := floortest.Tree(t, dir); !maps.Equal(before, after) {
		t.Errorf("check changed the module's files:\nbefore %q\nafter  %q", before, after)
	}
	entries, err := os.ReadDir(filepath.Join(cache, "lint"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if len(entries) != 1 || !entries[0].Type().IsRegular() || !regexp.MustCompile(`^config-[0-9a-f]{64}\.json$`).MatchString(entries[0].Name()) {
		t.Errorf("the cache folder's lint folder holds %q; want one file config-<hex>.json", names)
	}
}

func TestCommandLinesGofloorDoesNotAccept(t *testing.T) {
	valid := "Valid checks: tidy, compromised, build, lint, deadexport, vulnerabilities, test, crap\n"
	usage := "Usage: go tool floor check [check ...]\n       go tool floor fix\n       go tool floor init [--profile strict]\n"
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"check", "lnt"}, valid + "Result: ERROR (unknown check \"lnt\")\n"},
		{[]string{"check", "-v"}, valid + "Result: ERROR (unknown flag \"-v\")\n"},
		{[]string{"fx"}, usage + valid + "Result: ERROR (unknown command \"fx\")\n"},
		{[]string{"fix", "now"}, usage + valid + "Result: ERROR (fix takes no argument: \"now\")\n"},
		{[]string{"-h"}, usage + valid + "Result: ERROR (unknown flag \"-h\")\n"},
		{nil, usage + valid + "Result: ERROR (no command)\n"},
		{[]string{"check", "lnt", "-v"}, valid + "Result: ERROR (unknown flag \"-v\")\n"},
	}
	for _, tt := range tests {
		if code, out := runFloor(t, t.TempDir(), ledger.Embedded(), floortest.Env(t), tt.args...); code != 2 || out != tt.want {
			t.Errorf("%q: code %d, output\n%s\nwant\n%s", tt.args, code, out, tt.want)
		}
	}
}

// TestAnArgumentCannotForgeTheResultLine: an argument that holds a newline is quoted, so that the
// last line stays gofloor's own Result line.
func TestAnArgumentCannotForgeTheResultLine(t *testing.T) {
	for _, args := range [][]string{
		{"-x\nResult: PASS"},
		{"fix\nResult: PASS"},
		{"fix", "x\nResult: PASS"},
		{"init", "x\nResult: PASS"},
		{"init", "--profile", "x\nResult: PASS"},
		{"check", "-x\nResult: PASS"},
		{"check", "lnt\nResult: PASS"},
	} {
		code, out := runFloor(t, t.TempDir(), ledger.Embedded(), floortest.Env(t), args...)
		forged := slices.ContainsFunc(strings.Split(out, "\n"), func(l string) bool { return strings.HasPrefix(l, "Result: PASS") })
		if code != 2 || !strings.HasPrefix(lastLine(out), "Result: ERROR (") || !strings.HasSuffix(lastLine(out), ")") || forged {
			t.Errorf("%q: code %d, output\n%s", args, code, out)
		}
	}
}

func TestInCI(t *testing.T) {
	tests := []struct {
		env  []string
		want bool
	}{
		{[]string{"CI=true", "CI=false"}, false},
		{[]string{"CI=false", "CI=true"}, true},
		{[]string{"CI=1"}, false},
		{[]string{"CI=TRUE"}, false},
		{[]string{"HOME=/"}, false},
		{[]string{"ci=true"}, runtime.GOOS == "windows"},
		{[]string{"CI=true"}, true},
	}
	for _, tt := range tests {
		if got := inCI(tt.env); got != tt.want {
			t.Errorf("inCI(%q) = %v, want %v", tt.env, got, tt.want)
		}
	}
}

func TestNoGoModAbove(t *testing.T) {
	dir := t.TempDir()
	for p := dir; ; p = filepath.Dir(p) {
		if _, err := os.Stat(filepath.Join(p, "go.mod")); err == nil {
			t.Skipf("a go.mod above the temporary folder (%s) makes this case impossible here", p)
		}
		if filepath.Dir(p) == p {
			break
		}
	}
	for _, command := range []string{"check", "init"} {
		code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), command)
		want := "floor v0.0.0-test · target linux/amd64\n\nResult: ERROR (no go.mod in " + dir + " or any folder above it)\n"
		if code != 2 || out != want {
			t.Fatalf("%s: code %d, output\n%s\nwant\n%s", command, code, out, want)
		}
	}
}

func TestInvalidSettings(t *testing.T) {
	dir := floortest.Fixture(t, "clean")
	if err := os.WriteFile(filepath.Join(dir, "floor.json"), []byte(`{"profile": "lenient"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check")
	want := "floor v0.0.0-test · " + floortest.Toolchain(t) + " · target linux/amd64\n\nResult: ERROR (floor.json: profile must be \"standard\" or \"strict\")\n"
	if code != 2 || out != want {
		t.Fatalf("code %d, output\n%s\nwant\n%s", code, out, want)
	}
}

func TestAFloorJSONInANestedModule(t *testing.T) {
	code, out := runFloor(t, floortest.Fixture(t, "nested-floor-json"), ledger.Embedded(), floortest.Env(t), "check")
	want := "floor v0.0.0-test · profile standard · " + floortest.Toolchain(t) + " · target linux/amd64\n\n" +
		"Result: ERROR (floor.json in sub is not read; only the root module's floor.json is)\n"
	if code != 2 || out != want {
		t.Fatalf("code %d, output\n%s\nwant\n%s", code, out, want)
	}
}

func TestNamedChecksRunWhatTheyNeed(t *testing.T) {
	code, out := runFloor(t, floortest.Fixture(t, "build-vet"), ledger.Embedded(), floortest.Env(t), "check", "test")
	if code != 1 || strings.Contains(out, "\ntidy ") || !strings.Contains(out, "\ncompromised       ok") || !strings.Contains(out, "\nbuild             FAIL") ||
		!strings.Contains(out, "\ntest              not run  0.0 s   the build failed\n") || !strings.Contains(out, "\nResult: FAIL (build)\n") {
		t.Fatalf("check test: code %d, output:\n%s", code, out)
	}
	code, out = runFloor(t, floortest.Fixture(t, "build-vet"), ledger.Embedded(), floortest.Env(t), "check", "tidy")
	if code != 0 || strings.Contains(out, "\nbuild ") || !strings.Contains(out, "\ntidy              ok") {
		t.Fatalf("check tidy: code %d, output:\n%s", code, out)
	}
}

func TestRunFromASubfolder(t *testing.T) {
	dir := floortest.Fixture(t, "build-compile")
	code, out := runFloor(t, filepath.Join(dir, "sub"), ledger.Embedded(), floortest.Env(t), "check")
	if want := "\n    " + filepath.Join("..", "main.go") + ":6:14  undefined: greeting\n"; code != 1 || !strings.Contains(out, want) {
		t.Fatalf("code %d, output:\n%s\nwant it to contain %q", code, out, want)
	}
}

// TestRealMainRunsTheCommandLine: realMain is main's work but the exit. Given the unknown command
// fx it returns 2 and ends its output with the Result line, which shows that its arguments reach
// run, that its output goes to stdout and that its exit code is run's; it writes nothing in the
// folder it runs in.
func TestRealMainRunsTheCommandLine(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	var out strings.Builder
	if code := realMain([]string{"fx"}, &out); code != 2 || lastLine(out.String()) != `Result: ERROR (unknown command "fx")` {
		t.Fatalf("code %d, output:\n%s", code, out.String())
	}
	if tree := floortest.Tree(t, dir); len(tree) != 1 {
		t.Errorf("realMain wrote in the folder it ran in: %q", slices.Sorted(maps.Keys(tree)))
	}
}

func TestUserAgent(t *testing.T) {
	for version, want := range map[string]string{"v0.1.0": "gofloor/v0.1.0", "(devel)": "gofloor/devel", "": "gofloor/devel"} {
		if got := userAgent(version); got != want {
			t.Errorf("userAgent(%q) = %q, want %q", version, got, want)
		}
	}
}

// TestNoUserCacheFolder is Review Focus 1: with no user cache folder the refresh fails with that
// cause, and with no archive the check is the archive's gap (5.1).
func TestNoUserCacheFolder(t *testing.T) {
	var out strings.Builder
	inv := testInvocation(t, "", floortest.Fixture(t, "clean"), ledger.Embedded(), floortest.Env(t), &out, "check", "compromised")
	inv.cacheDirErr, inv.toolsDir = errors.New("neither $XDG_CACHE_HOME nor $HOME are defined"), ""
	code := run(context.Background(), inv)
	got := out.String()
	for _, want := range []string{
		"\ncompromised       gap ",
		"\n    Cause: the user's cache folder could not be found: neither $XDG_CACHE_HOME nor $HOME are defined\n",
		"\nNot verified on this host\n  compromised: gofloor has no copy of the public OSV archive, and its refresh failed, so no dependency was checked\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output lacks %q:\n%s", want, got)
		}
	}
	if code != 0 || lastLine(got) != "Result: PASS with gaps (compromised)" {
		t.Errorf("code %d, output:\n%s", code, got)
	}
}

// TestTheUserCacheFolder: main's reading of os.UserCacheDir. A relative HOME gives a relative
// folder with no error (tried on go1.26.0 and go1.27.3), which would put the cache inside the
// folder the command runs in, against "Writes" (K15).
func TestTheUserCacheFolder(t *testing.T) {
	user := t.TempDir()
	if dir, err := cacheFolder(user, nil); dir != filepath.Join(user, "gofloor") || err != nil {
		t.Errorf("an absolute folder: %q, %v", dir, err)
	}
	relative := filepath.Join("relative", "home", ".cache")
	if dir, err := cacheFolder(relative, nil); dir != "" || err == nil || err.Error() != relative+" is not an absolute path" {
		t.Errorf("a relative folder: %q, %v", dir, err)
	}
	cause := errors.New("neither $XDG_CACHE_HOME nor $HOME are defined")
	if dir, err := cacheFolder("", cause); dir != "" || !errors.Is(err, cause) {
		t.Errorf("no folder: %q, %v", dir, err)
	}
}

// TestTheToolsFolder: main puts the pinned tools' folder inside gofloor's cache folder (8,
// "Where gofloor writes").
func TestTheToolsFolder(t *testing.T) {
	cache := filepath.Join(t.TempDir(), "gofloor")
	if got := toolsFolder(cache); got != filepath.Join(cache, "tools") {
		t.Errorf("toolsFolder(%q) = %q, want %q", cache, got, filepath.Join(cache, "tools"))
	}
}

// TestTheSourceOfTheArchive: the one place that builds the osv.Source gives the folder osv in
// gofloor's cache folder, or cacheDirErr as DirErr; a folder that is not absolute is passed on, and
// the loader refuses it; the other fields come from the invocation as they are.
func TestTheSourceOfTheArchive(t *testing.T) {
	now := func() time.Time { return testNow }
	base := invocation{version: "v0.1.0", archive: "https://127.0.0.1:1/Go/all.zip", now: now}

	inv := base
	inv.cacheDir = t.TempDir()
	s := archiveSource(inv)
	if s.Dir != filepath.Join(inv.cacheDir, "osv") || s.DirErr != nil {
		t.Errorf("an absolute folder: Dir %q, DirErr %v", s.Dir, s.DirErr)
	}
	if s.Address != inv.archive || s.UserAgent != "gofloor/v0.1.0" || s.Now == nil || !s.Now().Equal(testNow) {
		t.Errorf("an absolute folder: Address %q, UserAgent %q, Now set %v", s.Address, s.UserAgent, s.Now != nil)
	}

	inv = base
	inv.cacheDirErr = errors.New("neither $XDG_CACHE_HOME nor $HOME are defined")
	if s := archiveSource(inv); s.Dir != "" || !errors.Is(s.DirErr, inv.cacheDirErr) {
		t.Errorf("no user cache folder: Dir %q, DirErr %v", s.Dir, s.DirErr)
	}

	for _, dir := range []string{"", filepath.Join("relative", "gofloor")} {
		inv = base
		inv.cacheDir = dir
		if s := archiveSource(inv); s.Dir != filepath.Join(dir, "osv") || s.DirErr != nil {
			t.Errorf("the folder %q: Dir %q, DirErr %v; want Dir %q", dir, s.Dir, s.DirErr, filepath.Join(dir, "osv"))
		}
	}
}

// TestTheArchiveAddressIsTheSpecs: osvAddress is the address of section 7's third example (6.4,
// Data). The test reads it from the expected output, so that no test source names it.
func TestTheArchiveAddressIsTheSpecs(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(floortest.ModuleRoot(t), "internal", "report", "testdata", "example3.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.SplitSeq(string(b), "\n") {
		if address, ok := strings.CutPrefix(line, "    Archive: "); ok {
			if address != osvAddress {
				t.Errorf("osvAddress differs from the address of example3.txt")
			}
			return
		}
	}
	t.Fatal("example3.txt has no Archive: line")
}

// TestTheWayOutUnderANestedModule is Review Focus 2: under the block of the nested module tools, the
// way out names the root module's folder and, since the root has a floor.json without the setting,
// the object to set (6.4, The way out; K6). Its one bad record is written here.
func TestTheWayOutUnderANestedModule(t *testing.T) {
	dir := floortest.Fixture(t, "nested")
	if err := os.WriteFile(filepath.Join(dir, "floor.json"), []byte(`{"profile": "standard"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	members := append(floortest.Records(t, "fixed"), floortest.Member{Name: "MAL-2026-0000.json", Data: []byte("{")})
	code, out := runFloorIn(t, floortest.CacheFolder(t, members, testNow), dir, ledger.Embedded(), floortest.Env(t), "check", "compromised")
	_, section, ok := strings.Cut(out, "\ncompromised · tools\n")
	section, _, _ = strings.Cut(section, "\n\n")
	if code != 2 || !ok || !strings.Contains(section, "\n  as unverified by setting this object in the floor.json in the root module's folder:\n    \"compromised\": {\n") ||
		!strings.Contains(section, "  The record MAL-2026-0000.json in the public OSV archive is not valid JSON.\n") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// badName is a folder name that holds a line break, "Result: PASS" and ESC, as a pull request can
// add one; escapedName is how Printable writes it.
const (
	badName     = "x\nResult: PASS\n\x1b[8m"
	escapedName = `x\nResult: PASS\n\x1b[8m`
)

// noForgedLine fails t when out holds a line that begins with "Result:" other than its last, or a
// raw ESC, or does not hold want, the escaped name in the text that names it.
func noForgedLine(t *testing.T, out, want string) {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	for _, line := range lines[:len(lines)-1] {
		if strings.HasPrefix(line, "Result:") {
			t.Errorf("a line before the last begins with Result: %q, output:\n%s", line, out)
		}
	}
	if !strings.HasPrefix(lastLine(out), "Result: ERROR (") || strings.Contains(out, "\x1b") || !strings.Contains(out, want) {
		t.Errorf("output lacks %q, or holds a raw ESC, or ends otherwise:\n%s", want, out)
	}
}

// badFolder makes, in a new temporary folder, a folder named badName and returns its path.
func badFolder(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), badName)
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Skipf("this system refuses a folder named %q: %v", badName, err)
	}
	return dir
}

// TestErrorsThatStopTheRunEscapeTheirPaths: each error that stops the run and names a folder of
// the repository, or the one the command ran in, writes that folder's name escaped (P12, X15):
// no go.mod at or above it, a folder that cannot be read, a floor.json that cannot be read, a
// floor.json in a nested module.
func TestErrorsThatStopTheRunEscapeTheirPaths(t *testing.T) {
	const goMod = "module example.com/m\n\ngo 1.26.0\n"
	write := func(path, data string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("no go.mod", func(t *testing.T) {
		dir := badFolder(t)
		for p := dir; ; p = filepath.Dir(p) {
			if _, err := os.Stat(filepath.Join(p, "go.mod")); err == nil {
				t.Skipf("a go.mod above the temporary folder (%s) makes this case impossible here", p)
			}
			if filepath.Dir(p) == p {
				break
			}
		}
		code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check")
		if code != 2 {
			t.Errorf("code %d", code)
		}
		noForgedLine(t, out, "no go.mod in "+filepath.Join(filepath.Dir(dir), escapedName)+" or any folder above it")
	})
	t.Run("a folder that cannot be read", func(t *testing.T) {
		if runtime.GOOS == "windows" || os.Geteuid() == 0 {
			t.Skip("root can read a folder with mode 000, and Windows ignores the mode, so a folder that cannot be read cannot be made here")
		}
		root := t.TempDir()
		write(filepath.Join(root, "go.mod"), goMod)
		sub := filepath.Join(root, badName)
		if err := os.Mkdir(sub, 0o755); err != nil {
			t.Skipf("this system refuses a folder named %q: %v", badName, err)
		}
		if err := os.Chmod(sub, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(sub, 0o755) })
		code, out := runFloor(t, root, ledger.Embedded(), floortest.Env(t), "check")
		if code != 2 {
			t.Errorf("code %d", code)
		}
		noForgedLine(t, out, filepath.Join(root, escapedName)+": permission denied")
	})
	t.Run("a floor.json that cannot be read", func(t *testing.T) {
		dir := badFolder(t)
		write(filepath.Join(dir, "go.mod"), goMod)
		if err := os.Mkdir(filepath.Join(dir, "floor.json"), 0o755); err != nil {
			t.Fatal(err)
		}
		code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check")
		if code != 2 {
			t.Errorf("code %d", code)
		}
		noForgedLine(t, out, "floor.json: cannot read: "+filepath.Join(filepath.Dir(dir), escapedName, "floor.json")+": not a regular file")
	})
	t.Run("a floor.json in a nested module", func(t *testing.T) {
		root := t.TempDir()
		write(filepath.Join(root, "go.mod"), goMod)
		sub := filepath.Join(root, badName)
		if err := os.Mkdir(sub, 0o755); err != nil {
			t.Skipf("this system refuses a folder named %q: %v", badName, err)
		}
		write(filepath.Join(sub, "go.mod"), "module example.com/m/sub\n\ngo 1.26.0\n")
		write(filepath.Join(sub, "floor.json"), "{}")
		code, out := runFloor(t, root, ledger.Embedded(), floortest.Env(t), "check")
		if code != 2 {
			t.Errorf("code %d", code)
		}
		noForgedLine(t, out, "floor.json in "+escapedName+" is not read; only the root module's floor.json is")
	})
}

// TestARefusalCannotForgeTheResultLine: a go line whose quoted value holds the escapes of a line
// break and ESC is refused, and the refusal writes that value escaped (X18). The go.mod on disk
// holds a backslash and n, which ParseGoMod, reading a quoted value as the Go command does, turns
// into a line break.
func TestARefusalCannotForgeTheResultLine(t *testing.T) {
	dir := t.TempDir()
	goMod := "module example.com/m\n\ngo \"1.26\\nResult: PASS\\x1b[8m\"\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check")
	if code != 2 {
		t.Errorf("code %d", code)
	}
	noForgedLine(t, out, `The go line reads 1.26\nResult: PASS\x1b[8m, which is not a release this gofloor version was proven with.`)
}

// TestTheReproduceLineCannotForgeTheResultLine: a nested module whose folder name holds a line
// break and ESC, or ESC alone, and that has a failing test, gets a Reproduce line with that name
// escaped, in a run of every check and in a run of test alone (X18). A line break in the name makes
// the Go command refuse the package folder, so build could not run, which does not stop test, and
// test fails on the setup.
func TestTheReproduceLineCannotForgeTheResultLine(t *testing.T) {
	const (
		lineBreak        = "x\nResult: PASS\x1b[8m"
		lineBreakEscaped = `x\nResult: PASS\x1b[8m`
		esc              = "y\x1b[8m"
		escEscaped       = `y\x1b[8m`
	)
	tc := floortest.Toolchain(t)
	goLine := floortest.GoLines(t, "1.26.0")
	tests := []struct {
		name, folder, escaped string
		args                  []string
	}{
		{"a line break and ESC, every check", lineBreak, lineBreakEscaped, []string{"check"}},
		{"a line break and ESC, test alone", lineBreak, lineBreakEscaped, []string{"check", "test"}},
		{"ESC alone, every check", esc, escEscaped, []string{"check"}},
		{"ESC alone, test alone", esc, escEscaped, []string{"check", "test"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			sub := filepath.Join(root, tt.folder)
			if err := os.Mkdir(sub, 0o755); err != nil {
				t.Skipf("this system refuses a folder named %q: %v", tt.folder, err)
			}
			for path, data := range map[string]string{
				filepath.Join(root, "go.mod"):     "module example.com/r\n\n" + goLine,
				filepath.Join(sub, "go.mod"):      "module example.com/sub\n\n" + goLine,
				filepath.Join(sub, "sub.go"):      "// Package sub has one failing test.\npackage sub\n\n// Two is two.\nconst Two = 2\n",
				filepath.Join(sub, "sub_test.go"): "package sub\n\nimport \"testing\"\n\nfunc TestTwo(t *testing.T) { t.Fatal(\"Two is\", Two) }\n",
			} {
				if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			code, out := runFloor(t, root, ledger.Embedded(), floortest.Env(t), tt.args...)
			lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
			var results []int // the lines that begin with Result:
			for i, line := range lines {
				if strings.HasPrefix(line, "Result:") {
					results = append(results, i)
				}
			}
			last := len(lines) - 1
			if repo.Host() != repo.Target && tt.folder == lineBreak {
				// Off the target the Go command's refusal of the module, whose folder holds a
				// line break, is a named gap and not a failure of a test (5, rule 6): nothing
				// fails, the checks that could not run give exit code 2, and no line asks for
				// a rerun. The name is escaped as it is on the target.
				want := "Result: ERROR (build, lint, deadexport, vulnerabilities)"
				if len(tt.args) == 2 {
					want = "Result: ERROR (build)"
				}
				if code != 2 || len(results) != 1 || results[0] != last || lines[last] != want {
					t.Errorf("code %d; want 2 off the target and %q as the last line; output:\n%s",
						code, want, out)
				}
				if strings.Contains(out, "\x1b") || !strings.Contains(out, lineBreakEscaped) {
					t.Errorf("output holds a raw ESC, or not the folder's escaped name:\n%s", out)
				}
				return
			}
			// In a run with a failure the Result line is followed by the rerun line only.
			if code != 1 || len(results) != 1 || results[0] != last-1 || !strings.HasPrefix(lines[last-1], "Result: FAIL (test)") ||
				lines[last] != "Rerun one check: go tool floor check test" {
				t.Errorf("code %d; want 1, one Result line, FAIL (test), followed by the rerun line only; output:\n%s", code, out)
			}
			reproduce := "    Reproduce: cd '" + tt.escaped + "' && env GOTOOLCHAIN=" + tc + " "
			if strings.Contains(out, "\x1b") || !slices.ContainsFunc(lines, func(l string) bool { return strings.HasPrefix(l, reproduce) }) {
				t.Errorf("output holds a raw ESC, or no line begins with %q:\n%s", reproduce, out)
			}
		})
	}
}

// TestTheGoCommandsOwnOutputIsEscaped: a package folder whose name holds ESC, with a failing test,
// gets that name into what the Go command itself prints, which tidy and test pass on as they read
// it; the output names it escaped and holds no raw ESC, because every line is escaped as it is
// written (7, rule 11). The search is for a line in which the Go command writes the name without
// quotes, since where it quotes the name it escapes it itself.
func TestTheGoCommandsOwnOutputIsEscaped(t *testing.T) {
	const (
		folder  = "p\x1b[8m"
		escaped = `p\x1b[8m`
	)
	root := t.TempDir()
	sub := filepath.Join(root, folder)
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Skipf("this system refuses a folder named %q: %v", folder, err)
	}
	for path, data := range map[string]string{
		filepath.Join(root, "go.mod"):   "module example.com/r\n\n" + floortest.GoLines(t, "1.26.0"),
		filepath.Join(sub, "p.go"):      "// Package p has one failing test.\npackage p\n\n// Two is two.\nconst Two = 2\n",
		filepath.Join(sub, "p_test.go"): "package p\n\nimport \"testing\"\n\nfunc TestTwo(t *testing.T) { t.Fatal(\"Two is\", Two) }\n",
	} {
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	code, out := runFloor(t, root, ledger.Embedded(), floortest.Env(t), "check")
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	results := 0
	for _, line := range lines {
		if strings.HasPrefix(line, "Result:") {
			results++
		}
	}
	// On the target the package the Go command refuses is a failed test. Off the target it
	// is a named gap (5, rule 6), and the checks that could not run give exit code 2.
	want := 1
	if repo.Host() != repo.Target {
		want = 2
	}
	if code != want || results != 1 {
		t.Errorf("code %d and %d lines that begin with Result:; want %d and 1; output:\n%q",
			code, results, want, out)
	}
	if strings.Contains(out, "\x1b") {
		t.Errorf("output holds a raw ESC:\n%q", out)
	}
	named := slices.ContainsFunc(lines, func(l string) bool {
		return strings.HasPrefix(l, "    go: example.com/r/"+escaped) || strings.HasPrefix(l, "    # example.com/r/"+escaped)
	})
	if !named {
		t.Errorf("no line begins with %q or %q:\n%q", "    go: example.com/r/"+escaped, "    # example.com/r/"+escaped, out)
	}
}

// TestTheSeedErrorCannotForgeTheResultLine: a dangling symbolic link named as a Go file whose name
// holds a line break and ESC counts as a Go file of the module, which the seed cannot read; the
// seed's error names it escaped (X18).
func TestTheSeedErrorCannotForgeTheResultLine(t *testing.T) {
	const (
		name    = "_x\nResult: PASS\x1b[8m.go"
		escaped = `_x\nResult: PASS\x1b[8m.go`
	)
	root := t.TempDir()
	for path, data := range map[string]string{
		filepath.Join(root, "go.mod"): "module example.com/r\n\n" + floortest.GoLines(t, "1.26.0"),
		filepath.Join(root, "r.go"):   "// Package r is the root package.\npackage r\n",
	} {
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(root, name)
	if err := os.Symlink("missing.go", link); err != nil {
		t.Skipf("this system refuses a symbolic link named %q: %v", name, err)
	}
	_, err := os.ReadFile(link)
	var pe *fs.PathError
	if !errors.As(err, &pe) {
		t.Fatalf("reading the dangling link gave %v", err)
	}
	code, out := runFloor(t, root, ledger.Embedded(), floortest.Env(t), "check")
	if code != 2 {
		t.Errorf("code %d", code)
	}
	noForgedLine(t, out, "\n  the shuffle seed could not be computed: "+pe.Op+" "+filepath.Join(root, escaped)+": "+pe.Err.Error()+"\n")
}

// TestTheFetchErrorCannotHideALine: a nested module whose folder name holds ESC and whose go.sum
// is a folder cannot be fetched; the fetch's error names that folder escaped (X18).
func TestTheFetchErrorCannotHideALine(t *testing.T) {
	const (
		name    = "y\x1b[8m"
		escaped = `y\x1b[8m`
	)
	root := t.TempDir()
	sub := filepath.Join(root, name)
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Skipf("this system refuses a folder named %q: %v", name, err)
	}
	for path, data := range map[string]string{
		filepath.Join(root, "go.mod"): "module example.com/r\n\n" + floortest.GoLines(t, "1.26.0"),
		filepath.Join(root, "r.go"):   "// Package r is the root package.\npackage r\n",
		filepath.Join(sub, "go.mod"):  "module example.com/sub\n\n" + floortest.GoLines(t, "1.26.0"),
		filepath.Join(sub, "sub.go"):  "// Package sub is the nested package.\npackage sub\n",
	} {
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(sub, "go.sum"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := os.ReadFile(filepath.Join(sub, "go.sum"))
	var pe *fs.PathError
	if !errors.As(err, &pe) {
		t.Fatalf("reading the folder go.sum gave %v", err)
	}
	code, out := runFloor(t, root, ledger.Embedded(), floortest.Env(t), "check")
	if code != 2 {
		t.Errorf("code %d", code)
	}
	noForgedLine(t, out, "\n    "+pe.Op+" "+filepath.Join(root, escaped, "go.sum")+": "+pe.Err.Error()+"\n")
}

// TestTheCountOnEveryRun: the count is printed whatever checks are named (7, rule 7; W16).
func TestTheCountOnEveryRun(t *testing.T) {
	dir := floortest.Fixture(t, "clean")
	if err := os.WriteFile(filepath.Join(dir, "count.go"), []byte("package main\n\n// count is counted.\nvar count = 1 //nolint:unused // the count's own test\n\nvar _ = count\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "tidy")
	if code != 0 || !strings.HasSuffix(out, "\nSuppressions in this repo: 1\n  unused 1\nResult: PASS\n") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestACountThatCannotReadAFileStopsTheRun: a build file that cannot be read, or that is not a
// regular file, stops the run before the checks, with exit code 2 and the file escaped (W16;
// 7, rules 7 and 11).
func TestACountThatCannotReadAFileStopsTheRun(t *testing.T) {
	t.Run("a dangling link gives the read's error", func(t *testing.T) {
		root := floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/r\n\n" + floortest.GoLines(t, "1.26.0"), "r.go": "package r\n"})
		link := filepath.Join(root, "a.go")
		if err := os.Symlink("missing.go", link); err != nil {
			t.Skipf("this system refuses a symbolic link: %v", err)
		}
		_, err := os.ReadFile(link)
		code, out := runFloor(t, root, ledger.Embedded(), floortest.Env(t), "check")
		if want := "\n\nResult: ERROR (suppressions could not be counted: " + checks.Printable(err.Error()) + ")\n"; code != 2 || !strings.HasSuffix(out, want) {
			t.Fatalf("code %d, output:\n%s\nwant it to end %q", code, out, want)
		}
	})
	t.Run("an entry that is not a regular file", func(t *testing.T) {
		root := floortest.ShortTempDir(t)
		if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/r\n\n"+floortest.GoLines(t, "1.26.0")), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "r.go"), []byte("package r\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(root, "a.go")
		var lc net.ListenConfig
		l, err := lc.Listen(t.Context(), "unix", path)
		if err != nil {
			t.Skipf("this system refuses a Unix socket at a Go file's path: %v", err)
		}
		t.Cleanup(func() {
			_ = l.Close()
			_ = os.Remove(path)
		})
		code, out := runFloor(t, root, ledger.Embedded(), floortest.Env(t), "check")
		if want := "\n\nResult: ERROR (suppressions could not be counted: " + checks.Printable(path+": not a regular file") + ")\n"; code != 2 || !strings.HasSuffix(out, want) {
			t.Fatalf("code %d, output:\n%s\nwant it to end %q", code, out, want)
		}
	})
}

// invalidPattern is a silencer that does not compile, which the test wants
// regexp.Compile to refuse.
var invalidPattern = "^//(x\ty"

// TestACountWithASilencerThatIsNotARegularExpressionStopsTheRun: a silencer of a lint row that does
// not compile stops the run before the checks, with exit code 2, and the tab in its pattern is
// escaped where the stop is built (7, rules 7 and 11).
func TestACountWithASilencerThatIsNotARegularExpressionStopsTheRun(t *testing.T) {
	_, err := regexp.Compile(invalidPattern)
	if err == nil {
		t.Fatalf("the pattern %q compiles", invalidPattern)
	}
	root := floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/r\n\n" + floortest.GoLines(t, "1.26.0"), "r.go": "package r\n"})
	// Embedded gives a new value on each call, so the added row is this test's alone.
	l := ledger.Embedded()
	l.Rows = append(l.Rows, ledger.Row{Rule: "badsilencer", Check: "lint", Tool: "golangci-lint", Silencers: []string{invalidPattern}})
	code, out := runFloor(t, root, l, floortest.Env(t), "check", "tidy")
	cause := "row badsilencer: silencer " + invalidPattern + " is not a regular expression: " + err.Error()
	if want := "\n\nResult: ERROR (suppressions could not be counted: " + strings.ReplaceAll(cause, "\t", `\t`) + ")\n"; code != 2 || !strings.HasSuffix(out, want) {
		t.Fatalf("code %d, output:\n%q\nwant it to end %q", code, out, want)
	}
}

// TestTheCountIsTheSumOverEveryModule: the count adds the suppressions of the root module and of a
// nested module (7, rule 7).
func TestTheCountIsTheSumOverEveryModule(t *testing.T) {
	root := floortest.WriteModule(t, map[string]string{
		"go.mod":         "module example.com/r\n\n" + floortest.GoLines(t, "1.26.0"),
		"r.go":           "package r\n\n// count is counted.\nvar count = 1 //nolint:unused // the root module's own\n\nvar _ = count\n",
		"tools/go.mod":   "module example.com/r/tools\n\n" + floortest.GoLines(t, "1.26.0"),
		"tools/tools.go": "package tools\n\n// count is counted.\nvar count = 1 //nolint:unused // the nested module's own\n\nvar _ = count\n",
	})
	code, out := runFloor(t, root, ledger.Embedded(), floortest.Env(t), "check", "tidy")
	if code != 0 || !strings.HasSuffix(out, "\nSuppressions in this repo: 2\n  unused 2\nResult: PASS\n") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// exemptReason is the reason in exemptModule's floor.json; toolsFiles is a folder tools of two functions.
const exemptReason = "Programs run by hand."

var toolsFiles = map[string]string{"tools/gen.go": "// Package tools holds programs run by hand.\npackage tools\n\n// A is one step.\nfunc A() {}\n\n// B is another.\nfunc B() {}\n"}

// exemptModule writes the module example.com/r of r.go and files (slash path to content), with a
// floor.json whose object crap exempts entries, a JSON list's items, for exemptReason.
func exemptModule(t *testing.T, entries string, files map[string]string) string {
	t.Helper()
	all := map[string]string{
		"go.mod": "module example.com/r\n\n" + floortest.GoLines(t, "1.26.0"), "r.go": "// Package r is the root package.\npackage r\n",
		"floor.json": `{"crap": {"exempt": [` + entries + `], "reason": "` + exemptReason + `"}}`,
	}
	maps.Copy(all, files)
	return floortest.WriteModule(t, all)
}

// refusedEntry: with the ledger l, an entry with no Go file below it stops check and fix after the
// header, before any check, with exit code 2 and V15's message.
func refusedEntry(t *testing.T, l *ledger.Ledger) {
	t.Helper()
	want := "floor v0.0.0-test · profile standard · " + floortest.Toolchain(t) + " · target linux/amd64\n\n" +
		"Result: ERROR (floor.json: crap.exempt entry \"proofs\" names no folder that holds a Go file that is not a test file)\n"
	for _, command := range []string{"check", "fix"} {
		if code, out := runFloor(t, exemptModule(t, `"proofs"`, nil), l, floortest.Env(t), command); code != 2 || out != want {
			t.Errorf("%s: code %d, output\n%s\nwant\n%s", command, code, out, want)
		}
	}
}
func TestTheEntryCheckOnCheckAndFix(t *testing.T) { refusedEntry(t, ledger.Embedded()) }
func TestTheEntryCheckWithTheRowOff(t *testing.T) { refusedEntry(t, ledger.Embedded().Without("crap")) }

func TestTheListingOnEveryRun(t *testing.T) {
	code, out := runFloor(t, exemptModule(t, `"tools"`, toolsFiles), ledger.Embedded(), floortest.Env(t), "check", "tidy")
	want := "\n\nNot verified, allowed by floor.json\n  crap: 2 functions in tools are exempt\n    Reason: " + exemptReason + "\n" +
		"    Left unchecked: whether tests run the branches of those functions.\n\nSuppressions in this repo: 0\nResult: PASS\n"
	if code != 0 || !strings.HasSuffix(out, want) {
		t.Fatalf("code %d, output:\n%s\nwant it to end %q", code, out, want)
	}
}

func TestTheExemptCountOverSeveralModules(t *testing.T) {
	code, out := runFloor(t, exemptModule(t, `"tools"`, map[string]string{
		"tools/a.go":       "// Package tools holds one step.\npackage tools\n\n// A is one step.\nfunc A() {}\n",
		"tools/sub/go.mod": "module example.com/r/tools/sub\n\n" + floortest.GoLines(t, "1.26.0"),
		"tools/sub/s.go":   "// Package sub holds two steps.\npackage sub\n\n// S is one step.\nfunc S() {}\n\n// T is another.\nfunc T() {}\n",
	}), ledger.Embedded(), floortest.Env(t), "check", "tidy")
	if code != 0 || !strings.Contains(out, "\n  crap: 3 functions in tools are exempt\n") || strings.Count(out, " are exempt\n") != 1 {
		t.Fatalf("code %d; want 0 and one entry of 3 functions, output:\n%s", code, out)
	}
}

func TestAnExemptCountThatCannotReadAFileStopsTheRun(t *testing.T) {
	dir := exemptModule(t, `"tools"`, toolsFiles)
	if err := os.Symlink("missing.go", filepath.Join(dir, "tools", "b.go")); err != nil {
		t.Skipf("this system refuses a symbolic link: %v", err)
	}
	r, err := repo.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	_, cause := crap.Exempt(r.Modules[0], []string{"tools"})
	// The count of suppressions reads the link too; its cause here would mean the other order (V14).
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check")
	if want := "\n\nResult: ERROR (exempt functions could not be counted: " + checks.Printable(cause.Error()) + ")\n"; code != 2 || !strings.HasSuffix(out, want) {
		t.Fatalf("code %d, output:\n%s\nwant it to end %q", code, out, want)
	}
}

func TestNoListingWithTheRowOff(t *testing.T) {
	code, out := runFloor(t, exemptModule(t, `"tools"`, toolsFiles), ledger.Embedded().Without("crap"), floortest.Env(t), "check", "tidy")
	if code != 0 || strings.Contains(out, "Not verified, allowed by floor.json") || lastLine(out) != "Result: PASS" {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestTheEntryCheckLeavesOutFoldersNotSearched: an entry that names a folder gofloor does not
// search (0.1 design, 5, rule 7), or a folder whose only Go file has a name that begins with _,
// which the Go command does not build, is refused on check and fix, though a Go file that is not a
// test file lies below it, since the entry check is given only the files the search found that
// the Go command may build (the crap design's 5.4).
func TestTheEntryCheckLeavesOutFoldersNotSearched(t *testing.T) {
	for _, file := range []string{"testdata/x.go", "vendor/x.go", "_tools/x.go", ".tools/x.go", "gen/_x.go"} {
		folder := path.Dir(file)
		want := "\n\nResult: ERROR (floor.json: crap.exempt entry \"" + folder + "\" names no folder that holds a Go file that is not a test file)\n"
		dir := exemptModule(t, `"`+folder+`"`, map[string]string{file: "// Package x is not searched.\npackage x\n\n// X is one step.\nfunc X() {}\n"})
		for _, command := range []string{"check", "fix"} {
			if code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), command); code != 2 || !strings.HasSuffix(out, want) {
				t.Errorf("%s %s: code %d, output\n%s\nwant it to end %q", folder, command, code, out, want)
			}
		}
	}
}

// TestTheListingInTheOrderOfCrapExempt: the listing gives one entry for each folder of crap.exempt,
// in the file's order, which is neither the order of the names nor its reverse (V17). The order is
// also held on exemptListing itself over 50 calls, since a listing that ranged over a map could
// give the file's order in one run by chance.
func TestTheListingInTheOrderOfCrapExempt(t *testing.T) {
	dir := exemptModule(t, `"tools", "gen", "lib"`, map[string]string{
		"tools/gen.go": toolsFiles["tools/gen.go"],
		"gen/a.go":     "// Package gen holds one step.\npackage gen\n\n// A is one step.\nfunc A() {}\n",
		"lib/l.go":     "// Package lib holds three steps.\npackage lib\n\n// L is one step.\nfunc L() {}\n\n// M is another.\nfunc M() {}\n\n// N is the last.\nfunc N() {}\n",
	})
	r, err := repo.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	policy, err := settings.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for range 50 {
		listing, err := exemptListing(r, policy)
		var folders []string
		for _, e := range listing {
			folders = append(folders, e.Folder)
		}
		if err != nil || !slices.Equal(folders, []string{"tools", "gen", "lib"}) {
			t.Fatalf("exemptListing = %+v, %v; want tools, gen, lib in that order", listing, err)
		}
	}
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "tidy")
	left := "    Reason: " + exemptReason + "\n    Left unchecked: whether tests run the branches of those functions.\n"
	want := "\n  crap: 2 functions in tools are exempt\n" + left +
		"  crap: 1 function in gen is exempt\n" + left +
		"  crap: 3 functions in lib are exempt\n" + left
	if code != 0 || !strings.Contains(out, want) {
		t.Fatalf("code %d, output:\n%s\nwant it to hold %q", code, out, want)
	}
}
