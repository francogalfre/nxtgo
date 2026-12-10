package response

import (
	"go/ast"
	"go/types"

	"github.com/francogalfre/nxtgo/internal/analyzer"
)

type writerKind int

const (
	writerNone writerKind = iota
	writerExact
	writerWrapped
	// writerOpaque is an interface or value nxtgo cannot tell apart from a response writer.
	writerOpaque
	// writerOther is a concrete writer that is not a response, such as a bytes.Buffer.
	writerOther
)

// writerOf tells http.ResponseWriter from types that wrap it and from other writers.
func writerOf(t types.Type) writerKind {
	switch {
	case t == nil:
		return writerOpaque
	case analyzer.IsNamed(t, "net/http", "ResponseWriter"):
		return writerExact
	case hasMethods(t, "Header", "WriteHeader", "Write"):
		return writerWrapped
	case types.IsInterface(t):
		return writerOpaque
	case hasMethods(t, "Write"):
		return writerOther
	}

	return writerNone
}

func hasMethods(t types.Type, names ...string) bool {
	if _, isPointer := t.Underlying().(*types.Pointer); !isPointer && !types.IsInterface(t) {
		t = types.NewPointer(t)
	}

	methods := types.NewMethodSet(t)
	for _, name := range names {
		if methods.Lookup(nil, name) == nil {
			return false
		}
	}

	return true
}

// carriesWriter is true for the response writer and for types that wrap it.
func carriesWriter(t types.Type) bool {
	kind := writerOf(t)

	return t != nil && (kind == writerExact || kind == writerWrapped)
}

func isResponseWriter(t types.Type) bool {
	return writerOf(t) == writerExact
}

func isEncoder(t types.Type) bool {
	return analyzer.IsNamed(t, "encoding/json", "Encoder")
}

// encoderWriter classifies the writer a json.Encoder was created with.
func (current *scope) encoderWriter(encoder ast.Expr) writerKind {
	tracedFrame, traced := current.frame.Trace(encoder)

	creation, ok := traced.(*ast.CallExpr)
	if !ok || len(creation.Args) != 1 || !analyzer.IsFunction(tracedFrame.Callee(creation), "encoding/json", "NewEncoder") {
		return writerOpaque
	}

	return writerOf(tracedFrame.Type(creation.Args[0]))
}
