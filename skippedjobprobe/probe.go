// Package skippedjobprobe does not compile, on purpose: it makes the job floor fail for the trial of
// pull request 16. The next commit reverts it.
package skippedjobprobe

func fails() int { return undefinedOnPurpose }
