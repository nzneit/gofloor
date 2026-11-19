// Package runner runs a list of checks on every module of a repository, in
// order, once each module's toolchain is chosen and probed and its
// dependencies are fetched, and keeps a check from running where rules 1, 2, 7
// and 12 of section 5 say. Knows no check by name, only what each declares, so
// a new check needs no change.
package runner

import (
	"context"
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
}

// CheckRun is one check's result on one module, and how long it ran; 0 when
// it did not.
type CheckRun struct {
	Name   string
	Result checks.Result
	Took   time.Duration
}

// ModuleRun is one module's results, one for each check of Input.Checks in
// order, and the toolchain gofloor set for it, empty when it refused the
// module.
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
// command, why none of its checks can run (stopNote, empty when they can, and
// stopCause), and why its dependencies could not be fetched (nil when they
// were).
type prepared struct {
	m         *repo.Module
	goCmd     tools.Go
	stopNote  string
	stopCause []string
	fetchErr  error
}

// Run, before the first check, chooses each module's toolchain, probes every
// module not refused and fetches its dependencies; then runs the checks module
// by module. A module refused, unprobed or whose go.mod cannot be read has
// error for every check, with the cause in the first check's Text only. A
// failed fetch makes error only the checks that need dependencies.
func Run(ctx context.Context, in Input) Results {
	now := in.Now
	if now == nil {
		now = time.Now
	}
	mods := make([]*prepared, len(in.Repo.Modules))
	for i, m := range in.Repo.Modules {
		p := &prepared{m: m}
		mods[i] = p
		if m.GoModErr != nil {
			p.stopNote, p.stopCause = "go.mod cannot be read", []string{"go.mod cannot be read: " + m.GoModErr.Error()}
			continue
		}
		choice := repo.ChooseToolchain(m.GoMod, in.Supported)
		if len(choice.Refusals) > 0 {
			p.stopNote, p.stopCause = choice.Note, choice.Refusals
			continue
		}
		p.goCmd = tools.Go{Dir: m.Dir, Toolchain: choice.Toolchain, Env: in.Shared.Env, Exec: in.Shared.Exec}
	}
	for _, p := range mods {
		if p.stopNote != "" {
			continue
		}
		if err := p.goCmd.Probe(ctx); err != nil {
			p.stopNote, p.stopCause = "toolchain "+p.goCmd.Toolchain+" could not be had", lines(err)
		}
	}
	// The fetch (M2) comes after every probe and before the first check.
	for _, p := range mods {
		if p.stopNote == "" {
			p.fetchErr = p.goCmd.Fetch(ctx)
		}
	}
	res := Results{Modules: make([]ModuleRun, 0, len(mods))}
	for _, p := range mods {
		res.Modules = append(res.Modules, runModule(ctx, in, now, p))
	}
	return res
}

// runModule runs in.Checks on the module p, or gives each the result of p's
// stop.
func runModule(ctx context.Context, in Input, now func() time.Time, p *prepared) ModuleRun {
	run := ModuleRun{Module: p.m, Toolchain: p.goCmd.Toolchain, Checks: make([]CheckRun, 0, len(in.Checks))}
	if p.stopNote != "" {
		for i, c := range in.Checks {
			r := checks.Result{Outcome: checks.Error, Note: p.stopNote}
			if i == 0 {
				r.Text = p.stopCause
			}
			run.Checks = append(run.Checks, CheckRun{Name: c.Name, Result: r})
		}
		return run
	}
	tags := repo.DiscoverTags(p.m, p.goCmd.Toolchain)
	fetchCauseGiven := false
	for _, c := range in.Checks {
		cr := CheckRun{Name: c.Name}
		switch {
		case c.NeedsDependencies && p.fetchErr != nil:
			cr.Result = checks.Result{Outcome: checks.Error, Note: "dependencies could not be fetched"}
			if !fetchCauseGiven {
				cr.Result.Text, fetchCauseGiven = lines(p.fetchErr), true
			}
		case c.NeedsPackages && len(tags.Sets) == 0:
			cr.Result = checks.Result{Outcome: checks.NotRun, Note: "no packages"}
		default:
			if note, stopped := stopNote(c, in.Checks, run.Checks); stopped {
				cr.Result = checks.Result{Outcome: checks.NotRun, Note: note}
				break
			}
			start := now()
			cr.Result = c.Run(ctx, checks.Input{Shared: in.Shared, Module: p.m, Go: p.goCmd, Tags: tags})
			cr.Took = now().Sub(start)
		}
		run.Checks = append(run.Checks, cr)
	}
	return run
}

// stopNote returns the StopNote of the earliest check in run order that is in
// c.After and gave Fail, and whether there is one; done holds the results of
// the checks before c, in the order of all.
func stopNote(c checks.Check, all []checks.Check, done []CheckRun) (string, bool) {
	for i, d := range done {
		for _, name := range c.After {
			if d.Name == name && d.Result.Outcome == checks.Fail {
				return all[i].StopNote, true
			}
		}
	}
	return "", false
}

// lines returns the lines of err's text.
func lines(err error) []string {
	return strings.Split(err.Error(), "\n")
}
