# Tasks 1 to 6: the cap on a line's tags, `fix` on gofloor's own tree, the toolchain line, and the 118 findings

Read `README.md` first. Spec: 4.1; 5, rule 3; 6.2, rule 4; 8, mechanic 2; 9.1; 9.4. Trials: H11,
"What ran", "What `fix` does", "What the 118 findings are", "Surprises"; H13; H19. Rulings G58 to
G67, U1 to U4, Z1, Z2.

### Task 1: A line of more than 16 tags is an error

**Files:**
- Modify: `internal/repo/tags.go` (`DiscoverTags`, a new `maxTagsInALine`)
- Modify: `internal/repo/tags_test.go` (every call of `DiscoverTags`, and a new test)
- Modify: `internal/checks/tidy_test.go` (its one call, line 36)
- Modify: `internal/runner/runner.go` (`runModule`)
- Test: `cmd/floor/proofs_test.go` (`TestALineOfManyTagsIsAnError`)
- Create: `testdata/fixtures/many-tags/go.mod`, `many.go`, `plain.go`

**Interfaces:**
- Consumes: plan 1's `TagPlan`, `smallestSet`, `discoveredIn`, `excludesTarget`, `readGoFiles`;
  plan 3's `prepared.stop`, `stoppedModule`.
- Produces: `func DiscoverTags(m *Module, toolchain string) (TagPlan, error)`
  The tag sets of 5, rule 3 for m. The error is the one the cap of G61 makes
  and the plan is then zero: a build line that the target allows by the
  file's name names more than `maxTagsInALine` discovered tags. Every other
  behaviour is as it is today.
- Produces: `const maxTagsInALine = 16`
  The most discovered tags one build line may name: 40 ms for a line of 16 under
  both toolchains, and the time doubles with every tag (H19).

The rules (G61, G62):

1. The count is `len(named)`, tested before each of the two calls of `smallestSet` in
   `DiscoverTags`: in the loop over the distinct constraints, after the `len(named) == 0` case, and
   in the loop over the test files, after `named := discoveredIn(f.expr, discovered)` (Z2).
2. A line over the cap gives the error
   `<file>: the build line names <n> tags, more than the 16 gofloor discovers in one line`, with
   `<file>` the file's slash path from the module and `<n>` the count; the first such file in
   `readGoFiles` order is the one named, since the loop over constraints keeps one line per text.
3. A file whose name `excludesTarget` takes out of the target is not judged in either loop, so its
   line gives no error. A file whose base name begins with `_` or `.` is not a build file and is not
   read at all (`Module.BuildFiles`).
4. In `runModule`, an error of `DiscoverTags` stops the module as `prepare` stops a refused one:
   `p.stop("build tags could not be discovered", lines(err))` and
   `return stoppedModule(p, in.Checks)`. Every check of the module is then `error` with the note
   `build tags could not be discovered`, the error's text is the first check's `Text`, and the run
   ends `Result: ERROR (tidy, compromised, build, lint, vulnerabilities, test)` with exit code 2.
5. `runner.Fix` reads no tag plan and changes in no particular.

- [ ] **Step 1: Write the failing tests**

In `internal/repo/tags_test.go`, every call becomes two values; the file's tests take
`plan, err := DiscoverTags(...)` and fail on `err != nil`, but `TestDiscoverTags`'s one-line forms
such as `DiscoverTags(m, "go1.27.3").Sets` become
`tags, err := DiscoverTags(m, "go1.27.3"); if err != nil { t.Fatal(err) }; tags.Sets`. Then:

```go
// TestDiscoverTagsRefusesMoreThan16Tags: a build line that names more than 16 discovered tags is
// an error, and a file whose name excludes the target gives none (G61).
func TestDiscoverTagsRefusesMoreThan16Tags(t *testing.T) {
	line := func(tags ...string) string { return "//go:build " + strings.Join(tags, " && ") + "\n\npackage p\n" }
	tags16 := []string{"t1", "t2", "t3", "t4", "t5", "t6", "t7", "t8", "t9", "t10", "t11", "t12", "t13", "t14", "t15", "t16"}
	tags17 := append(slices.Clone(tags16), "t17")

	m := loadModule(t, map[string]string{"a.go": "package p\n", "many.go": line(tags17...)})
	plan, err := DiscoverTags(m, "go1.27.3")
	if err == nil || err.Error() != "many.go: the build line names 17 tags, more than the 16 gofloor discovers in one line" {
		t.Fatalf("DiscoverTags gave %v, %v", plan, err)
	}
	if len(plan.Sets) != 0 || plan.Uncompiled != 0 || plan.Compiles != nil {
		t.Errorf("a refused discovery gave %+v", plan)
	}

	m = loadModule(t, map[string]string{"a.go": "package p\n", "many.go": line(tags16...)})
	plan, err = DiscoverTags(m, "go1.27.3")
	if err != nil {
		t.Fatal(err)
	}
	want := slices.Clone(tags16)
	slices.Sort(want)
	if !slices.ContainsFunc(plan.Sets, func(set []string) bool { return slices.Equal(set, want) }) {
		t.Errorf("the sets are %v, want one of the 16 tags in sorted order", plan.Sets)
	}

	m = loadModule(t, map[string]string{"a.go": "package p\n", "many_windows.go": line(tags17...)})
	if plan, err := DiscoverTags(m, "go1.27.3"); err != nil {
		t.Errorf("a file the target excludes gave %v, %v", plan, err)
	}
}
```

In `cmd/floor/proofs_test.go`, after `TestProofOneAlone`:

```go
// TestALineOfManyTagsIsAnError proves the cap by proof 1 alone, as TestProofOneAlone's fixtures
// are (G63): the module is stopped before any check, as a refused module is (G62).
func TestALineOfManyTagsIsAnError(t *testing.T) {
	code, out := runFloor(t, floortest.Fixture(t, "many-tags"), ledger.Embedded(), floortest.Env(t), "check")
	const cause = "many.go: the build line names 17 tags, more than the 16 gofloor discovers in one line"
	if code != 2 || strings.Count(out, cause) != 1 ||
		lastLine(out) != "Result: ERROR (tidy, compromised, build, lint, vulnerabilities, test)" {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
	for _, name := range []string{"tidy", "compromised", "build", "lint", "vulnerabilities", "test"} {
		if !strings.Contains(out, fmt.Sprintf("\n%-18serror   0.0 s   build tags could not be discovered\n", name)) {
			t.Errorf("no error line for %s:\n%s", name, out)
		}
	}
}
```

The fixture, three files:

- `testdata/fixtures/many-tags/go.mod`: `module example.com/manytags`, an empty line, `go 1.26.0`,
  and a newline.
- `many.go`: `//go:build t1 && t2 && t3 && t4 && t5 && t6 && t7 && t8 && t9 && t10 && t11 && t12 &&
  t13 && t14 && t15 && t16 && t17`, an empty line, `package manytags`, an empty line,
  `const Many = 1`.
- `plain.go`: `package manytags`, an empty line, `const Plain = 1`.

The fixture is no row's fixture: `TestRowProofs` reads `ledger.Embedded()`'s rows and does not name
it, and `testdata` is not searched by gofloor's own check (5, rule 7).

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/repo/ ./internal/runner/ ./cmd/floor/`
Expected: FAIL: `internal/repo` does not compile (`assignment mismatch: 2 variables but DiscoverTags
returns 1 value` from the edited `tags_test.go`); `cmd/floor` compiles and
`TestALineOfManyTagsIsAnError` fails, because the `DiscoverTags` of today has no cap and the run
does not print the error.

- [ ] **Step 3: Implement**, with the interface comments from the Interfaces block

The two counts of rule 1, the error of rule 2, and the stop of rule 4. `runModule` keeps its
`tags := repo.DiscoverTags(...)` where it is: the error path returns before `tags` is read, so the
line becomes `tags, err := repo.DiscoverTags(p.m, p.goCmd.Toolchain)` followed by
`if err != nil { p.stop("build tags could not be discovered", lines(err)); return stoppedModule(p, in.Checks) }`.
`lines` is already in the file.

- [ ] **Step 4: Run the gate** (Global Constraints, "Commands you run": tasks 1 and 2's three forms)

Expected: `ok` for every package in each form; `gofmt -l cmd internal` prints nothing; `go vet ./...`
is clean. Then run `go test ./cmd/floor -run TestALineOfManyTagsIsAnError -v` and read the step's
line: the subtest takes under a second on the maintainer's machine (G63; H19: 87 ms for the walk of a
17-tag line, and the module runs one `go version` probe and no check).

- [ ] **Step 5: Commit**

Message file: `Make a build line of more than 16 tags an error of the discovery`, a blank line,
then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| A build line of more than 16 tags | expose | the runner stops the module and prints the file and the count; exit 2 | `TestDiscoverTagsRefusesMoreThan16Tags`, `TestALineOfManyTagsIsAnError` |
| A file the target excludes by its name | define-out | it is not judged, so no cap applies and no error arises | `TestDiscoverTagsRefusesMoreThan16Tags` |
| DiscoverTags' second return | expose | its only two production callers are runModule and the tests | `TestALineOfManyTagsIsAnError` |

Handlers callers must write: 0
```

```
git add internal/repo/tags.go internal/repo/tags_test.go internal/checks/tidy_test.go internal/runner/runner.go cmd/floor/proofs_test.go testdata/fixtures/many-tags
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 2: `fix` on gofloor's own tree

**Files:**
- Modify: 35 `.go` files under `cmd/` and `internal/`, as `go tool floor fix` writes them

**Interfaces:**
- Consumes: plan 3's `fix`, its `lint`'s formatting and `tidy`'s repair.
- Produces: nothing; the change is the formatting of gofloor's own Go files.

- [ ] **Step 1: Run `fix` at the root of the worktree**

The environment (Global Constraints, "Commands you run"; H11, "What ran"): `go env GOMODCACHE` gives
the module cache; `GOPROXY` names its `cache/download` folder as one `file://` folder; `GOSUMDB=off`;
`XDG_CACHE_HOME` and `GOMODCACHE` name folders under a scratch folder outside the repository.

Run: `env XDG_CACHE_HOME=<scratch>/cache GOMODCACHE=<scratch>/mod GOPROXY=file://<the module cache>/cache/download GOSUMDB=off go run ./cmd/floor fix`

Expected (H11, "What `fix` does"): exit 0; `tidy              ok      0.0 s   nothing to change`;
`lint              ok      <n> s   formatted 35 files`; `Result: DONE`.

- [ ] **Step 2: Look at what changed**

Run: `git status --short`
Expected: 35 paths, each a `.go` file under `cmd/` or `internal/`, and nothing else. The diff is
composite literals broken one element to a line, as gofumpt writes them: 1173 lines added and 551
removed among the 35 `.go` files (H11's whole diff has 1175 and 551 with its own two `go.mod`
lines: H11, "What `fix` does").

- [ ] **Step 3: Run the gate** (tasks 1 and 2's three forms)

Expected: as in Task 1. A formatting change moves no test's expected text except a test that holds a
formatted literal; where one does, the run names it and the change is part of this task.

- [ ] **Step 4: Commit**

Message file: `Apply go tool floor fix to gofloor's own tree`, a blank line, then:

```
## Error surface

None added: the change is formatting, and no return, branch or parameter is new.
```

```
git add cmd internal
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 3: `toolchain go1.27.4`, and `floor.json` of profile `strict`

**Files:**
- Modify: `go.mod` (a `toolchain` line after the `go` line)
- Create: `floor.json`

**Interfaces:**
- Consumes: plan 2's `settings.Load`, plan 3's ledger of supported releases.
- Produces: nothing in code; the module's toolchain and the repository's policy.

- [ ] **Step 1: Write the two files**

`go.mod` keeps `go 1.26.0` and gains `toolchain go1.27.4` on the line after it (U2; 4.1).

`floor.json`, the text `init --profile strict` writes (G79): `{`, then `  "profile": "strict"`,
then `}`, each with a newline.

- [ ] **Step 2: See the header name both**

Run: `env XDG_CACHE_HOME=<scratch>/cache GOMODCACHE=<scratch>/mod GOPROXY=file://<the module cache>/cache/download GOSUMDB=off go run ./cmd/floor check tidy`

Expected: the first line reads
`floor (devel) · profile strict · go1.27.4 · target linux/amd64`, and the last is `Result: PASS`
(H11's form B had exactly that header, with the Go command's `go: downloading go1.27.4 (linux/amd64)`
on standard error: the Go command switches to the toolchain before it builds, H11, "Surprises").

- [ ] **Step 3: Run the gate** (from task 3: the first form is `go test ./...` under go1.27.4)

Expected: `ok` for every package in each form; `gofmt -l cmd internal` prints nothing; `go vet ./...`
is clean. The third form, `env GOTOOLCHAIN=go1.26.0 go test ./...`, passes in a module that names
`toolchain go1.27.4`, and the suite runs under go1.26.0 there: an exact `GOTOOLCHAIN` is not moved
by the `toolchain` line (H25, sections 1 and 3).

- [ ] **Step 4: Commit**

Message file: `Name go1.27.4 as the toolchain, and carry the strict profile`, a blank line, then:

```
## Error surface

None added.
```

```
git add go.mod floor.json
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 4: The 32 findings of `internal/floortest`

**Files:**
- Modify: `internal/floortest/archive.go`, `floortest.go`, `floortest_test.go`, `modproxy.go`,
  `tools.go`, `toolsdir.go`, `vulndb.go`
- Test: the changed package's own tests

**Interfaces:**
- Consumes: nothing new.
- Produces: nothing new; the package gains no exported name and changes no signature.

The findings are those of form B after `fix` (H11, "What the 118 findings are"; the line numbers are
those of `H11/out-lint-B-after-fix.txt`, form B after `fix`). Fix each as G67 says: `thelper`'s
`testing.TB` parameter is renamed `tb` and its uses follow (G67(a)); `errcheck`'s `Close` in a read
is `_ =` and in a `defer` of `os.RemoveAll` is checked or `_ =` as the site needs (G67(i));
`noctx`'s calls take the function the message names and the caller's context (G67(j)); `usetesting`'s
`os.MkdirTemp` in `Tools` keeps its behaviour with a suppression (G67(c)).

- [ ] **Step 1: Write down the findings of this task**

| Rule | Count | File:line |
| --- | --- | --- |
| `thelper` | 21 | `archive.go:26,74,96,122`; `floortest.go:34,49,81,94,124,142,171`; `modproxy.go:21,58,71,113,133`; `tools.go:38,51`; `toolsdir.go:15`; `vulndb.go:19,34` |
| `errcheck` | 6 | `archive.go:32`; `floortest_test.go:103,112,151,284`; `modproxy.go:191` |
| `noctx` | 4 | `archive.go:124`; `floortest_test.go:150,310`; `modproxy.go:73` |
| `usetesting` | 1 | `tools.go:61` |

The 21 `thelper` findings are all `parameter testing.TB should have name tb`; the four `thelper`
findings that are a helper not starting with `t.Helper()` are not this task's.

- [ ] **Step 2: Fix each as its message says**

`tb` for the parameter and its uses in the 21 functions (G67(a)); `_ = f.Close()` where the file is
read (G67(i)); `defer func() { _ = os.RemoveAll(...) }()` where the removal cannot lose a write, or
the checked form where it can, and the commit body says which. The test file's `errcheck` findings
are in tests: `t.Cleanup` with the error reported, or `_ =` (G67(i)). `archive.go:124`'s
`net.Listen` becomes `(*net.ListenConfig).Listen` with `context.Background()` where the test has no
context, and `modproxy.go:73`'s `exec.Command` becomes `exec.CommandContext`. `tools.go:61`'s
`os.MkdirTemp` keeps its behaviour and gains the suppression G67(c) gives, because the folder must
outlive the first caller's test and `RunTests` removes it:
`//nolint:usetesting // the folder must outlive the first caller's test; RunTests removes it`.

- [ ] **Step 3: See this package's findings gone**

Run: `env XDG_CACHE_HOME=<scratch>/cache GOMODCACHE=<scratch>/mod GOPROXY=file://<the module cache>/cache/download GOSUMDB=off go run ./cmd/floor check lint`

Expected: no `thelper`, `errcheck`, `noctx` or `usetesting` finding whose path begins
`internal/floortest/`; the total is 118 minus 32, and `Suppressions in this repo:` reads `2` with
`all 1` and `usetesting 1` under it; the `all 1` is the prose comment at
`internal/suppress/judge.go:130`, which task 6 rewrites.

- [ ] **Step 4: Run the gate and the own floor**

Expected: the three forms pass; `gofmt -l cmd internal` prints nothing; `go vet ./...` is clean; the
own floor's `Result:` is not `PASS` yet, because tasks 5 and 6 still hold findings (it must end
`FAIL (lint)` and no other check may be a failure).

- [ ] **Step 5: Commit**

Message file: `Fix the findings of internal/floortest`, a blank line, then:

```
## Error surface

| Item | Disposition | Reason | Test |
| --- | --- | --- | --- |
| os.MkdirTemp in Tools | expose, with a suppression | the folder must outlive the first caller's test, and RunTests removes it | the package's own tests |
| A Close whose error is dropped in a read | mask | `_ =` states that the read's result does not depend on it | the callers' tests |
| A Close in a defer that could lose a write | expose | the error is checked where the written bytes matter | the writer's test |
| exec.Command in modproxy | expose | the command's own error reaches the test | the proxy's test |

Handlers callers must write: 0
```

```
git add internal/floortest
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 5: The 33 findings of `internal/osv`, `internal/tools` and `internal/settings`

**Files:**
- Modify: `internal/osv/client.go`, `client_test.go`, `goog.go`, `load.go`, `load_test.go`, `ranges.go`,
  `record.go`, `refresh.go`, `semver.go`, `state.go`, `zip.go`
- Modify: `internal/tools/gocmd.go`, `gocmd_test.go`, `main_test.go`, `pinned.go`, `real_test.go`
- Modify: `internal/settings/settings.go`
- Test: each changed package's own tests

**Interfaces:**
- Consumes: nothing new.
- Produces: nothing new, but for `refresh.go`'s error's place in its result list (G67(h)).

The findings, as in Task 4's table (H11, "What the 118 findings are"):

| Rule | Count | File:line |
| --- | --- | --- |
| `errcheck` | 8 | `osv/client.go:98,111,127`; `osv/refresh.go:125`; `osv/state.go:20`; `osv/zip.go:97`; `tools/gocmd.go:153`; `tools/pinned.go:145` (eight, the last two in `tools`) |
| `modernize` | 6 | `osv/client_test.go:103` (`stringsseq`); `osv/goog.go:17` (`stringsseq`); `osv/record.go:39` (`errorsastype`); `osv/semver.go:49` (`stringsseq`); `tools/gocmd_test.go:89` (`mapsloop`); `tools/real_test.go:121` (`stringsseq`) (six) |
| `noctx` | 3 | `osv/client.go:174` (`net/http.NewRequest`); `osv/client_test.go:95` (`os/exec.Command`); `tools/main_test.go:52` (`os/exec.Command`) |
| `forcetypeassert` | 4 | `osv/client.go:64`; `osv/client_test.go:254`; `osv/load_test.go:268`; `settings/settings.go:202` |
| `staticcheck` | 3 | `osv/refresh.go:32` (`ST1008`); `osv/semver.go:55` (`QF1001`); `tools/main_test.go:61` (`QF1001`) |
| `errorlint` | 1 | `settings/settings.go:234` (a comparison with `==`) |
| `musttag` | 5 | `osv/ranges.go:123`; `osv/record.go:37,133,143`; `tools/real_test.go:162` |
| `exhaustive` | 1 | `osv/ranges.go:92` (`notCovered`) |
| `thelper` | 1 | `osv/load_test.go:472` (a helper not starting with `t.Helper()`) |
| `nilerr` | 1 | `tools/pinned.go:202` |

The counts above are 33 in all: 8 `errcheck`, 6 `modernize`, 3 `noctx`, 4 `forcetypeassert`, 3
`staticcheck`, 1 `errorlint`, 5 `musttag`, 1 `exhaustive`, 1 `thelper`, 1 `nilerr`.

- [ ] **Step 1: Fix each as its message says, and the four that G67 rules**

`refresh.go:32`'s error becomes the last result and its callers follow (G67(h)); `errorlint`'s `%v`
becomes `%w` where the error is wrapped and `==` becomes `errors.Is` (G67(f)); `exhaustive`'s switch
at `osv/ranges.go:92` gains the case `notCovered` with no statement and a comment that says why
nothing is done there: it is the range that goes on to the next, as the code does today; no
`default` (G67(g)); `pinned.go:202`'s entry that cannot be examined keeps its behaviour with the
suppression G67(b) gives: `//nolint:nilerr // an entry that cannot be examined is no tool to use;
the build that follows fails if the folder is unusable`. `musttag` gains a tag for each exported
field of the struct at the named line, and where the wire name must stay the Go name the tag is the
field's own name. `forcetypeassert` writes `v, ok := x.(T)`. `QF1001` applies De Morgan's law.
`modernize`'s three shapes are `strings.SplitSeq`, `errors.AsType` and `maps.Copy`, each as its
message names. `errcheck` in `osv` follows G67(i): a `Close` after a write is checked, a read's is
`_ =`.

- [ ] **Step 2: See these packages' findings gone**

Run: `env XDG_CACHE_HOME=<scratch>/cache GOMODCACHE=<scratch>/mod GOPROXY=file://<the module cache>/cache/download GOSUMDB=off go run ./cmd/floor check lint`

Expected: no finding whose path begins `internal/osv/`, `internal/tools/` or
`internal/settings/settings.go`; `Suppressions in this repo:` reads `3` with `all 1`, `nilerr 1`
and `usetesting 1` under it; task 6 removes the `all 1`.

- [ ] **Step 3: Run the gate and the own floor**

Expected: as in Task 4; the own floor still ends `FAIL (lint)` for Task 6's packages, and no other
check fails.

- [ ] **Step 4: Commit**

Message file: `Fix the findings of internal/osv, internal/tools and internal/settings`, a blank
line, then the error-surface table: one row per disposition, the `nilerr` suppression with its
reason, `ST1008`'s move of the error to the last result, and each `errcheck` site's choice of `_ =`
or a checked error.

```
git add internal/osv internal/tools internal/settings
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```

### Task 6: The 53 findings of `cmd/floor`, `internal/checks`, `internal/report`, `internal/repo` and `internal/suppress`

**Files:**
- Modify: `cmd/floor/compromised_test.go`, `fix_test.go`, `lint_test.go`, `proofs_test.go`,
  `run_test.go`
- Modify: `internal/checks/gotest.go`, `gotest_test.go`, `compromised.go`, `compromised_test.go`,
  `grace.go`, `lint.go`, `lint_test.go`, `lintfix_test.go`, `vulnerabilities.go`,
  `vulnerabilities_test.go`
- Modify: `internal/report/report_test.go`
- Modify: `internal/repo/tags.go`, `experiments_test.go`
- Modify: `internal/suppress/judge.go`, `directive.go`
- Test: each changed package's own tests

**Interfaces:**
- Consumes: nothing new.
- Produces: nothing new.

The findings, as in Task 4's table (H11, "What the 118 findings are"):

| Rule | Count | File:line |
| --- | --- | --- |
| `errcheck` | 1 | `internal/checks/compromised_test.go:861` (`conn.Close`) |
| `modernize` | 13 | `cmd/floor/compromised_test.go:70,323`; `fix_test.go:46,195`; `proofs_test.go:195`; `run_test.go:346`; `internal/checks/compromised_test.go:158,994`; `internal/report/report_test.go:711,795`; `internal/repo/experiments_test.go:25` (`stringsseq`/`FieldsSeq`); `internal/repo/tags.go:392`; `internal/suppress/directive.go:27` |
| `noctx` | 1 | `cmd/floor/run_test.go:710` (`net.Listen`) |
| `thelper` | 3 | `cmd/floor/compromised_test.go:61,89`; `internal/checks/vulnerabilities_test.go:151` |
| `staticcheck` | 6 | `cmd/floor/run_test.go:730` (`SA1000`); `internal/checks/gotest.go:359` (`QF1001`); `internal/checks/gotest_test.go:540` (`QF1001`); `internal/checks/lint_test.go:470` (`SA1000`); `internal/report/report_test.go:274` (`QF1001`); `internal/report/report_test.go:899` (`SA4006`) |
| `errorlint` | 11 | `cmd/floor/run_test.go:293,326`; `internal/checks/vulnerabilities.go:307,310,314,324,337,360,369,372,378` |
| `musttag` | 4 | `internal/checks/compromised.go:167`; `internal/checks/gotest.go:383`; `internal/checks/grace.go:26`; `internal/checks/lint.go:301` |
| `exhaustive` | 1 | `internal/checks/compromised.go:103` (`osv.Ready`) |
| `dupword` | 3 | `internal/repo/tags.go:542`; `internal/report/report_test.go:328,338` |
| `gocritic` | 3 | `cmd/floor/lint_test.go:87` (`argOrder`); `cmd/floor/run_test.go:730` (`regexpMust`); `internal/checks/lint_test.go:470` (`regexpMust`) |
| `ineffassign` | 1 | `internal/report/report_test.go:899` |
| `makezero` | 2 | `internal/checks/lintfix_test.go:204,209` |
| `wastedassign` | 1 | `internal/report/report_test.go:899` |
| `nolintlint` | 3 | `internal/suppress/judge.go:130`, one finding per fault of the scan (G67(e)) |

The counts are 53 in all. The three `nolintlint` findings are one prose comment that begins
`// nolint` and reads as a directive: gofloor's own code must never write the two slashes before
`nolint`, and the comment is rewritten to say "a nolint comment" (G67(e)). The three findings in
`cmd/floor/proofs_test.go` and `internal/repo/tags.go` are at H11's lines, which are those of a tree
without task 1; find them by rule and message, since task 1 moves those lines.

- [ ] **Step 1: Fix each as its message says, and the ones G67 rules**

`SA1000` and `regexpMust` at `run_test.go:730` and `lint_test.go:470`: hold the pattern in a
variable whose name says it is invalid, and compile it with `regexp.Compile` where the test wants
the error, with no suppression (G67(d)). `errorlint`'s `%v` becomes `%w` and the text of each error
stays; the comparisons become `errors.Is` (G67(f)). `exhaustive`'s switch at
`internal/checks/compromised.go:103` gains the case `osv.Ready` with no statement and a comment that
says why nothing is done there: it is the state in which the check goes on to judge the
dependencies, as the code does today; no `default` (G67(g)). `judge.go:130`'s comment is rewritten
without the two slashes before `nolint` (G67(e)). `argOrder` takes the arguments in the order the
message asks for. `SA4006`, `ineffassign` and `wastedassign` at `report_test.go:899` are one dead
assignment: the variable is declared with `var` and the unused assignment removed. `makezero` makes
the slice with length 0 and a capacity. `QF1001` applies De Morgan's law. `modernize`'s shapes are
`strings.SplitSeq`, `strings.FieldsSeq` and, where the `range` is over a slice already, the form the
message names. `dupword` deletes the repeated word. `errcheck` at `compromised_test.go:861` is in a
test: `t.Cleanup` with the error reported, or `_ =` (G67(i)). `thelper`'s three are helpers that
gain `t.Helper()` as their first line.

- [ ] **Step 2: See every finding gone**

Run: `env XDG_CACHE_HOME=<scratch>/cache GOMODCACHE=<scratch>/mod GOPROXY=file://<the module cache>/cache/download GOSUMDB=off go run ./cmd/floor check build lint`

Expected (G67's state): `build             ok` with `tag sets: none; live` only after task 14, so
`tag sets: none` here; `lint              ok`; `Suppressions in this repo: 2` with `nilerr 1` and
`usetesting 1` under it; `Result: PASS`.

Run: `env XDG_CACHE_HOME=<scratch>/cache GOMODCACHE=<scratch>/mod GOPROXY=file://<the module cache>/cache/download GOSUMDB=off go run ./cmd/floor check tidy build lint test`

Expected: `Result: PASS` on Linux with no network, `test ok` with the host line and the seed.

- [ ] **Step 3: Run the gate and the own floor**

Expected: the three forms pass; `gofmt -l cmd internal` prints nothing; `go vet ./...` is clean; the
own floor ends `Result: PASS` and `Suppressions in this repo: 2` (G59, G67).

- [ ] **Step 4: Commit**

Message file: `Fix the last findings, so that gofloor passes its own floor`, a blank line, then the
error-surface table: one row for each site where a dropped error became checked, one for each
suppression with its reason, and a row for each of `exhaustive`'s two empty cases.

```
git add cmd internal
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -F <message file>
```
