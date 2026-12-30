package main

import (
	"context"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/crap"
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
// no check; and toolsDir: the folder of the pinned tools and of the analysis
// program of deadexport, a field of its own beside cacheDir so that a test's
// cache folder and the tools that the whole test process shares are apart;
// empty when cacheDirErr is set; and
// vulnDB and dates: the vulnerability database's address and the lookup of a
// module version's date, neither empty nor nil, since vulnerabilities
// uses both with no check; main gives checks.GoVulnDB and checks.GoListDate,
// the tests a local database and fixed dates; builtBy: the Go that built this
// program, as runtime.Version gives it, empty in a test that wants no
// comparison; and, for runAgain, self: what the build recorded of this
// program, nil when it recorded nothing; start: the start of the second floor,
// startFloor or a test's fake; and sleep: the pause between two tries,
// time.Sleep or a test's fake. These are the test seams; no setting (K5).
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
	builtBy     string
	self        *debug.BuildInfo
	start       func(file string, args, env []string) (int, error)
	sleep       func(time.Duration)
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
// inv.stdout it writes only a temporary folder for each module's fetch, removed
// after it; a temporary folder for each measuring run of crap, holding its
// profile, removed when the check returns; in the cache folder, the OSV archive
// through compromised and the lint configuration through lint; and, in
// inv.toolsDir, the pinned tools and the analysis program of deadexport, each
// built there when a check first needs it,
// with golangci-lint's own cache beside them; through fix, each module's go.mod
// and go.sum, which tidy's go mod tidy rewrites, and the module's own Go files,
// which lint's golangci-lint fmt formats; through init, the module's starting
// files at its folder and, when the module is at the git root, the two
// repository files there, each only when no file and no link is at its path (8,
// "Where gofloor writes"); and, through the Go commands and the tools it runs,
// Go's own caches and Go's telemetry counters under the user's configuration
// folder. Its commands are check, fix and init. On check, once the settings are
// accepted, a module of a newer release than inv.builtBy makes it build this
// program again and start it; that one then does the whole run and gives the
// exit code. fix never does.
func run(ctx context.Context, inv invocation) int {
	cmd, code, done := readCommandLine(inv)
	if done {
		return code
	}

	header := report.Header{Version: inv.version}
	r, err := repo.Load(inv.dir)
	if err != nil {
		// The error names a folder of the repository, or the one the command
		// ran in; repo cannot import checks, so it is escaped here (P12).
		return report.WriteError(inv.stdout, header, checks.Printable(err.Error()))
	}
	root := r.Modules[0]
	if cmd.name == "init" {
		return runInit(inv, root, cmd.strict)
	}
	// A root module that is refused, or whose go.mod cannot be read, has no
	// toolchain in the header; the runner gives the cause on each of its checks.
	if root.GoModErr == nil {
		header.Toolchain = repo.ChooseToolchain(root.GoMod, inv.ledger.SupportedGoReleases).Toolchain
	}
	policy, err := settings.Load(root.Dir)
	if err != nil {
		// A floor.json that cannot be read gives an error naming the root module's
		// folder: the system's, or, for an entry that is not a regular file,
		// gofloor's own; settings cannot import checks.
		return report.WriteError(inv.stdout, header, checks.Printable(err.Error()))
	}
	header.Profile = policy.Profile
	if cause := nestedFloorJSON(r); cause != "" {
		return report.WriteError(inv.stdout, header, cause)
	}
	// An entry of crap.exempt is checked on check and on fix alike, whatever
	// the ledger holds, so that it does not outlive its folder (the crap
	// design's 5.4).
	if err := settings.CheckExempt(policy, foundFiles(r)); err != nil {
		return report.WriteError(inv.stdout, header, checks.Printable(err.Error()))
	}
	if cmd.name == "fix" {
		return runFix(ctx, inv, header, r, policy)
	}
	// gofloor reads the modules' files with the parser of the Go that built
	// it, so a module of a newer release needs this program built again. fix
	// uses no more of what that parser reads than a file's package clause, so
	// it is done by here.
	newer, several := releases(r, inv.builtBy, inv.ledger.SupportedGoReleases)
	none := map[string]runner.NoSecondFloor{}
	for _, toolchain := range newer {
		code, why := runAgain(ctx, inv, toolchain)
		if why == nil {
			return code
		}
		none[toolchain] = *why
	}
	if several {
		header.ReadBy = inv.builtBy
	}
	return runCheck(ctx, inv, header, r, policy, cmd.selected, none)
}

// command is what the command line asks for: name is "check", "fix" or "init";
// selected is check's checks in run order, with the checks they need
// (checks.Select); strict is init's --profile strict.
type command struct {
	name     string
	selected []checks.Check
	strict   bool
}

// readCommandLine reads inv.args against the checks of inv.ledger (C14). done
// is true when it refused the command line, and then it has written
// report.WriteUsage's lines to inv.stdout and code is the exit code, 2; else
// cmd is what the line asks for.
func readCommandLine(inv invocation) (cmd command, code int, done bool) {
	valid := checkNames()
	// The command line (C14): the usage goes with a missing or unknown command
	// or flag before it and with any word after fix, not with an unknown
	// argument of check.
	switch {
	case len(inv.args) == 0:
		return command{}, report.WriteUsage(inv.stdout, report.UsageAll, valid, "no command"), true
	case strings.HasPrefix(inv.args[0], "-"):
		return command{}, report.WriteUsage(inv.stdout, report.UsageAll, valid, fmt.Sprintf("unknown flag %q", inv.args[0])), true
	case inv.args[0] == "fix" && len(inv.args) > 1:
		return command{}, report.WriteUsage(inv.stdout, report.UsageAll, valid, fmt.Sprintf("fix takes no argument: %q", inv.args[1])), true
	case inv.args[0] != "check" && inv.args[0] != "fix" && inv.args[0] != "init":
		return command{}, report.WriteUsage(inv.stdout, report.UsageAll, valid, fmt.Sprintf("unknown command %q", inv.args[0])), true
	}
	fix := inv.args[0] == "fix"
	initCmd := inv.args[0] == "init"
	strict := false
	if initCmd {
		var cause string
		if strict, cause = initCommandLine(inv.args[1:]); cause != "" {
			return command{}, report.WriteUsage(inv.stdout, report.UsageInit, valid, cause), true
		}
	}
	var selected []checks.Check
	if !fix && !initCmd {
		for _, a := range inv.args[1:] {
			if strings.HasPrefix(a, "-") {
				return command{}, report.WriteUsage(inv.stdout, report.NoUsage, valid, fmt.Sprintf("unknown flag %q", a)), true
			}
		}
		var err error
		selected, err = checks.Select(checks.Enabled(inv.ledger), inv.args[1:])
		if err != nil {
			return command{}, report.WriteUsage(inv.stdout, report.NoUsage, valid, err.Error()), true
		}
	}
	cmd = command{name: inv.args[0], selected: selected, strict: strict}
	return cmd, 0, false
}

// checkNames gives the names of checks.All(), in order, for the usage's line of
// valid checks.
func checkNames() []string {
	var valid []string
	for _, c := range checks.All() {
		valid = append(valid, c.Name)
	}
	return valid
}

// runInit is the command init in the root module root: the git root, or the
// stop with exit code 2 when it cannot be found, then scaffold.Init and its
// lines.
func runInit(inv invocation, root *repo.Module, strict bool) int {
	// A git root that cannot be found stops init before it writes anything;
	// the system's error names a folder of the repository, so it is escaped
	// here, and the command ends with exit 2 and no usage line.
	gitRoot, ok, err := repo.GitRoot(root.Dir)
	if err != nil {
		return report.WriteUsage(inv.stdout, report.NoUsage, checkNames(), checks.Printable("the git root could not be found: "+err.Error()))
	}
	if !ok {
		gitRoot = root.Dir
	}
	return report.WriteInit(inv.stdout, scaffold.Init(root.Dir, gitRoot, inv.dir, strict))
}

// nestedFloorJSON gives the cause that stops check and fix when a module other
// than the root holds a floor.json, its path escaped; empty when none does (0.1
// design, 5, rule 7).
func nestedFloorJSON(r *repo.Repo) string {
	for _, m := range r.Modules[1:] {
		if m.HasFloorJSON {
			return "floor.json in " + checks.Printable(m.Path) + " is not read; only the root module's floor.json is"
		}
	}
	return ""
}

// foundFiles gives the slash path, from the root module's folder, of every Go
// file the Go command may build in every module of r (BuildFiles), for
// CheckExempt.
func foundFiles(r *repo.Repo) []string {
	var files []string
	for _, m := range r.Modules {
		for _, p := range m.BuildFiles() {
			files = append(files, path.Join(m.Path, p))
		}
	}
	return files
}

// exemptListing gives one entry for each folder of policy.CrapExempt, in order,
// with crap.Exempt's counts summed over every module of r and the reason of the
// object crap; nil with no folder. The error is crap.Exempt's.
func exemptListing(r *repo.Repo, policy settings.Policy) ([]report.Exemption, error) {
	if len(policy.CrapExempt) == 0 {
		return nil, nil
	}
	sums := map[string]int{}
	for _, m := range r.Modules {
		counts, err := crap.Exempt(m, policy.CrapExempt)
		if err != nil {
			return nil, err
		}
		for folder, n := range counts {
			sums[folder] += n
		}
	}
	listing := make([]report.Exemption, 0, len(policy.CrapExempt))
	for _, folder := range policy.CrapExempt {
		listing = append(listing, report.Exemption{Folder: folder, Functions: sums[folder], Reason: policy.Reasons["crap"]})
	}
	return listing, nil
}

// runFix is the command fix, once the settings are read and accepted: each
// check's Fix, every module, and WriteFix's lines and exit code.
func runFix(ctx context.Context, inv invocation, header report.Header, r *repo.Repo, policy settings.Policy) int {
	// fix stops where check stops before its checks (J16), but for the two
	// counts, of the exempt units and of the suppressions, which are check's
	// (V14; W16).
	results := runner.Fix(ctx, runner.Input{Repo: r, Checks: checks.Enabled(inv.ledger), Shared: shared(inv, policy, r.Modules[0]), Supported: inv.ledger.SupportedGoReleases})
	return report.WriteFix(inv.stdout, report.Input{Header: header, Run: results, Skipped: r.Skipped, Dir: inv.dir, Ledger: inv.ledger})
}

// runCheck is the command check, once the settings are read and accepted: the
// count of suppressions over every module, which stops the run on an error,
// then the runner and report.Write; and, while the ledger holds the row crap,
// the exempt units counted before the suppressions (V14), a file that cannot
// be read stopping the run with exit code 2, and the listing passed to report.
// The Shared its checks get holds repo.InternalImports(r), read after the
// count of suppressions, and the root module's path, empty when its go.mod
// cannot be read (V10, V26). none says, by toolchain, why no second floor runs
// in this one's place; it is empty when no module needs one.
func runCheck(ctx context.Context, inv invocation, header report.Header, r *repo.Repo, policy settings.Policy, selected []checks.Check, none map[string]runner.NoSecondFloor) int {
	// The exempt units are counted before the suppressions, from the files
	// alone and whatever checks are named, so that the listing is on every
	// run; a count that left a file out would be wrong, so an error stops the
	// run before the checks. With the row crap off there is no listing (the
	// crap design's 5.4; V14).
	var exempt []report.Exemption
	if inv.ledger.HasCheck("crap") {
		var err error
		if exempt, err = exemptListing(r, policy); err != nil {
			return report.WriteError(inv.stdout, header, "exempt functions could not be counted: "+checks.Printable(err.Error()))
		}
	}
	// Every module is scanned whatever checks are named, so that the count
	// is on every run; a count that left a file out would be wrong, so an
	// error stops the run before the checks (7, rule 7; W16).
	counts := map[string]int{}
	for _, m := range r.Modules {
		res, err := suppress.Scan(m, inv.ledger)
		if err != nil {
			return report.WriteError(inv.stdout, header, "suppressions could not be counted: "+checks.Printable(err.Error()))
		}
		for name, n := range res.Counts {
			counts[name] += n
		}
	}

	// The scan's list and the root's path are deadexport's, so fix gets
	// neither. With no root's path the program refuses its run, so every
	// module's deadexport is an error, never ok (V26).
	s := shared(inv, policy, r.Modules[0])
	s.Imported = repo.InternalImports(r)
	s.RootModule = repo.ModulePath(r.Modules[0])
	results := runner.Run(ctx, runner.Input{
		Repo:          r,
		Checks:        selected,
		Shared:        s,
		Supported:     inv.ledger.SupportedGoReleases,
		BuiltBy:       inv.builtBy,
		NoSecondFloor: none,
	})
	return report.Write(inv.stdout, report.Input{
		Header:       header,
		Run:          results,
		Skipped:      r.Skipped,
		CI:           inCI(inv.env),
		Dir:          inv.dir,
		Ledger:       inv.ledger,
		Suppressions: counts,
		Exempt:       exempt,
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
// the root module's settings and root the root module. Imported and RootModule
// are not filled here: they belong to check alone, which fills them in
// runCheck, since fix runs no check that reads them.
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
// exactly, on every system.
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
