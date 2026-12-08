// Package routes runs every analyzer over every handler of a loaded program.
package routes

import (
	"github.com/francogalfre/nxtgo/internal/analyze"
	"github.com/francogalfre/nxtgo/internal/analyze/body"
	"github.com/francogalfre/nxtgo/internal/analyze/flow"
	"github.com/francogalfre/nxtgo/internal/analyze/params"
	"github.com/francogalfre/nxtgo/internal/analyze/query"
	"github.com/francogalfre/nxtgo/internal/analyze/response"
	"github.com/francogalfre/nxtgo/internal/load"
)

func Analyze(program *load.Program) []analyze.Route {
	index := flow.NewIndex(program)
	analyzed := make([]analyze.Route, 0, len(program.Routes))

	for position := range program.Routes {
		analyzed = append(analyzed, analyzeRoute(program, index, &program.Routes[position]))
	}

	return analyzed
}

func analyzeRoute(program *load.Program, index *flow.Index, route *load.Route) analyze.Route {
	result := analyze.Route{Route: route}

	for _, handler := range route.Handlers {
		if handler.Declaration == nil || handler.Declaration.Body == nil {
			continue
		}

		frame := index.Root(route.Info, handler.Declaration.Body)
		bodyValue, bodyWarnings := body.Find(program.FileSet, handler.Method, frame)
		responses, responseWarnings := response.Find(program.FileSet, handler.Method, frame)

		queryKeys, queryWarnings := query.Find(program.FileSet, handler.Method, frame)

		result.Methods = append(result.Methods, analyze.Method{
			Name: handler.Method, Body: bodyValue, Responses: responses, Query: queryKeys,
		})
		result.Warnings = append(result.Warnings, queryWarnings...)
		result.Warnings = append(result.Warnings, bodyWarnings...)
		result.Warnings = append(result.Warnings, responseWarnings...)
		result.Warnings = append(result.Warnings, params.Warnings(program.FileSet, handler.Method, route, frame)...)
	}

	return result
}
