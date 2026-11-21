package checks

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Printable returns s with each rune that strconv.IsPrint calls not printable
// written as Go writes it inside a quoted string, and each byte that is not
// valid UTF-8 as \xNN (P12); a quote and a backslash are copied as they
// are. Text with none of these prints unchanged.
func Printable(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && size == 1:
			fmt.Fprintf(&b, `\x%02x`, s[i])
		case !strconv.IsPrint(r):
			q := strconv.QuoteRune(r)
			b.WriteString(q[1 : len(q)-1])
		default:
			b.WriteString(s[i : i+size])
		}
		i += size
	}
	return b.String()
}

// GoCommandText is text made of a first line and lines indented by two spaces,
// as the output may print it: in each indented line every leading tab after
// the two spaces is written as two spaces, as report writes a finding's
// message lines, and every line then goes through Printable. The indented
// lines are what a command printed, as for go mod edit (X14) and the fetch,
// or an error that names a path, as for the fetch (X18); a line that a line
// break in such a path starts is not indented, and goes through Printable all
// the same.
func GoCommandText(text []string) []string {
	out := make([]string, len(text))
	for i, line := range text {
		if printed, ok := strings.CutPrefix(line, "  "); ok {
			rest := strings.TrimLeft(printed, "\t")
			line = "  " + strings.Repeat("  ", len(printed)-len(rest)) + rest
		}
		out[i] = Printable(line)
	}
	return out
}
