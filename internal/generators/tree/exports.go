package tree

import (
	"path"
	"sort"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/discovery"
	"github.com/francogalfre/nxtgo/internal/generators/typescript"
	"github.com/francogalfre/nxtgo/internal/semantics"
)

var methodOrder = map[string]int{"GET": 0, "HEAD": 1, "POST": 2, "PUT": 3, "PATCH": 4, "DELETE": 5, "OPTIONS": 6}

func (generator *generator) routeTypes(route analyzer.Route) routeTypes {
	types := routeTypes{
		path:         path.Join(route.Route.Route.OutputPath, "route.ts"),
		localPackage: route.Route.Types.Path(),
	}

	generator.addAnalyzerWarnings(route)

	if len(route.Route.Route.Params) > 0 {
		params := paramsExport(route.Route.Route.Params)
		types.exports = append(types.exports, params)
		types.inputs = append(types.inputs, params)
	}

	methods := append([]analyzer.Method{}, route.Methods...)
	sort.SliceStable(methods, func(left, right int) bool { return methodOrder[methods[left].Name] < methodOrder[methods[right].Name] })

	for _, method := range methods {
		exports, inputs := generator.methodExports(route, method)
		types.exports = append(types.exports, exports...)
		types.inputs = append(types.inputs, inputs...)
	}

	types.declarations = reachable(generator.converter, types.exports)
	types.inputDeclarations = reachable(generator.converter, types.inputs)

	return types
}

func paramsExport(params []discovery.Param) typescript.Statement {
	fields := make([]semantics.Field, len(params))

	for position, param := range params {
		fields[position] = semantics.Field{Name: param.Name, Type: semantics.Type{Kind: semantics.KindString}}

		if param.Kind != discovery.ParamSingle {
			fields[position].Type = semantics.Type{Kind: semantics.KindArray, Items: []semantics.Type{{Kind: semantics.KindString}}}
		}

		fields[position].Optional = param.Kind == discovery.ParamOptionalCatchAll
	}

	return typescript.Statement{Name: "Params", IsInterface: true, Fields: fields}
}

// methodExports returns every export of a method, and separately the ones a request is validated against.
func (generator *generator) methodExports(route analyzer.Route, method analyzer.Method) (exports, inputs []typescript.Statement) {
	if len(method.Query) > 0 {
		inputs = append(inputs, queryExport(method))
	}

	if method.Body != nil {
		inputs = append(inputs, exportOf(method.Name+"Body", generator.converter.Value(*method.Body)))
	}

	exports = append(exports, inputs...)
	exports = append(exports, generator.responseExports(method)...)
	generator.addTypeWarnings(route, method.Name)

	return exports, inputs
}

func queryExport(method analyzer.Method) typescript.Statement {
	fields := make([]semantics.Field, len(method.Query))

	for position, key := range method.Query {
		fields[position] = semantics.Field{Name: key, Optional: true, Type: semantics.Type{Kind: semantics.KindString}}
	}

	return typescript.Statement{Name: method.Name + "Query", IsInterface: true, Fields: fields}
}

// exportOf makes an anonymous object an interface and everything else an alias.
func exportOf(name string, exported semantics.Type) typescript.Statement {
	if exported.Kind == semantics.KindObject {
		return typescript.Statement{Name: name, IsInterface: true, Fields: exported.Fields}
	}

	return typescript.Statement{Name: name, Alias: exported}
}
