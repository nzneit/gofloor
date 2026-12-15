// Package programs holds the source of the programs gofloor builds from its
// own module rather than pins, as data: one today, the analysis program of the
// check deadexport, a copy of the nested module deadexport/ that a test holds
// equal to it (D11). The Go command builds nothing under testdata, so
// gofloor's module stays on the standard library (6.1). Every bare section
// number in this package is one of the deadexport design,
// docs/specs/2026-12-09-dead-exports-design.md.
package programs

import (
	"embed"
	"errors"
	"io/fs"
	"strconv"

	"github.com/nzneit/gofloor/internal/repo"
	"github.com/nzneit/gofloor/internal/tools"
)

// deadexport is the copy of the nested module deadexport/, with its go.mod and
// go.sum named go.mod.txt and go.sum.txt (V2).
//
//go:embed testdata/deadexport
var deadexport embed.FS

// DeadExport returns the analysis program as tools builds it: Name
// "deadexport", Toolchain the go line of its go.mod.txt as a toolchain
// ("go1.26.0"), Source the copy's files. Panics when that go line does not
// read, which a test rules out.
func DeadExport() tools.Embedded {
	src, toolchain, err := source()
	if err != nil {
		panic("programs: testdata/deadexport/go.mod.txt has no go line that reads: " + err.Error())
	}
	return tools.Embedded{Name: "deadexport", Toolchain: toolchain, Source: src}
}

// source gives the copy's files and the toolchain its go.mod.txt's go line
// names; the error says why that line could not be read.
func source() (fs.FS, string, error) {
	src, err := fs.Sub(deadexport, "testdata/deadexport")
	if err != nil {
		return nil, "", err
	}
	data, err := fs.ReadFile(src, "go.mod.txt")
	if err != nil {
		return nil, "", err
	}
	gm, err := repo.ParseGoMod(data)
	if err != nil {
		return nil, "", err
	}
	toolchain, ok := repo.ToolchainOf(gm.Go)
	if !ok {
		return nil, "", errors.New("the go line is " + strconv.Quote(gm.Go))
	}
	return src, toolchain, nil
}
