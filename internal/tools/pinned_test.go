package tools

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nzneit/gofloor/internal/ledger"
)

// golangci and vuln are the ledger's two tools (Task 1).
var (
	golangci = ledger.Tool{Name: "golangci-lint", Module: "github.com/golangci/golangci-lint/v2", Package: "github.com/golangci/golangci-lint/v2/cmd/golangci-lint", Version: "v2.15.0", Toolchain: "go1.26.0"}
	vuln     = ledger.Tool{Name: "govulncheck", Module: "golang.org/x/vuln", Package: "golang.org/x/vuln/cmd/govulncheck", Version: "v1.10.0", Toolchain: "go1.26.0"}
)

// exe is the suffix of an executable on this host.
func exe() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

// installer is a fake Go command that writes nothing and answers every call with code and stderr.
func installer(calls *[]call, code int, stderr string) ExecFunc {
	return fake(calls, func([]string) Output {
		return Output{Code: code, Stderr: stderr}
	})
}

func TestBuildRunsGoInstallWithTheFixedSettings(t *testing.T) {
	dir := t.TempDir()
	var calls []call
	exec := func(ctx context.Context, d string, env []string, argv []string) Output {
		calls = append(calls, call{dir: d, env: slices.Clone(env), argv: slices.Clone(argv)})
		gobin, _ := lookup(env, "GOBIN")
		_ = os.WriteFile(filepath.Join(gobin, "golangci-lint"+exe()), []byte("built"), 0o755)
		return Output{}
	}
	g := Go{Dir: "/m", Toolchain: "go1.27.3", Env: []string{"PATH=/bin", "GOBIN=/elsewhere", "GOOS=windows", "CGO_ENABLED=1"}, Exec: exec}
	path, err := Build(context.Background(), g, dir, golangci)
	if err != nil {
		t.Fatal(err)
	}
	final := filepath.Join(dir, "golangci-lint@v2.15.0", "go1.27.3-"+runtime.GOOS+"-"+runtime.GOARCH)
	if path != filepath.Join(final, "golangci-lint"+exe()) {
		t.Errorf("path %s", path)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "built" {
		t.Errorf("the final file: %q, %v", b, err)
	}
	if len(calls) != 1 || calls[0].dir != final || !slices.Equal(calls[0].argv, []string{"go", "install", "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0"}) {
		t.Fatalf("Build ran %v", calls)
	}
	want := map[string]string{"GOTOOLCHAIN": "go1.27.3", "GOOS": runtime.GOOS, "GOARCH": runtime.GOARCH, "CGO_ENABLED": "0",
		"GOAMD64": "v1", "GOARM64": "v8.0", "GOWORK": "off", "GOFLAGS": "-buildvcs=false", "PATH": "/bin"}
	for k, v := range want {
		if got, n := lookup(calls[0].env, k); got != v || n != 1 {
			t.Errorf("%s = %q in %d entries, want %q in 1", k, got, n, v)
		}
	}
	if gobin, n := lookup(calls[0].env, "GOBIN"); n != 1 || filepath.Dir(gobin) != final || !strings.HasPrefix(filepath.Base(gobin), "build-") {
		t.Errorf("GOBIN = %q in %d entries", gobin, n)
	}
	entries, _ := os.ReadDir(final)
	if len(entries) != 1 {
		t.Errorf("the final folder holds %v, want the tool alone", entries)
	}
	if runtime.GOOS != "windows" {
		if fi, err := os.Stat(final); err != nil || fi.Mode().Perm() != 0o700 {
			t.Errorf("the final folder's mode: %v, %v", fi.Mode(), err)
		}
	}
}

func TestTheBuildToolchainIsTheLaterOne(t *testing.T) {
	for _, tt := range []struct{ module, tool, want string }{
		{"go1.27.3", "go1.26.0", "go1.27.3"}, {"go1.26.0", "go1.27.4", "go1.27.4"},
	} {
		var calls []call
		tool := golangci
		tool.Toolchain = tt.tool
		g := Go{Dir: "/m", Toolchain: tt.module, Exec: installer(&calls, 1, "go: no\n")}
		_, err := Build(context.Background(), g, t.TempDir(), tool)
		if got, _ := lookup(calls[0].env, "GOTOOLCHAIN"); got != tt.want || err == nil ||
			!strings.HasPrefix(err.Error(), "golangci-lint v2.15.0 could not be built with "+tt.want+"\n  go: no") {
			t.Errorf("module %s, tool %s: GOTOOLCHAIN %q, err %v", tt.module, tt.tool, got, err)
		}
	}
}

func TestAToolThatIsBuiltIsUsedAsItIs(t *testing.T) {
	dir := t.TempDir()
	final := filepath.Join(dir, "govulncheck@v1.10.0", "go1.27.3-"+runtime.GOOS+"-"+runtime.GOARCH)
	if err := os.MkdirAll(final, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(final, "govulncheck"+exe()), []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	var calls []call
	path, err := Build(context.Background(), Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, nil)}, dir, vuln)
	if err != nil || len(calls) != 0 || path != filepath.Join(final, "govulncheck"+exe()) {
		t.Fatalf("path %s, err %v, calls %v", path, err, calls)
	}
}

func TestAFailedBuildLeavesNoFile(t *testing.T) {
	dir := t.TempDir()
	var calls []call
	g := Go{Dir: "/m", Toolchain: "go1.27.3", Exec: installer(&calls, 1,
		"go: github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0: loading deprecation for github.com/golangci/golangci-lint/v2: module lookup disabled by GOPROXY=off\n")}
	_, err := Build(context.Background(), g, dir, golangci)
	want := "golangci-lint v2.15.0 could not be built with go1.27.3\n  go: github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0: loading deprecation"
	if err == nil || !strings.HasPrefix(err.Error(), want) {
		t.Fatalf("err %v", err)
	}
	final := filepath.Join(dir, "golangci-lint@v2.15.0", "go1.27.3-"+runtime.GOOS+"-"+runtime.GOARCH)
	if entries, _ := os.ReadDir(final); len(entries) != 0 {
		t.Errorf("the final folder holds %v after a failed build", entries)
	}
}

func TestOldBuildFoldersAreRemoved(t *testing.T) {
	dir := t.TempDir()
	final := filepath.Join(dir, "golangci-lint@v2.15.0", "go1.27.3-"+runtime.GOOS+"-"+runtime.GOARCH)
	for _, name := range []string{"build-old", "build-new"} {
		if err := os.MkdirAll(filepath.Join(final, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	old := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(filepath.Join(final, "build-old"), old, old); err != nil {
		t.Fatal(err)
	}
	var calls []call
	_, _ = Build(context.Background(), Go{Dir: "/m", Toolchain: "go1.27.3", Exec: installer(&calls, 1, "")}, dir, golangci)
	if _, err := os.Stat(filepath.Join(final, "build-old")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("build-old is still there: %v", err)
	}
	if _, err := os.Stat(filepath.Join(final, "build-new")); err != nil {
		t.Errorf("build-new, younger than an hour, was removed: %v", err)
	}
}

// TestALostRenameUsesTheFileThatWon: when the rename fails and another run's file is at the final
// name, that file is the result (G4).
func TestALostRenameUsesTheFileThatWon(t *testing.T) {
	defer func(r func(string, string) error) { rename = r }(rename)
	rename = func(_, to string) error {
		if err := os.WriteFile(to, []byte("the other run's"), 0o755); err != nil {
			t.Fatal(err)
		}
		return errors.New("rename: access is denied")
	}
	dir := t.TempDir()
	exec := func(_ context.Context, _ string, env []string, _ []string) Output {
		gobin, _ := lookup(env, "GOBIN")
		_ = os.WriteFile(filepath.Join(gobin, "govulncheck"+exe()), []byte("mine"), 0o755)
		return Output{}
	}
	path, err := Build(context.Background(), Go{Dir: "/m", Toolchain: "go1.27.3", Exec: exec}, dir, vuln)
	if b, _ := os.ReadFile(path); err != nil || string(b) != "the other run's" {
		t.Fatalf("path %s holds %q, err %v", path, b, err)
	}
	rename = func(string, string) error { return errors.New("rename: no space left on device") }
	_, err = Build(context.Background(), Go{Dir: "/m", Toolchain: "go1.26.0", Exec: exec}, dir, vuln)
	if err == nil || !strings.HasPrefix(err.Error(), "govulncheck v1.10.0 could not be put in place\n  rename: no space left on device") {
		t.Fatalf("err %v", err)
	}
}

// TestBuildRefusesARelativeFolder: a tools' folder that is not absolute is refused, and nothing is
// made in the working folder (J34).
func TestBuildRefusesARelativeFolder(t *testing.T) {
	var calls []call
	_, err := Build(context.Background(), Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, nil)}, "tools", golangci)
	if err == nil || err.Error() != `golangci-lint could not be had: the tools' folder "tools" is not an absolute path` || len(calls) != 0 {
		t.Fatalf("err %v, calls %v", err, calls)
	}
	if _, err := os.Stat("tools"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Build made the folder tools in the working folder: %v", err)
	}
}

// TestAFolderThatCannotBeMade: the tool's folder under a file cannot be made; go install does not
// run.
func TestAFolderThatCannotBeMade(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	var calls []call
	_, err := Build(context.Background(), Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, nil)}, file, golangci)
	if err == nil || !strings.HasPrefix(err.Error(), "golangci-lint v2.15.0 could not be built with go1.27.3\n  ") || len(calls) != 0 {
		t.Fatalf("err %v, calls %v", err, calls)
	}
}
