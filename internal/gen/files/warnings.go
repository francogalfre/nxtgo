package files

import (
	"path/filepath"

	"github.com/francogalfre/nxtgo/internal/analyze"
	"github.com/francogalfre/nxtgo/internal/gen"
)

func (generator *generator) addAnalyzerWarnings(route analyze.Route) {
	for _, warning := range route.Warnings {
		generator.warnings = append(generator.warnings, gen.Warning{
			File: generator.relative(warning.Position.Filename), Method: warning.Method, Message: warning.Message, Hint: warning.Hint,
		})
	}
}

func (generator *generator) addTypeWarnings(route analyze.Route, method string) {
	file := generator.relative(generator.handlerFile(route, method))

	for _, warning := range generator.converter.Warnings() {
		generator.warnings = append(generator.warnings, gen.Warning{
			File: file, Method: method, Message: warning.Message, Hint: warning.Hint,
		})
	}
}

func (generator *generator) handlerFile(route analyze.Route, method string) string {
	for _, handler := range route.Route.Handlers {
		if handler.Method == method && handler.Declaration != nil {
			return generator.fileSet.Position(handler.Declaration.Pos()).Filename
		}
	}

	return filepath.Join(route.Route.Route.Directory, "route.go")
}

func (generator *generator) relative(name string) string {
	if relative, err := filepath.Rel(generator.root, name); err == nil && filepath.IsAbs(name) {
		return filepath.ToSlash(relative)
	}

	return filepath.ToSlash(name)
}
