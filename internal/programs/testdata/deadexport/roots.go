package main

import (
	"slices"

	"golang.org/x/tools/go/ssa"
)

// roots gives the roots of 4.2 for this tag set, each once: each main package's init
// and main, test mains included (items 1, 2), then apiRoots (items 3, 4), then
// linkRoots (item 5).
func (a *analysis) roots() []*ssa.Function {
	var roots []*ssa.Function
	seen := map[*ssa.Function]bool{}
	add := func(f *ssa.Function) {
		if f != nil && !seen[f] {
			seen[f] = true
			roots = append(roots, f)
		}
	}
	for _, p := range a.initial {
		if p.Name != "main" {
			continue
		}
		if sp := a.prog.Package(p.Types); sp != nil && sp.Func("main") != nil {
			add(sp.Func("init"))
			add(sp.Func("main"))
		}
	}
	for _, f := range slices.Concat(a.apiRoots(), a.linkRoots()) {
		add(f)
	}
	return roots
}
