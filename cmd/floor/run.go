package main

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/osv"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/report"
	"github.com/nzneit/gofloor/internal/runner"
	"github.com/nzneit/gofloor/internal/scaffold"
	"github.com/nzneit/gofloor/internal/settings"
	"github.com/nzneit/gofloor/internal/suppress"
	"github.com/nzneit/gofloor/internal/tools"
)

// invocation is one run of the command: its arguments after the program name,
// the folder it ran in, its environment, where it writes, its ledger, the
// version for the header, and how programs start (nil: real processes); then
// gofloor's cache folder (<user cache folder>/gofloor, empty when cacheDirErr
// says why the user's cache folder could not be found), the OSV archive's
// address, and the run's one clock, for the archive's refresh and the grace
// periods of vulnerabilities, never nil, since vulnerabilities calls it with
// no check; and toolsDir: the folder of the pinned tools, a field of its own
// beside cacheDir so that a test's cache folder and the tools that the whole
// test process shares are apart; empty when cacheDirErr is set; and
// vulnDB and dates: the vulnerability database's address and the lookup of a
// module version's date, neither empty nor nil, since vulnerabilities
// uses both with no check; main gives checks.GoVulnDB and checks.GoListDate,
// the tests a local database and fixed dates. These are the test seams; no
// setting (K5).
type invocation struct {
	args        []string
	dir         string
	env         []string
	stdout      io.Writer
	ledger      *ledger.Ledger
	version     string
	exec        tools.ExecFunc
	cacheDir    string
	cacheDirErr error
	archive     string
	now         func() time.Time
	toolsDir    string
	vulnDB      string
	dates       checks.DateLookup
}

// archiveSource is the osv.Source of inv's run: the folder osv in gofloor's
// cache folder, or DirErr when cacheDirErr says why there is none; the address,
// the User-Agent and the clock. The loader itself refuses a folder that is not
// absolute.
func archiveSource(inv invocation) osv.Source {
	s := osv.Source{Address: inv.archive, UserAgent: userAgent(inv.version), Now: inv.now}
	if inv.cacheDirErr != nil {
		s.DirErr = inv.cacheDirErr
	} else {
		s.Dir = filepath.Join(inv.cacheDir, "osv")
	}
	return s
}

// run does what the command line asks and returns the exit code. Besides
// inv.stdout it writes only a temporary folder for each module's fetch,
// removed after it; in the cache folder, the OSV archive through compromised
// and the lint configuration through lint; and, in inv.toolsDir, the pinned
// tools, built there when a check first needs them, with golangci-lint's own
// cache beside them; through fix, each module's go.mod and go.sum, which
// tidy's go mod tidy rewrites, and the module's own Go files, which lint's
// golangci-lint fmt formats; through init, the module's starting files at its
// folder and, when the module is at the git root, the two repository files
// there, each only when no file and no link is at its path (8, "Where gofloor
// writes"); and, through the Go commands and the tools it runs, Go's own
// caches and Go's telemetry counters under the user's configuration folder. Its
// commands are check, fix and init.
func run(ctx context.Context, inv invocation) int {
	w, l := inv.stdout, inv.ledger
	var valid []string
	for _, c := range checks.All() {
		valid = append(valid, c.Name)
	}
	// The command line (C14): the usage goes with a missing or unknown command
	// or flag before it and with any word after fix, not with an unknown
	// argument of check.
	switch {
	case len(inv.args) == 0:
		return report.WriteUsage(w, report.UsageAll, valid, "no command")
	case strings.HasPrefix(inv.args[0], "-"):
		return report.WriteUsage(w, report.UsageAll, valid, fmt.Sprintf("unknown flag %q", inv.args[0]))
	case inv.args[0] == "fix" && len(inv.args) > 1:
		return report.WriteUsage(w, report.UsageAll, valid, fmt.Sprintf("fix takes no argument: %q", inv.args[1]))
	case inv.args[0] != "check" && inv.args[0] != "fix" && inv.args[0] != "init":
		return report.WriteUsage(w, report.UsageAll, valid, fmt.Sprintf("unknown command %q", inv.args[0]))
	}
	fix := inv.args[0] == "fix"
	initCmd := inv.args[0] == "init"
	strict := false
	if initCmd {
		var cause string
		if strict, cause = initCommandLine(inv.args[1:]); cause != "" {
			return report.WriteUsage(w, report.UsageInit, valid, cause)
		}
	}
	var selected []checks.Check
	if !fix && !initCmd {
		for _, a := range inv.args[1:] {
			if strings.HasPrefix(a, "-") {
				return report.WriteUsage(w, report.NoUsage, valid, fmt.Sprintf("unknown flag %q", a))
			}
		}
		var err error
		selected, err = checks.Select(checks.Enabled(l), inv.args[1:])
		if err != nil {
			return report.WriteUsage(w, report.NoUsage, valid, err.Error())
		}
	}

	header := report.Header{Version: inv.version}
	r, err := repo.Load(inv.dir)
	if err != nil {
		// The error names a folder of the repository, or the one the command
		// ran in; repo cannot import checks, so it is escaped here (P12).
		return report.WriteError(w, header, checks.Printable(err.Error()))
	}
	root := r.Modules[0]
	if initCmd {
		// A git root that cannot be found stops init before it writes anything;
		// the system's error names a folder of the repository, so it is escaped
		// here, and the command ends as one that accepts no argument does.
		gitRoot, ok, err := repo.GitRoot(root.Dir)
		if err != nil {
			return report.WriteUsage(w, report.NoUsage, valid, checks.Printable("the git root could not be found: "+err.Error()))
		}
		if !ok {
			gitRoot = root.Dir
		}
		return report.WriteInit(w, scaffold.Init(root.Dir, gitRoot, inv.dir, strict))
	}
	// A root module that is refused, or whose go.mod cannot be read, has no
	// toolchain in the header; the runner gives the cause on each of its checks.
	if root.GoModErr == nil {
		header.Toolchain = repo.ChooseToolchain(root.GoMod, l.SupportedGoReleases).Toolchain
	}
	policy, err := settings.Load(root.Dir)
	if err != nil {
		// A floor.json that cannot be read gives an error naming the root module's
		// folder: the system's, or, for an entry that is not a regular file,
		// gofloor's own; settings cannot import checks.
		return report.WriteError(w, header, checks.Printable(err.Error()))
	}
	header.Profile = policy.Profile
	for _, m := range r.Modules[1:] {
		if m.HasFloorJSON {
			return report.WriteError(w, header, "floor.json in "+checks.Printable(m.Path)+" is not read; only the root module's floor.json is")
		}
	}
	if fix {
		// fix stops where check stops before its checks (J16), but for the count
		// of suppressions, which is check's (W16).
		results := runner.Fix(ctx, runner.Input{Repo: r, Checks: checks.Enabled(l), Shared: shared(inv, policy, root), Supported: l.SupportedGoReleases})
		return report.WriteFix(w, report.Input{Header: header, Run: results, Skipped: r.Skipped, Dir: inv.dir, Ledger: l})
	}
	// Every module is scanned whatever checks are named, so that the count
	// is on every run; a count that left a file out would be wrong, so an
	// error stops the run before the checks (7, rule 7; W16).
	counts := map[string]int{}
	for _, m := range r.Modules {
		res, err := suppress.Scan(m, l)
		if err != nil {
			return report.WriteError(w, header, "suppressions could not be counted: "+checks.Printable(err.Error()))
		}
		for name, n := range res.Counts {
			counts[name] += n
		}
	}

	results := runner.Run(ctx, runner.Input{
		Repo:      r,
		Checks:    selected,
		Shared:    shared(inv, policy, root),
		Supported: l.SupportedGoReleases,
	})
	return report.Write(w, report.Input{
		Header:       header,
		Run:          results,
		Skipped:      r.Skipped,
		CI:           inCI(inv.env),
		Dir:          inv.dir,
		Ledger:       l,
		Suppressions: counts,
	})
}

// initCommandLine reads init's arguments after its name, which are none or
// --profile strict: strict reports whether that profile was named, and cause is
// the reason init refuses the arguments, empty when it accepts them.
func initCommandLine(args []string) (strict bool, cause string) {
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--profile":
			if i+1 == len(args) {
				return false, "--profile takes one value, strict"
			}
			if v := args[i+1]; v != "strict" {
				return false, fmt.Sprintf("--profile names strict only: %q", v)
			}
			strict = true
			i++
		case strings.HasPrefix(a, "-"):
			return false, fmt.Sprintf("unknown flag %q", a)
		default:
			return false, fmt.Sprintf("init takes no argument: %q", a)
		}
	}
	return strict, ""
}

// shared is what every check of inv's run shares, check's and fix's alike, so
// that the two commands cannot give their checks different values; policy is
// the root module's settings and root the root module.
func shared(inv invocation, policy settings.Policy, root *repo.Module) checks.Shared {
	return checks.Shared{
		Env: inv.env, Exec: inv.exec, Host: repo.Host(), Dir: inv.dir, Policy: policy,
		OSV: osv.NewLoader(archiveSource(inv)), FloorJSON: root.HasFloorJSON, Ledger: inv.ledger,
		Tools: tools.Pinned{Dir: inv.toolsDir, Err: inv.cacheDirErr}, CacheDir: inv.cacheDir,
		VulnDB: inv.vulnDB, Now: inv.now, Dates: inv.dates,
	}
}

// inCI reports whether the last entry named CI reads exactly "true"; the name
// is compared without case on Windows, as its environment does, and the value
// exactly, on every system (G100).
func inCI(env []string) bool {
	ci := false
	for _, kv := range env {
		name, value, _ := strings.Cut(kv, "=")
		if name == "CI" || runtime.GOOS == "windows" && strings.EqualFold(name, "CI") {
			ci = value == "true"
		}
	}
	return ci
}
