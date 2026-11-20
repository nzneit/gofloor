package repo

import "slices"

// baselineExperiments holds, for each supported release, the experiments that
// Go switches on by default for linux/amd64, as
// go list -f '{{context.ToolTags}}' gives them under that release's toolchain.
var baselineExperiments = map[string][]string{
	"1.26": {"dwarf5", "greenteagc", "randomizedheapbase64", "regabiargs", "regabiwrappers"},
	"1.27": {"dwarf5", "greenteagc", "jsonv2", "randomizedheapbase64", "regabiargs", "regabiwrappers", "sizespecializedmalloc"},
}

// BaselineExperiments returns the experiments that Go switches on by default
// for linux/amd64 in the release of toolchain (such as "go1.27.3"), sorted; nil
// for a release this version has no entry for. Their goexperiment tags hold
// when files are judged.
func BaselineExperiments(toolchain string) []string {
	// A toolchain not of the form go1.N.P reads as go1.0.0, which has no entry.
	v, _ := parseToolchainLine(toolchain)
	return slices.Clone(baselineExperiments[v.release()])
}
