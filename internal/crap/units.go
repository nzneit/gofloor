package crap

import (
	"go/ast"
	"go/token"
)

// position is a place in a file as the file has it, whatever a //line comment
// says: a line and a byte column, each from 1, as go/token and a profile write
// them.
type position struct{ line, col int }

// unit is one unit of 4.1: the name a finding prints, the place it stands at (a
// declaration's name, a literal's func keyword), its span from its func keyword
// to its closing brace, both included, and its branches (4.2).
type unit struct {
	name         string
	at, from, to position
	branches     int
}

// unitsOf gives the units of the parsed file f in source order: each function
// or method declaration with a body whose name is not _, and each outermost
// function literal outside every function declaration, in a variable's value,
// a constant's expression or a type. A literal inside a function declaration
// is part of it.
func unitsOf(fset *token.FileSet, f *ast.File) []unit {
	at := func(p token.Pos) position {
		q := fset.PositionFor(p, false)
		return position{q.Line, q.Column}
	}
	var units []unit
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			if d.Body != nil && d.Name.Name != "_" {
				units = append(units, unit{d.Name.Name, at(d.Name.Pos()), at(d.Type.Func), at(d.Body.Rbrace), branches(d)})
			}
		case *ast.GenDecl:
			ast.Inspect(d, func(n ast.Node) bool {
				lit, ok := n.(*ast.FuncLit)
				if !ok {
					return true
				}
				units = append(units, unit{"function literal", at(lit.Type.Func), at(lit.Type.Func), at(lit.Body.Rbrace), branches(lit)})
				return false
			})
		}
	}
	return units
}

// branches gives 1, plus one for each if, for, for range, case of a switch or a
// select that is not default, && and || inside n, a function literal's
// included: gocyclo v0.6.0's count (4.2).
func branches(n ast.Node) int {
	count := 1
	ast.Inspect(n, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt:
			count++
		case *ast.CaseClause:
			if node.List != nil {
				count++
			}
		case *ast.CommClause:
			if node.Comm != nil {
				count++
			}
		case *ast.BinaryExpr:
			if node.Op == token.LAND || node.Op == token.LOR {
				count++
			}
		}
		return true
	})
	return count
}
