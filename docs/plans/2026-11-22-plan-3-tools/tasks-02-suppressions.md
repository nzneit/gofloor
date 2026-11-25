# Tasks 6 to 8: the scan of suppressions, the one form, and the count on every run

Read `README.md` first. Spec: 2, point 2; 5, rule 3; 6.3, the `reason` bullet; 7, rules 6, 7 and
11; 9.5, the sentence on nolintlint; 14, point 6. Trial H3 whole: it is the ground of these three
tasks. Rulings G16 to G22.

### Task 6: The scan: the filter's grammar, generated files, and the counts

**Files:**
- Create: `internal/suppress/suppress.go` (`Scan`, `Result`, `Finding`, `Fault`), `directive.go`
  (`parseDirective`)
- Test: `internal/suppress/suppress_test.go` (package `suppress`)

**Interfaces:**
- Consumes: Task 1's `ledger.Ledger`; Task 2's `repo.Module.BuildFiles`; plan 1's `repo.Load`;
  plan 1's `floortest.WriteModule` in tests.
- Produces: `module internal/suppress`
  The comments of a module's Go files that silence a lint rule: the
  suppressions golangci-lint's filter honours, counted by name; their judgement
  against the one form (7, rule 6); and the other comments that silence a rule.
  Reads files only, whatever their constraints; positions are the files' own.
- Produces: `type Result struct { Counts map[string]int; Findings []Finding; Generated []string }`
  What Scan found in one module. Counts: suppressions for each name, as the
  filter reads names; one that means every rule counts under "all". Findings:
  those the row nolintlint rejects, none without that row. Generated: the slash
  paths of files Go's ast.IsGenerated marks, which are neither counted nor judged.
- Produces: `type Finding struct { File string; Line, Col int; Fault Fault; Text, Name string }`
  One comment the floor rejects: its file (absolute), line and column as the
  file has them, which rule it breaks, the comment's text (for GeneratedLine,
  the line's), and the name the fault concerns: the name that is not a rule
  (NotARule) or the rule a comment silences (Silencer); else empty.
- Produces: `type Fault int`
  Which rule a Finding breaks, in the order a suppression is judged: Slashes,
  Space, Every, Names, NamesNolintlint, NotARule, NoReason, OwnLine, NextLine;
  then Silencer, LineDirective and GeneratedLine for comments that are not
  suppressions. Its words are lint's (Fixed texts), not this package's.
- Produces: `func Scan(m *repo.Module, l *ledger.Ledger) (Result, error)`
  Reads each of m's BuildFiles and judges its comments against l's lint rows.
  The error names a file that could not be read; nothing else stops it, and a
  file that does not parse is still read for its comments.

In this task `Scan` fills `Counts` and `Generated`; `Findings` stays empty until Task 7. The twelve
fault constants are declared here, in the order above, starting at 1, so that the zero value is no
fault.

The grammar (G17; H3, section 4, "What the filter honours", steps 1 to 5):
`parseDirective(text string) (directive, bool)`, where `text` is a comment as `go/scanner` gives
it, with its `//` or `/*`, and `type directive struct { every bool; names []string }`:

1. `rest := strings.TrimLeft(text, "/ ")` (every leading slash and space, not a tab).
2. It is a suppression only when `rest` matches `^nolint( |:|$)`.
3. `every` when `rest` begins `nolint:all`, or does not begin `nolint:`.
4. Else `rest` is cut at its first `//`, `nolint:` is dropped, the rest is split on commas, and each
   item is trimmed with `strings.TrimSpace` (every white space, the tab too, as the filter does) and
   put in lower case with `strings.ToLower`. An item `all` makes it `every`. An empty item is
   left out of `names`; the filter keeps it, and it matches nothing (J6).

The scan (G16, G20):

1. For each file of `m.BuildFiles()`, `os.ReadFile` of `filepath.Join(m.Dir, filepath.FromSlash(p))`;
   an error is returned at once, as the system gives it.
2. A file is generated when `parser.ParseFile(fset, name, content, parser.PackageClauseOnly|parser.ParseComments)`
   gives no error and `ast.IsGenerated` holds (H3, section 6: golangci-lint's `strict`); its slash
   path joins `Generated` and nothing else of it is read. A file whose package clause does not parse
   is not generated (J9).
3. Every comment of a file that is not generated is found with `go/scanner` in `ScanComments` mode;
   its position is `fset.PositionFor(pos, false)`, so a `//line` comment moves nothing.
4. For each suppression: `Counts["all"]++` when `every`, else `Counts[name]++` once for each
   distinct name (J6).

- [ ] **Step 1: Write the failing tests** in `internal/suppress/suppress_test.go`

```go
// load writes files and a go.mod into a new folder and gives its root module.
func load(t *testing.T, files map[string]string) *repo.Module {
	t.Helper()
	files["go.mod"] = "module example.com/p\n\ngo 1.26.0\n"
	r, err := repo.Load(floortest.WriteModule(t, files))
	if err != nil {
		t.Fatal(err)
	}
	return r.Modules[0]
}

// TestTheFiltersGrammar takes each form of H3, sections 1 and 4: whether golangci-lint's filter
// honours the comment, and the names it reads.
func TestTheFiltersGrammar(t *testing.T) {
	tests := []struct {
		text  string
		ok    bool
		every bool
		names []string
	}{
		{"//nolint:errcheck // reason", true, false, []string{"errcheck"}},          // f01
		{"//nolint:errcheck", true, false, []string{"errcheck"}},                    // f02
		{"//nolint:errcheck //", true, false, []string{"errcheck"}},                 // f03
		{"//nolint:errcheck//reason", true, false, []string{"errcheck"}},            // f05
		{"//nolint", true, true, nil},                                               // f06
		{"//nolint // reason", true, true, nil},                                     // f07
		{"//nolint:all // reason", true, true, nil},                                 // f08
		{"// nolint:errcheck // reason", true, false, []string{"errcheck"}},         // f09
		{"//nolint: errcheck // reason", true, false, []string{"errcheck"}},         // f10
		{"//nolint:errcheck,unused // reason", true, false, []string{"errcheck", "unused"}},  // f11
		{"//nolint:errcheck, unused // reason", true, false, []string{"errcheck", "unused"}}, // f12
		{"//NOLINT:errcheck // reason", false, false, nil},                          // f13
		{"//nolint:ERRCHECK // reason", true, false, []string{"errcheck"}},          // f14
		{"/* nolint:errcheck */", false, false, nil},                                // f15
		{"/*nolint:errcheck*/", false, false, nil},                                  // f17
		{"//\tnolint:errcheck // reason", false, false, nil},                        // f18
		{"///nolint:errcheck // reason", true, false, []string{"errcheck"}},         // f19
		{"//nolint:errcheck reason", true, false, []string{"errcheck reason"}},      // f20
		{"//nolint errcheck // reason", true, true, nil},                            // f21
		{"//nolint:errcheck,all // reason", true, true, nil},                        // f22
		{"//nolint:allfoo // reason", true, true, nil},                              // f23
		{"//nolint:errcheck,nolintlint", true, false, []string{"errcheck", "nolintlint"}}, // f24
		{"//nolint:errcheck, // reason", true, false, []string{"errcheck"}},         // f25
		{"//  nolint:errcheck // reason", true, false, []string{"errcheck"}},        // f26
		{"//nolint:errcheck /* reason */", true, false, []string{"errcheck /* reason */"}}, // f27
		{"//nolint: all // reason", true, true, nil},                                // f28
		{"//nolint:errcheck\t// reason", true, false, []string{"errcheck"}},         // f29
		{"///nolint", true, true, nil},                                              // f32
		{"//// nolint:all", true, true, nil},                                        // f33
		{"//nolint:errcheck // reason //nolint:unused", true, false, []string{"errcheck"}}, // f34
		{"//nolint:errcheck:unused // reason", true, false, []string{"errcheck:unused"}},   // f35
		{"//nolint:Errcheck // reason", true, false, []string{"errcheck"}},          // f36
		{"//nolintfoo", false, false, nil},
		{"//nolint:", true, false, nil},
	}
	for _, tt := range tests {
		d, ok := parseDirective(tt.text)
		if ok != tt.ok || d.every != tt.every || !slices.Equal(d.names, tt.names) {
			t.Errorf("parseDirective(%q) = %+v, %v; want every %v, names %q, %v", tt.text, d, ok, tt.every, tt.names, tt.ok)
		}
	}
}

// TestScanCounts: every suppression of a file that is not generated counts, whatever its build
// constraint; text in a string or inside a block comment does not; a file the Go command never
// builds is not read (H3, section 8; G22).
func TestScanCounts(t *testing.T) {
	m := load(t, map[string]string{
		"a.go": "package p\n\nimport \"os\"\n\nfunc A() {\n\tos.Remove(\"a\") //nolint:errcheck // reason\n\t//nolint // reason\n\tos.Remove(\"b\")\n" +
			"\tos.Remove(\"c\") //nolint:errcheck,unused,errcheck // reason\n\tos.Remove(\"d\") //nolint:ERRCHECK, // reason\n}\n",
		"w_windows.go":   "package p\n\nimport \"os\"\n\nfunc W() { os.Remove(\"w\") //nolint:errcheck // reason\n}\n",
		"s.go":           "package p\n\nvar S = \"//nolint:errcheck // reason\"\n\nvar R = `\n//nolint:errcheck // reason\n`\n\n/* //nolint:errcheck // reason */\n",
		"gen.go":         "// Code generated by x. DO NOT EDIT.\n\npackage p\n\nfunc G() {} //nolint:errcheck\n",
		"_old.go":        "package p //nolint:errcheck // reason\n",
		"n_cgo.go":       "package p\n\nimport \"C\"\n\nvar N = 1 //nolint:errcheck // reason\n",
		"n_ignore.go":    "//go:build ignore\n\npackage p //nolint:errcheck // reason\n",
		"testdata/td.go": "package p //nolint:errcheck // reason\n",
		"b.go":           "package p\n\n/*\n//nolint:errcheck // reason\n//nolint\n*/\n",
	})
	res, err := Scan(m, ledger.Embedded())
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]int{"errcheck": 6, "unused": 1, "all": 1}; !maps.Equal(res.Counts, want) {
		t.Errorf("Counts = %v, want %v", res.Counts, want)
	}
	if !slices.Equal(res.Generated, []string{"gen.go"}) {
		t.Errorf("Generated = %q", res.Generated)
	}
}
```

`TestScanCounts` takes the eight places of H3, section 8. H3 records that golangci-lint reports and
counts no suppression in any of them. The scan's values follow its own rules: the file for Windows
(`w_windows.go`), the cgo file (`n_cgo.go`) and the file under an `ignore` line (`n_ignore.go`) are
read and counted, since the scan reads every file of `BuildFiles` whatever its constraint (G16,
G22); a file under `testdata` is not read, since `repo` skips that folder; the string, the raw
string, the block comment that holds a suppression's text and the block comment that holds
`//nolint` lines give no suppression, as in H3.

```go
// TestTheGeneratedFiles takes the headers of H3, section 6, under strict.
func TestTheGeneratedFiles(t *testing.T) {
	m := load(t, map[string]string{
		"g_strict.go":   "// Code generated by x. DO NOT EDIT.\n\npackage p\n",
		"g_midgroup.go": "// Copyright line.\n// Code generated by x. DO NOT EDIT.\n\npackage p\n",
		"g_block.go":    "/*\n// Code generated by x. DO NOT EDIT.\n*/\n\npackage p\n",
		"g_nodot.go":    "// Code generated by x. DO NOT EDIT\n\npackage p\n",
		"g_lax.go":      "// This file is generated; do not edit by hand.\n\npackage p\n",
		"g_autogen.go":  "// autogenerated file\n\npackage p\n",
		"g_after.go":    "package p\n\n// Code generated by x. DO NOT EDIT.\n",
		"g_broken.go":   "// Code generated by x. DO NOT EDIT.\n\npackage\n",
	})
	res, err := Scan(m, ledger.Embedded())
	if err != nil || !slices.Equal(res.Generated, []string{"g_block.go", "g_midgroup.go", "g_strict.go"}) {
		t.Fatalf("Generated = %q, %v", res.Generated, err)
	}
}

// TestScanStopsOnAFileItCannotRead: a count that leaves a file out would be a wrong count (G22).
func TestScanStopsOnAFileItCannotRead(t *testing.T) {
	m := load(t, map[string]string{"b.go": "package p\n"})
	if err := os.Symlink("missing.go", filepath.Join(m.Dir, "a.go")); err != nil {
		t.Skipf("this system refuses a symbolic link: %v", err)
	}
	m.GoFiles = append([]string{"a.go"}, m.GoFiles...)
	_, err := Scan(m, ledger.Embedded())
	if err == nil || !strings.Contains(err.Error(), filepath.Join(m.Dir, "a.go")) {
		t.Fatalf("err %v", err)
	}
}
```

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/suppress/`
Expected: FAIL: `no Go files` or `undefined: Scan`.

- [ ] **Step 3: Implement**, with the interface comments from the Interfaces block and the rules
  above

- [ ] **Step 4: Run the whole suite in its three forms**

Expected: `ok` for every package in each form; `gofmt -l cmd internal` prints nothing; `go vet ./...`
is clean.

- [ ] **Step 5: Commit**

Message file: `Read every suppression as golangci-lint's filter reads it, and count it`, a blank
line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| A file that cannot be read | expose | the command stops the run with exit code 2 and lint could not run: a count that leaves a file out is wrong (G22) | `TestScanStopsOnAFileItCannotRead` |
| A file whose package clause does not parse | define-out | not generated; its comments are still read (J9) | `TestTheGeneratedFiles` |
| An empty name in a list | define-out | left out of the count; it matches nothing (J6) | `TestTheFiltersGrammar` |

Handlers callers must write: 1 (a file that could not be read)
```

```
git add internal/suppress/suppress.go internal/suppress/directive.go internal/suppress/suppress_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 7: The one form, and the other comments that silence a rule

**Files:**
- Create: `internal/suppress/judge.go`
- Create: `internal/suppress/testdata/reach/stmt.go`, `reach/fields.go`, `reach2/gap.go`,
  `reach2/twocomments.go` (H8's files)
- Test: `internal/suppress/judge_test.go` (package `suppress`)

**Interfaces:**
- Consumes: Task 6's `Scan`, `Fault`, `parseDirective`; Task 1's `ledger.Row.Silencers`; Task 2's
  `settings.Visible`.
- Produces: `func Scan(m *repo.Module, l *ledger.Ledger) (Result, error)`
  As Task 6 has it; now it also fills Findings, when l has a row nolintlint:
  each suppression not in the one form, by its first fault, and each comment
  or line that silences a rule outside //nolint (G18, G21). The error names a
  file that could not be read or a silencer that is not a regular expression.

The judgement of a suppression (G18; one finding, the first fault in this order):

1. `Slashes`: the text begins `///`.
2. `Space`: the text begins `// `.
3. `Every`: the directive is `every`.
4. `Names`: `names` does not match `^[a-z0-9-]+(,[a-z0-9-]+)*$`, where `names` is `P`, the text
   after `//nolint:`, cut at its first `//`, with the U+0020 spaces at its end removed
   (`strings.TrimRight(names, " ")`). A tab stays, so `//nolint:errcheck\t// reason` is a `Names`
   fault.
5. `NamesNolintlint`: a name is `nolintlint` (it would hide every report about the comment; H3,
   section 3).
6. `NotARule`: a name is not the `Rule` of a row of `l` whose `Check` is `lint`; `Name` is the first
   such name. A row that is switched off, a name that does not exist, `govet` and `typecheck` are
   such names.
7. `NoReason`: what follows `names` in `P` does not begin ` // `, or the rest after those four
   characters is not `settings.Visible`.
8. `OwnLine`: no token other than a comment or an automatically inserted semicolon stands before
   the comment on its line: no code is before it. A comment before it does not count, wherever that
   comment begins (H3, section 2: such a suppression covers the whole next node, up to the whole
   file; H8, finding 1: one whose comment group begins on the line above after an open parenthesis
   covers that line). Its message stays (J36).
9. `NextLine`: `parser.ParseFile(fset, name, content, parser.ParseComments)` gives no error, and a
   node that `ast.Walk` visits from the file, the comment groups of nodes included, starts, by
   `fset.PositionFor(node.Pos(), false)`, on the line after the suppression's line, in the column
   where the suppression's comment group begins (the first comment of that group: the suppression
   itself, or a `/* */` before it on its line). golangci-lint then applies the suppression to that
   node too (read in its `nolint_filter.go`, `rangeExpander`; tried, H8, finding 1). In a file that
   does not parse there is no `NextLine` judgement, and no partial tree is used: golangci-lint
   applies no suppression at all in such a file. An empty line after the suppressed line ends the
   reach (tried, H8, finding 1); the message says so (W34).

A suppression in the one form gives no finding. The other comments of a file that is not generated,
each checked in this order, the first that holds giving one finding:

1. `Silencer`: the text matches a pattern of the `Silencers` of a row of `l` whose `Check` is `lint`,
   in row order; `Name` is that row's `Rule`.
2. `LineDirective`: the text begins `//line ` or `/*line ` (H3, section 5, "The `//line` directive";
   J8).
3. Each line of the file, with a final `\r` removed, that begins `// Code generated ` and ends
   ` DO NOT EDIT.`, or equals `// Created by cgo - DO NOT EDIT`, gives a `GeneratedLine` finding at
   that line, column 1, wherever it stands, also inside a string; in a file that is not generated
   such a line cannot stand in a comment before the package clause (H3, section 6; staticcheck's
   detector, read in `honnef.co/go/tools` v0.8.2, `analysis/facts/generated/generated.go`).

Without a row `nolintlint` in `l`, `Findings` stays empty (G21: proof 2 of 9.3 needs it).

- [ ] **Step 1: Write the failing tests** in `internal/suppress/judge_test.go`

```go
// floor is a ledger whose lint rows are rules, with the silencers that Tasks 12 and 13 give the
// embedded rows of unused, nilerr, exhaustive, makezero and bodyclose.
func floor(rules ...string) *ledger.Ledger {
	silencers := map[string][]string{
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

// TestTheOneForm takes each form of H3, section 1, as a trailing comment (G18).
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
```

The last row holds the escape of U+200B, a zero width space, which `settings.Visible` refuses. The test file then holds the six characters backslash, `u`, `2`, `0`, `0`, `b`, so that row is written from a script, as "Escapes" in the Global Constraints says, and the file's bytes are checked afterwards: it must hold the six characters and not the character itself.

```go
// TestAWholeLineAndASignature: a suppression on a line of its own is a finding (G18); one at the
// end of a function's first line is a trailing comment and in the one form (H3, section 2, p_sig).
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
// wherever that comment begins, so the suppression is OwnLine (G18; H3, section 2; H8, finding 1).
// The last two are H8's shapes after a closing and after an opening parenthesis. The three
// positions are the ones a program gives that reads these sources with Go's parser and scanner
// (H9, item 3).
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
// floor (G18).
func TestARuleThatIsSwitchedOff(t *testing.T) {
	if f := findingOn(t, floor("errcheck", "unused", "nolintlint").Without("unused"), "//nolint:unused // reason"); f == nil || f.Fault != NotARule || f.Name != "unused" {
		t.Fatalf("finding %+v", f)
	}
}

// TestOtherCommentsThatSilenceARule takes the comments of H3, section 5 (G21), and the forms with
// U+00A0 or a vertical tab that the linters honour (H8, finding 2). The rows with the escape of
// U+00A0 are written from a script and their bytes checked, as "Escapes" says.
func TestOtherCommentsThatSilenceARule(t *testing.T) {
	all := floor("errcheck", "unused", "nilerr", "exhaustive", "makezero", "bodyclose", "nolintlint")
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
	}
	for _, tt := range tests {
		res, err := Scan(load(t, map[string]string{"f.go": tt.file}), all)
		if err != nil || len(res.Findings) != 1 || res.Findings[0].Fault != tt.fault || res.Findings[0].Name != tt.name || res.Findings[0].Line != tt.line {
			t.Errorf("%q: findings %+v, %v; want fault %d, name %q, line %d", tt.file, res.Findings, err, tt.fault, tt.name, tt.line)
		}
	}
	// A pattern of a row that is switched off is not used (G21).
	res, err := Scan(load(t, map[string]string{"f.go": tests[4].file}), all.Without("makezero"))
	if err != nil || len(res.Findings) != 0 {
		t.Errorf("without makezero: findings %+v, %v", res.Findings, err)
	}
}

// TestPositionsAreTheFilesOwn: a //line comment moves no position of the scan (G16).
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
// count stands (G21, G22).
func TestNoJudgementWithoutTheRowNolintlint(t *testing.T) {
	m := load(t, map[string]string{"f.go": "package p\n\nimport \"os\"\n\nfunc F() {\n\tos.Remove(\"x\") ///nolint\n}\n//line x.go:1\n"})
	res, err := Scan(m, floor("errcheck"))
	if err != nil || len(res.Findings) != 0 || res.Counts["all"] != 1 {
		t.Fatalf("%+v, %v", res, err)
	}
}

// TestAGeneratedFileIsNeitherJudgedNorCounted is Review Focus 1: golangci-lint leaves a generated
// file out, so a //nolint in it with no reason is not a finding and not counted (G20, G22).
func TestAGeneratedFileIsNeitherJudgedNorCounted(t *testing.T) {
	m := load(t, map[string]string{"api.pb.go": "// Code generated by protoc-gen-go. DO NOT EDIT.\n\npackage p\n\nimport \"os\"\n\nfunc F() {\n\tos.Remove(\"x\") //nolint\n}\n"})
	res, err := Scan(m, floor("errcheck", "nolintlint"))
	if err != nil || len(res.Findings) != 0 || len(res.Counts) != 0 || !slices.Equal(res.Generated, []string{"api.pb.go"}) {
		t.Fatalf("%+v, %v", res, err)
	}
}
```

Findings are in file order, then line, then column, so that `slices.Equal` can hold them.

The files of `NextLine`'s test are H8's, byte for byte (H8, finding 1), each gofmt-clean: `reach/`
holds the statement and the aligned trailing comments of a struct and a `const` block, and `reach2/`
the empty line that ends the reach and a `/* */` before the suppression:

`internal/suppress/testdata/reach/stmt.go`:

```go
package reach

import "os"

// Stmt removes two files; the suppression is for the first line only.
func Stmt(di string) {
	os.Remove("x") //nolint:errcheck // the first removal may fail
	os.Remove(di + "/y")
}

// StmtControl is Stmt with the next line's literal one column further.
func StmtControl(dir string) {
	os.Remove("x") //nolint:errcheck // the first removal may fail
	os.Remove(dir + "/y")
}
```

`internal/suppress/testdata/reach/fields.go`:

```go
package reach

type pair struct {
	a  int //nolint:unused // kept for the wire format
	bb int // the second value
}

type pairControl struct {
	a  int //nolint:unused // kept for the wire format
	bb int
}

const (
	c1 = 1 //nolint:unused // kept for the next release
	c2 = 2 // the second constant
)

const (
	d1 = 1 //nolint:unused // kept for the next release
	d2 = 2
)

// Pairs returns the two types, so that only their fields are unused.
func Pairs() (any, any) { return pair{}, pairControl{} }
```

`internal/suppress/testdata/reach2/gap.go`:

```go
package reach2

import "os"

// StmtGap removes two files; an empty line follows the suppressed line.
func StmtGap(di string) {
	os.Remove("x") //nolint:errcheck // the first removal may fail

	os.Remove(di + "/y")
}

type pairGap struct {
	a int //nolint:unused // kept for the wire format

	bb int // the second value
}

const (
	g1 = 1 //nolint:unused // kept for the next release

	g2 = 2 // the second constant
)

// Gap returns the type, so that only its fields are unused.
func Gap() any { return pairGap{} }
```

`internal/suppress/testdata/reach2/twocomments.go`:

```go
package reach2

import "os"

// TwoAtFirst has the next line's literal in the column of the block comment.
func TwoAtFirst(di string) {
	os.Remove("x") /* a */ //nolint:errcheck // reason
	os.Remove(di + "/y")
}

// TwoAtSecond has the next line's literal in the column of the suppression.
func TwoAtSecond(abcdefghij string) {
	os.Remove("x") /* a */ //nolint:errcheck // reason
	os.Remove(abcdefghij + "/y")
}

// TwoControl has the next line's literal in neither column.
func TwoControl(dir string) {
	os.Remove("x") /* a */ //nolint:errcheck // reason
	os.Remove(dir + "/y")
}
```

```go
// TestASuppressionThatReachesTheNextLine: a suppression that golangci-lint would also apply to a
// node of the next line, which starts in the column where the suppression's comment group begins,
// is NextLine (G18; H8, finding 1). The controls (fields.go 9 and 19, stmt.go 13, twocomments.go 13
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
		{"reach/fields.go", 4, 9, NextLine}, {"reach/fields.go", 14, 9, NextLine},
		{"reach/stmt.go", 7, 17, NextLine}, {"reach2/twocomments.go", 7, 25, NextLine},
	}
	if !slices.Equal(got, want) {
		t.Errorf("findings %+v, want %+v", got, want)
	}
}
```

The files and what golangci-lint does with them were tried (H8, finding 1). The four positions are
the ones a program gives that applies rule 9 with Go's parser to these sources, and the three of
`TestOnlyACommentBeforeASuppression` are the ones it gives, with Go's scanner, for a suppression
with no code before it on its line. The same program, given every source of this plan but the two
kinds that tests build from variables, which were read, finds no other suppression at the end of a
line that reaches the next line (H9, item 3). The test code itself was not compiled.

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/suppress/`
Expected: FAIL: the tables report no finding where one is expected.

- [ ] **Step 3: Implement** in `internal/suppress/judge.go`, with the rules above

Each row's patterns are compiled once per `Scan`. A pattern that does not compile makes `Scan`
return the error `row <rule>: silencer <pattern> is not a regular expression: <error>` (J35): the
ledger's `TestEverySilencerCompiles` (Task 1) rules one out of the embedded ledger, and a ledger
built otherwise gets the error.

- [ ] **Step 4: Run the whole suite in its three forms**

Expected: as in Task 6.

- [ ] **Step 5: Commit**

Message file: `Judge each suppression against the one form, and find the comments that silence a rule without it`,
a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| A suppression with several faults | define-out | the first in the fixed order is the finding, one per suppression (G18) | `TestTheOneForm` |
| A silencer pattern that does not compile | aggregate | Scan's error, which lint and the command handle as a file that could not be read (J35) | `TestASilencerThatIsNotARegularExpression` |
| No row nolintlint in the ledger | define-out | no findings, which is what switching the row off means (G21) | `TestNoJudgementWithoutTheRowNolintlint` |

Handlers callers must write: 0
```

```
git add internal/suppress/judge.go internal/suppress/judge_test.go internal/suppress/testdata
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 8: The count on every run of `check`

**Files:**
- Modify: `cmd/floor/run.go` (the scan of every module before the checks)
- Modify: `internal/report/report.go` (`Input.Suppressions`, `end`)
- Modify: `internal/report/testdata/two-modules.txt`
- Test: `internal/report/report_test.go`, `cmd/floor/run_test.go`, `cmd/floor/compromised_test.go`

**Interfaces:**
- Consumes: Task 7's `suppress.Scan`; plan 1's `report.Input`, `report.WriteError`.
- Produces: `type Input struct { Header Header; Run runner.Results; Skipped []repo.Skip; CI bool; Dir string; Ledger *ledger.Ledger; Suppressions map[string]int }`
  As plan 1 has it, with Suppressions now the count of suppressions for each
  name over the whole run (7, rule 7); nil is a count of none, and the line
  "Suppressions in this repo: 0" is printed for it too.

`run` scans each module of the run with `suppress.Scan(m, l)`, in `Repo` order, after the check for
a `floor.json` in a nested module and before `runner.Run`, whatever checks are named (G22), and adds
the counts into one map that it gives `report`. When a scan returns an error, the run stops with
`report.WriteError(w, header, "suppressions could not be counted: "+checks.Printable(err.Error()))`,
exit code 2. The comment `// not counted until plan 3 (M9)` goes.

- [ ] **Step 1: Write the failing tests**

In `internal/report/report_test.go`:
- `TestSuppressionsLine`: the second half now expects, for `Suppressions` nil, the output to end
  `"\nSuppressions in this repo: 0\nResult: PASS\n"`.
- `failedOutput` becomes
  `... + section + "\nSuppressions in this repo: 0\nResult: FAIL (" + check + ")\nRerun one check: go tool floor check " + check + "\n"`.
- `TestThePointerLine`: each `end` that begins `"\n\n"` gets `"Suppressions in this repo: 0\n"`
  after those two line breaks (cases "a gap outside CI", "unverified in CI", "an error of another
  cause", "a gap of another check in CI", "two modules, once", "one module fails, one is held
  up"); the cases that begin with one line break stay.
- `TestHeadingsWithSeveralModules`: the second `want` reads
  `...Left unchecked: u\n\nSuppressions in this repo: 0\nResult: PASS with gaps (test); unverified: compromised\n`.

`internal/report/testdata/two-modules.txt` gains, after the skipped folders and their blank line,
the line `Suppressions in this repo: 0` directly before `Result: FAIL (build)`.

In `cmd/floor/compromised_test.go`, `TestTheSettingWasNotNeeded`'s `want` ends
`...refused.\n\nSuppressions in this repo: 0\nResult: PASS\n`.

In `cmd/floor/run_test.go`:

```go
// TestTheCountOnEveryRun: the count is printed whatever checks are named (7, rule 7; G22).
func TestTheCountOnEveryRun(t *testing.T) {
	dir := floortest.Fixture(t, "clean")
	if err := os.WriteFile(filepath.Join(dir, "count.go"), []byte("package main\n\n// count is counted.\nvar count = 1 //nolint:unused // the count's own test\n\nvar _ = count\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check", "tidy")
	if code != 0 || !strings.HasSuffix(out, "\nSuppressions in this repo: 1\n  unused 1\nResult: PASS\n") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestACountThatCannotReadAFileStopsTheRun: a file the scan cannot read stops the run before the
// checks, with exit code 2 and the file escaped (G22).
func TestACountThatCannotReadAFileStopsTheRun(t *testing.T) {
	root := floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/r\n\n" + goLines(t), "r.go": "package r\n"})
	link := filepath.Join(root, "a.go")
	if err := os.Symlink("missing.go", link); err != nil {
		t.Skipf("this system refuses a symbolic link: %v", err)
	}
	_, err := os.ReadFile(link)
	code, out := runFloor(t, root, ledger.Embedded(), floortest.Env(t), "check")
	if want := "\n\nResult: ERROR (suppressions could not be counted: " + checks.Printable(err.Error()) + ")\n"; code != 2 || !strings.HasSuffix(out, want) {
		t.Fatalf("code %d, output:\n%s\nwant it to end %q", code, out, want)
	}
}
```

Plan 1's `TestTheSeedErrorCannotForgeTheResultLine` keeps passing: its dangling link's name begins
with `_`, so it is not one of `BuildFiles` and the scan never reads it.

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/report/ ./cmd/floor/`
Expected: FAIL: the outputs lack the line `Suppressions in this repo: 0`.

- [ ] **Step 3: Implement**, with the interface comment from the Interfaces block

`end` prints the count whatever `Suppressions` holds. Nothing else of `report` changes.

- [ ] **Step 4: Run the whole suite in its three forms**

Expected: as in Task 6.

- [ ] **Step 5: Commit**

Message file: `Print the count of suppressions on every run of check`, a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| A module's scan fails | aggregate | report.WriteError, the handler of every stop before the checks, exit code 2 (G22) | `TestACountThatCannotReadAFileStopsTheRun` |
| report.Input.Suppressions nil | define-out | a count of none; the line is printed (G22) | `TestSuppressionsLine` |

Handlers callers must write: 0
```

```
git add cmd/floor/run.go cmd/floor/run_test.go cmd/floor/compromised_test.go internal/report/report.go internal/report/report_test.go internal/report/testdata/two-modules.txt
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```
