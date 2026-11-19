# Tasks 1 and 2: the module, the ledger, `floor.json`

Read `README.md` first. Spec sections: 4.1, 4.3, 6.1, 6.3, 9.2.

### Task 1: The module and the ledger

**Files:**
- Create: `go.mod`
- Create: `.gitattributes`
- Create: `internal/ledger/ledger.go`
- Create: `internal/ledger/ledger.json`
- Test: `internal/ledger/ledger_test.go`

**Interfaces:**
- Consumes: nothing.
- Produces: `module internal/ledger`
  The rules this gofloor version ships with: for each rule, its check, the tool
  that finds it, the defect class, the reason and the fix that the report
  prints, and the fixture its proofs use; and the Go releases this version was
  proven with. A ledger is a value, never shared state.
- Produces: `type Ledger struct { SupportedGoReleases []string; Rows []Row }`
  SupportedGoReleases are minor lines such as "1.26", oldest first. Rows are in
  the order of the checks of section 5.
- Produces: `type Row struct { Rule, Check, Tool, Version, Toolchain, DefectClass, Reason, Fix, Fixture string; Expect []string }`
  One rule. Tool is "go" for the Go command; Version and Toolchain stay empty
  for it (9.2). Fix is empty when the fix comes from the tool's output. Fixture
  is a slash path from gofloor's module root; Expect is text its proof 1 output
  must contain.
- Produces: `func Embedded() *Ledger`
  The rules this version ships with. Each call gives a new value, which the
  caller may change without affecting any other call. Panics if those rules do
  not parse, which a test rules out.
- Produces: `func Parse(data []byte) (*Ledger, error)`
  Reads a ledger file; an unknown field or a value of the wrong type is an
  error.
- Produces: `func (l *Ledger) Row(rule string) (Row, bool)`
  The row named rule; false when this ledger has none.
- Produces: `func (l *Ledger) Without(rule string) *Ledger`
  A copy with the row named rule removed: "switched off" of 9.3. l is
  unchanged.
- Produces: `func (l *Ledger) HasCheck(check string) bool`
  True when at least one row belongs to the check named check.

- [ ] **Step 1: Create `go.mod` and `.gitattributes`**

`go.mod`:

```
module github.com/nzneit/gofloor

go 1.26.0
```

`.gitattributes` (so that a Windows checkout gives `tidy` and the seed the same bytes):

```
* text=auto eol=lf
```

- [ ] **Step 2: Write `internal/ledger/ledger.json`**

Exact content. The `expect` values match the fixtures that Tasks 8 to 10 write.

```json
{
  "supported_go_releases": ["1.26", "1.27"],
  "rows": [
    {
      "rule": "tidy",
      "check": "tidy",
      "tool": "go",
      "defect_class": "go.mod or go.sum does not match the code",
      "reason": "a module file that differs from the code builds differently on another machine.",
      "fix": "go tool floor fix",
      "fixture": "testdata/fixtures/tidy",
      "expect": ["-require example.com/dep v0.0.0"]
    },
    {
      "rule": "build",
      "check": "build",
      "tool": "go",
      "defect_class": "the code does not compile or does not pass go vet",
      "reason": "code that does not compile cannot ship, and vet's findings are mistakes that compile.",
      "fixture": "testdata/fixtures/build-vet",
      "expect": ["main.go:19:13  show passes lock by value"]
    },
    {
      "rule": "test",
      "check": "test",
      "tool": "go",
      "defect_class": "a test fails, races or depends on the order of tests",
      "reason": "a failing test, a data race or an order dependence is a defect that otherwise ships.",
      "fixture": "testdata/fixtures/test-race",
      "expect": ["--- FAIL: TestCounter", "race detected"]
    }
  ]
}
```

- [ ] **Step 3: Write the failing tests in `internal/ledger/ledger_test.go`**

```go
func TestEmbeddedParses(t *testing.T) {
	l := Embedded()
	if want := []string{"1.26", "1.27"}; !slices.Equal(l.SupportedGoReleases, want) {
		t.Fatalf("SupportedGoReleases = %v, want %v", l.SupportedGoReleases, want)
	}
	var rules []string
	for _, r := range l.Rows {
		rules = append(rules, r.Rule)
	}
	if want := []string{"tidy", "build", "test"}; !slices.Equal(rules, want) {
		t.Fatalf("rules = %v, want %v", rules, want)
	}
}

func TestRowsOfTheGoCommandAreComplete(t *testing.T) {
	for _, r := range Embedded().Rows {
		if r.Check == "" || r.DefectClass == "" || r.Reason == "" || r.Fixture == "" || len(r.Expect) == 0 {
			t.Errorf("row %q lacks a field: %+v", r.Rule, r)
		}
		if r.Tool != "go" || r.Version != "" || r.Toolchain != "" {
			t.Errorf("row %q: tool %q, version %q, toolchain %q; a row of the Go command names no version (9.2)",
				r.Rule, r.Tool, r.Version, r.Toolchain)
		}
	}
}

func TestRowAndWithout(t *testing.T) {
	l := Embedded()
	if r, ok := l.Row("tidy"); !ok || r.Fix != "go tool floor fix" {
		t.Fatalf("Row(tidy) = %+v, %v", r, ok)
	}
	if _, ok := l.Row("nope"); ok {
		t.Fatal("Row(nope) found a row")
	}
	off := l.Without("build")
	if _, ok := off.Row("build"); ok || off.HasCheck("build") {
		t.Fatal("Without(build) kept the build row")
	}
	if !l.HasCheck("build") || len(l.Rows) != 3 {
		t.Fatal("Without changed the ledger it was called on")
	}
}

func TestParseRefusesUnknownFields(t *testing.T) {
	_, err := Parse([]byte(`{"supported_go_releases":["1.26"],"rows":[{"rule":"x","colour":"red"}]}`))
	if err == nil {
		t.Fatal("Parse accepted an unknown field")
	}
}
```

- [ ] **Step 4: Run the tests to see them fail**

Run: `go test ./internal/ledger/`
Expected: FAIL, `undefined: Embedded`.

- [ ] **Step 5: Implement `internal/ledger/ledger.go`**, with the interface comments from the
  Interfaces block

`//go:embed ledger.json`; JSON field names are the snake_case keys of Step 2 (`defect_class`,
`supported_go_releases`); `version` and `toolchain` are `omitempty`. `Parse` uses a
`json.Decoder` with `DisallowUnknownFields`. `Without` copies the slices.

- [ ] **Step 6: Run the tests to see them pass**

Run: `go test ./internal/ledger/`
Expected: `ok`.

- [ ] **Step 7: Commit**

```
git add go.mod .gitattributes internal/ledger
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Add the module and the ledger with the rows of tidy, build and test"
```

### Task 2: `floor.json` and the profiles

**Files:**
- Create: `internal/settings/settings.go`
- Test: `internal/settings/settings_test.go`

**Interfaces:**
- Consumes: nothing.
- Produces: `module internal/settings`
  The policy one run applies: a profile of section 6.1 and the overrides that
  the root module's floor.json writes, checked by the rules of 6.3. Knows every
  key the file may hold; plan 2 adds the compromised object as one more entry.
- Produces: `type Policy struct { Profile string; GraceDays int; Counts string; Reasons map[string]string }`
  Profile is "standard" or "strict". GraceDays is the grace period in days, 0
  for none. Counts is "called", "imported" or "required". Reasons maps an object
  name such as "vulnerabilities" to the reason written for its looser values.
- Produces: `func ForProfile(name string) (Policy, bool)`
  The values of the named profile with no overrides: standard is 14 days and
  "called", strict is 0 days and "required" (6.1). False for any other name.
- Produces: `func Parse(data []byte) (Policy, error)`
  The policy that the content of a floor.json gives. Every error message begins
  "floor.json: " and names the key at fault, or says what is wrong where no key
  is at fault (not valid JSON, not one object, text after it).
- Produces: `func Load(dir string) (Policy, error)`
  The policy for the module whose folder is dir: ForProfile("standard") when
  dir holds no floor.json, else Parse of its content. A floor.json that cannot
  be read is an error.

- [ ] **Step 1: Write the failing tests in `internal/settings/settings_test.go`**

```go
func TestParseValid(t *testing.T) {
	spec := "Policy allows seven days for a fix that needs a regression run."
	tests := []struct {
		name, in string
		want     Policy
	}{
		{"empty object", `{}`, Policy{Profile: "standard", GraceDays: 14, Counts: "called"}},
		{"strict", `{"profile": "strict"}`, Policy{Profile: "strict", GraceDays: 0, Counts: "required"}},
		{"example of 6.3", `{"profile": "strict", "vulnerabilities": {"grace_days": 7, "reason": "` + spec + `"}}`,
			Policy{Profile: "strict", GraceDays: 7, Counts: "required", Reasons: map[string]string{"vulnerabilities": spec}}},
		{"tighter needs no reason", `{"vulnerabilities": {"grace_days": 3, "counts": "required"}}`,
			Policy{Profile: "standard", GraceDays: 3, Counts: "required"}},
		{"one reason for two looser values", `{"profile": "strict", "vulnerabilities": {"grace_days": 7, "counts": "called", "reason": "r"}}`,
			Policy{Profile: "strict", GraceDays: 7, Counts: "called", Reasons: map[string]string{"vulnerabilities": "r"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse([]byte(tt.in))
			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Parse(%s) = %+v, %v; want %+v", tt.in, got, err, tt.want)
			}
		})
	}
}

func TestParseRefuses(t *testing.T) {
	tests := []struct{ in, want string }{
		{``, "floor.json: not valid JSON"},
		{`[]`, "floor.json: the file must hold one JSON object"},
		{`{} {}`, "floor.json: text after the JSON object"},
		{`{"colour": 1}`, `floor.json: unknown key "colour"`},
		{`{"vulnerabilities": {"grace": 3}}`, `floor.json: unknown key "vulnerabilities.grace"`},
		{`{"profile": "strict", "profile": "standard"}`, `floor.json: key "profile" appears twice`},
		{`{"vulnerabilities": {"counts": "called", "counts": "required"}}`, `floor.json: key "vulnerabilities.counts" appears twice`},
		{`{"profile": "lenient"}`, `floor.json: profile must be "standard" or "strict"`},
		{`{"profile": null}`, "floor.json: profile must not be null"},
		{`{"vulnerabilities": null}`, "floor.json: vulnerabilities must not be null"},
		{`{"vulnerabilities": {"reason": null}}`, "floor.json: vulnerabilities.reason must not be null"},
		{`{"vulnerabilities": {"reason": 5}}`, "floor.json: vulnerabilities.reason must be a string"},
		{`{"vulnerabilities": "x"}`, "floor.json: vulnerabilities must be an object"},
		{`{"vulnerabilities": {"grace_days": -1}}`, "floor.json: vulnerabilities.grace_days must be a whole number from 0"},
		{`{"vulnerabilities": {"grace_days": 7.5}}`, "floor.json: vulnerabilities.grace_days must be a whole number from 0"},
		{`{"vulnerabilities": {"grace_days": "7"}}`, "floor.json: vulnerabilities.grace_days must be a whole number from 0"},
		{`{"vulnerabilities": {"counts": "all"}}`, `floor.json: vulnerabilities.counts must be "called", "imported" or "required"`},
		{`{"vulnerabilities": {"grace_days": 21}}`,
			"floor.json: vulnerabilities.reason is required, because grace_days 21 is looser than the standard profile's 14"},
		{`{"vulnerabilities": {"grace_days": 21, "reason": "   "}}`,
			"floor.json: vulnerabilities.reason is required, because grace_days 21 is looser than the standard profile's 14"},
		{`{"profile": "strict", "vulnerabilities": {"grace_days": 7, "counts": "imported"}}`,
			`floor.json: vulnerabilities.reason is required, because grace_days 7 is looser than the strict profile's 0 and counts "imported" is looser than the strict profile's "required"`},
		{`{"vulnerabilities": {"reason": "x"}}`,
			"floor.json: vulnerabilities.reason is set, but no value in vulnerabilities is looser than the standard profile"},
		{`{"vulnerabilities": {"reason": ""}}`,
			"floor.json: vulnerabilities.reason is set, but no value in vulnerabilities is looser than the standard profile"},
		{`{"vulnerabilities": {"grace_days": 14, "reason": "x"}}`,
			"floor.json: vulnerabilities.reason is set, but no value in vulnerabilities is looser than the standard profile"},
	}
	for _, tt := range tests {
		_, err := Parse([]byte(tt.in))
		// Every message is exact, except that "not valid JSON" is followed by ": " and the decoder's text.
		ok := err != nil && (err.Error() == tt.want ||
			(tt.want == "floor.json: not valid JSON" && strings.HasPrefix(err.Error(), tt.want+": ")))
		if !ok {
			t.Errorf("Parse(%s) error = %v, want %q", tt.in, err, tt.want)
		}
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	if got, err := Load(dir); err != nil || got.Profile != "standard" || got.GraceDays != 14 {
		t.Fatalf("Load with no floor.json = %+v, %v", got, err)
	}
	if err := os.Mkdir(filepath.Join(dir, "floor.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil || !strings.HasPrefix(err.Error(), "floor.json: cannot read") {
		t.Fatalf("Load of a floor.json that is a folder: %v", err)
	}
}
```

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/settings/`
Expected: FAIL, `undefined: Parse`.

- [ ] **Step 3: Implement `internal/settings/settings.go`**, with the interface comments from the
  Interfaces block

Read the object with `json.Decoder.Token`: the first token must be `{`; for each key, refuse a
repeat, and decode its value into a `json.RawMessage`; after `}` the next `Token` must be `io.EOF`.
Use the same reader for a nested object, so that its keys are checked too. A raw value `null` for
any key, at either level, is refused as `floor.json: <key> must not be null`, with the key written
as in the unknown-key message. Then apply a table of objects, holding only `vulnerabilities` in
plan 1, each with its keys and an apply function; plan 2 adds `compromised` to that table and one
field to `Policy`, and nothing else changes.

"Looser" (6.3): a larger `grace_days`, or a `counts` earlier in the order `called`, `imported`,
`required`. A `reason` that is not a JSON string is refused as
`floor.json: <object>.reason must be a string`. A `reason` key beside no looser value is refused
whatever its text, an empty one included. Beside a looser value, a `reason` counts only when it
holds a character for which `unicode.IsSpace` is false. Read `grace_days` only from a raw value
whose first byte is a digit (so neither `"7"`, which `json.Number` would accept, nor `-1`), and
whose text `strconv.Atoi` accepts. `Reasons` stays nil when no object has a reason.

- [ ] **Step 4: Run the tests to see them pass**

Run: `go test ./internal/settings/`
Expected: `ok`.

- [ ] **Step 5: Commit**

```
git add internal/settings
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Read floor.json into a policy of the standard or strict profile"
```
