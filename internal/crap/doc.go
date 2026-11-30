// Package crap judges each function of one module by the CRAP formula at 30 or
// higher (section 4), from the module's Go files and the profile of one
// measuring run, and counts the functions of exempt folders for the listing. A
// unit is a declaration with its literals folded in, or a literal outside every
// function declaration. Reads files only; runs nothing. Every bare section
// number in this package is one of the crap design,
// docs/specs/2026-11-29-crap-check-design.md.
package crap
