package main

import (
	"fmt"
	"slices"

	"golang.org/x/tools/go/ssa"
)

// roots gives the roots of 4.2 for this tag set, each once: each main package's init
// and main, test mains included (items 1, 2), then apiRoots (items 3, 4), then
// linkRoots (item 5). It fails as apiRoots does, or if linkRoots panics.
func (a *analysis) roots() ([]*ssa.Function, error) {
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
	api, err := a.apiRoots()
	if err != nil {
		return nil, err
	}
	var links []*ssa.Function
	if err := guarded("rooting linkname and assembly targets", func() error {
		links = a.linkRoots()
		return nil
	}); err != nil {
		return nil, err
	}
	for _, f := range slices.Concat(api, links) {
		add(f)
	}
	return roots, nil
}

// built gives an error naming the first of roots that is not a built function, which
// rta.Analyze cannot take: a generic body, with type parameters and no type arguments, or
// an instance whose type arguments hold a type parameter. Generic code is rooted by its
// general instance (D16), so such a root is a fault of this program; rta.Analyze would
// panic on some of them, and miss what others reach.
func built(roots []*ssa.Function) error {
	for _, f := range roots {
		if f.TypeParams().Len() > 0 && len(f.TypeArgs()) == 0 {
			return fmt.Errorf("the root %s is a generic body, which rta.Analyze cannot take (V29)", f)
		}
		if slices.ContainsFunc(f.TypeArgs(), parameterized) {
			return fmt.Errorf("the root %s has a type argument that holds a type parameter, which rta.Analyze cannot take (V29)", f)
		}
	}
	return nil
}
