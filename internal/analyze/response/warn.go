package response

import (
	"go/ast"
	"go/types"

	"github.com/francogalfre/nxtgo/internal/analyze"
	"github.com/francogalfre/nxtgo/internal/analyze/flow"
)

func (current *scope) warnUnknown(frame *flow.Frame, expr ast.Expr, sink *ast.CallExpr, value analyze.Value) {
	position := current.fileSet.Position(sink.Pos())

	if value.Type == nil {
		current.warnings = append(current.warnings, analyze.Warning{
			Position: position, Method: current.method, Message: "response type is unknown", Hint: unknownHint(frame, expr, sink),
		})

		return
	}

	for _, field := range value.Fields {
		if field.Value.Type == nil {
			current.warnings = append(current.warnings, analyze.Warning{
				Position: position, Method: current.method, Message: "response field " + field.Name + " is unknown",
				Hint: "give the value a concrete type in the map literal or return a struct",
			})
		}
	}
}

func unknownHint(frame *flow.Frame, expr ast.Expr, sink *ast.CallExpr) string {
	typeName := "unknown"
	suggestion := "annotate the handler"

	if expr != nil {
		if t := frame.Type(expr); t != nil {
			typeName = types.TypeString(t, nil)
		}

		tracedFrame, traced := frame.Trace(expr)
		if origin, ok := traced.(*ast.CallExpr); ok && tracedFrame.Callee(origin) != nil {
			suggestion = "return a concrete type from " + tracedFrame.Callee(origin).Name() + " or annotate the handler"
		}
	}

	return "the value passed to " + frame.Callee(sink).Name() + " has static type " + typeName + "; " + suggestion
}
