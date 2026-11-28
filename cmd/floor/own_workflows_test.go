package main

import (
	"encoding/hex"
	"fmt"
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

// threeSystems is the line of the matrix of the proofs that names the three systems the proofs
// run on, Linux, macOS and Windows (9.4): the os of the matrix, as the file writes it.
const threeSystems = "[ubuntu-24.04, macos-15, windows-2022]"

// TestTheActionsInitPinsRunInTheProofs holds every action of the workflow init writes to a step
// of the job proofs of the proofs (9.4) that no if gates, in a job that no if gates, that runs on
// the os of its matrix, and whose matrix names the three systems and excludes no cell: an action
// that ran on one system only would be given to an adopter unproven on the others.
func TestTheActionsInitPinsRunInTheProofs(t *testing.T) {
	path := filepath.Join(floortest.ModuleRoot(t), ".github", "workflows", "proofs.yml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	w := workflow{t, "proofs.yml", structure(string(data))}
	// The content of a block scalar is followed while it is indented deeper than its key; with an
	// explicit indentation indicator it may stand shallower, where it would be read as keys.
	for _, l := range w.lines {
		if l.numbered() {
			t.Errorf("%s:%d: a block scalar with an indentation indicator is not read: %s", w.name, l.n,
				strings.TrimSpace(l.text))
		}
	}
	_, jobs := w.entry(w.lines, "jobs")
	_, job := w.entry(jobs, "proofs")
	if runs, _ := w.entry(job, "runs-on"); runs.value() != "${{ matrix.os }}" {
		t.Errorf("%s:%d: the proofs run on %q, not on the os of their matrix", w.name, runs.n,
			runs.value())
	}
	w.none(job, "if", "an if gates the proofs")
	_, strategy := w.entry(job, "strategy")
	_, matrix := w.entry(strategy, "matrix")
	w.none(matrix, "exclude", "the matrix of the proofs excludes cells")
	if systems, _ := w.entry(matrix, "os"); systems.value() != threeSystems {
		t.Errorf("%s:%d: the os of the matrix is %q, not %s, the three systems", w.name, systems.n,
			systems.value(), threeSystems)
	}
	_, steps := w.entry(job, "steps")
	run := map[string]bool{}   // the value of the uses line of each step that no if gates
	gate := map[string]wline{} // the value of a gated step's uses line: the line of its if
	for _, i := range entries(steps) {
		value, condition := "", wline{}
		for _, l := range itemKeys(steps, i) {
			switch key, v := l.field(); key {
			case "uses":
				value = strings.Join(strings.Fields(v), " ")
			case "if":
				condition = l
			}
		}
		if value == "" {
			continue
		}
		if condition.text == "" {
			run[value] = true
		} else if _, there := gate[value]; !there {
			gate[value] = condition
		}
	}
	if len(run) == 0 {
		t.Fatal("no step of the proofs that no if gates uses an action")
	}
	eachInitUse(t, func(action, value string) {
		l, gated := gate[value]
		if run[value] {
			return
		}
		if gated {
			t.Errorf("%s:%d: an if gates the step of the proofs that runs %s: %s", w.name, l.n, action,
				strings.TrimSpace(l.text))
			return
		}
		t.Errorf("the proofs do not run the step init writes for %s", action)
	})
}

// eachInitUse calls do with the action's name and the value of each uses line of the workflow
// init writes whose value pins an action at a commit, and fails the test when the workflow uses
// no action. A value that does not pin so fails the test in pinnedAction, which names where it
// stands.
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

// workflow is one of gofloor's workflow files as the second test reads it: by its lines and not
// parsed, since gofloor has no YAML parser. An entry is a line "key: value", or an item of a
// list, "- key: value" or "-" alone. The body of an entry is the lines after it that are indented
// deeper than it, and a block is a body: the entries of a block are its lines indented as its
// first line.
type workflow struct {
	t     *testing.T
	name  string // the file's name, which each message begins with
	lines []wline
}

// wline is a line of a workflow's text that holds a key or a list item.
type wline struct {
	n    int    // its number in the file, from 1
	text string // the line, without its line end
}

// structure gives the lines of a workflow's text that hold a key or a list item: not blank, not a
// comment, and not the content of a block scalar, which is every line after one such as "run: |"
// that is indented deeper than it.
func structure(text string) []wline {
	var lines []wline
	scalar := -1 // the indentation of the line that opens a block scalar, or -1
	n := 0
	for line := range strings.SplitSeq(text, "\n") {
		n++
		line = strings.TrimSuffix(line, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		depth := len(line) - len(strings.TrimLeft(line, " "))
		if scalar >= 0 {
			if depth > scalar {
				continue
			}
			scalar = -1
		}
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		l := wline{n, line}
		if l.opensScalar() {
			scalar = depth
		}
		lines = append(lines, l)
	}
	return lines
}

// depth is the line's indentation, in spaces.
func (l wline) depth() int { return len(l.text) - len(strings.TrimLeft(l.text, " ")) }

// field gives the key and the value of the line, "key: value" with or without a list dash before
// the key, the key without the quotes around it, and "", "" when the line holds neither. A key is
// followed by a colon and then by a space or by the line's end.
func (l wline) field() (key, value string) {
	text := strings.TrimPrefix(strings.TrimLeft(l.text, " "), "- ")
	if i := strings.Index(text, ":"); i > 0 && (i+1 == len(text) || text[i+1] == ' ') {
		return unquote(strings.TrimSpace(text[:i])), strings.TrimSpace(text[i+1:])
	}
	return "", ""
}

// key gives the line's key, and "" when the line has none.
func (l wline) key() string {
	key, _ := l.field()
	return key
}

// value gives the line's value, and "" when the line has none.
func (l wline) value() string {
	_, value := l.field()
	return value
}

// opensScalar reports whether the line's value opens a block scalar, "|" or ">" and the like,
// whose content stands on the lines after it.
func (l wline) opensScalar() bool {
	value := l.value()
	return strings.HasPrefix(value, "|") || strings.HasPrefix(value, ">")
}

// numbered reports whether the line opens a block scalar with an explicit indentation
// indicator, a digit in "|2" and the like.
func (l wline) numbered() bool {
	if !l.opensScalar() {
		return false
	}
	header := l.value()
	return strings.ContainsAny(header[:min(3, len(header))], "0123456789")
}

// entries gives the places, in a block, of the lines that begin an entry of it.
func entries(block []wline) []int {
	var places []int
	for i, l := range block {
		if l.depth() == block[0].depth() {
			places = append(places, i)
		}
	}
	return places
}

// body gives the lines of the entry at i of a block that are the entry's own: those after it
// that are indented deeper than it.
func body(block []wline, i int) []wline {
	rest := block[i+1:]
	for j, l := range rest {
		if l.depth() <= block[i].depth() {
			return rest[:j]
		}
	}
	return rest
}

// entry gives the one entry of the block named key and the lines of its body, and fails the test
// when the block does not hold exactly one entry of that name.
func (w workflow) entry(block []wline, key string) (wline, []wline) {
	w.t.Helper()
	place, count := -1, 0
	for _, i := range entries(block) {
		if block[i].key() == key {
			place, count = i, count+1
		}
	}
	if count != 1 {
		at := "an empty block"
		if len(block) > 0 {
			at = fmt.Sprintf("the block of line %d", block[0].n)
		}
		w.t.Fatalf("%s: %d entries named %q in %s, where one is expected", w.name, count, key, at)
	}
	return block[place], body(block, place)
}

// none fails the test, naming the line and what it breaks, for every entry of the block named key.
func (w workflow) none(block []wline, key, what string) {
	w.t.Helper()
	for _, i := range entries(block) {
		if block[i].key() == key {
			w.t.Errorf("%s:%d: %s: %s", w.name, block[i].n, what, strings.TrimSpace(block[i].text))
		}
	}
}

// itemKeys gives the lines that hold the keys of the item at i of a list: the item's own line
// and, when the item has lines of its own, those indented as the first of them.
func itemKeys(block []wline, i int) []wline {
	own := body(block, i)
	lines := block[i : i+1 : i+1]
	for _, l := range own {
		if l.depth() == own[0].depth() {
			lines = append(lines, l)
		}
	}
	return lines
}

// unquote gives s without the quotes around it, when a matching pair encloses all of it.
func unquote(s string) string {
	if len(s) >= 2 && (s[0] == '\'' || s[0] == '"') && s[len(s)-1] == s[0] {
		return s[1 : len(s)-1]
	}
	return s
}
