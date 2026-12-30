package floortest

import (
	"archive/zip"
	"errors"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// ModuleProxy returns the environment that lets a Go command of a test
// resolve the modules of testdata/modproxy offline and from a module cache of
// the test's own, as NAME=value entries for Env; skips tb, saying why, where the
// toolchain under test cannot be reached that way (P11).
func ModuleProxy(tb testing.TB) []string {
	tb.Helper()
	env := toolchainFirst(tb, machineModCache)

	proxy := tb.TempDir()
	modules := writeProxy(tb, filepath.Join(ModuleRoot(tb), "testdata", "modproxy"), proxy)

	// The Go command leaves the module cache's folders read-only, and gofloor
	// sets GOFLAGS itself, so -modcacherw cannot be passed: this cleanup,
	// registered after the folder's own, runs first and makes them writable.
	cache := tb.TempDir()
	tb.Cleanup(func() {
		err := filepath.WalkDir(cache, func(p string, d fs.DirEntry, err error) error {
			if err == nil && d.IsDir() {
				err = os.Chmod(p, 0o755)
			}
			return err
		})
		if err != nil {
			tb.Error(err)
		}
	})

	abs, err := filepath.Abs(proxy)
	if err != nil {
		tb.Fatal(err)
	}
	return append(env,
		"GOPROXY="+FileURL(abs),
		"GONOSUMDB="+strings.Join(modules, ","),
		"GOMODCACHE="+filepath.Join(cache, "modcache"),
	)
}

// ToolchainOnPath returns the NAME=value entry that puts the toolchain under
// test first on PATH, when it is not the Go running the tests; nil when it is.
// Skips tb, saying why, where the toolchain is not in the machine's module
// cache or the link is refused.
func ToolchainOnPath(tb testing.TB) []string {
	tb.Helper()
	return toolchainFirst(tb, machineModCache)
}

// ToolchainsOnPath returns the NAME=value entry that puts a link to each of
// toolchains first on PATH, so that a Go command of any version finds it. A
// proofs job's own Go is not in its module cache. Skips tb, saying why, where
// one is neither the Go running the tests nor in the machine's module cache, or
// a link is refused.
func ToolchainsOnPath(tb testing.TB, toolchains ...string) string {
	tb.Helper()
	path := os.Getenv("PATH")
	for _, tc := range toolchains {
		var dir string
		if tc == runtime.Version() {
			dir = linkGo(tb, tc, filepath.Join(ownGOROOT(tb), "bin", "go"+ExeSuffix()))
		} else {
			dir = linkToolchain(tb, tc, machineModCache(tb))
		}
		path = dir + string(os.PathListSeparator) + path
	}
	return "PATH=" + path
}

// toolchainFirst returns, when the toolchain under test is not the running Go,
// the PATH entry that begins with a link to it, made by linkToolchain from the
// module cache that modCache gives; else nil, and modCache is not called.
func toolchainFirst(tb testing.TB, modCache func(testing.TB) string) []string {
	tb.Helper()
	tc := Toolchain(tb)
	if tc == runtime.Version() {
		return nil
	}
	return []string{"PATH=" + linkToolchain(tb, tc, modCache(tb)) + string(os.PathListSeparator) + os.Getenv("PATH")}
}

// ownGOROOT returns the folder of the Go running the tests or, where that is a
// link that names an absolute path, the folder it names. On a Windows runner,
// actions/setup-go can make it, on C:, a junction to a folder on D:, and a go
// command that is started by a link finds its GOROOT by filepath.EvalSymlinks,
// which gives an error for a path through a junction.
func ownGOROOT(tb testing.TB) string {
	tb.Helper()
	dir := goEnv(tb, "GOROOT")
	if behind, err := os.Readlink(dir); err == nil && filepath.IsAbs(behind) {
		return behind
	}
	return dir
}

// machineModCache returns the machine's module cache folder, absolute, as goEnv
// gives it.
func machineModCache(tb testing.TB) string {
	tb.Helper()
	return goEnv(tb, "GOMODCACHE")
}

// goEnv returns the folder that go env prints for name, absolute, with the Go
// running the tests. Fails tb, with what the Go command wrote on standard
// error when that command fails, or with the value it printed when the folder
// cannot be made absolute.
func goEnv(tb testing.TB, name string) string {
	tb.Helper()
	cmd := exec.CommandContext(tb.Context(), "go", "env", name)
	cmd.Dir = tb.TempDir()
	// GOTOOLCHAIN=local, so that this read looks no toolchain up.
	cmd.Env = Env(tb, "GOTOOLCHAIN=local")
	out, err := cmd.Output()
	if err != nil {
		var stderr []byte
		if exit, ok := errors.AsType[*exec.ExitError](err); ok {
			stderr = exit.Stderr
		}
		tb.Fatalf("go env %s: %v\n%s", name, err, stderr)
	}
	abs, err := filepath.Abs(strings.TrimSpace(string(out)))
	if err != nil {
		tb.Fatalf("go env %s = %q: %v", name, strings.TrimSpace(string(out)), err)
	}
	return abs
}

// FileURL returns the file:// address of the absolute folder dir, with three
// slashes before a drive letter on Windows (file:///C:/...), and each ","
// written as %2C; it is the one place the suite builds a proxy address.
// net/url escapes the path as a URL path needs,
// so that a "%", a space or a "|" in a folder's name is not read as something
// else, and the Go command splits GOPROXY at every "," and "|" before it
// parses each entry, while net/url leaves a "," in a path as it is. t.TempDir
// names a folder after the test, and keeps a comma of its name. Every reader
// of the address parses it as a URL, which undoes the escapes.
func FileURL(dir string) string {
	p := filepath.ToSlash(dir)
	if runtime.GOOS == "windows" {
		p = "/" + p
	}
	u := url.URL{Scheme: "file", Path: p}
	return strings.ReplaceAll(u.String(), ",", "%2C")
}

// linkToolchain returns a new temporary folder holding a link named tc to the
// binary of the toolchain tc in the module cache modCache, for the PATH,
// where the Go command looks first. Skips tb where the toolchain is not there
// or the link cannot be made.
func linkToolchain(tb testing.TB, tc, modCache string) string {
	tb.Helper()
	bin := filepath.Join(modCache, "golang.org",
		"toolchain@v0.0.1-"+tc+"."+runtime.GOOS+"-"+runtime.GOARCH, "bin", "go"+ExeSuffix())
	if _, err := os.Stat(bin); errors.Is(err, fs.ErrNotExist) {
		tb.Skipf("the toolchain %s is not in the module cache (%s), and a module cache of the test's own holds no toolchain; fetch it with: env GOTOOLCHAIN=%s go version", tc, bin, tc)
	} else if err != nil {
		tb.Fatal(err)
	}
	return linkGo(tb, tc, bin)
}

// linkGo returns a new temporary folder holding a link named tc to bin, the go
// command of the toolchain tc. Skips tb where the link cannot be made.
func linkGo(tb testing.TB, tc, bin string) string {
	tb.Helper()
	dir := tb.TempDir()
	if err := os.Symlink(bin, filepath.Join(dir, tc+ExeSuffix())); err != nil {
		tb.Skipf("cannot make a symbolic link here, so the toolchain %s cannot be put on the PATH: %v", tc, err)
	}
	return dir
}

// writeProxy writes into proxy, laid out as a module proxy, each folder
// src/<module>/<version> that holds a go.mod, and returns the module paths in
// name order.
func writeProxy(tb testing.TB, src, proxy string) []string {
	tb.Helper()
	var modules []string
	versions := map[string][]string{}
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		mod, err := os.ReadFile(filepath.Join(p, "go.mod"))
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		} else if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, filepath.Dir(p))
		if err != nil {
			return err
		}
		module, version := filepath.ToSlash(rel), d.Name()
		if versions[module] == nil {
			modules = append(modules, module)
		}
		versions[module] = append(versions[module], version)
		at := filepath.Join(proxy, filepath.FromSlash(module), "@v")
		if err := os.MkdirAll(at, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(at, version+".mod"), mod, 0o644); err != nil {
			return err
		}
		info := `{"Version":"` + version + `","Time":"2026-01-01T00:00:00Z"}`
		if err := os.WriteFile(filepath.Join(at, version+".info"), []byte(info), 0o644); err != nil {
			return err
		}
		if err := writeModuleZip(filepath.Join(at, version+".zip"), p, module+"@"+version); err != nil {
			return err
		}
		return filepath.SkipDir
	})
	if err != nil {
		tb.Fatal(err)
	}
	for _, module := range modules {
		list := strings.Join(versions[module], "\n") + "\n"
		if err := os.WriteFile(filepath.Join(proxy, filepath.FromSlash(module), "@v", "list"), []byte(list), 0o644); err != nil {
			tb.Fatal(err)
		}
	}
	return modules
}

// writeModuleZip writes the files of dir, in name order, into a zip at zipPath,
// each named prefix/<its slash path in dir>.
func writeModuleZip(zipPath, dir, prefix string) error {
	f, err := os.Create(zipPath)
	if err != nil {
		return err
	}
	// The close whose error matters is the one at the end, which returns it
	// with the rest of the write; this one releases the file when a failure
	// above stops the write first.
	defer func() { _ = f.Close() }()
	w := zip.NewWriter(f)
	err = fs.WalkDir(os.DirFS(dir), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil {
			return err
		}
		mw, err := w.Create(path.Join(prefix, name))
		if err != nil {
			return err
		}
		_, err = mw.Write(data)
		return err
	})
	if err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return f.Close()
}
