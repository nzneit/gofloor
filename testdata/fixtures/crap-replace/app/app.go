// Package app calls into the nested module sub.
package app

import "example.com/crapreplace/sub/s"

// Run returns s.Five of n.
func Run(n int) int { return s.Five(n) }
