package checks

import (
	"fmt"
	"slices"

	"github.com/nzneit/gofloor/internal/ledger"
)

// All returns tidy, compromised, build, lint, deadexport, vulnerabilities, test and crap:
// the order of section 5, deadexport after lint (the deadexport design's D2)
// and crap after test (the crap design's 6.4).
func All() []Check {
	return []Check{Tidy, Compromised, Build, Lint, DeadExport, Vulnerabilities, Test, Crap}
}

// Enabled returns the checks of All with a row in l, in order; a check
// whose row is switched off does not run (9.3).
func Enabled(l *ledger.Ledger) []Check {
	return slices.DeleteFunc(All(), func(c Check) bool { return !l.HasCheck(c.Name) })
}

// Select returns the checks to run. All of enabled when names is empty,
// else each named check and, transitively, those in its After, in the order of
// enabled (4.2). Errors: a name not in All, `unknown check "<name>"`; a name in
// All but not in enabled, `check "<name>" is switched off in this ledger`.
func Select(enabled []Check, names []string) ([]Check, error) {
	if len(names) == 0 {
		return slices.Clone(enabled), nil
	}
	find := func(cs []Check, name string) (Check, bool) {
		i := slices.IndexFunc(cs, func(c Check) bool { return c.Name == name })
		if i < 0 {
			return Check{}, false
		}
		return cs[i], true
	}
	for _, n := range names {
		if _, ok := find(All(), n); !ok {
			return nil, fmt.Errorf("unknown check %q", n)
		}
		if _, ok := find(enabled, n); !ok {
			return nil, fmt.Errorf("check %q is switched off in this ledger", n)
		}
	}
	wanted := map[string]bool{}
	todo := slices.Clone(names)
	for len(todo) > 0 {
		n := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if wanted[n] {
			continue
		}
		wanted[n] = true
		c, _ := find(enabled, n)
		for _, a := range c.After {
			// A check of After that is not in enabled, switched off or not in
			// this version, is left out.
			if _, ok := find(enabled, a); ok {
				todo = append(todo, a)
			}
		}
	}
	return slices.DeleteFunc(slices.Clone(enabled), func(c Check) bool { return !wanted[c.Name] }), nil
}
