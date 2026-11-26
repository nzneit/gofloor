//go:build evidence && unix

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/tools"
)

// memProgram holds 256 MiB resident for a second: the child whose Maxrss settles the unit of the
// figure on this system.
const memProgram = `package main

import "time"

func main() {
	b := make([]byte, 256<<20)
	for i := range b {
		b[i] = 1
	}
	time.Sleep(time.Second)
}
`

// TestEvidenceEachCheck prints each check's time and peak memory on the copy: the floor binary is
// built into a temporary folder, warmed on each check, and then run five times as a child under
// Wait4, whose Rusage gives the times and Maxrss; the unit of Maxrss is measured first (9.6, 14
// point 14).
func TestEvidenceEachCheck(t *testing.T) {
	dir := evidenceRepo(t)
	name := evidenceName(t)
	loaded, err := repo.Load(dir)
	if err != nil {
		t.Fatalf("the copy could not be read: %v", err)
	}
	toolchain := floortest.Toolchain(t)
	build := tools.Go{Dir: floortest.ModuleRoot(t), Toolchain: toolchain, Env: floortest.Env(t)}
	bin := filepath.Join(t.TempDir(), "floor"+floortest.ExeSuffix())
	out := build.OnHost(t.Context(), false, "build", "-o", bin, "./cmd/floor")
	if out.Code != 0 {
		t.Fatalf("the floor binary could not be built: %s", strings.Join(out.Printed(), "\n"))
	}
	set := []string{"XDG_CACHE_HOME=" + t.TempDir()}
	if os.Getenv("FLOOR_EVIDENCE_LIVE") == "" {
		set = append(set, "HTTPS_PROXY="+floortest.RefusingAddress(t), "NO_PROXY=")
	}
	env := floortest.Env(t, append(set, floortest.ToolProxy(t)...)...)
	unit := maxrssUnit(t, env, toolchain)
	rows := [][]string{{"Check", "Wall (ms)", "User (ms)", "Sys (ms)", "Maxrss (" + unit + ")"}}
	for _, c := range checks.All() {
		_, _, _, warmOut := runChild(t, dir, env, bin, "check", c.Name)
		outcome := outcomes(t, warmOut, loaded.Modules, c.Name)
		wall, user, sys := make([]time.Duration, 0, 5), make([]time.Duration, 0, 5), make([]time.Duration, 0, 5)
		rss := make([]int64, 0, 5)
		for range 5 {
			took, ru, _, childOut := runChild(t, dir, env, bin, "check", c.Name)
			if got := outcomes(t, childOut, loaded.Modules, c.Name); got != outcome {
				t.Fatalf("the %s check gave %q after a warming run that gave %q", c.Name, got, outcome)
			}
			wall = append(wall, took)
			user = append(user, timeval(ru.Utime))
			sys = append(sys, timeval(ru.Stime))
			rss = append(rss, ru.Maxrss)
		}
		if strings.Contains(outcome, "=gap") {
			rows = append(rows, []string{c.Name, "gap", "gap", "gap", "gap"})
			continue
		}
		rows = append(rows, []string{
			c.Name,
			millis(medianTime(wall)),
			millis(medianTime(user)),
			millis(medianTime(sys)),
			strconv.FormatInt(medianInt64(rss), 10),
		})
	}
	printTable(t, "### "+name+": time and peak memory of the command for each check, the median of five runs; each run is floor check with that check named, the checks it needs first and every module included", rows)
}

// moduleLint is what one lint run needs for one module of the copy.
type moduleLint struct {
	shared checks.Shared
	module *repo.Module
	tags   repo.TagPlan
	g      tools.Go
}

// lintInputs returns, for each module of the copy, what a lint run of that module needs: the
// command's own shared values (one for the whole run, made as the command makes them, from the
// root module's policy), the module's build tags, and its Go command.
func lintInputs(t *testing.T, inv invocation, loaded *repo.Repo, toolchain string, env []string) []moduleLint {
	t.Helper()
	sh := shared(inv, policyOf(t, loaded.Modules[0]), loaded.Modules[0])
	var inputs []moduleLint
	for _, m := range loaded.Modules {
		tags, err := repo.DiscoverTags(m, toolchain)
		if err != nil {
			t.Fatalf("the build tags of module %s: %v", m.Path, err)
		}
		g := tools.Go{Dir: m.Dir, Toolchain: toolchain, Env: env}
		inputs = append(inputs, moduleLint{shared: sh, module: m, tags: tags, g: g})
	}
	return inputs
}

// TestEvidenceEachRule prints the cost of each lint rule on the copy, with an empty golangci-lint
// cache for every run: one run for each of the ledger's lint rows with the rule switched off, and
// five with the full ledger, whose median and band the difference is read against. A run is the
// lint of every module of the copy, as `floor check lint` makes it (9.6).
func TestEvidenceEachRule(t *testing.T) {
	dir := evidenceRepo(t)
	name := evidenceName(t)
	l := ledger.Embedded()
	loaded, err := repo.Load(dir)
	if err != nil {
		t.Fatalf("the copy could not be read: %v", err)
	}
	toolchain := floortest.Toolchain(t)
	env := floortest.Env(t)
	var sink strings.Builder
	inv := testInvocation(t, t.TempDir(), dir, l, env, &sink, "check")
	tool, ok := l.Tool("golangci-lint")
	if !ok {
		t.Fatal("the ledger pins no golangci-lint")
	}
	inputs := lintInputs(t, inv, loaded, toolchain, env)
	built := inv.toolsDir
	lintRun := func(l *ledger.Ledger) (time.Duration, checks.Result) {
		return lintOnce(t, l, inputs, tool, built)
	}
	full := make([]float64, 0, 5)
	var counts map[string]int
	total := 0
	fullRun := func() {
		took, res := lintRun(l)
		got, gotTotal := groupCounts(res)
		if counts == nil {
			counts, total = got, gotTotal
		} else {
			if gotTotal != total {
				t.Fatalf("a full run found %d findings, and the first full run %d", gotTotal, total)
			}
			for rule, n := range counts {
				if got[rule] != n {
					t.Fatalf("a full run found %d findings of %s, and the first full run %d", got[rule], rule, n)
				}
			}
		}
		full = append(full, took.Seconds())
	}
	fullRun()
	rules := lintRows(l)
	without := make([]float64, len(rules))
	for i, r := range rules {
		took, res := lintRun(l.Without(r.Rule))
		_, got := groupCounts(res)
		if want := total - counts[r.Rule]; got != want {
			t.Fatalf("with %s off the check found %d findings, and the full run's %d minus the rule's %d is %d", r.Rule, got, total, counts[r.Rule], want)
		}
		without[i] = took.Seconds()
		if (i+1)%7 == 0 && len(full) < 5 {
			fullRun()
		}
	}
	for len(full) < 5 {
		fullRun()
	}
	slices.Sort(full)
	median := full[len(full)/2]
	low, high := full[0], full[len(full)-1]
	width := high - low
	rows := [][]string{{"Rule", "Findings", "Without (s)", "Difference (s)", "Inside the noise"}}
	for i, r := range rules {
		diff := median - without[i]
		note := "outside the band"
		if diff >= -width && diff <= width {
			note = "inside the noise"
		}
		rows = append(rows, []string{r.Rule, strconv.Itoa(counts[r.Rule]), fmt.Sprintf("%.2f", without[i]), fmt.Sprintf("%+.2f", diff), note})
	}
	modules := fmt.Sprintf("%d modules", len(loaded.Modules))
	if len(loaded.Modules) == 1 {
		modules = "one module"
	}
	title := fmt.Sprintf("### %s: cost of each lint rule on the repository's %s (full ledger median %.2f s, five runs from %.2f s to %.2f s; a difference is inside the noise when it is within %.2f s of zero; empty cache for every run)", name, modules, median, low, high, width)
	printTable(t, title, rows)
}

// lintOnce runs the lint check once for every module in inputs with the ledger l, through one new
// tools folder that holds a hard link to the golangci-lint file built into built, and returns how
// long the runs took together and what they found. The folder is removed when the runs end, so
// that one run's cache is never left beside another's.
func lintOnce(tb testing.TB, l *ledger.Ledger, inputs []moduleLint, tool ledger.Tool, built string) (time.Duration, checks.Result) {
	tb.Helper()
	fresh := tb.TempDir()
	defer func() {
		if err := os.RemoveAll(fresh); err != nil {
			tb.Errorf("the tools' folder %s of one run could not be removed: %v", fresh, err)
		}
	}()
	g := inputs[0].g
	folder := tools.Pinned{Dir: fresh}.Folder(g, tool)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		tb.Fatal(err)
	}
	name := tool.Name + floortest.ExeSuffix()
	src := filepath.Join(tools.Pinned{Dir: built}.Folder(g, tool), name)
	if err := os.Link(src, filepath.Join(folder, name)); err != nil {
		tb.Fatalf("the hard link to %s: %v", src, err)
	}
	var took time.Duration
	all := checks.Result{Outcome: checks.OK}
	for _, in := range inputs {
		sh := in.shared
		sh.Ledger = l
		sh.Tools = tools.Pinned{Dir: fresh}
		start := time.Now()
		res := checks.Lint.Run(tb.Context(), checks.Input{Shared: sh, Module: in.module, Go: in.g, Tags: in.tags})
		took += time.Since(start)
		switch res.Outcome {
		case checks.Fail, checks.OK:
		default:
			tb.Fatalf("the lint check of module %s did not run: %s %s", in.module.Path, res.Note, strings.Join(res.Text, "\n"))
		}
		if len(res.Text) != 0 {
			tb.Fatalf("the lint check of module %s did not run whole, since a tag set or the suppression scan could not run:\n%s", in.module.Path, strings.Join(res.Text, "\n"))
		}
		if res.Outcome == checks.Fail {
			all.Outcome = checks.Fail
		}
		all.Groups = append(all.Groups, res.Groups...)
	}
	return took, all
}

// groupCounts returns the findings of each rule in res and their sum.
func groupCounts(res checks.Result) (map[string]int, int) {
	counts := map[string]int{}
	total := 0
	for _, g := range res.Groups {
		counts[g.Rule] += g.Count
		total += g.Count
	}
	return counts, total
}

// outcomes returns what the child's summary says of the check in each module of mods, in their
// order, as "<module>=<outcome>" joined by ";": it fails the test for a check that did not run. A
// run's string is compared with the warming run's, so that a check whose outcome changed has no
// time to report; a gap in one module makes the row a gap, since its time would hold a failed
// fetch.
func outcomes(t *testing.T, out string, mods []*repo.Module, check string) string {
	t.Helper()
	summary := parseSummary(t, out, mods)
	all := make([]string, 0, len(mods))
	for _, m := range mods {
		got, ok := summary[m.Path][check]
		if !ok {
			t.Fatalf("the child's summary has no %s line for module %s", check, m.Path)
		}
		switch got.outcome {
		case "gap", "ok", "FAIL":
		default:
			t.Fatalf("the %s check of module %s gave %q, so it has no time to report", check, m.Path, got.outcome)
		}
		all = append(all, m.Path+"="+got.outcome)
	}
	return strings.Join(all, ";")
}

// runChild starts path with args in dir under env, waits for it with Wait4, and returns the wall
// time, its resource use, its wait status and what it printed. It fails the test when the child
// cannot start, when Wait4 fails, and when a signal stopped the child.
func runChild(tb testing.TB, dir string, env []string, path string, args ...string) (time.Duration, syscall.Rusage, syscall.WaitStatus, string) {
	tb.Helper()
	devNull, err := os.OpenFile(os.DevNull, os.O_RDONLY, 0)
	if err != nil {
		tb.Fatal(err)
	}
	defer func() {
		if err := devNull.Close(); err != nil {
			tb.Errorf("the null device could not be closed: %v", err)
		}
	}()
	out, err := os.CreateTemp(tb.TempDir(), "child-*.out")
	if err != nil {
		tb.Fatal(err)
	}
	defer func() {
		if err := out.Close(); err != nil {
			tb.Errorf("the child's output could not be closed: %v", err)
		}
	}()
	start := time.Now()
	proc, err := os.StartProcess(path, append([]string{path}, args...), &os.ProcAttr{Dir: dir, Env: env, Files: []*os.File{devNull, out, out}})
	if err != nil {
		tb.Fatalf("the child %s could not start: %v", path, err)
	}
	var ru syscall.Rusage
	var status syscall.WaitStatus
	pid, err := syscall.Wait4(proc.Pid, &status, 0, &ru)
	wall := time.Since(start)
	if err != nil {
		tb.Fatalf("the child %s could not be waited for: %v", path, err)
	}
	if pid != proc.Pid {
		tb.Fatalf("Wait4 returned the pid %d for the child %d", pid, proc.Pid)
	}
	if !status.Exited() {
		tb.Fatalf("the child %s was stopped by a signal: %v", path, status)
	}
	data, err := os.ReadFile(out.Name())
	if err != nil {
		tb.Fatal(err)
	}
	return wall, ru, status, string(data)
}

// maxrssUnit returns the unit of Maxrss on this system, measured from a child that holds 256 MiB:
// kilobytes when the figure is nearer 256*1024 than 256*1024*1024, and bytes otherwise. Go's
// runtime adds a few megabytes to the figure, so an equality with 256*1024 would read a kilobyte
// figure as bytes.
func maxrssUnit(t *testing.T, env []string, toolchain string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(memProgram), 0o644); err != nil {
		t.Fatal(err)
	}
	g := tools.Go{Dir: dir, Toolchain: toolchain, Env: floortest.Env(t)}
	prog := filepath.Join(dir, "memcheck"+floortest.ExeSuffix())
	out := g.OnHost(t.Context(), false, "build", "-o", prog, "main.go")
	if out.Code != 0 {
		t.Fatalf("the 256 MiB program could not be built: %s", strings.Join(out.Printed(), "\n"))
	}
	_, ru, status, _ := runChild(t, dir, env, prog)
	if code := status.ExitStatus(); code != 0 {
		t.Fatalf("the 256 MiB program exited with %d", code)
	}
	if ru.Maxrss <= 0 {
		t.Fatalf("the 256 MiB child reported no peak memory (Maxrss %d), so its unit is not measured", ru.Maxrss)
	}
	const kilobytes = int64(256) * 1024
	const bytes = int64(256) * 1024 * 1024
	if absInt64(ru.Maxrss-kilobytes) <= absInt64(ru.Maxrss-bytes) {
		return "kilobytes"
	}
	return "bytes"
}

// timeval returns the duration a Rusage field names.
func timeval(tv syscall.Timeval) time.Duration {
	return time.Duration(tv.Sec)*time.Second + time.Duration(tv.Usec)*time.Microsecond
}

// medianTime returns the median of ds.
func medianTime(ds []time.Duration) time.Duration {
	values := slices.Clone(ds)
	slices.Sort(values)
	return values[len(values)/2]
}

// medianInt64 returns the median of ns.
func medianInt64(ns []int64) int64 {
	values := slices.Clone(ns)
	slices.Sort(values)
	return values[len(values)/2]
}

// millis returns d in milliseconds, with one decimal.
func millis(d time.Duration) string {
	return fmt.Sprintf("%.1f", float64(d)/float64(time.Millisecond))
}

// absInt64 returns the absolute value of n.
func absInt64(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}
