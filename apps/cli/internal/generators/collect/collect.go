// Package collect turns analyzed routes into endpoints of the neutral type model.
package collect

import (
	"go/token"
	"sort"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/generators"
	"github.com/francogalfre/nxtgo/internal/semantics"
	"github.com/francogalfre/nxtgo/internal/semantics/convert"
)

var methodOrder = map[string]int{"GET": 0, "HEAD": 1, "POST": 2, "PUT": 3, "PATCH": 4, "DELETE": 5, "OPTIONS": 6}

// Collector converts routes one by one and keeps the warnings they raise.
type Collector struct {
	Converter *convert.Converter
	FileSet   *token.FileSet
	// Root is the folder warning paths are relative to.
	Root     string
	Warnings []generators.Warning
	printed  map[semantics.Warning]bool
}

// Collected is every endpoint, sorted by path and then method.
type Collected struct {
	Endpoints []generators.Endpoint
	// RouteNames maps the Go package path of a route to its URL path.
	RouteNames map[string]string
	Routes     int
}

func (collector *Collector) Routes(routes []analyzer.Route) Collected {
	collected := Collected{RouteNames: map[string]string{}}

	for _, route := range routes {
		if route.Route.Types == nil {
			continue
		}

		path := "/" + route.Route.Route.OutputPath
		collected.RouteNames[route.Route.Types.Path()] = path
		endpoints := collector.route(route, path)

		if len(endpoints) > 0 {
			collected.Routes++
		}

		collected.Endpoints = append(collected.Endpoints, endpoints...)
	}

	sort.SliceStable(collected.Endpoints, func(left, right int) bool {
		return endpointLess(collected.Endpoints[left], collected.Endpoints[right])
	})

	return collected
}

// route converts the methods in a fixed order, which decides how function-local types are numbered.
func (collector *Collector) route(route analyzer.Route, path string) []generators.Endpoint {
	collector.addAnalyzerWarnings(route)

	methods := append([]analyzer.Method{}, route.Methods...)
	sort.SliceStable(methods, func(left, right int) bool { return methodOrder[methods[left].Name] < methodOrder[methods[right].Name] })

	endpoints := make([]generators.Endpoint, len(methods))

	for position, method := range methods {
		endpoint := generators.Endpoint{Method: method.Name, Path: path, Params: paramsType(route.Route.Route.Params)}
		collector.addInputs(&endpoint, method)
		collector.addResponses(&endpoint, method)
		collector.addTypeWarnings(route, method.Name)

		endpoints[position] = endpoint
	}

	return endpoints
}

func endpointLess(left, right generators.Endpoint) bool {
	if left.Path != right.Path {
		return left.Path < right.Path
	}

	return methodOrder[left.Method] < methodOrder[right.Method]
}
