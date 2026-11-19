package repo_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/tools"
)

// TestBaselineExperimentsMatchTheGoCommand fails when a Go release changes its default
// experiments, so that gofloor's own tests catch it.
func TestBaselineExperimentsMatchTheGoCommand(t *testing.T) {
	tc := floortest.Toolchain(t)
	g := tools.Go{Dir: t.TempDir(), Toolchain: tc, Env: floortest.Env(t)}
	out := g.Analyse(context.Background(), "list", "-f", "{{context.ToolTags}}", "runtime")
	if out.Code != 0 {
		t.Fatalf("go list: %+v", out)
	}
	var got []string
	for _, tag := range strings.Fields(strings.Trim(strings.TrimSpace(out.Stdout), "[]")) {
		if name, ok := strings.CutPrefix(tag, "goexperiment."); ok {
			got = append(got, name)
		} else if tag != "amd64.v1" {
			t.Errorf("go list printed the tool tag %q, which is neither amd64.v1 nor an experiment", tag)
		}
	}
	slices.Sort(got)
	if want := repo.BaselineExperiments(tc); !slices.Equal(got, want) {
		t.Errorf("the Go command's experiments under %s are %v; BaselineExperiments gives %v", tc, got, want)
	}
}

// TestBaselineExperimentsCoverTheSupportedReleases fails when a release the ledger supports has no
// entry, since every goexperiment tag would then be judged false without an error.
func TestBaselineExperimentsCoverTheSupportedReleases(t *testing.T) {
	for _, release := range ledger.Embedded().SupportedGoReleases {
		if repo.BaselineExperiments("go"+release+".0") == nil {
			t.Errorf("BaselineExperiments has no entry for Go %s, a release the ledger supports", release)
		}
	}
}
