package flow

import (
	"go/ast"
	"go/constant"
	"go/types"
)

const maxDepth = 2

// Frame is one function body being read, with the arguments its caller passed.
type Frame struct {
	Info     *types.Info
	Body     *ast.BlockStmt
	TypeArgs map[*types.TypeParam]types.Type
	depth    int
	parent   *Frame
	args     map[types.Object]ast.Expr
	origins  map[types.Object]ast.Expr
	index    *Index
}

// Resolve strips parentheses and &, and replaces a parameter by the argument the caller passed.
func (frame *Frame) Resolve(expr ast.Expr) (*Frame, ast.Expr) {
	for range maxDepth + 1 {
		expr = unwrap(expr)

		identifier, ok := expr.(*ast.Ident)
		if !ok || frame.parent == nil {
			return frame, expr
		}

		argument, found := frame.args[frame.Info.Uses[identifier]]
		if !found {
			return frame, expr
		}

		frame, expr = frame.parent, argument
	}

	return frame, unwrap(expr)
}

// Trace also follows a local variable to the one expression that defined it.
func (frame *Frame) Trace(expr ast.Expr) (*Frame, ast.Expr) {
	for range 8 {
		frame, expr = frame.Resolve(expr)

		identifier, ok := expr.(*ast.Ident)
		if !ok {
			return frame, expr
		}

		origin, found := frame.origin(frame.Info.ObjectOf(identifier))
		if !found {
			return frame, expr
		}

		expr = origin
	}

	return frame, expr
}

// Type is the static type of expr at its call site, with type parameters replaced.
func (frame *Frame) Type(expr ast.Expr) types.Type {
	resolved, expression := frame.Resolve(expr)

	return resolved.Substitute(resolved.Info.TypeOf(expression))
}

func (frame *Frame) ConstInt(expr ast.Expr) (int, bool) {
	resolved, expression := frame.Resolve(expr)

	value := resolved.Info.Types[expression].Value
	if value == nil || value.Kind() != constant.Int {
		return 0, false
	}

	number, exact := constant.Int64Val(value)

	return int(number), exact
}

func (frame *Frame) ConstString(expr ast.Expr) (string, bool) {
	resolved, expression := frame.Resolve(expr)

	value := resolved.Info.Types[expression].Value
	if value == nil || value.Kind() != constant.String {
		return "", false
	}

	return constant.StringVal(value), true
}

func unwrap(expr ast.Expr) ast.Expr {
	for {
		switch typed := expr.(type) {
		case *ast.ParenExpr:
			expr = typed.X
		case *ast.UnaryExpr:
			if typed.Op.String() != "&" {
				return expr
			}

			expr = typed.X
		default:
			return expr
		}
	}
}
