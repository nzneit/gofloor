package main

import (
	"context"
	"errors"
	"go/version"
	"reflect"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/runner"
	"github.com/nzneit/gofloor/internal/tools"
)

// The tries of runAgain for a file that is not ready, and the pause between
// two: another run may still be writing the file.
const (
	againTries = 20
	againPause = 100 * time.Millisecond
)

// releases compares the toolchains of r's modules, but for a module that is
// refused or whose go.mod cannot be read. newer are those of a newer release
// than built, the newest first and each once; several tells whether the modules
// are of more than one release.
func releases(r *repo.Repo, built string, supported []string) (newer []string, several bool) {
	first := ""
	for _, m := range r.Modules {
		if m.GoModErr != nil {
			continue
		}
		toolchain := repo.ChooseToolchain(m.GoMod, supported).Toolchain
		if toolchain == "" {
			continue
		}
		if first == "" {
			first = toolchain
		}
		several = several || version.Lang(toolchain) != version.Lang(first)
		if repo.OlderRelease(built, toolchain) {
			newer = append(newer, toolchain)
		}
	}
	slices.SortFunc(newer, func(a, b string) int { return version.Compare(b, a) })
	return slices.Compact(newer), several
}

// runAgain has toolchain's Go command build this program again and starts the
// file with inv's arguments and environment. none nil means that it ran, and
// code is its exit code; else no second floor started, nothing was written, and
// none says why. A file that is not ready is asked for 20 times, 100 ms apart.
func runAgain(ctx context.Context, inv invocation, toolchain string) (code int, none *runner.NoSecondFloor) {
	if inv.self == nil {
		return 0, noFloor(errors.New("this floor does not know its own package"), false)
	}
	for try := 1; ; try++ {
		code, none = tryAgain(ctx, inv, toolchain)
		if none == nil || !none.Unready || try == againTries {
			return code, none
		}
		inv.sleep(againPause)
	}
}

// tryAgain is one try of runAgain, with its results; inv.self is not nil. It
// starts the file only when the file is whole and its build record names this
// program, of the same module, version, sum and replace, built by a Go of
// toolchain's release or later, so that the second floor has no reason to ask
// for toolchain again. The sum counts because, for a floor that go run or
// go install of <package>@<version> built, it is what keeps a repository from
// putting another program in its place under the same version. On Unix a start
// that succeeds does not return.
func tryAgain(ctx context.Context, inv invocation, toolchain string) (int, *runner.NoSecondFloor) {
	file, err := tools.Go{Dir: inv.dir, Toolchain: toolchain, Env: inv.env, Exec: inv.exec}.ToolFile(ctx, inv.self.Path)
	if err != nil {
		_, unready := errors.AsType[tools.NoPathError](err)
		return 0, noFloor(err, unready)
	}
	info, err := readFloor(file)
	if err != nil {
		return 0, noFloor(err, true)
	}
	if info.Path != inv.self.Path || !reflect.DeepEqual(info.Main, inv.self.Main) {
		return 0, noFloor(errors.New("go tool -n gives another floor: "+floorName(info)+"; this one is "+floorName(inv.self)), false)
	}
	if repo.OlderRelease(info.GoVersion, toolchain) {
		return 0, noFloor(errors.New(file+" was built by "+info.GoVersion), false)
	}
	code, err := inv.start(file, inv.args, inv.env)
	if err != nil {
		return 0, noFloor(err, true)
	}
	return code, nil
}

// noFloor is the runner.NoSecondFloor of cause, one line of Cause for each line
// of its text.
func noFloor(cause error, unready bool) *runner.NoSecondFloor {
	return &runner.NoSecondFloor{Cause: strings.Split(cause.Error(), "\n"), Unready: unready}
}

// floorName names the program that info records: its package and its module's
// version, then " => <path> <version>" for a replace.
func floorName(info *debug.BuildInfo) string {
	name := info.Path + " " + info.Main.Version
	if r := info.Main.Replace; r != nil {
		name += " => " + r.Path + " " + r.Version
	}
	return strings.TrimSpace(name)
}
