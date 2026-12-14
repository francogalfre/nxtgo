package response

import "go/ast"

// poison marks every status an unreadable call may write as unknown, along with what follows it.
func (current *scope) poison(call *ast.CallExpr) {
	statuses := []int{effective(current.status)}

	for _, argument := range call.Args {
		if status, ok := current.frame.ConstInt(argument); ok && status >= 100 && status <= 599 {
			statuses = append(statuses, status)
		}
	}

	for _, previous := range current.written {
		statuses = append(statuses, previous.status)
	}

	for _, status := range statuses {
		current.doubled[status] = true
	}

	current.written = union(current.written, []write{{status: statuses[0], opaque: true}})
}

// deferred warns when a deferred or concurrent call may write, since it does not run in source order.
func (current *scope) deferred(call *ast.CallExpr) {
	_, target := current.frame.Trace(call.Fun)
	if !current.mentionsWriter(call) && !current.mentionsWriter(target) {
		return
	}

	current.deferredWrite = true
	current.warnAt(call, "a deferred or concurrent call may write the response",
		"write the response in the handler body so nxtgo can see it")
}

func (current *scope) mentionsWriter(root ast.Node) bool {
	found := false

	ast.Inspect(root, func(node ast.Node) bool {
		if expression, ok := node.(ast.Expr); ok && carriesWriter(current.frame.Type(expression)) {
			found = true
		}

		return !found
	})

	return found
}
