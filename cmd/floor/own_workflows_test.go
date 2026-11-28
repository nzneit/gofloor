package main

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/scaffold"
)

// TestInitPinsTheActionsTheOwnWorkflowsRun holds every action of the workflow init writes to the
// commit gofloor's own workflows pin it at, and to a commit (10): a pin that init writes and no
// workflow of gofloor runs is a gap in the proof gofloor's own runs give.
func TestInitPinsTheActionsTheOwnWorkflowsRun(t *testing.T) {
	folder := filepath.Join(floortest.ModuleRoot(t), ".github", "workflows")
	entries, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}
	pins := map[string]string{} // an action's name: the value that pins it in gofloor's workflows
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
			value, ok := usesValue(line)
			if !ok {
				continue
			}
			action := pinnedAction(t, name, value)
			if action == "" {
				continue
			}
			if before, there := pins[action]; there && before != value {
				t.Errorf("%s pins %s as %q; a line read before pins it as %q", name, action, value, before)
			}
			pins[action] = value
		}
	}
	if workflows == 0 {
		t.Fatalf("%s holds no workflow", folder)
	}
	eachInitUse(t, func(action, value string) {
		before, there := pins[action]
		switch {
		case !there:
			t.Errorf("init pins %s as %q; no workflow of gofloor uses it", action, value)
		case before != value:
			t.Errorf("init pins %s as %q; gofloor's own workflows pin it as %q", action, value, before)
		}
	})
}

// TestTheActionsInitPinsRunInTheProofs holds every action of the workflow init writes to a step
// of the proofs, which run on Linux, macOS and Windows with the two releases (9.4): an action
// that ran on one system only would be given to an adopter unproven on the others.
func TestTheActionsInitPinsRunInTheProofs(t *testing.T) {
	path := filepath.Join(floortest.ModuleRoot(t), ".github", "workflows", "proofs.yml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, system := range []string{"ubuntu-24.04", "macos-15", "windows-2022"} {
		if !strings.Contains(text, system) {
			t.Errorf("the proofs do not name the runner %s", system)
		}
	}
	run := map[string]bool{} // the value of each uses line of the proofs
	for line := range strings.SplitSeq(text, "\n") {
		if value, ok := usesValue(line); ok {
			run[value] = true
		}
	}
	if len(run) == 0 {
		t.Fatal("the proofs use no action")
	}
	eachInitUse(t, func(action, value string) {
		if !run[value] {
			t.Errorf("the proofs do not run the step init writes for %s", action)
		}
	})
}

// eachInitUse calls do with the action's name and the value of every uses line of the workflow
// init writes, and fails the test when the workflow uses no action.
func eachInitUse(t *testing.T, do func(action, value string)) {
	t.Helper()
	used := 0
	for line := range strings.SplitSeq(string(scaffold.Workflow(false, "")), "\n") {
		value, ok := usesValue(line)
		if !ok {
			continue
		}
		used++
		if action := pinnedAction(t, "init", value); action != "" {
			do(action, value)
		}
	}
	if used == 0 {
		t.Fatal("the workflow init writes uses no action")
	}
}

// usesValue reports whether line is a step's uses line, "uses: <value>" with or without a list
// dash before "uses:", and gives the value.
func usesValue(line string) (string, bool) {
	fields := strings.Fields(strings.TrimSpace(line))
	if len(fields) > 0 && fields[0] == "-" {
		fields = fields[1:]
	}
	if len(fields) < 2 || fields[0] != "uses:" {
		return "", false
	}
	return strings.Join(fields[1:], " "), true
}

// pinnedAction gives the name of the action that a uses value pins, and fails the test, naming
// where the value stands, when the value is not "<action>@<commit>", a commit being forty
// hexadecimal digits, followed by nothing or by a comment that begins with "#".
func pinnedAction(t *testing.T, where, value string) string {
	t.Helper()
	fields := strings.Fields(value)
	if len(fields) > 1 && !strings.HasPrefix(fields[1], "#") {
		t.Errorf("%s pins %q, which is more than an action at a commit and a comment", where, value)
		return ""
	}
	at := strings.LastIndex(fields[0], "@")
	if at <= 0 {
		t.Errorf("%s pins %q, which is not an action at a commit", where, value)
		return ""
	}
	action, commit := fields[0][:at], fields[0][at+1:]
	if _, err := hex.DecodeString(commit); len(commit) != 40 || err != nil {
		t.Errorf("%s pins %s at %q, which is not a commit", where, action, commit)
		return ""
	}
	return action
}
