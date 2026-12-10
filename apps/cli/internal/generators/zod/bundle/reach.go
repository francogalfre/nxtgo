package bundle

import (
	"github.com/francogalfre/nxtgo/internal/generators"
	"github.com/francogalfre/nxtgo/internal/semantics"
)

// reachedByInputs keeps, in order, the declarations that params, queries, bodies and forms point at.
func reachedByInputs(endpoints []generators.Endpoint, declarations []semantics.Declaration) []semantics.Declaration {
	byKey := map[semantics.Key]semantics.Declaration{}
	for _, declaration := range declarations {
		byKey[declaration.Key()] = declaration
	}

	var pending []semantics.Key

	for position := range endpoints {
		for _, input := range endpoints[position].Inputs() {
			pending = append(pending, semantics.Refs(*input.Type)...)
		}
	}

	reached := map[semantics.Key]bool{}

	for len(pending) > 0 {
		key := pending[0]
		pending = pending[1:]

		if !reached[key] {
			reached[key] = true
			pending = append(pending, generators.Refs(byKey[key])...)
		}
	}

	var kept []semantics.Declaration

	for _, declaration := range declarations {
		if reached[declaration.Key()] {
			kept = append(kept, declaration)
		}
	}

	return kept
}
