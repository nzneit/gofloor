package main

import (
	"context"
	"os"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/tools"
)

// TestMain runs the tests through floortest.RunTests, which removes the
// pinned tools' folder at the end.
func TestMain(m *testing.M) {
	os.Exit(floortest.RunTests(m))
}

// builtTools gives the folder of the pinned tools for the toolchain under test, built once.
func builtTools(t *testing.T) string {
	t.Helper()
	return floortest.Tools(t, func(dir string, env []string) error {
		for _, tool := range ledger.Embedded().Tools {
			g := tools.Go{Dir: dir, Toolchain: floortest.Toolchain(t), Env: env}
			if _, err := tools.Build(context.Background(), g, dir, tool); err != nil {
				return err
			}
		}
		return nil
	})
}
