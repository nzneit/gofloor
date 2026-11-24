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
// the test's own, as NAME=value entries for Env; skips t, saying why, where the
// toolchain under test cannot be reached that way (P11).
func ModuleProxy(t testing.TB) []string {
	t.Helper()
	env := toolchainFirst(t, machineModCache)

	proxy := t.TempDir()
	modules := writeProxy(t, filepath.Join(ModuleRoot(t), "testdata", "modproxy"), proxy)

	// The Go command leaves the module cache's folders read-only, and gofloor
	// sets GOFLAGS itself, so -modcacherw cannot be passed: this cleanup,
	// registered after the folder's own, runs first and makes them writable.
	cache := t.TempDir()
	t.Cleanup(func() {
		err := filepath.WalkDir(cache, func(p string, d fs.DirEntry, err error) error {
			if err == nil && d.IsDir() {
				err = os.Chmod(p, 0o755)
			}
			return err
		})
		if err != nil {
			t.Error(err)
		}
	})

	abs, err := filepath.Abs(proxy)
	if err != nil {
		t.Fatal(err)
	}
	return append(env,
		"GOPROXY="+fileURL(abs),
		"GONOSUMDB="+strings.Join(modules, ","),
		"GOMODCACHE="+filepath.Join(cache, "modcache"),
	)
}

// toolchainFirst returns, when the toolchain under test is not the running Go,
// the PATH entry that begins with a link to it, made by linkToolchain from the
// module cache that modCache gives; else nil, and modCache is not called.
func toolchainFirst(t testing.TB, modCache func(testing.TB) string) []string {
	t.Helper()
	tc := Toolchain(t)
	if tc == runtime.Version() {
		return nil
	}
	return []string{"PATH=" + linkToolchain(t, tc, modCache(t)) + string(os.PathListSeparator) + os.Getenv("PATH")}
}

// machineModCache returns the machine's module cache folder, absolute, as go
// env GOMODCACHE prints it, so that a relative answer still names the folder
// that every Go command here reads. Fails t, with what the Go command wrote on
// standard error, when that command fails or the folder cannot be made
// absolute.
func machineModCache(t testing.TB) string {
	t.Helper()
	cmd := exec.Command("go", "env", "GOMODCACHE")
	cmd.Dir = t.TempDir()
	// GOTOOLCHAIN=local, so that this read looks no toolchain up.
	cmd.Env = Env(t, "GOTOOLCHAIN=local")
	out, err := cmd.Output()
	if err != nil {
		var stderr []byte
		if exit, ok := errors.AsType[*exec.ExitError](err); ok {
			stderr = exit.Stderr
		}
		t.Fatalf("go env GOMODCACHE: %v\n%s", err, stderr)
	}
	abs, err := filepath.Abs(strings.TrimSpace(string(out)))
	if err != nil {
		t.Fatalf("go env GOMODCACHE = %q: %v", strings.TrimSpace(string(out)), err)
	}
	return abs
}

// fileURL returns the file address of the absolute folder dir, with three
// slashes before a drive letter on Windows (file:///C:/...). net/url escapes
// the path as a URL path needs, so that a "%", a space or a "|" in a folder's
// name is not read as something else; and each "," is also written as %2C,
// because the Go command splits GOPROXY at every "," and "|" before it parses
// each entry, and net/url leaves a "," in a path as it is. t.TempDir names a
// folder after the test, and keeps a comma of its name. Every reader of the
// address parses it as a URL, which undoes the escapes.
func fileURL(dir string) string {
	p := filepath.ToSlash(dir)
	if runtime.GOOS == "windows" {
		p = "/" + p
	}
	u := url.URL{Scheme: "file", Path: p}
	return strings.ReplaceAll(u.String(), ",", "%2C")
}

// linkToolchain returns a new temporary folder holding a link named tc to the
// binary of the toolchain tc in the module cache modCache, for the PATH,
// where the Go command looks first. Skips t where the toolchain is not there
// or the link cannot be made.
func linkToolchain(t testing.TB, tc, modCache string) string {
	t.Helper()
	exe := ""
	if runtime.GOOS == "windows" {
		exe = ".exe"
	}
	bin := filepath.Join(modCache, "golang.org",
		"toolchain@v0.0.1-"+tc+"."+runtime.GOOS+"-"+runtime.GOARCH, "bin", "go"+exe)
	if _, err := os.Stat(bin); errors.Is(err, fs.ErrNotExist) {
		t.Skipf("the toolchain %s is not in the module cache (%s), and a module cache of the test's own holds no toolchain", tc, bin)
	} else if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Symlink(bin, filepath.Join(dir, tc+exe)); err != nil {
		t.Skipf("cannot make a symbolic link here, so the toolchain %s cannot be put on the PATH: %v", tc, err)
	}
	return dir
}

// writeProxy writes into proxy, laid out as a module proxy, each folder
// src/<module>/<version> that holds a go.mod, and returns the module paths in
// name order.
func writeProxy(t testing.TB, src, proxy string) []string {
	t.Helper()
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
		t.Fatal(err)
	}
	for _, module := range modules {
		list := strings.Join(versions[module], "\n") + "\n"
		if err := os.WriteFile(filepath.Join(proxy, filepath.FromSlash(module), "@v", "list"), []byte(list), 0o644); err != nil {
			t.Fatal(err)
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
	defer f.Close()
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
