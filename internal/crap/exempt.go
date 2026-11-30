package crap

import (
	"slices"

	"github.com/nzneit/gofloor/internal/repo"
)

// Exempt counts the functions at or below each exempt folder, for the listing:
// one entry for each of folders, from the root module's folder, with the units
// of m's Go files that are not test files below it, whatever their bucket; a
// file that does not parse adds nothing. Reads only those files (V13). The
// error names a file that cannot be read.
func Exempt(m *repo.Module, folders []string) (map[string]int, error) {
	counts := make(map[string]int, len(folders))
	for _, folder := range folders {
		counts[folder] = 0
	}
	files, err := readFiles(m, func(fromRoot string) bool {
		return slices.ContainsFunc(folders, func(folder string) bool { return under(fromRoot, folder) })
	})
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		if f.file == nil {
			continue
		}
		units := len(unitsOf(f.fset, f.file))
		for _, folder := range folders {
			if under(f.fromRoot, folder) {
				counts[folder] += units
			}
		}
	}
	return counts, nil
}
