package suppress

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/ledger"
)

// floor is a ledger whose lint rows are rules, with the silencers the embedded rows carry:
// unused, nilerr, exhaustive, makezero, bodyclose and unparam.
func floor(rules ...string) *ledger.Ledger {
	silencers := map[string][]string{
		"unparam":    {`Code generated|DO NOT EDIT`},
		"unused":     {`^//lint:(ignore|file-ignore) ([^ ]*,)?U1000(,[^ ]*)?( |$)`},
		"nilerr":     {`^//[\s\v\x{85}\p{Z}]*lint:ignore ([^ ]*,)?nilerr(,[^ ]*)? .*[^\s\v\x{85}\p{Z}]`},
		"exhaustive": {`^//exhaustive:ignore[\s\v\x{85}\p{Z}]*$`},
		"makezero":   {`^(//|/\*)\s*nozero\b`},
		"bodyclose":  {`^//[\s\v\x{85}\p{Z}]*bodyclose:handled[\s\v\x{85}\p{Z}]*$`},
	}
	l := &ledger.Ledger{}
	for _, r := range rules {
		l.Rows = append(l.Rows, ledger.Row{Rule: r, Check: "lint", Tool: "golangci-lint", Silencers: silencers[r]})
	}
	return l
}

// TestTheEmbeddedSilencers: the patterns the judge's tests use are those of the embedded rows, and
// every embedded row that has silencers is among the rows the tests use.
func TestTheEmbeddedSilencers(t *testing.T) {
	l := ledger.Embedded()
	test := floor("exhaustive", "nilerr", "bodyclose", "makezero", "unused", "unparam")
	for _, r := range test.Rows {
		row, ok := l.Row(r.Rule)
		if !ok || !slices.Equal(row.Silencers, r.Silencers) {
			t.Errorf("row %s: embedded %q, the tests' %q", r.Rule, row.Silencers, r.Silencers)
		}
	}
	for _, row := range l.Rows {
		if _, ok := test.Row(row.Rule); len(row.Silencers) > 0 && !ok {
			t.Errorf("row %s: embedded %q, and the tests' list leaves the row out", row.Rule, row.Silencers)
		}
	}
}

// findingOn gives the one finding of a file whose line 6 is "\tos.Remove(\"x\") " followed by form,
// or nil when there is none.
func findingOn(t *testing.T, l *ledger.Ledger, form string) *Finding {
	t.Helper()
	m := load(t, map[string]string{"f.go": "package p\n\nimport \"os\"\n\nfunc F() {\n\tos.Remove(\"x\") " + form + "\n}\n"})
	res, err := Scan(m, l)
	if err != nil {
		t.Fatal(err)
	}
	switch len(res.Findings) {
	case 0:
		return nil
	case 1:
		return &res.Findings[0]
	}
	t.Fatalf("%q gave %d findings: %+v", form, len(res.Findings), res.Findings)
	return nil
}

// TestTheOneForm takes each form of a suppression, as a trailing comment (W10).
func TestTheOneForm(t *testing.T) {
	l := floor("errcheck", "unused", "gofumpt", "goimports", "nolintlint")
	tests := []struct {
		form  string
		fault Fault // 0: no finding
		name  string
	}{
		{"//nolint:errcheck // reason", 0, ""},
		{"//nolint:errcheck", NoReason, ""},
		{"//nolint:errcheck //", NoReason, ""},
		{"//nolint:errcheck //   ", NoReason, ""},
		{"//nolint:errcheck//reason", NoReason, ""},
		{"//nolint", Every, ""},
		{"//nolint // reason", Every, ""},
		{"//nolint:all // reason", Every, ""},
		{"// nolint:errcheck // reason", Space, ""},
		{"//nolint: errcheck // reason", Names, ""},
		{"//nolint:errcheck,unused // reason", 0, ""},
		{"//nolint:errcheck, unused // reason", Names, ""},
		{"//NOLINT:errcheck // reason", 0, ""}, // not a suppression at all
		{"//nolint:ERRCHECK // reason", Names, ""},
		{"/* nolint:errcheck */", 0, ""},
		{"//\tnolint:errcheck // reason", 0, ""}, // not a suppression: the filter keeps a tab
		{"///nolint:errcheck // reason", Slashes, ""},
		{"//nolint:errcheck reason", Names, ""},
		{"//nolint errcheck // reason", Every, ""},
		{"//nolint:errcheck,all // reason", Every, ""},
		{"//nolint:allfoo // reason", Every, ""},
		{"//nolint:errcheck,nolintlint", NamesNolintlint, ""},
		{"//nolint:errcheck, // reason", Names, ""},
		{"//  nolint:errcheck // reason", Space, ""},
		{"//nolint:errcheck /* reason */", Names, ""},
		{"//nolint: all // reason", Every, ""},
		{"//nolint:errcheck\t// reason", Names, ""},
		{"///nolint", Slashes, ""},
		{"//// nolint:all", Slashes, ""},
		{"//nolint:errcheck // reason //nolint:unused", 0, ""},
		{"//nolint:errcheck:unused // reason", Names, ""},
		{"//nolint:Errcheck // reason", Names, ""},
		{"//nolint:gofumpt,goimports // reason", 0, ""},
		{"//nolint:errcheck,errcheck // reason", 0, ""},
		{"//nolint:", Names, ""},
		{"//nolint:govet // reason", NotARule, "govet"},
		{"//nolint:errcheck,gosec // reason", NotARule, "gosec"},
		{"//nolint:errchek // reason", NotARule, "errchek"},
		{"//nolint:typecheck // reason", NotARule, "typecheck"},
		{"//nolint:errcheck // \u200b", NoReason, ""}, // written from a script: see "Escapes"
	}
	for _, tt := range tests {
		f := findingOn(t, l, tt.form)
		switch {
		case tt.fault == 0 && f != nil:
			t.Errorf("%q: finding %+v, want none", tt.form, *f)
		case tt.fault != 0 && (f == nil || f.Fault != tt.fault || f.Name != tt.name || f.Line != 6 || f.Col != 17 || f.Text != tt.form):
			t.Errorf("%q: finding %+v, want fault %d, name %q at 6:17", tt.form, f, tt.fault, tt.name)
		}
	}
}

// TestAWholeLineAndASignature: a suppression on a line of its own is a finding (W11); one at the
// end of a function's first line is a trailing comment and in the one form (7, rule 6).
// The function is named GG so that the suppression begins in column 13, where no node of the next
// line starts (NextLine; the literal "y" is in column 12).
func TestAWholeLineAndASignature(t *testing.T) {
	m := load(t, map[string]string{"f.go": "package p\n\nimport \"os\"\n\nfunc F() {\n\t//nolint:errcheck // reason\n\tos.Remove(\"x\")\n}\n\nfunc GG() { //nolint:errcheck // reason\n\tos.Remove(\"y\")\n}\n"})
	res, err := Scan(m, floor("errcheck", "nolintlint"))
	if err != nil || len(res.Findings) != 1 || res.Findings[0].Fault != OwnLine || res.Findings[0].Line != 6 || res.Findings[0].Col != 2 {
		t.Fatalf("findings %+v, %v", res.Findings, err)
	}
	if res.Counts["errcheck"] != 2 {
		t.Errorf("Counts = %v", res.Counts)
	}
}

// TestOnlyACommentBeforeASuppression: a comment before a suppression on its line is no code,
// wherever that comment begins, so the suppression is OwnLine (W11). The last two are the shapes
// after a closing and after an opening parenthesis (tried on go1.26.0 and go1.27.3). The three
// positions are the ones a program gives that reads these sources with Go's parser and scanner
// (tried on go1.27.3).
func TestOnlyACommentBeforeASuppression(t *testing.T) {
	tests := []struct {
		file      string
		line, col int
	}{
		{"package p\n\nimport \"os\"\n\nfunc F() {\n\t/* a */ //nolint:errcheck // reason\n\tos.Remove(\"x\")\n}\n", 6, 10},
		{"package p\n\nimport \"os\"\n\nfunc F() {\n\tos.Remove(\"x\") /* a\n\t*/ //nolint:errcheck // reason\n}\n", 7, 5},
		{"package p\n\nimport \"os\"\n\nfunc F() {\n\tos.Remove( /* a\n\t */ //nolint:errcheck // reason\n\t\t\"x\")\n}\n", 7, 6},
	}
	for _, tt := range tests {
		res, err := Scan(load(t, map[string]string{"f.go": tt.file}), floor("errcheck", "nolintlint"))
		if err != nil || len(res.Findings) != 1 || res.Findings[0].Fault != OwnLine || res.Findings[0].Line != tt.line || res.Findings[0].Col != tt.col {
			t.Errorf("%q: findings %+v, %v; want OwnLine at %d:%d", tt.file, res.Findings, err, tt.line, tt.col)
		}
	}
}

// TestARuleThatIsSwitchedOff: a name of a row that this ledger switched off is not a rule of this
// floor (W10).
func TestARuleThatIsSwitchedOff(t *testing.T) {
	if f := findingOn(t, floor("errcheck", "unused", "nolintlint").Without("unused"), "//nolint:unused // reason"); f == nil || f.Fault != NotARule || f.Name != "unused" {
		t.Fatalf("finding %+v", f)
	}
}

// TestOtherCommentsThatSilenceARule takes the comments that silence a rule (W15), and the forms
// with U+00A0 or a vertical tab that the linters honour (tried on go1.26.0 and go1.27.3). The rows
// with the escape of U+00A0 are written from a script and their bytes checked, as "Escapes" says.
func TestOtherCommentsThatSilenceARule(t *testing.T) {
	all := floor("errcheck", "unused", "nilerr", "exhaustive", "makezero", "bodyclose", "unparam", "nolintlint")
	tests := []struct {
		file  string
		fault Fault
		name  string
		line  int
	}{
		{"package p\n\n//lint:ignore U1000 kept for a later release\nfunc unusedA() {}\n", Silencer, "unused", 3},
		{"package p\n\n//lint:file-ignore U1000 helpers\n", Silencer, "unused", 3},
		{"package p\n\nfunc F() error {\n\t//lint:ignore nilerr the caller retries\n\treturn nil\n}\n", Silencer, "nilerr", 4},
		{"package p\n\nfunc F(e int) {\n\t//exhaustive:ignore\n\tswitch e {\n\t}\n}\n", Silencer, "exhaustive", 4},
		{"package p\n\nfunc F(s []int) []int {\n\treturn append(s, 1) // nozero\n}\n", Silencer, "makezero", 4},
		{"package p\n\nfunc F(s []int) []int {\n\treturn append(s, 1) //nozero\n}\n", Silencer, "makezero", 4},
		{"package p\n\nimport \"net/http\"\n\n//bodyclose:handled\nfunc Fetch() *http.Response { return nil }\n", Silencer, "bodyclose", 5},
		{"package p\n\nfunc F() error {\n\t//\u00a0lint:ignore nilerr the caller retries\n\treturn nil\n}\n", Silencer, "nilerr", 4},
		{"package p\n\nfunc F() error {\n\t//\vlint:ignore nilerr the caller retries\n\treturn nil\n}\n", Silencer, "nilerr", 4},
		{"package p\n\nimport \"net/http\"\n\n// \u00a0bodyclose:handled\nfunc Fetch() *http.Response { return nil }\n", Silencer, "bodyclose", 5},
		{"package p\n\nfunc F() {\n//line /nowhere/hidden.txt:1\n}\n", LineDirective, "", 4},
		{"package p\n\nvar x = 1 /*line x.go:1*/\n", LineDirective, "", 3},
		{"package p\n\nvar s = `\n// Code generated by x. DO NOT EDIT.\n`\n", GeneratedLine, "", 4},
		{"package p\n\n// Created by cgo - DO NOT EDIT\nvar x = 1\n", GeneratedLine, "", 3},
		// unparam skips a whole file whose first comment holds either phrase anywhere.
		{"// Package p says hello. DO NOT EDIT the greeting without asking.\npackage p\n", Silencer, "unparam", 1},
		{"// Code generated by hand. DO NOT EDIT\npackage p\n", Silencer, "unparam", 1},
		{"package p\n\n/* Code generated by x */\nvar x = 1\n", Silencer, "unparam", 3},
		{"package p\n\n// Code generated by x. DO NOT EDIT.\nvar x = 1\n", GeneratedLine, "", 3},
		// The scanner strips every carriage return from a comment, while a line keeps all but one
		// final one: the line decides whether it is a generated-code line.
		{"package p\n\n// Code generated\r by x. DO NOT EDIT.\nvar x = 1\n", Silencer, "unparam", 3},
		{"package p\n\n// Code generated by x. DO NOT EDIT.\r\r\nvar x = 1\n", Silencer, "unparam", 3},
		{"package p\n\n// Code generated by x. DO NOT EDIT.\r\nvar x = 1\n", GeneratedLine, "", 3},
		// A carriage return is part of a line end only where a line break follows it: a generated
		// line at the very end, with a lone carriage return and no line break, is none.
		{"package p\n\nvar x = 1\n\n// Code generated by x. DO NOT EDIT.\r", Silencer, "unparam", 5},
	}
	for _, tt := range tests {
		res, err := Scan(load(t, map[string]string{"f.go": tt.file}), all)
		if err != nil || len(res.Findings) != 1 || res.Findings[0].Fault != tt.fault || res.Findings[0].Name != tt.name || res.Findings[0].Line != tt.line {
			t.Errorf("%q: findings %+v, %v; want fault %d, name %q, line %d", tt.file, res.Findings, err, tt.fault, tt.name, tt.line)
		}
	}
	// A pattern of a row that is switched off is not used (W15).
	res, err := Scan(load(t, map[string]string{"f.go": tests[4].file}), all.Without("makezero"))
	if err != nil || len(res.Findings) != 0 {
		t.Errorf("without makezero: findings %+v, %v", res.Findings, err)
	}
	// unparam's test is case-sensitive, and so is its pattern.
	res, err = Scan(load(t, map[string]string{"f.go": "package p\n\n// do not edit this by hand\nvar x = 1\n"}), all)
	if err != nil || len(res.Findings) != 0 {
		t.Errorf("do not edit in lower case: findings %+v, %v", res.Findings, err)
	}
	res, err = Scan(load(t, map[string]string{"f.go": "// Package p says hello. DO NOT EDIT the greeting without asking.\npackage p\n"}), all.Without("unparam"))
	if err != nil || len(res.Findings) != 0 {
		t.Errorf("without unparam: findings %+v, %v", res.Findings, err)
	}
}

// TestPositionsAreTheFilesOwn: a //line comment moves no position of the scan.
func TestPositionsAreTheFilesOwn(t *testing.T) {
	m := load(t, map[string]string{"p.go": "package p\n\nimport \"os\"\n\nfunc F() {\n//line other.go:100\n\tos.Remove(\"x\") //nolint:errcheck\n}\n"})
	res, err := Scan(m, floor("errcheck", "nolintlint"))
	if err != nil || len(res.Findings) != 2 {
		t.Fatalf("findings %+v, %v", res.Findings, err)
	}
	want := []Finding{
		{File: filepath.Join(m.Dir, "p.go"), Line: 6, Col: 1, Fault: LineDirective, Text: "//line other.go:100"},
		{File: filepath.Join(m.Dir, "p.go"), Line: 7, Col: 17, Fault: NoReason, Text: "//nolint:errcheck"},
	}
	if !slices.Equal(res.Findings, want) {
		t.Errorf("findings %+v, want %+v", res.Findings, want)
	}
}

// TestASilencerThatIsNotARegularExpression: a ledger built by hand with a pattern that does not
// compile makes Scan return the error (J35).
func TestASilencerThatIsNotARegularExpression(t *testing.T) {
	l := floor("errcheck", "nolintlint")
	l.Rows[0].Silencers = []string{"^//(x"}
	_, err := Scan(load(t, map[string]string{"f.go": "package p\n"}), l)
	if err == nil || !strings.HasPrefix(err.Error(), "row errcheck: silencer ^//(x is not a regular expression: ") {
		t.Fatalf("err %v", err)
	}
}

// TestNoJudgementWithoutTheRowNolintlint: with the row switched off nothing is reported, and the
// count stands (W15, W16).
func TestNoJudgementWithoutTheRowNolintlint(t *testing.T) {
	m := load(t, map[string]string{"f.go": "package p\n\nimport \"os\"\n\nfunc F() {\n\tos.Remove(\"x\") ///nolint\n}\n//line x.go:1\n"})
	res, err := Scan(m, floor("errcheck"))
	if err != nil || len(res.Findings) != 0 || res.Counts["all"] != 1 {
		t.Fatalf("%+v, %v", res, err)
	}
}

// TestAGeneratedFileIsNeitherJudgedNorCounted is Review Focus 1: golangci-lint leaves a generated
// file out, so a //nolint in it with no reason is not a finding and not counted (W14, W16).
func TestAGeneratedFileIsNeitherJudgedNorCounted(t *testing.T) {
	m := load(t, map[string]string{"api.pb.go": "// Code generated by protoc-gen-go. DO NOT EDIT.\n\npackage p\n\nimport \"os\"\n\nfunc F() {\n\tos.Remove(\"x\") //nolint\n}\n"})
	res, err := Scan(m, floor("errcheck", "nolintlint"))
	if err != nil || len(res.Findings) != 0 || len(res.Counts) != 0 || !slices.Equal(res.Generated, []string{"api.pb.go"}) {
		t.Fatalf("%+v, %v", res, err)
	}
}

// TestASuppressionThatReachesTheNextLine: a suppression that golangci-lint would also apply to a
// node of the next line, which starts in the column where the suppression's comment group begins,
// is NextLine (W34). The controls (fields.go 9 and 19, stmt.go 13, twocomments.go 13
// and 19) and gap.go give none.
func TestASuppressionThatReachesTheNextLine(t *testing.T) {
	files := map[string]string{}
	for _, name := range []string{"reach/fields.go", "reach/stmt.go", "reach2/gap.go", "reach2/twocomments.go"} {
		b, err := os.ReadFile(filepath.Join("testdata", filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		files[name] = string(b)
	}
	m := load(t, files)
	res, err := Scan(m, floor("errcheck", "unused", "nolintlint"))
	if err != nil {
		t.Fatal(err)
	}
	type at struct {
		file      string
		line, col int
		fault     Fault
	}
	var got []at
	for _, f := range res.Findings {
		rel, err := filepath.Rel(m.Dir, f.File)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, at{filepath.ToSlash(rel), f.Line, f.Col, f.Fault})
	}
	want := []at{
		{"reach/fields.go", 4, 9, NextLine},
		{"reach/fields.go", 14, 9, NextLine},
		{"reach/stmt.go", 7, 17, NextLine},
		{"reach2/twocomments.go", 7, 25, NextLine},
	}
	if !slices.Equal(got, want) {
		t.Errorf("findings %+v, want %+v", got, want)
	}
}

// TestAFileThatDoesNotParseIsStillRead: a file whose package clause does not parse, and one with a
// character Go's scanner refuses after its clause, are still read: each suppression is counted, and
// with the row nolintlint it is judged.
func TestAFileThatDoesNotParseIsStillRead(t *testing.T) {
	m := load(t, map[string]string{
		"a.go": "package\n\n//nolint:errcheck // reason\n",
		"b.go": "package p\n\nvar X = 1 @\n\n//nolint:errcheck // reason\n",
	})
	res, err := Scan(m, floor("errcheck"))
	if err != nil || !maps.Equal(res.Counts, map[string]int{"errcheck": 2}) || len(res.Findings) != 0 {
		t.Fatalf("without nolintlint: %+v, %v", res, err)
	}
	res, err = Scan(m, floor("errcheck", "nolintlint"))
	if err != nil {
		t.Fatal(err)
	}
	want := []Finding{
		{File: filepath.Join(m.Dir, "a.go"), Line: 3, Col: 1, Fault: OwnLine, Text: "//nolint:errcheck // reason"},
		{File: filepath.Join(m.Dir, "b.go"), Line: 5, Col: 1, Fault: OwnLine, Text: "//nolint:errcheck // reason"},
	}
	if !maps.Equal(res.Counts, map[string]int{"errcheck": 2}) || !slices.Equal(res.Findings, want) {
		t.Errorf("Counts = %v, findings %+v, want %+v", res.Counts, res.Findings, want)
	}
}

// TestAGeneratedFileThatDoesNotParseAfterItsClause: the generated rule reads the package clause
// only, so a generated file with a syntax error after its clause is still generated, neither
// counted nor judged, though the full parse of the file fails.
func TestAGeneratedFileThatDoesNotParseAfterItsClause(t *testing.T) {
	m := load(t, map[string]string{"g.go": "// Code generated by x. DO NOT EDIT.\n\npackage p\n\nfunc { //nolint\n"})
	res, err := Scan(m, floor("errcheck", "nolintlint"))
	if err != nil || len(res.Findings) != 0 || len(res.Counts) != 0 || !slices.Equal(res.Generated, []string{"g.go"}) {
		t.Fatalf("%+v, %v", res, err)
	}
}

// TestSuppressionsAtALineEndAndGeneratedLines takes what a suppression at the end of its line
// meets: the reason's " // " must follow the names at once, so two spaces before it give NoReason;
// a file that does not parse gives no NextLine, since no partial tree is used; a raw string's last
// line counts as code, so the suppression that follows it on that line is no OwnLine; and a
// generated line at column 1 gets its own finding alone, though a silencer matches its comment
// (7, rule 6; W15).
func TestSuppressionsAtALineEndAndGeneratedLines(t *testing.T) {
	stmt := "package p\n\nimport \"os\"\n\nfunc Stmt(di string) {\n\tos.Remove(\"x\") //nolint:errcheck // reason\n\tos.Remove(di + \"/y\")\n}\n"
	l := floor("errcheck", "nolintlint")
	tests := []struct {
		name string
		file string
		want []Fault
	}{
		{"two spaces before the reason's //", "package p\n\nimport \"os\"\n\nfunc F() {\n\tos.Remove(\"x\") //nolint:errcheck  // reason\n}\n", []Fault{NoReason}},
		{"the shape that does not parse", stmt + "\nvar X = 1 @\n", nil},
		{"the shape that parses", stmt, []Fault{NextLine}},
		{"a raw string as the last token before it", "package p\n\nimport \"os\"\n\nfunc F() {\n\tos.Remove(`a\nb`) //nolint:errcheck // reason\n}\n", nil},
	}
	for _, tt := range tests {
		res, err := Scan(load(t, map[string]string{"f.go": tt.file}), l)
		var got []Fault
		for _, f := range res.Findings {
			got = append(got, f.Fault)
		}
		if err != nil || !slices.Equal(got, tt.want) {
			t.Errorf("%s: findings %+v, %v; want faults %v", tt.name, res.Findings, err, tt.want)
		}
	}
	// A generated line at column 1 gets its own finding alone, though a silencer matches its
	// comment too.
	gen := floor("errcheck", "nolintlint")
	gen.Rows = append(gen.Rows, ledger.Row{Rule: "generated", Check: "lint", Tool: "golangci-lint", Silencers: []string{"^// Code generated"}})
	res, err := Scan(load(t, map[string]string{"f.go": "package p\n\n// Code generated by x. DO NOT EDIT.\nvar x = 1\n"}), gen)
	if err != nil || len(res.Findings) != 1 || res.Findings[0].Fault != GeneratedLine || res.Findings[0].Line != 3 || res.Findings[0].Col != 1 {
		t.Errorf("the generated line's dedupe: findings %+v, %v", res.Findings, err)
	}
}

// TestTheNameCrapWithTheRowOnAndOff: crap is a rule while the ledger holds its row, and only then
// (the crap design's 5.3; V29). The "on" half uses the embedded ledger, so that it holds that the
// shipped row turns the name on; the "off" half takes the row out with Without("crap") (V3).
func TestTheNameCrapWithTheRowOnAndOff(t *testing.T) {
	on := ledger.Embedded()
	m := load(t, map[string]string{"f.go": "package p\n\nimport \"os\"\n\nfunc F() {\n" +
		"\tos.Remove(\"x\") //nolint:crap // r\n\tos.Remove(\"y\") //nolint:errcheck,crap // r\n}\n"})
	if res, err := Scan(m, on); err != nil || len(res.Findings) != 0 || res.Counts["crap"] != 2 {
		t.Errorf("the row on: %+v, %v; want no finding and crap counted 2", res, err)
	}
	if f := findingOn(t, on, "//nolint:crap"); f == nil || f.Fault != NoReason {
		t.Errorf("no reason, the row on: %+v; want NoReason", f)
	}
	res, err := Scan(m, ledger.Embedded().Without("crap"))
	if err != nil || len(res.Findings) != 2 {
		t.Fatalf("the row off: %+v, %v; want two findings", res, err)
	}
	for i, f := range res.Findings {
		if f.Fault != NotARule || f.Name != "crap" || f.Line != 6+i || f.Col != 17 {
			t.Errorf("the row off, finding %d: %+v; want NotARule of crap at %d:17", i, f, 6+i)
		}
	}
}

// TestTheNameDeadexportWithTheRowOnAndOff: deadexport is a rule while the ledger holds its row, and only then
// (section 5.3). The "on" half uses the embedded ledger, so that it holds that the
// shipped row turns the name on; the "off" half takes the row out with Without("deadexport") (V3).
func TestTheNameDeadexportWithTheRowOnAndOff(t *testing.T) {
	on := ledger.Embedded()
	m := load(t, map[string]string{"f.go": "package p\n\nimport \"os\"\n\nfunc F() {\n" +
		"\tos.Remove(\"x\") //nolint:deadexport // r\n\tos.Remove(\"y\") //nolint:errcheck,deadexport // r\n}\n"})
	if res, err := Scan(m, on); err != nil || len(res.Findings) != 0 || res.Counts["deadexport"] != 2 {
		t.Errorf("the row on: %+v, %v; want no finding and deadexport counted 2", res, err)
	}
	if f := findingOn(t, on, "//nolint:deadexport"); f == nil || f.Fault != NoReason {
		t.Errorf("no reason, the row on: %+v; want NoReason", f)
	}
	res, err := Scan(m, ledger.Embedded().Without("deadexport"))
	if err != nil || len(res.Findings) != 2 {
		t.Fatalf("the row off: %+v, %v; want two findings", res, err)
	}
	for i, f := range res.Findings {
		if f.Fault != NotARule || f.Name != "deadexport" || f.Line != 6+i || f.Col != 17 {
			t.Errorf("the row off, finding %d: %+v; want NotARule of deadexport at %d:17", i, f, 6+i)
		}
	}
}
