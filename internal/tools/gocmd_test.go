package tools

import (
	"context"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
)

type call struct {
	dir  string
	env  []string
	argv []string
}

// fake records each call in calls and answers with reply(argv), or with a zero Output when reply is
// nil.
func fake(calls *[]call, reply func(argv []string) Output) ExecFunc {
	return func(_ context.Context, dir string, env []string, argv []string) Output {
		*calls = append(*calls, call{dir: dir, env: slices.Clone(env), argv: slices.Clone(argv)})
		if reply == nil {
			return Output{}
		}
		return reply(argv)
	}
}

// lookup gives the value of key in env and how many entries name it.
func lookup(env []string, key string) (string, int) {
	var value string
	n := 0
	for _, e := range env {
		if k, v, ok := strings.Cut(e, "="); ok && k == key {
			value = v
			n++
		}
	}
	return value, n
}

// ReleaseToolchain returns the version of the Go running the tests, and skips the test when it is
// not a release toolchain of the form go1.N.P. It is exported for choice_test.go.
func ReleaseToolchain(t *testing.T) string {
	t.Helper()
	tc := runtime.Version()
	if !regexp.MustCompile(`^go1\.\d+\.\d+$`).MatchString(tc) {
		t.Skipf("the Go running the tests, %s, is not a release toolchain", tc)
	}
	return tc
}

func TestEnvironmentOfEachMode(t *testing.T) {
	base := []string{
		"PATH=/bin", "GOOS=windows", "GOARCH=arm64", "GOAMD64=v3", "GOARM64=v9.0", "GORISCV64=rva22u64", "CGO_ENABLED=1",
		"GOTOOLCHAIN=auto", "GOWORK=/w/go.work", "GOPROXY=https://proxy.example",
		"GOFLAGS=-tags=x -mod=mod", "GOEXPERIMENT=jsonv2", "GOFIPS140=latest",
	}
	var calls []call
	g := Go{Dir: "/m", Toolchain: "go1.27.3", Env: base, Exec: fake(&calls, nil)}
	ctx := context.Background()
	g.Analyse(ctx, "vet", "./...")
	g.OnHost(ctx, true, "test", "./...")
	g.OnHost(ctx, false, "test", "./...")
	g.Plain(ctx, "mod", "tidy", "-diff")
	common := map[string]string{
		"GOTOOLCHAIN": "go1.27.3", "GOWORK": "off", "GOFLAGS": "-buildvcs=false",
		"GOEXPERIMENT": ",", "GOFIPS140": "off", "GOPROXY": "https://proxy.example", "PATH": "/bin", "GORISCV64": "rva22u64",
	}
	want := []map[string]string{
		{"GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "GOARM64": "v9.0", "CGO_ENABLED": "0"},
		{"GOOS": runtime.GOOS, "GOARCH": runtime.GOARCH, "GOAMD64": "v1", "GOARM64": "v8.0", "CGO_ENABLED": "1"},
		{"GOOS": runtime.GOOS, "GOARCH": runtime.GOARCH, "GOAMD64": "v1", "GOARM64": "v8.0", "CGO_ENABLED": "0"},
		{"GOOS": "windows", "GOARCH": "arm64", "GOAMD64": "v3", "GOARM64": "v9.0", "CGO_ENABLED": "1"},
	}
	if len(calls) != 4 {
		t.Fatalf("%d calls, want 4", len(calls))
	}
	for i, c := range calls {
		if c.dir != "/m" || c.argv[0] != "go" {
			t.Errorf("call %d: dir %q, argv %q", i, c.dir, c.argv)
		}
		maps.Copy(want[i], common)
		for k, v := range want[i] {
			if got, n := lookup(c.env, k); got != v || n != 1 {
				t.Errorf("call %d (%q): %s = %q in %d entries, want %q in 1", i, c.argv, k, got, n, v)
			}
		}
	}
}

// TestTheGoCommandsPWDIsTheModulesFolder: a PWD in the environment that names another folder is
// replaced by the folder the Go command runs in, in every mode, so that on Unix the Go command's
// working folder keeps that folder's form when a symbolic link is in its path.
func TestTheGoCommandsPWDIsTheModulesFolder(t *testing.T) {
	var calls []call
	g := Go{Dir: "/m", Toolchain: "go1.27.3", Env: []string{"PATH=/bin", "PWD=/elsewhere"}, Exec: fake(&calls, nil)}
	ctx := context.Background()
	g.Plain(ctx, "mod", "tidy", "-diff")
	g.Analyse(ctx, "vet", "./...")
	g.OnHost(ctx, false, "test", "./...")
	if len(calls) != 3 {
		t.Fatalf("%d calls, want 3", len(calls))
	}
	for i, c := range calls {
		if got, n := lookup(c.env, "PWD"); got != "/m" || n != 1 {
			t.Errorf("call %d (%q): PWD = %q in %d entries, want %q in 1", i, c.argv, got, n, "/m")
		}
	}
}

func TestPrinted(t *testing.T) {
	tests := []struct {
		out  Output
		want []string
	}{
		{Output{}, nil},
		{Output{Stdout: "out\n", Stderr: "err\n"}, []string{"err", "out"}},
		{Output{Stdout: "a\n\nb\n\n\n", Stderr: "e1\ne2\n\n"}, []string{"e1", "e2", "a", "", "b"}},
		{Output{Stdout: "no line end", Stderr: "\n\n"}, []string{"no line end"}},
		{Output{Stdout: "  indented\n", Code: -1, Err: errors.New("killed")}, []string{"  indented"}},
	}
	for _, tt := range tests {
		if got := tt.out.Printed(); !slices.Equal(got, tt.want) {
			t.Errorf("%+v.Printed() = %q, want %q", tt.out, got, tt.want)
		}
	}
}

// TestRealExec tells a program that could not start apart from one that exited with a code.
func TestRealExec(t *testing.T) {
	ctx := context.Background()
	if out := RealExec(ctx, t.TempDir(), os.Environ(), []string{"floor-no-such-program"}); out.Code != -1 || out.Err == nil {
		t.Errorf("a program that cannot start gave %+v", out)
	}
	out := RealExec(ctx, t.TempDir(), append(os.Environ(), "GOENV=off", "GOTOOLCHAIN=local"), []string{"go", "floor-no-such-command"})
	if out.Code != 2 || out.Err != nil || !strings.Contains(out.Stderr, "unknown command") {
		t.Errorf("go floor-no-such-command gave %+v", out)
	}
}

func TestProbe(t *testing.T) {
	host := runtime.GOOS + "/" + runtime.GOARCH
	tests := []struct {
		out     Output
		ok      bool
		mention string
	}{
		{Output{Stdout: "go version go1.27.3 " + host + "\n"}, true, ""},
		{Output{Stdout: "go version go1.27.3 X:nocoverageredesign " + host + "\n"}, false, "X:nocoverageredesign"},
		{Output{Stderr: "go: download go1.27.3 for " + host + ": toolchain not available\n", Code: 1}, false, "toolchain not available"},
		{Output{}, false, ""},
		{Output{Code: -1, Err: errors.New(`exec: "go": executable file not found in $PATH`)}, false, "executable file not found"},
	}
	for _, tt := range tests {
		var calls []call
		g := Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, func([]string) Output { return tt.out })}
		err := g.Probe(context.Background())
		if (err == nil) != tt.ok {
			t.Errorf("Probe with %+v: %v", tt.out, err)
		}
		if err != nil && (!strings.HasPrefix(err.Error(), "the toolchain go1.27.3 could not be had") || !strings.Contains(err.Error(), tt.mention)) {
			t.Errorf("Probe error = %q", err)
		}
		if !slices.Equal(calls[0].argv, []string{"go", "version"}) {
			t.Errorf("Probe ran %q", calls[0].argv)
		}
	}
}

func TestProbeWithTheHostToolchain(t *testing.T) {
	tc := ReleaseToolchain(t)
	g := Go{Dir: t.TempDir(), Toolchain: tc, Env: append(os.Environ(), "GOENV=off", "GOPROXY=off")}
	if err := g.Probe(context.Background()); err != nil {
		t.Fatal(err)
	}
}

// TestTheFixedEnvironmentMasksTheGoEnvFile shows that the values every mode sets take the place of
// a go env file's, which an empty value would not (M1).
func TestTheFixedEnvironmentMasksTheGoEnvFile(t *testing.T) {
	tc := ReleaseToolchain(t)
	file := filepath.Join(t.TempDir(), "goenv")
	if err := os.WriteFile(file, []byte("GOFLAGS=-tags=x\nGOEXPERIMENT=nosuchexperiment\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	g := Go{Dir: t.TempDir(), Toolchain: tc, Env: append(os.Environ(), "GOENV="+file, "GOPROXY=off")}
	out := g.Plain(context.Background(), "env", "GOFLAGS", "GOEXPERIMENT", "GOFIPS140")
	if out.Code != 0 || out.Stdout != "-buildvcs=false\n,\noff\n" {
		t.Fatalf("go env = %+v", out)
	}
}

func TestCCWorks(t *testing.T) {
	tests := []struct {
		cc       Output // the answer of go env CC
		version  Output // the answer of <cc> --version
		wantArgv []string
		want     bool
	}{
		{Output{Stdout: "gcc\n"}, Output{}, []string{"gcc", "--version"}, true},
		{Output{Stdout: "ccache gcc\n"}, Output{}, []string{"ccache", "gcc", "--version"}, true},
		{Output{Stdout: "'/opt/my cc/gcc' -m64\n"}, Output{}, []string{"/opt/my cc/gcc", "-m64", "--version"}, true},
		{Output{Stdout: "gcc\n"}, Output{Code: 1}, []string{"gcc", "--version"}, false},
		{Output{Stdout: "floor-no-such-cc\n"}, Output{Code: -1, Err: errors.New("not found")}, []string{"floor-no-such-cc", "--version"}, false},
		{Output{Code: 1}, Output{}, nil, false},
	}
	for _, tt := range tests {
		var calls []call
		g := Go{Dir: "/m", Toolchain: "go1.27.3", Exec: fake(&calls, func(argv []string) Output {
			if argv[0] == "go" {
				return tt.cc
			}
			return tt.version
		})}
		if got := g.CCWorks(context.Background()); got != tt.want {
			t.Errorf("CCWorks with %+v, %+v = %v", tt.cc, tt.version, got)
		}
		if !slices.Equal(calls[0].argv, []string{"go", "env", "CC"}) || (tt.wantArgv != nil && !slices.Equal(calls[1].argv, tt.wantArgv)) {
			t.Errorf("CCWorks ran %v", calls)
		}
	}
}

// TestTheCCProbeHasTheTestRunsEnvironment: both commands of CCWorks get OnHost's environment with
// cgo on, the CPU level pinned (R2).
func TestTheCCProbeHasTheTestRunsEnvironment(t *testing.T) {
	var calls []call
	g := Go{
		Dir: "/m", Toolchain: "go1.27.3", Env: []string{"PATH=/bin", "GOAMD64=v3", "GOARM64=v9.0", "CGO_ENABLED=0"},
		Exec: fake(&calls, func(argv []string) Output {
			if argv[0] == "go" {
				return Output{Stdout: "gcc\n"}
			}
			return Output{}
		}),
	}
	if !g.CCWorks(context.Background()) || len(calls) != 2 {
		t.Fatalf("CCWorks ran %v", calls)
	}
	want := map[string]string{"GOOS": runtime.GOOS, "GOARCH": runtime.GOARCH, "GOAMD64": "v1", "GOARM64": "v8.0", "CGO_ENABLED": "1"}
	for _, c := range calls {
		for k, v := range want {
			if got, n := lookup(c.env, k); got != v || n != 1 {
				t.Errorf("%q: %s = %q in %d entries, want %q in 1", c.argv, k, got, n, v)
			}
		}
	}
}

// writeFiles writes files (slash path -> content) under a new temporary folder and returns it.
func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestFetchReadsACopyOfTheModuleFiles(t *testing.T) {
	gomod, gosum := "module example.com/m\n\ngo 1.26.0\n", "example.com/x v1.0.0/go.mod h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=\n"
	dir := writeFiles(t, map[string]string{"go.mod": gomod, "go.sum": gosum})
	var calls []call
	var modfile, heldMod, heldSum string
	g := Go{Dir: dir, Toolchain: "go1.27.3", Exec: fake(&calls, func(argv []string) Output {
		modfile, _ = strings.CutPrefix(argv[len(argv)-1], "-modfile=")
		b, _ := os.ReadFile(modfile)
		s, _ := os.ReadFile(strings.TrimSuffix(modfile, ".mod") + ".sum")
		heldMod, heldSum = string(b), string(s)
		return Output{}
	})}
	if err := g.Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 1 || calls[0].dir != dir || !slices.Equal(calls[0].argv, []string{"go", "mod", "download", "-modfile=" + modfile}) {
		t.Fatalf("Fetch ran %v", calls)
	}
	if strings.HasPrefix(modfile, dir+string(filepath.Separator)) || heldMod != gomod || heldSum != gosum {
		t.Errorf("-modfile=%s held %q and %q", modfile, heldMod, heldSum)
	}
	if _, err := os.Stat(filepath.Dir(modfile)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the copy's folder is still there: %v", err)
	}
}

// TestFetchWithARelativeTMPDIR: with TMPDIR relative, the copy's path given to the Go command,
// which runs in the module's folder, is still absolute, so nothing is read or written there.
func TestFetchWithARelativeTMPDIR(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("on Windows os.TempDir reads TMP, TEMP or USERPROFILE and never TMPDIR, so a relative TMPDIR cannot be set up there")
	}
	dir := writeFiles(t, map[string]string{"go.mod": "module example.com/m\n\ngo 1.26.0\n"})
	work := t.TempDir()
	if err := os.Mkdir(filepath.Join(work, "tmp"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(work)
	t.Setenv("TMPDIR", "tmp")
	names := func() []string {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		var n []string
		for _, e := range entries {
			n = append(n, e.Name())
		}
		return n
	}
	before := names()
	var modfile string
	g := Go{Dir: dir, Toolchain: "go1.27.3", Exec: func(_ context.Context, _ string, _ []string, argv []string) Output {
		modfile, _ = strings.CutPrefix(argv[len(argv)-1], "-modfile=")
		return Output{}
	}}
	if err := g.Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(modfile) || !strings.HasPrefix(modfile, filepath.Join(work, "tmp")+string(filepath.Separator)) {
		t.Errorf("-modfile=%s, want an absolute path in %s", modfile, filepath.Join(work, "tmp"))
	}
	if after := names(); !slices.Equal(before, after) {
		t.Errorf("Fetch changed the module's folder: %q, then %q", before, after)
	}
}

func TestFetchFails(t *testing.T) {
	dir := writeFiles(t, map[string]string{"go.mod": "module example.com/m\n\ngo 1.26.0\n"})
	var calls []call
	g := Go{Dir: dir, Toolchain: "go1.27.3", Exec: fake(&calls, func([]string) Output {
		return Output{Code: 1, Stderr: "go: example.com/notthere@v1.0.0: module lookup disabled by GOPROXY=off\n"}
	})}
	want := "the dependencies of this module could not be fetched\n  go: example.com/notthere@v1.0.0: module lookup disabled by GOPROXY=off"
	if err := g.Fetch(context.Background()); err == nil || err.Error() != want {
		t.Fatalf("Fetch error = %v, want %q", err, want)
	}
}

// TestFetchWithTheGoCommand runs go mod download offline under the running Go: a cached toolchain
// other than the running Go cannot be used with a module cache of its own. Its first case cannot
// tell a wrong implementation apart: plain go mod download writes no go.sum either for a module
// whose only requirement is replaced by a folder. TestFetchReadsACopyOfTheModuleFiles is the proof
// that Fetch reads a copy.
func TestFetchWithTheGoCommand(t *testing.T) {
	tc := ReleaseToolchain(t)
	env := append(os.Environ(), "GOENV=off", "GOPROXY=off", "GOMODCACHE="+t.TempDir())
	dir := writeFiles(t, map[string]string{
		"go.mod":     "module example.com/fetchok\n\ngo 1.26.0\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ./dep\n",
		"dep/go.mod": "module example.com/dep\n\ngo 1.26.0\n",
	})
	names := func() []string {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		var n []string
		for _, e := range entries {
			n = append(n, e.Name())
		}
		return n
	}
	before := names()
	if err := (Go{Dir: dir, Toolchain: tc, Env: env}).Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if after := names(); !slices.Equal(before, after) {
		t.Errorf("Fetch changed the module's folder: %q, then %q", before, after)
	}
	dir = writeFiles(t, map[string]string{
		"go.mod": "module example.com/fetchbad\n\ngo 1.26.0\n\nrequire example.com/notthere v1.0.0\n",
		"go.sum": "example.com/notthere v1.0.0 h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=\n" +
			"example.com/notthere v1.0.0/go.mod h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=\n",
	})
	err := Go{Dir: dir, Toolchain: tc, Env: env}.Fetch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "example.com/notthere@v1.0.0") {
		t.Fatalf("Fetch of a module that cannot be had: %v", err)
	}
}

// TestToolFile: go tool -n runs in g.Dir with g's own environment but for the three variables it
// sets, and its one line is the file, a space in it kept.
func TestToolFile(t *testing.T) {
	const pkg = "example.com/tools/cmd/floor"
	dir, file := t.TempDir(), filepath.Join(t.TempDir(), "a b", "floor")
	var calls []call
	g := Go{
		Dir: dir, Toolchain: "go1.27.5",
		Env: []string{"PATH=/bin", "GOTOOLCHAIN=local", "GOROOT=/old", "PWD=/elsewhere", "GOFLAGS=-modfile=tools.mod", "GOWORK=/w/go.work", "GOEXPERIMENT=nodwarf5"},
		Exec: fake(&calls, func([]string) Output {
			return Output{Stdout: file + "\n", Stderr: "go: downloading go1.27.5 (linux/amd64)\n"}
		}),
	}
	if got, err := g.ToolFile(t.Context(), pkg); got != file || err != nil {
		t.Fatalf("ToolFile = %q, %v", got, err)
	}
	want := []string{"PATH=/bin", "GOFLAGS=-modfile=tools.mod", "GOWORK=/w/go.work", "GOEXPERIMENT=nodwarf5", "GOTOOLCHAIN=go1.27.5", "GOROOT=", "PWD=" + dir}
	if len(calls) != 1 || calls[0].dir != dir || !slices.Equal(calls[0].argv, []string{"go", "tool", "-n", pkg}) || !slices.Equal(calls[0].env, want) {
		t.Fatalf("calls %+v", calls)
	}
}

// TestToolFileFails: the error says that there is no file and holds what the Go command printed;
// it is a NoPathError only when the command exits with 0, the one case where asking again can help.
func TestToolFileFails(t *testing.T) {
	const first = "go tool -n p gave no file under go1.27.5"
	abs := filepath.Join(t.TempDir(), "a b", "floor")
	for _, tt := range []struct {
		out    Output
		want   string
		noPath bool
	}{
		{Output{Stderr: "go: no such tool \"p\"\n", Code: 2}, first + "\n  go: no such tool \"p\"", false},
		{Output{Stdout: "DO NOT USE - no entry\n"}, first + "\n  DO NOT USE - no entry", true},
		{Output{}, first, true},
		{Output{Code: -1, Err: errors.New("no go here")}, first + "\n  no go here", false},
		{Output{Stdout: abs + "\n", Code: 1}, first + "\n  " + abs, false},
	} {
		g := Go{Dir: "/m", Toolchain: "go1.27.5", Exec: fake(new([]call), func([]string) Output { return tt.out })}
		file, err := g.ToolFile(t.Context(), "p")
		if _, noPath := errors.AsType[NoPathError](err); file != "" || err == nil || err.Error() != tt.want || noPath != tt.noPath {
			t.Errorf("%+v: %q, %v, a NoPathError: %v", tt.out, file, err, noPath)
		}
	}
}
