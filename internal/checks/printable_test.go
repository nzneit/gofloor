package checks

import "testing"

// TestPrintable: the escapes are strconv's (plan-2-review-trials.md, trial 1, for the controls and
// for which runes strconv.IsPrint refuses; the rows of U+2028, U+202E, 0xff and U+00A0 tried by the
// reviser of this plan on go1.26.0 and go1.27.3, no report kept).
func TestPrintable(t *testing.T) {
	for in, want := range map[string]string{
		"MAL-2026-0000.json":  "MAL-2026-0000.json",
		`a "quoted" é`:        `a "quoted" é`,
		"a\nResult: PASS":     `a\nResult: PASS`,
		"\x1b[2J":             `\x1b[2J`,
		"tab\there":           `tab\there`,
		"\u0085":              `\u0085`,
		"\x7f":                `\x7f`,
		"a\u2028Result: PASS": `a\u2028Result: PASS`,
		"x\u202eSSAP":         `x\u202eSSAP`,
		"a\xffb":              `a\xffb`,
		"a\u00a0b":            `a\u00a0b`,
		`two \n characters`:   `two \n characters`, // ambiguous, not a forged line (P12)
	} {
		if got := printable(in); got != want {
			t.Errorf("printable(%q) = %q, want %q", in, got, want)
		}
	}
}
