package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/scaffold"
)

// TestTheOwnFilesAreWhatInitWrites holds gofloor's copy of each of the six files that init
// writes with --profile strict byte for byte equal to the text it writes (U9; the own adoption
// design, section 6).
func TestTheOwnFilesAreWhatInitWrites(t *testing.T) {
	for name, want := range map[string]string{
		"AGENTS.md":                   scaffold.AgentsMD,
		"CLAUDE.md":                   scaffold.ClaudeMD,
		".gitattributes":              scaffold.GitAttributes,
		"floor.json":                  scaffold.FloorJSON,
		".github/dependabot.yml":      string(scaffold.Dependabot("")),
		".github/workflows/floor.yml": string(scaffold.Workflow(true, "")),
	} {
		got, err := os.ReadFile(filepath.Join(floortest.ModuleRoot(t), filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("%s does not hold init's text:\n%q\nwant\n%q", name, got, want)
		}
	}
}
