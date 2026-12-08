package response

import (
	"go/ast"
	"go/types"
	"strings"

	"github.com/francogalfre/nxtgo/internal/analyze"
	"github.com/francogalfre/nxtgo/internal/analyze/flow"
	"github.com/francogalfre/nxtgo/internal/analyze/literal"
)

func isResponseWriter(t types.Type) bool {
	return analyze.IsNamed(t, "net/http", "ResponseWriter")
}

func isEncoder(t types.Type) bool {
	return analyze.IsNamed(t, "encoding/json", "Encoder")
}

// rememberContentType records w.Header().Set("Content-Type", ...).
func (current *scope) rememberContentType(selector *ast.SelectorExpr, call *ast.CallExpr) {
	header, ok := selector.X.(*ast.CallExpr)
	if !ok || current.frame.Callee(header) == nil || current.frame.Callee(header).Name() != "Header" {
		return
	}

	name, nameOK := current.frame.ConstString(call.Args[0])
	value, valueOK := current.frame.ConstString(call.Args[1])

	if nameOK && valueOK && strings.EqualFold(name, "Content-Type") {
		current.contentType = strings.ToLower(value)
	}
}

// write handles w.Write: bytes from json.Marshal are JSON, anything else follows the Content-Type.
func (current *scope) write(call *ast.CallExpr) {
	tracedFrame, traced := current.frame.Trace(call.Args[0])

	if marshal, ok := traced.(*ast.CallExpr); ok && isMarshal(tracedFrame, marshal) {
		current.addJSON(tracedFrame, marshal.Args[0], call)

		return
	}

	switch {
	case strings.HasPrefix(current.contentType, "text/"):
		current.addWithStatus(analyze.KindText, nil)
	case strings.Contains(current.contentType, "json"):
		current.addJSON(current.frame, nil, call)
	default:
		current.addWithStatus(analyze.KindBinary, nil)
	}
}

func isMarshal(frame *flow.Frame, call *ast.CallExpr) bool {
	function := frame.Callee(call)

	return len(call.Args) > 0 &&
		(analyze.IsFunction(function, "encoding/json", "Marshal") || analyze.IsFunction(function, "encoding/json", "MarshalIndent"))
}

// addJSON records a JSON response; a nil expr means a JSON body whose value is not visible.
func (current *scope) addJSON(frame *flow.Frame, expr ast.Expr, sink *ast.CallExpr) {
	value := analyze.Value{}
	if expr != nil {
		value = literal.Of(frame, expr)
	}

	current.add(analyze.Response{Status: current.status, Kind: analyze.KindJSON, Value: value})
	current.warnUnknown(frame, expr, sink, value)
}
