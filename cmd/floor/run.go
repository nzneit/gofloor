package main

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/report"
	"github.com/nzneit/gofloor/internal/runner"
	"github.com/nzneit/gofloor/internal/settings"
	"github.com/nzneit/gofloor/internal/tools"
)

// invocation is one run of the command: its arguments after the program name,
// the folder it ran in, its environment, where it writes, its ledger, the
// version for the header, and how programs start (nil: real processes).
type invocation struct {
	args    []string
	dir     string
	env     []string
	stdout  io.Writer
	ledger  *ledger.Ledger
	version string
	exec    tools.ExecFunc
}

// run does what the command line asks and returns the exit code, writing only
// to inv.stdout. Only check exists in plan 1.
func run(ctx context.Context, inv invocation) int {
	w, l := inv.stdout, inv.ledger
	var valid []string
	for _, c := range checks.All() {
		valid = append(valid, c.Name)
	}
	// The command line (C14): the usage line goes with a missing or unknown
	// command or flag before it, not with an unknown argument of check.
	switch {
	case len(inv.args) == 0:
		return report.WriteUsage(w, true, valid, "no command")
	case strings.HasPrefix(inv.args[0], "-"):
		return report.WriteUsage(w, true, valid, fmt.Sprintf("unknown flag %q", inv.args[0]))
	case inv.args[0] != "check":
		return report.WriteUsage(w, true, valid, fmt.Sprintf("unknown command %q", inv.args[0]))
	}
	for _, a := range inv.args[1:] {
		if strings.HasPrefix(a, "-") {
			return report.WriteUsage(w, false, valid, fmt.Sprintf("unknown flag %q", a))
		}
	}
	selected, err := checks.Select(checks.Enabled(l), inv.args[1:])
	if err != nil {
		return report.WriteUsage(w, false, valid, err.Error())
	}

	header := report.Header{Version: inv.version}
	r, err := repo.Load(inv.dir)
	if err != nil {
		return report.WriteError(w, header, err.Error())
	}
	root := r.Modules[0]
	// A root module that is refused, or whose go.mod cannot be read, has no
	// toolchain in the header; the runner gives the cause on each of its checks.
	if root.GoModErr == nil {
		header.Toolchain = repo.ChooseToolchain(root.GoMod, l.SupportedGoReleases).Toolchain
	}
	policy, err := settings.Load(root.Dir)
	if err != nil {
		return report.WriteError(w, header, err.Error())
	}
	header.Profile = policy.Profile
	for _, m := range r.Modules[1:] {
		if m.HasFloorJSON {
			return report.WriteError(w, header, "floor.json in "+m.Path+" is not read; only the root module's floor.json is")
		}
	}

	results := runner.Run(ctx, runner.Input{
		Repo:      r,
		Checks:    selected,
		Shared:    checks.Shared{Env: inv.env, Exec: inv.exec, Host: repo.Host(), Dir: inv.dir, Policy: policy},
		Supported: l.SupportedGoReleases,
	})
	return report.Write(w, report.Input{
		Header:       header,
		Run:          results,
		Skipped:      r.Skipped,
		CI:           inCI(inv.env),
		Dir:          inv.dir,
		Ledger:       l,
		Suppressions: nil, // not counted until plan 3 (M9)
	})
}

// inCI reports whether the last CI entry of env is exactly CI=true (C17).
func inCI(env []string) bool {
	ci := false
	for _, kv := range env {
		if name, _, _ := strings.Cut(kv, "="); name == "CI" {
			ci = kv == "CI=true"
		}
	}
	return ci
}
