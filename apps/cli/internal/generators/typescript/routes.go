package typescript

import (
	"strconv"
	"strings"

	"github.com/francogalfre/nxtgo/internal/generators"
	"github.com/francogalfre/nxtgo/internal/semantics"
)

// routesSource writes the Routes interface, one line per endpoint.
func routesSource(endpoints []generators.Endpoint, inline printer) string {
	if len(endpoints) == 0 {
		return "export type Routes = " + emptyObject + ";"
	}

	var out strings.Builder

	out.WriteString("export interface Routes {\n")

	for position := range endpoints {
		endpoint := &endpoints[position]
		out.WriteString("  " + quote(endpoint.Key()) + ": { " + strings.Join(members(endpoint, inline), "; ") + " };\n")
	}

	out.WriteString("}")

	return out.String()
}

func members(endpoint *generators.Endpoint, inline printer) []string {
	var written []string

	for _, input := range endpoint.Inputs() {
		written = append(written, strings.ToLower(input.Part)+": "+inline.typeSource(*input.Type, 0))
	}

	written = append(written, "response: "+response(endpoint, inline))

	if len(endpoint.Failures) == 0 {
		return written
	}

	failures := make([]string, len(endpoint.Failures))
	for position, failure := range endpoint.Failures {
		failures[position] = strconv.Itoa(failure.Status) + ": " + inline.union(failure.Bodies, 0)
	}

	return append(written, "errors: { "+strings.Join(failures, "; ")+" }")
}

func response(endpoint *generators.Endpoint, inline printer) string {
	if len(endpoint.Success) == 0 {
		return "void"
	}

	bodies := append([]semantics.Type{}, endpoint.Success...)
	if endpoint.MayBeEmpty {
		bodies = append(bodies, semantics.Type{Kind: semantics.KindParam, Name: "undefined"})
	}

	return inline.union(bodies, 0)
}
