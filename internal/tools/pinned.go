package tools

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/repo"
)

// rename moves a built tool to its final name; it is os.Rename, and the tests
// replace it.
var rename = os.Rename

// Pinned is the pinned tools of one run, and the programs it builds from
// gofloor's own source (Embedded). Dir is the tools' folder in gofloor's cache
// folder, an absolute path; with Err set, Dir is empty and Err says why there
// is none. Run, Build and BuildEmbedded refuse a Dir that is not absolute. On
// Unix, Dir must be a folder that is not a link, owned by the current user and
// without a write bit for group or others, and a tool's file must be a regular
// file of that owner and mode; Build and BuildEmbedded refuse any other (8,
// "Where gofloor writes").
type Pinned struct {
	Dir string
	Err error
}

// Run runs tool t with args in g's folder, building it first when it is not
// there. The tool reads g's module as analysis does, under the module's
// toolchain. A nil error means the tool was run, and Output holds what it gave
// whatever its exit code, with Code -1 and Err when its file could not start
// or a signal stopped it; the error says why the tool could not be had or run.
func (p Pinned) Run(ctx context.Context, g Go, t ledger.Tool, args ...string) (Output, error) {
	if p.Err != nil {
		return Output{}, fmt.Errorf("%s could not be had: gofloor has no cache folder: %w", t.Name, p.Err)
	}
	// Checked before Build, so that a zero Pinned gets this refusal whatever
	// the toolchains (J34).
	if err := refuseRelative(p.Dir, t.Name); err != nil {
		return Output{}, err
	}
	file, err := Build(ctx, g, p.Dir, t)
	if err != nil {
		return Output{}, err
	}
	// golangci-lint alone has a cache to keep beside its file and two variables
	// to remove; the ledger's table of tools has no field for either, so its
	// name is checked here (W5).
	var own, unset []string
	if t.Name == "golangci-lint" {
		own = []string{"GOLANGCI_LINT_CACHE=" + filepath.Join(p.Folder(g, t), "cache")}
		unset = []string{"GOLANGCI_DIFF_PROCESSOR_PATCH", "GOLANGCI_LINT_CACHEPROG"}
	}
	out, err := g.runTool(ctx, file, own, unset, args)
	if err != nil {
		return Output{}, fmt.Errorf("%s could not be run: %w", t.Name, err)
	}
	return out, nil
}

// RunTool runs the tool built at file with args in g's folder, with what a
// pinned tool's run gets (8): the target's variables, g's toolchain's go first
// on PATH and its GOROOT, GOPACKAGESDRIVER=off and no GOVERSION. Output is
// what it gave, whatever its exit code; the error says g's toolchain gave no
// folder.
func (g Go) RunTool(ctx context.Context, file string, args ...string) (Output, error) {
	return g.runTool(ctx, file, nil, nil, args)
}

// runTool is RunTool with own added to the environment and the variables named
// in unset removed, for golangci-lint's cache and its two removed variables in
// Run.
func (g Go) runTool(ctx context.Context, file string, own, unset []string, args []string) (Output, error) {
	root, err := goRoot(ctx, g)
	if err != nil {
		return Output{}, err
	}
	// go/packages asks the Go version with GO111MODULE=off, which ignores
	// GOTOOLCHAIN, so the module's own go comes first on PATH (W5).
	search := filepath.Join(root, "bin")
	if host := lastPath(g.Env); host != "" {
		search += string(os.PathListSeparator) + host
	}
	// A go binary takes GOROOT from the environment when it is set there, and
	// the Go command sets it for its child when it switches toolchains; so the
	// go first on PATH is given its own folder, and reads the standard library
	// of the module's toolchain (8, mechanic 2).
	// The target's variables are Analyse's (5, rule 5); each removed variable
	// would change what a tool reads or reports (W5).
	// The tool takes its working folder from os.Getwd, as the Go command does,
	// so the PWD that g.env gives every Go command, g's folder, serves it too:
	// the file names the tool gives keep that folder's form, as
	// golang.org/x/tools/go/packages, which the pinned tools and the analysis
	// program of deadexport use, does for the go list it runs.
	set := append([]string{"GOOS=linux", "GOARCH=amd64", "GOAMD64=v1", "CGO_ENABLED=0", "PATH=" + search, "GOROOT=" + root, "GOPACKAGESDRIVER=off"}, own...)
	removed := append([]string{"GOVERSION"}, unset...)
	env := slices.DeleteFunc(g.env(set...), func(e string) bool { return setsName(removed, name(e)) })
	return g.exec()(ctx, g.Dir, env, append([]string{file}, args...)), nil
}

// Folder returns the folder that holds t as built for g's module; removing it
// makes the next run build t again (J12). Empty when the toolchains do not
// compare, and when p has no tools' folder or one that is not absolute, since
// no such folder was made.
func (p Pinned) Folder(g Go, t ledger.Tool) string {
	if p.Err != nil || !filepath.IsAbs(p.Dir) {
		return ""
	}
	_, folder, _ := place(p.Dir, g, t)
	return folder
}

// Build returns the path of tool t's file built for the module of g, in the
// tools' folder dir; a file already there that is gofloor's own is used, and a
// build never leaves a partial file at that path. The error says why the tool
// could not be had; a failed build's error carries what the Go command printed.
func Build(ctx context.Context, g Go, dir string, t ledger.Tool) (string, error) {
	toolchain, folder, ok := place(dir, g, t)
	if !ok {
		return "", errors.New(t.Name + " " + t.Version + " could not be built: no build toolchain for " + g.Toolchain + " and " + t.Toolchain)
	}
	if err := refuseRelative(dir, t.Name); err != nil {
		return "", err
	}
	what := t.Name + " " + t.Version
	notBuilt := what + " could not be built with " + toolchain
	final, build, found, err := prepareBuild(dir, folder, t.Name, what, notBuilt)
	if err != nil {
		return "", err
	}
	if found {
		return final, nil
	}
	// A failure to remove it is ignored: a later build removes the folder when
	// it is more than an hour old.
	defer func() { _ = os.RemoveAll(build) }()
	env := make([]string, 0, len(g.Env)+1)
	for _, e := range g.Env {
		if !setsName([]string{"GOBIN"}, name(e)) {
			env = append(env, e)
		}
	}
	env = append(env, "GOBIN="+build)
	// No -trimpath (W2).
	out := Go{Dir: folder, Toolchain: toolchain, Env: env, Exec: g.Exec}.OnHost(ctx, false, "install", t.Package+"@"+t.Version)
	return putInPlace(out, filepath.Join(build, exe(path.Base(t.Package))), final, what, notBuilt)
}

// prepareBuild readies the build of the program that what names, whose file
// is name in folder, in the tools' folder dir. It gives final, that file's
// path, and found when a file there is gofloor's own and is to be used; else
// build, a new build-* folder in folder, which the caller removes when it is
// done. The error is the refusal of a dir or a file that is not gofloor's own,
// or notBuilt with the system's error.
func prepareBuild(dir, folder, name, what, notBuilt string) (final, build string, found bool, err error) {
	// A tools' folder that is there must be gofloor's own: another account's
	// folder, or one it may write, could hold a tool that gofloor did not build
	// (8, "Where gofloor writes").
	if fi, err := os.Lstat(dir); err == nil && runtime.GOOS != "windows" &&
		(!fi.IsDir() || fi.Mode().Perm()&0o022 != 0 || !ownedByCurrentUser(fi)) {
		return "", "", false, notGofloorsOwn(what, dir)
	}
	final = filepath.Join(folder, exe(name))
	// A build folder that a killed build left is removed here too, since the
	// tool's file being there means no other build would come for it (W4, 14,
	// point 13).
	removeOldBuilds(folder)
	if _, ok, err := existingToolFile(final, what); err != nil {
		return "", "", false, err
	} else if ok {
		return final, "", true, nil
	}
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return "", "", false, failure(notBuilt, Output{Code: -1, Err: err})
	}
	// The tool is built in a folder beside its final name and then renamed
	// into place, so a killed build never leaves a partial file at the final
	// name; there is no lock (W4).
	build, err = os.MkdirTemp(folder, "build-*")
	if err != nil {
		return "", "", false, failure(notBuilt, Output{Code: -1, Err: err})
	}
	return final, build, false, nil
}

// putInPlace gives final once the Go command, whose run gave out, was to write
// the program that what names at built: built is made 0755 and renamed to
// final, and when the rename fails, a file at final that is gofloor's own is
// used (W4). The error is notBuilt with what the Go command printed, when it
// failed or wrote no file; existingToolFile's refusal, when the rename failed
// and the file at final is not gofloor's own; or the words "<what> could not
// be put in place".
func putInPlace(out Output, built, final, what, notBuilt string) (string, error) {
	if out.Code != 0 {
		return "", failure(notBuilt, out)
	}
	if _, err := os.Stat(built); err != nil {
		// Err is defined for code -1 alone (Output); what the Go command
		// printed stays.
		out.Code, out.Err = -1, err
		return "", failure(notBuilt, out)
	}
	// The Go command writes the tool with 0777 & ^umask, as 0775 under a umask
	// of 002, so it is made 0755, the mode the rule asks of a tool's file,
	// before it is put in place; Windows has no such mode (8, "Where gofloor
	// writes").
	if runtime.GOOS != "windows" {
		if err := os.Chmod(built, 0o755); err != nil {
			return "", failure(what+" could not be put in place", Output{Code: -1, Err: err})
		}
	}
	if err := rename(built, final); err != nil {
		// Another run's rename won, or on Windows the file there is in use
		// (W4): the file at the final name is used when it is gofloor's own.
		if file, ok, ownErr := existingToolFile(final, what); ownErr != nil {
			return "", ownErr
		} else if ok {
			return file, nil
		}
		return "", failure(what+" could not be put in place", Output{Code: -1, Err: err})
	}
	return final, nil
}

// exe returns name as the name of a program's file on this host: with .exe on
// Windows.
func exe(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

// existingToolFile returns the file at path, ok, when it is there and may be
// used as the file of the program that what names; ok is false when nothing is
// there, and err is the refusal of an entry that is not gofloor's own, in
// what's words. On Unix, the file must be a regular file owned by the current
// user and without a write bit for group or others; on Windows it must be a
// regular file, and its owner and mode are not checked (8, "Where gofloor
// writes"). On Windows the entry is looked at as it resolves, so a link to a
// regular file is used, as before; on Unix the entry itself must be a regular
// file.
func existingToolFile(path, what string) (file string, ok bool, err error) {
	look := os.Lstat
	if runtime.GOOS == "windows" {
		look = os.Stat
	}
	fi, err := look(path)
	if err != nil {
		return "", false, nil //nolint:nilerr // an entry that cannot be examined is no tool to use; the build that follows fails if the folder is unusable
	}
	if !fi.Mode().IsRegular() {
		// On Unix an entry at a tool's name that is no regular file is not one
		// that gofloor made, and it is refused; on Windows a file that is not
		// regular is passed over, as before.
		if runtime.GOOS != "windows" {
			return "", false, notGofloorsOwn(what, path)
		}
		return "", false, nil
	}
	if runtime.GOOS != "windows" && (fi.Mode().Perm()&0o022 != 0 || !ownedByCurrentUser(fi)) {
		return "", false, notGofloorsOwn(what, path)
	}
	return path, true, nil
}

// notGofloorsOwn is the refusal of a tools' folder or a tool's file that gofloor
// did not make: another user's, one that group or others may write, or an entry
// that is not of the kind gofloor writes there. what names the program: "<name>
// <version>" for a pinned tool, the program's Name for an embedded one.
func notGofloorsOwn(what, path string) error {
	return errors.New(what + " could not be had: " + path + " is not gofloor's own (its owner, its mode or its kind)")
}

// place returns the build toolchain of t for g's module and the folder in dir
// that holds t built with it, the one place Build, Folder, BuildEmbedded and
// EmbeddedFolder take it from. ok is false, and the two are empty, when the
// toolchains do not compare.
func place(dir string, g Go, t ledger.Tool) (toolchain, folder string, ok bool) {
	// The build toolchain is the newer of the module's and the tool's own
	// (8, mechanic 2).
	toolchain, ok = repo.LaterToolchain(g.Toolchain, t.Toolchain)
	if !ok {
		return "", "", false
	}
	// The host is in the folder's name, since a cache folder can be shared
	// between machines (W3).
	return toolchain, filepath.Join(dir, t.Name+"@"+t.Version, toolchain+"-"+runtime.GOOS+"-"+runtime.GOARCH), true
}

// refuseRelative returns the refusal of a tools' folder dir that is not
// absolute, which would put the tool in the working folder (J34), in the words
// what, which name the program, and nil for one that is.
func refuseRelative(dir, what string) error {
	if filepath.IsAbs(dir) {
		return nil
	}
	return fmt.Errorf("%s could not be had: the tools' folder %q is not an absolute path", what, dir)
}

// goRoot returns the folder of g's toolchain, made absolute: the one line that
// go env GOROOT prints, with exit code 0 and nothing on standard error. The
// command prints a GOROOT that the environment holds as it is, even another
// toolchain's, so the call sets GOROOT= in place of it (8, mechanic 2). The
// error's first line says the toolchain gave no folder, and its other lines
// are what go env printed, standard error first, then the system's error when
// that line cannot be made absolute.
func goRoot(ctx context.Context, g Go) (string, error) {
	out := g.run(ctx, g.env("GOROOT="), []string{"env", "GOROOT"})
	cause := "the toolchain " + g.Toolchain + " gave no folder of its own"
	lines := out.Printed()
	if out.Code != 0 || out.Stderr != "" || len(lines) != 1 {
		return "", failure(cause, out)
	}
	root, err := filepath.Abs(lines[0])
	if err != nil {
		out.Code, out.Err = -1, err
		return "", failure(cause, out)
	}
	return root, nil
}

// lastPath returns the value of the last entry of env named PATH, compared
// without case on Windows, or "" when env holds none. An empty value gives ""
// too, and runTool treats it as none, since an empty entry in a list of folders
// names the working folder.
func lastPath(env []string) string {
	value := ""
	for _, e := range env {
		if setsName([]string{"PATH"}, name(e)) {
			_, value, _ = strings.Cut(e, "=")
		}
	}
	return value
}

// removeOldBuilds removes each folder in folder whose name begins "build-"
// and whose modification time is more than one hour before the present: the
// folder of a build that was killed. An error is ignored, since a later build
// tries again.
func removeOldBuilds(folder string) {
	entries, _ := os.ReadDir(folder)
	for _, e := range entries {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), "build-") {
			continue
		}
		if info, err := e.Info(); err == nil && time.Since(info.ModTime()) > time.Hour {
			_ = os.RemoveAll(filepath.Join(folder, e.Name()))
		}
	}
}
