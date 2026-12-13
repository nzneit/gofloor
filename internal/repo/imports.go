package repo

import (
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// InternalImports returns, for each module of r, by its Path, the sorted
// import paths of its own packages that are internal by isInternal, r's first
// module being the root, and that a Go file of another module of r imports; no
// entry for none. A path is the module's own when its module path is the
// longest of r's that the path is or begins with before "/". Reads each
// BuildFiles file's import block; one it cannot read or parse is skipped,
// which can only leave an importer out and so only add findings (V11).
func InternalImports(r *Repo) map[string][]string {
	root := ModulePath(r.Modules[0])
	found := map[*Module]map[string]bool{}
	for _, m := range r.Modules {
		for _, p := range m.BuildFiles() {
			for _, path := range importsOf(filepath.Join(m.Dir, filepath.FromSlash(p))) {
				owner := ownerOf(r, path)
				if owner == nil || owner.GoMod.Module == ModulePath(m) || !isInternal(path, owner.GoMod.Module, root) {
					continue
				}
				if found[owner] == nil {
					found[owner] = map[string]bool{}
				}
				found[owner][path] = true
			}
		}
	}
	var imported map[string][]string
	for owner, paths := range found {
		if imported == nil {
			imported = map[string][]string{}
		}
		imported[owner.Path] = slices.Sorted(maps.Keys(paths))
	}
	return imported
}

// ModulePath returns m's module path, empty when its go.mod could not be read.
func ModulePath(m *Module) string {
	if m.GoModErr != nil {
		return ""
	}
	return m.GoMod.Module
}

// ownerOf returns the module of r whose module path is the longest that path
// is or begins with before "/"; nil when none. A module whose go.mod could not
// be read owns nothing.
func ownerOf(r *Repo, path string) *Module {
	var owner *Module
	for _, m := range r.Modules {
		q := ModulePath(m)
		if q == "" || path != q && !strings.HasPrefix(path, q+"/") {
			continue
		}
		if owner == nil || len(q) > len(owner.GoMod.Module) {
			owner = m
		}
	}
	return owner
}

// isInternal reports whether path is internal by the test of the deadexport
// design's section 4.1: an element internal of it counts when the path before
// that element is root or module, or begins with one of them followed by "/";
// an empty root or module matches nothing. The program holds the same test
// (V27).
func isInternal(path, module, root string) bool {
	under := func(before, base string) bool {
		return base != "" && (before == base || strings.HasPrefix(before, base+"/"))
	}
	elements := strings.Split(path, "/")
	for i, e := range elements {
		if e != "internal" {
			continue
		}
		if before := strings.Join(elements[:i], "/"); under(before, root) || under(before, module) {
			return true
		}
	}
	return false
}

// importsOf returns the import paths of the Go file at host, unquoted. Nil
// when host is not a regular file (a named pipe would block the read, as
// readGoFiles knows), when it cannot be read, or when its import block does
// not parse, though the parser gives the imports before the error.
func importsOf(host string) []string {
	if fi, err := os.Stat(host); err != nil || !fi.Mode().IsRegular() {
		return nil
	}
	// With no source given, ParseFile reads the file, so a read that fails is
	// one of its errors.
	f, err := parser.ParseFile(token.NewFileSet(), host, nil, parser.ImportsOnly)
	if err != nil {
		return nil
	}
	paths := make([]string, 0, len(f.Imports))
	for _, im := range f.Imports {
		// The parser has scanned the literal, so it unquotes.
		p, _ := strconv.Unquote(im.Path.Value)
		paths = append(paths, p)
	}
	return paths
}
