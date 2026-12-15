// Package checks holds the checks of the floor, one value each, run on one
// module at a time: what each verifies, what keeps it from running, what it
// found, and what `fix` runs for it. The lint and vulnerabilities checks are
// more values.
package checks

import (
	"cmp"
	"context"
	"fmt"
	"time"

	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/osv"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/settings"
	"github.com/nzneit/gofloor/internal/tools"
)

// Outcome is one check's verdict on one module. String gives the words of 7,
// rule 1: "ok", "FAIL", "gap", "not run", "error", "unverified".
type Outcome int

// The outcomes, in that order; OK is the zero value. No check before
// compromised gives Unverified; compromised does (6.4).
const (
	OK Outcome = iota
	Fail
	Gap
	NotRun
	Error
	Unverified
)

// words are the outcomes' words, indexed by Outcome.
var words = [...]string{"ok", "FAIL", "gap", "not run", "error", "unverified"}

// String returns the outcome's words of 7, rule 1. It panics for a value that
// is not one of the outcomes, which only a mistake in gofloor makes.
func (o Outcome) String() string {
	return words[o]
}

// Finding is one place a tool points at. File is absolute; Col is 0 when the
// tool gave none; Message can hold further lines after a newline.
type Finding struct {
	File      string
	Line, Col int
	Message   string
}

// compareFindings returns the order in which a group prints its findings, by
// file, then line, then column, then message (5, rule 3).
func compareFindings(a, b Finding) int {
	return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Col, b.Col),
		cmp.Compare(a.Message, b.Message))
}

// Group is what one rule found: Count findings or failures, printed under the
// rule's heading as Findings, then Lines as the tool wrote them, escaped (7,
// rule 11). Fix, when set, takes the place of the ledger row's fix.
type Group struct {
	Rule     string
	Count    int
	Findings []Finding
	Lines    []string
	Fix      string
}

// Result is one check's result on one module. Note follows the summary line's
// duration; Gap is its entry under "Not verified on this host", listed and
// counted whatever the outcome, and an unverified result carries none; Text
// prints after Groups. Allowed is an unverified result's entry under "Not verified,
// allowed by floor.json"; HeldUp: the OSV archive or its download kept it from
// a verdict; Unneeded: an ok result's line that its floor.json setting was not
// needed.
type Result struct {
	Outcome  Outcome
	Note     string
	Gap      string
	Groups   []Group
	Text     []string
	Allowed  []string
	HeldUp   bool
	Unneeded string
}

// Shared is what every check of one run shares: the environment, how
// programs start, the host, the folder the command ran in, the policy, the one
// loading of the OSV archive (K8), whether the root module's folder holds a
// floor.json (K6), the ledger in use (the lint rules and the tools), the
// pinned tools, gofloor's cache folder, empty when there is none (Tools.Err
// says why), VulnDB: the vulnerability database's address, as govulncheck's
// -db takes it, which the runner passes on unread, and Now and Dates: the
// run's clock and the lookup of a module version's date (8, mechanic 4),
// which the command fills and the suite fixes. Imported: for each module, by
// its Path, the import paths of its own internal packages that another module
// of the repository imports, which deadexport roots as API (the deadexport
// design, 4.2, item 4), none for a module with no entry; and RootModule: the
// root module's path, empty when its go.mod cannot be read, which deadexport
// passes as -root (the deadexport design, 6.2). The command fills both.
type Shared struct {
	Env        []string
	Exec       tools.ExecFunc
	Host       repo.Platform
	Dir        string
	Policy     settings.Policy
	OSV        *osv.Loader
	FloorJSON  bool
	Ledger     *ledger.Ledger
	Tools      tools.Pinned
	CacheDir   string
	VulnDB     string
	Now        func() time.Time
	Dates      DateLookup
	Imported   map[string][]string
	RootModule string
}

// Input is what one check gets for one module: the shared values, the module,
// its Go command under its toolchain, and its tag plan, whose Sets are empty
// when the module has no packages (M6).
type Input struct {
	Shared
	Module *repo.Module
	Go     tools.Go
	Tags   repo.TagPlan
}

// NoPackages is the note of a check that needs packages in a module with none
// (5, rule 7).
const NoPackages = "no packages"

// Check is one check. A FAIL of a check in After, in the same module, makes it
// not run with that check's StopNote, and a not run of one makes it not run
// with that check's note, after the runner's test for a module with no
// packages; a named run adds the checks of After first. NeedsPackages: not run
// in a module with no packages. NeedsDependencies: error, without running, in
// a module whose dependencies could not be fetched (M2). StopNote: the note
// its own FAIL gives the checks that list it. Fix: what the command fix runs
// for this check, nil when the check repairs nothing (C14). It returns OK,
// with a note of what it changed, or Error, with the cause in Text; it writes
// in the module's folder. A Fix gets no TagPlan: neither fix loads packages.
type Check struct {
	Name                             string
	NeedsPackages, NeedsDependencies bool
	After                            []string
	StopNote                         string
	Run                              func(ctx context.Context, in Input) Result
	Fix                              func(ctx context.Context, in Input) Result
}

// couldNotRun is the result of a check whose command could not run (5, rule
// 10): an error noted "<command> could not run", whose Text first says how the
// command ended ("<command> exited with <code>:", or "<command> could not
// start or was stopped: <err>" for Code -1) and then gives each line it printed
// (tools.Output.Printed), with two spaces before it; an empty line stays empty.
func couldNotRun(command string, out tools.Output) Result {
	first := fmt.Sprintf("%s exited with %d:", command, out.Code)
	if out.Code == -1 {
		first = fmt.Sprintf("%s could not start or was stopped: %v", command, out.Err)
	}
	return Result{Outcome: Error, Note: command + " could not run", Text: append([]string{first}, indented(out.Printed())...)}
}

// indented returns lines, each with two spaces before it; an empty line stays
// empty.
func indented(lines []string) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		if line != "" {
			out[i] = "  " + line
		}
	}
	return out
}
