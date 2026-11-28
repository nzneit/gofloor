package suppress

import "strings"

// directive is what golangci-lint's filter reads from a suppression: whether it
// silences every rule, and else the names of the rules it silences, in lower
// case, in the comment's order, without the empty ones.
type directive struct {
	every bool
	names []string
}

// parseDirective tells whether golangci-lint's filter honours text, a comment
// as go/scanner gives it with its // or /*, as a suppression, and what it reads
// from it. An empty item of the list matches nothing, so it is left out (J6).
func parseDirective(text string) (directive, bool) {
	rest := strings.TrimLeft(text, "/ ")
	after, ok := strings.CutPrefix(rest, "nolint")
	if !ok || after != "" && after[0] != ' ' && after[0] != ':' {
		return directive{}, false
	}
	if strings.HasPrefix(rest, "nolint:all") || !strings.HasPrefix(rest, "nolint:") {
		return directive{every: true}, true
	}
	list, _, _ := strings.Cut(rest, "//")
	var d directive
	for item := range strings.SplitSeq(strings.TrimPrefix(list, "nolint:"), ",") {
		switch name := strings.ToLower(strings.TrimSpace(item)); name {
		case "all":
			return directive{every: true}, true
		case "":
		default:
			d.names = append(d.names, name)
		}
	}
	return d, true
}
