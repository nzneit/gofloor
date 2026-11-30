package scaffold

import "strings"

// The four texts of "Fixed texts"; the copies gofloor's own tree carries are
// held by `TestTheOwnFilesAreWhatInitWrites`.
const (
	// AgentsMD is the instruction file init writes: the floor's items, with the
	// item of the check crap from the crap check plan's "Fixed texts" as its
	// last item, each line as given (the crap design's section 9; V21).
	AgentsMD = "## Quality floor\n" +
		"Before every commit, run `go tool floor check` and make it pass.\n" +
		"- Run `go tool floor fix` first. It tidies `go.mod` and `go.sum` and formats the code.\n" +
		"- Never weaken the floor to get to green. Do not edit `floor.json` or delete a test.\n" +
		"- A suppression is `//nolint:<rule> // <reason>` on the one line it is for.\n" +
		"  The reason says why the rule is wrong here.\n" +
		"- Exit code 2 means the check could not run. Do not change code to fix it.\n" +
		"  Report the output.\n" +
		"- If `go tool floor check` prints no `Result:` line, it did not start. Do not change\n" +
		"  code to fix it. Report the output.\n" +
		"- `crap` names a function with too many branches for the share of it that tests\n" +
		"  run. Add tests that run those branches and check their results, or split the\n" +
		"  function. From 30 branches, split it.\n"
	ClaudeMD      = "@AGENTS.md\n"
	GitAttributes = "* text=auto eol=lf\n"
	FloorJSON     = "{\n  \"profile\": \"strict\"\n}\n"
)

// Workflow returns the workflow init writes: strict chooses the daily cron line, and
// modulePath, the module's path from the git root or "" at the root, chooses
// the nested form.
func Workflow(strict bool, modulePath string) []byte {
	cron := "    - cron: '23 6 * * 1'"
	if strict {
		cron = "    - cron: '23 6 * * *'"
	}
	goVersionFile := "          go-version-file: go.mod"
	lines := []string{
		"name: floor",
		"on:",
		"  pull_request:",
		"  push:",
		"  schedule:",
		cron,
		"  workflow_dispatch:",
		"permissions:",
		"  contents: read",
		"jobs:",
		"  floor:",
	}
	if modulePath != "" {
		lines = append(lines,
			"    defaults:",
			"      run:",
			"        working-directory: "+yamlScalar(modulePath),
		)
		goVersionFile = "          go-version-file: " + yamlScalar(modulePath+"/go.mod")
	}
	lines = append(lines,
		"    if: ${{ github.event_name != 'push' || github.ref == format('refs/heads/{0}', github.event.repository.default_branch) }}",
		"    runs-on: ubuntu-latest",
		"    timeout-minutes: 30",
		"    steps:",
		"      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1",
		"        with:",
		"          persist-credentials: false",
		"      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0",
		"        with:",
		goVersionFile,
		"      - run: go tool floor check",
		"        if: ${{ github.event_name == 'pull_request' || github.event_name == 'push' }}",
		"      - run: go tool floor check vulnerabilities compromised",
		"        if: ${{ github.event_name == 'schedule' || github.event_name == 'workflow_dispatch' }}",
	)
	return []byte(strings.Join(lines, "\n") + "\n")
}

// Dependabot returns the Dependabot file init writes: modulePath sets the gomod
// entry's directory to one double-quoted scalar, a slash and the module path;
// the actions entry's is the double-quoted scalar "/".
func Dependabot(modulePath string) []byte {
	directory := "/"
	if modulePath != "" {
		directory += modulePath
	}
	lines := []string{
		"version: 2",
		"updates:",
		"  - package-ecosystem: gomod",
		"    directory: " + yamlScalar(directory),
		"    schedule:",
		"      interval: weekly",
		"    allow:",
		"      - dependency-type: all",
		"  - package-ecosystem: github-actions",
		"    directory: " + yamlScalar("/"),
		"    schedule:",
		"      interval: weekly",
	}
	return []byte(strings.Join(lines, "\n") + "\n")
}
