package main

import (
	"context"
	"debug/buildinfo"
	"debug/elf"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"testing"
	"time"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/tools"
)

// TestReleases: the toolchains newer than floor's own release, the newest first and each once, and
// whether the modules are of more than one release; a module that is refused or cannot be read
// counts for neither.
func TestReleases(t *testing.T) {
	module := func(toolchain string) *repo.Module {
		return &repo.Module{GoMod: repo.GoMod{Go: "1.26.0", Toolchain: toolchain}}
	}
	refused, unread := module("go1.28.0"), module("go1.27.9")
	unread.GoModErr = errors.New("unread")
	mixed := []*repo.Module{unread, refused, module("go1.26.7"), module("go1.27.4"), module("go1.27.10"), module("go1.27.4")}
	for i, tt := range []struct {
		modules []*repo.Module
		built   string
		newer   []string
		several bool
	}{
		{mixed, "go1.26.11", []string{"go1.27.10", "go1.27.4"}, true},
		{mixed, "go1.27.0", nil, true},
		{mixed, "", nil, true},
		{mixed[:3], "go1.26.11", nil, false},
		{mixed[:3], "go1.25.0", []string{"go1.26.7"}, false},
		{mixed[:2], "go1.25.0", nil, false},
		{mixed[3:], "go1.26.11", []string{"go1.27.10", "go1.27.4"}, false}, // a patch is no other release
		{[]*repo.Module{module("go1.26.7"), refused}, "go1.26.11", nil, false},
		{[]*repo.Module{module("go1.26.7"), module("go1.27.4"), module("go1.26.7")}, "go1.26.11", []string{"go1.27.4"}, true},
	} {
		if newer, several := releases(&repo.Repo{Modules: tt.modules}, tt.built, []string{"1.26", "1.27"}); !slices.Equal(newer, tt.newer) || several != tt.several {
			t.Errorf("case %d, built by %q: %q, %v; want %q, %v", i, tt.built, newer, several, tt.newer, tt.several)
		}
	}
}

// shortFile gives a copy of ownFile that is shorter than its own headers say, and readFloor's words
// for it. On Linux a copy that lost its end has no build record to read, so there the copy keeps its
// length and its record, and its PT_GNU_STACK header, which nothing reads, names a part that ends one
// byte after the file does. On the other systems the copy loses its last 100 bytes.
func shortFile(t *testing.T) (file, cause string) {
	t.Helper()
	data, err := os.ReadFile(ownFile(t))
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "linux" {
		f, err := elf.Open(ownFile(t))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()
		i := slices.IndexFunc(f.Progs, func(p *elf.Prog) bool { return p.Type == elf.PT_GNU_STACK })
		if i < 0 || f.Class != elf.ELFCLASS64 {
			t.Fatalf("no PT_GNU_STACK program header of a 64-bit file in the test's own program, a file of %v", f.Class)
		}
		// The places of e_phoff, e_phentsize, p_offset and p_filesz in a 64-bit ELF file.
		header := data[f.ByteOrder.Uint64(data[32:])+uint64(i)*uint64(f.ByteOrder.Uint16(data[54:])):]
		f.ByteOrder.PutUint64(header[8:], uint64(len(data)))
		f.ByteOrder.PutUint64(header[32:], 1)
	} else {
		data = data[:len(data)-100]
	}
	file = filepath.Join(t.TempDir(), "floor"+floortest.ExeSuffix())
	if err := os.WriteFile(file, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := buildinfo.ReadFile(file); err != nil && runtime.GOOS == "linux" {
		t.Fatalf("the short file has no build record to read, so it does not show that its length counts: %v", err)
	}
	if _, err = readFloor(file); err == nil {
		t.Fatal("readFloor takes a file that is shorter than its own headers say")
	}
	return file, err.Error()
}

// TestRunAgain: what becomes of each answer of go tool -n, which is asked in the run's folder and
// environment under the toolchain. The file that is this program is started with the run's arguments
// and environment, once it is ready, and no other file is; a cause that asking again cannot change
// ends the tries at the first, any other after the twentieth. No test waits: sleep is a fake.
func TestRunAgain(t *testing.T) {
	exe, running := ownFile(t), runtime.Version()
	notGo := filepath.Join(floortest.ModuleRoot(t), "go.mod")
	own := ownRecord(t)
	short, shortCause := shortFile(t)
	other, elsewhere, replaced, summed := *own, *own, *own, *own
	other.Main.Version, elsewhere.Path = "v9.9.9", "example.com/floor"
	replaced.Main.Replace = &debug.Module{Path: "../gofloor"}
	summed.Main.Sum = "h1:another"
	name, asks := own.Path+" "+own.Main.Version, "go tool -n "+own.Path+" gave no file under "+running
	path := func(file string) tools.Output { return tools.Output{Stdout: file + "\n"} }
	for _, tt := range []struct {
		name      string
		self      *debug.BuildInfo
		toolchain string
		answers   []tools.Output // of go tool -n, the last one again and again
		refusals  int            // starts that fail
		cause     []string       // nil when a floor ran
		unready   bool
		tries     int
	}{
		{"this floor", own, running, []tools.Output{path(exe)}, 0, nil, false, 1},
		{"ready at the third try", own, running, []tools.Output{path("DO NOT USE - no entry"), path(notGo), path(exe)}, 0, nil, false, 3},
		{"started at the third try", own, running, []tools.Output{path(exe)}, 2, nil, false, 3},
		{"no record", nil, running, nil, 0, []string{"this floor does not know its own package"}, false, 0},
		{"no pin", own, running, []tools.Output{{Stderr: "go: no such tool\n", Code: 2}}, 0, []string{asks, "  go: no such tool"}, false, 1},
		{"another version", &other, running, []tools.Output{path(exe)}, 0, []string{"go tool -n gives another floor: " + name + "; this one is " + own.Path + " v9.9.9"}, false, 1},
		{"another package", &elsewhere, running, []tools.Output{path(exe)}, 0, []string{"go tool -n gives another floor: " + name + "; this one is example.com/floor " + own.Main.Version}, false, 1},
		{"another folder", &replaced, running, []tools.Output{path(exe)}, 0, []string{"go tool -n gives another floor: " + name + "; this one is " + name + " => ../gofloor"}, false, 1},
		{"another checksum", &summed, running, []tools.Output{path(exe)}, 0, []string{"go tool -n gives another floor: " + name + "; this one is " + name}, false, 1},
		{"an older Go", own, "go1.99.0", []tools.Output{path(exe)}, 0, []string{exe + " was built by " + running}, false, 1},
		{"no path", own, running, []tools.Output{path("DO NOT USE - no entry")}, 0, []string{asks, "  DO NOT USE - no entry"}, true, 20},
		{"no Go program", own, running, []tools.Output{path(notGo)}, 0, []string{"could not read Go build info from " + notGo + ": unrecognized file format"}, true, 20},
		{"a file cut short", own, running, []tools.Output{path(short)}, 0, []string{shortCause}, true, 20},
		{"no start", own, running, []tools.Output{path(exe)}, 20, []string{"no start"}, true, 20},
	} {
		asked, starts, paused := 0, 0, time.Duration(0)
		inv := invocation{args: []string{"check", "build"}, dir: t.TempDir(), env: []string{"A=b"}, self: tt.self}
		inv.exec = func(_ context.Context, dir string, env, argv []string) tools.Output {
			asked++
			if dir != inv.dir || !slices.Equal(env, []string{"A=b", "GOTOOLCHAIN=" + tt.toolchain, "GOROOT=", "PWD=" + dir}) || !slices.Equal(argv, []string{"go", "tool", "-n", tt.self.Path}) {
				t.Errorf("%s: asked %q in %q with %q", tt.name, argv, dir, env)
			}
			return tt.answers[min(asked, len(tt.answers))-1]
		}
		inv.start = func(file string, args, env []string) (int, error) {
			if starts++; starts <= tt.refusals {
				return 0, errors.New("no start")
			}
			if file != exe || !slices.Equal(args, inv.args) || !slices.Equal(env, inv.env) {
				t.Errorf("%s: started %q with %q and %q", tt.name, file, args, env)
			}
			return 3, nil
		}
		inv.sleep = func(d time.Duration) { paused += d }
		code, none := runAgain(t.Context(), inv, tt.toolchain)
		if asked != tt.tries || paused != time.Duration(max(tt.tries-1, 0))*100*time.Millisecond {
			t.Errorf("%s: %d tries, %v of pauses; want %d tries", tt.name, asked, paused, tt.tries)
		}
		if tt.cause == nil {
			if none != nil || code != 3 || starts != tt.refusals+1 {
				t.Errorf("%s: code %d, %+v after %d starts", tt.name, code, none, starts)
			}
		} else if none == nil || !slices.Equal(none.Cause, tt.cause) || none.Unready != tt.unready || starts != tt.refusals {
			t.Errorf("%s: %+v after %d starts; want %q, unready %v", tt.name, none, starts, tt.cause, tt.unready)
		}
	}
}
