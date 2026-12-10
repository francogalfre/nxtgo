package generators

import "github.com/francogalfre/nxtgo/internal/semantics"

// Refs lists every declaration the declaration points at.
func Refs(declaration semantics.Declaration) []semantics.Key {
	fields := semantics.Refs(semantics.Type{Kind: semantics.KindObject, Fields: declaration.Fields})

	return append(fields, semantics.Refs(declaration.Alias)...)
}
