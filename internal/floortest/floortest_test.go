package floortest

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestToolchain(t *testing.T) {
	t.Setenv("FLOOR_TEST_TOOLCHAIN", "go1.26.0")
	if got := Toolchain(t); got != "go1.26.0" {
		t.Fatalf("Toolchain = %q", got)
	}
	t.Setenv("FLOOR_TEST_TOOLCHAIN", "")
	if tc := runtime.Version(); regexp.MustCompile(`^go1\.2[67]\.\d+$`).MatchString(tc) && Toolchain(t) != tc {
		t.Fatalf("Toolchain = %q, want the running Go %q", Toolchain(t), tc)
	}
}

// otherToolchain returns the name of a toolchain of Go 1.26 or 1.27, other than
// the Go running the tests, that the machine's module cache holds: the first
// such toolchain folder under golang.org, in name order, for this system, for a
// test that needs two releases. Skips tb, saying why, where the cache holds
// none.
func otherToolchain(tb testing.TB) string {
	tb.Helper()
	cache := machineModCache(tb)
	dir := filepath.Join(cache, "golang.org")
	entries, err := os.ReadDir(dir) // sorted by name
	if errors.Is(err, fs.ErrNotExist) {
		entries = nil
	} else if err != nil {
		tb.Fatal(err)
	}
	prefix := "toolchain@v0.0.1-"
	suffix := "." + runtime.GOOS + "-" + runtime.GOARCH
	for _, e := range entries {
		name, ok := strings.CutPrefix(e.Name(), prefix)
		if !ok {
			continue
		}
		name, ok = strings.CutSuffix(name, suffix)
		if ok && e.IsDir() && name != runtime.Version() && supported.MatchString(name) {
			return name
		}
	}
	tb.Skipf("the machine's module cache (%s) holds no toolchain of Go 1.26 or 1.27 other than the Go running the tests (%s), so there is no second toolchain to put first on the PATH", cache, runtime.Version())
	return ""
}

// TestShortTempDir: the folder's base name begins floor-, it lies in the
// system's temporary folder, and it is gone once the test that made it has
// ended.
func TestShortTempDir(t *testing.T) {
	var dir string
	t.Run("a folder that goes with its test", func(t *testing.T) {
		dir = ShortTempDir(t)
		if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	})
	if !strings.HasPrefix(filepath.Base(dir), "floor-") {
		t.Errorf("ShortTempDir() = %q, whose base name does not begin floor-", dir)
	}
	if want := filepath.Clean(systemTempDir()); filepath.Dir(dir) != want {
		t.Errorf("ShortTempDir() = %q, which is not in the system's temporary folder %q", dir, want)
	}
	if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the folder %q still exists after the test that made it ended: %v", dir, err)
	}
}

// systemTempDir returns the system's temporary folder. It has no test parameter
// so that the test above can compare against it: usetesting asks a test for
// tb.TempDir(), the folder that ShortTempDir exists to avoid.
func systemTempDir() string {
	return os.TempDir()
}

// TestTheToolchainLinkRuns: the link that puts the toolchain under test first
// on the PATH runs, found by the name on the PATH as a shell finds it.
func TestTheToolchainLinkRuns(t *testing.T) {
	tc := otherToolchain(t)
	t.Setenv("FLOOR_TEST_TOOLCHAIN", tc)
	env := Env(t, ToolchainOnPath(t)...)
	n := slices.IndexFunc(env, func(kv string) bool { return strings.HasPrefix(kv, "PATH=") })
	if n < 0 {
		t.Fatalf("Env for %s holds no PATH entry", tc)
	}
	first, _, _ := strings.Cut(strings.TrimPrefix(env[n], "PATH="), string(os.PathListSeparator))
	t.Setenv("PATH", first)
	path, err := exec.LookPath(tc + ExeSuffix())
	if err != nil {
		t.Fatalf("LookPath(%q) on the PATH %q: %v", tc+ExeSuffix(), first, err)
	}
	cmd := exec.CommandContext(t.Context(), path, "version")
	// GOTOOLCHAIN=local, so that the toolchain runs itself rather than
	// switching to the one gofloor's go.mod names, whose module encloses this
	// package's working folder.
	cmd.Env = append(slices.Clone(env), "GOTOOLCHAIN=local")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s version: %v", path, err)
	}
	line, _, _ := strings.Cut(string(out), "\n")
	if want := "go version " + tc + " " + runtime.GOOS + "/" + runtime.GOARCH; line != want {
		t.Errorf("%s version's first line = %q, want %q", path, line, want)
	}
}

// TestToolchainOnPath: the helper gives one PATH entry whose first element holds a file named
// after the toolchain under test when that is not the running Go, and nil when it is; where the
// machine's module cache holds no such toolchain, it skips and says why.
func TestToolchainOnPath(t *testing.T) {
	other := otherToolchain(t)
	t.Setenv("FLOOR_TEST_TOOLCHAIN", other)
	env := ToolchainOnPath(t)
	if len(env) != 1 || !strings.HasPrefix(env[0], "PATH=") {
		t.Fatalf("ToolchainOnPath = %q, want one PATH entry", env)
	}
	first, _, _ := strings.Cut(strings.TrimPrefix(env[0], "PATH="), string(os.PathListSeparator))
	if _, err := os.Stat(filepath.Join(first, other+ExeSuffix())); err != nil {
		t.Errorf("the first PATH element %q holds no %s: %v", first, other+ExeSuffix(), err)
	}
	// A cache that holds no toolchain makes the helper skip, naming the toolchain, the cache and the
	// command that fetches it.
	rec := &skipRecorder{TB: t}
	done := make(chan struct{})
	go func() {
		defer close(done)
		toolchainFirst(rec, func(testing.TB) string { return t.TempDir() })
	}()
	<-done
	if !strings.Contains(rec.msg, other) || !strings.Contains(rec.msg, "is not in the module cache") ||
		!strings.HasSuffix(rec.msg, "fetch it with: env GOTOOLCHAIN="+other+" go version") {
		t.Errorf("the skip says %q, want the toolchain %s, the cache and the command that fetches it", rec.msg, other)
	}
	t.Setenv("FLOOR_TEST_TOOLCHAIN", runtime.Version())
	if env := ToolchainOnPath(t); env != nil {
		t.Errorf("ToolchainOnPath = %q, want nil when the toolchain under test is the running Go", env)
	}
}

// TestToolchainsOnPath: the entry's first folder holds the running Go under its toolchain's name,
// and it runs, though the machine's module cache need not hold it.
func TestToolchainsOnPath(t *testing.T) {
	tc := runtime.Version()
	first, _, _ := strings.Cut(strings.TrimPrefix(ToolchainsOnPath(t, tc), "PATH="), string(os.PathListSeparator))
	cmd := exec.CommandContext(t.Context(), filepath.Join(first, tc+ExeSuffix()), "version")
	cmd.Env = Env(t, "GOTOOLCHAIN=local")
	out, err := cmd.CombinedOutput()
	if want := "go version " + tc + " " + runtime.GOOS + "/" + runtime.GOARCH + "\n"; err != nil || string(out) != want {
		t.Fatalf("%v, output %q, want %q", err, out, want)
	}
}

func TestFixtureWritesTheToolchainLine(t *testing.T) {
	read := func(dir, name string) string {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	t.Setenv("FLOOR_TEST_TOOLCHAIN", "go1.27.4")
	dir := Fixture(t, "tidy")
	if got, want := read(dir, "go.mod"), "module example.com/tidy\n\ngo 1.26.0\n\ntoolchain go1.27.4\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ./testdata/dep\n"; got != want {
		t.Errorf("go.mod =\n%s\nwant\n%s", got, want)
	}
	if got := read(dir, "testdata/dep/go.mod"); got != "module example.com/dep\n\ngo 1.26.0\n\ntoolchain go1.27.4\n" {
		t.Errorf("nested go.mod = %q", got)
	}
	if read(dir, "tidy.go") != read(filepath.Join(ModuleRoot(t), "testdata", "fixtures", "tidy"), "tidy.go") {
		t.Error("the copy of tidy.go differs")
	}
	t.Setenv("FLOOR_TEST_TOOLCHAIN", "go1.26.0")
	if got := read(Fixture(t, "clean"), "go.mod"); got != "module example.com/clean\n\ngo 1.26.0\n" {
		t.Errorf("go.mod under go1.26.0 = %q; a toolchain line equal to the go line is one tidy removes", got)
	}
}

func TestEnvIsOffline(t *testing.T) {
	removed := []string{
		"CI", "GOFLAGS", "GOTOOLCHAIN", "GOOS", "GOARCH", "GOAMD64", "CGO_ENABLED", "CC",
		"GOWORK", "GOEXPERIMENT", "GOFIPS140", "GOPRIVATE", "GONOPROXY",
	}
	for _, name := range removed {
		t.Setenv(name, "x")
	}
	t.Setenv("GOPROXY", "https://proxy.golang.org")
	t.Setenv("GOENV", "/somewhere/go/env")
	env := Env(t)
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		if slices.Contains(removed, name) {
			t.Errorf("Env kept %q", kv)
		}
	}
	for _, want := range []string{"GOPROXY=off", "GOENV=off"} {
		name, _, _ := strings.Cut(want, "=")
		if n := slices.Index(env, want); n < 0 || slices.ContainsFunc(env[n+1:], func(kv string) bool { return strings.HasPrefix(kv, name+"=") }) {
			t.Errorf("%s is not off in %q", name, env)
		}
	}
	if !slices.Contains(Env(t, "CI=true"), "CI=true") {
		t.Error("Env(t, \"CI=true\") has no CI=true")
	}
}

// TestWriteArchive: the archive reads back in order; a damaged member gives zip.ErrChecksum with its
// bytes; a member that states a CRC-32 of 0 has no data descriptor and reads with no error, the
// case archive/zip leaves unchecked (P5).
func TestWriteArchive(t *testing.T) {
	path := filepath.Join(t.TempDir(), "all.zip")
	data := []byte(`{"id":"MAL-2026-0001"}`)
	WriteArchive(t, path, []Member{{Name: "a.json", Data: data}, {Name: "b.json", Data: data, Damaged: true}, {Name: "c.json", Data: data, ZeroCRC: true}})
	z, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = z.Close() }()
	if len(z.File) != 3 || z.File[0].Name != "a.json" || z.File[1].Name != "b.json" || z.File[2].Name != "c.json" {
		t.Fatalf("members = %v", z.File)
	}
	read := func(f *zip.File) ([]byte, error) {
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer func() { _ = rc.Close() }()
		return io.ReadAll(rc)
	}
	if got, err := read(z.File[0]); err != nil || !bytes.Equal(got, data) {
		t.Errorf("a.json: %q, %v", got, err)
	}
	if got, err := read(z.File[1]); !errors.Is(err, zip.ErrChecksum) || len(got) != len(data) || bytes.Equal(got, data) {
		t.Errorf("b.json: %q, %v; want changed bytes and zip.ErrChecksum", got, err)
	}
	c := z.File[2]
	if got, err := read(c); err != nil || !bytes.Equal(got, data) || c.CRC32 != 0 || c.Flags&0x8 != 0 {
		t.Errorf("c.json: %q, %v, CRC-32 %08x, flags %#x", got, err, c.CRC32, c.Flags)
	}
}

func TestCacheFolder(t *testing.T) {
	last := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	dir := CacheFolder(t, []Member{{Name: "a.json", Data: []byte("{}")}}, last)
	if _, err := os.Stat(filepath.Join(dir, "osv", "all.zip")); err != nil {
		t.Error(err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "osv", "state.json")); err != nil || string(b) != "{\"last_success\": \"2026-11-20T12:00:00Z\"}\n" {
		t.Errorf("state.json = %q, %v", b, err)
	}
	empty := CacheFolder(t, nil, time.Time{})
	for _, name := range []string{"all.zip", "state.json"} {
		if _, err := os.Stat(filepath.Join(empty, "osv", name)); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestRefusingAddress(t *testing.T) {
	address := RefusingAddress(t)
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "https" || u.Hostname() != "127.0.0.1" || u.Path != "/Go/all.zip" {
		t.Fatalf("RefusingAddress = %q, %v", address, err)
	}
	d := net.Dialer{Timeout: 5 * time.Second}
	if c, err := d.DialContext(t.Context(), "tcp", u.Host); err == nil {
		_ = c.Close()
		t.Errorf("a connection to %s was accepted", u.Host)
	}
}

// hash1 is the h1: hash of go.sum over files: for each file in name order, the SHA-256
// of its content in hex, two spaces, its name and a newline; h1: is the base64 SHA-256 of those
// lines.
func hash1(files map[string][]byte) string {
	names := slices.Sorted(maps.Keys(files))
	var b strings.Builder
	for _, n := range names {
		fmt.Fprintf(&b, "%x  %s\n", sha256.Sum256(files[n]), n)
	}
	sum := sha256.Sum256([]byte(b.String()))
	return "h1:" + base64.StdEncoding.EncodeToString(sum[:])
}

// TestTheFixtureGoSumMatchesTheModuleProxy: a stale go.sum fails here, not in a Go command (K10).
func TestTheFixtureGoSumMatchesTheModuleProxy(t *testing.T) {
	root := ModuleRoot(t)
	src := filepath.Join(root, "testdata", "modproxy", "example.com", "harmless", "v1.0.0")
	read := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join(src, name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	zipHash := hash1(map[string][]byte{
		"example.com/harmless@v1.0.0/go.mod":      read("go.mod"),
		"example.com/harmless@v1.0.0/harmless.go": read("harmless.go"),
	})
	mod := hash1(map[string][]byte{"go.mod": read("go.mod")})
	want := "example.com/harmless v1.0.0 " + zipHash + "\nexample.com/harmless v1.0.0/go.mod " + mod + "\n"
	got, err := os.ReadFile(filepath.Join(root, "testdata", "fixtures", "compromised", "go.sum"))
	if err != nil || string(got) != want {
		t.Fatalf("go.sum =\n%s\nwant\n%s", got, want)
	}
}

// TestTheVulnerabilitiesFixtureGoSum: the go.sum of the fixture vulnerabilities holds the hashes of
// example.com/parser v1.4.0 in the module proxy, so that a stale one fails here (K10).
func TestTheVulnerabilitiesFixtureGoSum(t *testing.T) {
	root := ModuleRoot(t)
	src := filepath.Join(root, "testdata", "modproxy", "example.com", "parser", "v1.4.0")
	read := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join(src, name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	zipHash := hash1(map[string][]byte{
		"example.com/parser@v1.4.0/go.mod":    read("go.mod"),
		"example.com/parser@v1.4.0/parser.go": read("parser.go"),
	})
	mod := hash1(map[string][]byte{"go.mod": read("go.mod")})
	want := "example.com/parser v1.4.0 " + zipHash + "\nexample.com/parser v1.4.0/go.mod " + mod + "\n"
	got, err := os.ReadFile(filepath.Join(root, "testdata", "fixtures", "vulnerabilities", "go.sum"))
	if err != nil || string(got) != want {
		t.Fatalf("go.sum =\n%s\nwant\n%s", got, want)
	}
}

// TestVulnDB: the database of one advisory of the standard library holds its file as it is, the
// index of its one module with the last fixed version of its ranges, and db.json with its modified.
func TestVulnDB(t *testing.T) {
	address := VulnDB(t, "variants", "GO-2026-0205.json")
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "file" {
		t.Fatalf("VulnDB = %q, %v", address, err)
	}
	p := u.Path
	if runtime.GOOS == "windows" {
		p = strings.TrimPrefix(p, "/") // file:///C:/...
	}
	dir := filepath.FromSlash(p)
	read := func(path string) []byte {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	src := read(filepath.Join(ModuleRoot(t), "testdata", "vulndb", "variants", "GO-2026-0205.json"))
	if got := read(filepath.Join(dir, "ID", "GO-2026-0205.json")); !bytes.Equal(got, src) {
		t.Errorf("ID/GO-2026-0205.json =\n%s\nwant the source\n%s", got, src)
	}
	for name, want := range map[string]string{
		"modules.json": `[{"path":"stdlib","vulns":[{"id":"GO-2026-0205","modified":"2026-06-01T00:00:00Z","fixed":"1.27.50"}]}]`,
		"db.json":      `{"modified":"2026-06-01T00:00:00Z"}`,
	} {
		raw := read(filepath.Join(dir, "index", name))
		var got, wanted any
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatalf("index/%s: %v", name, err)
		}
		if err := json.Unmarshal([]byte(want), &wanted); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, wanted) {
			t.Errorf("index/%s = %s, want %s", name, raw, want)
		}
	}
}

func TestModuleProxy(t *testing.T) {
	env := ModuleProxy(t)
	values := map[string]string{}
	for _, kv := range env {
		name, value, _ := strings.Cut(kv, "=")
		values[name] = value
	}
	if values["GONOSUMDB"] != "example.com/harmless,example.com/parser" || values["GOMODCACHE"] == "" {
		t.Fatalf("env = %q", env)
	}
	u, err := url.Parse(values["GOPROXY"])
	if err != nil || u.Scheme != "file" {
		t.Fatalf("GOPROXY = %q, %v", values["GOPROXY"], err)
	}
	p := u.Path
	if runtime.GOOS == "windows" {
		p = strings.TrimPrefix(p, "/") // file:///C:/...
	}
	dir := filepath.Join(filepath.FromSlash(p), "example.com", "harmless", "@v")
	if b, err := os.ReadFile(filepath.Join(dir, "list")); err != nil || string(b) != "v1.0.0\nv1.1.0\n" {
		t.Fatalf("list = %q, %v", b, err)
	}
	z, err := zip.OpenReader(filepath.Join(dir, "v1.0.0.zip"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = z.Close() }()
	var names []string
	for _, f := range z.File {
		names = append(names, f.Name)
	}
	if !slices.Equal(names, []string{"example.com/harmless@v1.0.0/go.mod", "example.com/harmless@v1.0.0/harmless.go"}) {
		t.Errorf("zip members = %q", names)
	}
	for _, name := range []string{"v1.0.0.mod", "v1.0.0.info", "v1.1.0.zip"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Error(err)
		}
	}
}

// TestAFolderWhoseNameSplitsGOPROXY: the proxy of a subtest whose name holds a comma, which
// t.TempDir keeps in the folder's name, is still one GOPROXY entry, so a Go command fetches a
// module from it with no network; and the address that FileURL gives parses back to its folder,
// also for a bar, a space and a percent sign, which t.TempDir drops or keeps.
func TestAFolderWhoseNameSplitsGOPROXY(t *testing.T) {
	t.Run("a comma, and a bar |", func(t *testing.T) {
		if tmp := t.TempDir(); !strings.Contains(tmp, ",") {
			t.Fatalf("t.TempDir() = %q holds no comma, so this test proves nothing", tmp)
		}
		env := ModuleProxy(t)
		dir := WriteModule(t, map[string]string{"go.mod": "module example.com/user\n\ngo 1.26.0\n"})
		cmd := exec.CommandContext(t.Context(), "go", "mod", "download", "-json", "example.com/harmless@v1.0.0")
		cmd.Dir = dir
		// GOTOOLCHAIN=local, so that the Go command looks no toolchain up.
		cmd.Env = Env(t, append(env, "GOTOOLCHAIN=local")...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("go mod download: %v\n%s", err, out)
		}
		for _, folder := range []string{t.TempDir(), filepath.Join(t.TempDir(), "a, b | c %41 d")} {
			address := FileURL(folder)
			u, err := url.Parse(address)
			if err != nil || u.Scheme != "file" {
				t.Fatalf("FileURL(%q) = %q, %v", folder, address, err)
			}
			p := u.Path
			if runtime.GOOS == "windows" {
				p = strings.TrimPrefix(p, "/") // file:///C:/...
			}
			if filepath.FromSlash(p) != folder {
				t.Errorf("FileURL(%q) = %q, which parses to the path %q", folder, address, p)
			}
			if strings.ContainsAny(address, ",|") {
				t.Errorf("FileURL(%q) = %q holds a character that splits GOPROXY", folder, address)
			}
		}
	})
}

func TestRecords(t *testing.T) {
	var names []string
	for _, m := range Records(t, "fixed") {
		names = append(names, m.Name)
	}
	if !slices.Equal(names, []string{"GO-2026-0100.json", "MAL-2026-0001.json", "MAL-2026-0002.json"}) {
		t.Errorf("Records(fixed) = %q", names)
	}
	if ms := Records(t, "fixed", "MAL-2026-0002.json", "MAL-2026-0001.json"); len(ms) != 2 || ms[0].Name != "MAL-2026-0002.json" || len(ms[1].Data) == 0 {
		t.Errorf("Records(fixed, two names) = %+v", ms)
	}
}

func TestToolProxy(t *testing.T) {
	values := map[string]string{}
	for _, kv := range ToolProxy(t) {
		name, value, _ := strings.Cut(kv, "=")
		values[name] = value
	}
	u, err := url.Parse(values["GOPROXY"])
	if err != nil || u.Scheme != "file" || !strings.HasSuffix(u.Path, "/cache/download") {
		t.Fatalf("GOPROXY = %q, %v", values["GOPROXY"], err)
	}
	if _, ok := values["GOSUMDB"]; ok {
		t.Error("ToolProxy sets GOSUMDB; the default works with the machine's module cache (tried on go1.27.3)")
	}
}

// TestVulnDBRefusesAnIndexThatCouldHideAnAdvisory: an advisory whose last fixed event might not be
// its highest fix fails the caller, naming the file and the cause, before an index that hides it
// from later versions is written.
func TestVulnDBRefusesAnIndexThatCouldHideAnAdvisory(t *testing.T) {
	// The suite's own advisories pass.
	VulnDB(t, "default")
	VulnDB(t, "variants")
	tests := []struct{ ranges, cause string }{
		{
			`[{"type": "SEMVER", "events": [{"introduced": "0"}, {"fixed": "1.27.50"}, {"introduced": "1.26.0"}, {"fixed": "1.26.50"}]}]`,
			"do not ascend (1.26.50 after 1.27.50)",
		},
		{
			`[{"type": "SEMVER", "events": [{"introduced": "0"}, {"fixed": "1.4.1"}, {"introduced": "1.5.0"}]}]`,
			`ends with the introduced "1.5.0" and the module has a fix 1.4.1`,
		},
		// A fix in one range and an introduced at the end of another: the index would keep the fix and
		// hide the advisory from the versions the second range says are affected.
		{
			`[{"type": "SEMVER", "events": [{"introduced": "0"}, {"fixed": "1.4.1"}]}, {"type": "SEMVER", "events": [{"introduced": "1.5.0"}]}]`,
			`ends with the introduced "1.5.0" and the module has a fix 1.4.1`,
		},
		{
			`[{"type": "SEMVER", "events": [{"introduced": "0"}, {"fixed": "1.4.1-rc.1"}]}]`,
			`the fixed version "1.4.1-rc.1" of example.com/parser is not dot-separated whole numbers`,
		},
		// The index gives govulncheck a version, so only SEMVER ranges can be read.
		{
			`[{"type": "ECOSYSTEM", "events": [{"introduced": "0"}]}]`,
			`a range of example.com/parser is of type "ECOSYSTEM", and the index can be built from SEMVER ranges alone`,
		},
	}
	for _, tt := range tests {
		src := t.TempDir()
		adv := `{"id": "GO-2026-0299", "modified": "2026-01-05T00:00:00Z", "affected": [{"package": {"name": "example.com/parser"}, "ranges": ` + tt.ranges + `}]}`
		if err := os.WriteFile(filepath.Join(src, "GO-2026-0299.json"), []byte(adv), 0o644); err != nil {
			t.Fatal(err)
		}
		rec := &fatalRecorder{TB: t}
		done := make(chan struct{})
		go func() {
			defer close(done)
			vulnDB(rec, src)
		}()
		<-done
		if !strings.HasPrefix(rec.msg, "GO-2026-0299.json: ") || !strings.Contains(rec.msg, tt.cause) {
			t.Errorf("ranges %s: message %q, want the file and %q", tt.ranges, rec.msg, tt.cause)
		}
	}
}

// fatalRecorder records the message of Fatalf and ends its goroutine, as Fatalf does.
type fatalRecorder struct {
	testing.TB
	msg string
}

func (f *fatalRecorder) Fatalf(format string, args ...any) {
	f.msg = fmt.Sprintf(format, args...)
	runtime.Goexit()
}

// skipRecorder records the message of Skipf and ends its goroutine, as Skipf does.
type skipRecorder struct {
	testing.TB
	msg string
}

func (s *skipRecorder) Skipf(format string, args ...any) {
	s.msg = fmt.Sprintf(format, args...)
	runtime.Goexit()
}

// TestToolsNeedsRunTests: floortest's own tests have no TestMain, so RunTests has not run, and Tools
// fails its caller, naming RunTests, before it builds anything.
func TestToolsNeedsRunTests(t *testing.T) {
	rec := &fatalRecorder{TB: t}
	built := false
	done := make(chan struct{})
	go func() {
		defer close(done)
		Tools(rec, func(string, []string) error { built = true; return nil })
	}()
	<-done
	if built || !strings.Contains(rec.msg, "RunTests") {
		t.Fatalf("built %v, message %q", built, rec.msg)
	}
}
