package main

import (
	"go/ast"
	"go/types"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
)

// candidate is a function that 4.1 judges: its SSA function, and its finding if no root
// reaches it.
type candidate struct {
	fn *ssa.Function
	finding
}

// candidates gives the functions 4.1 judges, each once by position: exported, of any receiver
// (D6), declared in a package of the module that isInternal finds internal or
// that is named main, and not named by -api; outside testdata and generated
// files; and not a function that go test runs by its name.
func (a *analysis) candidates() []candidate {
	var cands []candidate
	seen := map[position]bool{}
	packages.Visit(a.initial, nil, func(p *packages.Package) {
		if p.Module == nil || p.Module.Path != a.module ||
			!isInternal(p.PkgPath, a.module, a.root) && p.Name != "main" || a.api[p.PkgPath] {
			return
		}
		for _, file := range p.Syntax {
			name := p.Fset.File(file.Pos()).Name()
			// From the module's folder, so that a repository below a folder named
			// testdata is still judged; in slashes, so that it holds on Windows. A
			// file that Rel places outside, such as the test main that go test
			// writes in the build cache, is kept: it declares no exported function.
			rel, err := filepath.Rel(p.Module.Dir, name)
			if ast.IsGenerated(file) || err == nil && slices.Contains(strings.Split(filepath.ToSlash(rel), "/"), "testdata") {
				continue
			}
			test := strings.HasSuffix(name, "_test.go")
			for _, decl := range file.Decls {
				fd, ok := decl.(*ast.FuncDecl)
				if !ok || !fd.Name.IsExported() || test && fd.Recv == nil && runByGoTest(fd.Name.Name) {
					continue
				}
				f, ok := p.TypesInfo.Defs[fd.Name].(*types.Func)
				if at := a.at(fd.Name.Pos()); ok && !seen[at] {
					seen[at] = true
					cands = append(cands, candidate{fn: a.prog.FuncValue(f), finding: finding{position: at, Name: funcName(f)}})
				}
			}
		}
	})
	return cands
}

// runByGoTest reports whether go test runs a function of a test
// file named name by that name: TestMain, or Test, Benchmark, Fuzz or Example alone or followed by a
// rune that is not a lower-case letter (4.1).
func runByGoTest(name string) bool {
	for _, prefix := range []string{"Test", "Benchmark", "Fuzz", "Example"} {
		if rest, ok := strings.CutPrefix(name, prefix); ok {
			r, _ := utf8.DecodeRuneInString(rest)
			// TestMain is one of them: M is not a lower-case letter.
			return rest == "" || !unicode.IsLower(r)
		}
	}
	return false
}

// funcName gives the name a finding prints: f's name, or
// Type.Method for a method, without * or type parameters (V14).
func funcName(f *types.Func) string {
	recv := f.Signature().Recv()
	if recv == nil {
		return f.Name()
	}
	t := recv.Type()
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	if n, ok := types.Unalias(t).(*types.Named); ok {
		return n.Obj().Name() + "." + f.Name()
	}
	return f.Name()
}

// isInternal reports whether path is internal by section 4.1's test: an element internal
// of it counts when the path before that element is root or module, or begins
// with one of them followed by "/"; an empty root or module matches nothing.
// gofloor's scan of import blocks holds the same test (V27).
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
