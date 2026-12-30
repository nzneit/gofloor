package main

import (
	"encoding/hex"
	"fmt"
	"go/version"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
	"github.com/nzneit/gofloor/internal/ledger"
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
		for at, line := range strings.Split(string(data), "\n") {
			if bracesStep(line) {
				t.Errorf("%s:%d: a mapping in braces, and this test reads no step in braces",
					name, at+1)
				continue
			}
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

// proofsFile is the name of the file of the proofs, which the messages of the tests that read it
// begin with.
const proofsFile = "proofs.yml"

// threeSystems is the os of the matrix of the proofs, the three systems the proofs run on, Linux,
// macOS and Windows (9.4), in the order of the alphabet.
var threeSystems = []string{"macos-15", "ubuntu-24.04", "windows-2022"}

// TestTheActionsInitPinsRunInTheProofs holds every action of the workflow init writes to a step
// of the job proofs of the proofs (9.4) that no if gates, in a job that no if gates, that runs on
// the os of its matrix, and whose matrix names the three systems and excludes no cell: an action
// that ran on one system only would be given to an adopter unproven on the others. The file is
// read by a small reader of the YAML it is written in, and a line the reader does not read fails
// the test.
func TestTheActionsInitPinsRunInTheProofs(t *testing.T) {
	path := filepath.Join(floortest.ModuleRoot(t), ".github", "workflows", "proofs.yml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	theActionsInitPinsRunInTheProofs(t, string(data))
}

// theActionsInitPinsRunInTheProofs fails t for each way the text of the proofs fails what the
// test above holds.
func theActionsInitPinsRunInTheProofs(t *testing.T, text string) {
	t.Helper()
	const name = proofsFile
	root, unreadable := readYAML(text)
	if len(unreadable) > 0 {
		for _, u := range unreadable {
			t.Errorf("%s:%s", name, u)
		}
		return
	}
	jobs := one(t, root, "jobs", "the file")
	proofs := one(t, jobs.value, "proofs", "the jobs")
	runs := one(t, proofs.value, "runs-on", "the job proofs")
	if runs.value.word() != "${{ matrix.os }}" {
		t.Errorf("%s:%d: the proofs run on %s, not on the os of their matrix", name, runs.key.line,
			listed(runs))
	}
	for _, gate := range proofs.value.named("if") {
		t.Errorf("%s:%d: an if gates the proofs: %s", name, gate.key.line, written(gate))
	}
	// A job that needs another job and has no if runs only when that job succeeds, and a job with a
	// uses of its own beside its steps is refused by GitHub Actions: neither is the job proofs that
	// the design names (9.4). An empty value is no less a key the design does not give the job.
	for _, other := range proofs.value.named("needs") {
		if isEmpty(other.value) {
			t.Errorf("%s:%d: the job proofs holds the key needs, which the design does not give "+
				"it: %s", name, other.key.line, written(other))
			continue
		}
		t.Errorf("%s:%d: the job proofs needs another job, which may keep it from running: %s", name,
			other.key.line, written(other))
	}
	for _, own := range proofs.value.named("uses") {
		if isEmpty(own.value) {
			t.Errorf("%s:%d: the job proofs holds the key uses, which the design does not give "+
				"it: %s", name, own.key.line, written(own))
			continue
		}
		t.Errorf("%s:%d: the job proofs calls a workflow of its own beside its steps, which GitHub "+
			"Actions refuses: %s", name, own.key.line, written(own))
	}
	strategy := one(t, proofs.value, "strategy", "the job proofs")
	matrix := one(t, strategy.value, "matrix", "the strategy of the proofs")
	// An exclude that is nothing, an empty list, an empty mapping or an empty text excludes no
	// cell, as the parsers of YAML count it; any other one does.
	for _, cells := range matrix.value.named("exclude") {
		if excludes(cells.value) {
			t.Errorf("%s:%d: the matrix of the proofs excludes cells: %s", name, cells.key.line,
				written(cells))
		}
	}
	os := one(t, matrix.value, "os", "the matrix of the proofs")
	if !threeSystemsEach(os.value) {
		t.Errorf("%s:%d: the os of the matrix is %s, not the three systems %s", name, os.key.line,
			listed(os), bracketed(threeSystems))
	}
	// A go of the matrix that is written is a list with at least one item, and no release among
	// them is named: the matrix of the proofs runs the actions on the three systems with the two
	// releases (9.4).
	for _, releases := range matrix.value.named("go") {
		if releases.value != nil && releases.value.kind == aSequence &&
			len(releases.value.items) > 0 {
			continue
		}
		t.Errorf("%s:%d: the go of the matrix is no list with at least one item: %s", name,
			releases.key.line, written(releases))
	}
	steps := one(t, proofs.value, "steps", "the job proofs")
	if steps.value == nil || steps.value.kind != aSequence {
		t.Fatalf("%s:%d: the steps of the proofs are not a list", name, steps.key.line)
	}
	if len(steps.value.items) == 0 {
		t.Fatalf("%s: the job proofs has no step", name)
	}
	// For each way a step writes the uses of an action, the entry of its if when every step that
	// writes it so is gated, and a pair without a key when one is not: a step that no if gates is
	// what the test asks for, whichever of the steps that write the pin it is, and in whichever of
	// its two spellings. A step written as keys is keyed by everything that stands after the
	// colon on the line of the key; a step in braces by the text of its value, since nothing
	// stands after the colon there.
	conditions := map[string]pair{}
	for _, step := range steps.value.items {
		if step == nil || step.kind != aMapping {
			// A step that is not a mapping holds no uses the reader reads; GitHub Actions refuses
			// it, and so does the test.
			at := steps.key.line
			if step != nil {
				at = step.line
			}
			t.Errorf("%s:%d: a step of the proofs is not written as keys, which GitHub Actions refuses",
				name, at)
			continue
		}
		uses, condition := pair{}, pair{}
		for _, p := range step.pairs {
			switch p.key.text {
			case "uses":
				uses = p
			case "if":
				condition = p
			}
		}
		if key := compared(uses); key != "" {
			if before, there := conditions[key]; !there || before.key != nil {
				conditions[key] = condition
			}
		}
	}
	eachInitUse(t, func(action, value string) {
		// The pin as a step writes it, and the pin in braces: a step that no if gates, in either
		// spelling, is what the test asks for.
		gated, there := pair{}, false
		for _, key := range []string{value, "{" + strings.Fields(value)[0]} {
			if condition, found := conditions[key]; found {
				there = true
				if condition.key == nil {
					return
				}
				gated = condition
			}
		}
		if there {
			t.Errorf("%s:%d: an if gates the step of the proofs that runs %s: %s", name, gated.key.line,
				action, written(gated))
			return
		}
		t.Errorf("the proofs do not run the step init writes for %s", action)
	})
}

// readProofs gives the text of the proofs and its root, and fails t on a line the reader does not
// read.
func readProofs(t *testing.T) (text string, root *node) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(floortest.ModuleRoot(t), ".github", "workflows", proofsFile))
	if err != nil {
		t.Fatal(err)
	}
	root, unreadable := readYAML(string(data))
	if len(unreadable) > 0 {
		t.Fatalf("%s: %s", proofsFile, strings.Join(unreadable, "\n"))
	}
	return string(data), root
}

// TestOneJobStandsForTheProofs holds what makes the job proofs-passed safe to require on main
// (9.4): it needs the job proofs, it runs whatever became of that job, since a required job that is
// skipped may not hold a merge back, and its one step fails unless the result is success. It and
// its step hold no other key, the file no defaults, which would reach that step, and the job proofs
// and its steps no continue-on-error: each could let a failure pass.
func TestOneJobStandsForTheProofs(t *testing.T) {
	_, root := readProofs(t)
	jobs := one(t, root, "jobs", "the file").value
	const where = "the job proofs-passed"
	job := one(t, jobs, "proofs-passed", "the jobs").value
	steps := one(t, job, "steps", where)
	if steps.value == nil || len(steps.value.items) != 1 {
		t.Fatalf("%s:%d: %s has not one step: %s", proofsFile, steps.key.line, where, listed(steps))
	}
	step := steps.value.items[0]
	for _, held := range []struct {
		entry pair
		want  string
	}{
		{one(t, job, "needs", where), "proofs"},
		{one(t, job, "if", where), "${{ always() }}"},
		{one(t, one(t, step, "env", "its step").value, "RESULT", "the env of its step"), "${{ needs.proofs.result }}"},
		{one(t, step, "run", "its step"), `echo "The result of the proofs jobs is $RESULT" && test "$RESULT" = success`},
	} {
		if held.entry.value.word() != held.want {
			t.Errorf("%s:%d: %s must hold %s: %s, and holds %s", proofsFile, held.entry.key.line, where,
				held.entry.key.text, held.want, written(held.entry))
		}
	}
	onlyKeys(t, job, where, "needs", "if", "runs-on", "timeout-minutes", "steps")
	onlyKeys(t, step, "the step of the job proofs-passed", "name", "env", "run")
	for _, p := range root.named("defaults") {
		t.Errorf("%s:%d: the file holds defaults, which reach the step of %s and could let a failure pass: "+
			"give them to the job proofs", proofsFile, p.key.line, where)
	}
	proofs := one(t, jobs, "proofs", "the jobs").value
	tolerant := proofs.named("continue-on-error")
	if all := one(t, proofs, "steps", "the job proofs").value; all != nil {
		for _, step := range all.items {
			tolerant = append(tolerant, step.named("continue-on-error")...)
		}
	}
	for _, p := range tolerant {
		t.Errorf("%s:%d: the job proofs holds %s: take it out, since proofs-passed could then pass over a failure",
			proofsFile, p.key.line, written(p))
	}
}

// onlyKeys fails t for each entry of the mapping n whose key is none of allowed; where names n in
// the message.
func onlyKeys(t *testing.T, n *node, where string, allowed ...string) {
	t.Helper()
	for _, key := range keys(n) {
		if !slices.Contains(allowed, key) {
			t.Errorf("%s:%d: %s holds the key %q: take it out, since only %s are known not to let a failure pass",
				proofsFile, n.line, where, key, bracketed(allowed))
		}
	}
}

// TestTheProofsRunTheToolchainsTheTestsName holds the go of the matrix of the proofs to the two
// toolchains that the tests name, to the step that fetches both, and to the releases that the
// ledger supports, and refuses an include, which could add a toolchain beside them.
// TestGoToolFloorRunsAgain proves what go tool -n prints for these two alone, and a release that
// gofloor supports must have passed it (the newer-go design, sections 7 and 12).
func TestTheProofsRunTheToolchainsTheTestsName(t *testing.T) {
	text, root := readProofs(t)
	proofs := one(t, one(t, root, "jobs", "the file").value, "proofs", "the jobs").value
	matrix := one(t, one(t, proofs, "strategy", "the job proofs").value, "matrix", "the strategy of the proofs").value
	for _, cells := range matrix.named("include") {
		if excludes(cells.value) {
			t.Errorf("%s:%d: the matrix of the proofs includes cells beside its lists: %s: name each toolchain "+
				"in its go", proofsFile, cells.key.line, written(cells))
		}
	}
	entry := one(t, matrix, "go", "the matrix of the proofs")
	var toolchains, releases []string
	if entry.value != nil {
		for _, it := range entry.value.items {
			toolchains = append(toolchains, "go"+it.word())
			releases = append(releases, strings.TrimPrefix(version.Lang("go"+it.word()), "go"))
		}
	}
	named := []string{olderToolchain, genericMethodsToolchain}
	slices.Sort(named)
	if !slices.Equal(slices.Sorted(slices.Values(toolchains)), named) {
		t.Errorf("%s:%d: the matrix runs %v, and the tests name %v: change olderToolchain and "+
			"genericMethodsToolchain with the matrix, so that TestGoToolFloorRunsAgain proves its toolchains",
			proofsFile, entry.key.line, toolchains, named)
	}

	const fetch = "Put both toolchains in the module cache"
	fetched := scriptOf(t, text, proofs, fetch)
	for _, toolchain := range toolchains {
		if line := "env GOTOOLCHAIN=" + toolchain + " go version"; !slices.Contains(fetched, line) {
			t.Errorf("%s: the matrix runs %s, and the step %q does not fetch it: give the step the line %q",
				proofsFile, toolchain, fetch, line)
		}
	}

	supported := ledger.Embedded().SupportedGoReleases
	for _, release := range supported {
		if !slices.Contains(releases, release) {
			t.Errorf("the ledger supports Go %s, and %s:%d runs no toolchain of it: add one to the matrix, "+
				"and have TestGoToolFloorRunsAgain prove it", release, proofsFile, entry.key.line)
		}
	}
	for i, release := range releases {
		if !slices.Contains(supported, release) {
			t.Errorf("%s:%d: the matrix runs %s, and the ledger does not support Go %s: add the release to "+
				"supported_go_releases, or take the toolchain out of the matrix", proofsFile, entry.key.line, toolchains[i], release)
		}
	}
}

// scriptOf gives the lines of the step of job that is named name, from its run on, each without the
// spaces at its ends. The reader does not hold the content of a block scalar, so they are read from
// text, the file, up to the step that follows.
func scriptOf(t *testing.T, text string, job *node, name string) []string {
	t.Helper()
	steps := one(t, job, "steps", "the job").value
	if steps != nil {
		for i, step := range steps.items {
			if found := step.named("name"); len(found) != 1 || found[0].value.word() != name {
				continue
			}
			lines := linesOf(text)
			if i+1 < len(steps.items) && steps.items[i+1] != nil {
				lines = lines[:steps.items[i+1].line-1]
			}
			lines = lines[one(t, step, "run", "the step "+name).key.line:]
			for at := range lines {
				lines[at] = strings.TrimSpace(lines[at])
			}
			return lines
		}
	}
	t.Fatalf("%s: no step is named %q", proofsFile, name)
	return nil
}

// compared gives the text the uses entry of a step is compared by: in a mapping in braces, "{"
// and the text of the value; for a key of a block mapping, everything after the colon on the
// line of the key, with each run of spaces made one space and no space at its ends. It gives ""
// when there is nothing to compare: no uses entry, a value that is nothing or a text that runs
// over lines, or, in braces, a value that is no text on one line, since nothing stands after the
// colon there.
func compared(uses pair) string {
	switch {
	case uses.key == nil || uses.key.text != "uses" || uses.value == nil || uses.value.over:
		return ""
	case uses.braces:
		if text := uses.value.word(); text != "" {
			return "{" + text
		}
		return ""
	}
	return fields(uses.rest)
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

// bracesStep reports whether line begins a mapping in braces: "{" as its first character after the
// indentation, or as the first character after the dash of a list item.
func bracesStep(line string) bool {
	body := strings.TrimLeft(line, " ")
	for isDash(body) {
		body = strings.TrimLeft(body[1:], " ")
	}
	return strings.HasPrefix(body, "{")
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

// one gives the one entry of the mapping n whose key is key, and fails t when n is not written as
// keys or holds another number of them; where names n in the message.
func one(t *testing.T, n *node, key, where string) pair {
	t.Helper()
	if n == nil || n.kind != aMapping {
		t.Fatalf("%s: %s is not written as keys, where %q is expected", proofsFile, where, key)
	}
	found := n.named(key)
	if len(found) != 1 {
		t.Fatalf("%s: %d keys named %q in %s, where one is expected", proofsFile, len(found), key, where)
	}
	return found[0]
}

// threeSystemsEach reports whether n is a list of the three systems, each once, in whatever order
// they stand.
func threeSystemsEach(n *node) bool {
	if n == nil || n.kind != aSequence || len(n.items) != len(threeSystems) {
		return false
	}
	var seen []string
	for _, item := range n.items {
		if item.word() == "" {
			return false
		}
		seen = append(seen, item.word())
	}
	slices.Sort(seen)
	return slices.Equal(seen, threeSystems)
}

// fields gives s with each run of spaces as one space and no space at its ends.
func fields(s string) string { return strings.Join(strings.Fields(s), " ") }

// written gives an entry of a mapping for a message: its key, a colon, and what the value is, as
// valued gives it, when the reader holds one.
func written(p pair) string {
	if p.value == nil && p.rest == "" {
		return p.key.text + ":"
	}
	return p.key.text + ": " + valued(p)
}

// valued gives, for a message, the value of an entry: what stands after the colon on the line of
// the key; or, when nothing does, the value as the reader holds it: a text in quotes, an empty one
// as "", a list, a block scalar, or a mapping with its keys; "nothing" when it holds none. A text
// in quotes with an escape says so, since the reader does not decode it.
func valued(p pair) string {
	v := p.value
	switch {
	case p.rest != "" && v != nil && v.escaped:
		return p.rest + " (a text in quotes with an escape, which the reader does not decode)"
	case p.rest != "":
		return p.rest
	case v != nil && v.escaped:
		return "a text in quotes with an escape, which the reader does not decode"
	case v != nil && v.quoted:
		return fmt.Sprintf("%q", v.text)
	case v != nil && v.kind == aScalar && v.text != "":
		return fmt.Sprintf("%q", v.text)
	}
	return item(v)
}

// keys gives the texts of the keys of the mapping n for a message, and "nothing" for a key that
// is nothing.
func keys(n *node) []string {
	var texts []string
	for _, p := range n.pairs {
		if p.key == nil {
			texts = append(texts, "nothing")
			continue
		}
		texts = append(texts, p.key.text)
	}
	return texts
}

// listed gives the value of an entry for a message: a list as its items in brackets, each as item
// gives it; anything else as valued gives it.
func listed(p pair) string {
	if p.value == nil || p.value.kind != aSequence {
		return valued(p)
	}
	return bracketed(items(p.value))
}

// items gives the items of the list n for a message, each as item gives it.
func items(n *node) []string {
	var texts []string
	for _, it := range n.items {
		texts = append(texts, item(it))
	}
	return texts
}

// item gives the node n as the reader holds it, for a message: "nothing" for a node that is
// nothing (a null or a dash alone), a text in quotes with an escape named so, a text in quotes as
// written, a list, a mapping with its keys, a block scalar, or a text as it stands on its line.
func item(n *node) string {
	switch {
	case n == nil:
		return "nothing"
	case n.escaped:
		return "a text in quotes with an escape, which the reader does not decode"
	case n.quoted:
		return fmt.Sprintf("%q", n.text)
	case n.kind == aSequence:
		return "a list " + bracketed(items(n))
	case n.kind == aMapping:
		return "a mapping with the keys " + bracketed(keys(n))
	case n.block && n.empty:
		return "a block scalar with no content"
	case n.block:
		return "a block scalar"
	}
	if n.text != "" {
		return n.text
	}
	return "nothing"
}

// excludes reports whether the value of an exclude holds anything, as the parsers of YAML read
// it: an item of a list, an entry of a mapping, a block scalar whose content is not empty, or a
// text that is not empty. A kept block scalar whose header is the end of the file holds no
// content, the line break that ends a file being no line. A text in quotes with an escape counts
// as one, since the reader does not decode it.
func excludes(n *node) bool {
	switch {
	case n == nil:
		return false
	case n.kind == aSequence:
		return len(n.items) > 0
	case n.kind == aMapping:
		return len(n.pairs) > 0
	case n.block:
		return !n.empty
	}
	return n.escaped || n.over || n.word() != ""
}

// isEmpty reports whether n holds nothing, as the parsers of YAML read it: no node, an empty list
// or mapping, a block scalar with no content, or a text with no characters. A text in quotes with
// an escape is not empty, since the reader does not decode it.
func isEmpty(n *node) bool {
	switch {
	case n == nil:
		return true
	case n.kind == aSequence:
		return len(n.items) == 0
	case n.kind == aMapping:
		return len(n.pairs) == 0
	case n.block:
		return n.empty
	case n.escaped:
		return false
	}
	return n.text == ""
}

// bracketed gives the texts in brackets, one after the other with a comma and a space.
func bracketed(texts []string) string { return "[" + strings.Join(texts, ", ") + "]" }
