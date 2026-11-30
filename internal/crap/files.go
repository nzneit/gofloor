package crap

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nzneit/gofloor/internal/repo"
)

// moduleFile is one Go file of a module as read: its slash path from the
// module's folder, from the root module's folder, and its absolute path; its
// syntax tree with comments, or nil with the error when it does not parse.
type moduleFile struct {
	path, fromRoot, abs string
	fset                *token.FileSet
	file                *ast.File
	parseErr            error
}

// readFiles reads and parses each of m's BuildFiles that is not a test file
// and whose path from the root module's folder keep accepts, in BuildFiles
// order. The error names a file that cannot be read; one that does not parse is
// kept with its parseErr. Its read of a file repeats readBuildFile of
// internal/suppress: a change to one must be made to the other. readGoFiles of
// internal/repo is a third guard of the same kind.
func readFiles(m *repo.Module, keep func(fromRoot string) bool) ([]moduleFile, error) {
	fset := token.NewFileSet()
	var files []moduleFile
	for _, p := range m.BuildFiles() {
		fromRoot := path.Join(m.Path, p)
		if strings.HasSuffix(p, "_test.go") || !keep(fromRoot) {
			continue
		}
		abs := filepath.Join(m.Dir, filepath.FromSlash(p))
		// Lstat asks what the entry itself is before the file is opened: a
		// named pipe or any other kind is not read, since reading one might
		// never return. A symbolic link is followed, as the Go command may
		// build the regular file it names.
		info, err := os.Lstat(abs)
		if err != nil {
			return nil, err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			if target, err := os.Stat(abs); err == nil {
				info = target
			} else {
				// A link whose target cannot be examined is not judged for
				// its kind: the read below gives the system's own error.
				info = nil
			}
		}
		if info != nil && !info.Mode().IsRegular() {
			return nil, fmt.Errorf("%s: not a regular file", abs)
		}
		content, err := os.ReadFile(abs)
		if err != nil {
			return nil, err
		}
		f := moduleFile{path: p, fromRoot: fromRoot, abs: abs, fset: fset}
		if tree, err := parser.ParseFile(fset, abs, content, parser.ParseComments); err != nil {
			f.parseErr = err
		} else {
			f.file = tree
		}
		files = append(files, f)
	}
	return files, nil
}

// under reports whether the file at the slash path fromRoot lies below folder
// at some depth, compared by whole path elements with exact case (5.4).
func under(fromRoot, folder string) bool {
	return strings.HasPrefix(fromRoot, folder+"/")
}

// underAny reports whether the file at the slash path fromRoot lies below any
// of folders. Exempt's listing and Judge's count of exempt units both ask it,
// so that the count the listing gives a folder and the line's count agree.
func underAny(fromRoot string, folders []string) bool {
	return slices.ContainsFunc(folders, func(folder string) bool { return under(fromRoot, folder) })
}

// directiveFiles gives the base names the //line and /*line directives of f,
// a file in the folder dir, give, each once: the base name of the directive's
// name cleaned and, when relative, joined to dir (directiveBase), since the Go
// command names a function's blocks in a profile by that base name (trial 17).
// f holds a directive when the list is not empty (4.5). A comment with a
// directive's prefix and no colon, which Go ignores, gives ".": f holds a
// directive, and the comment names no other file.
func directiveFiles(f *ast.File, dir string) []string {
	var names []string
	for _, g := range f.Comments {
		for _, c := range g.List {
			// In any column, as suppress reads a directive (V33).
			name, ok := strings.CutPrefix(c.Text, "//line ")
			if !ok {
				name, ok = strings.CutPrefix(c.Text, "/*line ")
				name = strings.TrimSuffix(name, "*/")
			}
			if !ok {
				continue
			}
			// name:line or name:line:col; the name itself may hold a colon.
			// With no colon Go ignores the comment: the name is empty, and
			// its base "." is the folder, which is no file.
			name = name[:max(strings.LastIndexByte(name, ':'), 0)]
			if i := strings.LastIndexByte(name, ':'); i >= 0 && digits(name[i+1:]) {
				name = name[:i]
			}
			if base := directiveBase(name, dir); !slices.Contains(names, base) {
				names = append(names, base)
			}
		}
	}
	return names
}

// directiveBase gives the base name that a directive naming name, in a file of
// the folder dir, gives: for a name that is not empty, as the host's Go
// derives it, since go/scanner cleans the name and joins a relative one to
// dir, and cmd/cover names a function's blocks in the profile by the base name
// of that path, so any other reading could leave judged a file whose blocks a
// directive took. An empty name gives ".", the folder, which is no file, while
// Go gives a directive with an empty name and a column the file name in effect
// before it, which is the file's own or another directive's.
func directiveBase(name, dir string) string {
	if name == "" {
		return "."
	}
	n := filepath.Clean(name)
	if !filepath.IsAbs(n) {
		n = filepath.Join(dir, n)
	}
	return filepath.Base(n)
}

// positionFiles gives the files, by base name and each once, that Go lays f's
// units on, other than f itself: for each unit, the base name of the file of
// its func keyword's position as go/scanner adjusted it for every line
// directive it honours, since cmd/cover names the blocks of each function it
// instruments in the profile by that base name. Go reads a directive from the
// file's bytes, carriage returns and all, while go/scanner strips carriage
// returns from the text of a comment, so this reads the name Go took rather
// than the comment.
func positionFiles(f moduleFile, units []unit) []string {
	own := filepath.Base(f.abs)
	tf := f.fset.File(f.file.FileStart)
	var names []string
	for _, u := range units {
		p := tf.LineStart(u.from.line) + token.Pos(u.from.col-1)
		if base := filepath.Base(tf.Position(p).Filename); base != own && !slices.Contains(names, base) {
			names = append(names, base)
		}
	}
	return names
}
