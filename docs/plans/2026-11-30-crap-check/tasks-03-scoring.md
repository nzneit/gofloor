# Tasks 13 to 16: the package `internal/crap`

Read `README.md` first. Spec: sections 4.1 to 4.5, 5.2, 5.3, 6.1 (the profile's last paragraph),
6.2 and 7.4 (`internal/crap`); section 14, `internal/crap`, option A; trials 2, 5, 6, 7, 10, 14,
15, 16, 17, 32, 36, 41 and 42. Choices V8, V10, V11, V12, V13, V18, V27, V28 and V33.

The package reads files and one profile and runs nothing. Task 13 can start after stage 1; task 14
after 13; task 15 after 8, 10, 13 and 14; task 16 after 15. Each adds Go code, so its gate includes
the coverage check of V1, and every function of the package has at most 20 branches.

### Task 13: Units, branches and the score

Spec: section 4.1 (what a unit is; a literal inside a unit counts toward it; no coverage for `_`,
trial 14; a literal in a constant's expression, trial 41); section 4.2 (the count, gocyclo
v0.6.0's); section 4.4 (the comparison in whole numbers, the limit 30, the table, the smallest
`n`); section 5.2 (a method prints its name without its receiver; a literal prints as
`function literal` at its `func` keyword).

**Files:**
- Create: `internal/crap/doc.go`, `internal/crap/units.go`, `internal/crap/score.go`
- Test: `internal/crap/units_test.go`, `internal/crap/score_test.go`

**Interfaces:**
- Consumes: nothing of gofloor; `go/ast`, `go/token`, `math/big`.
- Produces: `module internal/crap`
  Judges each function of one module by the CRAP formula at 30 or higher
  (section 4), from the module's Go files and the profile of one measuring run,
  and counts the functions of exempt folders for the listing. A unit is a
  declaration with its literals folded in, or a literal outside every
  declaration. Reads files only; runs nothing.
- Produces: `type position struct { line, col int }`
  A place in a file as the file has it, whatever a //line comment says: a line
  and a byte column, each from 1, as go/token and a profile write them.
- Produces: `type unit struct { name string; at, from, to position; branches int }`
  One unit of 4.1: the name a finding prints, the place it stands at (a
  declaration's name, a literal's func keyword), its span from its func
  keyword to its closing brace, both included, and its branches (4.2).
- Produces: `func unitsOf(fset *token.FileSet, f *ast.File) []unit`
  The units of the parsed file f in source order: each function or method
  declaration with a body whose name is not _, and each outermost function
  literal outside every declaration, in a variable's value, a constant's
  expression or a type. A literal inside a declaration is part of it.
- Produces: `func branches(n ast.Node) int`
  1, plus one for each if, for, for range, case of a switch or a select that
  is not default, && and || inside n, a function literal's included: gocyclo
  v0.6.0's count (4.2).
- Produces: `func refused(b, s, r int) bool`
  Whether a unit of b branches, s statements and r of them run is refused:
  b² × (s − r)³ + b × s³ ≥ 30 × s³, and b ≥ 30 when s is 0, in exact whole
  numbers of any size (4.4). Needs 0 ≤ r ≤ s.
- Produces: `func needed(b, s int) int`
  The smallest r for which refused(b, s, r) is false, for 1 ≤ b < 30 and
  s ≥ 1; it is at most s (4.4).

The test files of tasks 13 to 16 are in package `crap`; their imports are left out here.

- [ ] **Step 1: Write the failing tests**

`internal/crap/units_test.go`; its helper `parse(t, src)` gives the `*token.FileSet` and the
`*ast.File` of `src` parsed as `p.go` with comments, failing the test on an error. This plan's
author ran each source of `TestBranches` through gocyclo v0.6.0, and redid `score_test.go`'s
numbers in exact arithmetic.

```go
// TestBranches: gocyclo v0.6.0's count of each construct of 4.2 and of a literal in a declaration.
func TestBranches(t *testing.T) {
	for _, c := range []struct {
		src  string
		want int
	}{
		{"func f(a bool) { if a { return } }", 2},
		{"func f(a, b bool) { if a { return } else if b { return } }", 3},
		{"func f() { for i := 0; i < 3; i++ { } }", 2},
		{"func f(s []int) { for range s { } }", 2},
		{"func f(x int) { switch x { case 1: case 2: case 3: default: } }", 4},
		{"func f(x any) { switch x.(type) { case int: case string: } }", 3},
		{"func f(a, b chan int) { select { case <-a: case <-b: default: } }", 3},
		{"func f(a, b, c bool) bool { return a && b || c }", 3},
		{"func f(a, b bool) func() { if a { return nil }; if b { return nil }; return func() { if a { }; if b { } } }", 5},
	} {
		_, f := parse(t, "package p\n\n"+c.src+"\n")
		if got := branches(f.Decls[0]); got != c.want {
			t.Errorf("branches of %q = %d, want %d", c.src, got, c.want)
		}
	}
}
// TestUnitsOf: the units of 4.1 in source order, their names (5.2), places and spans.
func TestUnitsOf(t *testing.T) {
	fset, f := parse(t, `package p

import "unsafe"

func F() {}
func (t *T) M(x int) int { if x > 0 { return x }; return 0 }
func Asm(x int) int
func _() { if true {} }
func (t *T) _() {}
var v = func() int { return 1 }
var w = func() func() {
	return func() {}
}
const c = unsafe.Sizeof(func() int { return 2 })
type A [unsafe.Sizeof(func() {})]byte
`)
	want := []unit{
		{"F", position{5, 6}, position{5, 1}, position{5, 11}, 1},
		{"M", position{6, 13}, position{6, 1}, position{6, 60}, 2},
		{"function literal", position{10, 9}, position{10, 9}, position{10, 31}, 1},
		{"function literal", position{11, 9}, position{11, 9}, position{13, 1}, 1},
		{"function literal", position{14, 25}, position{14, 25}, position{14, 47}, 1},
		{"function literal", position{15, 23}, position{15, 23}, position{15, 31}, 1},
	}
	if got := unitsOf(fset, f); !slices.Equal(got, want) {
		t.Errorf("units:\n got %+v\nwant %+v", got, want)
	}
}
// TestUnitsOfAGenericType (Review Focus 5): one unit, printed without its receiver, at its name.
func TestUnitsOfAGenericType(t *testing.T) {
	fset, f := parse(t, "package p\n\nfunc (s *Set[T]) Add(v T) bool {\n\tif s == nil { return false }\n\tif s.m[v] { return false }\n"+
		"\tif s.m == nil { s.m = map[any]bool{} }\n\ts.m[v] = true\n\treturn true\n}\n")
	if got := unitsOf(fset, f); !slices.Equal(got, []unit{{"Add", position{3, 18}, position{3, 1}, position{9, 1}, 4}}) {
		t.Errorf("units %+v", got)
	}
}
```

`internal/crap/score_test.go`:

```go
// TestTheLimitAtItsExactPoints: at each exact point of 4.4 the score is 30, which refuses.
func TestTheLimitAtItsExactPoints(t *testing.T) {
	for _, s := range []int{1, 7, 1000} {
		if !refused(5, s, 0) || refused(5, s, 1) {
			t.Errorf("5 branches, %d statements: refused at 0 %v, at 1 %v", s, refused(5, s, 0), refused(5, s, 1))
		}
	}
	for _, p := range []struct{ b, s, r int }{{12, 2, 1}, {18, 3, 2}, {25, 5, 4}} { // 30 at s·k and r·k
		for _, k := range []int{1, 3, 100} {
			s, r := p.s*k, p.r*k
			if !refused(p.b, s, r-1) || !refused(p.b, s, r) || refused(p.b, s, r+1) {
				t.Errorf("%d branches, %d statements: wrong about %d, %d or %d run", p.b, s, r-1, r, r+1)
			}
		}
	}
}
// TestTheLimitBeyond64Bits: s³ above 2⁶³, at the exact points and far from them, against both
// sides of 4.4 worked out by hand.
func TestTheLimitBeyond64Bits(t *testing.T) {
	for _, c := range []struct { // left is b²(s − r)³ + b·s³, right 30·s³
		b, s, r     int
		left, right string
		want        bool
	}{
		{12, 10000000, 5000000, "30000000000000000000000", "30000000000000000000000", true},
		{12, 10000000, 5000001, "29999989200002159999856", "30000000000000000000000", false},
		{25, 5000000, 4000000, "3750000000000000000000", "3750000000000000000000", true},
		{25, 5000000, 4000001, "3749998125001874999375", "3750000000000000000000", false},
		{12, 5000000, 0, "19500000000000000000000", "3750000000000000000000", true},
		{12, 5000000, 5000000, "1500000000000000000000", "3750000000000000000000", false},
		{25, 5000000, 0, "81250000000000000000000", "3750000000000000000000", true},
		{25, 5000000, 5000000, "3125000000000000000000", "3750000000000000000000", false},
	} {
		left, _ := new(big.Int).SetString(c.left, 10)
		right, _ := new(big.Int).SetString(c.right, 10)
		if (left.Cmp(right) >= 0) != c.want || right.Cmp(new(big.Int).Lsh(big.NewInt(1), 63)) <= 0 {
			t.Fatalf("the hand arithmetic of %+v is wrong", c)
		}
		if got := refused(c.b, c.s, c.r); got != c.want {
			t.Errorf("refused(%d, %d, %d) = %v, want %v", c.b, c.s, c.r, got, c.want)
		}
	}
}
// TestAUnitWithNoStatement: with no statement only 30 branches or more refuse (4.4).
func TestAUnitWithNoStatement(t *testing.T) {
	if refused(1, 0, 0) || refused(29, 0, 0) || !refused(30, 0, 0) {
		t.Errorf("refused at 1, 29, 30 branches: %v, %v, %v", refused(1, 0, 0), refused(29, 0, 0), refused(30, 0, 0))
	}
}
// TestNeeded: the Fixed texts' examples, V19's fixture and the table of 4.4 at s = 1000.
func TestNeeded(t *testing.T) {
	for _, c := range []struct{ b, s, want int }{
		{9, 27, 10}, {25, 65, 53}, {6, 11, 2}, {5, 1, 1}, {5, 1000, 1}, {6, 1000, 127}, {8, 1000, 300},
		{10, 1000, 416}, {15, 1000, 595}, {20, 1000, 708}, {25, 1000, 801}, {29, 1000, 895},
	} {
		if got := needed(c.b, c.s); got != c.want {
			t.Errorf("needed(%d, %d) = %d, want %d", c.b, c.s, got, c.want)
		}
	}
}
```

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/crap`
Expected: FAIL to build, starting with `undefined: refused` in `internal/crap/score_test.go`.

- [ ] **Step 3: Write `module internal/crap` in `internal/crap/doc.go`, and `position`, `unit`, `func unitsOf(fset *token.FileSet, f *ast.File) []unit` and `func branches(n ast.Node) int` in `internal/crap/units.go`**

`doc.go` holds the package clause and the module entry's comment; the others get their interface
comments from the Interfaces block. `branches` counts with `ast.Inspect` over the whole node, as
gocyclo's `ast.Walk` does: `*ast.IfStmt`, `*ast.ForStmt`, `*ast.RangeStmt`, a `*ast.CaseClause`
with a `List`, a `*ast.CommClause` with a `Comm`, a `*ast.BinaryExpr` whose `Op` is `token.LAND`
or `token.LOR`. In `f.Decls`, a `*ast.FuncDecl` with a body and a name other than `_` is a unit
`Name.Name` at `Name.Pos()`, from `Type.Func` (not the doc comment) to `Body.Rbrace`; in a
`*ast.GenDecl`, each `*ast.FuncLit` that `ast.Inspect` meets is a unit `function literal`, at and
from `Type.Func`, not entered further. Positions are `fset.PositionFor(pos, false)` (V12).

- [ ] **Step 4: Write `func refused(b, s, r int) bool` and `func needed(b, s int) int` in `internal/crap/score.go`**

Each with its interface comment from the Interfaces block. `refused` compares
`b² × (s − r)³ + b × s³` with `30 × s³` in `math/big`, since the values pass `int64` above about
two million statements; with `s` 0 it is `b >= 30`. `needed` is `sort.Search` over `0` to `s`
for the first `r` where `refused` is false, which it stays as `r` grows, and is at `r = s`.

- [ ] **Step 5: Run them to see them pass**

Run: `go test ./internal/crap`
Expected: `ok  	github.com/nzneit/gofloor/internal/crap`.

- [ ] **Step 6: Run the gate**

The gate of Global Constraints: forms 1 to 4; form 5 on `doc.go`, `units.go` and `score.go` of
`internal/crap`, printing nothing; the coverage check before task 18 for their functions; and
form 6 in its first form, ending `Result: PASS` and `Suppressions in this repo: 2`.

- [ ] **Step 7: Commit**

Message file: `Add internal/crap with its units, their branches and the CRAP score's limit of 30`, a
blank line, then `Error surface: none added.`

```
git add internal/crap/doc.go internal/crap/units.go internal/crap/score.go internal/crap/units_test.go internal/crap/score_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 14: The profile

Spec: section 6.1, the last paragraph (the profile repeats a block's line for each test binary
that holds it, trial 2; it is read as a stream and its lines merged by position; a line is read
from its end, trial 36); section 6.2, errors 1 and 2; section 3 (mode `set` without the race
detector, trial 35). Choice V18.

**Files:**
- Create: `internal/crap/profile.go`
- Test: `internal/crap/profile_test.go`

**Interfaces:**
- Consumes: `position` (task 13).
- Produces: `type block struct { from, to position; stmts int; ran bool }`
  One block of a profile merged over its lines: its span as the profile gives
  it, its number of statements, and whether any of its lines has a count
  above 0 (only whether it ran is read, 6.2).
- Produces: `type profile map[string][]block`
  A profile's blocks by the name it writes for their file, a package's import
  path, a slash and the file's base name; each block once, in the order of its
  first line.
- Produces: `func readProfile(r io.Reader) (profile, error)`
  Reads a profile as a stream, one line at a time, and merges a block's lines
  by its name and span. Errors (6.2, 1 and 2; V18): a first line that is not
  "mode: " and a word, a later line that is not a block, one block given two
  numbers of statements; each names the line's number.
- Produces: `func parseBlockLine(line string) (name string, b block, ok bool)`
  One block line read from its end, since a file's name can hold spaces and
  colons (trial 36): the count, the statements, then the span after the last
  colon, "<line>.<col>,<line>.<col>". False for any other line.

- [ ] **Step 1: Write the failing tests**

`internal/crap/profile_test.go`; `Judge` gives these errors after the profile's path (V27).
```go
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
	for _, line := range []string{"example.com/p/a.go:4.2,4.11 1", "example.com/p/a.go 1 1", "x"} {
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
```

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/crap`
Expected: FAIL to build, starting with `undefined: parseBlockLine` in `profile_test.go`.

- [ ] **Step 3: Write `block`, `profile`, `func readProfile(r io.Reader) (profile, error)` and `func parseBlockLine(line string) (name string, b block, ok bool)` in `internal/crap/profile.go`**

Each with its interface comment from the Interfaces block. `parseBlockLine` cuts the count after
the last space, the statements before it, and the span after the last colon of the rest; each
number is decimal digits alone (a column can be 0, trial 15), the count of any width, `ran` true
when it holds a digit other than `0`; an empty name is no block. `readProfile` merges each line
into its block as it reads, holding no line (the canary's profile is 8.7 MB, section 6.1), with
a `bufio.Scanner` whose buffer may grow to 1 MiB and an index of blocks by name and span; errors:

- an empty input, or a first line other than `mode: ` and one word:
  `line 1: a profile's first line must be its mode line`;
- a later line for which `parseBlockLine` is false: `line <n>: not a block of the profile`;
- a block read before with another number of statements:
  `line <n>: the block <name>:<l>.<c>,<l>.<c> has <s> statements here and <s'> on line <m>`;
- the scanner's error, a line over 1 MiB among them: `line <n>: <the error>`.

- [ ] **Step 4: Run them to see them pass**

Run: `go test ./internal/crap`
Expected: `ok  	github.com/nzneit/gofloor/internal/crap`.

- [ ] **Step 5: Run the gate**

The gate of Global Constraints: forms 1 to 4; form 5 on `internal/crap/profile.go`, printing
nothing; the coverage check before task 18 for its functions; and form 6 in its first form,
ending `Result: PASS` and `Suppressions in this repo: 2`.

- [ ] **Step 6: Commit**

Message file: `Read a coverage profile as a stream, merging the lines of each block`, a blank
line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| `internal/crap/profile.go` an empty profile, a first line that is not its mode line, or a later line that is not a block | aggregate | into Judge's error 1 (6.2; V18), which the check turns into `error` | `TestAProfileWithoutItsModeLine`, `TestAProfileLineThatIsNoBlock` |
| `internal/crap/profile.go` one block given two numbers of statements | aggregate | into Judge's error 2 (6.2) | `TestOneBlockWithTwoNumbersOfStatements` |
| `internal/crap/profile.go` the scanner's error, a line over 1 MiB among them | aggregate | into Judge's error 1, with the line's number | - |

Handlers callers must write: 0
```

```
git add internal/crap/profile.go internal/crap/profile_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 15: `Judge`

Spec: section 4.1 (the files the floor's build compiles); 4.3 (a unit's statements are the
blocks that begin inside it; both releases, trials 6 and 7; a unit with no statement is run in
full); 4.4; 4.5 (the four buckets and their order; a file that does not parse adds nothing; a
judged file the profile does not name, on the target and off it); 5.2 (the messages); 5.3 (what a
suppression silences, and which is reported as unused); 6.2 (the whole section: the interface,
what `Judge` reads, the five errors, the dropped lines, a block with no statement); section 14,
`internal/crap`. Choices V8, V10, V11, V12, V27, V28 and V33.

**Files:**
- Create: `internal/crap/crap.go`, `internal/crap/files.go`
- Create: `internal/crap/testdata/blocks/` (a module, and its profiles recorded under go1.26.0 and
  go1.27.4), `internal/crap/testdata/crlf/` (a module, and its profiles under both releases)
- Test: `internal/crap/judge_test.go`

**Interfaces:**
- Consumes: `unitsOf`, `unit` (its fields `name`, `at`, `from`, `to` and `branches`), `branches`,
  `refused`, `needed`, `position` (task 13); `readProfile`, `profile`, `block` (task 14);
  `suppress.Place`, and `suppress.Places` in the tests (task 10);
  `repo.Module`, `repo.Module.BuildFiles`,
  `repo.Module.Path`, `repo.Module.GoMod.Module`.
- Produces: `type Place = suppress.Place`
  A suppression's place as suppress.Places gives it, so that the check hands
  that list on unchanged (6.2).
- Produces: `type Input struct { Module *repo.Module; Files []string; Profile string; OnTarget bool; Exempt []string; Nolint []Place }`
  What the check has: the module; Files, the slash paths from the module's
  folder of the files the floor's build compiles (TagPlan.Untagged); the
  profile's path, empty when no run started; whether the host is linux/amd64;
  the folders of crap.exempt from the root module's folder; and where a
  suppression names crap (suppress.Places).
- Produces: `type Verdict struct { Findings []Finding; Unused []Place; Unmeasured []Finding; Counts Counts }`
  What the check prints: the refused units no suppression silences, with
  their messages; the suppressions of crap that stand at no judged unit of 5
  branches or more; off the target, the units of 5 branches or more not
  measured there; and the counts of the line. Each list is in file, line,
  column order, and nil when it holds nothing.
- Produces: `type Finding struct { File string; Line, Col int; Message string }`
  One unit to print: its file, absolute; the line and column where it stands;
  and its message, one of the Fixed texts' (5.2, 5.6).
- Produces: `type Counts struct { Judged, Exempt, Generated, LineDirective, OutsideBuild int }`
  The units of the files Judge reads, each counted under the first bucket of
  4.5 that applies, or as judged; a file that does not parse adds nothing.
  Judged includes the units off the target that go to Unmeasured (5.1).
- Produces: `func Judge(in Input) (Verdict, error)`
  Judge reads the Go files of a module that are not test files, and the profile
  of the measuring run, and gives what the check prints. Files names those the
  floor's build compiles. The error is one of 6.2's five; an empty Profile,
  which the check gives when it starts no run, is none.
- Produces: `type moduleFile struct { path, fromRoot, abs string; fset *token.FileSet; file *ast.File; parseErr error }`
  One Go file of a module as read: its slash path from the module's folder,
  from the root module's folder, and its absolute path; its syntax tree with
  comments, or nil with the error when it does not parse.
- Produces: `func readFiles(m *repo.Module, keep func(fromRoot string) bool) ([]moduleFile, error)`
  Reads and parses each of m's BuildFiles that is not a test file and whose
  path from the root module's folder keep accepts, in BuildFiles order. The
  error names a file that cannot be read; one that does not parse is kept with
  its parseErr.
- Produces: `func under(fromRoot, folder string) bool`
  Whether the file at the slash path fromRoot lies below folder at some depth,
  compared by whole path elements with exact case (5.4).
- Produces: `func directiveFiles(f *ast.File) []string`
  The base names the //line and /*line directives of f give, each once, as Go
  writes them into a profile (trial 17); f holds a directive when the list is
  not empty (4.5).

A profile names a judged file `<GoMod.Module>/<path>`, `path` from the module's folder; any other
name is dropped. The tests write `Files` as `TagPlan.Untagged` gives it (task 8's tests hold that).

- [ ] **Step 1: Write the failing tests**

`internal/crap/judge_test.go`. Its helpers: `load(t, files) *repo.Module` adds the `go.mod`
`"module example.com/m\n\ngo 1.26.0\n"` unless `files` holds one, writes them with
`floortest.WriteModule` and gives `repo.Load`'s first module; `at(m, rel)` is
`filepath.Join(m.Dir, filepath.FromSlash(rel))`; `cover(t, lines...)` writes `mode: set`, then
each line after `example.com/m/`, into `cover.out` in a new `t.TempDir()`, and gives its path;
`body(b)` is `"\tif x == <i> {\n\t\treturn <i>\n\t}\n"` for `i` from 1 to `b − 1`, then
`"\treturn 0\n}\n"`; `fn(sig, b)` is `"func " + sig + " {\n" + body(b)`; `src(decls...)` is
`"package p\n\n" + strings.Join(decls, "\n")`, whose first function stands at 3:6 with a block at
`4.2` inside; `five(name)` is `src(fn(name+"(x int) int", 5))`; `judge(t, in, want)` fails,
printing both with `%#v`, unless `Judge(in)` gives no error and a verdict `reflect.DeepEqual` to
`want`.

```go
// gradeAndSum gives the findings of the file of testdata/blocks, or of its copy in testdata/crlf.
func gradeAndSum(file string) []Finding {
	return []Finding{
		{file, 5, 6, "Grade has 9 branches; tests run 2 of its 12 statements and must run at least 5"},
		{file, 29, 6, "Sum has 5 branches; tests run 0 of its 11 statements and must run at least 1"},
	}
}
// TestJudgeAssignsBlocksUnderBothReleases: trials 6, 7 and 10; Sum's literal counts for Sum.
func TestJudgeAssignsBlocksUnderBothReleases(t *testing.T) {
	r, err := repo.Load(filepath.Join("testdata", "blocks"))
	if err != nil {
		t.Fatal(err)
	}
	m := r.Modules[0]
	for _, release := range []string{"go1.26.0", "go1.27.4"} {
		judge(t, Input{Module: m, Files: []string{"b/b.go"}, Profile: at(m, "cover-"+release+".out"), OnTarget: true},
			Verdict{Findings: gradeAndSum(at(m, "b/b.go")), Counts: Counts{Judged: 3}})
	}
}
// TestTheBuckets: each bucket of 4.5, the first that applies; a directive names a file of its own
// folder only, and counts in any column (V33).
func TestTheBuckets(t *testing.T) {
	gen := "// Code generated by x. DO NOT EDIT.\n\n"
	m := load(t, map[string]string{"p/a.go": five("A"), "tools/x.go": five("X"), "tools/gen.go": gen + five("TG"),
		"p/gen.go": gen + five("G"), "p/lined.go": five("Lined") + "\n//line ../other/named.go:1:1\nvar L = 1\n", "p/named.go": five("Named"),
		"q/named.go": five("QNamed"), "p/gl.go": gen + five("GL") + "\n//line ../other/x.go:1:1\nvar GL = 1\n",
		"p/gw_windows.go": gen + five("GW"), "p/lw_windows.go": five("LW") + "\nvar LW = 1 //line ../other/y.go:1:1\n",
		"p/w_windows.go": five("W"), "p/c.go": "package p\n\nimport \"C\"\n\n" + fn("C(x int) int", 5),
		"p/i.go": "//go:build integration\n\n" + five("I"), "p/g.go": "//go:build ignore\n\n" + five("Ig"),
		"p/t.go": "//go:build tools\n\n" + five("T"), "p/cg.go": "//go:build cgo\n\n" + five("Cg")})
	for _, onTarget := range []bool{true, false} {
		judge(t, Input{Module: m, Files: []string{"p/a.go", "p/gen.go", "p/gl.go", "p/lined.go", "p/named.go", "q/named.go", "tools/gen.go", "tools/x.go"},
			Profile: cover(t, "p/a.go:4.2,4.10 9 1", "q/named.go:4.2,4.10 9 1"), OnTarget: onTarget, Exempt: []string{"tools"}},
			Verdict{Counts: Counts{Judged: 2, Exempt: 2, Generated: 3, LineDirective: 3, OutsideBuild: 6}})
	}
}
// TestAJudgedFileTheProfileDoesNotName: 4.5, on the target and off it.
func TestAJudgedFileTheProfileDoesNotName(t *testing.T) {
	m := load(t, map[string]string{"p/five.go": five("Five"), "p/thirty.go": src(fn("Thirty(x int) int", 30)),
		"p/four.go": src(fn("Four(x int) int", 4)), "p/empty.go": src("func Empty() {}\n"), "q/q.go": src(fn("Q(x int) int", 2))})
	in := Input{Module: m, Files: []string{"p/empty.go", "p/five.go", "p/four.go", "p/thirty.go", "q/q.go"},
		Profile: cover(t, "q/q.go:4.2,4.10 1 1"), OnTarget: true}
	judge(t, in, Verdict{Counts: Counts{Judged: 5}, Findings: []Finding{
		{at(m, "p/five.go"), 3, 6, "Five has 5 branches; no test binary wrote coverage for its file"},
		{at(m, "p/thirty.go"), 3, 6, "Thirty has 30 branches; from 30 branches no test clears it: split it"}}})
	in.OnTarget = false
	judge(t, in, Verdict{Counts: Counts{Judged: 5}, Unmeasured: []Finding{
		{at(m, "p/five.go"), 3, 6, "Five has 5 branches; not measured on this host"},
		{at(m, "p/thirty.go"), 3, 6, "Thirty has 30 branches; not measured on this host"}}})
}
// TestAnEmptyProfileIsNoError: what the check gives when it started no run (6.2, error 1).
func TestAnEmptyProfileIsNoError(t *testing.T) {
	m := load(t, map[string]string{"p/five.go": five("Five")})
	judge(t, Input{Module: m, Files: []string{"p/five.go"}, OnTarget: true}, Verdict{Counts: Counts{Judged: 1},
		Findings: []Finding{{at(m, "p/five.go"), 3, 6, "Five has 5 branches; no test binary wrote coverage for its file"}}})
	judge(t, Input{Module: m, Files: []string{"p/five.go"}}, Verdict{Counts: Counts{Judged: 1},
		Unmeasured: []Finding{{at(m, "p/five.go"), 3, 6, "Five has 5 branches; not measured on this host"}}})
}
// TestJudgeMessages: the Fixed texts' three examples, V10, the cap at exactly 30 branches, and
// where a method and a literal stand.
func TestJudgeMessages(t *testing.T) {
	m := load(t, map[string]string{"p/store.go": src(fn("Store(x int) int", 9)), "p/thirty.go": src(fn("Thirty(x int) int", 30)),
		"p/setup.go": src(fn("(s *runState) setUp(x int) int", 25)), "p/validate.go": src(fn("validate(x int) int", 36)),
		"p/one.go": five("One"), "p/lit.go": src("var Lit = " + fn("(x int) int", 5))})
	judge(t, Input{Module: m, Files: []string{"p/lit.go", "p/one.go", "p/setup.go", "p/store.go", "p/thirty.go", "p/validate.go"},
		Profile: cover(t, "p/store.go:4.2,4.10 27 0", "p/setup.go:4.2,4.10 52 1", "p/setup.go:7.2,7.10 13 0",
			"p/validate.go:4.2,4.10 70 1", "p/one.go:4.2,4.10 1 0", "p/lit.go:4.2,4.10 9 0", "p/thirty.go:4.2,4.10 90 90"), OnTarget: true},
		Verdict{Findings: []Finding{
			{at(m, "p/lit.go"), 3, 11, "function literal has 5 branches; tests run 0 of its 9 statements and must run at least 1"},
			{at(m, "p/one.go"), 3, 6, "One has 5 branches; tests run 0 of its 1 statement and must run at least 1"},
			{at(m, "p/setup.go"), 3, 20, "setUp has 25 branches; tests run 52 of its 65 statements and must run at least 53"},
			{at(m, "p/store.go"), 3, 6, "Store has 9 branches; tests run 0 of its 27 statements and must run at least 10"},
			{at(m, "p/thirty.go"), 3, 6, "Thirty has 30 branches; from 30 branches no test clears it: split it"},
			{at(m, "p/validate.go"), 3, 6, "validate has 36 branches; from 30 branches no test clears it: split it"},
		}, Counts: Counts{Judged: 6}})
}
// TestJudgeErrors: errors 1 to 5 of 6.2 in V27's words, each naming the file (error 1's and 2's the
// profile, then the line); the profile is read before the files (V33); no verdict.
func TestJudgeErrors(t *testing.T) {
	m := load(t, map[string]string{"p/a.go": src(fn("A(x int) int", 2), fn("B(x int) int", 2)), // A at line 3, B at 10
		"p/bad.go": "package p\n\nfunc {\n"})
	absent, a := filepath.Join(t.TempDir(), "absent.out"), at(m, "p/a.go")
	check := func(extra, files []string, profile, want string) {
		t.Helper()
		mm := *m
		mm.GoFiles = append(slices.Clone(m.GoFiles), extra...)
		v, err := Judge(Input{Module: &mm, Files: files, Profile: profile, OnTarget: true})
		if err == nil || !strings.Contains(err.Error(), want) || !reflect.DeepEqual(v, Verdict{}) {
			t.Errorf("Judge = %+v, %v; want no verdict and an error holding %q", v, err, want)
		}
	}
	check(nil, []string{"p/a.go"}, absent, absent)
	check(nil, []string{"p/a.go", "p/bad.go"}, absent, absent) // the profile before a parse error
	check(nil, []string{"p/a.go", "p/bad.go"}, "", at(m, "p/bad.go")+":3:")
	check(nil, []string{"p/a.go"}, cover(t, "p/a.go:1.1,1.10 1 0", "p/a.go:4.2,4.10 1 1", "p/a.go:11.2,11.10 1 1"),
		a+":1:1: a block of the profile begins outside every function")
	check(nil, []string{"p/a.go"}, cover(t, "p/a.go:11.2,11.10 1 1"), a+":3:6: A has 2 branches and no block in the profile")
	bad := cover(t, "not a block")
	check(nil, []string{"p/a.go"}, bad, bad+": line 2: not a block of the profile")
	twice := cover(t, "p/a.go:4.2,4.10 1 1", "p/a.go:4.2,4.10 2 1")
	check(nil, []string{"p/a.go"}, twice, twice+": line 3: the block example.com/m/p/a.go:4.2,4.10 has 2 statements here and 1 on line 2")
	if err := os.Mkdir(at(m, "p/c.go"), 0o755); err != nil {
		t.Fatal(err)
	}
	check([]string{"p/c.go"}, []string{"p/a.go"}, "", at(m, "p/c.go")+": not a regular file")
	check([]string{"p/c.go"}, []string{"p/a.go"}, absent, absent) // and before a read error
	if err := os.Symlink("missing.go", at(m, "p/d.go")); err != nil {
		t.Skipf("this system refuses a symbolic link: %v", err)
	}
	check([]string{"p/d.go"}, []string{"p/a.go", "p/d.go"}, "", at(m, "p/d.go"))
}
// TestADroppedLineGivesNothing: a line naming no judged file is dropped, with no error (6.2).
func TestADroppedLineGivesNothing(t *testing.T) {
	m := load(t, map[string]string{"go.mod": "module example.com/m\n\ngo 1.26.0\n\nignore ./ign\n", "ign/i.go": five("I"),
		"p/a.go": five("A"), "p/w_windows.go": five("W"), "tools/t.go": five("T"), "gen/hand.go": five("H"),
		"gen/gen.go": "// Code generated by x. DO NOT EDIT.\n\npackage p\n\n/*line /abs/hand.go:5*/\nvar V = 1\n",
		"sub/go.mod": "module example.com/m/sub\n\ngo 1.26.0\n", "sub/s.go": five("S")})
	judge(t, Input{Module: m, Files: []string{"gen/gen.go", "gen/hand.go", "p/a.go", "tools/t.go"},
		Profile: cover(t, "p/a.go:4.2,4.10 9 0", "p/testdata/x/x.go:3.1,4.2 9 1", "sub/s.go:4.2,4.10 9 1",
			"ign/i.go:4.2,4.10 9 1", "p/grammar.y:10.0,11.0 9 1", "p/w_windows.go:1.1,1.5 9 1",
			"tools/t.go:1.1,1.5 9 1", "gen/hand.go:1.1,1.5 9 1"), // 1.1 lies in no unit: dropped, not error 4
		OnTarget: true, Exempt: []string{"tools"}},
		Verdict{Findings: []Finding{{at(m, "p/a.go"), 3, 6, "A has 5 branches; tests run 0 of its 9 statements and must run at least 1"}},
			Counts: Counts{Judged: 1, Exempt: 1, LineDirective: 1, OutsideBuild: 1}})
}
// TestABlockWithNoStatementIsPassedOver: one that lies in no unit is no error 4 (6.2; V33).
func TestABlockWithNoStatementIsPassedOver(t *testing.T) {
	m := load(t, map[string]string{"p/a.go": five("A")})
	judge(t, Input{Module: m, Files: []string{"p/a.go"}, Profile: cover(t, "p/a.go:1.1,1.10 0 1", "p/a.go:4.2,4.10 9 1"), OnTarget: true},
		Verdict{Counts: Counts{Judged: 1}})
}
// TestAFileThatDoesNotParseOutsideTheJudgedFiles: no error, and nothing counted (4.5; 6.2).
func TestAFileThatDoesNotParseOutsideTheJudgedFiles(t *testing.T) {
	m := load(t, map[string]string{"p/a.go": five("A"), "p/bad_windows.go": "package p\n\nfunc {\n", "tools/bad.go": "package p\n\nfunc {\n"})
	judge(t, Input{Module: m, Files: []string{"p/a.go", "tools/bad.go"}, Profile: cover(t, "p/a.go:4.2,4.10 9 1"),
		OnTarget: true, Exempt: []string{"tools"}}, Verdict{Counts: Counts{Judged: 1}})
}
// TestWhatASuppressionSilences: 5.3 and V11, with the places suppress.Places gives.
func TestWhatASuppressionSilences(t *testing.T) {
	nolint := func(s string) string { return strings.Replace(s, " {\n", " { //nolint:crap // r\n", 1) }
	m := load(t, map[string]string{"p/refused.go": nolint(five("Refused")), "p/unnamed.go": nolint(five("Unnamed")),
		"p/passing.go": nolint(five("Passing")), "p/four.go": nolint(src(fn("Four(x int) int", 4))),
		"p/noline.go": "package p\n\nvar X = 1 //nolint:crap // r\n", "tools/t.go": nolint(five("T")),
		"p/w_windows.go": nolint(five("W")), "p/gen.go": "// Code generated by x. DO NOT EDIT.\n\n" + nolint(five("G"))})
	places, err := suppress.Places(m, "crap")
	if err != nil || len(places) != 7 {
		t.Fatalf("Places = %+v, %v", places, err)
	}
	in := Input{Module: m, Files: []string{"p/four.go", "p/gen.go", "p/noline.go", "p/passing.go", "p/refused.go", "p/unnamed.go", "tools/t.go"},
		Profile:  cover(t, "p/refused.go:4.2,4.10 9 0", "p/passing.go:4.2,4.10 9 1", "p/four.go:4.2,4.10 9 0"),
		OnTarget: true, Exempt: []string{"tools"}, Nolint: places}
	want := Verdict{Unused: []Place{places[0], places[1], places[5], places[6]}, // four, noline, w_windows, tools/t
		Counts: Counts{Judged: 4, Exempt: 1, Generated: 1, OutsideBuild: 1}}
	judge(t, in, want)
	in.OnTarget = false
	want.Unmeasured = []Finding{{at(m, "p/unnamed.go"), 3, 6, "Unnamed has 5 branches; not measured on this host"}}
	judge(t, in, want)
}
// TestASuppressionOnASignatureOfSeveralLines (Review Focus 3): only the name's line counts.
func TestASuppressionOnASignatureOfSeveralLines(t *testing.T) {
	m := load(t, map[string]string{"p/long.go": "package p\n\nfunc Long( //nolint:crap // r\n\tx int,\n\ty int,\n) int { //nolint:crap // r\n" + body(5)})
	places, err := suppress.Places(m, "crap")
	if err != nil || len(places) != 2 || places[0].Line != 3 || places[1].Line != 6 {
		t.Fatalf("Places = %+v, %v", places, err)
	}
	judge(t, Input{Module: m, Files: []string{"p/long.go"}, Profile: cover(t, "p/long.go:7.2,7.10 9 0"), OnTarget: true, Nolint: places},
		Verdict{Unused: places[1:], Counts: Counts{Judged: 1}})
}
// TestAPlaceSilencesEveryFindingAtItsLine: two units on one line and one place there; both are
// refused without it and neither with it (5.3).
func TestAPlaceSilencesEveryFindingAtItsLine(t *testing.T) {
	decl := func(name string) string {
		return "func " + name + "(x int) int { if x == 1 || x == 2 || x == 3 || x == 4 { return 1 }; return 0 }"
	}
	m := load(t, map[string]string{"p/a.go": "package p\n\n" + decl("A") + "; " + decl("B") + " //nolint:crap // r\n"})
	file, msg := at(m, "p/a.go"), " has 5 branches; no test binary wrote coverage for its file"
	in := Input{Module: m, Files: []string{"p/a.go"}, OnTarget: true}
	judge(t, in, Verdict{Findings: []Finding{{file, 3, 6, "A" + msg}, {file, 3, 92, "B" + msg}}, Counts: Counts{Judged: 2}})
	in.Nolint = []Place{{File: file, Line: 3, Col: 172, Text: "//nolint:crap // r"}}
	judge(t, in, Verdict{Counts: Counts{Judged: 2}})
}
// TestAPlaceSilencesOnlyItsOwnFile: a place at line 3 of one file leaves the finding at line 3 of another.
func TestAPlaceSilencesOnlyItsOwnFile(t *testing.T) {
	m := load(t, map[string]string{"p/a.go": five("A"), "p/b.go": five("B")})
	places := []Place{{File: at(m, "p/a.go"), Line: 3, Col: 30, Text: "//nolint:crap // r"}}
	judge(t, Input{Module: m, Files: []string{"p/a.go", "p/b.go"}, OnTarget: true, Nolint: places},
		Verdict{Counts: Counts{Judged: 2}, Findings: []Finding{{at(m, "p/b.go"), 3, 6, "B has 5 branches; no test binary wrote coverage for its file"}}})
}
// TestARefusedUnitOffTheTargetIsStillAFinding: a file the profile names is measured on every host (5.6).
func TestARefusedUnitOffTheTargetIsStillAFinding(t *testing.T) {
	m := load(t, map[string]string{"p/five.go": five("Five")})
	judge(t, Input{Module: m, Files: []string{"p/five.go"}, Profile: cover(t, "p/five.go:4.2,4.10 9 0")},
		Verdict{Counts: Counts{Judged: 1}, Findings: []Finding{{at(m, "p/five.go"), 3, 6, "Five has 5 branches; tests run 0 of its 9 statements and must run at least 1"}}})
}
// TestJudgeOfANestedModule: Files and the profile's names are the module's own, Exempt is from the root's folder.
func TestJudgeOfANestedModule(t *testing.T) {
	r, err := repo.Load(floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/m\n\ngo 1.26.0\n",
		"sub/go.mod": "module example.com/m/sub\n\ngo 1.26.0\n", "sub/s.go": five("S"), "sub/tools/t.go": five("T")}))
	if err != nil || len(r.Modules) != 2 {
		t.Fatalf("Load = %+v, %v", r, err)
	}
	m := r.Modules[1]
	judge(t, Input{Module: m, Files: []string{"s.go", "tools/t.go"}, OnTarget: true, Exempt: []string{"sub/tools"},
		Profile: cover(t, "sub/s.go:4.2,4.10 9 0", "sub/tools/t.go:4.2,4.10 9 0")},
		Verdict{Findings: []Finding{{at(m, "s.go"), 3, 6, "S has 5 branches; tests run 0 of its 9 statements and must run at least 1"}},
			Counts: Counts{Judged: 1, Exempt: 1}})
}
// TestAFileWithCRLFLineEnds (Review Focus 4): with LF and with CRLF ends, the same verdict.
func TestAFileWithCRLFLineEnds(t *testing.T) {
	gomod, err1 := os.ReadFile(filepath.Join("testdata", "crlf", "go.mod"))
	lf, err2 := os.ReadFile(filepath.Join("testdata", "crlf", "c", "c.go"))
	if err1 != nil || err2 != nil {
		t.Fatal(err1, err2)
	}
	crlf := strings.ReplaceAll(string(lf), "\n", "\r\n")
	lfSet, lfFile := parse(t, string(lf))
	crlfSet, crlfFile := parse(t, crlf)
	if a, b := unitsOf(lfSet, lfFile), unitsOf(crlfSet, crlfFile); len(a) != 3 || !slices.Equal(a, b) {
		t.Errorf("units with LF %+v, with CRLF %+v", a, b)
	}
	for _, text := range []string{string(lf), crlf} {
		m := load(t, map[string]string{"go.mod": string(gomod), "c/c.go": text})
		for _, release := range []string{"go1.26.0", "go1.27.4"} {
			judge(t, Input{Module: m, Files: []string{"c/c.go"}, Profile: filepath.Join("testdata", "crlf", "cover-"+release+".out"), OnTarget: true},
				Verdict{Findings: gradeAndSum(at(m, "c/c.go")), Counts: Counts{Judged: 3}})
		}
	}
}
// TestTheVerdictIsInOrder: file, line and column, whatever order the files and places come in.
func TestTheVerdictIsInOrder(t *testing.T) {
	two := src(fn("F(x int) int", 5), fn("G(x int) int", 5)) // F at line 3, G at line 19
	m := load(t, map[string]string{"p/a.go": two, "p/b.go": two})
	slices.Reverse(m.GoFiles)
	pa, pb := at(m, "p/a.go"), at(m, "p/b.go")
	in := Input{Module: m, Files: []string{"p/a.go", "p/b.go"}, OnTarget: true,
		Nolint: []Place{{File: pb, Line: 2, Col: 20}, {File: pb, Line: 2, Col: 10}, {File: pa, Line: 2, Col: 1}}}
	unused := []Place{{File: pa, Line: 2, Col: 1}, {File: pb, Line: 2, Col: 10}, {File: pb, Line: 2, Col: 20}}
	msg := " has 5 branches; no test binary wrote coverage for its file"
	judge(t, in, Verdict{Findings: []Finding{{pa, 3, 6, "F" + msg}, {pa, 19, 6, "G" + msg}, {pb, 3, 6, "F" + msg}, {pb, 19, 6, "G" + msg}},
		Unused: unused, Counts: Counts{Judged: 4}})
	in.OnTarget = false
	msg = " has 5 branches; not measured on this host"
	judge(t, in, Verdict{Unmeasured: []Finding{{pa, 3, 6, "F" + msg}, {pa, 19, 6, "G" + msg}, {pb, 3, 6, "F" + msg}, {pb, 19, 6, "G" + msg}},
		Unused: unused, Counts: Counts{Judged: 4}})
}
```

- [ ] **Step 2: Write the two modules whose profiles are recorded**

`internal/crap/testdata/blocks/`: `go.mod` is `module example.com/blocks`, a blank line and
`go 1.26.0`; `b/b_test.go` holds `TestGrade`, which calls `Empty()` and fails unless `Grade(-1)`
is `"negative"`; `b/b.go` is, line for line:

```go
// Package b holds functions whose blocks go1.26.0 and go1.27.4 place apart.
package b

// Grade has 9 branches; its test runs the first if alone.
func Grade(n int) string {
	if n < 0 {
		return "negative"
	}
	switch {
	case n == 0:
		return "zero"
	case n < 10:
		return "small"
	case n < 100:
		return "medium"
	case n < 1000:
		return "large"
	}
	for i := 0; i < n%7; i++ {
		n -= i
	}
	if n%2 == 0 && n > 5000 {
		return "even"
	}
	return "huge"
}

// Sum has 5 branches, 2 of them in the literal it holds; no test runs it.
func Sum(xs []int) int {
	total := 0
	add := func(x int) {
		if x > 0 {
			total += x
		}
		if x > 100 {
			total++
		}
	}
	for _, x := range xs {
		add(x)
	}
	if total > 1000 {
		return 1000
	}
	return total
}

// Empty has a body with no statement.
func Empty() {}

// usage spans two lines, so that a copy with CRLF ends holds a carriage return inside it.
const usage = `grade: n
  n is a whole number`
```

`internal/crap/testdata/crlf/` is that module as `example.com/crlf`, its folder `c` holding `b.go`
and `b_test.go` as `c.go` and `c_test.go` in `package c`; both are committed with LF ends.

- [ ] **Step 3: Record the four profiles**

From the repository root, `<repo>` its absolute path and `<scratch>` a folder outside it:

```
cp -r internal/crap/testdata/blocks internal/crap/testdata/crlf <scratch>
sed -i 's/$/\r/' <scratch>/crlf/c/c.go
cd <scratch>/blocks
env GOTOOLCHAIN=go1.26.0 GOPROXY=off CGO_ENABLED=0 go test -count=1 -coverpkg=./... -coverprofile=<repo>/internal/crap/testdata/blocks/cover-go1.26.0.out ./...
env GOTOOLCHAIN=go1.27.4 GOPROXY=off CGO_ENABLED=0 go test -count=1 -coverpkg=./... -coverprofile=<repo>/internal/crap/testdata/blocks/cover-go1.27.4.out ./...
cd <scratch>/crlf
env GOTOOLCHAIN=go1.26.0 GOPROXY=off CGO_ENABLED=0 go test -count=1 -coverpkg=./... -coverprofile=<repo>/internal/crap/testdata/crlf/cover-go1.26.0.out ./...
env GOTOOLCHAIN=go1.27.4 GOPROXY=off CGO_ENABLED=0 go test -count=1 -coverpkg=./... -coverprofile=<repo>/internal/crap/testdata/crlf/cover-go1.27.4.out ./...
```

Expected: each run prints `ok` and `coverage: 8.7% of statements in ./...`; each profile has 24
lines, `Grade`'s first block at `5.26` under go1.26.0 and `6.2` under go1.27.4 (trial 6). This
plan's author got the LF file's profiles from the CRLF copy, byte for byte; if the executor does
not, the test holds what the executor gets, and the task's report says how they differ.

- [ ] **Step 4: Run them to see them fail**

Run: `go test ./internal/crap`
Expected: FAIL to build: `undefined: Input`, `Verdict` and `Finding` in `judge_test.go`.

- [ ] **Step 5: Write `moduleFile`, `func readFiles(m *repo.Module, keep func(fromRoot string) bool) ([]moduleFile, error)`, `func under(fromRoot, folder string) bool` and `func directiveFiles(f *ast.File) []string` in `internal/crap/files.go`**

Each with its interface comment from the Interfaces block. `readFiles` shares one `token.FileSet`
per call, `fromRoot` being `path.Join(m.Path, path)`; as `suppress.Scan` does, it asks `os.Lstat`,
follows a link with `os.Stat` and refuses a file that is not regular with
`<abs>: not a regular file` (a named pipe would never return), then calls `os.ReadFile` (its error
as it is) and `parser.ParseFile(fset, abs, content, parser.ParseComments)`. `under` is
`strings.HasPrefix(fromRoot, folder+"/")`. `directiveFiles` takes each comment beginning `//line `
or `/*line `, in any column, as `suppress` does: its name runs from that prefix to the last colon
(before `*/`), less a further `:<digits>` (`name:line:col`); the base is its `path.Base`.

- [ ] **Step 6: Write `type Place = suppress.Place`, `Input`, `Verdict`, `Finding`, `Counts` and `func Judge(in Input) (Verdict, error)` in `internal/crap/crap.go`**

Each with its interface comment from the Interfaces block, the fields as it gives them (V28).
`Judge` is a short function of calls, not the seven steps below in one body, which counts about 40
branches by gocyclo where V1 allows 20: cut it by its steps into parts of at most 20 branches each,
such as the profile (1), the buckets (2 and 3), the assignment of blocks (4), the grading of a unit
(5) and the silencing and the order (6 and 7). They are in no Interfaces block, and no test names
them. `Judge`, in this order (sections 4.3 to 4.5, 5.2, 5.3 and 6.2):

1. With `Profile` not empty, open it and `readProfile` it: an error of opening as it is, one of
   `readProfile` after the profile's path and `: ` (errors 1 and 2).
2. `readFiles` with a `keep` that takes every file; its error is error 3. For each file that
   parses, join each name `directiveFiles` gives to the file's folder.
3. Each file goes to the first bucket that applies, its units (`unitsOf`) added to that count:
   below a folder of `Exempt` (a file that does not parse adds nothing); else, not parsing, it
   is error 3 (the parser's error) when in `Files` and adds nothing when not; generated
   (`ast.IsGenerated`); holds a directive or is named in step 2 (`LineDirective`); not in
   `Files` (`OutsideBuild`); else judged (`Judged`).
4. A judged file is named when the profile holds its name. Each of its blocks with a statement
   goes to the unit whose span holds its `from`, else error 4, `<abs>:<line>:<col>: a block of
   the profile begins outside every function` at that `from`; a block with no statement is
   passed over. A unit's `s` and `r` sum its blocks' statements and those of the blocks that ran.
5. A judged unit of a named file with `s` 0 and more than one branch is error 5,
   `<abs>:<line>:<col>: <name> has <b> branches and no block in the profile`; else
   `refused(b, s, r)` gives a finding with the Fixed texts' message, the cap's from 30 branches,
   below it the one with `needed(b, s)` (`statement` for one, V10). Of a file not named (every
   file when `Profile` is empty): below 5 branches nothing; on the target the cap's message from
   30 and `no test binary wrote coverage for its file` below; off it a finding of `Unmeasured`,
   `<name> has <b> branches; not measured on this host`.
6. A place of `Nolint` silences the findings of `Findings` at its `File` and `Line`, never those
   of `Unmeasured` (V11); it is `Unused` unless a judged unit of 5 branches or more stands there.
7. `Findings`, `Unmeasured` and `Unused` are sorted by file, then line, then column.

- [ ] **Step 7: Run them to see them pass**

Run: `go test ./internal/crap`, then `env GOTOOLCHAIN=go1.26.0 go test ./internal/crap`
Expected: `ok  	github.com/nzneit/gofloor/internal/crap` from both.

- [ ] **Step 8: Run the gate**

The gate of Global Constraints: forms 1 to 4, `gofmt -l` reading the testdata too; form 5 on
`crap.go` and `files.go` of `internal/crap`; the coverage check before task 18 for their
functions; and form 6 in its first form, ending `Result: PASS` and `Suppressions in this repo: 2`.

- [ ] **Step 9: Commit**

Message file: `Add Judge, which gives what the check crap prints from a module and its profile`, a
blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| `internal/crap/crap.go` `Judge`'s error, any of errors 1 to 5 of 6.2 (V27) | expose | the check `crap` gives `error`, noted `the coverage or the files could not be read`, exit code 2 (5.6): no verdict it could give is sure | `TestJudgeErrors` |
| `internal/crap/files.go` a file that cannot be read, or is not a regular file | aggregate | into Judge's error 3 and Exempt's error | `TestJudgeErrors` |
| `internal/crap/files.go` a file that does not parse | represent | kept with its parseErr: error 3 in Files outside every exempt folder, nothing elsewhere (4.5; 6.2) | `TestAFileThatDoesNotParseOutsideTheJudgedFiles` |
| `internal/crap/crap.go` an empty Profile; a profile line naming no judged file; a block with no statement | define-out | a profile naming no file, given when no run started; a line that can only withhold coverage, dropped; a block that adds nothing and is never error 4 (6.2; trial 10) | `TestAnEmptyProfileIsNoError`, `TestADroppedLineGivesNothing`, `TestJudgeAssignsBlocksUnderBothReleases`, `TestABlockWithNoStatementIsPassedOver` |

Handlers callers must write: 1
```

```
git add internal/crap/crap.go internal/crap/files.go internal/crap/judge_test.go internal/crap/testdata
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 16: `Exempt`

Spec: section 5.4 (the count of the listing: every unit of 4.1 at or below the folder, in the
files `Judge` reads, over all modules; a file that does not parse adds nothing; one that cannot be
read stops the run); section 6.2 ("`Judge` and `Exempt` each parse the files they read once"; the
counts agree); section 7.4, "the counts of `Exempt` against those of `Judge`, a nested module and
a file that does not parse included". Choice V13.

**Files:**
- Create: `internal/crap/exempt.go`
- Test: `internal/crap/exempt_test.go`

**Interfaces:**
- Consumes: `readFiles`, `under`, `unitsOf` (tasks 13 and 15); `Judge`, `Input` (task 15).
- Produces: `func Exempt(m *repo.Module, folders []string) (map[string]int, error)`
  Exempt counts the functions at or below each exempt folder, for the listing:
  one entry for each of folders, from the root module's folder, with the units
  of m's Go files that are not test files below it, whatever their bucket; a
  file that does not parse adds nothing. Reads only those files (V13). The
  error names a file that cannot be read.

- [ ] **Step 1: Write the failing tests**

`internal/crap/exempt_test.go`, with the helpers of `judge_test.go` (task 15):

```go
// withProofs writes a root module example.com/m and a nested module proofs: 4 units below tools
// (a file that does not parse and a test file add none), 1 below p and 1 below pkg, 3 in proofs.
func withProofs(t *testing.T) (root, proofs *repo.Module) {
	t.Helper()
	two := src(fn("F(x int) int", 2), "var V = func() {}\n")
	r, err := repo.Load(floortest.WriteModule(t, map[string]string{"go.mod": "module example.com/m\n\ngo 1.26.0\n",
		"p/a.go": src(fn("A(x int) int", 2)), "pkg/z.go": src(fn("Z(x int) int", 2)), "tools/x.go": two, "tools/x_windows.go": src(fn("W(x int) int", 2)),
		"tools/sub/y.go": src(fn("Y(x int) int", 2)), "tools/bad.go": "package p\n\nfunc {\n", "tools/x_test.go": two,
		"proofs/go.mod": "module example.com/m/proofs\n\ngo 1.26.0\n", "proofs/main.go": two, "proofs/cmd/c.go": src(fn("C(x int) int", 2))}))
	if err != nil || len(r.Modules) != 2 {
		t.Fatalf("Load = %+v, %v", r, err)
	}
	return r.Modules[0], r.Modules[1]
}
// dangling makes rel, among m's files, a link to no file, and gives its path.
func dangling(t *testing.T, m *repo.Module, rel string) string {
	t.Helper()
	if err := os.Symlink("missing.go", at(m, rel)); err != nil {
		t.Skipf("this system refuses a symbolic link: %v", err)
	}
	m.GoFiles = append(m.GoFiles, rel)
	return at(m, rel)
}
// TestExemptAgreesWithJudge: the count of the listing is the count of the line (6.2).
func TestExemptAgreesWithJudge(t *testing.T) {
	agree := func(m *repo.Module, folder string, files []string, want int) {
		n, err := Exempt(m, []string{folder})
		v, jerr := Judge(Input{Module: m, Files: files, OnTarget: true, Exempt: []string{folder}})
		if err != nil || jerr != nil || n[folder] != want || v.Counts.Exempt != want {
			t.Errorf("%s: Exempt %v, %v; Judge %+v, %v; want %d", folder, n, err, v.Counts, jerr, want)
		}
	}
	root, proofs := withProofs(t)
	agree(root, "tools", []string{"p/a.go", "pkg/z.go", "tools/bad.go", "tools/sub/y.go", "tools/x.go"}, 4)
	agree(proofs, "proofs", []string{"cmd/c.go", "main.go"}, 3)
}
// TestExemptCountsEachFolder: one entry for each folder, 0 for one that holds no unit (V13), and
// for one that differs from a folder by case alone (5.4).
func TestExemptCountsEachFolder(t *testing.T) {
	root, _ := withProofs(t)
	got, err := Exempt(root, []string{"tools", "p", "proofs", "Tools"})
	if want := map[string]int{"tools": 4, "p": 1, "proofs": 0, "Tools": 0}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Exempt = %v, %v", got, err)
	}
}
// TestExemptWithNoFolderReadsNothing: V13; a file outside every folder is not read.
func TestExemptWithNoFolderReadsNothing(t *testing.T) {
	root, _ := withProofs(t)
	dangling(t, root, "p/b.go")
	if got, err := Exempt(root, nil); err != nil || len(got) != 0 {
		t.Errorf("Exempt with no folder = %v, %v", got, err)
	}
	if got, err := Exempt(root, []string{"tools"}); err != nil || !reflect.DeepEqual(got, map[string]int{"tools": 4}) {
		t.Errorf("Exempt of tools = %v, %v", got, err)
	}
}
// TestExemptStopsOnAFileItCannotRead: the run stops before the checks (5.4).
func TestExemptStopsOnAFileItCannotRead(t *testing.T) {
	root, _ := withProofs(t)
	link := dangling(t, root, "tools/b.go")
	if got, err := Exempt(root, []string{"tools"}); err == nil || !strings.Contains(err.Error(), link) || got != nil {
		t.Errorf("Exempt = %v, %v", got, err)
	}
}
```

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/crap`
Expected: FAIL to build, starting with `undefined: Exempt` in `internal/crap/exempt_test.go`.

- [ ] **Step 3: Write `func Exempt(m *repo.Module, folders []string) (map[string]int, error)` in `internal/crap/exempt.go`**

With its interface comment from the Interfaces block; the folders come checked by
`settings.CheckExempt`. The map holds each folder at 0 first; with no folder it is empty and
nothing is read. `readFiles`' `keep` takes a file `under` a folder, and each file that parses
adds its units to that folder; on an error the map is nil.

- [ ] **Step 4: Run them to see them pass**

Run: `go test ./internal/crap`
Expected: `ok  	github.com/nzneit/gofloor/internal/crap`.

- [ ] **Step 5: Run the gate**

The gate of Global Constraints: forms 1 to 4; form 5 on `internal/crap/exempt.go`, printing
nothing; the coverage check before task 18 for its functions; and form 6 in its first form,
ending `Result: PASS` and `Suppressions in this repo: 2`.

- [ ] **Step 6: Commit**

Message file: `Add Exempt, which counts the functions below each exempt folder as Judge does`,
a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| `internal/crap/exempt.go` a file below a folder that cannot be read | expose | the command stops with exit code 2 before the checks, `exempt functions could not be counted: <err>` (5.4; V14) | `TestExemptStopsOnAFileItCannotRead` |
| `internal/crap/exempt.go` a file below a folder that does not parse | define-out | adds nothing to the count (5.4) | `TestExemptAgreesWithJudge` |

Handlers callers must write: 1
```

```
git add internal/crap/exempt.go internal/crap/exempt_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```
