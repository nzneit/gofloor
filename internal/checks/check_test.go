package checks

import "testing"

func TestOutcomeWords(t *testing.T) {
	words := map[Outcome]string{OK: "ok", Fail: "FAIL", Gap: "gap", NotRun: "not run", Error: "error", Unverified: "unverified"}
	for o, w := range words {
		if o.String() != w {
			t.Errorf("%d.String() = %q, want %q", o, o.String(), w)
		}
	}
}
