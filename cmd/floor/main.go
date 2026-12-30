// The command an adopter pins and runs as `go tool floor` (4.1, 4.2). It has
// three commands, check, fix and init, and writes its output; a temporary folder
// for each module's fetch, removed after it; a temporary folder for each
// measuring run of crap, holding its profile, removed when the check returns;
// and its cache folder: the OSV archive for compromised, the lint configuration
// for lint, and the pinned tools and the analysis program of deadexport, each
// built there when a check first needs it,
// with golangci-lint's own cache beside them; through fix, each module's go.mod
// and go.sum, which tidy's go mod tidy rewrites, and the module's own Go files,
// which lint's golangci-lint fmt formats; through init, the module's starting
// files at its folder and, when the module is at the git root, the two
// repository files there, each only when no file and no link is at its path;
// and, through the Go commands and the tools it runs, Go's own caches and Go's
// telemetry counters under the user's configuration folder (section 8, "Where
// gofloor writes").
package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"time"

	"github.com/nzneit/gofloor/internal/checks"
	"github.com/nzneit/gofloor/internal/ledger"
	"github.com/nzneit/gofloor/internal/report"
)

// The public OSV archive for Go (6.4, Data), which realMain gives every run.
// No test the gate runs gives a run this address: only tests behind a build
// tag do, and they need the network.
const osvAddress = "https://osv-vulnerabilities.storage.googleapis.com/Go/all.zip"

// main runs realMain on the command line after the program's name and on
// standard output, and exits with its code; it holds no other statement (the
// crap design's section 8).
func main() {
	os.Exit(realMain(os.Args[1:], os.Stdout))
}

// realMain is main's whole work, for a test to call: the build's version and
// record, the Go that built it, the folder the command runs in, the user's
// cache folder and the tools' folder, then run with args, the machine's
// environment, stdout, real processes, the public archive and database, the
// real clock, and the real start of a second floor, which on Unix takes this
// process's place and does not return; returns run's exit code, or
// 2 after writing the error, escaped, when the folder it runs in cannot be read
// (P12).
func realMain(args []string, stdout io.Writer) int {
	version := "(devel)"
	self, ok := debug.ReadBuildInfo()
	if ok && self.Main.Version != "" {
		version = self.Main.Version
	}
	dir, err := os.Getwd()
	if err != nil {
		// The error can name a folder, whose name the repository may set
		// (P12); no test can make os.Getwd fail.
		return report.WriteError(stdout, report.Header{Version: version}, checks.Printable(err.Error()))
	}
	cacheDir, cacheDirErr := cacheFolder(os.UserCacheDir())
	toolsDir := ""
	if cacheDirErr == nil {
		toolsDir = toolsFolder(cacheDir)
	}
	return run(context.Background(), invocation{
		args:        args,
		dir:         dir,
		env:         os.Environ(),
		stdout:      stdout,
		ledger:      ledger.Embedded(),
		version:     version,
		cacheDir:    cacheDir,
		cacheDirErr: cacheDirErr,
		archive:     osvAddress,
		now:         time.Now,
		toolsDir:    toolsDir,
		vulnDB:      checks.GoVulnDB,
		dates:       checks.GoListDate,
		builtBy:     runtime.Version(),
		self:        self,
		start:       startFloor,
		sleep:       time.Sleep,
	})
}

// userAgent is the User-Agent of the archive's requests: gofloor/<version>
// (6.4, The requests), and gofloor/devel when the build names no version
// ("" or "(devel)").
func userAgent(version string) string {
	if version == "" || version == "(devel)" {
		return "gofloor/devel"
	}
	return "gofloor/" + version
}

// cacheFolder is gofloor's cache folder, userCache/gofloor, from what
// os.UserCacheDir gave. The error says why there is none: err itself, or
// "<userCache> is not an absolute path", since a relative one would put the
// cache inside the folder the command runs in (K15).
func cacheFolder(userCache string, err error) (string, error) {
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(userCache) {
		return "", errors.New(userCache + " is not an absolute path")
	}
	return filepath.Join(userCache, "gofloor"), nil
}

// toolsFolder is the folder of the pinned tools and of the analysis program of
// deadexport, inside gofloor's cache folder (8, "Where gofloor writes").
func toolsFolder(cache string) string {
	return filepath.Join(cache, "tools")
}
