package convert

import (
	"go/types"
	"strconv"

	"github.com/francogalfre/nxtgo/internal/semantics"
)

// declarationName keeps package-level names and gives each function-local type a name unique in its package.
func (converter *Converter) declarationName(object *types.TypeName) string {
	if object.Parent() == object.Pkg().Scope() {
		return object.Name()
	}

	if name, ok := converter.localNames[object]; ok {
		return name
	}

	name := object.Name()
	for counter := 2; converter.localTaken(object.Pkg(), name); counter++ {
		name = object.Name() + strconv.Itoa(counter)
	}

	converter.localNames[object] = name
	converter.localUsed[semantics.Key{Package: object.Pkg().Path(), Name: name}] = true

	return name
}

func (converter *Converter) localTaken(pkg *types.Package, name string) bool {
	return pkg.Scope().Lookup(name) != nil || converter.localUsed[semantics.Key{Package: pkg.Path(), Name: name}]
}
