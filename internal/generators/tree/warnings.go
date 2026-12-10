package tree

import (
	"path/filepath"
	"strconv"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/generators"
	"github.com/francogalfre/nxtgo/internal/generators/zod"
)

func (generator *generator) addAnalyzerWarnings(route analyzer.Route) {
	for _, warning := range route.Warnings {
		generator.warnings = append(generator.warnings, generators.Warning{
			File: generator.relative(warning.Position.Filename), Method: warning.Method, Message: warning.Message, Hint: warning.Hint,
		})
	}
}

func (generator *generator) addTypeWarnings(route analyzer.Route, method string) {
	file := generator.relative(generator.handlerFile(route, method))

	for _, warning := range generator.converter.Warnings() {
		generator.warnings = append(generator.warnings, generators.Warning{
			File: file, Method: method, Message: warning.Message, Hint: warning.Hint,
		})
	}
}

// warningFile points at the Go field when it is known, and at the schema file otherwise.
func (generator *generator) warningFile(schemaPath string, warning zod.Warning) string {
	if !warning.Pos.IsValid() {
		return schemaPath
	}

	position := generator.fileSet.Position(warning.Pos)

	return generator.relative(position.Filename) + ":" + strconv.Itoa(position.Line)
}

func (generator *generator) handlerFile(route analyzer.Route, method string) string {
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
