package files

import (
	"path"
	"sort"

	"github.com/francogalfre/nxtgo/internal/analyze"
	"github.com/francogalfre/nxtgo/internal/discover"
	"github.com/francogalfre/nxtgo/internal/gen/ts"
	"github.com/francogalfre/nxtgo/internal/jsonsem"
)

var methodOrder = map[string]int{"GET": 0, "HEAD": 1, "POST": 2, "PUT": 3, "PATCH": 4, "DELETE": 5, "OPTIONS": 6}

func (generator *generator) routeTypes(route analyze.Route) routeTypes {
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

	methods := append([]analyze.Method{}, route.Methods...)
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

func paramsExport(params []discover.Param) ts.Statement {
	fields := make([]jsonsem.Field, len(params))

	for position, param := range params {
		fields[position] = jsonsem.Field{Name: param.Name, Type: jsonsem.Type{Kind: jsonsem.KindString}}

		if param.Kind != discover.ParamSingle {
			fields[position].Type = jsonsem.Type{Kind: jsonsem.KindArray, Items: []jsonsem.Type{{Kind: jsonsem.KindString}}}
		}

		fields[position].Optional = param.Kind == discover.ParamOptionalCatchAll
	}

	return ts.Statement{Name: "Params", IsInterface: true, Fields: fields}
}

// methodExports returns every export of a method, and separately the ones a request is validated against.
func (generator *generator) methodExports(route analyze.Route, method analyze.Method) (exports, inputs []ts.Statement) {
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

func queryExport(method analyze.Method) ts.Statement {
	fields := make([]jsonsem.Field, len(method.Query))

	for position, key := range method.Query {
		fields[position] = jsonsem.Field{Name: key, Optional: true, Type: jsonsem.Type{Kind: jsonsem.KindString}}
	}

	return ts.Statement{Name: method.Name + "Query", IsInterface: true, Fields: fields}
}

// exportOf makes an anonymous object an interface and everything else an alias.
func exportOf(name string, exported jsonsem.Type) ts.Statement {
	if exported.Kind == jsonsem.KindObject {
		return ts.Statement{Name: name, IsInterface: true, Fields: exported.Fields}
	}

	return ts.Statement{Name: name, Alias: exported}
}
