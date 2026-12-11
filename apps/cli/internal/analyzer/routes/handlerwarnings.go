package routes

import (
	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/loader"
)

// handlerWarnings passes on the warnings found while detecting the handlers of a route.
func handlerWarnings(warnings []loader.Warning) []analyzer.Warning {
	converted := make([]analyzer.Warning, 0, len(warnings))

	for _, warning := range warnings {
		converted = append(converted, analyzer.Warning{
			Position: warning.Position,
			Method:   warning.Method,
			Message:  warning.Message,
			Hint:     warning.Hint,
		})
	}

	return converted
}
