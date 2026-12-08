package flow

import (
	"go/ast"
	"go/token"
	"go/types"
)

// origin returns the only expression a local variable was ever assigned.
func (frame *Frame) origin(object types.Object) (ast.Expr, bool) {
	if frame.origins == nil {
		frame.origins = collectOrigins(frame)
	}

	expr, found := frame.origins[object]

	return expr, found && expr != nil
}

// collectOrigins maps each variable to its single assignment; a reassigned variable maps to nil.
func collectOrigins(frame *Frame) map[types.Object]ast.Expr {
	origins := make(map[types.Object]ast.Expr)

	record := func(identifier *ast.Ident, value ast.Expr) {
		object := frame.Info.ObjectOf(identifier)
		if object == nil || identifier.Name == "_" {
			return
		}

		if _, seen := origins[object]; seen {
			value = nil
		}

		origins[object] = value
	}

	ast.Inspect(frame.Body, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.AssignStmt:
			if typed.Tok == token.ASSIGN || typed.Tok == token.DEFINE {
				recordPairs(typed.Lhs, typed.Rhs, record)
			}
		case *ast.ValueSpec:
			recordNames(typed, record)
		}

		return true
	})

	return origins
}

func recordPairs(left []ast.Expr, right []ast.Expr, record func(*ast.Ident, ast.Expr)) {
	for position, target := range left {
		identifier, ok := target.(*ast.Ident)
		if !ok {
			continue
		}

		switch {
		case len(left) == len(right):
			record(identifier, right[position])
		case len(right) == 1:
			record(identifier, right[0])
		}
	}
}

func recordNames(spec *ast.ValueSpec, record func(*ast.Ident, ast.Expr)) {
	for position, identifier := range spec.Names {
		switch {
		case len(spec.Values) == len(spec.Names):
			record(identifier, spec.Values[position])
		case len(spec.Values) == 1:
			record(identifier, spec.Values[0])
		}
	}
}
