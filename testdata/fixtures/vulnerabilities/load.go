// Package load reads records with example.com/parser, whose version has a known vulnerability in
// the suite's database.
package load

import "example.com/parser"

// Fields returns the fields of one record.
func Fields(record string) []string {
	return parser.Parse(record)
}
