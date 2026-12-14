// Package escape tells whether a map or slice may be changed by code nxtgo cannot follow.
package escape

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/francogalfre/nxtgo/internal/analyzer/flow"
)

type tracker struct {
	parents map[*ast.BlockStmt]map[ast.Node]ast.Node
	visited map[types.Object]bool
}

func newTracker() *tracker {
	return &tracker{parents: make(map[*ast.BlockStmt]map[ast.Node]ast.Node), visited: make(map[types.Object]bool)}
}

// Changed reports whether the contents of the map built by literal may differ from what it lists.
func Changed(frame *flow.Frame, literal ast.Expr) bool {
	return newTracker().leaks(frame, literal)
}

// Rebound reports whether a variable holding expr may be overwritten through its address.
func Rebound(frame *flow.Frame, expr ast.Expr) bool {
	tracker := newTracker()
	rebound := false

	frame.Variables(expr, func(holder *flow.Frame, object types.Object) {
		rebound = rebound || tracker.addressLeaks(holder, object)
	})

	return rebound
}

func (tracker *tracker) addressLeaks(frame *flow.Frame, object types.Object) bool {
	for _, use := range uses(frame, object) {
		parent := tracker.parent(frame, use)

		if address, ok := parent.(*ast.UnaryExpr); ok && address.Op == token.AND && tracker.leaks(frame, address) {
			return true
		}

		if selector, ok := parent.(*ast.SelectorExpr); ok && takesAddress(frame.Info.Selections[selector]) {
			return true
		}
	}

	return false
}

// variable follows every use of object, once.
func (tracker *tracker) variable(frame *flow.Frame, object types.Object) bool {
	if tracker.visited[object] {
		return false
	}

	tracker.visited[object] = true

	for _, use := range uses(frame, object) {
		if tracker.leaks(frame, use) {
			return true
		}
	}

	return false
}

func uses(frame *flow.Frame, object types.Object) []*ast.Ident {
	var found []*ast.Ident

	ast.Inspect(frame.Body, func(node ast.Node) bool {
		if identifier, ok := node.(*ast.Ident); ok && object != nil && frame.Info.Uses[identifier] == object {
			found = append(found, identifier)
		}

		return true
	})

	return found
}

func takesAddress(selection *types.Selection) bool {
	if selection == nil || selection.Kind() != types.MethodVal {
		return false
	}

	receiver := selection.Obj().Type().(*types.Signature).Recv()
	_, pointer := receiver.Type().(*types.Pointer)

	return pointer
}

func (tracker *tracker) parent(frame *flow.Frame, node ast.Node) ast.Node {
	parents, built := tracker.parents[frame.Body]
	if !built {
		parents = parentsOf(frame.Body)
		tracker.parents[frame.Body] = parents
	}

	return parents[node]
}

func parentsOf(body *ast.BlockStmt) map[ast.Node]ast.Node {
	parents := make(map[ast.Node]ast.Node)

	var stack []ast.Node

	ast.Inspect(body, func(node ast.Node) bool {
		if node == nil {
			stack = stack[:len(stack)-1]

			return true
		}

		if len(stack) > 0 {
			parents[node] = stack[len(stack)-1]
		}

		stack = append(stack, node)

		return true
	})

	return parents
}
