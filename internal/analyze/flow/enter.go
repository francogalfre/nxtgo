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

func (frame *Frame) bindArguments(declaration *ast.FuncDecl, call *ast.CallExpr) {
	position := 0

	for _, field := range declaration.Type.Params.List {
		for _, name := range field.Names {
			if position < len(call.Args) {
				frame.args[frame.Info.Defs[name]] = call.Args[position]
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
