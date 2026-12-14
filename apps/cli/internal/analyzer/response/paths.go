package response

import "go/ast"

// ifStatement keeps the arms exclusive; an arm that checks the result of a write is its failure path.
func (current *scope) ifStatement(statement *ast.IfStmt) {
	writes := current.writes

	current.walk(statement.Init, statement.Cond)

	after := current.written
	failurePath := current.writes > writes || current.checksWrite(statement.Cond)

	if failurePath {
		current.written = nil
	}

	start := current.written
	current.walk(statement.Body)

	then := current.written
	current.written = start
	current.walk(statement.Else)
	current.written = union(then, current.written)

	if failurePath {
		current.written = after
	}
}

// clauses walks the cases of a switch or select, each from the state before it.
func (current *scope) clauses(body *ast.BlockStmt) {
	before := current.written
	after := before

	for _, clause := range body.List {
		current.written = before
		current.walk(clause)
		after = union(after, current.written)
	}

	current.written = after
}

func (current *scope) iteration(statement ast.Node) {
	switch typed := statement.(type) {
	case *ast.ForStmt:
		current.walk(typed.Init, typed.Cond, typed.Post)
		current.loop(typed.Body, typed)
	case *ast.RangeStmt:
		current.walk(typed.X)
		current.loop(typed.Body, typed)
	}
}

// loop counts a body write that falls through twice, since the next iteration repeats it.
func (current *scope) loop(body *ast.BlockStmt, sink ast.Node) {
	before := current.written
	current.written = nil
	current.walk(body)

	inside := current.written
	current.written = before

	for _, repeated := range inside {
		current.noteWrite(repeated, sink)
		current.noteWrite(repeated, sink)
	}
}

// closure walks a function literal, whose writes happen only where it is called.
func (current *scope) closure(body *ast.BlockStmt) {
	before, returned := current.written, current.returned
	current.written, current.returned = nil, nil
	current.walk(body)
	current.written, current.returned = before, returned
}

func (current *scope) assignment(statement *ast.AssignStmt) {
	writes := current.writes

	if allBlank(statement.Lhs) && len(statement.Rhs) == 1 {
		current.discard(statement.Rhs[0])
	}

	for _, expression := range statement.Rhs {
		current.walk(expression)
	}

	for _, target := range statement.Lhs {
		current.walk(target)

		if identifier, ok := target.(*ast.Ident); ok {
			current.writeResults[current.frame.Info.ObjectOf(identifier)] = current.writes > writes
		}
	}
}

func (current *scope) checksWrite(condition ast.Expr) bool {
	found := false

	ast.Inspect(condition, func(node ast.Node) bool {
		if identifier, ok := node.(*ast.Ident); ok {
			found = found || current.writeResults[current.frame.Info.ObjectOf(identifier)]
		}

		return !found
	})

	return found
}

func (current *scope) walk(nodes ...ast.Node) {
	for _, node := range nodes {
		if node != nil {
			ast.Walk(current, node)
		}
	}
}
