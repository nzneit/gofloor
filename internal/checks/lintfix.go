package checks

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/nzneit/gofloor/internal/tools"
)

// lintFixCommand is golangci-lint's name with the subcommand that formats, as
// the notes and texts of lint's fix write it ("Fixed texts", "fix").
const lintFixCommand = "golangci-lint fmt"

// lintFixBytes is the most that the file arguments of one call may come to,
// with one byte for each separator between two of them (J14).
const lintFixBytes = 30000

// lintFix formats the module's own Go files with golangci-lint fmt, in as many
// calls as keep each call's file arguments at or under lintFixBytes, each file
// named as ".", the host's separator and its path, so that a name that begins
// with "-" is not a flag. A file that is generated or not a regular file is not
// handed to the tool, which would write through a symbolic link, and is counted
// in the note; a hard link is not detected (J29): it is handed to the tool,
// which writes through it. The note also counts the files whose bytes the calls
// changed. A call's standard error holds its warnings, which are shown and do
// not make the fix fail; a call that exited other than 0, or a file that cannot
// be examined or read, is error, and the calls after a failed one are not made.
func lintFix(ctx context.Context, in Input) Result {
	setup, res, ok := lintPrepare(in)
	if !ok {
		return res
	}
	generated := map[string]bool{}
	for _, p := range setup.scan.Generated {
		generated[p] = true
	}
	var files []string
	var before [][]byte
	left := 0
	for _, p := range in.Module.BuildFiles() {
		if generated[p] {
			left++
			continue
		}
		name := filepath.Join(in.Module.Dir, filepath.FromSlash(p))
		info, err := os.Lstat(name)
		if err != nil {
			return lintFixError(err)
		}
		if !info.Mode().IsRegular() {
			left++
			continue
		}
		b, err := os.ReadFile(name)
		if err != nil {
			return lintFixError(err)
		}
		files = append(files, p)
		before = append(before, b)
	}
	var warnings []string
	for _, batch := range lintFixBatches(files) {
		args := append([]string{"fmt", "--config", setup.config}, batch...)
		out, err := in.Tools.Run(ctx, in.Go, setup.tool, args...)
		if err != nil {
			return Result{Outcome: Error, Note: lintNotHad, Text: GoCommandText(strings.Split(err.Error(), "\n"))}
		}
		if out.Code != 0 {
			res := couldNotRun(lintFixCommand, out)
			res.Text = append(res.Text, "The tool is in "+Printable(in.Tools.Folder(in.Go, setup.tool))+"; removing that folder makes the next run build it again.")
			return res
		}
		warnings = append(warnings, tools.Output{Stderr: out.Stderr}.Printed()...)
	}
	changed := 0
	for i, p := range files {
		b, err := os.ReadFile(filepath.Join(in.Module.Dir, filepath.FromSlash(p)))
		if err != nil {
			return lintFixError(err)
		}
		if !bytes.Equal(before[i], b) {
			changed++
		}
	}
	note := "nothing to format"
	if changed != 0 {
		note = fmt.Sprintf("formatted %d %s", changed, plural(changed, "file", "files"))
	}
	switch {
	case left == 1:
		note += "; 1 file left as it is (generated, or not a regular file)"
	case left > 1:
		note += fmt.Sprintf("; %d files left as they are (generated, or not regular files)", left)
	}
	var text []string
	if len(warnings) != 0 {
		text = append(text, "golangci-lint fmt left these warnings:")
		text = append(text, GoCommandText(indented(warnings))...)
	}
	return Result{Outcome: OK, Note: note, Text: text}
}

// lintFixBatches splits files into calls whose file arguments, each written as
// "." with the host's separator and the file's path, with one byte for each
// separator between two of them, come to at most lintFixBytes each, keeping
// their order; every call holds at least one file (J14).
func lintFixBatches(files []string) [][]string {
	var batches [][]string
	var batch []string
	size := 0
	for _, p := range files {
		arg := "." + string(filepath.Separator) + filepath.FromSlash(p)
		if len(batch) != 0 && size+1+len(arg) > lintFixBytes {
			batches = append(batches, batch)
			batch, size = nil, 0
		}
		if len(batch) != 0 {
			size++ // the separator before arg
		}
		batch = append(batch, arg)
		size += len(arg)
	}
	if len(batch) != 0 {
		batches = append(batches, batch)
	}
	return batches
}

// lintFixError is the result of lintFix for a file it could not examine or
// read: error, noted as golangci-lint fmt that could not run, with the
// system's error, which names the module's folder, through Printable.
func lintFixError(err error) Result {
	return Result{Outcome: Error, Note: lintFixCommand + " could not run", Text: []string{Printable(err.Error())}}
}
