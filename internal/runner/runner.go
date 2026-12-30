// Package runner runs a list of checks on every module of a repository, in
// order, once each module's toolchain is chosen and probed and, when a check
// of the run needs them, its dependencies are fetched, and keeps a check from
// running where rules 1, 2, 7 and 12 of section 5 say, and where a check it
// lists was not run; or, for the command fix, runs the Fix of each check that
// has one after the same choice and probe, and fetches nothing. Knows no check
// by name, only what each declares, so a new check needs no change.
package runner

import (
	"context"
	"go/version"
	"slices"
	"strings"
	"time"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/tools"
)

// Input is one run: the modules, the checks in run order, what every check
// shares, the supported Go releases, and the clock that times each check (nil:
// time.Now).
type Input struct {
	Repo      *repo.Repo
	Checks    []checks.Check
	Shared    checks.Shared
	Supported []string
	Now       func() time.Time
	// BuiltBy is the Go that built gofloor, which Run compares with each
	// module's toolchain; empty for no comparison. Fix does not read it.
	BuiltBy string
	// NoSecondFloor is, by toolchain, why gofloor could not run again under
	// it. A module of a newer release stops with or without an entry.
	NoSecondFloor map[string]NoSecondFloor
}

// NoSecondFloor is why gofloor, which an older Go built, could not run itself
// again under a module's toolchain: Cause, its lines, and Unready, true when
// the cause is a file that another run may still have been writing.
type NoSecondFloor struct {
	Cause   []string
	Unready bool
}

// CheckRun is one check's result on one module, and how long it ran; 0 when
// it did not.
type CheckRun struct {
	Name   string
	Result checks.Result
	Took   time.Duration
}

// ModuleRun is one module's results: for Run, one for each check of
// Input.Checks in order; for Fix, one for each check that has a Fix; and the
// toolchain gofloor set for it, empty when it refused the module or could not
// read its go.mod.
type ModuleRun struct {
	Module    *repo.Module
	Toolchain string
	Checks    []CheckRun
}

// Results is the results of one run, a ModuleRun for each module in Repo
// order.
type Results struct {
	Modules []ModuleRun
}

// prepared is one module as the passes before the first check leave it: its Go
// command, whose Toolchain is empty until one is chosen; whether none of its
// checks can run (stopped), with the note and the cause they then give; and
// why its dependencies could not be fetched (nil when they were fetched or no
// check needs them).
type prepared struct {
	m         *repo.Module
	goCmd     tools.Go
	stopped   bool
	stopNote  string
	stopCause []string
	fetchErr  error
}

// stop marks p stopped, with the note and the cause its checks give.
func (p *prepared) stop(note string, cause []string) {
	p.stopped, p.stopNote, p.stopCause = true, note, cause
}

// Run, before the first check, chooses each module's toolchain, probes every
// module not stopped and, when a check needs dependencies, fetches them; then
// runs the checks module by module. A module refused, unprobed, of a newer Go
// release than in.BuiltBy or whose go.mod cannot be read has error for every
// check, with the cause in the first check's Text only. A failed fetch makes
// error only the checks that need dependencies.
func Run(ctx context.Context, in Input) Results {
	now := clock(in)
	mods := prepare(ctx, in)
	for _, p := range mods {
		if !p.stopped && repo.OlderRelease(in.BuiltBy, p.goCmd.Toolchain) {
			p.stop("floor could not run again under a newer Go", olderFloor(in.BuiltBy, p.goCmd.Toolchain, in.NoSecondFloor[p.goCmd.Toolchain]))
		}
	}
	// The fetch (M2) comes after every probe and before the first check, and
	// only when a check reads what it fetches.
	if slices.ContainsFunc(in.Checks, func(c checks.Check) bool { return c.NeedsDependencies }) {
		for _, p := range mods {
			if !p.stopped {
				p.fetchErr = p.goCmd.Fetch(ctx)
			}
		}
	}
	res := Results{Modules: make([]ModuleRun, 0, len(mods))}
	for _, p := range mods {
		res.Modules = append(res.Modules, runModule(ctx, in, now, p))
	}
	return res
}

// Fix runs the Fix of each check of in.Checks that has one, module by module,
// in order, once each module's toolchain is chosen and probed as Run does them;
// a module refused, unprobed or whose go.mod cannot be read gets error for each
// such check, the cause in the first. One of a newer Go release than the Go that
// built gofloor is fixed as any other: no fix needs gofloor's own parser to read
// what that release adds. A Fix gets no TagPlan: neither fix loads packages. A
// check's Fix runs in a module with no packages too (J37). It fetches nothing.
func Fix(ctx context.Context, in Input) Results {
	now := clock(in)
	var fixers []checks.Check
	for _, c := range in.Checks {
		if c.Fix != nil {
			fixers = append(fixers, c)
		}
	}
	mods := prepare(ctx, in)
	res := Results{Modules: make([]ModuleRun, 0, len(mods))}
	for _, p := range mods {
		if p.stopped {
			res.Modules = append(res.Modules, stoppedModule(p, fixers))
			continue
		}
		run := ModuleRun{Module: p.m, Toolchain: p.goCmd.Toolchain, Checks: make([]CheckRun, 0, len(fixers))}
		for _, c := range fixers {
			start := now()
			r := c.Fix(ctx, checks.Input{Shared: in.Shared, Module: p.m, Go: p.goCmd})
			run.Checks = append(run.Checks, CheckRun{Name: c.Name, Result: r, Took: now().Sub(start)})
		}
		res.Modules = append(res.Modules, run)
	}
	return res
}

// clock is in.Now, or time.Now when it is nil.
func clock(in Input) func() time.Time {
	if in.Now == nil {
		return time.Now
	}
	return in.Now
}

// prepare is what Run and Fix do before the first check: it chooses each
// module's toolchain, stops a module whose go.mod cannot be read or that is
// refused, and probes every module not stopped, in that order, so that every
// probe comes before the first check. A module whose probe fails is stopped. It
// fetches nothing.
func prepare(ctx context.Context, in Input) []*prepared {
	mods := make([]*prepared, len(in.Repo.Modules))
	for i, m := range in.Repo.Modules {
		// Exec is in.Shared's even for a module refused, so that a fake
		// passed there sees every Go command the runner starts.
		p := &prepared{m: m, goCmd: tools.Go{Dir: m.Dir, Env: in.Shared.Env, Exec: in.Shared.Exec}}
		mods[i] = p
		if m.GoModErr != nil {
			// The error can hold a raw token of the file (P12).
			p.stop("go.mod cannot be read", []string{"go.mod cannot be read: " + checks.Printable(m.GoModErr.Error())})
			continue
		}
		choice := repo.ChooseToolchain(m.GoMod, in.Supported)
		if len(choice.Refusals) > 0 {
			// A refusal holds the go or toolchain line's value as the file gives
			// it (X18).
			cause := make([]string, len(choice.Refusals))
			for i, r := range choice.Refusals {
				cause[i] = checks.Printable(r)
			}
			p.stop(choice.Note, cause)
			continue
		}
		p.goCmd.Toolchain = choice.Toolchain
	}
	for _, p := range mods {
		if p.stopped {
			continue
		}
		if err := p.goCmd.Probe(ctx); err != nil {
			p.stop("toolchain "+p.goCmd.Toolchain+" could not be had", lines(err))
		}
	}
	return mods
}

// olderFloor is the cause that the checks of a module of toolchain give when
// builtBy, the Go that built gofloor, is of an older release: gofloor's parser
// can refuse what the newer release adds to the language, and a check would
// then pass over the file. It says why no second floor runs, and the remedy.
func olderFloor(builtBy, toolchain string, why NoSecondFloor) []string {
	release := strings.TrimPrefix(version.Lang(toolchain), "go")
	text := []string{checks.Printable("This module needs a floor built by Go " + release + " or later. This one was built by " + builtBy + " and could not run itself again under a newer Go:")}
	for _, line := range checks.GoCommandText(why.Cause) {
		text = append(text, "  "+line)
	}
	if why.Unready {
		text = append(text, "Another run may still have been writing that file, so first run the check again.")
	}
	return append(text, checks.Printable("Run floor with Go "+release+" or later. On this machine: put env GOTOOLCHAIN="+toolchain+
		" before the go command that starts or installs floor. In CI: set up Go "+release+" or later for the job."))
}

// runModule runs in.Checks on the module p, or gives each the result of p's
// stop.
func runModule(ctx context.Context, in Input, now func() time.Time, p *prepared) ModuleRun {
	if p.stopped {
		return stoppedModule(p, in.Checks)
	}
	run := ModuleRun{Module: p.m, Toolchain: p.goCmd.Toolchain, Checks: make([]CheckRun, 0, len(in.Checks))}
	tags, err := repo.DiscoverTags(p.m, p.goCmd.Toolchain)
	if err != nil {
		// The error names the file by its path, a value of the repository.
		p.stop("build tags could not be discovered", []string{checks.Printable(err.Error())})
		return stoppedModule(p, in.Checks)
	}
	fetchCauseGiven := false
	for _, c := range in.Checks {
		cr := CheckRun{Name: c.Name}
		note, stopped := stoppedBy(c, in.Checks, run.Checks)
		switch {
		case c.NeedsDependencies && p.fetchErr != nil:
			cr.Result = checks.Result{Outcome: checks.Error, Note: "dependencies could not be fetched"}
			if !fetchCauseGiven {
				// The error can name the module's folder as the system gives it (X18).
				cr.Result.Text, fetchCauseGiven = checks.GoCommandText(lines(p.fetchErr)), true
			}
		case c.NeedsPackages && len(tags.Sets) == 0:
			cr.Result = checks.Result{Outcome: checks.NotRun, Note: checks.NoPackages}
		case stopped:
			cr.Result = checks.Result{Outcome: checks.NotRun, Note: note}
		default:
			start := now()
			cr.Result = c.Run(ctx, checks.Input{Shared: in.Shared, Module: p.m, Go: p.goCmd, Tags: tags})
			cr.Took = now().Sub(start)
		}
		run.Checks = append(run.Checks, cr)
	}
	return run
}

// stoppedModule is the run of the stopped module p: error for each check of cs,
// noted with p's stop note, with p's cause in the first check's Text only.
func stoppedModule(p *prepared, cs []checks.Check) ModuleRun {
	run := ModuleRun{Module: p.m, Toolchain: p.goCmd.Toolchain, Checks: make([]CheckRun, 0, len(cs))}
	for i, c := range cs {
		r := checks.Result{Outcome: checks.Error, Note: p.stopNote}
		if i == 0 {
			r.Text = p.stopCause
		}
		run.Checks = append(run.Checks, CheckRun{Name: c.Name, Result: r})
	}
	return run
}

// stoppedBy gives the note that keeps c from running, and whether there is
// one: that of the earliest check in run order that c.After lists and that
// gave Fail, its StopNote, or was not run, its own Note (the crap design's
// 5.5). done holds the results of the checks before c, in the order of all; a
// listed check not in done is passed over, as a switched-off check must be.
func stoppedBy(c checks.Check, all []checks.Check, done []CheckRun) (string, bool) {
	for i, d := range done {
		if !slices.Contains(c.After, d.Name) {
			continue
		}
		if d.Result.Outcome == checks.Fail {
			return all[i].StopNote, true
		}
		if d.Result.Outcome == checks.NotRun {
			return d.Result.Note, true
		}
	}
	return "", false
}

// lines returns the lines of err's text.
func lines(err error) []string {
	return strings.Split(err.Error(), "\n")
}
