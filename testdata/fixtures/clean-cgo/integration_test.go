//go:build integration

package main

import "testing"

func TestGreetingIntegration(t *testing.T) {
	t.Fatal("a test behind a discovered tag must not run (section 5, rule 4)")
}
