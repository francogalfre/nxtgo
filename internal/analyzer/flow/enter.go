package flow

import (
	"go/ast"
	"go/types"
)

// Callee returns the function a call invokes, or nil for builtins, conversions and function values.
func (frame *Frame) Callee(call *ast.CallExpr) *types.Func {
	identifier := calleeIdentifier(call.Fun)
	if identifier == nil {
		return nil
	}

	function, _ := frame.Info.Uses[identifier].(*types.Func)

	return function
}

// Enter returns a frame for the body of a module-local function, at most maxDepth levels deep.
func (frame *Frame) Enter(call *ast.CallExpr) (*Frame, bool) {
	function := frame.Callee(call)
	if function == nil || frame.depth >= maxDepth {
		return nil, false
	}

	found, ok := frame.index.entries[function.Origin().Pos()]
	if !ok {
		return nil, false
	}

	child := &Frame{
		Info: found.info, Body: found.declaration.Body, depth: frame.depth + 1, parent: frame,
		args: make(map[types.Object]ast.Expr), TypeArgs: make(map[*types.TypeParam]types.Type), index: frame.index,
	}
	child.bindArguments(found.declaration, call)
	child.bindTypeArguments(function, calleeIdentifier(call.Fun))

	return child, true
}

// bindArguments binds parameters to the caller's arguments, except those a call cannot map one to one.
func (frame *Frame) bindArguments(declaration *ast.FuncDecl, call *ast.CallExpr) {
	if len(call.Args) == 1 {
		if _, spread := frame.parent.Info.TypeOf(call.Args[0]).(*types.Tuple); spread {
			return
		}
	}

	position := 0

	for _, field := range declaration.Type.Params.List {
		_, variadic := field.Type.(*ast.Ellipsis)

		for _, name := range field.Names {
			object := frame.Info.Defs[name]
			_, reassigned := frame.assignments()[object]

			if position < len(call.Args) && object != nil && !variadic && !reassigned {
				frame.args[object] = call.Args[position]
			}

			position++
		}
	}
}

func (frame *Frame) bindTypeArguments(function *types.Func, identifier *ast.Ident) {
	instance, ok := frame.parent.Info.Instances[identifier]
	if !ok {
		return
	}

	parameters := function.Origin().Type().(*types.Signature).TypeParams()
	for position := range instance.TypeArgs.Len() {
		frame.TypeArgs[parameters.At(position)] = frame.parent.Substitute(instance.TypeArgs.At(position))
	}
}

func calleeIdentifier(expr ast.Expr) *ast.Ident {
	switch typed := expr.(type) {
	case *ast.Ident:
		return typed
	case *ast.SelectorExpr:
		return typed.Sel
	case *ast.IndexExpr:
		return calleeIdentifier(typed.X)
	case *ast.IndexListExpr:
		return calleeIdentifier(typed.X)
	case *ast.ParenExpr:
		return calleeIdentifier(typed.X)
	}

	return nil
}

// Calls visits every call of the body in source order and descends into module-local helpers.
func (frame *Frame) Calls(visit func(*Frame, *ast.CallExpr)) {
	ast.Inspect(frame.Body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}

		visit(frame, call)

		if child, entered := frame.Enter(call); entered {
			child.Calls(visit)
		}

		return true
	})
}

// Frames visits the body itself and every module-local helper body it reaches, in source order.
func (frame *Frame) Frames(visit func(*Frame)) {
	visit(frame)

	ast.Inspect(frame.Body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}

		if child, entered := frame.Enter(call); entered {
			child.Frames(visit)
		}

		return true
	})
}
