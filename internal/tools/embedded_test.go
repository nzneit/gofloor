package tools

import (
	"context"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/nzneit/gofloor/internal/floortest"
)

// hello is the program of testdata/hello, built from its source as gofloor builds its own programs.
var hello = Embedded{Name: "hello", Toolchain: "go1.26.0", Source: os.DirFS("testdata/hello")}

// goBuild is a fake Go command that records each call in calls and writes "built" at argv[4], the
// path after -o, with mode 0775, as the Go command writes it under a umask of 002.
func goBuild(calls *[]call) ExecFunc {
	return fake(calls, func(argv []string) Output {
		if err := os.WriteFile(argv[4], []byte("built"), 0o755); err != nil {
			return Output{Code: -1, Err: err}
		}
		if err := os.Chmod(argv[4], 0o775); err != nil {
			return Output{Code: -1, Err: err}
		}
		return Output{}
	})
}

// TestAnEmbeddedProgramIsBuiltAndRuns builds hello with the real Go command, runs it, and finds it
// built at the next call (the deadexport design, 6.1). The program needs no module, so
// GOPROXY=off serves.
func TestAnEmbeddedProgramIsBuiltAndRuns(t *testing.T) {
	ctx := context.Background()
	p := Pinned{Dir: floortest.ToolsDir(t)}
	g := Go{Dir: t.TempDir(), Toolchain: floortest.Toolchain(t), Env: floortest.Env(t)}
	file, err := p.BuildEmbedded(ctx, g, hello)
	if want := filepath.Join(p.EmbeddedFolder(g, hello), "hello"+floortest.ExeSuffix()); err != nil || file != want {
		t.Fatalf("file %s, err %v; want %s", file, err, want)
	}
	if runtime.GOOS != "windows" {
		if fi, err := os.Stat(file); err != nil || fi.Mode().Perm() != 0o755 {
			t.Errorf("the built file: %v, %v", fi, err)
		}
	}
	out, err := g.RunTool(ctx, file, "a", "b c")
	if err != nil || out.Code != 0 || out.Stdout != "a\nb c\n" {
		t.Fatalf("hello a 'b c': %+v, %v", out, err)
	}
	var calls []call
	g.Exec = fake(&calls, nil)
	again, err := p.BuildEmbedded(ctx, g, hello)
	if err != nil || again != file || len(calls) != 0 {
		t.Fatalf("the next build: file %s, err %v, calls %v", again, err, calls)
	}
}

// TestBuildEmbeddedRunsGoBuildWithTheFixedSettings: the source is written in a build folder beside
// the final name, with go.mod under its own name, and go build runs there with Build's environment
// and toolchain (V4).
func TestBuildEmbeddedRunsGoBuildWithTheFixedSettings(t *testing.T) {
	p := Pinned{Dir: floortest.ToolsDir(t)}
	var calls []call
	var held map[string]string
	answer := goBuild(&calls)
	exec := func(ctx context.Context, dir string, env []string, argv []string) Output {
		held = floortest.Tree(t, dir)
		return answer(ctx, dir, env, argv)
	}
	g := Go{Dir: "/m", Toolchain: "go1.27.3", Env: []string{"PATH=/bin", "GOOS=windows", "CGO_ENABLED=1"}, Exec: exec}
	file, err := p.BuildEmbedded(context.Background(), g, hello)
	if err != nil || len(calls) != 1 {
		t.Fatalf("err %v, calls %v", err, calls)
	}
	folder := p.EmbeddedFolder(g, hello)
	b := calls[0].dir
	exe := floortest.ExeSuffix()
	if file != filepath.Join(folder, "hello"+exe) || filepath.Dir(b) != folder || !strings.HasPrefix(filepath.Base(b), "build-") {
		t.Errorf("file %s, built in %s; the folder is %s", file, b, folder)
	}
	want := map[string]string{
		b:                           "",
		filepath.Join(b, "go.mod"):  readSource(t, "go.mod.txt"),
		filepath.Join(b, "main.go"): readSource(t, "main.go"),
	}
	if !maps.Equal(held, want) {
		t.Errorf("the build folder held %v during go build, want %v", held, want)
	}
	if argv := []string{"go", "build", "-mod=readonly", "-o", filepath.Join(b, "hello"+exe), "."}; !slices.Equal(calls[0].argv, argv) {
		t.Errorf("argv %q, want %q", calls[0].argv, argv)
	}
	for k, v := range map[string]string{
		"GOTOOLCHAIN": "go1.27.3", "GOOS": runtime.GOOS, "GOARCH": runtime.GOARCH, "CGO_ENABLED": "0",
		"GOAMD64": "v1", "GOARM64": "v8.0", "GOWORK": "off", "GOFLAGS": "-buildvcs=false", "PATH": "/bin", "PWD": b,
	} {
		if got, n := lookup(calls[0].env, k); got != v || n != 1 {
			t.Errorf("%s = %q in %d entries, want %q in 1", k, got, n, v)
		}
	}
	if entries, _ := os.ReadDir(folder); len(entries) != 1 || entries[0].Name() != "hello"+exe {
		t.Errorf("the folder holds %v, want the file alone", entries)
	}
	if runtime.GOOS != "windows" {
		if fi, err := os.Stat(file); err != nil || fi.Mode().Perm() != 0o755 {
			t.Errorf("the built file: %v, %v", fi, err)
		}
	}
}

// readSource returns the content of name in testdata/hello.
func readSource(t *testing.T, name string) string {
	t.Helper()
	data, err := fs.ReadFile(hello.Source, name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestTheEmbeddedFolder: the folder's name holds a hash of the source's files and the build
// toolchain, and the host's system and architecture (V4); there is none where Folder gives none.
func TestTheEmbeddedFolder(t *testing.T) {
	src := fstest.MapFS{
		"go.mod.txt": {Data: []byte("module example.com/x\n")},
		"a.go":       {Data: []byte("package x\n")},
		"a/b.go":     {Data: []byte("package b\n")},
	}
	x := Embedded{Name: "x", Toolchain: "go1.26.0", Source: src}
	p := Pinned{Dir: t.TempDir()}
	h := "-" + runtime.GOOS + "-" + runtime.GOARCH
	if got, want := p.EmbeddedFolder(Go{Toolchain: "go1.27.3"}, x), filepath.Join(p.Dir, "x@1c36b890e09f7dc4", "go1.27.3"+h); got != want {
		t.Errorf("EmbeddedFolder = %q, want %q", got, want)
	}
	later := x
	later.Toolchain = "go1.27.4"
	if got, want := p.EmbeddedFolder(Go{Toolchain: "go1.26.0"}, later), filepath.Join(p.Dir, "x@1c36b890e09f7dc4", "go1.27.4"+h); got != want {
		t.Errorf("with the program's later toolchain: EmbeddedFolder = %q, want %q", got, want)
	}
	changed := maps.Clone(src)
	changed["a.go"] = &fstest.MapFile{Data: []byte("package y\n")}
	other := x
	other.Source = changed
	if got, want := p.EmbeddedFolder(Go{Toolchain: "go1.27.3"}, other), filepath.Join(p.Dir, "x@01e5e0a0c4cc8a9a", "go1.27.3"+h); got != want {
		t.Errorf("with one byte changed: EmbeddedFolder = %q, want %q", got, want)
	}
	devel := x
	devel.Toolchain = "devel"
	if got := p.EmbeddedFolder(Go{Toolchain: "go1.27.3"}, devel); got != "" {
		t.Errorf("with toolchains that do not compare: EmbeddedFolder = %q, want none", got)
	}
	for _, p := range []Pinned{{Dir: "tools"}, {}, {Err: errors.New("no cache folder")}} {
		if got := p.EmbeddedFolder(Go{Toolchain: "go1.27.3"}, x); got != "" {
			t.Errorf("with Dir %q and Err %v: EmbeddedFolder = %q, want none", p.Dir, p.Err, got)
		}
	}
}

func TestBuildEmbeddedWithNoCacheFolder(t *testing.T) {
	var calls []call
	p := Pinned{Err: errors.New("neither $XDG_CACHE_HOME nor $HOME are defined")}
	_, err := p.BuildEmbedded(context.Background(), Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, nil)}, hello)
	if err == nil || err.Error() != "hello could not be had: gofloor has no cache folder: neither $XDG_CACHE_HOME nor $HOME are defined" || len(calls) != 0 {
		t.Fatalf("err %v, calls %v", err, calls)
	}
}

// TestBuildEmbeddedRefusesAFolderNotItsOwn: a tools' folder that is not absolute is refused before
// the toolchains are compared (J34), and on Unix a tools' folder or a file at the program's name
// that is not gofloor's own (8, "Where gofloor writes"); no Go command starts.
func TestBuildEmbeddedRefusesAFolderNotItsOwn(t *testing.T) {
	// Nothing can be made in the working folder, so a regression is seen here
	// and no folder is left in the source tree.
	t.Chdir(t.TempDir())
	var calls []call
	g := Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, nil)}
	devel := hello
	devel.Toolchain = "devel"
	for _, tt := range []struct {
		p    Pinned
		e    Embedded
		want string
	}{
		{Pinned{Dir: "tools"}, hello, `hello could not be had: the tools' folder "tools" is not an absolute path`},
		{Pinned{}, devel, `hello could not be had: the tools' folder "" is not an absolute path`},
	} {
		if _, err := tt.p.BuildEmbedded(context.Background(), g, tt.e); err == nil || err.Error() != tt.want || len(calls) != 0 {
			t.Errorf("Dir %q: err %v, calls %v", tt.p.Dir, err, calls)
		}
	}
	if _, err := os.Stat("tools"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("BuildEmbedded made the folder tools in the working folder: %v", err)
	}
	skipUnlessOwnerAndModeAreChecked(t)
	p := Pinned{Dir: floortest.ToolsDir(t)}
	if err := os.Chmod(p.Dir, 0o777); err != nil {
		t.Fatal(err)
	}
	want := "hello could not be had: " + p.Dir + " is not gofloor's own (its owner, its mode or its kind)"
	if _, err := p.BuildEmbedded(context.Background(), g, hello); err == nil || err.Error() != want || len(calls) != 0 {
		t.Errorf("a tools' folder others may write: err %v, calls %v; want %q", err, calls, want)
	}
	if err := os.Chmod(p.Dir, 0o700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(p.EmbeddedFolder(g, hello), "hello")
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("planted"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(file, 0o666); err != nil {
		t.Fatal(err)
	}
	want = "hello could not be had: " + file + " is not gofloor's own (its owner, its mode or its kind)"
	if _, err := p.BuildEmbedded(context.Background(), g, hello); err == nil || err.Error() != want || len(calls) != 0 {
		t.Errorf("a file others may write: err %v, calls %v; want %q", err, calls, want)
	}
}

// TestBuildEmbeddedReportsAFailedBuild: each way the build fails gives one error with what the Go
// command or the system said, and leaves nothing in the program's folder.
func TestBuildEmbeddedReportsAFailedBuild(t *testing.T) {
	defer func(r func(string, string) error) { rename = r }(rename)
	devel := hello
	devel.Toolchain = "devel"
	pipe := hello
	pipe.Source = fstest.MapFS{"go.mod.txt": {Data: []byte("module example.com/hello\n")}, "main.go": {Mode: fs.ModeNamedPipe}}
	for i, tt := range []struct {
		e     Embedded
		exec  func(*[]call) ExecFunc
		text  string
		calls int
	}{
		{devel, func(c *[]call) ExecFunc { return fake(c, nil) }, "hello could not be built: no build toolchain for go1.27.3 and devel", 0},
		{pipe, func(c *[]call) ExecFunc { return fake(c, nil) }, "hello could not be built with go1.27.3\n  CopyFS main.go: invalid argument", 0},
		{hello, func(c *[]call) ExecFunc { return installer(c, 1, "main.go:3:1: syntax error\n") }, "hello could not be built with go1.27.3\n  main.go:3:1: syntax error", 1},
		// Exit 0 and no file: the system's error follows.
		{hello, func(c *[]call) ExecFunc { return installer(c, 0, "") }, "hello could not be built with go1.27.3\n  ", 1},
		{hello, goBuild, "hello could not be put in place\n  rename: no space left on device", 1},
	} {
		if i == 4 {
			rename = func(string, string) error { return errors.New("rename: no space left on device") }
		}
		var calls []call
		p := Pinned{Dir: floortest.ToolsDir(t)}
		g := Go{Dir: "/m", Toolchain: "go1.27.3", Exec: tt.exec(&calls)}
		_, err := p.BuildEmbedded(context.Background(), g, tt.e)
		if err == nil || !strings.HasPrefix(err.Error(), tt.text) || len(calls) != tt.calls {
			t.Errorf("row %d: err %v, calls %v; want %q and %d calls", i, err, calls, tt.text, tt.calls)
		}
		if entries, _ := os.ReadDir(p.EmbeddedFolder(g, tt.e)); len(entries) != 0 {
			t.Errorf("row %d: the folder holds %v after a failed build", i, entries)
		}
	}
}

// TestTwoBuildsAtOnceGiveOneFile is Review Focus 1: two runs that build the program at once, as two
// jobs that share a cache folder do, both get the same whole file at the final name, and no partial
// file or build folder is left (the deadexport design, 6.1, the rename into place).
func TestTwoBuildsAtOnceGiveOneFile(t *testing.T) {
	p := Pinned{Dir: floortest.ToolsDir(t)}
	var ready sync.WaitGroup
	ready.Add(2)
	exec := func(_ context.Context, _ string, _ []string, argv []string) Output {
		// Both builds are past the look for a built file before either writes.
		ready.Done()
		ready.Wait()
		if err := os.WriteFile(argv[4], []byte("built whole"), 0o755); err != nil {
			return Output{Code: -1, Err: err}
		}
		return Output{}
	}
	g := Go{Dir: "/m", Toolchain: "go1.27.3", Exec: exec}
	var (
		done  sync.WaitGroup
		files [2]string
		errs  [2]error
	)
	for i := range 2 {
		done.Go(func() { files[i], errs[i] = p.BuildEmbedded(context.Background(), g, hello) })
	}
	done.Wait()
	folder := p.EmbeddedFolder(g, hello)
	final := filepath.Join(folder, "hello"+floortest.ExeSuffix())
	if errs != [2]error{} || files != [2]string{final, final} {
		t.Fatalf("files %q, errs %v; want %s twice", files, errs, final)
	}
	if b, err := os.ReadFile(final); err != nil || string(b) != "built whole" {
		t.Errorf("the final file: %q, %v", b, err)
	}
	if entries, _ := os.ReadDir(folder); len(entries) != 1 {
		t.Errorf("the folder holds %v, want the file alone", entries)
	}

	// The other run's rename won, or on Windows its file is in use: that file is used.
	if err := os.RemoveAll(folder); err != nil {
		t.Fatal(err)
	}
	defer func(r func(string, string) error) { rename = r }(rename)
	rename = func(_, to string) error {
		if err := os.WriteFile(to, []byte("the other run's"), 0o755); err != nil {
			return err
		}
		return errors.New("rename: access is denied")
	}
	var calls []call
	g.Exec = goBuild(&calls)
	file, err := p.BuildEmbedded(context.Background(), g, hello)
	if b, _ := os.ReadFile(final); err != nil || file != final || string(b) != "the other run's" {
		t.Fatalf("file %s holds %q, err %v", file, b, err)
	}
}
