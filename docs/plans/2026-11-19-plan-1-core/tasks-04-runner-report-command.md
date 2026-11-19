# Tasks 11 to 14: the runner, the report, the command and the proofs

Read `README.md` first. Spec sections: 4.2, 4.4, 5 rules 1, 2, 7 and 12, 5.1, 7, 8 mechanic 2,
9.3.

### Task 11: The runner

**Files:**
- Create: `internal/runner/runner.go`
- Test: `internal/runner/runner_test.go` (package `runner_test`)

**Interfaces:**
- Consumes: `checks.Check`, `checks.Input`, `checks.Shared`, `checks.Result`, the outcomes (Task 8);
  `repo.Repo`, `repo.Module`, `repo.GoMod`, `repo.ChooseToolchain`, `repo.DiscoverTags`,
  `repo.TagPlan` (Tasks 3 to 5); `tools.Go`, `tools.Go.Probe`, `tools.Go.Fetch`, `tools.ExecFunc`,
  `tools.Output` (Task 7).
- Produces: `module internal/runner`
  Runs a list of checks on every module of a repository, in order, once each
  module's toolchain is chosen and probed and its dependencies are fetched, and
  keeps a check from running where rules 1, 2, 7 and 12 of section 5 say. Knows
  no check by name, only what each declares, so a new check needs no change.
- Produces: `type Input struct { Repo *repo.Repo; Checks []checks.Check; Shared checks.Shared; Supported []string; Now func() time.Time }`
  One run: the modules, the checks in run order, what every check shares, the
  supported Go releases, and the clock that times each check (nil: time.Now).
- Produces: `type CheckRun struct { Name string; Result checks.Result; Took time.Duration }`
  One check's result on one module, and how long it ran; 0 when it did not.
- Produces: `type ModuleRun struct { Module *repo.Module; Toolchain string; Checks []CheckRun }`
  One module's results, one for each check of Input.Checks in order, and the
  toolchain gofloor set for it, empty when it refused the module.
- Produces: `type Results struct { Modules []ModuleRun }`
  The results of one run, a ModuleRun for each module in Repo order.
- Produces: `func Run(ctx context.Context, in Input) Results`
  Before the first check, chooses each module's toolchain, probes every module
  not refused and fetches its dependencies; then runs the checks module by
  module. A module refused, unprobed or whose go.mod cannot be read has error
  for every check, with the cause in the first check's Text only. A failed fetch
  makes error only the checks that need dependencies.

- [ ] **Step 1: Write the failing tests in `internal/runner/runner_test.go`**

```go
// floor gives stand-ins for the six checks of section 5, in order, with the relations that
// section 5 gives them. The stand-in for build declares NeedsPackages, as those for lint and
// vulnerabilities do; the real Build decides it itself (Task 9). All but compromised need
// dependencies (M2). Each returns outs[name] (OK when absent) and counts its runs.
func floor(outs map[string]checks.Outcome) ([]checks.Check, map[string]*int) {
	runs := map[string]*int{}
	mk := func(name string, needs, deps bool, stop string, after ...string) checks.Check {
		n := new(int)
		runs[name] = n
		return checks.Check{Name: name, NeedsPackages: needs, NeedsDependencies: deps, StopNote: stop, After: after,
			Run: func(_ context.Context, in checks.Input) checks.Result {
				*n++
				return checks.Result{Outcome: outs[name]}
			}}
	}
	return []checks.Check{
		mk("tidy", false, true, ""),
		mk("compromised", false, false, "a compromised dependency"),
		mk("build", true, true, "the build failed"),
		mk("lint", true, true, "", "build"),
		mk("vulnerabilities", true, true, "", "build"),
		mk("test", true, true, "", "compromised", "build"),
	}, runs
}

// module makes a module at path with go line goLine in a new temporary folder, writing its go.mod
// and each named file as "package p\n", since the runner reads them; write its body.
func module(t *testing.T, path, goLine string, files ...string) *repo.Module

// goCmd answers go version as the toolchain in GOTOOLCHAIN would and go mod download with
// success, or with a failure in the folder failFetch, and logs each call as "probe <toolchain>"
// or "fetch <toolchain>".
func goCmd(log *[]string, failFetch string) tools.ExecFunc {
	return func(_ context.Context, dir string, env, argv []string) tools.Output {
		tc := ""
		for _, kv := range env {
			if v, ok := strings.CutPrefix(kv, "GOTOOLCHAIN="); ok {
				tc = v
			}
		}
		if argv[1] == "mod" {
			*log = append(*log, "fetch "+tc)
			if dir == failFetch {
				return tools.Output{Code: 1, Stderr: "go: example.com/notthere@v1.0.0: module lookup disabled by GOPROXY=off\n"}
			}
			return tools.Output{}
		}
		*log = append(*log, "probe "+tc)
		return tools.Output{Stdout: "go version " + tc + " " + runtime.GOOS + "/" + runtime.GOARCH + "\n"}
	}
}

// run runs cs on mods with goCmd's answers and the supported releases 1.26 and 1.27; write its
// body.
func run(t *testing.T, cs []checks.Check, mods ...*repo.Module) runner.Results

// outcomes gives "<outcome>|<note>" for each check of module i; write its body.
func outcomes(r runner.Results, i int) map[string]string

func TestAFailureDoesNotStopTheChecksAfterIt(t *testing.T) {
	cs, runs := floor(map[string]checks.Outcome{"tidy": checks.Fail})
	run(t, cs, module(t, ".", "1.27.3", "main.go"))
	for name, n := range runs {
		if *n != 1 {
			t.Errorf("%s ran %d times", name, *n)
		}
	}
}

func TestAFailedBuildStopsTheChecksThatNeedCompiledCode(t *testing.T) {
	cs, runs := floor(map[string]checks.Outcome{"build": checks.Fail})
	got := outcomes(run(t, cs, module(t, ".", "1.27.3", "main.go")), 0)
	for _, name := range []string{"lint", "vulnerabilities", "test"} {
		if got[name] != "not run|the build failed" || *runs[name] != 0 {
			t.Errorf("%s: %q, %d runs", name, got[name], *runs[name])
		}
	}
	if *runs["compromised"] != 1 {
		t.Error("a failed build stopped compromised")
	}
}

func TestAFailedCompromisedStopsTheTests(t *testing.T) {
	cs, runs := floor(map[string]checks.Outcome{"compromised": checks.Fail})
	got := outcomes(run(t, cs, module(t, ".", "1.27.3", "main.go")), 0)
	if got["test"] != "not run|a compromised dependency" || *runs["test"] != 0 {
		t.Errorf("test: %q", got["test"])
	}
	for _, name := range []string{"build", "lint", "vulnerabilities"} {
		if *runs[name] != 1 {
			t.Errorf("a failed compromised stopped %s", name)
		}
	}
}

func TestTheFirstCauseIsNamed(t *testing.T) {
	cs, _ := floor(map[string]checks.Outcome{"compromised": checks.Fail, "build": checks.Fail})
	if got := outcomes(run(t, cs, module(t, ".", "1.27.3", "main.go")), 0)["test"]; got != "not run|a compromised dependency" {
		t.Errorf("test: %q", got)
	}
	cs, _ = floor(map[string]checks.Outcome{"compromised": checks.Fail})
	got := outcomes(run(t, cs, module(t, ".", "1.27.3")), 0)
	if got["build"] != "not run|no packages" || got["test"] != "not run|no packages" {
		t.Errorf("no packages: %v", got)
	}
}

func TestOnlyAFailureStops(t *testing.T) {
	for _, o := range []checks.Outcome{checks.Error, checks.Gap, checks.Unverified} {
		cs, runs := floor(map[string]checks.Outcome{"compromised": o, "build": o})
		run(t, cs, module(t, ".", "1.27.3", "main.go"))
		if *runs["test"] != 1 || *runs["lint"] != 1 {
			t.Errorf("an outcome %v stopped a check", o)
		}
	}
}

func TestAModuleWithoutPackages(t *testing.T) {
	cs, runs := floor(nil)
	got := outcomes(run(t, cs, module(t, ".", "1.27.3", "_gen.go")), 0)
	if *runs["tidy"] != 1 || *runs["compromised"] != 1 {
		t.Error("tidy and compromised must run in a module without packages")
	}
	for _, name := range []string{"build", "lint", "vulnerabilities", "test"} {
		if got[name] != "not run|no packages" {
			t.Errorf("%s: %q", name, got[name])
		}
	}
}

func TestARefusedModule(t *testing.T) {
	cs, runs := floor(nil)
	var log []string
	r := runner.Run(context.Background(), runner.Input{
		Repo: &repo.Repo{Modules: []*repo.Module{module(t, ".", "1.25.0", "main.go"), module(t, "tools", "1.27.3", "t.go"),
			module(t, "empty", "1.25.0")}},
		Checks: cs, Shared: checks.Shared{Exec: goCmd(&log, "")}, Supported: []string{"1.26", "1.27"},
	})
	refused := r.Modules[0]
	if refused.Toolchain != "" || !slices.Equal(log, []string{"probe go1.27.3", "fetch go1.27.3"}) {
		t.Errorf("toolchain %q, Go commands %q", refused.Toolchain, log)
	}
	for i, c := range refused.Checks {
		if c.Result.Outcome != checks.Error || c.Result.Note != "Go release not supported" || (i == 0) != (len(c.Result.Text) > 0) {
			t.Errorf("%s: %+v", c.Name, c.Result)
		}
	}
	if !strings.HasPrefix(refused.Checks[0].Result.Text[0], "The go line names Go 1.25,") {
		t.Errorf("cause = %q", refused.Checks[0].Result.Text)
	}
	if *runs["tidy"] != 1 || r.Modules[1].Checks[0].Result.Outcome != checks.OK {
		t.Error("a refused module stopped the other module's checks")
	}
	// A refused module with no packages: every check is error all the same, never not run.
	if got := outcomes(r, 2); got["build"] != "error|Go release not supported" || got["test"] != "error|Go release not supported" {
		t.Errorf("refused module without packages: %v", got)
	}
}

func TestAFailedFetch(t *testing.T) {
	cs, runs := floor(nil)
	var log []string
	root, other := module(t, ".", "1.27.3", "main.go"), module(t, "tools", "1.27.3", "t.go")
	r := runner.Run(context.Background(), runner.Input{
		Repo: &repo.Repo{Modules: []*repo.Module{root, other}}, Checks: cs,
		Shared: checks.Shared{Exec: goCmd(&log, root.Dir)}, Supported: []string{"1.26", "1.27"},
	})
	got := outcomes(r, 0)
	for _, name := range []string{"tidy", "build", "lint", "vulnerabilities", "test"} {
		if got[name] != "error|dependencies could not be fetched" {
			t.Errorf("%s: %q", name, got[name])
		}
	}
	want := []string{"the dependencies of this module could not be fetched", "  go: example.com/notthere@v1.0.0: module lookup disabled by GOPROXY=off"}
	if text := r.Modules[0].Checks[0].Result.Text; !slices.Equal(text, want) || len(r.Modules[0].Checks[2].Result.Text) != 0 {
		t.Errorf("Text = %q", text)
	}
	if *runs["compromised"] != 2 || *runs["tidy"] != 1 || *runs["build"] != 1 || *runs["test"] != 1 {
		t.Errorf("runs: compromised %d, tidy %d, build %d, test %d", *runs["compromised"], *runs["tidy"], *runs["build"], *runs["test"])
	}
	if got := outcomes(r, 1); got["tidy"] != "ok|" || got["test"] != "ok|" {
		t.Errorf("a failed fetch in one module stopped the other's checks: %v", got)
	}
}

// TestAFailedFetchWinsOverNoPackages: in a module with no packages whose fetch failed, every check
// that needs dependencies is error, as for a refused module (M2). The stand-in for build declares
// NeedsPackages false, as the real Build does.
func TestAFailedFetchWinsOverNoPackages(t *testing.T) {
	cs, _ := floor(nil)
	cs[2].NeedsPackages = false
	var log []string
	m := module(t, ".", "1.27.3", "_gen.go")
	r := runner.Run(context.Background(), runner.Input{
		Repo: &repo.Repo{Modules: []*repo.Module{m}}, Checks: cs,
		Shared: checks.Shared{Exec: goCmd(&log, m.Dir)}, Supported: []string{"1.26", "1.27"},
	})
	got := outcomes(r, 0)
	for _, name := range []string{"tidy", "build", "test"} {
		if got[name] != "error|dependencies could not be fetched" {
			t.Errorf("%s: %q", name, got[name])
		}
	}
}

func TestAToolchainThatCannotBeHad(t *testing.T) {
	cs, runs := floor(nil)
	r := runner.Run(context.Background(), runner.Input{
		Repo: &repo.Repo{Modules: []*repo.Module{module(t, ".", "1.27.3", "main.go")}}, Checks: cs, Supported: []string{"1.26", "1.27"},
		Shared: checks.Shared{Exec: func(context.Context, string, []string, []string) tools.Output {
			return tools.Output{Code: 1, Stderr: "go: download go1.27.3 for linux/amd64: toolchain not available\n"}
		}},
	})
	m := r.Modules[0]
	if m.Toolchain != "go1.27.3" || *runs["tidy"] != 0 {
		t.Fatalf("toolchain %q, tidy ran %d times", m.Toolchain, *runs["tidy"])
	}
	for _, c := range m.Checks {
		if c.Result.Outcome != checks.Error || c.Result.Note != "toolchain go1.27.3 could not be had" {
			t.Errorf("%s: %+v", c.Name, c.Result)
		}
	}
	if text := m.Checks[0].Result.Text; !strings.HasPrefix(text[0], "the toolchain go1.27.3 could not be had") || !slices.ContainsFunc(text, func(l string) bool { return strings.Contains(l, "toolchain not available") }) {
		t.Errorf("Text = %q", text)
	}
}

func TestAGoModThatCannotBeRead(t *testing.T) {
	cs, _ := floor(nil)
	m := module(t, ".", "", "main.go")
	m.GoModErr = errors.New("go.mod:3: repeated go statement")
	r := run(t, cs, m)
	if c := r.Modules[0].Checks[0]; c.Result.Outcome != checks.Error || c.Result.Note != "go.mod cannot be read" || c.Result.Text[0] != "go.mod cannot be read: go.mod:3: repeated go statement" {
		t.Errorf("%+v", c.Result)
	}
}

func TestProbesComeBeforeTheFirstCheck(t *testing.T) {
	var log []string
	c := checks.Check{Name: "tidy", Run: func(_ context.Context, in checks.Input) checks.Result {
		log = append(log, "check "+in.Go.Toolchain)
		return checks.Result{}
	}}
	runner.Run(context.Background(), runner.Input{
		Repo:   &repo.Repo{Modules: []*repo.Module{module(t, ".", "1.27.3", "a.go"), module(t, "tools", "1.26.0", "b.go")}},
		Checks: []checks.Check{c}, Shared: checks.Shared{Exec: goCmd(&log, "")}, Supported: []string{"1.26", "1.27"},
	})
	want := []string{"probe go1.27.3", "probe go1.26.0", "fetch go1.27.3", "fetch go1.26.0", "check go1.27.3", "check go1.26.0"}
	if !slices.Equal(log, want) {
		t.Fatalf("order = %q, want %q", log, want)
	}
}

func TestAnAfterEntryNotInTheRunIsPassedOver(t *testing.T) {
	cs, runs := floor(nil)
	run(t, []checks.Check{cs[0], cs[5]}, module(t, ".", "1.27.3", "main.go")) // tidy and test only
	if *runs["test"] != 1 {
		t.Fatal("test did not run without compromised and build")
	}
}

func TestDurations(t *testing.T) {
	cs, _ := floor(nil)
	var log []string
	ticks := []time.Duration{0, time.Second, 3 * time.Second, 6 * time.Second}
	start := time.Unix(0, 0)
	i := 0
	r := runner.Run(context.Background(), runner.Input{
		Repo: &repo.Repo{Modules: []*repo.Module{module(t, ".", "1.27.3", "main.go")}}, Checks: cs[:2],
		Shared: checks.Shared{Exec: goCmd(&log, "")}, Supported: []string{"1.26", "1.27"},
		Now: func() time.Time { d := ticks[i]; i++; return start.Add(d) },
	})
	if got := []time.Duration{r.Modules[0].Checks[0].Took, r.Modules[0].Checks[1].Took}; !slices.Equal(got, []time.Duration{time.Second, 3 * time.Second}) {
		t.Fatalf("Took = %v", got)
	}
}
```

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/runner/`
Expected: FAIL, `undefined: runner.Run`.

- [ ] **Step 3: Implement `internal/runner/runner.go`**, with the interface comments from the
  Interfaces block

First pass over the modules: a module with `GoModErr` gets the note `go.mod cannot be read` and the
cause `go.mod cannot be read: <err>`; otherwise `repo.ChooseToolchain(m.GoMod, in.Supported)`, and
a refusal gives the choice's `Note` and `Refusals`. Second pass: for each module not stopped,
`tools.Go{Dir: m.Dir, Toolchain: <choice>, Env: in.Shared.Env, Exec: in.Shared.Exec}.Probe(ctx)`;
an error gives the note `toolchain <toolchain> could not be had` and the error's lines as the
cause. Third pass (M2), in module order: `Fetch(ctx)` with the same `Go` for each module not
stopped; an error is kept with the module, and its lines are the fetch's cause.

Fourth pass, module by module: a stopped module gets `Result{Outcome: checks.Error, Note:
<note>}` for every check, with `Text: <cause>` on the first only. Otherwise
`tags := repo.DiscoverTags(m, toolchain)`, and for each check in order, the first that applies:

1. `Error` with the note `dependencies could not be fetched` when it declares `NeedsDependencies`
   and the module's fetch failed, with the fetch's cause as `Text` on the first such check only
   (M2); a failed fetch wins over "no packages", as a refusal and a failed probe do;
2. `NotRun` with the note `no packages` when it declares `NeedsPackages` and `tags.Sets` is empty
   (M6);
3. `NotRun` with the `StopNote` of the earliest check in run order that is in its `After` and gave
   `Fail` in this module;
4. else run it with `checks.Input{Shared: in.Shared, Module: m, Go: <its Go>, Tags: tags}`,
   calling `Now` once just before and once just after, and nowhere else.

The module's other checks run after a failed fetch: plan 2's `compromised` reads only `go.mod`,
and a module the proxy no longer serves may be the one a `MAL-` record names.

- [ ] **Step 4: Run the tests to see them pass**

Run: `go test ./internal/runner/`
Expected: `ok`.

- [ ] **Step 5: Commit**

```
git add internal/runner
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Run the checks module by module after the toolchain probes, with the stops of rules 2 and 12"
```

### Task 12: The report

**Files:**
- Create: `internal/report/report.go`
- Create: `internal/report/testdata/example2.txt`, `two-modules.txt`
- Test: `internal/report/report_test.go` (package `report`)

**Interfaces:**
- Consumes: `runner.Results`, `runner.ModuleRun`, `runner.CheckRun` (Task 11); `checks.Result`,
  `checks.Group`, `checks.Finding`, the outcomes (Task 8); `repo.Skip`, `repo.Module` (Task 3);
  `ledger.Ledger`, `ledger.Row`, and in tests `ledger.Embedded` (Task 1).
- Produces: `module internal/report`
  The one plain-text output of section 7 and the exit code of 4.4, made from
  the results of a run. Knows each check only by its name and its result, and
  writes nothing until it has the whole run.
- Produces: `type Header struct { Version, Profile, Toolchain string }`
  The first line's parts: gofloor's version, the profile and the root module's
  toolchain. An empty Profile or Toolchain is left out of the line.
- Produces: `type Input struct { Header Header; Run runner.Results; Skipped []repo.Skip; CI bool; Dir string; Ledger *ledger.Ledger; Suppressions map[string]int }`
  One report: the results, the skipped folders, whether the run is in CI, the
  folder the command ran in (findings print relative to it), the ledger for
  each rule's text, and suppressions per rule, nil when not counted.
- Produces: `func Write(w io.Writer, in Input) int`
  Writes the whole output of one run (section 7) and returns its exit code.
- Produces: `func ExitCode(r runner.Results, ci bool) int`
  1 when a check failed; else 2 when a check is error or, in CI, has a Gap;
  else 0 (4.4). Not run and unverified never raise it.
- Produces: `func WriteError(w io.Writer, h Header, cause string) int`
  For a run that stops before its checks: the header, a blank line and
  "Result: ERROR (<cause>)". Returns 2.
- Produces: `func WriteUsage(w io.Writer, usage bool, valid []string, cause string) int`
  For a command line gofloor does not accept: the usage line when usage is
  true, the valid check names, and "Result: ERROR (<cause>)". Returns 2.

The layout, which section 7 fixes where it shows it and C13 fixes where it does not. The parts
are separated by one blank line; a part with nothing to print is left out.

1. The header: `floor <Version>`, then ` · profile <Profile>` and ` · <Toolchain>` when not empty,
   then ` · target linux/amd64`.
2. The summary: one line per check, `fmt.Sprintf("%-18s%-6s %4.1f s", name, outcome, seconds)`,
   then three spaces and the note when there is one. With more than one module, one block per
   module, each headed by its `Path`, followed by ` · <toolchain>` when that is set and differs from
   the header's, the blocks separated by a blank line.
3. One section per check that has `Groups` or `Text`, modules in order and checks in order, headed
   `<check>`, or `<check> · <path>` with more than one module. Per group: `  <rule> (<count>):
   <defect class>`, `    Why: <reason>`, `    Fix: <fix>` when the group's or the row's fix is not
   empty; each finding as `    <path>:<line>:<col>  <message's first line>` (no `:<col>` when it is
   0, and `    <path>  <message's first line>` when `Line` is 0), each later line of the message as
   `      <line>`, the path from `filepath.Rel(Dir, File)` (the file as it is when that fails); then
   each of `Lines` as `    <line>`. A rule with no row prints `  <rule> (<count>)` alone. Then
   each of `Text` as `  <line>`.
4. `Skipped folders`, then per skip `  <path>: module not checked; <why>` or
   `  <path>: Go files not checked; <why>`.
5. `Not verified on this host`, then per check with a `Gap`: `  <check>: <gap>`, with `<path>: `
   before it when the run has more than one module. Plan 2 adds the heading
   `Not verified, allowed by floor.json` between this part and the end.
6. The end, with no blank lines inside: when `Suppressions` is not nil,
   `Suppressions in this repo: <total>` and `  <rule> <count>` per rule in name order; then the
   `Result:` line; then, when a check failed, `Rerun one check: go tool floor check <first failed>`.

The `Result:` line (7, rule 2), with each check named once, in check order, whatever the module:
failed checks give `Result: FAIL (<failed>)`, then `; gaps: <checks with a Gap>` and
`; could not run: <error checks>` when there are any; else error checks, or in CI checks with a
`Gap`, give `Result: ERROR (<those>)`; else checks with a `Gap` give `Result: PASS with gaps
(<those>)`; else `Result: PASS`. Each ends with `; unverified: <checks>` when a check is
`unverified`. Names in a list are joined by `, `.

- [ ] **Step 1: Write the expected outputs**

`internal/report/testdata/example2.txt` is lines 912 to 929 of the spec, unchanged, with a final
newline:

```
floor v0.1.0 · profile standard · go1.27.3 · target linux/amd64

tidy              ok      0.1 s
compromised       ok      0.3 s
build             ok      1.8 s   tag sets: none
lint              ok      2.6 s
vulnerabilities   ok      3.4 s   1 with no published fix
test              gap     9.2 s   host windows/amd64, seed 6094128875533106407; without the race detector: no working C compiler

vulnerabilities
  GO-2026-0000  example.com/parser v1.4.0  no published fix
    Called from internal/load/load.go:31

Not verified on this host
  test: the race detector cannot run (no working C compiler), so the tests ran without it

Suppressions in this repo: 0
Result: PASS with gaps (test)
```

`internal/report/testdata/two-modules.txt` (C13):

```
floor v0.0.0-test · profile standard · go1.27.3 · target linux/amd64

.
tidy              ok      0.1 s
build             ok      1.0 s   tag sets: none
test              ok      2.0 s   host linux/amd64, seed 42

tools · go1.26.0
tidy              ok      0.1 s
build             FAIL    0.5 s   1 finding; tag sets: none
test              not run  0.0 s   the build failed

build · tools
  build (1): the code does not compile or does not pass go vet
    Why: code that does not compile cannot ship, and vet's findings are mistakes that compile.
    tools/tool.go:3:8  undefined: missing

Skipped folders
  _old: Go files not checked; the folder's name begins with an underscore
  testdata/inner: module not checked; it is inside testdata, which is not searched

Result: FAIL (build)
Rerun one check: go tool floor check build
```

- [ ] **Step 2: Write the failing tests in `internal/report/report_test.go`**

```go
// one builds a run of one module, ".", under go1.27.3, whose checks are names[i] with results[i]
// and took[i]; write its body.
func one(names []string, results []checks.Result, took []time.Duration) runner.Results

// golden gives the content of testdata/<name> and fails t when it cannot be read; write its body.
func golden(t *testing.T, name string) string

func TestSummaryLine(t *testing.T) {
	s := time.Second / 10
	tests := []struct {
		name string
		r    checks.Result
		took time.Duration
		want string
	}{
		{"tidy", checks.Result{Outcome: checks.OK}, 1 * s, "tidy              ok      0.1 s"},
		{"test", checks.Result{Outcome: checks.OK, Note: "host linux/amd64, seed 1"}, 304 * s, "test              ok     30.4 s   host linux/amd64, seed 1"},
		{"vulnerabilities", checks.Result{Outcome: checks.Fail, Note: "5 past grace, 2 inside it"}, 60 * s, "vulnerabilities   FAIL    6.0 s   5 past grace, 2 inside it"},
		{"compromised", checks.Result{Outcome: checks.Error, Note: "x"}, 4 * s, "compromised       error   0.4 s   x"},
		{"compromised", checks.Result{Outcome: checks.Unverified, Note: "x"}, 4 * s, "compromised       unverified  0.4 s   x"},
		{"test", checks.Result{Outcome: checks.Gap, Note: "x"}, 92 * s, "test              gap     9.2 s   x"},
		{"test", checks.Result{Outcome: checks.NotRun, Note: "the build failed"}, 0, "test              not run  0.0 s   the build failed"},
	}
	for _, tt := range tests {
		if got := summaryLine(tt.name, tt.r, tt.took); got != tt.want {
			t.Errorf("summaryLine = %q\nwant          %q", got, tt.want)
		}
	}
}

func TestExitCodeAndResult(t *testing.T) {
	ok, fail, errr := checks.Result{}, checks.Result{Outcome: checks.Fail}, checks.Result{Outcome: checks.Error}
	gap := checks.Result{Outcome: checks.Gap, Gap: "g"}
	failGap := checks.Result{Outcome: checks.Fail, Gap: "g"}
	unv := checks.Result{Outcome: checks.Unverified}
	notRun := checks.Result{Outcome: checks.NotRun, Note: "no packages"}
	names := []string{"tidy", "compromised", "build", "test"}
	tests := []struct {
		rs   []checks.Result
		ci   bool
		code int
		end  string
	}{
		{[]checks.Result{ok, ok, ok, ok}, false, 0, "Result: PASS\n"},
		{[]checks.Result{ok, ok, fail, ok}, false, 1, "Result: FAIL (build)\nRerun one check: go tool floor check build\n"},
		{[]checks.Result{errr, ok, ok, ok}, false, 2, "Result: ERROR (tidy)\n"},
		{[]checks.Result{ok, ok, ok, gap}, false, 0, "Result: PASS with gaps (test)\n"},
		{[]checks.Result{ok, ok, ok, gap}, true, 2, "Result: ERROR (test)\n"},
		{[]checks.Result{errr, ok, fail, failGap}, false, 1, "Result: FAIL (build, test); gaps: test; could not run: tidy\nRerun one check: go tool floor check build\n"},
		{[]checks.Result{ok, ok, fail, gap}, true, 1, "Result: FAIL (build); gaps: test\nRerun one check: go tool floor check build\n"},
		{[]checks.Result{ok, unv, ok, ok}, true, 0, "Result: PASS; unverified: compromised\n"},
		{[]checks.Result{errr, unv, ok, ok}, false, 2, "Result: ERROR (tidy); unverified: compromised\n"},
		{[]checks.Result{ok, ok, notRun, notRun}, true, 0, "Result: PASS\n"},
		{[]checks.Result{ok, unv, ok, gap}, false, 0, "Result: PASS with gaps (test); unverified: compromised\n"},
	}
	for i, tt := range tests {
		run := one(names, tt.rs, make([]time.Duration, 4))
		var b strings.Builder
		code := Write(&b, Input{Run: run, CI: tt.ci, Ledger: ledger.Embedded()})
		if code != tt.code || ExitCode(run, tt.ci) != tt.code || !strings.HasSuffix(b.String(), "\n"+tt.end) {
			t.Errorf("case %d: code %d, output ends\n%s\nwant %d and\n%s", i, code, b.String(), tt.code, tt.end)
		}
	}
}

func TestTheSecondExampleOfTheSpec(t *testing.T) {
	s := time.Second / 10
	run := one([]string{"tidy", "compromised", "build", "lint", "vulnerabilities", "test"}, []checks.Result{
		{}, {}, {Note: "tag sets: none"}, {},
		{Note: "1 with no published fix", Text: []string{"GO-2026-0000  example.com/parser v1.4.0  no published fix", "  Called from internal/load/load.go:31"}},
		{Outcome: checks.Gap, Note: "host windows/amd64, seed 6094128875533106407; without the race detector: no working C compiler",
			Gap: "the race detector cannot run (no working C compiler), so the tests ran without it"},
	}, []time.Duration{1 * s, 3 * s, 18 * s, 26 * s, 34 * s, 92 * s})
	var b strings.Builder
	code := Write(&b, Input{Header: Header{"v0.1.0", "standard", "go1.27.3"}, Run: run, Ledger: ledger.Embedded(), Suppressions: map[string]int{}})
	if want := golden(t, "example2.txt"); code != 0 || b.String() != want {
		t.Fatalf("code %d, output:\n%s\nwant:\n%s", code, b.String(), want)
	}
}

func TestTwoModules(t *testing.T) {
	s := time.Second / 10
	root := t.TempDir()
	mk := func(path, toolchain string, took []time.Duration, rs ...checks.Result) runner.ModuleRun {
		m := runner.ModuleRun{Module: &repo.Module{Path: path, Dir: filepath.Join(root, path)}, Toolchain: toolchain}
		for i, name := range []string{"tidy", "build", "test"} {
			m.Checks = append(m.Checks, runner.CheckRun{Name: name, Result: rs[i], Took: took[i]})
		}
		return m
	}
	run := runner.Results{Modules: []runner.ModuleRun{
		mk(".", "go1.27.3", []time.Duration{1 * s, 10 * s, 20 * s},
			checks.Result{}, checks.Result{Note: "tag sets: none"}, checks.Result{Note: "host linux/amd64, seed 42"}),
		mk("tools", "go1.26.0", []time.Duration{1 * s, 5 * s, 0},
			checks.Result{},
			checks.Result{Outcome: checks.Fail, Note: "1 finding; tag sets: none", Groups: []checks.Group{{Rule: "build", Count: 1,
				Findings: []checks.Finding{{File: filepath.Join(root, "tools", "tool.go"), Line: 3, Col: 8, Message: "undefined: missing"}}}}},
			checks.Result{Outcome: checks.NotRun, Note: "the build failed"}),
	}}
	var b strings.Builder
	code := Write(&b, Input{Header: Header{"v0.0.0-test", "standard", "go1.27.3"}, Run: run, Dir: root, Ledger: ledger.Embedded(),
		Skipped: []repo.Skip{
			{Path: "_old", Module: false, Why: "the folder's name begins with an underscore"},
			{Path: "testdata/inner", Module: true, Why: "it is inside testdata, which is not searched"},
		}})
	got := b.String()
	if runtime.GOOS == "windows" {
		got = strings.ReplaceAll(got, `\`, "/")
	}
	if want := golden(t, "two-modules.txt"); code != 1 || got != want {
		t.Fatalf("code %d, output:\n%s\nwant:\n%s", code, got, want)
	}
}

func TestFindingsAreRelativeToTheRunFolder(t *testing.T) {
	root := t.TempDir()
	run := one([]string{"build"}, []checks.Result{{Outcome: checks.Fail, Groups: []checks.Group{{Rule: "build", Count: 2,
		Findings: []checks.Finding{
			{File: filepath.Join(root, "main.go"), Line: 6, Col: 14, Message: "undefined: greeting\nsecond line"},
			{File: filepath.Join(root, "x.go"), Message: "parsing //go:build line: unexpected end of expression"},
		}}}}}, []time.Duration{0})
	var b strings.Builder
	Write(&b, Input{Run: run, Dir: filepath.Join(root, "sub"), Ledger: ledger.Embedded()})
	for _, want := range []string{
		"    " + filepath.Join("..", "main.go") + ":6:14  undefined: greeting\n      second line\n",
		"    " + filepath.Join("..", "x.go") + "  parsing //go:build line: unexpected end of expression\n",
	} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("output:\n%s\nwant it to contain\n%s", b.String(), want)
		}
	}
}

func TestHeadingsWithSeveralModules(t *testing.T) {
	cr := func(name string, r checks.Result) runner.CheckRun { return runner.CheckRun{Name: name, Result: r} }
	run := runner.Results{Modules: []runner.ModuleRun{
		{Module: &repo.Module{Path: "."}, Toolchain: "go1.27.3", Checks: []runner.CheckRun{cr("test", checks.Result{})}},
		{Module: &repo.Module{Path: "tools"}, Toolchain: "go1.27.3", Checks: []runner.CheckRun{
			cr("test", checks.Result{Outcome: checks.Gap, Gap: "g"})}},
	}}
	var b strings.Builder
	Write(&b, Input{Header: Header{Toolchain: "go1.27.3"}, Run: run, Ledger: ledger.Embedded()})
	out := b.String()
	if want := "\nNot verified on this host\n  tools: test: g\n"; !strings.Contains(out, want) {
		t.Errorf("output lacks %q", want)
	}
	if !(strings.Index(out, "Not verified on this host") < strings.Index(out, "Result:")) {
		t.Error("headings out of order")
	}
}

func TestSuppressionsLine(t *testing.T) {
	run := one([]string{"tidy"}, []checks.Result{{}}, []time.Duration{0})
	var b strings.Builder
	Write(&b, Input{Run: run, Ledger: ledger.Embedded(), Suppressions: map[string]int{"gosec": 1, "errcheck": 2}})
	if !strings.HasSuffix(b.String(), "\nSuppressions in this repo: 3\n  errcheck 2\n  gosec 1\nResult: PASS\n") {
		t.Errorf("output:\n%s", b.String())
	}
	b.Reset()
	Write(&b, Input{Run: run, Ledger: ledger.Embedded()})
	if strings.Contains(b.String(), "Suppressions") {
		t.Error("a run that counted nothing printed a suppressions line")
	}
}

func TestWriteErrorAndUsage(t *testing.T) {
	var b strings.Builder
	if code := WriteError(&b, Header{Version: "v0.1.0", Toolchain: "go1.27.3"}, `floor.json: profile must be "standard" or "strict"`); code != 2 ||
		b.String() != "floor v0.1.0 · go1.27.3 · target linux/amd64\n\nResult: ERROR (floor.json: profile must be \"standard\" or \"strict\")\n" {
		t.Errorf("WriteError: %d\n%s", code, b.String())
	}
	b.Reset()
	if code := WriteUsage(&b, true, []string{"tidy", "build", "test"}, `unknown command "fix"`); code != 2 ||
		b.String() != "Usage: go tool floor check [check ...]\nValid checks: tidy, build, test\nResult: ERROR (unknown command \"fix\")\n" {
		t.Errorf("WriteUsage: %d\n%s", code, b.String())
	}
}
```

- [ ] **Step 3: Run the tests to see them fail**

Run: `go test ./internal/report/`
Expected: FAIL, `undefined: Write`.

- [ ] **Step 4: Implement `internal/report/report.go`**, with the interface comments from the
  Interfaces block

`summaryLine(name string, r checks.Result, took time.Duration) string` is the unexported helper the
first test calls. Everything is written to a buffer and copied to `w` once at the end (C13).

- [ ] **Step 5: Run the tests to see them pass**

Run: `go test ./internal/report/`
Expected: `ok`.

- [ ] **Step 6: Commit**

```
git add internal/report
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Write the output of section 7 and work out the exit code"
```

### Task 13: The registry and the command

**Files:**
- Create: `internal/checks/registry.go`
- Create: `cmd/floor/main.go`, `cmd/floor/run.go`
- Create: `testdata/fixtures/nested-floor-json/go.mod`, `main.go`, `sub/go.mod`, `sub/sub.go`,
  `sub/floor.json`
- Test: `internal/checks/registry_test.go` (package `checks_test`), `cmd/floor/run_test.go`
  (package `main`)

**Interfaces:**
- Consumes: everything above: `ledger` (Task 1), `settings.Load` (Task 2), `repo.Load`,
  `repo.ChooseToolchain`, `repo.Host` (Tasks 3 to 5), `tools.ExecFunc` (Task 7), `checks.Tidy`,
  `checks.Build`, `checks.Test`, `checks.Check`, `checks.Shared` (Tasks 8 to 10), `runner.Run`,
  `runner.Input` (Task 11), `report.Write`, `report.WriteError`, `report.WriteUsage`,
  `report.Header`, `report.Input` (Task 12); in tests `floortest.Fixture`, `floortest.Env`,
  `floortest.Toolchain` (Task 8).
- Produces: `module cmd/floor`
  The command an adopter pins and runs as `go tool floor` (4.1, 4.2). In plan
  1 it has one command, check, and writes only its output.
- Produces: `func All() []Check`
  In internal/checks: every check this version has, in the order of section 5:
  tidy, build and test in plan 1. Plans 2 and 3 insert theirs in place.
- Produces: `func Enabled(l *ledger.Ledger) []Check`
  In internal/checks: the checks of All with a row in l, in order; a check
  whose row is switched off does not run (9.3).
- Produces: `func Select(enabled []Check, names []string) ([]Check, error)`
  In internal/checks: the checks to run. All of enabled when names is empty,
  else each named check and, transitively, those in its After, in the order of
  enabled (4.2). Errors: a name not in All, `unknown check "<name>"`; a name in
  All but not in enabled, `check "<name>" is switched off in this ledger`.
- Produces: `type invocation struct { args []string; dir string; env []string; stdout io.Writer; ledger *ledger.Ledger; version string; exec tools.ExecFunc }`
  One run of the command: its arguments after the program name, the folder it
  ran in, its environment, where it writes, its ledger, the version for the
  header, and how programs start (nil: real processes).
- Produces: `func run(ctx context.Context, inv invocation) int`
  Does what the command line asks and returns the exit code, writing only to
  inv.stdout. Only check exists in plan 1.

- [ ] **Step 1: Write the fixture** `testdata/fixtures/nested-floor-json/`

```
-- go.mod --
module example.com/nestedfloorjson

go 1.26.0
-- main.go --
package main

func main() {}
-- sub/go.mod --
module example.com/nestedfloorjson/sub

go 1.26.0
-- sub/sub.go --
// Package sub is a nested module with its own floor.json.
package sub
-- sub/floor.json --
{}
```

- [ ] **Step 2: Write the failing tests**

`internal/checks/registry_test.go`:

```go
// names gives the Name of each check of cs, in order; write its body.
func names(cs []checks.Check) []string

// TestEveryCheckHasItsRow fails when a check of All has no row in the ledger this version ships
// with: such a check would silently not run, and a rule with no row cannot ship (7, rule 5).
func TestEveryCheckHasItsRow(t *testing.T) {
	if got, want := names(checks.Enabled(ledger.Embedded())), names(checks.All()); !slices.Equal(got, want) {
		t.Fatalf("Enabled(Embedded()) = %v, All() = %v", got, want)
	}
}

func TestRegistry(t *testing.T) {
	if got := names(checks.All()); !slices.Equal(got, []string{"tidy", "build", "test"}) {
		t.Fatalf("All = %v", got)
	}
	l := ledger.Embedded()
	if got := names(checks.Enabled(l.Without("build"))); !slices.Equal(got, []string{"tidy", "test"}) {
		t.Fatalf("Enabled without build = %v", got)
	}
	tests := []struct {
		enabled []checks.Check
		args    []string
		want    []string
		err     string
	}{
		{checks.Enabled(l), nil, []string{"tidy", "build", "test"}, ""},
		{checks.Enabled(l), []string{"test"}, []string{"build", "test"}, ""},
		{checks.Enabled(l), []string{"test", "tidy"}, []string{"tidy", "build", "test"}, ""},
		{checks.Enabled(l), []string{"build", "build"}, []string{"build"}, ""},
		{checks.Enabled(l), []string{"lint"}, nil, `unknown check "lint"`},
		{checks.Enabled(l.Without("build")), []string{"test"}, []string{"test"}, ""},
		{checks.Enabled(l.Without("build")), []string{"build"}, nil, `check "build" is switched off in this ledger`},
	}
	for _, tt := range tests {
		got, err := checks.Select(tt.enabled, tt.args)
		if (err == nil) != (tt.err == "") || (err != nil && err.Error() != tt.err) || !slices.Equal(names(got), tt.want) {
			t.Errorf("Select(%v) = %v, %v; want %v, %q", tt.args, names(got), err, tt.want, tt.err)
		}
	}
}
```

`cmd/floor/run_test.go`:

```go
func runFloor(t *testing.T, dir string, l *ledger.Ledger, env []string, args ...string) (int, string) {
	t.Helper()
	var out strings.Builder
	code := run(context.Background(), invocation{args: args, dir: dir, env: env, stdout: &out, ledger: l, version: "v0.0.0-test"})
	return code, out.String()
}

// lastLine gives the last line of out, without its newline; write its body.
func lastLine(out string) string

// TestCheckOnTheCleanModule is proof 3 of 9.3: the clean module passes with every row on.
func TestCheckOnTheCleanModule(t *testing.T) {
	code, out := runFloor(t, floortest.Fixture(t, "clean"), ledger.Embedded(), floortest.Env(t), "check")
	header := "floor v0.0.0-test · profile standard · " + floortest.Toolchain(t) + " · target linux/amd64\n\n"
	if code != 0 || !strings.HasPrefix(out, header) || !strings.HasPrefix(lastLine(out), "Result: PASS") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
	for _, p := range []string{"\ntidy              ok", "\nbuild             ok", "\ntest              "} {
		if !strings.Contains(out, p) {
			t.Errorf("output lacks %q", p)
		}
	}
}

func TestCommandLinesGofloorDoesNotAccept(t *testing.T) {
	valid := "Valid checks: tidy, build, test\n"
	usage := "Usage: go tool floor check [check ...]\n"
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"check", "lnt"}, valid + "Result: ERROR (unknown check \"lnt\")\n"},
		{[]string{"check", "-v"}, valid + "Result: ERROR (unknown flag \"-v\")\n"},
		{[]string{"fix"}, usage + valid + "Result: ERROR (unknown command \"fix\")\n"},
		{[]string{"-h"}, usage + valid + "Result: ERROR (unknown flag \"-h\")\n"},
		{nil, usage + valid + "Result: ERROR (no command)\n"},
	}
	for _, tt := range tests {
		if code, out := runFloor(t, t.TempDir(), ledger.Embedded(), floortest.Env(t), tt.args...); code != 2 || out != tt.want {
			t.Errorf("%q: code %d, output\n%s\nwant\n%s", tt.args, code, out, tt.want)
		}
	}
}

func TestNoGoModAbove(t *testing.T) {
	dir := t.TempDir()
	for p := dir; ; p = filepath.Dir(p) {
		if _, err := os.Stat(filepath.Join(p, "go.mod")); err == nil {
			t.Skipf("a go.mod above the temporary folder (%s) makes this case impossible here", p)
		}
		if filepath.Dir(p) == p {
			break
		}
	}
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check")
	if want := "floor v0.0.0-test · target linux/amd64\n\nResult: ERROR (no go.mod in " + dir + " or any folder above it)\n"; code != 2 || out != want {
		t.Fatalf("code %d, output\n%s\nwant\n%s", code, out, want)
	}
}

func TestInvalidSettings(t *testing.T) {
	dir := floortest.Fixture(t, "clean")
	if err := os.WriteFile(filepath.Join(dir, "floor.json"), []byte(`{"profile": "lenient"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check")
	want := "floor v0.0.0-test · " + floortest.Toolchain(t) + " · target linux/amd64\n\nResult: ERROR (floor.json: profile must be \"standard\" or \"strict\")\n"
	if code != 2 || out != want {
		t.Fatalf("code %d, output\n%s\nwant\n%s", code, out, want)
	}
}

func TestAFloorJSONInANestedModule(t *testing.T) {
	code, out := runFloor(t, floortest.Fixture(t, "nested-floor-json"), ledger.Embedded(), floortest.Env(t), "check")
	if code != 2 || lastLine(out) != "Result: ERROR (floor.json in sub is not read; only the root module's floor.json is)" {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

func TestNamedChecksRunWhatTheyNeed(t *testing.T) {
	code, out := runFloor(t, floortest.Fixture(t, "build-vet"), ledger.Embedded(), floortest.Env(t), "check", "test")
	if code != 1 || strings.Contains(out, "\ntidy ") || !strings.Contains(out, "\nbuild             FAIL") ||
		!strings.Contains(out, "\ntest              not run  0.0 s   the build failed\n") || !strings.Contains(out, "\nResult: FAIL (build)\n") {
		t.Fatalf("check test: code %d, output:\n%s", code, out)
	}
	code, out = runFloor(t, floortest.Fixture(t, "build-vet"), ledger.Embedded(), floortest.Env(t), "check", "tidy")
	if code != 0 || strings.Contains(out, "\nbuild ") || !strings.Contains(out, "\ntidy              ok") {
		t.Fatalf("check tidy: code %d, output:\n%s", code, out)
	}
}

func TestRunFromASubfolder(t *testing.T) {
	dir := floortest.Fixture(t, "build-compile")
	code, out := runFloor(t, filepath.Join(dir, "sub"), ledger.Embedded(), floortest.Env(t), "check")
	if want := "\n    " + filepath.Join("..", "main.go") + ":6:14  undefined: greeting\n"; code != 1 || !strings.Contains(out, want) {
		t.Fatalf("code %d, output:\n%s\nwant it to contain %q", code, out, want)
	}
}
```

- [ ] **Step 3: Run the tests to see them fail**

Run: `go test ./internal/checks/ ./cmd/floor/`
Expected: FAIL, `undefined: checks.All` and `undefined: run`.

- [ ] **Step 4: Implement `internal/checks/registry.go`**, with the interface comments from the
  Interfaces block

`All` returns `Tidy`, `Build`, `Test`. `Select` keeps a name of an `After` list only when that
check is in `enabled`.

- [ ] **Step 5: Implement `cmd/floor/run.go` and `cmd/floor/main.go`**, with the interface comments
  from the Interfaces block

`run`, in this order:

1. The command line. No argument: `report.WriteUsage(w, true, <names of All>, "no command")`. A
   first argument that begins with `-` gives `unknown flag "<arg>"`, any other first argument but
   `check` gives `unknown command "<arg>"`, both with the usage line. After `check`, an argument
   that begins with `-` gives `unknown flag "<arg>"` and an unknown name the error of `Select`,
   both without the usage line (C14).
2. `repo.Load(inv.dir)`; an error gives
   `report.WriteError(w, report.Header{Version: v}, err.Error())`.
3. The root module's toolchain for the header: `repo.ChooseToolchain(root.GoMod,
   l.SupportedGoReleases).Toolchain`, empty when refused or when `GoModErr` is set.
4. `settings.Load(root.Dir)`; an error gives `WriteError` with the version and that toolchain.
5. A checked nested module with `HasFloorJSON` gives `WriteError` with the full header and
   `floor.json in <path> is not read; only the root module's floor.json is` (C5).
6. `runner.Run` with the selected checks, `checks.Shared{Env: inv.env, Exec: inv.exec, Host:
   repo.Host(), Dir: inv.dir, Policy: policy}` and `l.SupportedGoReleases`.
7. `report.Write` with that header, the results, `Skipped`, `CI` true when the last `CI=` entry of
   `inv.env` is exactly `CI=true` (C17), `Dir: inv.dir`, the ledger, and `Suppressions: nil`
   (M9).

`main` calls `run` with `os.Args[1:]`, `os.Getwd()`, `os.Environ()`, `os.Stdout`,
`ledger.Embedded()`, the version from `debug.ReadBuildInfo().Main.Version` (`(devel)` when there is
none), and a nil `exec`, and exits with its result. A failed `os.Getwd` is
`report.WriteError` with its error.

- [ ] **Step 6: Run the tests to see them pass**

Run: `go test ./internal/checks/ ./cmd/floor/`
Expected: `ok` twice.

- [ ] **Step 7: Run the command by hand on a copy of the clean module**

This exercises `main`'s own wiring (`os.Getwd`, the build information), which the tests do not.
Run these in bash or fish, with `<repo>` the repository root's absolute path and `<scratch>` an
empty folder outside the repository:

```
go build -o <scratch>/floor-try ./cmd/floor
cp -r testdata/fixtures/clean <scratch>/clean
cd <scratch>/clean
env GOPROXY=off <scratch>/floor-try check
```

Expected: a header that begins `floor ` and names `profile standard` and `go1.26.0` (the fixture as
written has no toolchain line), three `ok` lines (`gap` for `test` on a host without a C compiler),
`Result: PASS`, exit code 0, and no new file in `<scratch>/clean`. Then `cd <repo>` and delete
`<scratch>`; nothing of it is committed.

- [ ] **Step 8: Commit**

```
git add internal/checks/registry.go internal/checks/registry_test.go cmd/floor testdata/fixtures/nested-floor-json
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Add the check command: argument handling, settings, the runner and the report wired together"
```

### Task 14: The proofs of 9.3 and the runs on fixtures

**Files:**
- Create: `testdata/fixtures/nested/` (the files below)
- Test: `cmd/floor/proofs_test.go` (package `main`)

**Interfaces:**
- Consumes: `run`, `invocation`, `runFloor`, `lastLine` (Task 13); `floortest.Fixture`,
  `floortest.WriteModule`, `floortest.Env`, `floortest.ModuleRoot`, `floortest.Toolchain` (Task 8);
  `ledger.Embedded`, `Ledger.Without`, `Row` (Task 1); `repo.Host`, `repo.Platform` and its
  `String`, `repo.RaceSupported`, `repo.RaceNeedsCgo` (Tasks 5, 6); `tools.Go`,
  `tools.Go.CCWorks` (Task 7); the fixture `host-gap` (Task 10).
- Produces: nothing that later code uses; the tests are the deliverable.

- [ ] **Step 1: Write the fixture** `testdata/fixtures/nested/` (5, rule 7)

```
-- go.mod --
module example.com/nested

go 1.26.0

ignore ./gen
-- main.go --
package main

func main() {}
-- tools/go.mod --
module example.com/nested/tools

go 1.26.0
-- tools/tools.go --
// Package tools is a nested module.
package tools
-- empty/go.mod --
module example.com/nested/empty

go 1.26.0
-- gen/gen.go --
package gen
-- _old/old.go --
package old
-- .hidden/hidden.go --
package hidden
-- testdata/inner/go.mod --
module example.com/inner

go 1.26.0
-- testdata/inner/inner.go --
package inner
```

- [ ] **Step 2: Write the tests in `cmd/floor/proofs_test.go`**

```go
// raceRuns skips a test whose fixture needs the race detector on a host that cannot run it.
func raceRuns(t *testing.T) {
	t.Helper()
	h := repo.Host()
	g := tools.Go{Dir: t.TempDir(), Toolchain: floortest.Toolchain(t), Env: floortest.Env(t)}
	if !repo.RaceSupported(h) || (repo.RaceNeedsCgo(h) && !g.CCWorks(context.Background())) {
		t.Skipf("the race detector cannot run on this host (%s)", h)
	}
}

func TestEveryRowHasItsFixture(t *testing.T) {
	for _, row := range ledger.Embedded().Rows {
		if _, err := os.Stat(filepath.Join(floortest.ModuleRoot(t), filepath.FromSlash(row.Fixture), "go.mod")); err != nil {
			t.Errorf("row %s: %v", row.Rule, err)
		}
	}
}

// TestRowProofs is proofs 1 and 2 of 9.3 for every row.
func TestRowProofs(t *testing.T) {
	l := ledger.Embedded()
	for _, row := range l.Rows {
		t.Run(row.Rule, func(t *testing.T) {
			t.Parallel()
			if row.Rule == "test" {
				raceRuns(t)
			}
			name := path.Base(row.Fixture)
			code, out := runFloor(t, floortest.Fixture(t, name), l, floortest.Env(t), "check")
			if code != 1 || !strings.Contains(out, "\n  "+row.Rule+" (") || !strings.Contains(out, "): "+row.DefectClass+"\n") ||
				!strings.Contains(out, "\n    Why: "+row.Reason+"\n") {
				t.Errorf("proof 1: code %d, output:\n%s", code, out)
			}
			if row.Fix != "" && !strings.Contains(out, "\n    Fix: "+row.Fix+"\n") {
				t.Errorf("proof 1: output lacks the row's fix %q", row.Fix)
			}
			for _, e := range row.Expect {
				if !strings.Contains(out, e) {
					t.Errorf("proof 1: output lacks %q", e)
				}
			}
			if code, out := runFloor(t, floortest.Fixture(t, name), l.Without(row.Rule), floortest.Env(t), "check"); code != 0 {
				t.Errorf("proof 2, with the row switched off: code %d, output:\n%s", code, out)
			}
		})
	}
}

// TestProofOneAlone covers the fixtures that 9.3 proves by proof 1 alone (C8).
func TestProofOneAlone(t *testing.T) {
	tests := []struct {
		fixture, rule string
		expect        []string
	}{
		{"build-compile", "build", []string{"main.go:6:14  undefined: greeting"}},
		{"test-fail", "test", []string{"--- FAIL: TestAdd", "Add(2, 3) = -1, want 5", "Reproduce: env GOTOOLCHAIN="}},
		{"test-order", "test", []string{"ran after"}},
	}
	for _, tt := range tests {
		t.Run(tt.fixture, func(t *testing.T) {
			t.Parallel()
			code, out := runFloor(t, floortest.Fixture(t, tt.fixture), ledger.Embedded(), floortest.Env(t), "check")
			if code != 1 || !strings.Contains(out, "\n  "+tt.rule+" (") {
				t.Fatalf("code %d, output:\n%s", code, out)
			}
			for _, e := range tt.expect {
				if !strings.Contains(out, e) {
					t.Errorf("output lacks %q", e)
				}
			}
		})
	}
}

func TestRefusals(t *testing.T) {
	tests := []struct{ goMod, cause, note string }{
		{"module example.com/r\n\ngo 1.25.0\n",
			"The go line names Go 1.25, a release this gofloor version was not proven with. Supported releases: 1.26, 1.27.", "Go release not supported"},
		{"module example.com/r\n",
			"go.mod has no go line, which the Go command reads as go 1.16, a release this gofloor version was not proven with. Supported releases: 1.26, 1.27.", "Go release not supported"},
		{"module example.com/r\n\ngo 1.27.0\n\ntoolchain go1.26.0\n",
			"The toolchain line go1.26.0 is older than the go line 1.27.0. For this repository's owners: remove the toolchain line, or raise it to go1.27.0 or later.",
			"toolchain line refused"},
		{"module example.com/r\n\ngo 1.26.0\n\ntoolchain default\n",
			"The toolchain line reads default. For this repository's owners: remove it, or write toolchain go1.26.0 or later.",
			"toolchain line refused"},
	}
	for _, tt := range tests {
		dir := floortest.WriteModule(t, map[string]string{"go.mod": tt.goMod, "main.go": "package main\n\nfunc main() {}\n"})
		code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check")
		if code != 2 || strings.Count(out, tt.cause) != 1 || lastLine(out) != "Result: ERROR (tidy, build, test)" ||
			!strings.HasPrefix(out, "floor v0.0.0-test · profile standard · target linux/amd64\n") {
			t.Errorf("%q: code %d, output:\n%s", tt.goMod, code, out)
		}
		for _, name := range []string{"tidy", "build", "test"} {
			if !strings.Contains(out, fmt.Sprintf("\n%-18serror   0.0 s   %s\n", name, tt.note)) {
				t.Errorf("%q: no error line for %s", tt.goMod, name)
			}
		}
	}
}

func TestAToolchainThatCannotBeHad(t *testing.T) {
	dir := floortest.WriteModule(t, map[string]string{
		"go.mod":  "module example.com/missing\n\ngo 1.26.0\n\ntoolchain go1.26.99\n",
		"main.go": "package main\n\nfunc main() {}\n",
	})
	// An empty module cache of its own, so that the failed lookup writes nothing in the real one.
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t, "GOMODCACHE="+t.TempDir()), "check")
	if code != 2 || !strings.Contains(out, "\ntidy              error   0.0 s   toolchain go1.26.99 could not be had\n") ||
		!strings.Contains(out, "the toolchain go1.26.99 could not be had") || !strings.Contains(out, "toolchain not available") ||
		lastLine(out) != "Result: ERROR (tidy, build, test)" {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

func TestNestedModules(t *testing.T) {
	code, out := runFloor(t, floortest.Fixture(t, "nested"), ledger.Embedded(), floortest.Env(t), "check")
	want := []string{
		"\n\n.\ntidy ", "\n\nempty\ntidy ", "\n\ntools\ntidy ",
		"\nbuild             not run  0.0 s   no packages\ntest              not run  0.0 s   no packages\n",
		"\n\nSkipped folders\n" +
			"  .hidden: Go files not checked; the folder's name begins with a dot\n" +
			"  _old: Go files not checked; the folder's name begins with an underscore\n" +
			"  gen: Go files not checked; an ignore line in go.mod names it\n" +
			"  testdata/inner: module not checked; it is inside testdata, which is not searched\n",
	}
	if code != 0 {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
	for _, w := range want {
		if !strings.Contains(out, w) {
			t.Errorf("output lacks %q:\n%s", w, out)
		}
	}
}

func TestTheRaceGapIsNamed(t *testing.T) {
	if !repo.RaceNeedsCgo(repo.Host()) {
		t.Skip("on this host the race detector needs no C compiler, so its gap cannot be provoked (9.3)")
	}
	dir := floortest.Fixture(t, "clean")
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t, "CC=floor-no-such-cc"), "check")
	if code != 0 || !strings.Contains(out, "\ntest              gap ") ||
		!strings.Contains(out, "\n\nNot verified on this host\n  test: the race detector cannot run (no working C compiler), so the tests ran without it\n") ||
		lastLine(out) != "Result: PASS with gaps (test)" {
		t.Fatalf("outside CI: code %d, output:\n%s", code, out)
	}
	code, out = runFloor(t, dir, ledger.Embedded(), floortest.Env(t, "CC=floor-no-such-cc", "CI=true"), "check")
	if code != 2 || !strings.Contains(out, "\ntest              gap ") || lastLine(out) != "Result: ERROR (test)" {
		t.Fatalf("in CI: code %d, output:\n%s", code, out)
	}
}

func TestTheHostGapFixturePassesOnLinux(t *testing.T) {
	if h := repo.Host(); h.OS != "linux" {
		t.Skipf("the fixture builds only on Linux and this host is %s; TestTheHostGapIsNamed runs it here", h)
	}
	code, out := runFloor(t, floortest.Fixture(t, "host-gap"), ledger.Embedded(), floortest.Env(t), "check")
	if code != 0 || strings.Contains(out, "does not build for this host") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// TestTheHostGapIsNamed provokes the host gap of 5.1 (9.3): on another system, b's files are all
// for Linux and c does not compile, so the tests of 2 packages do not run.
func TestTheHostGapIsNamed(t *testing.T) {
	h := repo.Host()
	if h.OS == "linux" {
		t.Skip("the fixture builds on Linux, so the host gap cannot be provoked here; plan 4's macOS and Windows jobs run it")
	}
	dir := floortest.Fixture(t, "host-gap")
	want := "the code does not build for this host (" + h.String() + "), so the tests of 2 packages did not run"
	entry := func(out string) bool {
		return slices.ContainsFunc(strings.Split(out, "\n"), func(l string) bool {
			return strings.HasPrefix(l, "  test: ") && strings.HasSuffix(l, want) // the race gap may come first
		})
	}
	code, out := runFloor(t, dir, ledger.Embedded(), floortest.Env(t), "check")
	if code != 0 || !strings.Contains(out, "\ntest              gap ") || !entry(out) {
		t.Fatalf("outside CI: code %d, output:\n%s", code, out)
	}
	code, out = runFloor(t, dir, ledger.Embedded(), floortest.Env(t, "CI=true"), "check")
	if code != 2 || !entry(out) {
		t.Fatalf("in CI: code %d, output:\n%s", code, out)
	}
}
```

- [ ] **Step 3: Run the tests**

Run: `go test ./cmd/floor/ -run 'TestEveryRow|TestRowProofs|TestCheckOnTheCleanModule|TestProofOne|TestRefusals|TestAToolchain|TestNestedModules|TestTheRaceGap|TestTheHostGap' -v`
Expected: every test PASS. On this machine none is skipped but `TestTheHostGapIsNamed`, which says
why. A failure here is a defect in Tasks 1 to 13: fix it in the package it belongs to, in this
task's commit.

- [ ] **Step 4: Run the whole suite under the other cached toolchains**

Run, one after the other:

```
go test ./...
env FLOOR_TEST_TOOLCHAIN=go1.26.0 go test ./...
env FLOOR_TEST_TOOLCHAIN=go1.27.4 go test ./...
```

Expected: `ok` for every package, three times, with no network (the fixtures run with
`GOPROXY=off`). A toolchain the module cache lacks fails with "toolchain not available"; that is a
fact of the machine, not of the code, and is reported, never skipped.

- [ ] **Step 5: Commit**

Add every file that a fix in Step 3 changed with its own `git add` line before the commit.

```
git add cmd/floor/proofs_test.go testdata/fixtures/nested
git -c user.name=nzneit -c user.email=9066661+nzneit@users.noreply.github.com commit -m "Prove the rows of tidy, build and test, and run the refusals, nested modules and gaps on fixtures"
```
