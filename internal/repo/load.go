// Package repo holds what gofloor knows of the repository before any Go
// command runs: the root module and the modules below it, the folders it does
// not search, each module's toolchain, tag sets and seed, and the target and
// host platforms. It reads files only and runs nothing.
package repo

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// Module is one module gofloor checks. Path is the slash path from the root
// module's folder, "." for the root module. Dir is filepath.Abs of the folder;
// symbolic links are not resolved. GoFiles are the sorted slash paths, from
// Dir, of every .go file in its searched folders. GoModErr is why its go.mod
// could not be read; GoMod is then empty, so its ignore lines are not read and
// the folders they name are searched.
type Module struct {
	Path, Dir              string
	GoMod                  GoMod
	GoModErr               error
	GoFiles                []string
	HasGoSum, HasFloorJSON bool
}

// BuildFiles returns the slash paths of GoFiles whose base name begins with
// neither _ nor ., in GoFiles' order: the files the Go command may build, which
// gofloor reads for the tag sets, for the suppressions and for fix, whatever
// their constraints.
func (m *Module) BuildFiles() []string {
	var files []string
	for _, p := range m.GoFiles {
		if name := path.Base(p); !strings.HasPrefix(name, "_") && !strings.HasPrefix(name, ".") {
			files = append(files, p)
		}
	}
	return files
}

// Skip is a folder gofloor does not search, as the output lists it: Path from
// the root module's folder, whether it holds a go.mod (Module), and why it is
// not searched (Why), as a clause that follows "not checked; ".
type Skip struct {
	Path   string
	Module bool
	Why    string
}

// Repo is the modules to check, the root module first and then by Path, and
// the skipped folders to list, by Path.
type Repo struct {
	Modules []*Module
	Skipped []Skip
}

// Load finds the root module, the nearest folder at or above dir with a go.mod,
// and every module and skipped folder below it (5, rule 7). Errors: no go.mod
// at or above dir, or a folder gofloor searches that cannot be read. A skipped
// folder that cannot be read, or one inside it, is listed as a skip instead. A
// go.mod that cannot be parsed is not an error here; its module carries
// GoModErr.
func Load(dir string) (*Repo, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	root := abs
	for !holdsGoMod(root) {
		parent := filepath.Dir(root)
		if parent == root {
			return nil, fmt.Errorf("no go.mod in %s or any folder above it", abs)
		}
		root = parent
	}
	l := &loader{root: root, repo: &Repo{}}
	if err := l.walk(l.newModule("."), "."); err != nil {
		return nil, err
	}
	for _, m := range l.repo.Modules {
		slices.Sort(m.GoFiles)
	}
	slices.SortFunc(l.repo.Modules, func(a, b *Module) int {
		switch {
		case a.Path == b.Path:
			return 0
		case a.Path == ".":
			return -1
		case b.Path == ".":
			return 1
		}
		return strings.Compare(a.Path, b.Path)
	})
	slices.SortFunc(l.repo.Skipped, func(a, b Skip) int { return strings.Compare(a.Path, b.Path) })
	return l.repo, nil
}

// loader gathers one Load's modules and skipped folders. Folder paths in its
// methods are slash paths from root, "." for root itself.
type loader struct {
	root string
	repo *Repo
}

// host returns the folder at slash path rel from l.root.
func (l *loader) host(rel string) string {
	return filepath.Join(l.root, filepath.FromSlash(rel))
}

// newModule adds the module whose folder is at rel and reads its go.mod.
func (l *loader) newModule(rel string) *Module {
	m := &Module{Path: rel, Dir: l.host(rel)}
	gomod := filepath.Join(m.Dir, "go.mod")
	data, err := os.ReadFile(gomod)
	if err == nil {
		m.GoMod, err = ParseGoMod(data)
	}
	m.GoModErr = err
	l.repo.Modules = append(l.repo.Modules, m)
	return m
}

// walk searches the folder at rel, which belongs to module m.
func (l *loader) walk(m *Module, rel string) error {
	entries, err := os.ReadDir(l.host(rel))
	if err != nil {
		return err
	}
	for _, e := range entries {
		name, sub := e.Name(), path.Join(rel, e.Name())
		if !e.IsDir() {
			if isGoFile(l.host(sub), e) {
				m.GoFiles = append(m.GoFiles, fromModule(m, sub))
			}
			if rel == m.Path {
				m.HasGoSum = m.HasGoSum || name == "go.sum"
				m.HasFloorJSON = m.HasFloorJSON || name == "floor.json"
			}
			continue
		}
		if why := skipReason(m, sub, name); why != "" {
			l.skipped(sub, why)
			continue
		}
		next := m
		if holdsGoMod(l.host(sub)) {
			next = l.newModule(sub)
		}
		if err := l.walk(next, sub); err != nil {
			return err
		}
	}
	return nil
}

// fromModule returns the slash path rel, which is from the root module's
// folder, as a path from module m's folder.
func fromModule(m *Module, rel string) string {
	if m.Path == "." {
		return rel
	}
	return strings.TrimPrefix(rel, m.Path+"/")
}

// skipReason returns why the folder at rel, named name, inside module m is not
// searched, as Skip.Why gives it; "" when it is searched.
func skipReason(m *Module, rel, name string) string {
	switch {
	case name == "testdata":
		return "the folder is named testdata"
	case name == "vendor":
		return "the folder is named vendor"
	case strings.HasPrefix(name, "."):
		return "the folder's name begins with a dot"
	case strings.HasPrefix(name, "_"):
		return "the folder's name begins with an underscore"
	}
	if !ignored(m.GoMod.Ignore, fromModule(m, rel)) {
		return ""
	}
	if m.Path == "." {
		return "an ignore line in go.mod names it"
	}
	return "an ignore line in " + m.Path + "/go.mod names it"
}

// ignored reports whether an ignore line of patterns names the folder at the
// slash path dir from its module's folder, as the Go command's
// search.IgnorePatterns.ShouldIgnore (go1.27.3) judges it: a line "./x"
// names the folders whose path begins with x, a line "x" those whose path
// holds x as whole elements anywhere.
func ignored(patterns []string, dir string) bool {
	d := slashed(dir)
	for _, p := range patterns {
		if rest, relative := strings.CutPrefix(p, "./"); relative {
			if strings.HasPrefix(d, slashed(rest)) {
				return true
			}
		} else if strings.Contains(d, slashed(p)) {
			return true
		}
	}
	return false
}

// slashed returns p in slash form with a leading and a trailing slash, as the
// Go command's search.normalizePath does.
func slashed(p string) string {
	p = filepath.ToSlash(p)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	if !strings.HasSuffix(p, "/") {
		p += "/"
	}
	return p
}

// skipped records the folder at top, not searched for the reason why: each
// folder at or below it that holds a go.mod, each that cannot be read, and top
// itself when it holds no go.mod, its name is not testdata or vendor, and the
// part of its tree that could be read holds a .go file outside those module
// folders.
func (l *loader) skipped(top, why string) {
	name := path.Base(top)
	if l.skippedTree(top, top, why, false) && !holdsGoMod(l.host(top)) && name != "testdata" && name != "vendor" {
		l.skip(top, false, why)
	}
}

// skippedTree records rel, inside the skipped folder top, when it holds a
// go.mod or cannot be read, and then each such folder below it. It reports
// whether the part of rel's tree that could be read holds a .go file outside
// those module folders; false when rel cannot be read. inModule is true when
// rel lies inside one of the module folders.
func (l *loader) skippedTree(top, rel, why string, inModule bool) bool {
	reason := why
	if rel != top {
		reason = "it is inside " + top + ", which is not searched"
	}
	entries, err := os.ReadDir(l.host(rel))
	if err != nil {
		l.skip(rel, false, reason+", and it cannot be read")
		return false
	}
	if holdsGoMod(l.host(rel)) {
		inModule = true
		l.skip(rel, true, reason)
	}
	hasGo := false
	for _, e := range entries {
		sub := path.Join(rel, e.Name())
		if !e.IsDir() {
			hasGo = hasGo || (!inModule && isGoFile(l.host(sub), e))
			continue
		}
		hasGo = l.skippedTree(top, sub, why, inModule) || hasGo
	}
	return hasGo
}

// skip adds the folder at rel to the skipped folders.
func (l *loader) skip(rel string, module bool, why string) {
	l.repo.Skipped = append(l.repo.Skipped, Skip{Path: rel, Module: module, Why: why})
}

// holdsGoMod reports whether the folder dir holds a go.mod, as the Go command
// finds one: a file, or a symbolic link to a file, named go.mod.
func holdsGoMod(dir string) bool {
	fi, err := os.Stat(filepath.Join(dir, "go.mod"))
	return err == nil && !fi.IsDir()
}

// isGoFile reports whether the folder entry e, at the host path p, is a .go
// file. A symbolic link counts unless it leads to a folder, as go/build judges
// it.
func isGoFile(p string, e fs.DirEntry) bool {
	if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
		return false
	}
	if e.Type()&fs.ModeSymlink != 0 {
		if fi, err := os.Stat(p); err == nil && fi.IsDir() {
			return false
		}
	}
	return true
}
