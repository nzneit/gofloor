package main

import (
	"runtime"
	"testing"

	"github.com/nzneit/gofloor/internal/repo"
)

// TestFailsOnPurpose fails in one job of the proofs, Linux under Go 1.26, to see the job
// proofs-passed turn red. The next commit takes it out.
func TestFailsOnPurpose(t *testing.T) {
	if runtime.GOOS == "linux" && repo.OlderRelease(runtime.Version(), genericMethodsToolchain) {
		t.Fatal("this job fails on purpose")
	}
}
