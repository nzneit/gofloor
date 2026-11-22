# Tasks 7 and 8: `allow_unverified`; the report's new rules and expected outputs

Read `README.md` first. Spec: 6.3, the `compromised.allow_unverified` bullet (lines 654 to 668);
6.4 "When the archive breaks" and "The way out, in the message", its last paragraph (lines 800 to
877); section 7, the third example and the run with the setting on (lines 1040 to 1100), rules 1,
2 and 3 (lines 1104 to 1137); 4.4 (lines 349 to 366). Rulings D1 and D2 of the brief.

### Task 7: The `compromised` object of `floor.json`

**Files:**
- Modify: `internal/settings/settings.go` (`Policy`, `objects`, a new `applyCompromised`)
- Test: `internal/settings/settings_test.go`

**Interfaces:**
- Consumes: plan 1's `settings.Parse`, `settings.Load`, `object`.
- Produces: `type Policy struct { Profile string; GraceDays int; Counts string; AllowUnverified bool; Reasons map[string]string }`
  The policy of one run, from a profile and its overrides. Profile is
  "standard" or "strict"; GraceDays the grace period in days, 0 for none;
  Counts "called", "imported" or "required"; AllowUnverified whether
  compromised may be unverified (6.3), false in both profiles. Reasons maps an
  object name such as "compromised" to the reason for its looser values.

- [ ] **Step 1: Write the failing tests**

Add rows to `TestParseValid`:

```go
		{"the setting with its reason", `{"compromised": {"allow_unverified": true, "reason": "MAL-2026-0000.json in the OSV archive is not valid JSON; reported upstream."}}`,
			Policy{Profile: "standard", GraceDays: 14, Counts: "called", AllowUnverified: true,
				Reasons: map[string]string{"compromised": "MAL-2026-0000.json in the OSV archive is not valid JSON; reported upstream."}}},
		{"the setting off needs no reason", `{"compromised": {"allow_unverified": false}}`, Policy{Profile: "standard", GraceDays: 14, Counts: "called"}},
		{"the setting under strict", `{"profile": "strict", "compromised": {"allow_unverified": true, "reason": "r"}}`,
			Policy{Profile: "strict", GraceDays: 0, Counts: "required", AllowUnverified: true, Reasons: map[string]string{"compromised": "r"}}},
		{"two objects, two reasons", `{"vulnerabilities": {"grace_days": 21, "reason": "v"}, "compromised": {"allow_unverified": true, "reason": "c"}}`,
			Policy{Profile: "standard", GraceDays: 21, Counts: "called", AllowUnverified: true, Reasons: map[string]string{"vulnerabilities": "v", "compromised": "c"}}},
```

Add rows to `TestParseRefuses`:

```go
		{`{"compromised": {"allow_unverified": true}}`,
			"floor.json: compromised.reason is required, because allow_unverified true is looser than the standard profile's false"},
		{`{"compromised": {"allow_unverified": true, "reason": ""}}`,
			"floor.json: compromised.reason is required, because allow_unverified true is looser than the standard profile's false"},
		{`{"profile": "strict", "compromised": {"allow_unverified": true, "reason": " "}}`,
			"floor.json: compromised.reason is required, because allow_unverified true is looser than the strict profile's false"},
		{`{"compromised": {"allow_unverified": false, "reason": "x"}}`,
			"floor.json: compromised.reason is set, but no value in compromised is looser than the standard profile"},
		{`{"compromised": {"reason": "x"}}`,
			"floor.json: compromised.reason is set, but no value in compromised is looser than the standard profile"},
		{`{"compromised": {"allow_unverified": "true", "reason": "x"}}`, "floor.json: compromised.allow_unverified must be true or false"},
		{`{"compromised": {"allow_unverified": 1}}`, "floor.json: compromised.allow_unverified must be true or false"},
		{`{"compromised": {"allow_unverified": null}}`, "floor.json: compromised.allow_unverified must not be null"},
		{`{"compromised": {"allow": true}}`, `floor.json: unknown key "compromised.allow"`},
		{`{"compromised": null}`, "floor.json: compromised must not be null"},
		{`{"compromised": true}`, "floor.json: compromised must be an object"},
```

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/settings/`
Expected: FAIL: `unknown field AllowUnverified in struct literal`.

- [ ] **Step 3: Implement**, with the interface comment from the Interfaces block

One more entry at the end of `objects`: `{name: "compromised", keys: []string{"allow_unverified"},
apply: applyCompromised}`. `applyCompromised` reads the raw value as exactly `true` or `false`, else
`compromised.allow_unverified must be true or false`; `true` sets `AllowUnverified` and is looser
than both profiles, with the phrase `allow_unverified true is looser than the <profile> profile's
false` (6.3, line 659). The reason rules are the package's (D2). The package comment
(`internal/settings/settings.go:3-4`, "plan 2 adds the compromised object as one more entry")
becomes "It knows every key the file may hold." Nothing else changes.

- [ ] **Step 4: Run the whole suite**

Run: `go test ./...`, then `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./...`, `gofmt -l .` and
`go vet ./...`
Expected: `ok` for every package under both toolchains; `gofmt` and `go vet` clean.

- [ ] **Step 5: Commit**

Message file: `Read compromised.allow_unverified from floor.json, which needs a reason`, a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| allow_unverified that is not true or false | aggregate | one more refusal of Parse, exit code 2 through the existing handler (6.3, line 654) | `TestParseRefuses` |
| allow_unverified true without a reason, or a reason beside false | aggregate | the package's reason rules (6.3, lines 651 to 653) | `TestParseRefuses` |
| The setting itself (a configuration parameter) | default | false in both profiles; only an adopter on the day the archive breaks sets it, with a reason (6.3) | `TestParseValid` |

Handlers callers must write: 0
```

```
git add internal/settings/settings.go internal/settings/settings_test.go
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 8: The entry of an `unverified` check, the pointer line, and the line that the setting was not needed

**Files:**
- Modify: `internal/checks/check.go` (`Result`)
- Modify: `internal/report/report.go` (`Write`, `judge`, a part for the new heading, a part for the
  line that the setting was not needed, `end`)
- Create: `internal/report/testdata/example3.txt`, `internal/report/testdata/unverified.txt`
- Test: `internal/report/report_test.go`

**Interfaces:**
- Consumes: plan 1's `report.Write`, `runner.Results`, `checks.Outcome`.
- Produces: `type Result struct { Outcome Outcome; Note, Gap string; Groups []Group; Text []string; Allowed []string; HeldUp bool; Unneeded string }`
  One check's result on one module. Note follows the summary line's duration;
  Gap is its entry under "Not verified on this host"; Text prints after Groups.
  Allowed is an unverified result's entry under "Not verified, allowed by
  floor.json"; HeldUp: the OSV archive or its download kept it from a verdict;
  Unneeded: an ok result's line that its floor.json setting was not needed.
- Produces: `func Write(w io.Writer, in Input) int`
  As plan 1 has it, with the parts of D1 (K7). It panics, before it writes
  anything, for a result whose outcome is gap with no Gap, unverified with no
  Allowed, or none of the known outcomes.

- [ ] **Step 1: Write the expected outputs**

`internal/report/testdata/example3.txt` is spec lines 1045 to 1078, exact, with a newline at the
end of the last line:

```
floor v0.1.0 · profile standard · go1.27.3 · target linux/amd64

tidy              ok      0.1 s
compromised       error   0.4 s   a record in the public OSV archive cannot be read
build             ok      3.2 s   tag sets: none
lint              ok      4.8 s
vulnerabilities   ok      5.9 s
test              ok     30.1 s   host linux/amd64, seed 5237718940261535804

compromised
  The record MAL-2026-0000.json in the public OSV archive is not valid JSON.
    Archive: https://osv-vulnerabilities.storage.googleapis.com/Go/all.zip
  The problem is in the archive, not in this code. Do not change code to fix it.
  Every other record was read and matched; none covers a dependency of this module.
  Until the archive is corrected, this repository's owners can let this check pass
  as unverified by writing this floor.json in the root module's folder:
    {
      "compromised": {
        "allow_unverified": true,
        "reason": ""
      }
    }
  Write why between the quotes of "reason"; an empty reason is refused.
  A dependency that a readable report covers still fails. The tests ran anyway, since
  only a failure of this check stops them. While the setting is on, a malicious module
  named in a record that cannot be read, or any malicious module while gofloor has no
  copy of the archive, goes unnoticed apart from a line in every run's output, and a
  CI run with it passes.
  This is a decision for this repository's owners: an author reports this output and
  does not edit floor.json.

Suppressions in this repo: 0
compromised: held up by the OSV archive or its download, not by this code; see above.
Result: ERROR (compromised)
```

`internal/report/testdata/unverified.txt` is the run with the setting on, spec lines 1085 to 1099,
with the `...` of line 1086 written out as the other summary lines of example 3 and the header of
example 3 before them (plan 1's "Deferred", row "6.4, 7"):

```
floor v0.1.0 · profile standard · go1.27.3 · target linux/amd64

tidy              ok      0.1 s
compromised       unverified  0.4 s   a record in the public OSV archive cannot be read
build             ok      3.2 s   tag sets: none
lint              ok      4.8 s
vulnerabilities   ok      5.9 s
test              ok     30.1 s   host linux/amd64, seed 5237718940261535804

compromised
  The record MAL-2026-0000.json in the public OSV archive is not valid JSON.
    Archive: https://osv-vulnerabilities.storage.googleapis.com/Go/all.zip
  The problem is in the archive, not in this code. Do not change code to fix it.

Not verified, allowed by floor.json
  compromised: the record MAL-2026-0000.json in the public OSV archive is not valid JSON
    Reason: MAL-2026-0000.json in the OSV archive is not valid JSON; reported upstream.
    Left unchecked: whether that record names a dependency of this module.

Suppressions in this repo: 0
Result: PASS; unverified: compromised
```

These two files are the only place in the repository's tests that holds the archive's real
address; it is text copied from the spec, and no run is given it (Global Constraints).

- [ ] **Step 2: Write the failing tests in `internal/report/report_test.go`**

In `TestExitCodeAndResult`, the stand-in `unv` becomes
`checks.Result{Outcome: checks.Unverified, Allowed: []string{"x"}}`, since an unverified result
with no entry now stops `Write`.

Add:

```go
// partOf gives the lines of golden's part that begins with the line heading, up to the next empty
// line, without the heading.
func partOf(t *testing.T, golden, heading string) []string {
	t.Helper()
	_, rest, ok := strings.Cut(golden, "\n"+heading+"\n")
	if !ok {
		t.Fatalf("no part headed %q", heading)
	}
	part, _, _ := strings.Cut(rest, "\n\n")
	return strings.Split(part, "\n")
}

// textOf gives the Text that prints as golden's section headed check: its lines without their
// first two spaces.
func textOf(t *testing.T, golden, check string) []string {
	t.Helper()
	var text []string
	for _, line := range partOf(t, golden, check) {
		text = append(text, strings.TrimPrefix(line, "  "))
	}
	return text
}

// allowedOf gives the Allowed that prints as golden's entry for check under "Not verified, allowed
// by floor.json".
func allowedOf(t *testing.T, golden, check string) []string {
	t.Helper()
	lines := partOf(t, golden, "Not verified, allowed by floor.json")
	allowed := []string{strings.TrimPrefix(lines[0], "  "+check+": ")}
	for _, line := range lines[1:] {
		allowed = append(allowed, strings.TrimPrefix(line, "    "))
	}
	return allowed
}

// threeExample builds example 3's run with r as its compromised result.
func threeExample(r checks.Result) runner.Results {
	s := time.Second / 10
	return one([]string{"tidy", "compromised", "build", "lint", "vulnerabilities", "test"}, []checks.Result{
		{}, r, {Note: "tag sets: none"}, {}, {}, {Note: "host linux/amd64, seed 5237718940261535804"},
	}, []time.Duration{1 * s, 4 * s, 32 * s, 48 * s, 59 * s, 301 * s})
}

// TestTheThirdExampleOfTheSpec: section 7's third example, word for word, in CI with exit code 2.
// The check's own text is held by Task 9 and Task 12; here the report's layout is.
func TestTheThirdExampleOfTheSpec(t *testing.T) {
	want := golden(t, "example3.txt")
	run := threeExample(checks.Result{Outcome: checks.Error, Note: "a record in the public OSV archive cannot be read",
		Text: textOf(t, want, "compromised"), HeldUp: true})
	var b strings.Builder
	code := Write(&b, Input{Header: Header{"v0.1.0", "standard", "go1.27.3"}, Run: run, CI: true, Ledger: ledger.Embedded(), Suppressions: map[string]int{}})
	if code != 2 || b.String() != want {
		t.Fatalf("code %d, output:\n%s\nwant:\n%s", code, b.String(), want)
	}
}

// TestTheSettingOnRun: the same run with the setting on exits with 0, in CI too (6.4, lines 810
// to 812).
func TestTheSettingOnRun(t *testing.T) {
	want := golden(t, "unverified.txt")
	run := threeExample(checks.Result{Outcome: checks.Unverified, Note: "a record in the public OSV archive cannot be read",
		Text: textOf(t, want, "compromised"), Allowed: allowedOf(t, want, "compromised"), HeldUp: true})
	for _, ci := range []bool{false, true} {
		var b strings.Builder
		code := Write(&b, Input{Header: Header{"v0.1.0", "standard", "go1.27.3"}, Run: run, CI: ci, Ledger: ledger.Embedded(), Suppressions: map[string]int{}})
		if code != 0 || b.String() != want {
			t.Fatalf("CI %v: code %d, output:\n%s\nwant:\n%s", ci, code, b.String(), want)
		}
	}
}

const pointer = "compromised: held up by the OSV archive or its download, not by this code; see above.\n"

// TestThePointerLine: the line before the Result line when compromised is error, or a gap in CI,
// for a cause of the archive, and not unverified (7, rule 2; D1); once for the run, and never for
// a result without HeldUp, whatever the check's name.
func TestThePointerLine(t *testing.T) {
	heldError := checks.Result{Outcome: checks.Error, HeldUp: true}
	heldGap := checks.Result{Outcome: checks.Gap, Gap: "g", HeldUp: true}
	heldUnverified := checks.Result{Outcome: checks.Unverified, Allowed: []string{"x"}, HeldUp: true}
	cr := func(r checks.Result) []runner.CheckRun { return []runner.CheckRun{{Name: "compromised", Result: r}} }
	two := func(a, b checks.Result) runner.Results {
		return runner.Results{Modules: []runner.ModuleRun{{Module: &repo.Module{Path: "."}, Checks: cr(a)}, {Module: &repo.Module{Path: "tools"}, Checks: cr(b)}}}
	}
	tests := []struct {
		name string
		run  runner.Results
		ci   bool
		end  string
	}{
		{"error", one([]string{"compromised"}, []checks.Result{heldError}, []time.Duration{0}), false, "\n" + pointer + "Result: ERROR (compromised)\n"},
		{"a gap in CI", one([]string{"compromised"}, []checks.Result{heldGap}, []time.Duration{0}), true, "\n" + pointer + "Result: ERROR (compromised)\n"},
		{"a gap outside CI", one([]string{"compromised"}, []checks.Result{heldGap}, []time.Duration{0}), false, "\n\nResult: PASS with gaps (compromised)\n"},
		{"unverified in CI", one([]string{"compromised"}, []checks.Result{heldUnverified}, []time.Duration{0}), true, "\n\nResult: PASS; unverified: compromised\n"},
		{"an error of another cause", one([]string{"compromised"}, []checks.Result{{Outcome: checks.Error}}, []time.Duration{0}), false, "\n\nResult: ERROR (compromised)\n"},
		{"a gap of another check in CI", one([]string{"test"}, []checks.Result{{Outcome: checks.Gap, Gap: "g"}}, []time.Duration{0}), true, "\n\nResult: ERROR (test)\n"},
		{"two modules, once", two(heldError, heldError), false, "\n\n" + pointer + "Result: ERROR (compromised)\n"},
		{"one module fails, one is held up", two(checks.Result{Outcome: checks.Fail}, heldError), false,
			"\n\n" + pointer + "Result: FAIL (compromised); could not run: compromised\nRerun one check: go tool floor check compromised\n"},
	}
	for _, tt := range tests {
		var b strings.Builder
		Write(&b, Input{Run: tt.run, CI: tt.ci, Ledger: ledger.Embedded()})
		const held = "held up by the OSV archive"
		if !strings.HasSuffix(b.String(), tt.end) || strings.Count(b.String(), held) != strings.Count(tt.end, held) {
			t.Errorf("%s: output:\n%s\nwant it to end\n%s", tt.name, b.String(), tt.end)
		}
	}
}

// TestTheLineThatTheSettingWasNotNeeded: a part of its own before the end, once for the run, only
// when every module's result of the check carries it (6.4, lines 866 to 871; K7).
func TestTheLineThatTheSettingWasNotNeeded(t *testing.T) {
	ok := checks.Result{Unneeded: "U"}
	cr := func(r checks.Result) []runner.CheckRun { return []runner.CheckRun{{Name: "compromised", Result: r}} }
	two := func(a, b checks.Result) runner.Results {
		return runner.Results{Modules: []runner.ModuleRun{{Module: &repo.Module{Path: "."}, Checks: cr(a)}, {Module: &repo.Module{Path: "tools"}, Checks: cr(b)}}}
	}
	tests := []struct {
		name string
		run  runner.Results
		want bool
	}{
		{"one module", one([]string{"compromised"}, []checks.Result{ok}, []time.Duration{0}), true},
		{"two modules", two(ok, ok), true},
		{"one module without it", two(ok, checks.Result{Outcome: checks.Error}), false},
	}
	for _, tt := range tests {
		var b strings.Builder
		Write(&b, Input{Run: tt.run, Ledger: ledger.Embedded()})
		got := b.String()
		if tt.want && (!strings.HasSuffix(got, "\n\nU\n\nResult: PASS\n") || strings.Count(got, "\nU\n") != 1) || !tt.want && strings.Contains(got, "\nU\n") {
			t.Errorf("%s: output:\n%s", tt.name, got)
		}
	}
}

func TestAnUnverifiedResultWithNoEntryStopsWrite(t *testing.T) {
	var b strings.Builder
	run := one([]string{"compromised"}, []checks.Result{{Outcome: checks.Unverified}}, []time.Duration{0})
	v := panicOf(func() { Write(&b, Input{Run: run, Ledger: ledger.Embedded()}) })
	if want := "report: check compromised has the outcome unverified and no entry"; v != want || b.Len() != 0 {
		t.Errorf("Write panicked with %v and wrote %q, want %q and nothing", v, b.String(), want)
	}
}
```

In `TestHeadingsWithSeveralModules`, add the `unverified` half:

```go
	unv := runner.Results{Modules: []runner.ModuleRun{
		{Module: &repo.Module{Path: "."}, Toolchain: "go1.27.3", Checks: []runner.CheckRun{
			cr("compromised", checks.Result{}), cr("test", checks.Result{Outcome: checks.Gap, Gap: "g"})}},
		{Module: &repo.Module{Path: "tools"}, Toolchain: "go1.27.3", Checks: []runner.CheckRun{
			cr("compromised", checks.Result{Outcome: checks.Unverified, Allowed: []string{"the record x.json in the public OSV archive is not valid JSON", "Reason: r", "Left unchecked: u"}}),
			cr("test", checks.Result{})}},
	}}
	b.Reset()
	Write(&b, Input{Header: Header{Toolchain: "go1.27.3"}, Run: unv, Ledger: ledger.Embedded()})
	if want := "\n\nNot verified on this host\n  .: test: g\n\nNot verified, allowed by floor.json\n" +
		"  tools: compromised: the record x.json in the public OSV archive is not valid JSON\n    Reason: r\n    Left unchecked: u\n\n" +
		"Result: PASS with gaps (test); unverified: compromised\n"; !strings.HasSuffix(b.String(), want) {
		t.Errorf("output:\n%s\nwant it to end\n%s", b.String(), want)
	}
```

- [ ] **Step 3: Run the tests to see them fail**

Run: `go test ./internal/report/`
Expected: FAIL: `unknown field Allowed in struct literal`.

- [ ] **Step 4: Implement**, with the interface comments from the Interfaces block

`checks.Result` gains the three fields. In `report`:

- `judge` panics, before anything is written, for an `unverified` result with no `Allowed`:
  `report: check <name> has the outcome unverified and no entry`, with ` in module <path>` after the
  name when the run has several modules, as for a gap with no `Gap`.
- A part after `gaps`: the heading `Not verified, allowed by floor.json` and, for each module and
  check whose outcome is `unverified`, `  [<path>: ]<check>: <Allowed[0]>` and each later line of
  `Allowed` with four spaces before it; no part when there is none.
- A part after that: for each check in check order whose result in every module has a non-empty
  `Unneeded`, that text, once, from the first module.
- In `end`, after the suppressions and before the `Result:` line, once for each check, in check
  order, that has a result in some module with `HeldUp` set that is `error`, or with `HeldUp` set
  that is a gap while the run is in CI:
  `<check>: held up by the OSV archive or its download, not by this code; see above.` A result
  without `HeldUp` never gives it, nor does an `unverified` result.

The report still names no check: the pointer line takes the check's name from the run (D1).

- [ ] **Step 5: Run the whole suite**

Run: `go test ./...`, then `env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./...`, `gofmt -l .` and
`go vet ./...`
Expected: `ok` for every package under both toolchains; `gofmt` and `go vet` clean.

- [ ] **Step 6: Commit**

Message file: `Print the entries of unverified checks, the pointer to a cause in the OSV archive, and the line that the setting was not needed`,
a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| An unverified result with no entry | crash | only a mistake in gofloor makes one; printed, it would let a run pass with nothing listed (E17's rule for a gap) | `TestAnUnverifiedResultWithNoEntryStopsWrite` |
| The pointer line, the entry and the line that the setting was not needed | define-out | each is printed from the results; a run without them prints nothing more | `TestThePointerLine`, `TestTheLineThatTheSettingWasNotNeeded`, `TestTheSettingOnRun` |

Handlers callers must write: 0
```

```
git add internal/checks/check.go internal/report/report.go internal/report/report_test.go internal/report/testdata/example3.txt internal/report/testdata/unverified.txt
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```
