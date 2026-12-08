package load

import "go/types"

// isHandlerSignature reports whether function is exactly func(http.ResponseWriter, *http.Request) with no results.
func isHandlerSignature(function *types.Func) bool {
	signature, isSignature := function.Type().(*types.Signature)
	if !isSignature || signature.Results().Len() != 0 || signature.Params().Len() != 2 || signature.Variadic() {
		return false
	}
	if signature.TypeParams().Len() != 0 {
		return false
	}
	responseWriter := signature.Params().At(0).Type()
	pointer, isPointer := types.Unalias(signature.Params().At(1).Type()).(*types.Pointer)
	return isHTTPNamed(responseWriter, "ResponseWriter") && isPointer && isHTTPNamed(pointer.Elem(), "Request")
}

func isHTTPNamed(candidate types.Type, name string) bool {
	named, isNamed := types.Unalias(candidate).(*types.Named)
	if !isNamed {
		return false
	}
	object := named.Obj()
	return object.Pkg() != nil && object.Pkg().Path() == "net/http" && object.Name() == name
}
