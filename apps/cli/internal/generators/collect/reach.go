package collect

import (
	"go/types"

	"github.com/francogalfre/nxtgo/internal/generators"
	"github.com/francogalfre/nxtgo/internal/semantics"
)

// Declarations returns every named type the endpoints and the exported types of the extra packages reach.
func (collector *Collector) Declarations(endpoints []generators.Endpoint, extra []*types.Package) []semantics.Declaration {
	var pending []semantics.Key

	for position := range endpoints {
		for _, current := range endpoints[position].Types() {
			pending = append(pending, semantics.Refs(*current)...)
		}
	}

	pending = append(pending, collector.exported(extra)...)

	seen := map[semantics.Key]bool{}

	var found []semantics.Declaration

	for len(pending) > 0 {
		key := pending[0]
		pending = pending[1:]

		if seen[key] {
			continue
		}

		seen[key] = true
		declaration := collector.Converter.Declaration(key)
		found = append(found, declaration)
		pending = append(pending, generators.Refs(declaration)...)
	}

	return found
}

func (collector *Collector) exported(packages []*types.Package) []semantics.Key {
	var keys []semantics.Key

	for _, pkg := range packages {
		keys = append(keys, collector.Converter.Exported(pkg)...)

		for _, warning := range collector.Converter.Warnings() {
			collector.Warnings = append(collector.Warnings, generators.Warning{File: pkg.Path(), Message: warning.Message, Hint: warning.Hint})
		}
	}

	return keys
}
