package response

import (
	"go/ast"
	"strings"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/analyzer/flow"
	"github.com/francogalfre/nxtgo/internal/analyzer/literal"
)

// rememberContentType records w.Header().Set("Content-Type", ...) and forgets what it cannot read.
func (current *scope) rememberContentType(method string, call *ast.CallExpr) {
	name, nameOK := current.frame.ConstString(call.Args[0])
	if nameOK && !strings.EqualFold(name, "Content-Type") {
		return
	}

	value, valueOK := current.frame.ConstString(call.Args[1])

	switch {
	case !nameOK || !valueOK || (method == "Add" && current.contentType != ""):
		current.contentType = unknownContentType
	default:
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

	current.writeBytes(call, false)
}

// writeBytes records bytes whose value is not visible; textDefault says an unset Content-Type means text.
func (current *scope) writeBytes(call *ast.CallExpr, textDefault bool) {
	media, _, _ := strings.Cut(current.contentType, ";")
	media = strings.TrimSpace(media)

	if !strings.Contains(media, "json") {
		current.noteWrite(write{status: effective(current.status)}, call)
	}

	switch {
	case strings.HasPrefix(media, "text/") || (media == "" && textDefault):
		current.addWithStatus(analyzer.KindText, nil, call)
	case strings.Contains(media, "json"):
		current.addJSON(current.frame, nil, call)
	case isBinaryMedia(media):
		current.addWithStatus(analyzer.KindBinary, nil, call)
	default:
		current.warnAt(call, "response content is unknown",
			"set Content-Type with w.Header().Set before writing so nxtgo knows what is sent")
		current.addWithStatus(analyzer.KindUnknown, nil, call)
	}
}

func isBinaryMedia(media string) bool {
	for _, prefix := range []string{"image/", "audio/", "video/", "font/", "application/octet-stream", "application/pdf", "application/zip"} {
		if strings.HasPrefix(media, prefix) {
			return true
		}
	}

	return false
}

func isMarshal(frame *flow.Frame, call *ast.CallExpr) bool {
	function := frame.Callee(call)

	return len(call.Args) > 0 &&
		(analyzer.IsFunction(function, "encoding/json", "Marshal") || analyzer.IsFunction(function, "encoding/json", "MarshalIndent"))
}

// addWithStatus records a response whose status is statusExpr, or the current one when it is nil.
func (current *scope) addWithStatus(kind analyzer.Kind, statusExpr ast.Expr, sink *ast.CallExpr) {
	status := current.status

	if statusExpr != nil {
		var known bool

		status, known = current.frame.ConstInt(statusExpr)
		if !known {
			current.warnStatus(sink)
		}
	} else if current.statusUnknown {
		current.warnStatus(sink)
	}

	current.add(analyzer.Response{Status: status, Kind: kind})
}

// addJSON records a JSON response; a nil expr means a JSON body whose value is not visible.
func (current *scope) addJSON(frame *flow.Frame, expr ast.Expr, sink *ast.CallExpr) {
	value := analyzer.Value{}
	if expr != nil {
		value = literal.Of(frame, expr)
	}

	if current.statusUnknown {
		current.warnStatus(sink)
	}

	current.noteWrite(write{status: effective(current.status), json: true}, sink)
	current.add(analyzer.Response{Status: current.status, Kind: analyzer.KindJSON, Value: value})
	current.warnUnknown(frame, expr, sink, value)
}
