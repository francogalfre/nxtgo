package analyzer

import "go/types"

// IsNamed reports whether t, or the type it points to, is the named type path.name.
func IsNamed(t types.Type, path string, name string) bool {
	if pointer, ok := t.(*types.Pointer); ok {
		t = pointer.Elem()
	}

	named, ok := t.(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return false
	}

	return named.Obj().Pkg().Path() == path && named.Obj().Name() == name
}

// IsFormParser reports whether fn is a method of http.Request that parses the body as a form.
func IsFormParser(fn *types.Func) bool {
	if fn == nil {
		return false
	}

	receiver := fn.Type().(*types.Signature).Recv()
	if receiver == nil || !IsNamed(receiver.Type(), "net/http", "Request") {
		return false
	}

	switch fn.Name() {
	case "ParseForm", "ParseMultipartForm", "FormValue", "PostFormValue", "FormFile":
		return true
	}

	return false
}

// IsFunction reports whether fn is the package-level function path.name.
func IsFunction(fn *types.Func, path string, name string) bool {
	if fn == nil || fn.Pkg() == nil || fn.Name() != name || fn.Pkg().Path() != path {
		return false
	}

	return fn.Type().(*types.Signature).Recv() == nil
}
