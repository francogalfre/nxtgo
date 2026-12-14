// Package routes runs every analyzer over every handler of a loaded program.
package routes

import (
	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/analyzer/body"
	"github.com/francogalfre/nxtgo/internal/analyzer/flow"
	"github.com/francogalfre/nxtgo/internal/analyzer/params"
	"github.com/francogalfre/nxtgo/internal/analyzer/query"
	"github.com/francogalfre/nxtgo/internal/analyzer/response"
	"github.com/francogalfre/nxtgo/internal/loader"
)

func Analyze(program *loader.Program) []analyzer.Route {
	index := flow.NewIndex(program)
	analyzed := make([]analyzer.Route, 0, len(program.Routes))

	for position := range program.Routes {
		analyzed = append(analyzed, analyzeRoute(program, index, &program.Routes[position]))
	}

	return analyzed
}

func analyzeRoute(program *loader.Program, index *flow.Index, route *loader.Route) analyzer.Route {
	result := analyzer.Route{Route: route}

	for _, handler := range route.Handlers {
		if handler.Declaration == nil || handler.Declaration.Body == nil {
			continue
		}

		frame := index.Root(route.Info, handler.Declaration.Body)
		bodyValue, bodyWarnings := body.Find(program.FileSet, handler.Method, frame)
		responses, responseWarnings := response.Find(program.FileSet, handler.Method, frame)

		queryKeys, repeatedKeys, form, queryWarnings := query.Find(program.FileSet, handler.Method, frame)

		result.Methods = append(result.Methods, analyzer.Method{
			Name: handler.Method, Body: bodyValue, Form: form, Responses: responses,
			Query: queryKeys, RepeatedQuery: repeatedKeys,
		})
		result.Warnings = append(result.Warnings, queryWarnings...)
		result.Warnings = append(result.Warnings, bodyWarnings...)
		result.Warnings = append(result.Warnings, responseWarnings...)
		result.Warnings = append(result.Warnings, params.Warnings(program.FileSet, handler.Method, route, frame)...)
	}

	result.Warnings = append(result.Warnings, handlerWarnings(route.Warnings)...)
	nameRoute(result.Warnings, route)

	return result
}
