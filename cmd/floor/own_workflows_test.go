package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/scaffold"
)

// TestInitPinsTheActionsTheOwnWorkflowsRun holds every action of the workflow init writes to the
// commit gofloor's own workflows pin it at, so that what an adopter is given has run on the three
// systems (10): a pin that init writes and no workflow of gofloor runs is a gap in that proof.
func TestInitPinsTheActionsTheOwnWorkflowsRun(t *testing.T) {
	folder := filepath.Join(floortest.ModuleRoot(t), ".github", "workflows")
	entries, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}
	pins := map[string]string{} // an action's name: the line of gofloor's own workflows that pins it
	workflows := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || (!strings.HasSuffix(name, ".yml") && !strings.HasSuffix(name, ".yaml")) {
			continue
		}
		workflows++
		data, err := os.ReadFile(filepath.Join(folder, name))
		if err != nil {
			t.Fatal(err)
		}
		for line := range strings.SplitSeq(string(data), "\n") {
			line = strings.TrimSpace(line)
			action, ok := pinnedAction(line)
			if !ok {
				continue
			}
			if before, there := pins[action]; there && before != line {
				t.Errorf("%s pins %s as %q; a line read before pins it as %q", name, action, line, before)
			}
			pins[action] = line
		}
	}
	if workflows == 0 {
		t.Fatalf("%s holds no workflow", folder)
	}
	used := 0
	for line := range strings.SplitSeq(string(scaffold.Workflow(false, "")), "\n") {
		line = strings.TrimSpace(line)
		action, ok := pinnedAction(line)
		if !ok {
			continue
		}
		used++
		before, there := pins[action]
		switch {
		case !there:
			t.Errorf("init pins %s as %q; no workflow of gofloor uses it", action, line)
		case before != line:
			t.Errorf("init pins %s as %q; gofloor's own workflows pin it as %q", action, line, before)
		}
	}
	if used == 0 {
		t.Fatal("the workflow init writes uses no action")
	}
}

// pinnedAction reports whether line is a step's uses line, "- uses: <action>@<commit>", and
// gives the action's name, the part before the last @.
func pinnedAction(line string) (string, bool) {
	fields := strings.Fields(line)
	if len(fields) < 3 || fields[0] != "-" || fields[1] != "uses:" {
		return "", false
	}
	if at := strings.LastIndex(fields[2], "@"); at >= 0 {
		return fields[2][:at], true
	}
	return fields[2], true
}
