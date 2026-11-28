# Tasks 12 and 13: a row's evidence, and the readable ledger document

Read `README.md` first. Spec: 9.1, point 4; 9.2; 9.5; 9.6; 11, point 3; 14, points 4 and 16. Trials:
H16, sections 1 to 3; H18; H22, item 3. Rulings G84 to G88, U8, U16, U18, Z7 to Z11.

### Task 12: A row's evidence

**Files:**
- Modify: `internal/ledger/ledger.go` (`Row.Evidence`, four types, `Without`'s clone)
- Modify: `internal/ledger/ledger.json` (every row's `evidence`)
- Test: `internal/ledger/ledger_test.go` (`TestEveryRowHasEvidence`, `TestRowAndWithout`)

**Interfaces:**
- Consumes: plan 1's `ledger.Parse` (which refuses an unknown field), `Embedded`, `Row`, `Without`.
- Produces: `Row.Evidence *Evidence`
  One row's numbers: the day of the measurement and the same two repositories
  for every row. Nil is a row that has none, which a test rules out (9.2).
- Produces: `type Evidence struct { Date string; Repos []RepoEvidence }`
  The day, `YYYY-MM-DD`, and one entry for each repository of 9.1 point 4, in
  that order: the first adopter, then the canary (U18).
- Produces: `type RepoEvidence struct { Name, Commit, Toolchain string; Findings, Time *Measurement; Read *ReadSample }`
  One repository's cells for one row: Name as U18 says, the commit measured,
  the toolchain line written beside it; Findings for a lint row and Read for a
  lint row; Time, in milliseconds, for a row of another check; a cell that does
  not apply is nil.
- Produces: `type Measurement struct { Number *int; NotMeasured string }`
  A number, or the sentence that says why it was not measured; exactly one of
  the two is set, and a measured zero is Number with 0 (G84). A time is in milliseconds.
- Produces: `type ReadSample struct { Read, WouldFix *int; NotMeasured string }`
  How many of a lint rule's first ten findings were read, and how many of them
  the row's fix would repair; or the sentence (G86).

The JSON names are Z7's.

Task 12 measures nothing. It writes H16's numbers for the first adopter (G85); task 19 measures
once, with the network, on both repositories, and rewrites every cell from that run (G110). The
cells task 12 writes: each lint row's `Findings` on the first adopter as in G85's list, and 0 for
the 13 rules with no line; the five other rows' `Time` on the first adopter, the medians of H16,
section 2(b), in milliseconds: `tidy` 0, `build` 7400 (4.8 + 2.6 s) and `test` 45300 (43.2 + 2.1
s); the date `2026-11-25`; the commit `ed08ae8`; and the toolchain line `toolchain go1.27.3`,
written into H16's copy. A cell that was not measured holds a sentence that says why (Z7): on the
first adopter, `compromised` and `vulnerabilities` hold `not measured yet: this check's run needs
the network`, and the 32 read samples hold `not measured yet: the first ten findings were not
read`; on the canary every cell holds `not measured yet: the canary's run needs the network`. The
canary's entry is `github/gh-actions-lock` at `90ae563599cf303ff91eb5b46277ff04f5d2b4fc`, with the
toolchain line `toolchain go1.27.3` that H16 wrote into its copy (H16, head and section 3(b)), under
the same date; its dependencies are not on the machine.

- [ ] **Step 1: Write the failing tests**

```go
// TestEveryRowHasEvidence: every row holds the day and the two repositories, and every cell is a
// number or the sentence that says why, never a default (9.1, point 4; G84, G88).
func TestEveryRowHasEvidence(t *testing.T) {
	repos := []string{"rollproof", "github/gh-actions-lock"}
	for _, r := range Embedded().Rows {
		e := r.Evidence
		if e == nil || !regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`).MatchString(e.Date) {
			t.Errorf("row %q: evidence %+v", r.Rule, e)
			continue
		}
		if len(e.Repos) != len(repos) {
			t.Errorf("row %q: %d repositories", r.Rule, len(e.Repos))
			continue
		}
		for i, re := range e.Repos {
			if re.Name != repos[i] || re.Commit == "" || re.Toolchain == "" {
				t.Errorf("row %q: repository %d is %+v", r.Rule, i, re)
			}
			if r.Check == "lint" {
				if re.Findings == nil || re.Read == nil || re.Time != nil || !measured(re.Findings) || !measuredRead(re.Read) {
					t.Errorf("row %q: a lint row's cells are %+v", r.Rule, re)
				}
			} else if re.Time == nil || re.Findings != nil || re.Read != nil || !measured(re.Time) {
				t.Errorf("row %q: another row's cells are %+v", r.Rule, re)
			}
		}
	}
}

// measured: exactly one of a number and a sentence, and the number is not negative.
func measured(m *Measurement) bool {
	return m.Number != nil && m.NotMeasured == "" && *m.Number >= 0 || m.Number == nil && m.NotMeasured != ""
}

// measuredRead: exactly one of two numbers and a sentence; the numbers are not negative, and no
// more would be fixed than were read.
func measuredRead(r *ReadSample) bool {
	return r.Read != nil && r.WouldFix != nil && r.NotMeasured == "" && *r.Read >= 0 && *r.WouldFix <= *r.Read ||
		r.Read == nil && r.WouldFix == nil && r.NotMeasured != ""
}
```

`TestRowAndWithout` gains: row 0 is `tidy`, which has a `Time` and no `Findings`, so the writes go
through the first row whose check is `lint`; the file imports `slices`:

```go
	lint := slices.IndexFunc(off.Rows, func(r Row) bool { return r.Check == "lint" })
	*off.Rows[lint].Evidence.Repos[0].Findings.Number = 0
	*off.Rows[lint].Evidence.Repos[0].Read.Read = 0
```

The writes come after two variables have taken `l.Rows[lint]`'s two numbers; the test then
fails unless both are unchanged, as it does for `Tools[0].Version`.

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/ledger/`
Expected: FAIL: the package's tests do not compile: `r.Evidence undefined (type Row has no field
or method Evidence)`.

- [ ] **Step 3: Implement**, with the interface comments from the Interfaces block

The four types, `Row.Evidence`, `Without`'s deep clone of it, and every row's `evidence` in
`ledger.json` by the numbers above. The 32 lint rows' Findings on the first adopter are H16's, in
G85's list, and 0 for the 13 rules with no line: `bodyclose`, `makezero`, `recvcheck`,
`copyloopvar`, `durationcheck`, `gocheckcompilerdirectives`, `goimports`, `misspell`, `nilnesserr`,
`nolintlint`, `reassign`, `unconvert`, `usetesting`.

- [ ] **Step 4: Run the gate and the own floor**

Expected: the three forms pass; `gofmt -l cmd internal` prints nothing; `go vet ./...` clean; the own
floor ends `Result: PASS` with `Suppressions in this repo: 2`.

- [ ] **Step 5: Commit**

Message file: `Record each row's evidence`, a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| A row with no evidence | expose | nil, and the test names the row (9.2) | `TestEveryRowHasEvidence` |
| A cell that was not measured | expose | the sentence says why, and the test tells it from a zero (G88) | `TestEveryRowHasEvidence` |
| An unknown field in a row's evidence | aggregate | Parse's unknown-field refusal | `TestParseRefusesUnknownFields` |

Handlers callers must write: 0
```

```
git add internal/ledger
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 13: The readable ledger document

**Files:**
- Create: `internal/ledger/document.go`, `internal/ledger/document_test.go`
- Create: `docs/ledger.md` (written by the test's `-update`)

**Interfaces:**
- Consumes: task 12's `Evidence`, `RepoEvidence`, `Measurement`, `ReadSample`; plan 3's `Ledger`,
  `Row`, `Tools`, `SupportedGoReleases`, `Ledger.Tool`.
- Produces: `func (l *Ledger) Document() []byte`
  The document of G87: a title, one sentence that says what it is and the
  command that writes it again, the supported Go releases, the tools, and one
  section for each check in the order of section 5, with a table of its rows.
  Every text is written as it is, with each character Markdown reads escaped by
  a backslash before it. It changes only when the ledger does.
- Produces: `func TestTheDocumentMatchesTheLedger(t *testing.T)`
  Fails when `docs/ledger.md`'s bytes differ from `Embedded().Document()`, and
  prints the command that rewrites it; with `-update` it writes the file.

The rules (G87, G88, Z10, Z11):

1. The parts, in order: `# The ledger`; the sentence of "Fixed texts"; `## Supported Go releases`,
   then one line, `- <release>` each; `## Tools`, then one line for each tool,
   `- <name> <version>, built from <package> with <toolchain>`; then, for each check in
   the order of section 5, `## <check>` and a table.
2. A `lint` row's table's columns are `Rule`, `Tool`, `Defect class`, `Why`, `Fix`, `Findings on
   rollproof`, `Findings on github/gh-actions-lock`, `Read sample on rollproof`, `Read sample on
   github/gh-actions-lock`, `Date`. The other checks' tables' columns are `Rule`, `Tool`, `Defect
   class`, `Why`, `Fix`, `Time on rollproof (ms)`, `Time on github/gh-actions-lock (ms)`, `Date`.
3. A cell: a number in decimal and without a unit (`189`, `7400`); the sentence as it
   is; a read sample as `<read>/<would fix>`; a group that does not apply as `-`.
4. The escape: each of `|`, `<`, `>`, `*`, `_`, a backtick, `[`, `]` and `\` gains a backslash before
   it; a newline in a text would break the table and no text holds one (H18). It is one function.
5. The document's last line is a newline; the file's bytes are LF.
6. `-update` is a flag of the test: it writes `Document()` to `docs/ledger.md` and passes.

- [ ] **Step 1: Write the failing tests**

```go
// TestTheDocumentMatchesTheLedger: docs/ledger.md is what the embedded ledger generates, and the
// failure prints the command that writes it again (G88).
func TestTheDocumentMatchesTheLedger(t *testing.T) {
	path := filepath.Join(floortest.ModuleRoot(t), "docs", "ledger.md")
	want := Embedded().Document()
	if *update {
		if err := os.WriteFile(path, want, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("docs/ledger.md differs from the ledger; write it with:\n  go test ./internal/ledger -run TestTheDocumentMatchesTheLedger -update")
	}
}
```

and a unit test of the escape: a row whose five texts hold every character of rule 4, in a ledger of
the test's own, gives each one escaped once.

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/ledger/`
Expected: FAIL: `l.Document undefined`, and `docs/ledger.md: no such file or directory`.

- [ ] **Step 3: Implement**, with the interface comments from the Interfaces block

- [ ] **Step 4: Write the document, and read it**

Run: `go test ./internal/ledger -run TestTheDocumentMatchesTheLedger -update`
Then read `docs/ledger.md`: 37 rows, one section for each of the six checks, the lint table with the
ten columns of rule 2, and each of the 15 texts that hold a character Markdown reads written with
its backslash (H18).

- [ ] **Step 5: Run the gate and the own floor**

Expected: the three forms pass; `gofmt -l cmd internal` prints nothing; `go vet ./...` clean; the own
floor ends `Result: PASS` with `Suppressions in this repo: 2` (a Markdown file at `docs/ledger.md`
is no Go file and gofloor's own check reads none of it).

- [ ] **Step 6: Commit**

Message file: `Generate docs/ledger.md from the ledger, with a test that holds the two together`,
a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| A document that differs from the ledger | expose | the test fails and names the command that rewrites it (G88) | `TestTheDocumentMatchesTheLedger` |
| A text with a character Markdown reads | mask | one escape function puts a backslash before each (G87) | `TestTheDocumentEscapesWhatMarkdownReads` |

Handlers callers must write: 0
```

```
git add internal/ledger docs/ledger.md
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```
