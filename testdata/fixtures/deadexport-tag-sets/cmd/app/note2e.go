//go:build !e2e

package main

import "example.com/tagsets/internal/lib"

func init() { lib.ByNotE2E() }
