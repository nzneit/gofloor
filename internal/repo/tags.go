package repo

import (
	"bytes"
	"fmt"
	"go/build"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// TagPlan is the tag sets DiscoverTags finds for a module. Sets: those under
// which some file compiles for Target, the empty set first when it is one, then
// by size and sorted order; none means no packages (M6). Uncompiled: the files
// no set compiles. TestTags: sorted, the tags of the smallest set of some
// _test.go file's build line, so a tag a test file only negates is not one (5,
// rule 4). Compiles: for each of BuildFiles that some set compiles for Target,
// the indexes in Sets of the sets that compile it, in order; a file Go cannot
// judge compiles under the empty set alone (M7). A file absent from Compiles is
// compiled by no set, and lint treats that as every set (W13, J10). Nil with no
// Sets.
type TagPlan struct {
	Sets       [][]string
	Uncompiled int
	TestTags   []string
	Compiles   map[string][]int
}

// HostPlan is what the test runs on a host reach, judged from the files before
// any command: the first run with its own settings, the plain form (this host's
// platform, cgo off, no tags) for the second, and the test files that no run
// here compiles (M3; rules 6 and 13). Lists hold the sorted slash paths of
// package folders.
type HostPlan struct {
	// Packages is the number of folders with a file that the first run compiles.
	Packages int
	// Left is the folders with a file that compiles for Target and none that the
	// first run or the plain form compiles: the packages of the host gap.
	Left []string
	// Plain is the folders the second run tests: those with a test file that the
	// plain form compiles and a file that it compiles and the first run leaves
	// out. With Packages 0, every folder with a file the plain form compiles.
	Plain []string
	// LeftFiles is the number of test files that do not build for this host: on a
	// host that is not Target, compiled for Target, compiled neither by the first
	// run nor by the plain form nor by the full settings, outside Left's folders.
	LeftFiles int
	// RaceOrCgoFiles is the number of test files that neither the first run nor
	// the plain form compiles and the full settings do: this host's platform,
	// cgo on, and the tag race where the platform has a race detector.
	RaceOrCgoFiles int
}

// knownOS and knownArch are the systems and architectures Go knows, copied
// from go1.27.3 src/internal/syslist/syslist.go.
var (
	knownOS = setOf("aix", "android", "darwin", "dragonfly", "freebsd", "hurd", "illumos", "ios", "js",
		"linux", "nacl", "netbsd", "openbsd", "plan9", "solaris", "wasip1", "windows", "zos")
	knownArch = setOf("386", "amd64", "amd64p32", "arm", "armbe", "arm64", "arm64be", "loong64", "mips",
		"mipsle", "mips64", "mips64le", "mips64p32", "mips64p32le", "ppc", "ppc64", "ppc64le", "riscv",
		"riscv64", "s390", "s390x", "sparc", "sparc64", "wasm")
)

// setOf returns names as a set.
func setOf(names ...string) map[string]bool {
	s := make(map[string]bool, len(names))
	for _, n := range names {
		s[n] = true
	}
	return s
}

// maxTagsInALine is the most discovered tags one build line may name: 40 ms
// for a line of 16 under both toolchains, and the time doubles with every tag.
const maxTagsInALine = 16

// tooManyTagsInLine returns the error of a build line in the file at path that
// names n discovered tags, more than maxTagsInALine allows.
func tooManyTagsInLine(path string, n int) error {
	return fmt.Errorf("%s: the build line names %d tags, more than the %d gofloor discovers in one line", path, n, maxTagsInALine)
}

// DiscoverTags returns the tag sets of 5, rule 3 for m. The error is the one
// the cap of 5, rule 3 makes, and the returned plan is zero: a build line that
// the target allows by the file's name names more than maxTagsInALine
// discovered tags. A file that cannot be read or whose constraint cannot be
// parsed is taken to compile with no tags and is not counted, so that build
// runs and the Go command reports it (M7). An entry that is not a regular file
// is taken to compile with no tags too, so that build runs; it is not read (7,
// rule 7).
func DiscoverTags(m *Module, toolchain string) (TagPlan, error) {
	files := readGoFiles(m)
	j := newJudge(toolchain)
	discovered := discoveredTags(files, j)
	candidates, err := candidateSets(files, discovered, j)
	if err != nil {
		return TagPlan{}, err
	}
	testTags, err := testTagsOf(files, discovered, j)
	if err != nil {
		return TagPlan{}, err
	}
	sets, compiled := compiledSets(files, candidates, j)
	plan := TagPlan{Sets: sets, TestTags: testTags}
	plan.Compiles = compilesOf(sets, files, j)
	for _, c := range compiled {
		if !c {
			plan.Uncompiled++
		}
	}
	return plan, nil
}

// discoveredTags returns the discovered tags: those that j does not judge and
// that the build line of a file whose name allows Target names (M5).
func discoveredTags(files []*goFile, j judge) map[string]bool {
	discovered := map[string]bool{}
	for _, f := range files {
		if excludesTarget(f.name) {
			continue
		}
		tagsOf(f.expr, func(tag string) {
			if _, known := j.judge(tag); !known {
				discovered[tag] = true
			}
		})
	}
	return discovered
}

// candidateSets returns the candidate sets by their text, the tags joined by
// spaces: the empty set, and the smallest set of each distinct build line, of
// a file whose name allows Target, that names a discovered tag. The error is
// the cap's, for the first such line that names more than maxTagsInALine
// discovered tags.
func candidateSets(files []*goFile, discovered map[string]bool, j judge) (map[string][]string, error) {
	candidates := map[string][]string{"": {}}
	seen := map[string]bool{}
	for _, f := range files {
		if f.expr == nil || excludesTarget(f.name) || seen[f.expr.String()] {
			continue
		}
		seen[f.expr.String()] = true
		named := discoveredIn(f.expr, discovered)
		if len(named) == 0 {
			continue
		}
		if len(named) > maxTagsInALine {
			return nil, tooManyTagsInLine(f.path, len(named))
		}
		if set, ok := smallestSet(f.expr, named, j); ok {
			candidates[strings.Join(set, " ")] = set
		}
	}
	return candidates, nil
}

// testTagsOf returns, sorted, the tags that the test files need, nil when
// none. The error is the cap's, for a test file's build line that names more
// than maxTagsInALine discovered tags; candidateSets gives it first.
func testTagsOf(files []*goFile, discovered map[string]bool, j judge) ([]string, error) {
	// The tags a test file needs: those of the smallest set of its build line,
	// so a tag it only negates is not one (5, rule 4). A pass of its own, as
	// candidateSets's loop skips a line that a non-test file may have shown first.
	testTags := map[string]bool{}
	for _, f := range files {
		if f.expr == nil || excludesTarget(f.name) || !strings.HasSuffix(f.name, "_test.go") {
			continue
		}
		named := discoveredIn(f.expr, discovered)
		// The count guards this loop's own call of smallestSet: candidateSets's loop
		// judges every distinct line today, and a change there could leave a
		// line to this one.
		if len(named) > maxTagsInALine {
			return nil, tooManyTagsInLine(f.path, len(named))
		}
		if set, ok := smallestSet(f.expr, named, j); ok {
			for _, tag := range set {
				testTags[tag] = true
			}
		}
	}
	var tags []string
	for tag := range testTags {
		tags = append(tags, tag)
	}
	slices.Sort(tags)
	return tags, nil
}

// compiledSets returns the candidates under which some file compiles for
// Target, in the plan's order (the empty set first when it is one, then by
// size and sorted order), sets nil when none; and, for each of files, whether
// some set compiles it.
func compiledSets(files []*goFile, candidates map[string][]string, j judge) (sets [][]string, compiled []bool) {
	// The sets under which a file compiles: by a candidate's key, whether each
	// file compiles under it. A file Go cannot judge compiles under the empty
	// set alone (M7).
	compiled = make([]bool, len(files))
	kept := map[string]bool{}
	for i, f := range files {
		if _, err := j.match(Target, nil, false, f); err != nil {
			compiled[i], kept[""] = true, true
		}
	}
	for key, set := range candidates {
		for i, f := range files {
			if ok, err := j.match(Target, set, false, f); ok && err == nil {
				compiled[i], kept[key] = true, true
			}
		}
	}
	for key := range kept {
		sets = append(sets, candidates[key])
	}
	slices.SortFunc(sets, func(a, b []string) int {
		if len(a) != len(b) {
			return len(a) - len(b)
		}
		return slices.Compare(a, b)
	})
	return sets, compiled
}

// compilesOf returns TagPlan.Compiles for sets, the plan's sets in its order:
// for each of files that some set compiles for Target, the indexes in sets of
// the sets that compile it, in order. Nil when no set compiles a file.
func compilesOf(sets [][]string, files []*goFile, j judge) map[string][]int {
	// Compiles is filled in a second pass over the sets, in their order, so
	// that the memberships are kept where a caller reads them and no matrix of
	// every set and file is held.
	var compiles map[string][]int
	for k, set := range sets {
		for i, f := range files {
			ok, err := j.match(Target, set, false, f)
			if err != nil {
				// A file Go cannot judge compiles under the empty set alone.
				ok = len(set) == 0
			}
			if !ok {
				continue
			}
			if compiles == nil {
				compiles = map[string][]int{}
			}
			compiles[files[i].path] = append(compiles[files[i].path], k)
		}
	}
	return compiles
}

// Untagged gives the sorted slash paths, from the module's folder, of the files
// the floor's build compiles with no tag, test files left out; a file Go
// cannot judge, such as one whose build line does not parse, is among them.
// Nil when no file compiles with no tag. Reads no file.
func (p TagPlan) Untagged() []string {
	// The empty set is Sets[0] when some file compiles under it, and Compiles
	// lists a file's sets in the order of Sets, so such a file's first set is 0.
	if len(p.Sets) == 0 || len(p.Sets[0]) != 0 {
		return nil
	}
	var files []string
	for file, sets := range p.Compiles {
		if sets[0] == 0 && !strings.HasSuffix(file, "_test.go") {
			files = append(files, file)
		}
	}
	slices.Sort(files)
	return files
}

// InEverySet reports whether holds is true for each set of Sets that compiles
// file, a slash path from the module's folder, by Compiles; a file absent from
// Compiles takes every set (W13, J10). The one test of "every set that
// compiles its file" that lint's suppressions and deadexport's findings share.
func (p TagPlan) InEverySet(file string, holds func(set int) bool) bool {
	sets, ok := p.Compiles[file]
	if !ok {
		sets = make([]int, len(p.Sets))
		for i := range sets {
			sets[i] = i
		}
	}
	return !slices.ContainsFunc(sets, func(i int) bool { return !holds(i) })
}

// PlanHost returns the HostPlan of module m on host when the first run has cgo
// on or off and the build tag race when race is true. Release tags,
// experiments and the CPU level (amd64.v1, arm64.v8.0) are judged as the Go
// command sets them under toolchain; a file Go cannot judge counts as compiled
// (M7). Reads files only.
func PlanHost(m *Module, toolchain string, host Platform, cgo, race bool) HostPlan {
	j := newJudge(toolchain)
	var runTags, fullTags []string
	if race {
		runTags = []string{"race"}
	}
	if RaceSupported(host) {
		fullTags = []string{"race"}
	}
	// compiles reports whether f compiles for p with tags and cgo on or off; a
	// file Go cannot judge counts as compiled (M7).
	compiles := func(p Platform, tags []string, cgo bool, f *goFile) bool {
		ok, err := j.match(p, tags, cgo, f)
		return ok || err != nil
	}
	// reach is what one folder holds: some file compiled by the first run, by
	// the plain form, for Target; some test file compiled by the plain form;
	// some file compiled by the plain form and not by the first run.
	type reach struct{ run, plain, target, plainTest, plainOnly bool }
	// unreached is a test file that neither the first run nor the plain form
	// compiles: slashDir, the slash path of its folder from the module's folder,
	// as Left holds folders, and whether the full settings and Target compile it.
	type unreached struct {
		slashDir     string
		full, target bool
	}
	folders := map[string]*reach{}
	var files []unreached
	for _, f := range readGoFiles(m) {
		dir := path.Dir(f.path)
		r := folders[dir]
		if r == nil {
			r = &reach{}
			folders[dir] = r
		}
		run := compiles(host, runTags, cgo, f)
		plain := compiles(host, nil, false, f)
		target := compiles(Target, nil, false, f)
		test := strings.HasSuffix(f.name, "_test.go")
		r.run = r.run || run
		r.plain = r.plain || plain
		r.target = r.target || target
		r.plainTest = r.plainTest || plain && test
		r.plainOnly = r.plainOnly || plain && !run
		if test && !run && !plain {
			files = append(files, unreached{dir, compiles(host, fullTags, true, f), target})
		}
	}
	var plan HostPlan
	var secondRun, plainAll []string
	for dir, r := range folders {
		switch {
		case r.run:
			plan.Packages++
		case r.target && !r.plain:
			plan.Left = append(plan.Left, dir)
		}
		if r.plainTest && r.plainOnly {
			secondRun = append(secondRun, dir)
		}
		if r.plain {
			plainAll = append(plainAll, dir)
		}
	}
	plan.Plain = secondRun
	if plan.Packages == 0 {
		plan.Plain = plainAll
	}
	slices.Sort(plan.Left)
	slices.Sort(plan.Plain)
	// Left must be known before the test files are counted. On Target the
	// condition host != Target changes no count: the plain form is the target's
	// form there, so no test file counted here compiles for Target. It is kept
	// so that the case reads as LeftFiles's comment does.
	for _, f := range files {
		switch {
		case f.full:
			plan.RaceOrCgoFiles++
		case host != Target && f.target && !slices.Contains(plan.Left, f.slashDir):
			plan.LeftFiles++
		}
	}
	return plan
}

// goFile is one .go file of a module, read once.
type goFile struct {
	path    string // the slash path from the module's folder
	dir     string // the folder on the host
	name    string // the base name, as MatchFile takes it
	content []byte
	readErr error           // why the file could not be read
	expr    constraint.Expr // its build constraint; nil with none, or with one that cannot be parsed
	cgo     bool            // whether it imports "C"
}

// readGoFiles reads the files of m.BuildFiles, in its order. An entry that is
// not a regular file, such as a folder or a named pipe standing where a Go file
// should be, is not read, and its error says so (7, rule 7).
func readGoFiles(m *Module) []*goFile {
	var files []*goFile
	for _, p := range m.BuildFiles() {
		name := path.Base(p)
		f := &goFile{path: p, dir: filepath.Join(m.Dir, filepath.FromSlash(path.Dir(p))), name: name}
		host := filepath.Join(f.dir, name)
		if fi, err := os.Stat(host); err == nil && !fi.Mode().IsRegular() {
			f.readErr = fmt.Errorf("%s: not a regular file", host)
		} else {
			f.content, f.readErr = os.ReadFile(host)
		}
		if f.readErr == nil {
			f.expr = fileConstraint(f.content)
			// As go/build does, a file whose imports do not parse imports
			// nothing here; the Go command reports it.
			if ast, err := parser.ParseFile(token.NewFileSet(), name, f.content, parser.ImportsOnly); err == nil {
				for _, im := range ast.Imports {
					if p, err := strconv.Unquote(im.Path.Value); err == nil && p == "C" {
						f.cgo = true
					}
				}
			}
		}
		files = append(files, f)
	}
	return files
}

// fileConstraint returns the build constraint of the file whose text is
// content, as go/build's parseFileHeader and shouldBuild (go1.27.3) read it,
// after a leading UTF-8 byte order mark is dropped: its //go:build line among
// the comments before the package clause, or with none, the // +build lines of
// the comments that end at the last blank line before it, joined by and. A
// // +build line that cannot be parsed is ignored, as go/build does. Nil when
// there is no constraint, and when go/build refuses it: a //go:build line that
// cannot be parsed, or more than one. Such a file names no tag; go/build's
// MatchFile gives the error, and the Go command reports it (M7).
func fileConstraint(content []byte) constraint.Expr {
	content = bytes.TrimPrefix(content, []byte("\xef\xbb\xbf"))
	end := 0 // the end of the comments in which // +build lines count
	p := content
	ended, inSlashStar := false, false
	var goBuild []byte
Lines:
	for len(p) > 0 {
		line := p
		if i := bytes.IndexByte(line, '\n'); i >= 0 {
			line, p = line[:i], p[i+1:]
		} else {
			p = p[len(p):]
		}
		line = bytes.TrimSpace(line)
		if len(line) == 0 && !ended {
			end = len(content) - len(p)
			continue
		}
		if !bytes.HasPrefix(line, []byte("//")) {
			ended = true
		}
		if !inSlashStar && constraint.IsGoBuild(string(line)) {
			if goBuild != nil {
				return nil
			}
			goBuild = line
		}
		for len(line) > 0 {
			if inSlashStar {
				i := bytes.Index(line, []byte("*/"))
				if i < 0 {
					continue Lines
				}
				inSlashStar = false
				line = bytes.TrimSpace(line[i+2:])
				continue
			}
			if bytes.HasPrefix(line, []byte("//")) {
				continue Lines
			}
			if !bytes.HasPrefix(line, []byte("/*")) {
				break Lines
			}
			inSlashStar = true
			line = bytes.TrimSpace(line[2:])
		}
	}
	if goBuild != nil {
		x, err := constraint.Parse(string(goBuild))
		if err != nil {
			return nil
		}
		return x
	}
	var x constraint.Expr
	for line := range strings.SplitSeq(string(content[:end]), "\n") {
		line = strings.TrimSpace(line)
		if !constraint.IsPlusBuild(line) {
			continue
		}
		y, err := constraint.Parse(line)
		if err != nil {
			continue
		}
		if x == nil {
			x = y
		} else {
			x = &constraint.AndExpr{X: x, Y: y}
		}
	}
	return x
}

// tagsOf calls add for each tag that x names; x may be nil.
func tagsOf(x constraint.Expr, add func(tag string)) {
	switch x := x.(type) {
	case *constraint.TagExpr:
		add(x.Tag)
	case *constraint.NotExpr:
		tagsOf(x.X, add)
	case *constraint.AndExpr:
		tagsOf(x.X, add)
		tagsOf(x.Y, add)
	case *constraint.OrExpr:
		tagsOf(x.X, add)
		tagsOf(x.Y, add)
	}
}

// discoveredIn returns, sorted, the discovered tags that x names.
func discoveredIn(x constraint.Expr, discovered map[string]bool) []string {
	var named []string
	tagsOf(x, func(tag string) {
		if discovered[tag] && !slices.Contains(named, tag) {
			named = append(named, tag)
		}
	})
	slices.Sort(named)
	return named
}

// smallestSet returns the first subset of named, the sorted discovered tags
// that x names, under which x holds for the target: subsets by size, then in
// index order, the empty subset first. False when none does.
func smallestSet(x constraint.Expr, named []string, j judge) ([]string, bool) {
	for k := 0; k <= len(named); k++ {
		idx := make([]int, k)
		for i := range idx {
			idx[i] = i
		}
		for {
			set := make([]string, k)
			for i, n := range idx {
				set[i] = named[n]
			}
			if x.Eval(func(tag string) bool {
				if slices.Contains(named, tag) {
					return slices.Contains(set, tag)
				}
				v, _ := j.judge(tag)
				return v
			}) {
				return set, true
			}
			// The next subset of size k in index order.
			i := k - 1
			for i >= 0 && idx[i] == len(named)-k+i {
				i--
			}
			if i < 0 {
				break
			}
			idx[i]++
			for n := i + 1; n < k; n++ {
				idx[n] = idx[n-1] + 1
			}
		}
	}
	return nil, false
}

// excludesTarget reports whether a file's name excludes Target, as go/build's
// goodOSArchFile reads it: after the first dot and a _test suffix are cut, its
// last one or two _ parts are a known system or architecture other than
// Target's.
func excludesTarget(name string) bool {
	name, _, _ = strings.Cut(name, ".")
	i := strings.Index(name, "_")
	if i < 0 {
		return false
	}
	l := strings.Split(name[i:], "_")
	if n := len(l); l[n-1] == "test" {
		l = l[:n-1]
	}
	n := len(l)
	if n >= 2 && knownOS[l[n-2]] && knownArch[l[n-1]] {
		return l[n-2] != Target.OS || l[n-1] != Target.Arch
	}
	if n >= 1 && (knownOS[l[n-1]] || knownArch[l[n-1]]) {
		return l[n-1] != Target.OS && l[n-1] != Target.Arch
	}
	return false
}

// judge holds what one toolchain sets: its release tags go1.1 to go1.<minor>
// and its default experiments. A toolchain that is not of the form go1.N.P sets
// neither.
type judge struct {
	release, experiments []string
}

func newJudge(toolchain string) judge {
	v, _ := parseToolchainLine(toolchain)
	var release []string
	for k := 1; k <= v.minor; k++ {
		release = append(release, "go1."+strconv.Itoa(k))
	}
	return judge{release: release, experiments: BaselineExperiments(toolchain)}
}

// judge returns how tag holds for Target when it is not discovered (M5);
// known is false for a tag that is discovered.
func (j judge) judge(tag string) (holds, known bool) {
	switch tag {
	case "linux", "unix", "amd64", "amd64.v1", "gc":
		return true, true
	case "cgo", "gccgo", "race", "msan", "asan", "boringcrypto", "ignore", "tools":
		return false, true
	}
	if knownOS[tag] || knownArch[tag] {
		return false, true
	}
	if arch, _, ok := strings.Cut(tag, "."); ok && knownArch[arch] {
		return false, true
	}
	if name, ok := strings.CutPrefix(tag, "goexperiment."); ok {
		return slices.Contains(j.experiments, name), true
	}
	if k, ok := strings.CutPrefix(tag, "go1."); ok && k != "" && strings.Trim(k, "0123456789") == "" {
		return slices.Contains(j.release, tag), true
	}
	return false, false
}

// match reports whether go/build compiles f for p with the build tags and
// cgo on or off: MatchFile holds and, with cgo off, f does not import "C". The
// error is MatchFile's, for a file Go cannot judge.
func (j judge) match(p Platform, tags []string, cgo bool, f *goFile) (bool, error) {
	toolTags := make([]string, 0, len(j.experiments)+1)
	// The CPU level is the one the test run pins for amd64 and arm64 (tools.Go's
	// OnHost). For another architecture no level tag is set here, though the Go
	// command sets one there (such as riscv64.rva20u64, ppc64le.power8, arm.5 or
	// 386.sse2), so a file behind such a tag is judged not to compile on that
	// host while go test compiles it. No such host has been tried.
	switch p.Arch {
	case "amd64":
		toolTags = append(toolTags, "amd64.v1")
	case "arm64":
		toolTags = append(toolTags, "arm64.v8.0")
	}
	for _, e := range j.experiments {
		toolTags = append(toolTags, "goexperiment."+e)
	}
	ctxt := build.Context{
		GOOS: p.OS, GOARCH: p.Arch, Compiler: "gc", CgoEnabled: cgo,
		BuildTags: tags, ToolTags: toolTags, ReleaseTags: j.release,
		OpenFile: func(string) (io.ReadCloser, error) {
			if f.readErr != nil {
				return nil, f.readErr
			}
			return io.NopCloser(bytes.NewReader(f.content)), nil
		},
	}
	ok, err := ctxt.MatchFile(f.dir, f.name)
	if err != nil {
		return false, err
	}
	return ok && (cgo || !f.cgo), nil
}
