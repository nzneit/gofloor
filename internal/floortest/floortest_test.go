package floortest

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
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
