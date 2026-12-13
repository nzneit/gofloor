package main

import (
	"slices"
	"testing"
)

// links holds what only //go:linkname and assembly name: Pushed by the push form,
// target.Pulled by the pull-only form, Helper by ·Name(SB) and other.Other by
// path·Name(SB), in an amd64 assembly file, which the load lists among the package's
// other files on every host, since its environment has GOARCH=amd64.
var links = map[string]string{
	"main.go": `package main
import ("example.com/m/internal/asm"; "example.com/m/internal/pull"; _ "example.com/m/internal/push")
func main() { _ = asm.Asm() + pull.Call() }
`,
	"internal/push/push.go": `package push
import _ "unsafe"
//go:linkname Pushed example.com/m/internal/pull.pushed
func Pushed() int { return 1 }
`,
	"internal/pull/pull.go": `package pull
import (_ "unsafe"; _ "example.com/m/internal/target")
//go:linkname pulled example.com/m/internal/target.Pulled
func pulled() int
func pushed() int
func Call() int { return pulled() + pushed() }
`,
	"internal/pull/empty.s": "",
	"internal/target/target.go": `package target
func Pulled() int { return 2 }
`,
	"internal/asm/asm.go": `package asm
import _ "example.com/m/internal/other"
func Asm() int
func Helper() {}
`,
	"internal/other/other.go": `package other
func Other() {}
`,
	"internal/asm/asm_amd64.s": "#include \"textflag.h\"\n" +
		"TEXT ·Asm(SB), $8-8\n" +
		"\tCALL ·Helper(SB)\n" +
		"\tCALL example.com∕m∕internal∕other·Other(SB)\n" +
		"\tMOVQ $0, ret+0(FP)\n" +
		"\tRET\n",
}

func TestWhatLinknameAndAssemblyName(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, links)
	d := judge(t, dir)
	if got := found(d, dir); !slices.Equal(got, []string{}) {
		t.Errorf("found %q, want nothing", got)
	}
	if d.Roots == 0 {
		t.Error("no root, want some")
	}
}

// inTest holds a push-form directive that only the package's test file holds: Pushed, an
// exported function of that file, is named by nothing else.
var inTest = map[string]string{
	"internal/t/t.go": `package t
func pushed() int
`,
	"internal/t/empty.s": "",
	"internal/t/t_test.go": `package t
import _ "unsafe"
//go:linkname Pushed example.com/m/internal/t.pushed
func Pushed() int { return 1 }
`,
}

func TestALinknameInATestFileIsRead(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, inTest)
	if got := found(judge(t, dir), dir); !slices.Equal(got, []string{}) {
		t.Errorf("found %q, want nothing", got)
	}
}

// notFunctions holds an assembly file that names only variables, as ·Name(SB) and as
// path·Name(SB), beside a program that calls data.Used and not data.Unused.
var notFunctions = map[string]string{
	"main.go": `package main
import "example.com/m/internal/data"
func main() { data.Used() }
`,
	"internal/data/data.go": `package data
var table, mask uint64
func Used() {}
func Unused() {}
`,
	"internal/data/data.s": "#include \"textflag.h\"\n" +
		"DATA ·table+0(SB)/8, $1\n" +
		"GLOBL ·table(SB), RODATA, $8\n" +
		"DATA example.com∕m∕internal∕data·mask+0(SB)/8, $2\n" +
		"GLOBL example.com∕m∕internal∕data·mask(SB), RODATA, $8\n",
}

func TestAnAssemblyNameThatIsNoFunctionRootsNothing(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, notFunctions)
	d := judge(t, dir)
	want := []string{"internal/data/data.go:4:6 Unused"}
	if got := found(d, dir); !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
	// main's init and main alone: neither variable is a root.
	if d.Roots != 2 {
		t.Errorf("%d roots, want 2", d.Roots)
	}
}
