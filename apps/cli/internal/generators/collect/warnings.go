package collect

import (
	"go/token"
	"path/filepath"
	"strconv"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/generators"
	"github.com/francogalfre/nxtgo/internal/semantics"
)

func (collector *Collector) addAnalyzerWarnings(route analyzer.Route) {
	for _, warning := range route.Warnings {
		collector.Warnings = append(collector.Warnings, generators.Warning{
			File: collector.relative(warning.Position.Filename), Method: warning.Method, Message: warning.Message, Hint: warning.Hint,
		})
	}
}

func (collector *Collector) addTypeWarnings(route analyzer.Route, method string) {
	file := collector.relative(collector.handlerFile(route, method))

	collector.addConversionWarnings(file, method)
}

// addConversionWarnings drains the converter, printing a field warning only the first time.
func (collector *Collector) addConversionWarnings(file, method string) {
	for _, warning := range collector.Converter.Warnings() {
		if collector.printed[warning] {
			continue
		}

		if warning.Field.IsValid() {
			if collector.printed == nil {
				collector.printed = map[semantics.Warning]bool{}
			}

			collector.printed[warning] = true
		}

		collector.Warnings = append(collector.Warnings, generators.Warning{
			File: file, Method: method, Message: warning.Message, Hint: warning.Hint,
		})
	}
}

// Location writes a source position as file:line, or fallback when there is none.
func (collector *Collector) Location(position token.Pos, fallback string) string {
	if !position.IsValid() {
		return fallback
	}

	found := collector.FileSet.Position(position)

	return collector.relative(found.Filename) + ":" + strconv.Itoa(found.Line)
}

func (collector *Collector) handlerFile(route analyzer.Route, method string) string {
	for _, handler := range route.Route.Handlers {
		if handler.Method == method && handler.Declaration != nil {
			return collector.FileSet.Position(handler.Declaration.Pos()).Filename
		}
	}

	return filepath.Join(route.Route.Route.Directory, "route.go")
}

func (collector *Collector) relative(name string) string {
	if relative, err := filepath.Rel(collector.Root, name); err == nil && filepath.IsAbs(name) {
		return filepath.ToSlash(relative)
	}

	return filepath.ToSlash(name)
}
