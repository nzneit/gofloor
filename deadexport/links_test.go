package main

import (
	"slices"
	"testing"
)

// links holds what only //go:linkname and assembly name: Pushed by the push form,
// target.Pulled by the pull-only form, Helper by ·Name(SB) and other.Other by
// path·Name(SB), in an amd64 assembly file, which the target's load compiles on every host.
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
