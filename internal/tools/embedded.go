package tools

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/nzneit/gofloor/internal/ledger"
)

// Embedded is a program that gofloor builds from source it holds, not a pinned
// tool: Name, the built file's name; Toolchain, its go line as "go1.26.0";
// Source, its module's files at their slash paths, with go.mod and go.sum at
// the root named go.mod.txt and go.sum.txt, so that gofloor's module can embed
// them (the deadexport design, 6.1).
type Embedded struct {
	Name, Toolchain string
	Source          fs.FS
}

// BuildEmbedded gives the path of e's file built for g's module, in
// EmbeddedFolder: a file there that is gofloor's own is used; else e is built
// by go build -mod=readonly as Build builds a tool (8, mechanics 1, 2), and no
// partial file is ever left at that path. The error says why e could not be
// had, with what the Go command printed (V5).
func (p Pinned) BuildEmbedded(ctx context.Context, g Go, e Embedded) (string, error) {
	if p.Err != nil {
		return "", fmt.Errorf("%s could not be had: gofloor has no cache folder: %w", e.Name, p.Err)
	}
	// Checked before place, so that a zero Pinned gets this refusal whatever
	// the toolchains (J34).
	if err := refuseRelative(p.Dir, e.Name); err != nil {
		return "", err
	}
	toolchain, folder, ok := place(p.Dir, g, ledger.Tool{Name: e.Name, Version: sourceHash(e.Source), Toolchain: e.Toolchain})
	if !ok {
		return "", errors.New(e.Name + " could not be built: no build toolchain for " + g.Toolchain + " and " + e.Toolchain)
	}
	notBuilt := e.Name + " could not be built with " + toolchain
	final, build, found, err := prepareBuild(p.Dir, folder, e.Name, e.Name, notBuilt)
	if err != nil {
		return "", err
	}
	if found {
		return final, nil
	}
	// A failure to remove it is ignored: a later build removes the folder when
	// it is more than an hour old.
	defer func() { _ = os.RemoveAll(build) }()
	if err := writeSource(build, e.Source); err != nil {
		return "", failure(notBuilt, Output{Code: -1, Err: err})
	}
	built := filepath.Join(build, exe(e.Name))
	// -o names the file, so GOBIN is not set; no -trimpath (W2).
	out := Go{Dir: build, Toolchain: toolchain, Env: g.Env, Exec: g.Exec}.OnHost(ctx, false, "build", "-mod=readonly", "-o", built, ".")
	return putInPlace(out, built, final, e.Name, notBuilt)
}

// EmbeddedFolder returns the folder that holds e built for g's module:
// <Name>@<16 hex digits of the SHA-256 of Source's files>/<build
// toolchain>-<GOOS>-<GOARCH> in p's tools' folder (V4); removing it makes the
// next run build e again. Empty when the toolchains do not compare, or p has
// no absolute tools' folder.
func (p Pinned) EmbeddedFolder(g Go, e Embedded) string {
	if p.Err != nil || !filepath.IsAbs(p.Dir) {
		return ""
	}
	_, folder, _ := place(p.Dir, g, ledger.Tool{Name: e.Name, Version: sourceHash(e.Source), Toolchain: e.Toolchain})
	return folder
}

// sourceHash returns the first 16 hexadecimal digits of the SHA-256 of src's
// files in the order of their paths: for each, the path's length as 8 bytes,
// big-endian, the path, the content's length so and the content, which for a
// file that cannot be read is the error's text (V4). A folder counts only by
// the paths of the files in it.
func sourceHash(src fs.FS) string {
	var paths []string
	// An entry that cannot be walked is not hashed; writeSource fails on it.
	_ = fs.WalkDir(src, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			paths = append(paths, p)
		}
		return nil
	})
	// The walk gives a/b.go before a.go.
	slices.Sort(paths)
	var data []byte
	for _, p := range paths {
		content, err := fs.ReadFile(src, p)
		if err != nil {
			content = []byte(err.Error())
		}
		data = binary.BigEndian.AppendUint64(data, uint64(len(p)))
		data = append(data, p...)
		data = binary.BigEndian.AppendUint64(data, uint64(len(content)))
		data = append(data, content...)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])[:16]
}

// writeSource writes src's files into the folder dir, which is there, and
// gives the module files their own names: go.mod.txt becomes go.mod, and
// go.sum.txt, when there is one, go.sum. The error is the system's.
func writeSource(dir string, src fs.FS) error {
	if err := os.CopyFS(dir, src); err != nil {
		return err
	}
	if err := os.Rename(filepath.Join(dir, "go.mod.txt"), filepath.Join(dir, "go.mod")); err != nil {
		return err
	}
	err := os.Rename(filepath.Join(dir, "go.sum.txt"), filepath.Join(dir, "go.sum"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}
