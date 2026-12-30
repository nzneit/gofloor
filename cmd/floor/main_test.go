package main

import (
	"context"
	"os"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/programs"
	"github.com/nzneit/gofloor/internal/tools"
)

// TestMain runs the tests through floortest.RunTests, which removes the
// pinned tools' folder at the end; in a process that TestStartFloor started,
// it is that floor and runs no test.
func TestMain(m *testing.M) {
	beTheFloorOfStartTest()
	os.Exit(floortest.RunTests(m))
}

// builtTools gives the folder of the pinned tools and of the analysis program, built once for
// the test process under the toolchain under test (V22).
func builtTools(t *testing.T) string {
	t.Helper()
	return floortest.Tools(t, func(dir string, env []string) error {
		g := tools.Go{Dir: dir, Toolchain: floortest.Toolchain(t), Env: env}
		for _, tool := range ledger.Embedded().Tools {
			if _, err := tools.Build(context.Background(), g, dir, tool); err != nil {
				return err
			}
		}
		_, err := tools.Pinned{Dir: dir}.BuildEmbedded(context.Background(), g, programs.DeadExport())
		return err
	})
}
