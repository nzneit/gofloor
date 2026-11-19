// The command an adopter pins and runs as `go tool floor` (4.1, 4.2). In plan
// 1 it has one command, check, and writes only its output.
package main

import (
	"context"
	"os"
	"runtime/debug"

	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/report"
)

func main() {
	version := "(devel)"
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		version = info.Main.Version
	}
	dir, err := os.Getwd()
	if err != nil {
		os.Exit(report.WriteError(os.Stdout, report.Header{Version: version}, err.Error()))
	}
	os.Exit(run(context.Background(), invocation{
		args:    os.Args[1:],
		dir:     dir,
		env:     os.Environ(),
		stdout:  os.Stdout,
		ledger:  ledger.Embedded(),
		version: version,
	}))
}
