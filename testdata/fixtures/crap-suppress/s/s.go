// Package s holds suppressions of crap, two of which can suppress nothing.
package s

// Limit is the last limit a function here steps past.
const Limit = 4 //nolint:crap

// Silenced steps n down once for each limit it passes.
func Silenced(n int) int { //nolint:crap // run by hand against a cluster
	if n > 1 {
		n--
	}
	if n > 2 {
		n--
	}
	if n > 3 {
		n--
	}
	if n > 4 {
		n--
	}
	return n
}

// Tested steps n down once for each limit it passes.
func Tested(n int) int { //nolint:crap // a test runs it, so this suppresses nothing
	if n > 1 {
		n--
	}
	if n > 2 {
		n--
	}
	if n > 3 {
		n--
	}
	if n > 4 {
		n--
	}
	return n
}

// Four steps n down once for each limit it passes.
func Four(n int) int { //nolint:crap // four branches are never refused
	if n > 1 {
		n--
	}
	if n > 2 {
		n--
	}
	if n > 3 {
		n--
	}
	return n
}

// NoReason steps n down once for each limit it passes.
func NoReason(n int) int { //nolint:crap
	if n > 1 {
		n--
	}
	if n > 2 {
		n--
	}
	if n > 3 {
		n--
	}
	if n > 4 {
		n--
	}
	return n
}
