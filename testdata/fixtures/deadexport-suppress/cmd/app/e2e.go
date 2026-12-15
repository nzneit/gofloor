//go:build e2e

package main

import "example.com/deadexportsuppress/internal/s"

func init() { _ = s.ByE2E() }
