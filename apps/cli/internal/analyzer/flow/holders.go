package flow

import (
	"go/ast"
	"go/types"
)

// Variables visits every variable that holds the value of expr, from its use back to its origin.
func (frame *Frame) Variables(expr ast.Expr, visit func(*Frame, types.Object)) {
	for range 8 {
		identifier, ok := unwrap(expr).(*ast.Ident)
		if !ok {
			return
		}

		object := frame.Info.ObjectOf(identifier)
		visit(frame, object)

		if argument, bound := frame.args[object]; bound && frame.parent != nil {
			frame, expr = frame.parent, argument

			continue
		}

		origin, found := frame.origin(object)
		if !found {
			return
		}

		expr = origin
	}
}

// Parameter returns the helper frame and the parameter that receives the argument at position.
// The parameter is nil when it has no name, so the helper cannot use it.
func (frame *Frame) Parameter(call *ast.CallExpr, position int) (*Frame, types.Object, bool) {
	child, entered := frame.Enter(call)
	if !entered {
		return nil, nil, false
	}

	declaration := frame.index.entries[frame.Callee(call).Origin().Pos()].declaration
	current := 0

	for _, field := range declaration.Type.Params.List {
		_, variadic := field.Type.(*ast.Ellipsis)

		for _, name := range field.Names {
			if current == position {
				return child, child.Info.Defs[name], !variadic
			}

			current++
		}

		if len(field.Names) == 0 {
			if current == position {
				return child, nil, !variadic
			}

			current++
		}
	}

	return nil, nil, false
}
