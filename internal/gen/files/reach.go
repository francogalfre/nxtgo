package files

import (
	"sort"

	"github.com/francogalfre/nxtgo/internal/gen/ts"
	"github.com/francogalfre/nxtgo/internal/jsonsem"
	"github.com/francogalfre/nxtgo/internal/jsonsem/convert"
)

// reachable returns every declaration the exports point at, directly or through other declarations.
func reachable(converter *convert.Converter, exports []ts.Statement) []jsonsem.Declaration {
	var pending []jsonsem.Key

	for _, export := range exports {
		pending = append(pending, jsonsem.Refs(jsonsem.Type{Kind: jsonsem.KindObject, Fields: export.Fields})...)
		pending = append(pending, jsonsem.Refs(export.Alias)...)
	}

	return reachableFrom(converter, pending)
}

// reachableFrom returns the declarations of the keys and of everything they point at.
func reachableFrom(converter *convert.Converter, pending []jsonsem.Key) []jsonsem.Declaration {
	seen := map[jsonsem.Key]bool{}

	var found []jsonsem.Declaration

	for len(pending) > 0 {
		key := pending[0]
		pending = pending[1:]

		if seen[key] {
			continue
		}

		seen[key] = true
		declaration := converter.Declaration(key)
		found = append(found, declaration)
		pending = append(pending, jsonsem.Refs(jsonsem.Type{Kind: jsonsem.KindObject, Fields: declaration.Fields})...)
		pending = append(pending, jsonsem.Refs(declaration.Alias)...)
	}

	sort.Slice(found, func(left, right int) bool { return keyLess(found[left].Key(), found[right].Key()) })

	return found
}

func keyLess(left jsonsem.Key, right jsonsem.Key) bool {
	if left.Package != right.Package {
		return left.Package < right.Package
	}

	return left.Name < right.Name
}
