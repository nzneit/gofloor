package osv

import (
	"cmp"
	"strings"
)

// version is a SemVer 2.0.0 version, its build metadata dropped, since
// precedence ignores it: the three numbers of its core as decimal text, and its
// prerelease identifiers, nil for a release.
type version struct {
	core [3]string
	pre  []string
}

// parseVersion reads s as a SemVer 2.0.0 version with no "v" in front, by the
// grammar of semver.org; false for any other string, the oracle's shorthands
// such as "1.2" included.
func parseVersion(s string) (version, bool) {
	s, build, hasBuild := strings.Cut(s, "+")
	if hasBuild && !identifiers(build, false) {
		return version{}, false
	}
	core, pre, hasPre := strings.Cut(s, "-")
	if hasPre && !identifiers(pre, true) {
		return version{}, false
	}
	nums := strings.Split(core, ".")
	if len(nums) != 3 {
		return version{}, false
	}
	var v version
	for i, n := range nums {
		if !numeric(n) || len(n) > 1 && n[0] == '0' {
			return version{}, false
		}
		v.core[i] = n
	}
	if hasPre {
		v.pre = strings.Split(pre, ".")
	}
	return v, true
}

// identifiers reports whether s is dot-separated non-empty identifiers of
// [0-9A-Za-z-]; for a prerelease, a numeric identifier also has no leading
// zero.
func identifiers(s string, prerelease bool) bool {
	for _, id := range strings.Split(s, ".") {
		if id == "" {
			return false
		}
		for i := 0; i < len(id); i++ {
			c := id[i]
			if !('0' <= c && c <= '9' || 'A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' || c == '-') {
				return false
			}
		}
		if prerelease && len(id) > 1 && id[0] == '0' && numeric(id) {
			return false
		}
	}
	return true
}

// numeric reports whether s is one or more of the bytes 0 to 9.
func numeric(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// compareVersions returns -1, 0 or +1 as a sorts before, with or after b by
// SemVer 2.0.0 precedence (semver.org, item 11): numbers of any length, a
// release after its prereleases.
func compareVersions(a, b version) int {
	for i := range a.core {
		if c := compareNumbers(a.core[i], b.core[i]); c != 0 {
			return c
		}
	}
	switch {
	case a.pre == nil && b.pre == nil:
		return 0
	case a.pre == nil:
		return 1
	case b.pre == nil:
		return -1
	}
	for i := 0; i < len(a.pre) && i < len(b.pre); i++ {
		x, y := a.pre[i], b.pre[i]
		var c int
		switch nx, ny := numeric(x), numeric(y); {
		case nx && ny:
			c = compareNumbers(x, y)
		case nx:
			c = -1
		case ny:
			c = 1
		default:
			c = strings.Compare(x, y)
		}
		if c != 0 {
			return c
		}
	}
	return cmp.Compare(len(a.pre), len(b.pre))
}

// compareNumbers orders two decimal numbers without leading zeros, of any
// length: the shorter is smaller, and of equal lengths the bytes decide.
func compareNumbers(a, b string) int {
	if c := cmp.Compare(len(a), len(b)); c != 0 {
		return c
	}
	return strings.Compare(a, b)
}

// ValidVersion reports whether v, a version as go.mod writes it, is "v"
// followed by SemVer 2.0.0, the form every requirement that go mod edit -json
// gives has (P16).
func ValidVersion(v string) bool {
	rest, ok := strings.CutPrefix(v, "v")
	if !ok {
		return false
	}
	_, ok = parseVersion(rest)
	return ok
}
