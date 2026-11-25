package gocheckcompilerdirectives

// Color is a display color.
type Color int

// The colors.
const (
	Red Color = iota
	Green
)

//go:genrate stringer -type=Color
