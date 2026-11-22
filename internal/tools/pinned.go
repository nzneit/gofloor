package tools

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/repo"
)

// rename moves a built tool to its final name; it is os.Rename, and the tests
// replace it.
var rename = os.Rename

// Build returns the path of tool t's file built for the module of g, in the
// tools' folder dir; a file already there is used, and a build never leaves a
// partial file at that path. The error says why the tool could not be had,
// with the Go command's output.
func Build(ctx context.Context, g Go, dir string, t ledger.Tool) (string, error) {
	// The build toolchain is the newer of the module's and the tool's own
	// (8, mechanic 2).
	toolchain, ok := repo.LaterToolchain(g.Toolchain, t.Toolchain)
	if !ok {
		return "", errors.New(t.Name + " " + t.Version + " could not be built: no build toolchain for " + g.Toolchain + " and " + t.Toolchain)
	}
	// A relative folder would put the tool in the working folder (J34).
	if !filepath.IsAbs(dir) {
		return "", fmt.Errorf("%s could not be had: the tools' folder %q is not an absolute path", t.Name, dir)
	}
	suffix := ""
	if runtime.GOOS == "windows" {
		suffix = ".exe"
	}
	// The host is in the folder's name, since a cache folder can be shared
	// between machines (W3).
	folder := filepath.Join(dir, t.Name+"@"+t.Version, toolchain+"-"+runtime.GOOS+"-"+runtime.GOARCH)
	final := filepath.Join(folder, t.Name+suffix)
	if fi, err := os.Stat(final); err == nil && fi.Mode().IsRegular() {
		return final, nil
	}
	notBuilt := t.Name + " " + t.Version + " could not be built with " + toolchain
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return "", failure(notBuilt, Output{Code: -1, Err: err})
	}
	removeOldBuilds(folder)
	// The tool is built in a folder beside its final name and then renamed
	// into place, so a killed build never leaves a partial file at the final
	// name; there is no lock (W4).
	build, err := os.MkdirTemp(folder, "build-*")
	if err != nil {
		return "", failure(notBuilt, Output{Code: -1, Err: err})
	}
	defer os.RemoveAll(build)
	env := make([]string, 0, len(g.Env)+1)
	for _, e := range g.Env {
		if !setsName([]string{"GOBIN"}, name(e)) {
			env = append(env, e)
		}
	}
	env = append(env, "GOBIN="+build)
	// No -trimpath (W2).
	out := Go{Dir: folder, Toolchain: toolchain, Env: env, Exec: g.Exec}.OnHost(ctx, false, "install", t.Package+"@"+t.Version)
	if out.Code != 0 {
		return "", failure(notBuilt, out)
	}
	built := filepath.Join(build, path.Base(t.Package)+suffix)
	if _, err := os.Stat(built); err != nil {
		out.Err = err
		return "", failure(notBuilt, out)
	}
	if err := rename(built, final); err != nil {
		// Another run's rename won, or on Windows the file there is in use
		// (W4): the file at the final name is used.
		if fi, statErr := os.Stat(final); statErr == nil && fi.Mode().IsRegular() {
			return final, nil
		}
		return "", failure(t.Name+" "+t.Version+" could not be put in place", Output{Code: -1, Err: err})
	}
	return final, nil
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
