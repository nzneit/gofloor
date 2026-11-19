package checks

import (
	"context"
	"slices"
	"strings"

	"github.com/nzneit/gofloor/internal/tools"
)

// Tidy is the check that go.mod and go.sum hold exactly what the code needs
// (go mod tidy -diff, 5). FAIL carries the diff; it runs in a module with no
// packages too.
var Tidy = Check{Name: "tidy", NeedsDependencies: true, Run: tidy}

// tidy runs go mod tidy -diff. Exit 0 with nothing printed is OK; exit 1 with
// a diff of go.mod or go.sum is FAIL; anything else could not run (M7).
func tidy(ctx context.Context, in Input) Result {
	out := in.Go.Plain(ctx, "mod", "tidy", "-diff")
	// The diff's lines, standard output only, as Output.Printed gives them.
	lines := tools.Output{Stdout: out.Stdout}.Printed()
	switch {
	case out.Code == 0 && out.Stdout == "":
		return Result{Outcome: OK}
	case out.Code != 1 || len(lines) == 0 || lines[0] != tidyHeader("go.mod") && lines[0] != tidyHeader("go.sum"):
		return couldNotRun("go mod tidy -diff", out)
	}
	count := 0
	for _, line := range lines {
		if strings.HasPrefix(line, "diff current/") {
			count++
		}
	}
	var files []string
	for _, f := range []string{"go.mod", "go.sum"} {
		if slices.Contains(lines, tidyHeader(f)) {
			files = append(files, f)
		}
	}
	return Result{
		Outcome: Fail,
		Note:    strings.Join(files, " and ") + " not tidy, fixable with: go tool floor fix",
		Groups:  []Group{{Rule: "tidy", Count: count, Lines: lines}},
	}
}

// tidyHeader returns the line with which go mod tidy -diff begins its diff of
// file.
func tidyHeader(file string) string {
	return "diff current/" + file + " tidy/" + file
}
