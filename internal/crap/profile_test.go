package crap

import (
	"reflect"
	"strings"
	"testing"
)

// TestAProfileNameWithSpacesAndColons: a line is read from its end (trial 36).
func TestAProfileNameWithSpacesAndColons(t *testing.T) {
	name, b, ok := parseBlockLine("example.com/tj/p/a:1.2,3.4 5 6.go:4.2,4.11 1 1")
	want := block{from: position{4, 2}, to: position{4, 11}, stmts: 1, ran: true}
	if !ok || name != "example.com/tj/p/a:1.2,3.4 5 6.go" || b != want {
		t.Errorf("parseBlockLine = %q, %+v, %v", name, b, ok)
	}
	if _, b, ok := parseBlockLine("example.com/p/a.go:1.2,1.5 3 18446744073709551616"); !ok || !b.ran {
		t.Errorf("a count beyond 64 bits: %+v, %v", b, ok)
	}
}

// TestACountOfZeros: a count of 000 is read as a block that did not run.
func TestACountOfZeros(t *testing.T) {
	if name, b, ok := parseBlockLine("a.go:1.2,3.4 1 000"); !ok || name != "a.go" || b.ran || b.stmts != 1 {
		t.Errorf("parseBlockLine = %q, %+v, %v", name, b, ok)
	}
}

// TestABlockOverManyLines: lines merge by name and span; a block ran when any line says so (trial 2).
func TestABlockOverManyLines(t *testing.T) {
	p, err := readProfile(strings.NewReader("mode: set\nexample.com/p/a.go:3.10,5.2 2 0\nexample.com/p/a.go:6.2,6.9 1 0\n" +
		"example.com/p/a.go:3.10,5.2 2 1\nexample.com/p/a.go:6.2,6.9 1 0\nexample.com/p/a.go:3.10,5.2 2 0\n"))
	want := profile{"example.com/p/a.go": {
		{from: position{3, 10}, to: position{5, 2}, stmts: 2, ran: true},
		{from: position{6, 2}, to: position{6, 9}, stmts: 1, ran: false},
	}}
	if err != nil || !reflect.DeepEqual(p, want) {
		t.Errorf("readProfile = %+v, %v", p, err)
	}
}

// TestAProfileWithItsModeLineAlone: what Go writes when no test binary wrote coverage (trials 9, 43).
func TestAProfileWithItsModeLineAlone(t *testing.T) {
	if p, err := readProfile(strings.NewReader("mode: set\n")); err != nil || len(p) != 0 {
		t.Errorf("readProfile = %+v, %v", p, err)
	}
}

// TestAProfileWithoutItsModeLine: V18.
func TestAProfileWithoutItsModeLine(t *testing.T) {
	for in, want := range map[string]string{
		"": "line 1: a profile's first line must be its mode line",
		"example.com/p/a.go:4.2,4.11 1 0\nmode: set\n": "line 1: a profile's first line must be its mode line",
		"mode: set\nmode: set\n":                       "line 2: not a block of the profile",
	} {
		if _, err := readProfile(strings.NewReader(in)); err == nil || err.Error() != want {
			t.Errorf("readProfile(%q): %v, want %q", in, err, want)
		}
	}
}

// TestAProfileLineThatIsNoBlock: error 1 of 6.2, with the line's number.
func TestAProfileLineThatIsNoBlock(t *testing.T) {
	for _, line := range []string{
		"example.com/p/a.go:4.2,4.11 1", "example.com/p/a.go 1 1", "x",
		"a.go:1.x,3.4 1 1", "a.go:1.2,3.4 -1 1", "a.go:1.2,3.4 99999999999999999999 1", // decimal refuses each
	} {
		_, err := readProfile(strings.NewReader("mode: set\n" + line + "\n"))
		if want := "line 2: not a block of the profile"; err == nil || err.Error() != want {
			t.Errorf("readProfile with %q: %v, want %q", line, err, want)
		}
	}
}

// TestOneBlockWithTwoNumbersOfStatements: error 2 of 6.2.
func TestOneBlockWithTwoNumbersOfStatements(t *testing.T) {
	_, err := readProfile(strings.NewReader("mode: set\nexample.com/p/a.go:4.2,4.11 1 0\nexample.com/p/a.go:4.2,4.11 2 0\n"))
	want := "line 3: the block example.com/p/a.go:4.2,4.11 has 2 statements here and 1 on line 2"
	if err == nil || err.Error() != want {
		t.Errorf("readProfile: %v, want %q", err, want)
	}
}
