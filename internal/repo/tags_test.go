package repo

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func loadModule(t *testing.T, files map[string]string) *Module {
	t.Helper()
	files["go.mod"] = "module example.com/p\n\ngo 1.26.0\n"
	r, err := Load(writeTree(t, files))
	if err != nil {
		t.Fatal(err)
	}
	return r.Modules[0]
}

func TestDiscoverTags(t *testing.T) {
	m := loadModule(t, map[string]string{
		"a.go":         "package p\n",
		"b_test.go":    "//go:build cluster\n\npackage p\n",
		"c.go":         "//go:build e2e && !cluster\n\npackage p\n",
		"d.go":         "//go:build cluster || e2e\n\npackage p\n",
		"e.go":         "//go:build linux && integration\n\npackage p\n",
		"f_windows.go": "//go:build special\n\npackage p\n",
		"g.go":         "//go:build windows && extra\n\npackage p\n",
		"h.go":         "//go:build ignore\n\npackage main\n",
		"i.go":         "//go:build go1.99 && future\n\npackage p\n",
		"j.go":         "package p\n\nimport \"C\"\n",
		"k.go":         "//go:build race\n\npackage p\n",
		"l.go":         "//go:build amd64.v3 && fast\n\npackage p\n",
		"m.go":         "//go:build cluster &&\n\npackage p\n",
		"n.go":         "//go:build tools\n\npackage tools\n",
	})
	got, err := DiscoverTags(m, "go1.27.3")
	if err != nil {
		t.Fatal(err)
	}
	want := TagPlan{
		Sets:       [][]string{{}, {"cluster"}, {"e2e"}, {"integration"}},
		Uncompiled: 8, // f_windows, g, h, i, j, k, l, n
		TestTags:   []string{"cluster"},
		Compiles: map[string][]int{
			"a.go": {0, 1, 2, 3}, "b_test.go": {1}, "c.go": {2}, "d.go": {1, 2}, "e.go": {3},
			"m.go": {0}, // a build line Go cannot parse: the empty set alone (M7)
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DiscoverTags = %+v, want %+v", got, want)
	}
}

// TestDiscoverTagsRefusesMoreThan16Tags: a build line that names more than 16 discovered tags is
// an error, and a file whose name excludes the target gives none (5, rule 3).
func TestDiscoverTagsRefusesMoreThan16Tags(t *testing.T) {
	line := func(tags ...string) string { return "//go:build " + strings.Join(tags, " && ") + "\n\npackage p\n" }
	tags16 := []string{"t1", "t2", "t3", "t4", "t5", "t6", "t7", "t8", "t9", "t10", "t11", "t12", "t13", "t14", "t15", "t16"}
	tags17 := append(slices.Clone(tags16), "t17")

	m := loadModule(t, map[string]string{"a.go": "package p\n", "many.go": line(tags17...)})
	plan, err := DiscoverTags(m, "go1.27.3")
	if err == nil || err.Error() != "many.go: the build line names 17 tags, more than the 16 gofloor discovers in one line" {
		t.Fatalf("DiscoverTags gave %v, %v", plan, err)
	}
	if len(plan.Sets) != 0 || plan.Uncompiled != 0 || plan.Compiles != nil {
		t.Errorf("a refused discovery gave %+v", plan)
	}

	m = loadModule(t, map[string]string{"a.go": "package p\n", "many.go": line(tags16...)})
	plan, err = DiscoverTags(m, "go1.27.3")
	if err != nil {
		t.Fatal(err)
	}
	want := slices.Clone(tags16)
	slices.Sort(want)
	if !slices.ContainsFunc(plan.Sets, func(set []string) bool { return slices.Equal(set, want) }) {
		t.Errorf("the sets are %v, want one of the 16 tags in sorted order", plan.Sets)
	}

	m = loadModule(t, map[string]string{"a.go": "package p\n", "many_windows.go": line(tags17...)})
	if plan, err := DiscoverTags(m, "go1.27.3"); err != nil {
		t.Errorf("a file the target excludes gave %v, %v", plan, err)
	}
}

func TestSmallestSetIsFirstInSortedOrder(t *testing.T) {
	// No file compiles with no tags, so the empty set is not a set here (M6).
	m := loadModule(t, map[string]string{"a.go": "//go:build (b && c) || (a && d) || (a && b && c)\n\npackage p\n"})
	tags, err := DiscoverTags(m, "go1.27.3")
	if err != nil {
		t.Fatal(err)
	}
	if got := tags.Sets; !reflect.DeepEqual(got, [][]string{{"a", "d"}}) {
		t.Fatalf("Sets = %v, want [[a d]]", got)
	}
}

func TestReleaseTagsFollowTheToolchain(t *testing.T) {
	m := loadModule(t, map[string]string{"a.go": "//go:build go1.27 && newapi\n\npackage p\n", "b.go": "package p\n"})
	tags, err := DiscoverTags(m, "go1.26.0")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(tags.Sets, [][]string{{}}) || tags.Uncompiled != 1 {
		t.Errorf("under go1.26.0: %+v", tags)
	}
	tags, err = DiscoverTags(m, "go1.27.3")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(tags.Sets, [][]string{{}, {"newapi"}}) || tags.Uncompiled != 0 {
		t.Errorf("under go1.27.3: %+v", tags)
	}
	// jsonv2 is a default experiment of go1.27 and not of go1.26.
	m = loadModule(t, map[string]string{"a.go": "//go:build goexperiment.jsonv2 && x\n\npackage p\n", "b.go": "package p\n"})
	tags, err = DiscoverTags(m, "go1.26.0")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(tags.Sets, [][]string{{}}) || tags.Uncompiled != 1 {
		t.Errorf("experiment under go1.26.0: %+v", tags)
	}
	tags, err = DiscoverTags(m, "go1.27.3")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(tags.Sets, [][]string{{}, {"x"}}) || tags.Uncompiled != 0 {
		t.Errorf("experiment under go1.27.3: %+v", tags)
	}
}

func TestANegatedTagNeedsNoSet(t *testing.T) {
	m := loadModule(t, map[string]string{
		"a.go": "//go:build !cluster\n\npackage p\n",
		"b.go": "//go:build linux || cluster\n\npackage p\n",
	})
	tags, err := DiscoverTags(m, "go1.27.3")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(tags.Sets, [][]string{{}}) || tags.Uncompiled != 0 {
		t.Fatalf("DiscoverTags = %+v", tags)
	}
}

func TestNoSetWhenNoFileCompiles(t *testing.T) {
	m := loadModule(t, map[string]string{"t.go": "//go:build tools\n\npackage tools\n"})
	tags, err := DiscoverTags(m, "go1.27.3")
	if err != nil {
		t.Fatal(err)
	}
	if len(tags.Sets) != 0 || tags.Uncompiled != 1 || tags.Compiles != nil {
		t.Errorf("a module of one tools file: %+v", tags)
	}
	m = loadModule(t, map[string]string{"i.go": "//go:build integration\n\npackage p\n"})
	tags, err = DiscoverTags(m, "go1.27.3")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(tags.Sets, [][]string{{"integration"}}) || tags.Uncompiled != 0 {
		t.Errorf("a module of one integration file: %+v", tags)
	}
	// A build line that cannot be parsed must reach go build, which reports it (M7).
	m = loadModule(t, map[string]string{"x.go": "//go:build cluster &&\n\npackage p\n"})
	tags, err = DiscoverTags(m, "go1.27.3")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(tags.Sets, [][]string{{}}) || tags.Uncompiled != 0 {
		t.Errorf("a module of one file whose build line cannot be parsed: %+v", tags)
	}
}

func TestPlusBuildLinesAndDottedNames(t *testing.T) {
	m := loadModule(t, map[string]string{
		"p.go": "// +build legacy\n\npackage p\n",
		"q.go": "// +build linux\n// +build old\n\npackage p\n",
		"r.go": "// +build nope\npackage p\n", // no blank line follows, so not a constraint
		// More than 100 operators: go/build ignores a line it cannot parse.
		"s.go": "// +build" + strings.Repeat(" x", 102) + "\n\npackage p\n",
		// The name is cut at its first dot, so it excludes the target and its tag is not discovered.
		"t_windows.pb_test.go": "//go:build special\n\npackage p\n",
	})
	want := TagPlan{
		Sets: [][]string{{}, {"legacy"}, {"old"}}, Uncompiled: 1,
		Compiles: map[string][]int{"p.go": {1}, "q.go": {2}, "r.go": {0, 1, 2}, "s.go": {0, 1, 2}},
	}
	got, err := DiscoverTags(m, "go1.27.3")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DiscoverTags = %+v, want %+v", got, want)
	}
}

func TestAFileGoCannotJudgeIsTakenToCompile(t *testing.T) {
	// A file that cannot be read, here one that is gone, a build line that
	// cannot be parsed and imports that cannot be parsed reach go build, which
	// reports them (M7). go/build records no imports for a header that does not
	// parse, so an import of "C" before the broken one does not make the file
	// a cgo file.
	for name, c := range map[string]struct {
		m    *Module
		file string
	}{
		"gone":            {&Module{Dir: t.TempDir(), GoFiles: []string{"bad/gone.go"}}, "bad/gone.go"},
		"build line":      {loadModule(t, map[string]string{"bad/x.go": "//go:build cluster &&\n\npackage bad\n"}), "bad/x.go"},
		"two build lines": {loadModule(t, map[string]string{"bad/x.go": "//go:build a\n//go:build b\n\npackage bad\n"}), "bad/x.go"},
		"imports":         {loadModule(t, map[string]string{"bad/x.go": "package bad\n\nimport \"C\"\nimport (\n"}), "bad/x.go"},
	} {
		m := c.m
		want := TagPlan{Sets: [][]string{{}}, Compiles: map[string][]int{c.file: {0}}}
		got, err := DiscoverTags(m, "go1.27.3")
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: DiscoverTags = %+v, want %+v", name, got, want)
		}
		if got := PlanHost(m, "go1.27.3", Platform{"darwin", "arm64"}, false, false); got.Packages != 1 || got.Left != nil {
			t.Errorf("%s: PlanHost = %+v", name, got)
		}
	}
}

// TestAGoFileThatIsNotARegularFileIsNotRead: an entry named as a Go file that is not a regular file,
// here a folder standing where the file should be, is not read; reading a named pipe would wait
// forever (7, rule 7). The entry is taken to compile under the empty set, as a file Go cannot
// judge is, so that build runs.
func TestAGoFileThatIsNotARegularFileIsNotRead(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.go")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	m := &Module{Dir: dir, GoFiles: []string{"a.go"}}
	files := readGoFiles(m)
	if len(files) != 1 {
		t.Fatalf("readGoFiles gave %d files", len(files))
	}
	if got := files[0].readErr; got == nil || got.Error() != path+": not a regular file" {
		t.Fatalf("the error of reading a.go = %v, want %q", got, path+": not a regular file")
	}
	if files[0].content != nil {
		t.Errorf("readGoFiles read %q", files[0].content)
	}
	want := TagPlan{Sets: [][]string{{}}, Compiles: map[string][]int{"a.go": {0}}}
	got, err := DiscoverTags(m, "go1.27.3")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("DiscoverTags = %+v, want %+v", got, want)
	}
}

func TestAByteOrderMarkDoesNotHideTheConstraint(t *testing.T) {
	m := loadModule(t, map[string]string{"a.go": "\xef\xbb\xbf//go:build foo\n\npackage p\n"})
	want := TagPlan{Sets: [][]string{{"foo"}}, Compiles: map[string][]int{"a.go": {0}}}
	got, err := DiscoverTags(m, "go1.27.3")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DiscoverTags = %+v, want %+v", got, want)
	}
}

func TestUnixIsJudgedNotDiscovered(t *testing.T) {
	m := loadModule(t, map[string]string{"a_test.go": "//go:build unix && foo\n\npackage p\n"})
	want := TagPlan{Sets: [][]string{{"foo"}}, TestTags: []string{"foo"}, Compiles: map[string][]int{"a_test.go": {0}}}
	got, err := DiscoverTags(m, "go1.27.3")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DiscoverTags = %+v, want %+v", got, want)
	}
}

// TestCompilesKnowsTheSetsOfEachFile: W13 needs, for a file, the tag sets whose run compiles it.
func TestCompilesKnowsTheSetsOfEachFile(t *testing.T) {
	m := loadModule(t, map[string]string{
		"a.go":           "package p\n",
		"x.go":           "//go:build x\n\npackage p\n",
		"either.go":      "//go:build e2e || x\n\npackage p\n",
		"win_windows.go": "package p\n",
		"_skip.go":       "package p\n",
	})
	got, err := DiscoverTags(m, "go1.27.3")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Sets, [][]string{{}, {"e2e"}, {"x"}}) {
		t.Fatalf("Sets = %v", got.Sets)
	}
	want := map[string][]int{"a.go": {0, 1, 2}, "x.go": {2}, "either.go": {1, 2}}
	if !reflect.DeepEqual(got.Compiles, want) {
		t.Fatalf("Compiles = %v, want %v", got.Compiles, want)
	}
}

// TestTestTagsAreThoseOfTheSmallestSet: a test file's tag is named in rule 4's note only when the
// smallest tag set of its build line holds it (R5).
func TestTestTagsAreThoseOfTheSmallestSet(t *testing.T) {
	for line, want := range map[string][]string{
		"//go:build !integration":         nil,
		"//go:build integration":          {"integration"},
		"//go:build integration && !race": {"integration"},
		"//go:build integration || e2e":   {"e2e"},
		// cgo is off on the target, so no tag set satisfies the line and no tag is named.
		"//go:build integration && cgo": nil,
	} {
		m := loadModule(t, map[string]string{"a.go": "package p\n", "a_test.go": line + "\n\npackage p\n"})
		tags, err := DiscoverTags(m, "go1.27.3")
		if err != nil {
			t.Fatal(err)
		}
		if got := tags.TestTags; !slices.Equal(got, want) {
			t.Errorf("%s: TestTags = %q, want %q", line, got, want)
		}
	}
	// A test file and a file that is no test behind the same line: the tag is named for the test
	// file all the same.
	m := loadModule(t, map[string]string{"a.go": "//go:build integration\n\npackage p\n", "a_test.go": "//go:build integration\n\npackage p\n"})
	tags, err := DiscoverTags(m, "go1.27.3")
	if err != nil {
		t.Fatal(err)
	}
	if got := tags.TestTags; !slices.Equal(got, []string{"integration"}) {
		t.Errorf("a shared line: TestTags = %q, want [integration]", got)
	}
}

func TestPlanHostCgoAndAmd64Level(t *testing.T) {
	m := loadModule(t, map[string]string{
		"plain/p.go": "package plain\n",
		"c/c.go":     "package c\n\nimport \"C\"\n",
		"v/v.go":     "//go:build amd64.v1\n\npackage v\n",
	})
	tests := []struct {
		host Platform
		cgo  bool
		want HostPlan
	}{
		// A folder whose files all import "C" is a host package only with cgo on.
		{Platform{"darwin", "arm64"}, true, HostPlan{Packages: 2, Left: []string{"v"}}},
		{Platform{"darwin", "arm64"}, false, HostPlan{Packages: 1, Left: []string{"v"}}},
		// amd64.v1 holds only on an amd64 host.
		{Platform{"windows", "amd64"}, false, HostPlan{Packages: 2}},
		{Platform{"linux", "arm64"}, false, HostPlan{Packages: 1, Left: []string{"v"}}},
	}
	for _, tt := range tests {
		if got := PlanHost(m, "go1.27.3", tt.host, tt.cgo, false); got.Packages != tt.want.Packages || !slices.Equal(got.Left, tt.want.Left) {
			t.Errorf("PlanHost(%s, cgo %t) = %+v, want %+v", tt.host, tt.cgo, got, tt.want)
		}
	}
}

// TestPlanHostJudgesTheArm64Level: an arm64 host is judged at arm64.v8.0, the level the test run
// pins (R2).
func TestPlanHostJudgesTheArm64Level(t *testing.T) {
	m := loadModule(t, map[string]string{
		"plain/p.go": "package plain\n",
		"v80/v.go":   "//go:build arm64.v8.0\n\npackage v80\n",
		"v81/v.go":   "//go:build arm64.v8.1\n\npackage v81\n",
	})
	for host, want := range map[Platform]int{{"linux", "arm64"}: 2, {"darwin", "arm64"}: 2, Target: 1} {
		if got := PlanHost(m, "go1.27.3", host, false, false).Packages; got != want {
			t.Errorf("PlanHost(%s).Packages = %d, want %d", host, got, want)
		}
	}
}

// TestPlanHostForTwoRuns covers R1, points 1 and 2, and R3: which folders the second run tests, and
// which test files no run on the host reaches, for hosts with and without a C compiler and a race
// detector. windows/arm64 has no race detector; darwin's race detector needs no cgo.
func TestPlanHostForTwoRuns(t *testing.T) {
	m := loadModule(t, map[string]string{
		"plain/p.go":             "package plain\n",
		"plain/p_test.go":        "package plain\n",
		"norace/n.go":            "package norace\n",
		"norace/n_test.go":       "//go:build !race\n\npackage norace\n",
		"nocgo/c.go":             "package nocgo\n",
		"nocgo/c_test.go":        "//go:build !cgo\n\npackage nocgo\n",
		"racefile/r.go":          "package racefile\n",
		"racefile/r_test.go":     "//go:build race\n\npackage racefile\n",
		"cgofile/g.go":           "package cgofile\n",
		"cgofile/g_test.go":      "//go:build cgo\n\npackage cgofile\n",
		"cgonorace/x.go":         "package cgonorace\n",
		"cgonorace/x_test.go":    "//go:build cgo && !race\n\npackage cgonorace\n",
		"pair/on.go":             "//go:build race\n\npackage pair\n",
		"pair/off.go":            "//go:build !race\n\npackage pair\n",
		"pair/pair_test.go":      "package pair\n",
		"whole/w.go":             "//go:build !race\n\npackage whole\n",
		"whole/w_test.go":        "//go:build !race\n\npackage whole\n",
		"notest/n.go":            "//go:build !race\n\npackage notest\n",
		"lxfile/l.go":            "package lxfile\n",
		"lxfile/l_linux_test.go": "package lxfile\n",
		"lxpkg/l_linux.go":       "package lxpkg\n",
		"lxpkg/l_linux_test.go":  "package lxpkg\n",
		"onlyrace/r.go":          "//go:build race\n\npackage onlyrace\n",
	})
	darwin, windows := Platform{"darwin", "arm64"}, Platform{"windows", "arm64"}
	tests := []struct {
		host      Platform
		cgo, race bool
		want      HostPlan
	}{
		// Linux with a C compiler: whole is left out whole, notest has no test file, cgonorace's
		// test runs nowhere here: a test file behind cgo && !race runs only on a host with a C
		// compiler and no race detector. onlyrace is compiled only by a first run with the race
		// detector.
		{Target, true, true, HostPlan{Packages: 10, Plain: []string{"nocgo", "norace", "pair", "whole"}}},
		// Linux without one: the first run is plain, so no second run; the race and cgo test files
		// are counted.
		{Target, false, false, HostPlan{Packages: 11, RaceOrCgoFiles: 2}},
		{darwin, true, true, HostPlan{Packages: 9, Left: []string{"lxpkg"}, Plain: []string{"nocgo", "norace", "pair", "whole"}, LeftFiles: 1}},
		// macOS without a C compiler: the race detector runs, cgo is off.
		{darwin, false, true, HostPlan{Packages: 9, Left: []string{"lxpkg"}, Plain: []string{"norace", "pair", "whole"}, LeftFiles: 1, RaceOrCgoFiles: 1}},
		{windows, true, false, HostPlan{Packages: 10, Left: []string{"lxpkg"}, Plain: []string{"nocgo"}, LeftFiles: 1}},
		{windows, false, false, HostPlan{Packages: 10, Left: []string{"lxpkg"}, LeftFiles: 1, RaceOrCgoFiles: 2}},
	}
	for _, tt := range tests {
		got := PlanHost(m, "go1.27.3", tt.host, tt.cgo, tt.race)
		if got.Packages != tt.want.Packages || !slices.Equal(got.Left, tt.want.Left) || !slices.Equal(got.Plain, tt.want.Plain) ||
			got.LeftFiles != tt.want.LeftFiles || got.RaceOrCgoFiles != tt.want.RaceOrCgoFiles {
			t.Errorf("PlanHost(%s, cgo %t, race %t) = %+v, want %+v", tt.host, tt.cgo, tt.race, got, tt.want)
		}
	}
	// No first run (R1, point 2): every folder the plain form compiles, with a test file or not.
	nf := loadModule(t, map[string]string{
		"a/a.go":      "//go:build !race\n\npackage a\n",
		"a/a_test.go": "//go:build !race\n\npackage a\n",
		"b/b.go":      "//go:build !race\n\npackage b\n",
	})
	if got := PlanHost(nf, "go1.27.3", Target, true, true); got.Packages != 0 || !slices.Equal(got.Plain, []string{"a", "b"}) || got.Left != nil {
		t.Errorf("no first run: PlanHost = %+v", got)
	}
	// R3: a test file falls in at most one group. b_test.go is compiled by the full settings and by
	// the target, by no run on this host, and its folder is not in Left (b.go runs): it counts in
	// RaceOrCgoFiles alone.
	gr := loadModule(t, map[string]string{
		"b/b.go":      "package b\n",
		"b/b_test.go": "//go:build linux || cgo\n\npackage b\n",
	})
	if got := PlanHost(gr, "go1.27.3", Platform{"darwin", "arm64"}, false, true); got.Left != nil || got.RaceOrCgoFiles != 1 || got.LeftFiles != 0 {
		t.Errorf("one group: PlanHost = %+v, want RaceOrCgoFiles 1, LeftFiles 0", got)
	}
}

func TestBaselineExperiments(t *testing.T) {
	go126 := []string{"dwarf5", "greenteagc", "randomizedheapbase64", "regabiargs", "regabiwrappers"}
	go127 := []string{"dwarf5", "greenteagc", "jsonv2", "randomizedheapbase64", "regabiargs", "regabiwrappers", "sizespecializedmalloc"}
	for tc, want := range map[string][]string{"go1.26.0": go126, "go1.26.9": go126, "go1.27.3": go127, "go1.25.0": nil} {
		if got := BaselineExperiments(tc); !slices.Equal(got, want) {
			t.Errorf("BaselineExperiments(%s) = %v, want %v", tc, got, want)
		}
	}
}

func TestPlanHost(t *testing.T) {
	m := loadModule(t, map[string]string{
		"plain/p.go":       "package plain\n",
		"lx/l_linux.go":    "package lx\n",
		"bl/b.go":          "//go:build linux\n\npackage bl\n",
		"win/w_windows.go": "package win\n",
	})
	tests := []struct {
		host Platform
		want HostPlan
	}{
		{Platform{"darwin", "arm64"}, HostPlan{Packages: 1, Left: []string{"bl", "lx"}}},
		{Platform{"windows", "amd64"}, HostPlan{Packages: 2, Left: []string{"bl", "lx"}}},
		{Target, HostPlan{Packages: 3}},
	}
	for _, tt := range tests {
		if got := PlanHost(m, "go1.27.3", tt.host, false, false); got.Packages != tt.want.Packages || !slices.Equal(got.Left, tt.want.Left) {
			t.Errorf("PlanHost(%s) = %+v, want %+v", tt.host, got, tt.want)
		}
	}
}

// untaggedOf gives Untagged of the plan that DiscoverTags makes, under go1.27.3, for a module of files.
func untaggedOf(t *testing.T, files map[string]string) []string {
	t.Helper()
	plan, err := DiscoverTags(loadModule(t, files), "go1.27.3")
	if err != nil {
		t.Fatal(err)
	}
	return plan.Untagged()
}

func TestUntaggedWithADiscoveredTag(t *testing.T) {
	got := untaggedOf(t, map[string]string{
		"a.go": "package p\n", "b_linux.go": "package p\n", "c.go": "//go:build integration\n\npackage p\n",
		"d.go": "//go:build !race\n\npackage p\n", "e.go": "package p\n\nimport \"C\"\n", "f_windows.go": "package p\n",
		"g.go": "//go:build ignore\n\npackage p\n", "h.go": "//go:build tools\n\npackage p\n",
		"i.go": "//go:build cgo\n\npackage p\n", "a_test.go": "package p\n",
		"j.go": "//go:build cluster &&\n\npackage p\n", // a build line Go cannot parse: a file Go cannot judge
	})
	if want := []string{"a.go", "b_linux.go", "d.go", "j.go"}; !slices.Equal(got, want) {
		t.Errorf("Untagged() = %q, want %q", got, want)
	}
}

func TestUntaggedWithNoDiscoveredTag(t *testing.T) {
	got := untaggedOf(t, map[string]string{"a.go": "package p\n", "sub/b.go": "package sub\n", "a_test.go": "package p\n"})
	if want := []string{"a.go", "sub/b.go"}; !slices.Equal(got, want) {
		t.Errorf("Untagged() = %q, want %q", got, want)
	}
}

// TestUntaggedWithANegatedDiscoveredTag: a file behind !integration is in the target's untagged
// build beside the file behind integration, which is not.
func TestUntaggedWithANegatedDiscoveredTag(t *testing.T) {
	got := untaggedOf(t, map[string]string{
		"stub.go": "//go:build !integration\n\npackage p\n", "real.go": "//go:build integration\n\npackage p\n",
	})
	if want := []string{"stub.go"}; !slices.Equal(got, want) {
		t.Errorf("Untagged() = %q, want %q", got, want)
	}
}

// TestUntaggedWithNotCgo: the target builds with cgo off, so a file behind !cgo is untagged.
func TestUntaggedWithNotCgo(t *testing.T) {
	got := untaggedOf(t, map[string]string{"a.go": "package p\n", "nocgo.go": "//go:build !cgo\n\npackage p\n"})
	if want := []string{"a.go", "nocgo.go"}; !slices.Equal(got, want) {
		t.Errorf("Untagged() = %q, want %q", got, want)
	}
}

func TestUntaggedWhenEveryFileNeedsATag(t *testing.T) {
	got := untaggedOf(t, map[string]string{"a.go": "//go:build integration\n\npackage p\n", "b.go": "//go:build integration\n\npackage p\n"})
	if zero := (TagPlan{}).Untagged(); got != nil || zero != nil {
		t.Errorf("Untagged() = %q, and %q for the zero TagPlan; want nil for both", got, zero)
	}
}

// TestInEverySet: a file's sets are those of Compiles; a file absent from it takes every set (W13,
// J10); a plan with no set asks nothing and holds.
func TestInEverySet(t *testing.T) {
	p := TagPlan{Sets: [][]string{{}, {"e2e"}, {"x"}}, Compiles: map[string][]int{"a.go": {0, 2}}}
	in := func(sets ...int) func(int) bool {
		return func(i int) bool { return slices.Contains(sets, i) }
	}
	for _, c := range []struct {
		file  string
		holds func(int) bool
		want  bool
	}{
		{"a.go", in(0, 2), true},
		{"a.go", in(0), false},
		{"a.go", in(2), false},
		{"a.go", in(), false},
		{"free.go", in(0, 1, 2), true},
		{"free.go", in(0, 2), false},
	} {
		if got := p.InEverySet(c.file, c.holds); got != c.want {
			t.Errorf("InEverySet(%q) = %v, want %v", c.file, got, c.want)
		}
	}
	if !(TagPlan{}).InEverySet("a.go", func(int) bool { t.Error("holds was asked with no set"); return false }) {
		t.Error("InEverySet with no set = false, want true")
	}
}
