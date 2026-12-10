package tree

import (
	"sort"

	"github.com/francogalfre/nxtgo/internal/generators/typescript"
	"github.com/francogalfre/nxtgo/internal/semantics"
	"github.com/francogalfre/nxtgo/internal/semantics/convert"
)

// reachable returns every declaration the exports point at, directly or through other declarations.
func reachable(converter *convert.Converter, exports []typescript.Statement) []semantics.Declaration {
	var pending []semantics.Key

	for _, export := range exports {
		pending = append(pending, semantics.Refs(semantics.Type{Kind: semantics.KindObject, Fields: export.Fields})...)
		pending = append(pending, semantics.Refs(export.Alias)...)
	}

	return reachableFrom(converter, pending)
}

// reachableFrom returns the declarations of the keys and of everything they point at.
func reachableFrom(converter *convert.Converter, pending []semantics.Key) []semantics.Declaration {
	seen := map[semantics.Key]bool{}

	var found []semantics.Declaration

	for len(pending) > 0 {
		key := pending[0]
		pending = pending[1:]

		if seen[key] {
			continue
		}

		seen[key] = true
		declaration := converter.Declaration(key)
		found = append(found, declaration)
		pending = append(pending, semantics.Refs(semantics.Type{Kind: semantics.KindObject, Fields: declaration.Fields})...)
		pending = append(pending, semantics.Refs(declaration.Alias)...)
	}

	sort.Slice(found, func(left, right int) bool { return keyLess(found[left].Key(), found[right].Key()) })

	return found
}

func keyLess(left semantics.Key, right semantics.Key) bool {
	if left.Package != right.Package {
		return left.Package < right.Package
	}

	return left.Name < right.Name
}
