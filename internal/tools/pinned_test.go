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

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
)

// golangci and vuln are the ledger's two tools.
var (
	golangci = ledger.Tool{Name: "golangci-lint", Module: "github.com/golangci/golangci-lint/v2", Package: "github.com/golangci/golangci-lint/v2/cmd/golangci-lint", Version: "v2.15.0", Toolchain: "go1.26.0"}
	vuln     = ledger.Tool{Name: "govulncheck", Module: "golang.org/x/vuln", Package: "golang.org/x/vuln/cmd/govulncheck", Version: "v1.10.0", Toolchain: "go1.26.0"}
)

// installer is a fake Go command that writes nothing and answers every call with code and stderr.
func installer(calls *[]call, code int, stderr string) ExecFunc {
	return fake(calls, func([]string) Output {
		return Output{Code: code, Stderr: stderr}
	})
}

func TestBuildRunsGoInstallWithTheFixedSettings(t *testing.T) {
	dir := floortest.ToolsDir(t)
	var calls []call
	exec := func(ctx context.Context, d string, env []string, argv []string) Output {
		calls = append(calls, call{dir: d, env: slices.Clone(env), argv: slices.Clone(argv)})
		gobin, _ := lookup(env, "GOBIN")
		_ = os.WriteFile(filepath.Join(gobin, "golangci-lint"+floortest.ExeSuffix()), []byte("built"), 0o755)
		return Output{}
	}
	g := Go{Dir: "/m", Toolchain: "go1.27.3", Env: []string{"PATH=/bin", "GOBIN=/elsewhere", "GOOS=windows", "CGO_ENABLED=1"}, Exec: exec}
	path, err := Build(context.Background(), g, dir, golangci)
	if err != nil {
		t.Fatal(err)
	}
	final := filepath.Join(dir, "golangci-lint@v2.15.0", "go1.27.3-"+runtime.GOOS+"-"+runtime.GOARCH)
	if path != filepath.Join(final, "golangci-lint"+floortest.ExeSuffix()) {
		t.Errorf("path %s", path)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "built" {
		t.Errorf("the final file: %q, %v", b, err)
	}
	if len(calls) != 1 || calls[0].dir != final || !slices.Equal(calls[0].argv, []string{"go", "install", "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0"}) {
		t.Fatalf("Build ran %v", calls)
	}
	want := map[string]string{
		"GOTOOLCHAIN": "go1.27.3", "GOOS": runtime.GOOS, "GOARCH": runtime.GOARCH, "CGO_ENABLED": "0",
		"GOAMD64": "v1", "GOARM64": "v8.0", "GOWORK": "off", "GOFLAGS": "-buildvcs=false", "PATH": "/bin",
	}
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
		if fi, err := os.Stat(final); err != nil {
			t.Errorf("the final folder: %v", err)
		} else if fi.Mode().Perm() != 0o700 {
			t.Errorf("the final folder's mode: %v", fi.Mode())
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
		_, err := Build(context.Background(), g, floortest.ToolsDir(t), tool)
		if got, _ := lookup(calls[0].env, "GOTOOLCHAIN"); got != tt.want || err == nil ||
			!strings.HasPrefix(err.Error(), "golangci-lint v2.15.0 could not be built with "+tt.want+"\n  go: no") {
			t.Errorf("module %s, tool %s: GOTOOLCHAIN %q, err %v", tt.module, tt.tool, got, err)
		}
	}
}

func TestAToolThatIsBuiltIsUsedAsItIs(t *testing.T) {
	dir := floortest.ToolsDir(t)
	final := filepath.Join(dir, "govulncheck@v1.10.0", "go1.27.3-"+runtime.GOOS+"-"+runtime.GOARCH)
	if err := os.MkdirAll(final, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(final, "govulncheck"+floortest.ExeSuffix()), []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	var calls []call
	path, err := Build(context.Background(), Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, nil)}, dir, vuln)
	if err != nil || len(calls) != 0 || path != filepath.Join(final, "govulncheck"+floortest.ExeSuffix()) {
		t.Fatalf("path %s, err %v, calls %v", path, err, calls)
	}
}

func TestAFailedBuildLeavesNoFile(t *testing.T) {
	dir := floortest.ToolsDir(t)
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

// TestABuiltToolIsMadeGofloorsOwn: the Go command writes the tool with 0777 & ^umask, as 0775 under
// a umask of 002, so Build makes the file 0755 before it is put in place, and the next Build uses it
// (8, "Where gofloor writes").
func TestABuiltToolIsMadeGofloorsOwn(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no mode of this kind, and Build makes no chmod there")
	}
	dir := floortest.ToolsDir(t)
	exec := func(_ context.Context, _ string, env []string, _ []string) Output {
		gobin, _ := lookup(env, "GOBIN")
		file := filepath.Join(gobin, "golangci-lint"+floortest.ExeSuffix())
		if err := os.WriteFile(file, []byte("built"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(file, 0o775); err != nil {
			t.Fatal(err)
		}
		return Output{}
	}
	g := Go{Dir: "/m", Toolchain: "go1.27.3", Exec: exec}
	path, err := Build(context.Background(), g, dir, golangci)
	if err != nil {
		t.Fatalf("Build of a tool that the umask left 0775: %v", err)
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatalf("the built file: %v", err)
	}
	if fi.Mode().Perm() != 0o755 {
		t.Fatalf("the built file's mode: %v, want 0755", fi.Mode())
	}
	var calls []call
	again, err := Build(context.Background(), Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, nil)}, dir, golangci)
	if err != nil || again != path || len(calls) != 0 {
		t.Fatalf("the next Build: path %s, err %v, calls %v", again, err, calls)
	}
}

func TestOldBuildFoldersAreRemoved(t *testing.T) {
	dir := floortest.ToolsDir(t)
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

// TestOldBuildFoldersAreRemovedWhenTheToolIsThere: a build folder that a killed build left is
// removed by the next build even when the tool's file is there, since else it would stay for good
// (14, point 13).
func TestOldBuildFoldersAreRemovedWhenTheToolIsThere(t *testing.T) {
	dir := floortest.ToolsDir(t)
	final := filepath.Join(dir, "golangci-lint@v2.15.0", "go1.27.3-"+runtime.GOOS+"-"+runtime.GOARCH)
	if err := os.MkdirAll(filepath.Join(final, "build-old"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(final, "golangci-lint"+floortest.ExeSuffix()), []byte("built"), 0o755); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(filepath.Join(final, "build-old"), old, old); err != nil {
		t.Fatal(err)
	}
	var calls []call
	path, err := Build(context.Background(), Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, nil)}, dir, golangci)
	if err != nil || path != filepath.Join(final, "golangci-lint"+floortest.ExeSuffix()) || len(calls) != 0 {
		t.Fatalf("path %s, err %v, calls %v", path, err, calls)
	}
	if _, err := os.Stat(filepath.Join(final, "build-old")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("build-old is still there beside a tool that was: %v", err)
	}
}

// TestALostRenameUsesTheFileThatWon: when the rename fails and another run's file is at the final
// name, that file is the result (W4).
func TestALostRenameUsesTheFileThatWon(t *testing.T) {
	defer func(r func(string, string) error) { rename = r }(rename)
	rename = func(_, to string) error {
		if err := os.WriteFile(to, []byte("the other run's"), 0o755); err != nil {
			t.Fatal(err)
		}
		return errors.New("rename: access is denied")
	}
	dir := floortest.ToolsDir(t)
	exec := func(_ context.Context, _ string, env []string, _ []string) Output {
		gobin, _ := lookup(env, "GOBIN")
		_ = os.WriteFile(filepath.Join(gobin, "govulncheck"+floortest.ExeSuffix()), []byte("mine"), 0o755)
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
	// Nothing can be made in the working folder, so a regression is seen here
	// and no folder is left in the source tree.
	t.Chdir(t.TempDir())
	var calls []call
	_, err := Build(context.Background(), Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, nil)}, "tools", golangci)
	if err == nil || err.Error() != `golangci-lint could not be had: the tools' folder "tools" is not an absolute path` || len(calls) != 0 {
		t.Fatalf("err %v, calls %v", err, calls)
	}
	if _, err := os.Stat("tools"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Build made the folder tools in the working folder: %v", err)
	}
}

// skipUnlessOwnerAndModeAreChecked skips a test of the owner and mode checks: on Windows Build
// checks neither, and as root no file belongs to another user, so the owner check cannot be
// exercised; the mode check is skipped with it.
func skipUnlessOwnerAndModeAreChecked(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("on Windows Build checks neither the tools' folder's nor the tool's file's owner and mode")
	}
	if os.Geteuid() == 0 {
		t.Skip("this test runs as root, so the owner check cannot be exercised; the mode check is skipped with it")
	}
}

// TestBuildRefusesAToolsFolderThatIsNotGofloorsOwn: on Unix, a tools' folder that group or others may
// write is not gofloor's own, and Build names it rather than use it (8, "Where gofloor writes").
func TestBuildRefusesAToolsFolderThatIsNotGofloorsOwn(t *testing.T) {
	skipUnlessOwnerAndModeAreChecked(t)
	dir := floortest.ToolsDir(t)
	if err := os.Chmod(dir, 0o777); err != nil {
		t.Fatal(err)
	}
	var calls []call
	_, err := Build(context.Background(), Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, nil)}, dir, golangci)
	want := "golangci-lint v2.15.0 could not be had: " + dir + " is not gofloor's own (its owner, its mode or its kind)"
	if err == nil || err.Error() != want || len(calls) != 0 {
		t.Fatalf("err %v, calls %v; want %q", err, calls, want)
	}
}

// TestBuildRefusesAToolFileThatIsNotGofloorsOwn: on Unix, a tool's file that group or others may write
// is not gofloor's own, and Build names it rather than run it (8, "Where gofloor writes").
func TestBuildRefusesAToolFileThatIsNotGofloorsOwn(t *testing.T) {
	skipUnlessOwnerAndModeAreChecked(t)
	dir := floortest.ToolsDir(t)
	final := filepath.Join(dir, "golangci-lint@v2.15.0", "go1.27.3-"+runtime.GOOS+"-"+runtime.GOARCH)
	if err := os.MkdirAll(final, 0o700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(final, "golangci-lint"+floortest.ExeSuffix())
	if err := os.WriteFile(file, []byte("planted"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(file, 0o666); err != nil {
		t.Fatal(err)
	}
	var calls []call
	_, err := Build(context.Background(), Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, nil)}, dir, golangci)
	want := "golangci-lint v2.15.0 could not be had: " + file + " is not gofloor's own (its owner, its mode or its kind)"
	if err == nil || err.Error() != want || len(calls) != 0 {
		t.Fatalf("err %v, calls %v; want %q", err, calls, want)
	}
}

// TestAFolderThatCannotBeMade: the tool's folder under a file cannot be made; go install does not
// run.
func TestAFolderThatCannotBeMade(t *testing.T) {
	dir := floortest.ToolsDir(t)
	if err := os.WriteFile(filepath.Join(dir, "golangci-lint@v2.15.0"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	var calls []call
	_, err := Build(context.Background(), Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, nil)}, dir, golangci)
	if err == nil || !strings.HasPrefix(err.Error(), "golangci-lint v2.15.0 could not be built with go1.27.3\n  ") || len(calls) != 0 {
		t.Fatalf("err %v, calls %v", err, calls)
	}
}

// placeTool writes an empty file where p keeps t for g, so that Run builds nothing.
func placeTool(t *testing.T, p Pinned, g Go, tool ledger.Tool) string {
	t.Helper()
	path := filepath.Join(p.Folder(g, tool), tool.Name+floortest.ExeSuffix())
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// goroot answers go env GOROOT with root and gives every other call reply.
func goroot(calls *[]call, root string, reply Output) ExecFunc {
	return fake(calls, func(argv []string) Output {
		if slices.Equal(argv, []string{"go", "env", "GOROOT"}) {
			return Output{Stdout: root + "\n"}
		}
		return reply
	})
}

func TestTheToolsEnvironment(t *testing.T) {
	root := filepath.Join(t.TempDir(), "goroot")
	p := Pinned{Dir: floortest.ToolsDir(t)}
	base := []string{
		"PATH=/bin" + string(os.PathListSeparator) + "/usr/bin", "GOVERSION=go1.20.0", "GOPACKAGESDRIVER=/x/driver",
		"GOLANGCI_DIFF_PROCESSOR_PATCH=p", "GOLANGCI_LINT_CACHEPROG=prog", "GOLANGCI_LINT_CACHE=/elsewhere",
		"GOOS=windows", "CGO_ENABLED=1", "HTTPS_PROXY=http://proxy.example:3128",
	}
	for _, tool := range []ledger.Tool{golangci, vuln} {
		var calls []call
		g := Go{Dir: "/m", Toolchain: "go1.27.3", Env: base, Exec: goroot(&calls, root, Output{Code: 3, Stderr: "boom\n"})}
		file := placeTool(t, p, g, tool)
		out, err := p.Run(context.Background(), g, tool, "run", "./...")
		if err != nil || out.Code != 3 || out.Stderr != "boom\n" {
			t.Fatalf("%s: %+v, %v", tool.Name, out, err)
		}
		run := calls[len(calls)-1]
		if run.dir != "/m" || !slices.Equal(run.argv, []string{file, "run", "./..."}) {
			t.Errorf("%s ran %v in %s", tool.Name, run.argv, run.dir)
		}
		want := map[string]string{
			"PATH": filepath.Join(root, "bin") + string(os.PathListSeparator) + "/bin" + string(os.PathListSeparator) + "/usr/bin",
			"GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0", "GOTOOLCHAIN": "go1.27.3",
			"GOPACKAGESDRIVER": "off", "HTTPS_PROXY": "http://proxy.example:3128",
		}
		if tool.Name == "golangci-lint" {
			want["GOLANGCI_LINT_CACHE"] = filepath.Join(p.Folder(g, tool), "cache")
		} else {
			want["GOLANGCI_LINT_CACHE"] = "/elsewhere"
			want["GOLANGCI_DIFF_PROCESSOR_PATCH"] = "p"
		}
		for k, v := range want {
			if got, n := lookup(run.env, k); got != v || n != 1 {
				t.Errorf("%s: %s = %q in %d entries, want %q in 1", tool.Name, k, got, n, v)
			}
		}
		absent := []string{"GOVERSION"}
		if tool.Name == "golangci-lint" {
			absent = append(absent, "GOLANGCI_DIFF_PROCESSOR_PATCH", "GOLANGCI_LINT_CACHEPROG")
		}
		for _, k := range absent {
			if _, n := lookup(run.env, k); n != 0 {
				t.Errorf("%s: %s is still set", tool.Name, k)
			}
		}
	}
}

// TestTheToolsPATHBeginsWithTheModulesToolchain is Review Focus 2: the bin folder comes from go env
// GOROOT run under the module's own toolchain, so that go/packages finds that go first (W5).
func TestTheToolsPATHBeginsWithTheModulesToolchain(t *testing.T) {
	var calls []call
	root := filepath.Join(t.TempDir(), "toolchain@v0.0.1-go1.26.0.linux-amd64")
	g := Go{Dir: "/m", Toolchain: "go1.26.0", Env: []string{"PATH=/host/go/bin"}, Exec: fake(&calls, func(argv []string) Output {
		if argv[0] == "go" {
			return Output{Stdout: root + "\n"}
		}
		return Output{}
	})}
	p := Pinned{Dir: floortest.ToolsDir(t)}
	placeTool(t, p, g, vuln)
	if _, err := p.Run(context.Background(), g, vuln, "-version"); err != nil {
		t.Fatal(err)
	}
	if tc, _ := lookup(calls[0].env, "GOTOOLCHAIN"); tc != "go1.26.0" || calls[0].dir != "/m" {
		t.Errorf("go env GOROOT ran under %q in %s", tc, calls[0].dir)
	}
	path, _ := lookup(calls[1].env, "PATH")
	if want := filepath.Join(root, "bin") + string(os.PathListSeparator) + "/host/go/bin"; path != want {
		t.Errorf("PATH = %q, want %q", path, want)
	}
}

func TestRunWithNoCacheFolder(t *testing.T) {
	var calls []call
	p := Pinned{Err: errors.New("neither $XDG_CACHE_HOME nor $HOME are defined")}
	_, err := p.Run(context.Background(), Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, nil)}, golangci, "run")
	if err == nil || err.Error() != "golangci-lint could not be had: gofloor has no cache folder: neither $XDG_CACHE_HOME nor $HOME are defined" || len(calls) != 0 {
		t.Fatalf("err %v, calls %v", err, calls)
	}
}

// TestRunWithAZeroPinned: the zero Pinned has no folder, so Run refuses it and runs and builds
// nothing (J34).
func TestRunWithAZeroPinned(t *testing.T) {
	var calls []call
	_, err := Pinned{}.Run(context.Background(), Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, nil)}, vuln, "-version")
	if err == nil || err.Error() != `govulncheck could not be had: the tools' folder "" is not an absolute path` || len(calls) != 0 {
		t.Fatalf("err %v, calls %v", err, calls)
	}
}

func TestRunWhenTheToolchainGivesNoFolder(t *testing.T) {
	var calls []call
	g := Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, func([]string) Output {
		return Output{Code: 1, Stderr: "go: download go1.27.3 for linux/amd64: toolchain not available\n"}
	})}
	p := Pinned{Dir: floortest.ToolsDir(t)}
	placeTool(t, p, g, vuln)
	_, err := p.Run(context.Background(), g, vuln, "-version")
	if err == nil || !strings.HasPrefix(err.Error(), "govulncheck could not be run: the toolchain go1.27.3 gave no folder of its own\n  go: download") || len(calls) != 1 {
		t.Fatalf("err %v, calls %v", err, calls)
	}
}

func TestRunBuildsAToolThatIsMissing(t *testing.T) {
	var calls []call
	g := Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, func([]string) Output { return Output{Code: 1, Stderr: "go: offline\n"} })}
	_, err := Pinned{Dir: floortest.ToolsDir(t)}.Run(context.Background(), g, golangci, "run")
	if err == nil || !strings.HasPrefix(err.Error(), "golangci-lint v2.15.0 could not be built with go1.27.3\n  go: offline") ||
		!slices.Equal(calls[0].argv, []string{"go", "install", "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0"}) {
		t.Fatalf("err %v, calls %v", err, calls)
	}
}

// TestBuildWithToolchainsThatDoNotCompare: with no build toolchain Build runs nothing and makes
// nothing, and Folder names no folder.
func TestBuildWithToolchainsThatDoNotCompare(t *testing.T) {
	dir := floortest.ToolsDir(t)
	var calls []call
	tool := golangci
	tool.Toolchain = "devel"
	g := Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, nil)}
	_, err := Build(context.Background(), g, dir, tool)
	if err == nil || err.Error() != "golangci-lint v2.15.0 could not be built: no build toolchain for go1.27.3 and devel" || len(calls) != 0 {
		t.Fatalf("err %v, calls %v", err, calls)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Errorf("the tools' folder holds %v, %v", entries, err)
	}
	if folder := (Pinned{Dir: dir}).Folder(g, tool); folder != "" {
		t.Errorf("Folder = %q, want none", folder)
	}
}

// TestFolderWithNoToolsFolder: Folder names no folder when the Pinned has no cache folder, and when
// its folder is not absolute, since neither is a folder that gofloor made (J34).
func TestFolderWithNoToolsFolder(t *testing.T) {
	g := Go{Dir: "/m", Toolchain: "go1.27.3"}
	for _, p := range []Pinned{{Err: errors.New("neither $XDG_CACHE_HOME nor $HOME are defined")}, {Dir: "tools"}, {}} {
		if folder := p.Folder(g, golangci); folder != "" {
			t.Errorf("Folder with Dir %q and Err %v = %q, want none", p.Dir, p.Err, folder)
		}
	}
}

// TestTheFolderIsNamedByTheBuildToolchain: a tool whose own toolchain is later than the module's
// is kept under that later toolchain (8, mechanic 1), and Folder names the same folder.
func TestTheFolderIsNamedByTheBuildToolchain(t *testing.T) {
	dir := floortest.ToolsDir(t)
	exec := func(_ context.Context, _ string, env []string, _ []string) Output {
		gobin, _ := lookup(env, "GOBIN")
		_ = os.WriteFile(filepath.Join(gobin, "golangci-lint"+floortest.ExeSuffix()), []byte("built"), 0o755)
		return Output{}
	}
	tool := golangci
	tool.Toolchain = "go1.27.4"
	g := Go{Dir: "/m", Toolchain: "go1.26.0", Exec: exec}
	path, err := Build(context.Background(), g, dir, tool)
	want := filepath.Join(dir, "golangci-lint@v2.15.0", "go1.27.4-"+runtime.GOOS+"-"+runtime.GOARCH, "golangci-lint"+floortest.ExeSuffix())
	if err != nil || path != want {
		t.Fatalf("path %s, err %v; want %s", path, err, want)
	}
	if folder := (Pinned{Dir: dir}).Folder(g, tool); folder != filepath.Dir(want) {
		t.Errorf("Folder = %q, want %q", folder, filepath.Dir(want))
	}
}

// TestAnInstallThatLeavesNoFile: go install exits 0 and writes no file; Build fails with what the
// Go command printed and the system's error, and the final folder holds no file.
func TestAnInstallThatLeavesNoFile(t *testing.T) {
	_, missing := os.Stat(filepath.Join(t.TempDir(), "missing"))
	var pathErr *fs.PathError
	if !errors.As(missing, &pathErr) {
		t.Fatalf("the system's error for a missing file: %v", missing)
	}
	dir := floortest.ToolsDir(t)
	var calls []call
	g := Go{Dir: "/m", Toolchain: "go1.27.3", Exec: installer(&calls, 0, "go: a warning\n")}
	_, err := Build(context.Background(), g, dir, golangci)
	if err == nil {
		t.Fatal("Build gave no error")
	}
	lines := strings.Split(err.Error(), "\n")
	if lines[0] != "golangci-lint v2.15.0 could not be built with go1.27.3" || len(lines) != 3 || lines[1] != "  go: a warning" ||
		!strings.HasPrefix(lines[2], "  ") || !strings.HasSuffix(lines[2], ": "+pathErr.Err.Error()) {
		t.Fatalf("err %q", err)
	}
	final := filepath.Join(dir, "golangci-lint@v2.15.0", "go1.27.3-"+runtime.GOOS+"-"+runtime.GOARCH)
	if entries, _ := os.ReadDir(final); len(entries) != 0 {
		t.Errorf("the final folder holds %v after go install left no file", entries)
	}
}

// TestTheToolsPATHWithNoPATH: with no PATH in the environment, or an empty one, which would name
// the working folder, the tool's PATH is the bin folder of the module's toolchain alone.
func TestTheToolsPATHWithNoPATH(t *testing.T) {
	root := filepath.Join(t.TempDir(), "goroot")
	p := Pinned{Dir: floortest.ToolsDir(t)}
	for _, env := range [][]string{nil, {"PATH="}} {
		var calls []call
		g := Go{Dir: "/m", Toolchain: "go1.27.3", Env: env, Exec: goroot(&calls, root, Output{})}
		placeTool(t, p, g, vuln)
		if _, err := p.Run(context.Background(), g, vuln, "-version"); err != nil {
			t.Fatal(err)
		}
		if path, n := lookup(calls[len(calls)-1].env, "PATH"); path != filepath.Join(root, "bin") || n != 1 {
			t.Errorf("env %q: PATH = %q in %d entries, want %q in 1", env, path, n, filepath.Join(root, "bin"))
		}
	}
}

// TestTheToolsGOROOTIsTheModulesToolchain: a GOROOT in the environment, as the Go command sets for
// its child when it switches toolchains, is replaced by the folder of the module's toolchain, so
// that the go first on PATH reads that toolchain's standard library (8, mechanic 2).
func TestTheToolsGOROOTIsTheModulesToolchain(t *testing.T) {
	root := filepath.Join(t.TempDir(), "goroot")
	p := Pinned{Dir: floortest.ToolsDir(t)}
	for _, tool := range []ledger.Tool{golangci, vuln} {
		var calls []call
		g := Go{Dir: "/m", Toolchain: "go1.27.3", Env: []string{"PATH=/bin", "GOROOT=/elsewhere"}, Exec: goroot(&calls, root, Output{})}
		placeTool(t, p, g, tool)
		if _, err := p.Run(context.Background(), g, tool, "-version"); err != nil {
			t.Fatal(err)
		}
		if got, n := lookup(calls[len(calls)-1].env, "GOROOT"); got != root || n != 1 {
			t.Errorf("%s: GOROOT = %q in %d entries, want %q in 1", tool.Name, got, n, root)
		}
	}
}

// TestTheToolsPWDIsTheModulesFolder: a PWD in the environment that names another folder is replaced
// by the folder the tool runs in, so that on Unix the tool's working folder keeps that folder's form
// when a symbolic link is in its path.
func TestTheToolsPWDIsTheModulesFolder(t *testing.T) {
	root := filepath.Join(t.TempDir(), "goroot")
	p := Pinned{Dir: floortest.ToolsDir(t)}
	for _, tool := range []ledger.Tool{golangci, vuln} {
		var calls []call
		g := Go{Dir: "/m", Toolchain: "go1.27.3", Env: []string{"PATH=/bin", "PWD=/elsewhere"}, Exec: goroot(&calls, root, Output{})}
		placeTool(t, p, g, tool)
		if _, err := p.Run(context.Background(), g, tool, "-version"); err != nil {
			t.Fatal(err)
		}
		if got, n := lookup(calls[len(calls)-1].env, "PWD"); got != "/m" || n != 1 {
			t.Errorf("%s: PWD = %q in %d entries, want %q in 1", tool.Name, got, n, "/m")
		}
	}
}

// TestGoRootIgnoresAnInheritedGOROOT: go env GOROOT prints a GOROOT from the environment as it is,
// even one that is no Go root, so goRoot asks with GOROOT= in place of it and gets the folder of the
// module's own toolchain (8, mechanic 2). The test uses the real Go command.
func TestGoRootIgnoresAnInheritedGOROOT(t *testing.T) {
	g := Go{Dir: t.TempDir(), Toolchain: floortest.Toolchain(t), Env: floortest.Env(t)}
	want, err := goRoot(context.Background(), g)
	if err != nil {
		t.Fatalf("goRoot without a GOROOT in the environment: %v", err)
	}
	if fi, err := os.Stat(filepath.Join(want, "src")); err != nil || !fi.IsDir() {
		t.Fatalf("the folder go env GOROOT gave, %q, holds no src folder: %v", want, err)
	}
	inherited := t.TempDir() // a folder that is there and is no Go root
	g.Env = floortest.Env(t, "GOROOT="+inherited)
	got, err := goRoot(context.Background(), g)
	if err != nil {
		t.Fatalf("goRoot with GOROOT=%s in the environment: %v; it gives the folder that the environment names", inherited, err)
	}
	if got != want {
		t.Errorf("goRoot with GOROOT=%s = %q, want %q, the folder it gives without it", inherited, got, want)
	}
}

// TestRunWhenGoEnvGOROOTGivesNotOneLine: go env GOROOT exits 0 but prints on standard error, or
// other than exactly one line on standard output; the tool does not run.
func TestRunWhenGoEnvGOROOTGivesNotOneLine(t *testing.T) {
	for _, reply := range []Output{
		{Stderr: "go: x\n"},
		{Stdout: "/a\n/b\n"},
		{},
	} {
		var calls []call
		g := Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, func([]string) Output { return reply })}
		p := Pinned{Dir: floortest.ToolsDir(t)}
		placeTool(t, p, g, vuln)
		_, err := p.Run(context.Background(), g, vuln, "-version")
		if err == nil || !strings.HasPrefix(err.Error(), "govulncheck could not be run: the toolchain go1.27.3 gave no folder of its own") || len(calls) != 1 {
			t.Errorf("reply %+v: err %v, calls %v", reply, err, calls)
		}
	}
}

func TestRunToolWhenTheToolchainGivesNoFolder(t *testing.T) {
	var calls []call
	g := Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, func([]string) Output {
		return Output{Code: 1, Stderr: "go: download go1.27.3 for linux/amd64: toolchain not available\n"}
	})}
	_, err := g.RunTool(context.Background(), "/t/deadexport")
	want := "the toolchain go1.27.3 gave no folder of its own\n  go: download go1.27.3 for linux/amd64: toolchain not available"
	if err == nil || err.Error() != want || len(calls) != 1 {
		t.Fatalf("err %v, calls %v; want %q", err, calls, want)
	}
}

// TestRunToolsEnvironment: a built tool runs with what a pinned tool's run gets, and golangci-lint's
// own variables stay as the environment gives them (8).
func TestRunToolsEnvironment(t *testing.T) {
	root := filepath.Join(t.TempDir(), "goroot")
	var calls []call
	g := Go{Dir: "/m", Toolchain: "go1.27.3", Env: []string{
		"PATH=/bin", "GOVERSION=go1.20.0", "GOPACKAGESDRIVER=/x/driver", "GOROOT=/old", "GOOS=windows",
		"CGO_ENABLED=1", "GOLANGCI_LINT_CACHE=/elsewhere", "GOLANGCI_LINT_CACHEPROG=prog",
	}, Exec: goroot(&calls, root, Output{Code: 3, Stderr: "boom\n"})}
	out, err := g.RunTool(context.Background(), "/t/deadexport", "-tags=e2e", "./...")
	if err != nil || out.Code != 3 || out.Stderr != "boom\n" || len(calls) != 2 {
		t.Fatalf("%+v, %v, calls %v", out, err, calls)
	}
	run := calls[1]
	if run.dir != "/m" || !slices.Equal(run.argv, []string{"/t/deadexport", "-tags=e2e", "./..."}) {
		t.Errorf("ran %v in %s", run.argv, run.dir)
	}
	if _, n := lookup(run.env, "GOVERSION"); n != 0 {
		t.Errorf("GOVERSION is still set")
	}
	for k, v := range map[string]string{
		"GOROOT": root, "PATH": filepath.Join(root, "bin") + string(os.PathListSeparator) + "/bin",
		"GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0", "GOTOOLCHAIN": "go1.27.3",
		"GOPACKAGESDRIVER": "off", "PWD": "/m", "GOLANGCI_LINT_CACHE": "/elsewhere", "GOLANGCI_LINT_CACHEPROG": "prog",
	} {
		if got, n := lookup(run.env, k); got != v || n != 1 {
			t.Errorf("%s = %q in %d entries, want %q in 1", k, got, n, v)
		}
	}
}
