# Tasks 8 to 12: one operation each in `repo`, `runner`, `suppress`, `settings` and `report`

Read `README.md` first. Spec: sections 4.1, 5.3, 5.4, 5.5, 5.6, 6.2, 6.4 and 7.4; section 14
(`internal/settings`, `internal/suppress`, `internal/report`); the README's Alternatives for
`internal/repo` and `internal/runner`. Choices V3, V8, V12, V15, V17, V26, V29.

None of these needs the check `crap` or the row; the five can be done in any order, after stage 1.
Each adds Go code, so its gate includes the coverage check of V1.

This plan's writer ran every test below on a copy of the packages at `948280b`, with code written
as the steps say: each failed as its step 2 says, then passed; `gofmt -l` and `go vet` were silent.
In V1's coverage check a function of at most 4 branches passes at any percentage (section 4.4).

### Task 8: `TagPlan.Untagged`

Spec: section 4.1 (the files the floor's build compiles: not test files, compiled for linux/amd64
with cgo off and none of the discovered tags); section 6.2 (`Files` comes from `in.Tags`, and "a
file Go cannot judge" counts as one); section 7.4, `repo`.

**Files:**
- Modify: `internal/repo/tags.go`
- Test: `internal/repo/tags_test.go`

**Interfaces:**
- Consumes: `TagPlan`'s `Sets` and `Compiles`, as `DiscoverTags` fills them.
- Produces: `func (p TagPlan) Untagged() []string`
  The sorted slash paths, from the module's folder, of the files the floor's
  build compiles: each file of Compiles that is not a test file and whose first
  set is Sets[0] while Sets[0] is the empty set; a file Go cannot judge, such as
  one whose build line does not parse, is among them. Nil when no file compiles
  with no tag. Reads no file.

Task 3 comes first: it cuts `DiscoverTags` here. The tests use `loadModule`, as the others do,
and a build line that does not parse makes the file one that Go cannot judge, which `tags.go`'s
comments describe: it compiles under the empty set alone.

- [ ] **Step 1: Write the failing tests** at the end of `internal/repo/tags_test.go`

```go
// untaggedOf gives Untagged of the plan that DiscoverTags makes, under go1.27.3, for a module of files.
func untaggedOf(t *testing.T, files map[string]string) []string {
	t.Helper()
	plan, err := DiscoverTags(loadModule(t, files), "go1.27.3")
	if err != nil {
		t.Fatal(err)
	}
	return plan.Untagged()
}

func TestUntaggedWithADiscoveredTag(t *testing.T) {
	got := untaggedOf(t, map[string]string{
		"a.go": "package p\n", "b_linux.go": "package p\n", "c.go": "//go:build integration\n\npackage p\n",
		"d.go": "//go:build !race\n\npackage p\n", "e.go": "package p\n\nimport \"C\"\n", "f_windows.go": "package p\n",
		"g.go": "//go:build ignore\n\npackage p\n", "h.go": "//go:build tools\n\npackage p\n",
		"i.go": "//go:build cgo\n\npackage p\n", "a_test.go": "package p\n",
		"j.go": "//go:build cluster &&\n\npackage p\n", // a build line Go cannot parse: a file Go cannot judge
	})
	if want := []string{"a.go", "b_linux.go", "d.go", "j.go"}; !slices.Equal(got, want) {
		t.Errorf("Untagged() = %q, want %q", got, want)
	}
}

func TestUntaggedWithNoDiscoveredTag(t *testing.T) {
	got := untaggedOf(t, map[string]string{"a.go": "package p\n", "sub/b.go": "package sub\n", "a_test.go": "package p\n"})
	if want := []string{"a.go", "sub/b.go"}; !slices.Equal(got, want) {
		t.Errorf("Untagged() = %q, want %q", got, want)
	}
}

func TestUntaggedWhenEveryFileNeedsATag(t *testing.T) {
	got := untaggedOf(t, map[string]string{"a.go": "//go:build integration\n\npackage p\n", "b.go": "//go:build integration\n\npackage p\n"})
	if zero := (TagPlan{}).Untagged(); got != nil || zero != nil {
		t.Errorf("Untagged() = %q, and %q for the zero TagPlan; want nil for both", got, zero)
	}
}
```

- [ ] **Step 2: Run `go test -run '^TestUntagged' ./internal/repo/` to see them fail**
  The build fails with `plan.Untagged undefined (type TagPlan has no field or method Untagged)`.

- [ ] **Step 3: Implement `func (p TagPlan) Untagged() []string` in `internal/repo/tags.go`**

After `DiscoverTags` and its parts, with its interface comment from the Interfaces block. Nil
unless `Sets` has a first set and it is empty; then one pass over `Compiles` keeps each file whose
first index is 0 and whose name does not end in `_test.go`, and `slices.Sort` orders them.

- [ ] **Step 4: Run `go test ./internal/repo/` to see them pass:** `ok` for the package.

- [ ] **Step 5: Run the gate** of Global Constraints, forms 1 to 6, form 6 as for tasks 1 to 17
  (`check build lint`, `Result: PASS`, `Suppressions in this repo: 2`). Form 5 on
  `internal/repo/tags.go` prints only `29 repo PlanHost internal/repo/tags.go:<line>:1` and exits 1
  for it: task 3 leaves no other function there above 20. The coverage check of V1: `Untagged`.

- [ ] **Step 6: Commit:** `git add internal/repo/tags.go internal/repo/tags_test.go`, then the
  commit command of Global Constraints, the message file holding `Give the tag plan the files the
  floor's build compiles with no tag`, a blank line, and:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| `TagPlan.Untagged` with no set, or a first set that is not empty | define-out | no file then compiles with no tag, and nil is that empty list, which the check reads as no file judged | `TestUntaggedWhenEveryFileNeedsATag` |

Handlers callers must write: 0
```

### Task 9: A check is `not run` when a check it lists was

Spec: section 5.5 (the new rule of the runner, applied after its own test for a module with no
packages, changing no line of 0.1; the first cause that applies; `test` that could not run or is a
gap; the row `test` switched off); section 6.4, `runner`; section 7.4, `runner`. The README's
Alternatives, `internal/runner`.

**Files:**
- Modify: `internal/runner/runner.go`, `internal/checks/check.go` (the comment of `Check`)
- Test: `internal/runner/runner_test.go`

**Interfaces:**
- Consumes: `checks.Check`'s `After` and `StopNote`; `checks.Result`'s `Outcome` and `Note`.
- Produces: `func stoppedBy(c checks.Check, all []checks.Check, done []CheckRun) (string, bool)`
  The note that keeps c from running, and whether there is one: that of the
  earliest check in run order that c.After lists and that gave Fail, its
  StopNote, or was not run, its own Note (5.5). done holds the results of the
  checks before c, in the order of all; a listed check not in done is passed
  over, as a switched-off check must be.
- Produces: `type Check struct { Name string; NeedsPackages, NeedsDependencies bool; After []string; StopNote string; Run func(ctx context.Context, in Input) Result; Fix func(ctx context.Context, in Input) Result }`
  Unchanged in its fields (6.4). Its comment gains the rule: a Fail of a check
  in After, in the same module, makes it not run with that check's StopNote,
  and a not run of one makes it not run with that check's note, after the
  runner's test for a module with no packages; a named run adds the checks of
  After first.

`stoppedBy` exists and gives only the `StopNote` of a listed check that failed; this task changes
its body and comment. `runModule`'s switch stays: a failed fetch, then `c.NeedsPackages &&
len(tags.Sets) == 0`, then `stoppedBy`'s stop, so the rule comes after the no-packages test (5.5).

- [ ] **Step 1: Write the failing tests** in `internal/runner/runner_test.go`

In `floor`, the stand-in `test` gets the stop note `"the tests failed"`, the stand-in
`mk("crap", true, true, "", "test")` follows it, and the comment's first sentence becomes `floor
gives stand-ins for the seven checks, in order, with the relations that section 5 and the crap
design's section 5.5 give them.` `TestAModuleWithoutPackages`'s list of names gains `"crap"` after
`"test"`. `TestAnAfterEntryNotInTheRunIsPassedOver` also runs `[]checks.Check{cs[0], cs[6]}`, tidy
and crap with the row `test` off, and fails unless `*runs["crap"] == 1`. At the end of the file:

```go
// TestACheckIsNotRunWhenACheckItListsWasNotRun: for each note of a test not run, crap is not run with it (5.5).
func TestACheckIsNotRunWhenACheckItListsWasNotRun(t *testing.T) {
	for note, outs := range map[string]map[string]checks.Outcome{
		checks.NoPackages:          nil,
		"a compromised dependency": {"compromised": checks.Fail},
		"the build failed":         {"build": checks.Fail},
	} {
		t.Run(note, func(t *testing.T) {
			cs, runs := floor(outs)
			if note == checks.NoPackages {
				cs[5].Run = func(context.Context, checks.Input) checks.Result {
					return checks.Result{Outcome: checks.NotRun, Note: checks.NoPackages}
				}
			}
			got := outcomes(run(t, cs, module(t, ".", "1.27.3", "main.go")), 0)
			if got["test"] != "not run|"+note || got["crap"] != "not run|"+note || *runs["crap"] != 0 {
				t.Errorf("test %q, crap %q, crap ran %d times", got["test"], got["crap"], *runs["crap"])
			}
		})
	}
}

func TestTheTestsFailedStopsTheCheckThatListsTest(t *testing.T) {
	cs, runs := floor(map[string]checks.Outcome{"test": checks.Fail})
	if got := outcomes(run(t, cs, module(t, ".", "1.27.3", "main.go")), 0)["crap"]; got != "not run|the tests failed" || *runs["crap"] != 0 {
		t.Errorf("crap: %q, %d runs", got, *runs["crap"])
	}
}

func TestACheckRunsAfterAListedCheckThatCouldNotRun(t *testing.T) {
	for _, o := range []checks.Outcome{checks.Error, checks.Gap} {
		cs, runs := floor(map[string]checks.Outcome{"test": o})
		if got := outcomes(run(t, cs, module(t, ".", "1.27.3", "main.go")), 0)["crap"]; got != "ok|" || *runs["crap"] != 1 {
			t.Errorf("test %v: crap %q, %d runs", o, got, *runs["crap"])
		}
	}
}
```

- [ ] **Step 2: Run `go test ./internal/runner/` to see them fail**
  FAIL from `TestACheckIsNotRunWhenACheckItListsWasNotRun` alone, each subtest printing `crap "ok|",
  crap ran 1 times`; the rest pass: a `FAIL` stopped a check already, an error or a gap never did.

- [ ] **Step 3: Change the body of `stoppedBy` in `internal/runner/runner.go`**

`func stoppedBy(c checks.Check, all []checks.Check, done []CheckRun) (string, bool)`, with its
interface comment from the Interfaces block in place of today's. For each result `d` of `done`,
in order, whose name `c.After` holds: `FAIL` gives `all[i].StopNote` and `not run` gives
`d.Result.Note`; the first such result decides.

- [ ] **Step 4: Change the comments of `Check` and of the package**

In `internal/checks/check.go`, in the comment of `Check`, the sentence `A FAIL of a check in
After, in the same module, makes it not run, and a named run adds those first.` (the second
sentence; the first, `Check is one check.`, stays) becomes `A FAIL of a check in After, in the same
module, makes it not run with that check's StopNote, and a not run of one makes it not run with
that check's note, after the runner's test for a module with no packages; a named run adds the
checks of After first.` Rewrap the comment at 80 columns. In `runner.go` the package comment's
"where rules 1, 2, 7 and 12 of section 5 say" becomes "where rules 1, 2, 7 and 12 of section 5
say, and where a check it lists was not run".

- [ ] **Step 5: Run `go test ./internal/runner/ ./internal/checks/` to see them pass:** both `ok`.

- [ ] **Step 6: Run the gate** of Global Constraints, forms 1 to 6, form 6 as for tasks 1 to 17.
  Form 5 on `internal/runner/runner.go` and `internal/checks/check.go` prints nothing and exits 0.
  The coverage check of V1: `stoppedBy`.

- [ ] **Step 7: Commit:** `git add internal/runner/runner.go internal/runner/runner_test.go
  internal/checks/check.go`, then the commit command of Global Constraints, the message file holding
  `Keep a check from running when a check it lists was not run, with that check's note`, a blank
  line, and:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| `stoppedBy`: a listed check that was not run | aggregate | folded into the existing stop: not run with that check's note, as a failed one gives its StopNote | `TestACheckIsNotRunWhenACheckItListsWasNotRun` |

Handlers callers must write: 0
```

### Task 10: `suppress.Places` and the name `crap`

Spec: section 5.3 (the name accepted while the ledger holds the row and refused as today when it
is off; every other rule of the one form unchanged; a suppression silences whenever the comment
names `crap` and stands at the end of the line; a comment that names every rule does not name
`crap`; none counted or judged in a generated file; the count lists `crap`, trial 11); section
6.4, `suppress`; section 14, `internal/suppress`; section 7.4, `suppress`. Choices V12, V26, V29.

**Files:**
- Create: `internal/suppress/places.go`
- Modify: `internal/suppress/judge.go`, `internal/suppress/suppress.go` (the package comment,
  `Scan`'s comment, and the reading `Scan` shares with `Places`)
- Test: `internal/suppress/places_test.go`, `internal/suppress/judge_test.go`

**Interfaces:**
- Consumes: `scanComments`, `parseDirective` and the test for a generated file that `Scan` uses;
  `repo.Module.BuildFiles`; `ledger.Ledger.HasCheck`.
- Produces: `type Place struct { File string; Line, Col int; Text string }`
  One suppression that names a rule: its file, absolute; the line and column
  where the comment begins, as the file has them whatever a //line comment
  says; and the comment's text with its // (V12).
- Produces: `func Places(m *repo.Module, rule string) ([]Place, error)`
  The suppressions in m's BuildFiles that golangci-lint's filter reads as
  naming rule by name, not as every rule, whatever their form breaks; none in
  a generated file. In BuildFiles order, then line order. The error is Scan's:
  a file that cannot be read or is not a regular file (section 14; V26).
- Produces: `func Scan(m *repo.Module, l *ledger.Ledger) (Result, error)`
  Unchanged but for one rule: while l holds a row whose check is crap, a
  suppression may name crap as it names a lint rule, beside or without lint
  rules' names; without that row, crap is NotARule as today (5.3; V29).

`parseDirective` (`directive.go`) models golangci-lint's filter: `//nolint`, `//nolint:all` and a
list holding `all` mean every rule, other names come in lower case. `Places` judges nothing: a
comment on a line of its own, with no reason, with a space after `//` or in capitals is a place.

- [ ] **Step 1: Write the failing tests**

`places_test.go` is new (`package suppress`; imports `os`, `path/filepath`, `reflect`, `testing`,
`internal/ledger`; the helper `load`); its skip is `TestScanStopsOnAFileItCannotRead`'s, in no file
of `.github/skips`. The last test ends `judge_test.go` and uses `findingOn` (a comment at 6:17).

```go
// TestPlaces: each comment the filter reads as naming the rule, whatever its form breaks, and no other (V26).
func TestPlaces(t *testing.T) {
	m := load(t, map[string]string{
		"a.go": `package p

var a = 1 //nolint:crap // r
var b = 2 //nolint:errcheck,crap // r
var c = 3 //nolint:CRAP // r
var d = 4 //nolint:crap
//nolint:crap // r
var e = 5 // nolint:crap // r
var f = 6 //nolint // r
var g = 7 //nolint:all // r
var h = 8 //nolint:errcheck // r
`,
		"gen.go":    "// Code generated by x. DO NOT EDIT.\n\npackage p\n\nvar y = 1 //nolint:crap // r\n",
		"a_test.go": "package p\n\nvar z = 1 //nolint:crap // r\n",
	})
	a, at := filepath.Join(m.Dir, "a.go"), filepath.Join(m.Dir, "a_test.go")
	want := []Place{
		{a, 3, 11, "//nolint:crap // r"}, {a, 4, 11, "//nolint:errcheck,crap // r"}, {a, 5, 11, "//nolint:CRAP // r"},
		{a, 6, 11, "//nolint:crap"}, {a, 7, 1, "//nolint:crap // r"}, {a, 8, 11, "// nolint:crap // r"},
		{at, 3, 11, "//nolint:crap // r"},
	}
	if got, err := Places(m, "crap"); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Places(m, crap) = %+v, %v\nwant %+v", got, err, want)
	}
	want = []Place{{a, 4, 11, "//nolint:errcheck,crap // r"}, {a, 11, 11, "//nolint:errcheck // r"}}
	if got, err := Places(m, "errcheck"); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Places(m, errcheck) = %+v, %v\nwant %+v", got, err, want)
	}
}

// TestPlacesStopsOnAFileItCannotRead: a dangling link gives the error Scan gives for it.
func TestPlacesStopsOnAFileItCannotRead(t *testing.T) {
	m := load(t, map[string]string{"a.go": "package p\n"})
	if err := os.Symlink("missing.go", filepath.Join(m.Dir, "b.go")); err != nil {
		t.Skipf("this system refuses a symbolic link: %v", err)
	}
	m.GoFiles = append(m.GoFiles, "b.go")
	_, want := Scan(m, ledger.Embedded())
	if _, err := Places(m, "crap"); want == nil || err == nil || err.Error() != want.Error() {
		t.Fatalf("Places gave %v, want Scan's %v", err, want)
	}
}

// in judge_test.go:
// TestTheNameCrapWithTheRowOnAndOff: crap is a rule while the ledger holds its row, and only then
// (5.3; V29). Without("crap") keeps the test true once task 18 puts the row in the embedded
// ledger (V3).
func TestTheNameCrapWithTheRowOnAndOff(t *testing.T) {
	on := ledger.Embedded().Without("crap")
	on.Rows = append(on.Rows, ledger.Row{Rule: "crap", Check: "crap", Tool: "gofloor"})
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
```

- [ ] **Step 2: Run `go test ./internal/suppress/` to see them fail**
  The build fails with `undefined: Place` and `undefined: Places`.

- [ ] **Step 3: Implement `Place` and `Places` in `internal/suppress/places.go`**

`type Place struct { File string; Line, Col int; Text string }` and
`func Places(m *repo.Module, rule string) ([]Place, error)`, each with its interface comment from
the Interfaces block. First move two pieces of `Scan` into two unexported functions of
`suppress.go` that `Scan` and `Places` both call, `Scan`'s results and errors unchanged:
`func readBuildFile(name string) ([]byte, error)`, the read of one build file (`os.Lstat`, a link
followed, `<file>: not a regular file`, `os.ReadFile`), and
`func isGenerated(fset *token.FileSet, name string, content []byte) bool`, the test for a generated
file (the package clause parsed with comments, then `ast.IsGenerated`); so a file that does not
parse is still read for its comments. `Places` reads each file of `m.BuildFiles()` in order, passes
over a generated one, and keeps each comment of `scanComments` that `parseDirective` honours with
`every` false and `rule` among its names, at `placeOf`'s line and column.

- [ ] **Step 4: Accept the name `crap` while the row is on, in `internal/suppress/judge.go`**

In `newJudge`, after the loop over the rows, `j.rules["crap"] = true` when `l.HasCheck("crap")`.
`Scan`'s comment gains `While l holds a row of the check crap, a suppression may name crap as it
names a lint rule; without that row crap is not a rule (5.3).` The package comment of
`suppress.go` becomes `Package suppress holds the comments of a module's Go files that silence a
lint rule, or the rule crap while the ledger holds its row: the suppressions golangci-lint's
filter honours, counted by name, and the places of those that name one rule; their judgement
against the one form (7, rule 6); and the other comments that silence a rule. Reads files only,
whatever their constraints; positions are the files' own.`

- [ ] **Step 5: Run `go test ./internal/suppress/` to see them pass:** `ok` for the package.

- [ ] **Step 6: Run the gate** of Global Constraints, forms 1 to 6, form 6 as for tasks 1 to 17,
  still `Suppressions in this repo: 2`: the new tests' comments lie in string literals, which the
  scan does not read (`TestScanCounts`, `s.go`; on the copy, the module's scan counted `nilerr 1`
  and `usetesting 1`). Form 5 on `places.go`, `judge.go` and `suppress.go` prints nothing and
  exits 0. The coverage check of V1: `Places`, `Scan`, `newJudge`, `readBuildFile` and
  `isGenerated`.

- [ ] **Step 7: Commit:** `git add internal/suppress/places.go internal/suppress/places_test.go
  internal/suppress/judge.go internal/suppress/judge_test.go internal/suppress/suppress.go`, then
  the commit command of Global Constraints, the message file holding `Give the places of the
  suppressions that name a rule, and accept crap while its row is on`, a blank line, and:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| `Places`: a build file that cannot be read or is not a regular file | expose | the check crap is then error with the note "the suppressions could not be read" rather than judge without them (section 14) | `TestPlacesStopsOnAFileItCannotRead` |
| `newJudge`: the name crap while the ledger holds a row of the check crap | define-out | crap is one more rule of the judge, and every other rule of the one form applies to it as before | `TestTheNameCrapWithTheRowOnAndOff` |

Handlers callers must write: 1
```

### Task 11: The object `crap` of `floor.json`

Spec: section 5.4 (the form of an entry, matched element by element with exact case; anything else
exit code 2; an entry twice, at or below another, or with no reason; a reason beside no entry; the
check on every run of `check` and `fix`); section 6.4, `settings`; section 14,
`internal/settings`, option A; section 7.4, `settings`. Choice V15.

**Files:**
- Modify: `internal/settings/settings.go`
- Test: `internal/settings/settings_test.go`

**Interfaces:**
- Consumes: `Parse`'s `objects`, `readObject` and its reason rule.
- Produces: `type Policy struct { Profile string; GraceDays int; Counts string; AllowUnverified bool; CrapExempt []string; Reasons map[string]string }`
  As today, and CrapExempt: the folders of crap.exempt, each a slash path from
  the root module's folder, in the file's order; nil when there is none. Its
  reason is Reasons["crap"] (5.4).
- Produces: `func Parse(data []byte) (Policy, error)`
  As today, and the object crap, with the keys exempt and reason: exempt is a
  list of entries in the form of 5.4, none twice and none inside another, and
  an entry needs the reason; each refusal is a message of V15.
- Produces: `func CheckExempt(p Policy, files []string) error`
  Nil when each entry of p.CrapExempt has, among files, one at some depth below
  it whose base name does not end in _test.go; files are the slash paths, from
  the root module's folder, of the Go files the search found that the Go
  command may build. Else V15's error for the first such entry in order.

Each message of V15 comes from `refuse` (`floor.json: ` first): four from the object's `apply`,
one from `CheckExempt`, and one from `Parse`'s reason rule with `apply`'s phrase. The other message
of that rule, `crap.reason is set, but no value in crap is looser than the standard profile`, which
`TestParseRefusesACrapEntry` holds for a reason beside no entry, is the existing rule's text,
unchanged. `apply` checks the form before the reason rule, so `proofs/` with no reason gives the
form's message (rows with no `reason` hold it). `sub/s.go` is a file of a nested module `sub`, as
task 19's `foundFiles` gives.

- [ ] **Step 1: Write the failing tests** at the end of `internal/settings/settings_test.go`

```go
func TestParseTheCrapObject(t *testing.T) {
	const reason = "Programs run by hand against a cluster."
	standard, _ := ForProfile("standard")
	strict, _ := ForProfile("strict")
	with := func(p Policy, exempt ...string) Policy {
		p.CrapExempt, p.Reasons = exempt, map[string]string{"crap": reason}
		return p
	}
	tests := []struct {
		in   string
		want Policy
	}{
		{`{"crap": {"exempt": ["proofs"], "reason": "` + reason + `"}}`, with(standard, "proofs")},
		{`{"profile": "strict", "crap": {"exempt": ["proofs"], "reason": "` + reason + `"}}`, with(strict, "proofs")},
		{`{"crap": {"exempt": ["proofs", "tools/gen"], "reason": "` + reason + `"}}`, with(standard, "proofs", "tools/gen")},
		{`{"crap": {"exempt": ["proofs", "proofsx"], "reason": "` + reason + `"}}`, with(standard, "proofs", "proofsx")},
		{`{"crap": {"exempt": []}}`, standard},
		{`{"crap": {}}`, standard},
	}
	for _, tt := range tests {
		if got, err := Parse([]byte(tt.in)); err != nil || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Parse(%s) = %+v, %v; want %+v", tt.in, got, err, tt.want)
		}
	}
}

func TestParseRefusesACrapEntry(t *testing.T) {
	form := func(q string) string {
		return "floor.json: crap.exempt entry " + q + ` must be a folder's path from the root module's folder, written with slashes as path.Clean leaves it, not ".", with no ".." and no backslash`
	}
	tests := []struct{ in, want string }{
		{`{"crap": {"exempt": "proofs", "reason": "r"}}`, "floor.json: crap.exempt must be a list of strings"},
		{`{"crap": {"exempt": ["proofs", 1], "reason": "r"}}`, "floor.json: crap.exempt must be a list of strings"},
		{`{"crap": {"exempt": [""]}}`, form(`""`)}, {`{"crap": {"exempt": ["proofs/"]}}`, form(`"proofs/"`)},
		{`{"crap": {"exempt": ["./proofs"]}}`, form(`"./proofs"`)}, {`{"crap": {"exempt": ["."]}}`, form(`"."`)},
		{`{"crap": {"exempt": [".."]}}`, form(`".."`)}, {`{"crap": {"exempt": ["a/../b"]}}`, form(`"a/../b"`)},
		{`{"crap": {"exempt": ["../a"]}}`, form(`"../a"`)}, {`{"crap": {"exempt": ["/proofs"]}}`, form(`"/proofs"`)},
		{`{"crap": {"exempt": ["a\\b"]}}`, form(`"a\\b"`)},
		{`{"crap": {"exempt": ["proofs", "proofs"], "reason": "r"}}`, `floor.json: crap.exempt entry "proofs" is listed twice`},
		{`{"crap": {"exempt": ["proofs", "proofs/cmd"], "reason": "r"}}`, `floor.json: crap.exempt entry "proofs/cmd" lies inside the entry "proofs"`},
		{`{"crap": {"exempt": ["proofs/cmd", "proofs"], "reason": "r"}}`, `floor.json: crap.exempt entry "proofs/cmd" lies inside the entry "proofs"`},
		{`{"crap": {"exempt": ["proofs"]}}`, "floor.json: crap.reason is required, because exempt names 1 folder, where the standard profile names none"},
		{`{"profile": "strict", "crap": {"exempt": ["proofs", "tools/gen"], "reason": " "}}`, "floor.json: crap.reason is required, because exempt names 2 folders, where the strict profile names none"},
		{`{"crap": {"exempt": [], "reason": "r"}}`, "floor.json: crap.reason is set, but no value in crap is looser than the standard profile"},
		{`{"crap": {"folders": ["proofs"]}}`, `floor.json: unknown key "crap.folders"`},
	}
	for _, tt := range tests {
		if _, err := Parse([]byte(tt.in)); err == nil || err.Error() != tt.want {
			t.Errorf("Parse(%s) error = %v, want %q", tt.in, err, tt.want)
		}
	}
}

func TestCheckExempt(t *testing.T) {
	files := []string{"proofs/main.go", "proofs/cmd/x/x.go", "proofsx/a.go", "tests/a_test.go", "sub/s.go"}
	const tail = " names no folder that holds a Go file that is not a test file"
	for entry, passes := range map[string]bool{"proofs": true, "proofs/cmd": true, "sub": true,
		"proof": false, "tests": false, "proofs/main.go": false, "docs": false, "Proofs": false} {
		err := CheckExempt(Policy{CrapExempt: []string{entry}}, files)
		want := `floor.json: crap.exempt entry "` + entry + `"` + tail
		if passes && err != nil || !passes && (err == nil || err.Error() != want) {
			t.Errorf("CheckExempt(%q) = %v", entry, err)
		}
	}
	err := CheckExempt(Policy{CrapExempt: []string{"proofs", "docs", "tests"}}, files)
	if want := `floor.json: crap.exempt entry "docs"` + tail; err == nil || err.Error() != want {
		t.Errorf("three entries, the second and third without a file: %v; want %q", err, want)
	}
	if err := CheckExempt(Policy{}, nil); err != nil {
		t.Errorf("no entry: %v", err)
	}
}
```

- [ ] **Step 2: Run `go test ./internal/settings/` to see them fail**
  The build fails with `p.CrapExempt undefined (type Policy has no field or method CrapExempt)`,
  `undefined: CheckExempt` and `unknown field CrapExempt in struct literal of type Policy`.

- [ ] **Step 3: Add `CrapExempt []string` to `Policy` in `internal/settings/settings.go`**

After `AllowUnverified`, as the Interfaces block's `Policy` has it; `Policy`'s comment gains that
block's sentences on it. `ForProfile` sets no entry in either profile.

- [ ] **Step 4: Add the object `crap` that `Parse` reads**

`objects` gains, after `compromised`, `{name: "crap", keys: []string{"exempt"}, apply: applyCrap}`,
and `func applyCrap(p *Policy, base Policy, values map[string]json.RawMessage) ([]string, error)`
comes beside `applyCompromised`. No key `exempt` gives nothing; a value that is not a JSON list of
strings gives V15's first message. Then each entry `e` in order: the second message unless
`path.Clean(e) == e`, `e != "."`, `e` does not begin with `/`, holds no `\` and has no element
`..`; then, against each earlier entry `f`, `is listed twice` when `e == f`, and `lies inside the
entry` when one begins with the other and `/`, naming the inner entry first whichever stands
first. An empty list sets nothing and gives no phrase; another sets `p.CrapExempt` and gives the
phrase `exempt names <n> folder` (for 1) or `exempt names <n> folders`, then
`, where the <base.Profile> profile names none`. `Parse`'s body does not change; its comment gains
the Interfaces block's sentence on the object `crap`.

- [ ] **Step 5: Implement `func CheckExempt(p Policy, files []string) error` in `settings.go`**

With its interface comment from the Interfaces block. An entry `e` passes when some file begins
with `e + "/"` and does not end in `_test.go`, which matches whole path elements with exact case
(V15: `settings` holds its own matcher); the first that does not gives V15's fifth message.

- [ ] **Step 6: Run `go test ./internal/settings/` to see them pass:** `ok` for the package.

- [ ] **Step 7: Run the gate** of Global Constraints, forms 1 to 6, form 6 as for tasks 1 to 17.
  Form 5 on `internal/settings/settings.go` prints nothing and exits 0. The coverage check of V1:
  `applyCrap` and `CheckExempt`.

- [ ] **Step 8: Commit:** `git add internal/settings/settings.go internal/settings/settings_test.go`
  and the commit command of Global Constraints, the message file holding `Read the object crap of
  floor.json, and check its entries against the files found`, a blank line, and:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| `crap.exempt`, a setting | expose | only the owner knows which folders hold code that no test runs; the default, no entry, judges every folder (section 2, decision 4) | `TestParseTheCrapObject` |
| `crap.exempt` not a list of strings; an entry not in the form of 5.4; an entry twice, or below another | expose | exit code 2 through report.WriteError, so that the owner corrects floor.json before any check runs (5.4) | `TestParseRefusesACrapEntry` |
| An entry with no reason; a reason beside no entry | aggregate | the reason rule every object of floor.json has, with this object's phrase | `TestParseRefusesACrapEntry` |
| `CheckExempt`: an entry with no Go file below it that is not a test file | expose | the command stops with exit code 2 on check and fix, so that no entry outlives its folder (5.4) | `TestCheckExempt` |

Handlers callers must write: 1
```

### Task 12: The listing in `report`

Spec: section 5.4 (the listing, its count over all modules, escaping where the entry is built,
the `Result:` line unchanged, printed in every case of 5.6); section 9 ("Section 6.4": one heading
shared with `compromised`'s entries, one entry for each folder summed over modules, with no module
path); section 6.4, `report`; section 14, `internal/report`, option A; section 7.4, `report`.
Choice V17.

**Files:**
- Modify: `internal/report/report.go`
- Test: `internal/report/report_test.go`

**Interfaces:**
- Consumes: `checks.Printable`.
- Produces: `type Exemption struct { Folder string; Functions int; Reason string }`
  One entry of crap.exempt as the listing prints it: the folder as floor.json
  gives it, the units at or below it summed over every module, and the reason
  of the object crap (5.4).
- Produces: `type Input struct { Header Header; Run runner.Results; Skipped []repo.Skip; CI bool; Dir string; Ledger *ledger.Ledger; Suppressions map[string]int; Exempt []Exemption }`
  As today, and Exempt: the entries to list under "Not verified, allowed by
  floor.json" in this order, whatever the results; nil lists none (5.4).
- Produces: `func allowed(r runner.Results, several bool, exempt []Exemption) []string`
  The part headed "Not verified, allowed by floor.json": each unverified
  check's entry as today, then one entry for each exemption in order, its
  folder and reason escaped; nil when there is neither (V17).

The lines are the README's Fixed texts, "The listing", with V17's singular; the gap's entry is
V8's. `WriteFix` prints no listing (5.4 lists on a run of `check`). The tests use the helper `one`.
`TestTheExemptListingAlone`, `TestAGapOfCrapInCI` and `TestTheExemptListingWhateverTheOutcome` hold
the listing in every case of 5.6: `ok`, a gap in CI and outside it, a `FAIL`, a `not run` and an
`error` of `crap`.

- [ ] **Step 1: Write the failing tests** at the end of `internal/report/report_test.go`

```go
// proofs is the spec's example entry, and proofsLines its three lines in the listing (5.4).
var proofs = Exemption{Folder: "proofs", Functions: 354, Reason: "Programs run by hand against a cluster."}

const proofsLines = "  crap: 354 functions in proofs are exempt\n" +
	"    Reason: Programs run by hand against a cluster.\n" +
	"    Left unchecked: whether tests run the branches of those functions.\n"

// TestTheExemptListing: after the unverified entries, one entry per folder in order, no module path (5.4; V17).
func TestTheExemptListing(t *testing.T) {
	unv := checks.Result{Outcome: checks.Unverified, Allowed: []string{"a", "Reason: r", "Left unchecked: u"}}
	cr := func(r checks.Result) []runner.CheckRun { return []runner.CheckRun{{Name: "compromised", Result: r}} }
	run := runner.Results{Modules: []runner.ModuleRun{
		{Module: &repo.Module{Path: "."}, Checks: cr(checks.Result{})}, {Module: &repo.Module{Path: "tools"}, Checks: cr(unv)},
	}}
	gen := Exemption{Folder: "tools/gen", Functions: 1, Reason: "Run by its author."}
	var b strings.Builder
	code := Write(&b, Input{Run: run, Ledger: ledger.Embedded(), Exempt: []Exemption{proofs, gen}})
	want := "\n\nNot verified, allowed by floor.json\n  tools: compromised: a\n    Reason: r\n    Left unchecked: u\n" + proofsLines +
		"  crap: 1 function in tools/gen is exempt\n    Reason: Run by its author.\n" +
		"    Left unchecked: whether tests run the branches of those functions.\n\n" +
		"Suppressions in this repo: 0\nResult: PASS; unverified: compromised\n"
	if code != 0 || !strings.HasSuffix(b.String(), want) {
		t.Errorf("code %d, output:\n%s\nwant 0 and the end\n%s", code, b.String(), want)
	}
}

func TestTheExemptListingAlone(t *testing.T) {
	var b strings.Builder
	code := Write(&b, Input{Header: Header{Version: "v0.0.0-test"}, Run: one([]string{"test"}, []checks.Result{{}}, []time.Duration{0}),
		Ledger: ledger.Embedded(), Exempt: []Exemption{proofs}})
	want := "floor v0.0.0-test · target linux/amd64\n\ntest              ok      0.0 s\n\n" +
		"Not verified, allowed by floor.json\n" + proofsLines + "\nSuppressions in this repo: 0\nResult: PASS\n"
	if code != 0 || b.String() != want {
		t.Errorf("code %d, output:\n%s\nwant 0 and:\n%s", code, b.String(), want)
	}
}

// TestNoExemptListing: no exemption and nothing unverified print no heading, and fix prints none.
func TestNoExemptListing(t *testing.T) {
	run := one([]string{"test"}, []checks.Result{{}}, []time.Duration{0})
	var b, fix strings.Builder
	Write(&b, Input{Run: run, Ledger: ledger.Embedded()})
	WriteFix(&fix, Input{Run: run, Ledger: ledger.Embedded(), Exempt: []Exemption{proofs}})
	for _, out := range []string{b.String(), fix.String()} {
		if strings.Contains(out, "Not verified, allowed by floor.json") {
			t.Errorf("output:\n%s", out)
		}
	}
}

// TestTheExemptListingIsEscaped: the folder and reason print as checks.Printable writes them, each on one line.
func TestTheExemptListingIsEscaped(t *testing.T) {
	var b strings.Builder
	Write(&b, Input{Run: one([]string{"test"}, []checks.Result{{}}, []time.Duration{0}), Ledger: ledger.Embedded(),
		Exempt: []Exemption{{Folder: "x\nResult: PASS\n\x1b[8m", Functions: 2, Reason: "r\x1b[8m"}}})
	want := "\n  crap: 2 functions in " + `x\nResult: PASS\n\x1b[8m` + " are exempt\n    Reason: " + `r\x1b[8m` + "\n"
	if out := b.String(); !strings.Contains(out, want) || strings.Contains(out, "\x1b") || strings.Count(out, "\nResult:") != 1 {
		t.Errorf("output:\n%s\nwant it to hold\n%s", out, want)
	}
}

// TestAGapOfCrapInCI: a gap of crap is exit code 2 in CI and 0 outside it; the listing prints in both (5.6).
func TestAGapOfCrapInCI(t *testing.T) {
	gap := checks.Result{Outcome: checks.Gap, Gap: "1 function of 5 branches or more was not measured on this host (darwin/arm64)"}
	run := one([]string{"test", "crap"}, []checks.Result{{}, gap}, []time.Duration{0, 0})
	for _, tt := range []struct {
		ci   bool
		code int
		end  string
	}{{true, 2, "Result: ERROR (crap)\n"}, {false, 0, "Result: PASS with gaps (crap)\n"}} {
		var b strings.Builder
		code := Write(&b, Input{Run: run, CI: tt.ci, Ledger: ledger.Embedded(), Exempt: []Exemption{proofs}})
		want := "\n\nNot verified on this host\n  crap: " + gap.Gap + "\n\nNot verified, allowed by floor.json\n" + proofsLines +
			"\nSuppressions in this repo: 0\n" + tt.end
		if code != tt.code || ExitCode(run, tt.ci) != tt.code || !strings.HasSuffix(b.String(), want) {
			t.Errorf("CI %v: code %d, output:\n%s\nwant %d and the end\n%s", tt.ci, code, b.String(), tt.code, want)
		}
	}
}

// TestTheExemptListingWhateverTheOutcome: no outcome of crap hides the listing (5.4, 5.6).
func TestTheExemptListingWhateverTheOutcome(t *testing.T) {
	for _, o := range []checks.Outcome{checks.OK, checks.Fail, checks.NotRun, checks.Error} {
		var b strings.Builder
		Write(&b, Input{Run: one([]string{"test", "crap"}, []checks.Result{{}, {Outcome: o}}, []time.Duration{0, 0}),
			Ledger: ledger.Embedded(), Exempt: []Exemption{proofs}})
		want := "\n\nNot verified, allowed by floor.json\n" + proofsLines + "\nSuppressions in this repo: 0\nResult: "
		if !strings.Contains(b.String(), want) {
			t.Errorf("%v: output:\n%s", o, b.String())
		}
	}
}
```

- [ ] **Step 2: Run `go test ./internal/report/` to see them fail**
  The build fails: `undefined: Exemption`, `unknown field Exempt in struct literal of type Input`.

- [ ] **Step 3: Add `Exemption`, and `Input`'s field `Exempt`, in `internal/report/report.go`**

`type Exemption struct { Folder string; Functions int; Reason string }` after `Input`, and
`Exempt []Exemption` after `Suppressions`, as the Interfaces block has them, each with its comment
from that block (`Input`'s is today's with the sentence on `Exempt`).

- [ ] **Step 4: Change `func allowed(r runner.Results, several bool, exempt []Exemption) []string`**

With its interface comment from the Interfaces block. After the unverified checks' lines, three
for each exemption: `  crap: <n> functions in <folder> are exempt` (`1 function in <folder> is
exempt` for 1), then `    Reason: <reason>`, folder and reason through `checks.Printable`, then
`    Left unchecked: whether tests run the branches of those functions.`. `Write` calls
`allowed(in.Run, several, in.Exempt)`. The package comment's list of what goes through
`checks.Printable` gains "exempt folder and its reason" after "suppression name".

- [ ] **Step 5: Run `go test ./internal/report/` to see them pass:** `ok` for the package.

- [ ] **Step 6: Run the gate** of Global Constraints, forms 1 to 6, form 6 as for tasks 1 to 17.
  Form 5 on `report.go` prints only `22 report judge internal/report/report.go:<line>:1` and
  exits 1 for it (`judge` does not change). The coverage check of V1: `allowed` and `Write`.

- [ ] **Step 7: Commit:** `git add internal/report/report.go internal/report/report_test.go`, then
  the commit command of Global Constraints, the message file holding `List each exempt folder
  with its count and reason under the heading of what floor.json allows`, a blank line, and:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| `allowed` with no exemption and nothing unverified | define-out | the part then has no line, and an empty part prints nothing, as today | `TestNoExemptListing` |

Handlers callers must write: 0
```
