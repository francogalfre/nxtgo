package flow

import (
	"go/ast"
	"go/token"
	"go/types"
)

// origin returns the only expression a local variable was ever assigned.
func (frame *Frame) origin(object types.Object) (ast.Expr, bool) {
	expr, found := frame.assignments()[object]

	return expr, found && expr != nil
}

// assignments maps each variable assigned in the body to its single assignment.
// A variable assigned more than once, or that also gets a value from outside the body, maps to nil.
func (frame *Frame) assignments() map[types.Object]ast.Expr {
	if frame.origins == nil {
		frame.origins = collectOrigins(frame)
	}

	return frame.origins
}

func collectOrigins(frame *Frame) map[types.Object]ast.Expr {
	origins := make(map[types.Object]ast.Expr)

	record := func(target ast.Expr, value ast.Expr) {
		identifier, ok := target.(*ast.Ident)
		if !ok || identifier.Name == "_" {
			return
		}

		object := frame.Info.ObjectOf(identifier)
		if object == nil {
			return
		}

		_, seen := origins[object]
		if seen || object.Pos() < frame.Body.Pos() || object.Pos() > frame.Body.End() {
			value = nil
		}

		origins[object] = value
	}

	ast.Inspect(frame.Body, func(node ast.Node) bool {
		recordNode(frame, node, record)

		return true
	})

	return origins
}

func recordNode(frame *Frame, node ast.Node, record func(ast.Expr, ast.Expr)) {
	switch typed := node.(type) {
	case *ast.AssignStmt:
		recordAssignment(typed, record)
	case *ast.IncDecStmt:
		record(typed.X, nil)
	case *ast.RangeStmt:
		record(typed.Key, nil)
		record(typed.Value, nil)
	case *ast.ValueSpec:
		recordNames(typed, record)
	case *ast.FuncLit:
		recordFields(typed.Type.Params, record)
		recordFields(typed.Type.Results, record)
	case *ast.UnaryExpr:
		if typed.Op == token.AND && types.IsInterface(frame.Info.TypeOf(typed.X)) {
			record(typed.X, nil)
		}
	}
}

func recordAssignment(statement *ast.AssignStmt, record func(ast.Expr, ast.Expr)) {
	if statement.Tok != token.ASSIGN && statement.Tok != token.DEFINE {
		for _, target := range statement.Lhs {
			record(target, nil)
		}

		return
	}

	for position, target := range statement.Lhs {
		switch {
		case len(statement.Lhs) == len(statement.Rhs):
			record(target, statement.Rhs[position])
		case len(statement.Rhs) == 1:
			record(target, statement.Rhs[0])
		}
	}
}

func recordNames(spec *ast.ValueSpec, record func(ast.Expr, ast.Expr)) {
	for position, identifier := range spec.Names {
		switch {
		case len(spec.Values) == len(spec.Names):
			record(identifier, spec.Values[position])
		case len(spec.Values) == 1:
			record(identifier, spec.Values[0])
		default:
			record(identifier, nil)
		}
	}
}

func recordFields(list *ast.FieldList, record func(ast.Expr, ast.Expr)) {
	if list == nil {
		return
	}

	for _, field := range list.List {
		for _, name := range field.Names {
			record(name, nil)
		}
	}
}
