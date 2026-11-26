// Package scaffold holds the starting files of one module and the one call
// that writes them, once each; it reads no file of gofloor and runs nothing.
package scaffold

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// File is one starting file as a line of the output names it: Display is the
// file's slash path from the folder the command ran in, or from the git root
// for a file to add by hand, and Data its bytes.
type File struct {
	Display string
	Data    []byte
}

// Failure is a file that could not be written: its path as File's Display, and
// the system's error's text (G74).
type Failure struct {
	Display, Cause string
}

// Result is what init wrote, skipped, could not write, and the two files to add
// by hand, each in the order of Z3.
type Result struct {
	Wrote, Skipped []File
	Failed         []Failure
	AddByHand      []File
}

// Init writes the starting files of the module at moduleDir and of the
// repository at gitRoot, each only when no file and no link is at its path, and
// never overwrites one; a folder at the path is a file that could not be
// written. moduleDir is the root module's folder, gitRoot the folder GitRoot
// gave or moduleDir when it gave false, and dir the folder the command ran in,
// whose paths Display holds (G72, G73).
func Init(moduleDir, gitRoot, dir string, strict bool) Result {
	var res Result
	moduleFiles := []File{
		{Display: "AGENTS.md", Data: []byte(AgentsMD)},
		{Display: "CLAUDE.md", Data: []byte(ClaudeMD)},
		{Display: ".gitattributes", Data: []byte(GitAttributes)},
	}
	if strict {
		moduleFiles = append(moduleFiles, File{Display: "floor.json", Data: []byte(FloorJSON)})
	}
	for _, f := range moduleFiles {
		path := filepath.Join(moduleDir, f.Display)
		f.Display = displayPath(dir, path)
		writeOnce(&res, path, f)
	}

	rel, err := filepath.Rel(gitRoot, moduleDir)
	modulePath := ""
	if err == nil && rel != "." {
		modulePath = filepath.ToSlash(rel)
	}
	repoFiles := []File{
		{Display: ".github/workflows/floor.yml", Data: Workflow(strict, modulePath)},
		{Display: ".github/dependabot.yml", Data: Dependabot(modulePath)},
	}
	if err != nil {
		cause := "the module's path from the git root cannot be computed: " + err.Error()
		for _, f := range repoFiles {
			res.Failed = append(res.Failed, Failure{Display: f.Display, Cause: cause})
		}
		return res
	}
	for _, f := range repoFiles {
		if modulePath != "" {
			res.AddByHand = append(res.AddByHand, f)
			continue
		}
		path := filepath.Join(gitRoot, filepath.FromSlash(f.Display))
		f.Display = displayPath(dir, path)
		writeOnce(&res, path, f)
	}
	return res
}

// yamlScalar returns s as a YAML double-quoted scalar with a backslash, a
// quote, a line break, a carriage return and a tab escaped (Z20), so that a path
// with any of them stays on one line of the text.
func yamlScalar(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, "\n", `\n`)
	s = strings.ReplaceAll(s, "\r", `\r`)
	s = strings.ReplaceAll(s, "\t", `\t`)
	return `"` + s + `"`
}

// writeOnce creates f at path unless a file or a link is there, and records it
// in res as written, skipped or failed.
func writeOnce(res *Result, path string, f File) {
	if fi, err := os.Lstat(path); err == nil {
		if !fi.IsDir() {
			res.Skipped = append(res.Skipped, f)
			return
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		res.Failed = append(res.Failed, Failure{Display: f.Display, Cause: err.Error()})
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		res.Failed = append(res.Failed, Failure{Display: f.Display, Cause: err.Error()})
		return
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			if fi, lookErr := os.Lstat(path); lookErr == nil && !fi.IsDir() {
				res.Skipped = append(res.Skipped, f)
				return
			}
		}
		res.Failed = append(res.Failed, Failure{Display: f.Display, Cause: err.Error()})
		return
	}
	if _, err := file.Write(f.Data); err != nil {
		_ = file.Close()
		_ = os.Remove(path)
		res.Failed = append(res.Failed, Failure{Display: f.Display, Cause: err.Error()})
		return
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(path)
		res.Failed = append(res.Failed, Failure{Display: f.Display, Cause: err.Error()})
		return
	}
	res.Wrote = append(res.Wrote, f)
}

// displayPath returns path as the output names it: its slash path from dir, or
// path itself when there is no relative one.
func displayPath(dir, path string) string {
	rel, err := filepath.Rel(dir, path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(rel)
}
