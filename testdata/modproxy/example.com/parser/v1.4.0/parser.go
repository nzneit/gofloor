// Package parser is the dependency of gofloor's fixture for the row vulnerabilities: the
// module that the advisory of the suite's vulnerability database names.
package parser

import "strings"

// Parse returns the fields of line.
func Parse(line string) []string {
	return strings.Fields(line)
}
