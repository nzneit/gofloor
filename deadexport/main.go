// gofloor's analysis program for the check deadexport (6.1): one run judges
// one tag set of one module and prints what is judged, how many roots the
// analysis starts from, and each judged function no root reaches (6.2). It
// writes nothing, has no telemetry, and starts only go/packages' go list.
//
// Every bare section number in this module is one of the deadexport design,
// docs/specs/2026-12-09-dead-exports-design.md.
package main

import (
	"encoding/json"
	"flag"
	"io"
	"os"
)

func main() {
	os.Exit(run("", nil, os.Args[1:], os.Stdout, os.Stderr))
}

// run is the whole program; main calls it with "", nil, the command line and the
// standard streams. It reads -tags, -root, each -api and the patterns (6.2),
// loads them in dir ("" the working folder) with env (nil this process's),
// writes the document to stdout and returns 0; 1 when the packages did not
// load, when generic code has no general instance or a root is generic code (V29), or
// when the document could not be written; 2 for arguments it does not
// accept, an empty -root among them (V15, V26); each with the cause on stderr.
func run(dir string, env []string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("deadexport", flag.ContinueOnError)
	flags.SetOutput(stderr)
	tags := flags.String("tags", "", "the tag set to judge, comma-separated")
	root := flags.String("root", "", "the root module's path, which section 4.1's internal test needs")
	var api []string
	flags.Func("api", "an internal package that another module imports (4.2, item 4); once for each", func(path string) error {
		api = append(api, path)
		return nil
	})
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *root == "" {
		_, _ = io.WriteString(stderr, "deadexport: no root module path (-root)\n")
		return 2
	}
	if flags.NArg() == 0 {
		_, _ = io.WriteString(stderr, "deadexport: no package pattern\n")
		return 2
	}
	a, err := load(dir, env, *tags, *root, api, flags.Args())
	if err != nil {
		_, _ = io.WriteString(stderr, err.Error()+"\n")
		return 1
	}
	d, err := a.document()
	if err == nil {
		err = json.NewEncoder(stdout).Encode(d)
	}
	if err != nil {
		_, _ = io.WriteString(stderr, "deadexport: "+err.Error()+"\n")
		return 1
	}
	return 0
}

// document is the document of 6.2, JSON names judged, roots and findings: each candidate's
// position, the number of distinct roots, and each candidate no root reaches;
// both lists in file, line, column order, and [] rather than null when empty.
type document struct {
	Judged   []position `json:"judged"`
	Roots    int        `json:"roots"`
	Findings []finding  `json:"findings"`
}

// position is where a function's name stands: File absolute, Line and Col from 1, the
// file's own place whatever a //line comment says (V8); JSON file, line, col.
type position struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Col  int    `json:"col"`
}

// finding is a candidate no root reaches: its position, and Name as 5.2 prints it, the
// function's name or Type.Method, without * or type parameters (V14).
type finding struct {
	position

	Name string `json:"name"`
}
