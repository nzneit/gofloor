package floortest

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"io/fs"
	"net"
	"net/url"
	"os"
	"path/filepath"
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
	removed := []string{"CI", "GOFLAGS", "GOTOOLCHAIN", "GOOS", "GOARCH", "GOAMD64", "CGO_ENABLED", "CC",
		"GOWORK", "GOEXPERIMENT", "GOFIPS140", "GOPRIVATE", "GONOPROXY"}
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
// bytes, as T5 saw; a member that states a CRC-32 of 0 has no data descriptor and reads with no
// error, the case archive/zip leaves unchecked (T5, 5.2).
func TestWriteArchive(t *testing.T) {
	path := filepath.Join(t.TempDir(), "all.zip")
	data := []byte(`{"id":"MAL-2026-0001"}`)
	WriteArchive(t, path, []Member{{Name: "a.json", Data: data}, {Name: "b.json", Data: data, Damaged: true}, {Name: "c.json", Data: data, ZeroCRC: true}})
	z, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	if len(z.File) != 3 || z.File[0].Name != "a.json" || z.File[1].Name != "b.json" || z.File[2].Name != "c.json" {
		t.Fatalf("members = %v", z.File)
	}
	read := func(f *zip.File) ([]byte, error) {
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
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
	if c, err := net.DialTimeout("tcp", u.Host, 5*time.Second); err == nil {
		c.Close()
		t.Errorf("a connection to %s was accepted", u.Host)
	}
}
