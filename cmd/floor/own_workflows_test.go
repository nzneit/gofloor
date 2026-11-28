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
// that ran on one system only would be given to an adopter unproven on the others. The file is
// read by its lines, and a line written in a way the reader does not read fails the test.
func TestTheActionsInitPinsRunInTheProofs(t *testing.T) {
	path := filepath.Join(floortest.ModuleRoot(t), ".github", "workflows", "proofs.yml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	w := workflow{t, "proofs.yml", structure(string(data))}
	for _, l := range w.lines {
		if l.unreadable() {
			t.Errorf("%s:%d: a line the reader does not read: %s", w.name, l.n, strings.TrimSpace(l.text))
		}
	}
	_, jobs := w.entry(w.lines, "jobs")
	_, job := w.entry(jobs, "proofs")
	if runs, _ := w.entry(job, "runs-on"); runs.value() != "${{ matrix.os }}" {
		t.Errorf("%s:%d: the proofs run on %s, not on the os of their matrix", w.name, runs.n,
			shown(runs.value()))
	}
	w.none(job, "if", "an if gates the proofs")
	_, strategy := w.entry(job, "strategy")
	_, matrix := w.entry(strategy, "matrix")
	w.none(matrix, "exclude", "the matrix of the proofs excludes cells")
	if systems, _ := w.entry(matrix, "os"); systems.value() != threeSystems {
		t.Errorf("%s:%d: the os of the matrix is %s, not exactly %s, the three systems", w.name,
			systems.n, shown(systems.value()), threeSystems)
	}
	_, steps := w.entry(job, "steps")
	if len(entries(steps)) == 0 {
		t.Fatalf("%s: the job proofs has no step", w.name)
	}
	run := map[string]bool{}   // the value of the uses line of each step that no if gates
	gate := map[string]wline{} // the value of a gated step's uses line: the line of its if
	for _, i := range entries(steps) {
		value, condition := "", wline{}
		for _, l := range w.itemKeys(steps, i) {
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
// list, "-" alone or "- " and what an entry may hold. The body of an entry is what belongs to it
// on the lines after it, and a block is a body: the entries of a block are its lines indented as
// its first line.
type workflow struct {
	t     *testing.T
	name  string // the file's name, which each message begins with
	lines []wline
}

// wline is a line of a workflow's text that may hold a key or a list item.
type wline struct {
	n    int    // its number in the file, from 1
	text string // the line, without its line end
}

// structure gives the lines of a workflow's text that may hold a key or a list item: not blank,
// not a comment, and not the content of a block scalar. The content of a block scalar, "|" or
// ">" and the like, stands after its header on lines indented deeper than the key it is the
// value of, as deep as its first line or deeper.
func structure(text string) []wline {
	var lines []wline
	after, content := -1, -1 // after a header: the column of its key; in content: its indentation
	n := 0
	for line := range strings.SplitSeq(text, "\n") {
		n++
		line = strings.TrimSuffix(line, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		l := wline{n, line}
		if content >= 0 {
			if l.depth() >= content {
				continue
			}
			content = -1
		}
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		if after >= 0 {
			if l.depth() <= after {
				after = -1
			} else {
				content, after = l.depth(), -1
				continue
			}
		}
		if _, ok := l.scalar(); ok {
			switch {
			case l.key() != "":
				after = l.column()
			case l.dash():
				after = l.depth()
			case len(lines) > 0:
				after = lines[len(lines)-1].column()
			}
		}
		lines = append(lines, l)
	}
	return lines
}

// depth is the line's indentation, in spaces.
func (l wline) depth() int { return len(l.text) - len(strings.TrimLeft(l.text, " ")) }

// node gives the line without its indentation and without a list dash before what it holds.
func (l wline) node() string { return strings.TrimPrefix(strings.TrimLeft(l.text, " "), "- ") }

// dash reports whether a list dash stands before what the line holds.
func (l wline) dash() bool { return strings.HasPrefix(strings.TrimLeft(l.text, " "), "- ") }

// column is where the first character of what the line holds stands: after the indentation,
// a list dash and the spaces after it.
func (l wline) column() int {
	i := l.depth()
	if i < len(l.text) && l.text[i] == '-' {
		i++
	}
	for i < len(l.text) && l.text[i] == ' ' {
		i++
	}
	return i
}

// field gives the key and the value of the line, "key: value", the key without the quotes around
// it, and "", "" when the line holds no key. A key is followed by a colon and then by a space or
// by the line's end.
func (l wline) field() (key, value string) {
	node := l.node()
	if i := strings.Index(node, ":"); i > 0 && (i+1 == len(node) || node[i+1] == ' ') {
		return unquote(strings.TrimSpace(node[:i])), strings.TrimSpace(node[i+1:])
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

// scalar gives the header of the block scalar the line opens, and false when it opens none:
// "|" or ">" and the like, as the value of the line's key, or alone on the line.
func (l wline) scalar() (string, bool) {
	text := l.node()
	if key, value := l.field(); key != "" {
		text = value
	}
	if strings.HasPrefix(text, "|") || strings.HasPrefix(text, ">") {
		return text, true
	}
	return "", false
}

// unreadable reports whether the line is written in a way the reader does not read, so that the
// test fails on it instead of reading it as something else: an explicit key ("? key", ": value"),
// a node that begins with an anchor, an alias or a tag, a merge key, a block scalar with an
// indentation indicator, or brackets, braces or quotes left open at the line's end.
func (l wline) unreadable() bool {
	text := l.node()
	if text == "" {
		return false
	}
	header, _ := l.scalar()
	switch {
	case strings.ContainsRune("?:&*!", rune(text[0])), l.key() == "<<":
		return true
	case strings.ContainsAny(header[:min(3, len(header))], "0123456789"):
		return true
	}
	return open(text)
}

// open reports whether brackets, braces or quotes are left open at the end of text: a text in
// brackets or in braces that runs past the line's end, or a quoted text that does. A quote opens
// a text at the start, after "[", "{" or ",", or after the colon of a key, not in the middle of
// a plain text; what follows " #" is a comment and is not looked at.
func open(text string) bool {
	depth := 0
	quote := byte(0)
	boundary := true // whether a quoted text may begin where the scan is
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case quote != 0:
			if c == '\\' && quote == '"' {
				i++
			} else if c == quote {
				quote = 0
			}
		case c == ' ':
		case c == '#' && (boundary || text[i-1] == ' '):
			return depth > 0
		case c == '[' || c == '{':
			depth++
			boundary = true
		case c == ']' || c == '}':
			depth--
			boundary = false
		case c == ',' || c == ':' && (i+1 == len(text) || text[i+1] == ' '):
			boundary = true
		case c == '\'' || c == '"':
			if boundary {
				quote = c
			}
			boundary = false
		default:
			boundary = false
		}
	}
	return depth > 0 || quote != 0
}

// entries gives the places, in a block, of the lines that begin an entry of it: those indented as
// its first line that are not the body of the entry before them.
func entries(block []wline) []int {
	var places []int
	for i := 0; i < len(block); i++ {
		if block[i].depth() == block[0].depth() {
			places = append(places, i)
			i += len(body(block, i))
		}
	}
	return places
}

// body gives the lines of the entry at i of a block that are the entry's own: those after it
// that are indented deeper than it, and, for a key with nothing after it on its line, the items
// of a list indented as it.
func body(block []wline, i int) []wline {
	rest := block[i+1:]
	_, value := block[i].field()
	list := !block[i].dash() && block[i].key() != "" && value == ""
	for j, l := range rest {
		if l.depth() > block[i].depth() || (list && l.depth() == block[i].depth() && l.dash()) {
			continue
		}
		return rest[:j]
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
// and, when the item has lines of its own, those at the column of what the item's line holds, or,
// after a dash alone, at the indentation of the first of them. The keys of an item stand in one
// column and what stands under one of them is deeper; a line to the left of that column, where
// valid YAML holds none, fails the test.
func (w workflow) itemKeys(block []wline, i int) []wline {
	w.t.Helper()
	own := body(block, i)
	lines := block[i : i+1 : i+1]
	if len(own) == 0 {
		return lines
	}
	column := own[0].depth()
	if block[i].key() != "" {
		column = block[i].column()
	}
	for _, l := range own {
		switch {
		case l.depth() < column:
			w.t.Errorf("%s:%d: a line the reader does not read: %s", w.name, l.n, strings.TrimSpace(l.text))
		case l.depth() == column:
			lines = append(lines, l)
		}
	}
	return lines
}

// shown gives a value for a message: the value in quotes, or a word in its place when nothing
// stands after the key on its line, since what stands below it is not read.
func shown(value string) string {
	if value == "" {
		return "(nothing after the key on its line: what stands below it is not read)"
	}
	return fmt.Sprintf("%q", value)
}

// unquote gives s without the quotes around it, when a matching pair encloses all of it.
func unquote(s string) string {
	if len(s) >= 2 && (s[0] == '\'' || s[0] == '"') && s[len(s)-1] == s[0] {
		return s[1 : len(s)-1]
	}
	return s
}
