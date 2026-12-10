package convert

import (
	"go/types"

	"github.com/francogalfre/nxtgo/internal/semantics"
)

// Exported declares every exported named type of pkg that is not an interface, and returns their keys.
func (converter *Converter) Exported(pkg *types.Package) []semantics.Key {
	var keys []semantics.Key

	scope := pkg.Scope()

	for _, name := range scope.Names() {
		object, isType := scope.Lookup(name).(*types.TypeName)
		if !isType || !object.Exported() || object.IsAlias() {
			continue
		}

		named, isNamed := object.Type().(*types.Named)
		if !isNamed {
			continue
		}

		if _, isInterface := named.Underlying().(*types.Interface); isInterface {
			continue
		}

		if reference := converter.named(named, site{owner: name}); reference.Kind == semantics.KindRef {
			keys = append(keys, semantics.Key{Package: reference.Package, Name: reference.Name})
		}
	}

	return keys
}
