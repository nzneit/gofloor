# Task 20: examples 1 and 3 of section 7, and the suite's time

Read `README.md` first. Spec: 7, the first and third examples; 9.3. Rulings G10, G56; decision
W19.

### Task 20: The examples, and what the suite now takes

**Files:**
- Create: `internal/report/testdata/example1.txt`
- Modify: `internal/report/report_test.go`, `cmd/floor/compromised_test.go`

**Interfaces:**
- Consumes: every earlier task.
- Produces: nothing new.

`internal/report/testdata/example1.txt` is section 7's first example as this plan assumes it (W19;
"Spec wording this plan assumes", item 13): the failing advisories form one group of the row
`vulnerabilities`, with its heading and `Why:` line, and the warning prints under it; and the `lint`
line counts 60 fixable findings, gofumpt's, not 111 (W24; the same section, item 22). The other
lines are the spec's, word for word, with a newline at the end of the last line:

```
floor v0.1.0 · profile standard · go1.27.3 · target linux/amd64

tidy              ok      0.1 s
compromised       ok      0.3 s
build             ok      3.2 s   tag sets: none; cluster; e2e
lint              FAIL    5.1 s   265 findings, 60 fixable with: go tool floor fix
vulnerabilities   FAIL    6.0 s   5 past grace, 2 inside it
test              ok     30.4 s   host linux/amd64, seed 1846304985172261937; tests behind tags cluster, e2e compiled, not run

lint
  errcheck (62): an error result is dropped
    Why: a dropped error hides a failed write or close.
    Fix: handle the error, or suppress with //nolint:errcheck // <reason>
    internal/cluster/registry.go:40:16  Error return value of `ln.Close` is not checked
    ...

vulnerabilities
  vulnerabilities (5): a dependency or the standard library has a known vulnerability whose fix is published
    Why: a published vulnerability is the first thing an attacker tries, and its fix is there to take.
    GO-2026-6603  golang.org/x/net v0.57.0  FAIL  past grace since 2026-10-22
      Called from internal/cluster/cluster.go:407
      Fix: go get golang.org/x/net@v0.60.0
    ...
  GO-2026-6865  github.com/klauspost/compress v1.19.2  warning  fails from 2026-11-19
    Fix: go get github.com/klauspost/compress@v1.20.2
  ...

Suppressions in this repo: 0
Result: FAIL (lint, vulnerabilities)
Rerun one check: go tool floor check lint
```

- [ ] **Step 1: Write the tests**

In `internal/report/report_test.go`:

```go
// TestTheFirstExampleOfTheSpec: section 7's first example, as this plan assumes it (W19), from
// stand-ins; the real runs of the proofs hold each part to its form (G56).
func TestTheFirstExampleOfTheSpec(t *testing.T) {
	s := time.Second / 10
	run := one([]string{"tidy", "compromised", "build", "lint", "vulnerabilities", "test"}, []checks.Result{
		{}, {}, {Note: "tag sets: none; cluster; e2e"},
		{Outcome: checks.Fail, Note: "265 findings, 60 fixable with: go tool floor fix", Groups: []checks.Group{{Rule: "errcheck", Count: 62,
			Lines: []string{"internal/cluster/registry.go:40:16  Error return value of `ln.Close` is not checked", "..."}}}},
		{Outcome: checks.Fail, Note: "5 past grace, 2 inside it", Groups: []checks.Group{{Rule: "vulnerabilities", Count: 5,
			Lines: []string{"GO-2026-6603  golang.org/x/net v0.57.0  FAIL  past grace since 2026-10-22", "  Called from internal/cluster/cluster.go:407",
				"  Fix: go get golang.org/x/net@v0.60.0", "..."}}},
			Text: []string{"GO-2026-6865  github.com/klauspost/compress v1.19.2  warning  fails from 2026-11-19", "  Fix: go get github.com/klauspost/compress@v1.20.2", "..."}},
		{Note: "host linux/amd64, seed 1846304985172261937; tests behind tags cluster, e2e compiled, not run"},
	}, []time.Duration{1 * s, 3 * s, 32 * s, 51 * s, 60 * s, 304 * s})
	var b strings.Builder
	code := Write(&b, Input{Header: Header{"v0.1.0", "standard", "go1.27.3"}, Run: run, Ledger: ledger.Embedded(), Suppressions: map[string]int{}})
	if want := golden(t, "example1.txt"); code != 1 || b.String() != want {
		t.Fatalf("code %d, output:\n%s\nwant:\n%s", code, b.String(), want)
	}
}
```

The finding of `lint` is a line of the group here, not a `Finding`, so that the expected file holds
slashes on every host; the proofs hold a real finding's form (Task 11).

In `cmd/floor/compromised_test.go`, `TestTheWayOutOfTheSpec`, whose invocation comes from
`testInvocation` (Tasks 11 and 16) with the built tools, the suite's database and the fixed dates,
also wants, from its real run of example 3: `"\nlint              ok "`,
`"\nvulnerabilities   ok "`, and
`"\n\nSuppressions in this repo: 0\n" + heldUp + "\nResult: ERROR (compromised)\n"` at the end of the
output (plan 2's "Deferred", row "7": example 3 as a whole real run).

- [ ] **Step 2: Run the tests**

Run: `go test ./internal/report/ ./cmd/floor/ -run 'TestTheFirstExampleOfTheSpec|TestTheWayOutOfTheSpec'`
Expected: PASS. A failure is a defect of the task that owns the text; fix it there and name it in
the commit body.

- [ ] **Step 3: Run the whole suite in its three forms, and time it**

Run each form with the shell's `time` in front of `go test -count=1 ./...` (bash and fish both have
`time`). The whole suite took 17 s on this machine before this plan (G10). Each row's two proofs are
whole runs that now also run golangci-lint (0.2 to 0.7 s; H2, item 11) and govulncheck (0.3 to 0.7
s; H5, section 11), and Tasks 11 to 13 and 16 add 66 such runs, and every existing test that runs
`check` runs both tools too (H8, finding 8); the plan expects the suite to take about 60 to 90 s
under go1.27.3 with warm caches (an estimate, not measured). Write the three times, and
the time of `cmd/floor` alone, in the commit body and as a Y item under "Changes made while the plan
was executed" in the README. If a form takes more than three minutes, report it to the controller
before the commit.

- [ ] **Step 4: Commit**

Message file: `Reproduce the first example of section 7, and hold the third to a whole real run`, a
blank line, then `Error surface: none added.`, a blank line, and the three times.

```
git add internal/report/testdata/example1.txt internal/report/report_test.go cmd/floor/compromised_test.go docs/plans/2026-11-22-plan-3-tools/README.md
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```
