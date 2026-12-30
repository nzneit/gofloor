package main

import (
	"archive/zip"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/repo"
)

// moduleZip writes gofloor's tree at root into a module zip at path, as CreateFromDir does:
// every file below the root, omitting a child folder that holds a go.mod or is a VCS folder, in name
// order, each named prefix/<its path>.
func moduleZip(t *testing.T, root, path, prefix string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	// The close whose error matters is the one at the end, which returns it
	// with the rest of the write; this one releases the file when a failure
	// above stops the write first.
	defer func() { _ = f.Close() }()
	w := zip.NewWriter(f)
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p == root {
				return nil
			}
			switch d.Name() {
			case ".bzr", ".git", ".hg", ".svn":
				return filepath.SkipDir
			}
			if _, err := os.Lstat(filepath.Join(p, "go.mod")); err == nil {
				return filepath.SkipDir
			} else if !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		header := &zip.FileHeader{Name: prefix + "/" + filepath.ToSlash(rel), Method: zip.Deflate}
		header.SetMode(info.Mode())
		mw, err := w.CreateHeader(header)
		if err != nil {
			return err
		}
		_, err = mw.Write(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

// runGo runs go with args in dir with env, and returns the exit code and the two
// streams joined. It fails t where the command cannot be started.
func runGo(t *testing.T, dir string, env []string, args ...string) (int, string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", args...)
	cmd.Dir = dir
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err == nil {
		return 0, string(out)
	}
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		return exit.ExitCode(), string(out)
	}
	t.Fatalf("go: %v", err)
	return 0, ""
}

// rootGoMod returns the bytes of the go.mod at the root of gofloor's module,
// for repo.ParseGoMod.
func rootGoMod(t *testing.T, root string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// servePinnable serves gofloor's tree as v0.0.0 from a file proxy. It returns the module's path, the
// names in the module's zip, and the NAME=value entries with which a Go command finds the module
// there and keeps it in a module cache of the test's own.
func servePinnable(t *testing.T) (module string, names, env []string) {
	t.Helper()
	root := floortest.ModuleRoot(t)
	mod, err := repo.ParseGoMod(rootGoMod(t, root))
	if err != nil {
		t.Fatal(err)
	}
	proxy, cache := t.TempDir(), t.TempDir()
	// The proxy holds the zip, the .mod, the .info and the list of v0.0.0; the
	// cache is the test's own and is made writable again before it is removed.
	at := filepath.Join(proxy, filepath.FromSlash(mod.Module), "@v")
	if err := os.MkdirAll(at, 0o755); err != nil {
		t.Fatal(err)
	}
	zipPath := filepath.Join(at, "v0.0.0.zip")
	moduleZip(t, root, zipPath, mod.Module+"@v0.0.0")
	z, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range z.File {
		names = append(names, f.Name)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(at, "v0.0.0.mod"), rootGoMod(t, root), 0o644); err != nil {
		t.Fatal(err)
	}
	info := `{"Version":"v0.0.0","Time":"2026-01-01T00:00:00Z"}`
	if err := os.WriteFile(filepath.Join(at, "v0.0.0.info"), []byte(info), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(at, "list"), []byte("v0.0.0"), 0o644); err != nil {
		t.Fatal(err)
	}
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
	return mod.Module, names, []string{"GOPROXY=" + floortest.FileURL(proxy), "GOSUMDB=off", "GOMODCACHE=" + cache}
}

// TestTheModuleCanBePinned serves gofloor's tree as v0.0.0 and pins it with go get -tool (4.1).
func TestTheModuleCanBePinned(t *testing.T) {
	module, names, served := servePinnable(t)
	prefix := module + "@v0.0.0/"
	if !slices.Contains(names, prefix+"cmd/floor/main.go") {
		t.Errorf("the zip holds no cmd/floor/main.go:\n%s", strings.Join(names, "\n"))
	}
	for _, name := range names {
		if strings.HasSuffix(name, "/go.mod") && name != prefix+"go.mod" {
			t.Errorf("the zip holds %s, a go.mod outside its root", name)
		}
	}
	// The copy of the analysis program goes with gofloor's module, so that an adopter's gofloor
	// builds it (trial 21).
	for _, want := range []string{"go.mod.txt", "main.go"} {
		if !slices.Contains(names, prefix+"internal/programs/testdata/deadexport/"+want) {
			t.Errorf("the zip holds no internal/programs/testdata/deadexport/%s:\n%s", want, strings.Join(names, "\n"))
		}
	}
	adopter := floortest.WriteModule(t, map[string]string{
		"go.mod":  "module example.com/adopter\n\ngo 1.26.0\n",
		"main.go": "package main\n\nfunc main() {}\n",
	})
	env := floortest.Env(t, append(append(floortest.ToolchainOnPath(t), served...), "GOTOOLCHAIN="+floortest.Toolchain(t))...)
	code, out := runGo(t, adopter, env, "get", "-tool", module+"/cmd/floor@v0.0.0")
	if code != 0 {
		t.Fatalf("go get -tool: %d\n%s", code, out)
	}
	got, err := os.ReadFile(filepath.Join(adopter, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"\ntool " + module + "/cmd/floor\n", "\nrequire " + module + " v0.0.0 // indirect\n"} {
		if !strings.Contains(string(got), want) {
			t.Errorf("the adopter's go.mod lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(string(got), "toolchain ") {
		t.Errorf("the adopter's go.mod gained a toolchain line:\n%s", got)
	}
	code, out = runGo(t, adopter, env, "tool", "floor")
	if code != 2 || !strings.Contains(out, "Valid checks: tidy, compromised, build, lint, deadexport, vulnerabilities, test, crap\n") ||
		!strings.HasSuffix(out, "Result: ERROR (no command)\n") {
		t.Fatalf("go tool floor: %d\n%s", code, out)
	}
}

// TestAPublishedFloorRunsAgain is TestGoToolFloorRunsAgain for a gofloor pinned at a version from a
// proxy, as an adopter pins it: its build record holds the module's checksum, which one pinned by a
// replace has not, and the floor that the newer Go builds must have the same one.
func TestAPublishedFloorRunsAgain(t *testing.T) {
	t.Parallel()
	path := floortest.ToolchainsOnPath(t, olderToolchain, genericMethodsToolchain)
	module, _, served := servePinnable(t)
	env := floortest.Env(t, append(served, path, "GOTOOLCHAIN="+olderToolchain)...)
	dir := mixedModules(t, "")
	if code, out := runGo(t, dir, env, "get", "-tool", module+"/cmd/floor@v0.0.0"); code != 0 {
		t.Fatalf("go get -tool: %d\n%s", code, out)
	}
	wantTheNewerReader(t, dir, env)
}
