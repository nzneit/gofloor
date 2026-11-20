package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
)

// testNow is the clock of every run in these tests; the state file that runFloor writes names it,
// so that no run refreshes unless its test asks for one (9.3).
var testNow = time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)

// runFloorIn runs floor in dir with the ledger l and the environment env, with cache as gofloor's
// cache folder, an archive address that refuses (B6) and testNow as the clock.
func runFloorIn(t *testing.T, cache, dir string, l *ledger.Ledger, env []string, args ...string) (int, string) {
	t.Helper()
	var out strings.Builder
	code := run(context.Background(), invocation{args: args, dir: dir, env: env, stdout: &out, ledger: l, version: "v0.0.0-test",
		cacheDir: cache, archive: floortest.RefusingAddress(t), now: func() time.Time { return testNow }})
	return code, out.String()
}

// runFloor runs floor as runFloorIn does, in a cache folder of the test's own that holds the fixed
// archive, last refreshed at testNow (D4).
func runFloor(t *testing.T, dir string, l *ledger.Ledger, env []string, args ...string) (int, string) {
	t.Helper()
	return runFloorIn(t, floortest.CacheFolder(t, floortest.Records(t, "fixed"), testNow), dir, l, env, args...)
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
	for _, p := range []string{"\ntidy              ok", "\ncompromised       ok", "\nbuild             ok"} {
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

func TestCommandLinesGofloorDoesNotAccept(t *testing.T) {
	valid := "Valid checks: tidy, compromised, build, test\n"
	usage := "Usage: go tool floor check [check ...]\n"
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"check", "lnt"}, valid + "Result: ERROR (unknown check \"lnt\")\n"},
		{[]string{"check", "-v"}, valid + "Result: ERROR (unknown flag \"-v\")\n"},
		{[]string{"fix"}, usage + valid + "Result: ERROR (unknown command \"fix\")\n"},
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
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check")
	if want := "floor v0.0.0-test · target linux/amd64\n\nResult: ERROR (no go.mod in " + dir + " or any folder above it)\n"; code != 2 || out != want {
		t.Fatalf("code %d, output\n%s\nwant\n%s", code, out, want)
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

func TestUserAgent(t *testing.T) {
	for version, want := range map[string]string{"v0.1.0": "gofloor/v0.1.0", "(devel)": "gofloor/devel", "": "gofloor/devel"} {
		if got := userAgent(version); got != want {
			t.Errorf("userAgent(%q) = %q, want %q", version, got, want)
		}
	}
}

// TestNoUserCacheFolder is Review Focus 1: with no user cache folder the refresh fails with that
// cause, and with no archive the check is the archive's gap (B7; 5.1).
func TestNoUserCacheFolder(t *testing.T) {
	var out strings.Builder
	code := run(context.Background(), invocation{args: []string{"check", "compromised"}, dir: floortest.Fixture(t, "clean"),
		env: floortest.Env(t), stdout: &out, ledger: ledger.Embedded(), version: "v0.0.0-test",
		cacheDirErr: errors.New("neither $XDG_CACHE_HOME nor $HOME are defined"), archive: floortest.RefusingAddress(t),
		now: func() time.Time { return testNow }})
	got := out.String()
	for _, want := range []string{"\ncompromised       gap ",
		"\n    Cause: the user's cache folder could not be found: neither $XDG_CACHE_HOME nor $HOME are defined\n",
		"\nNot verified on this host\n  compromised: gofloor has no copy of the public OSV archive, and its refresh failed, so no dependency was checked\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("output lacks %q:\n%s", want, got)
		}
	}
	if code != 0 || lastLine(got) != "Result: PASS with gaps (compromised)" {
		t.Errorf("code %d, output:\n%s", code, got)
	}
}

// TestTheUserCacheFolder: main's reading of os.UserCacheDir. A relative HOME gives a relative
// folder with no error (plan-2-review-trials.md, trial 5), which would put the cache inside the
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
	if dir, err := cacheFolder("", cause); dir != "" || err != cause {
		t.Errorf("no folder: %q, %v", dir, err)
	}
}

// TestTheSourceOfTheArchive: the one place that builds the osv.Source never gives it a folder that
// is not absolute, since the loader would then read and write inside the folder the command runs
// in (Task 11 ruling, point 1); the other fields come from the invocation as they are.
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
	if s := archiveSource(inv); s.Dir != "" || s.DirErr != inv.cacheDirErr {
		t.Errorf("no user cache folder: Dir %q, DirErr %v", s.Dir, s.DirErr)
	}

	// "relative/gofloor" is relative on every system, and %q writes it with no escape.
	for _, dir := range []string{"", "relative/gofloor"} {
		inv = base
		inv.cacheDir = dir
		want := `gofloor's cache folder "` + dir + `" is not an absolute path`
		if s := archiveSource(inv); s.Dir != "" || s.DirErr == nil || s.DirErr.Error() != want {
			t.Errorf("the folder %q: Dir %q, DirErr %v; want no Dir and %q", dir, s.Dir, s.DirErr, want)
		}
	}
}

// TestTheArchiveAddressIsTheSpecs: osvAddress is the address of section 7's third example (6.4,
// line 684). The test reads it from the expected output, so that no test source names it.
func TestTheArchiveAddressIsTheSpecs(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(floortest.ModuleRoot(t), "internal", "report", "testdata", "example3.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(b), "\n") {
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
// the object to set (6.4, lines 840 to 845; D8). Its one bad record is written here.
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
