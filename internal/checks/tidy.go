package checks

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nzneit/gofloor/internal/tools"
)

// Tidy is the check that go.mod and go.sum hold exactly what the code needs
// (go mod tidy -diff, 5). FAIL carries the diff; it runs in a module with no
// packages too. Its Fix is go mod tidy.
var Tidy = Check{Name: "tidy", NeedsDependencies: true, Run: tidy, Fix: tidyFix}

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

// tidyFiles are the files go mod tidy writes, in the order the notes of
// tidyFix name them.
var tidyFiles = []string{"go.mod", "go.sum"}

// tidyFix runs go mod tidy in the module and notes which of go.mod and go.sum
// it changed, by their bytes before and after; an absent go.sum is empty. When
// go.mod, or go.sum where it exists, is not a regular file, go mod tidy is not
// run, since it writes through a go.mod that is a symbolic link (J33), and the
// note names the first such file; a hard link is not detected (J29), and go mod
// tidy would write through it. An exit code other than 0 could not run; a
// successful run's standard error is not shown (J15). A file that cannot be
// examined or read before the run is error, with the system's error as Text;
// one that cannot be read after a successful run is error too, with a note that
// says the command ran and may have changed the files.
func tidyFix(ctx context.Context, in Input) Result {
	for _, name := range tidyFiles {
		info, err := os.Lstat(filepath.Join(in.Module.Dir, name))
		switch {
		case name == "go.sum" && errors.Is(err, fs.ErrNotExist):
		case err != nil:
			return tidyFixError(err)
		case !info.Mode().IsRegular():
			return Result{Outcome: OK, Note: name + " left as it is (not a regular file)"}
		}
	}
	before, err := readTidyFiles(in.Module.Dir)
	if err != nil {
		return tidyFixError(err)
	}
	out := in.Go.Plain(ctx, "mod", "tidy")
	if out.Code != 0 {
		return couldNotRun("go mod tidy", out)
	}
	after, err := readTidyFiles(in.Module.Dir)
	if err != nil {
		return tidyFixRanError(err)
	}
	var changed []string
	for i, name := range tidyFiles {
		if !bytes.Equal(before[i], after[i]) {
			changed = append(changed, name)
		}
	}
	if len(changed) == 0 {
		return Result{Outcome: OK, Note: "nothing to change"}
	}
	return Result{Outcome: OK, Note: "changed " + strings.Join(changed, " and ")}
}

// readTidyFiles returns the bytes of the module dir's tidyFiles, in order; an
// absent go.sum gives none.
func readTidyFiles(dir string) ([][]byte, error) {
	data := make([][]byte, len(tidyFiles))
	for i, name := range tidyFiles {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil && (name != "go.sum" || !errors.Is(err, fs.ErrNotExist)) {
			return nil, err
		}
		data[i] = b
	}
	return data, nil
}

// tidyFixError is the result of tidyFix for a file it could not examine or
// read before the run: error, noted as go mod tidy that could not run, with the
// system's error, which names the module's folder, through Printable.
func tidyFixError(err error) Result {
	return Result{Outcome: Error, Note: "go mod tidy could not run", Text: []string{Printable(err.Error())}}
}

// tidyFixRanError is the result of tidyFix for a file it could not read after a
// successful run: error, noted that go mod tidy ran and may have changed the
// files, with the system's error, which names the module's folder, through
// Printable.
func tidyFixRanError(err error) Result {
	return Result{Outcome: Error, Note: "go mod tidy ran, but go.mod or go.sum could not be read afterwards", Text: []string{Printable(err.Error())}}
}
