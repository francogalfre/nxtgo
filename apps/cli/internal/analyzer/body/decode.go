package body

import (
	"go/ast"
	"go/types"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/analyzer/flow"
)

// decodeTarget recognizes Decoder.Decode and json.Unmarshal when their source is the request body.
func decodeTarget(frame *flow.Frame, call *ast.CallExpr) (ast.Expr, bool) {
	function := frame.Callee(call)
	if function == nil || len(call.Args) == 0 {
		return nil, false
	}

	selector, isSelector := call.Fun.(*ast.SelectorExpr)

	switch {
	case isSelector && function.Name() == "Decode" && analyzer.IsNamed(frame.Type(selector.X), "encoding/json", "Decoder"):
		return call.Args[0], decoderReadsBody(frame, selector.X)
	case analyzer.IsFunction(function, "encoding/json", "Unmarshal") && len(call.Args) == 2:
		return call.Args[1], bytesReadFromBody(frame, call.Args[0])
	}

	return nil, false
}

func decoderReadsBody(frame *flow.Frame, decoder ast.Expr) bool {
	tracedFrame, traced := frame.Trace(decoder)

	creation, ok := traced.(*ast.CallExpr)
	if !ok || len(creation.Args) == 0 {
		return false
	}

	return analyzer.IsFunction(tracedFrame.Callee(creation), "encoding/json", "NewDecoder") &&
		mentionsBody(tracedFrame, creation.Args[0])
}

func bytesReadFromBody(frame *flow.Frame, data ast.Expr) bool {
	tracedFrame, traced := frame.Trace(data)

	reading, ok := traced.(*ast.CallExpr)
	if !ok || len(reading.Args) == 0 {
		return false
	}

	return analyzer.IsFunction(tracedFrame.Callee(reading), "io", "ReadAll") &&
		mentionsBody(tracedFrame, reading.Args[0])
}

// mentionsBody accepts r.Body alone or wrapped in io.LimitReader and http.MaxBytesReader, through variables and parameters.
func mentionsBody(frame *flow.Frame, expr ast.Expr) bool {
	found := false

	ast.Inspect(expr, func(node ast.Node) bool {
		nested, isExpression := node.(ast.Expr)
		if !isExpression {
			return !found
		}

		tracedFrame, traced := frame.Trace(nested)

		selector, ok := traced.(*ast.SelectorExpr)
		if ok && selector.Sel.Name == "Body" && analyzer.IsNamed(tracedFrame.Info.TypeOf(selector.X), "net/http", "Request") {
			found = true
		}

		return !found
	})

	return found
}

func typeName(frame *flow.Frame, expr ast.Expr) string {
	t := frame.Type(expr)
	if t == nil {
		return "unknown"
	}

	return types.TypeString(t, nil)
}
