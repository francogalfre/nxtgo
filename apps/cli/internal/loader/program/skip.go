package program

import (
	"fmt"
	"strings"

	"github.com/francogalfre/nxtgo/internal/discovery"
	"github.com/francogalfre/nxtgo/internal/loader"
)

// SkipBrokenRoutes drops the routes whose Go code does not load and returns one warning for each.
func SkipBrokenRoutes(loaded *loader.Program) []discovery.Warning {
	var kept []loader.Route
	var warnings []discovery.Warning

	for _, route := range loaded.Routes {
		if len(route.Errors) == 0 {
			kept = append(kept, route)

			continue
		}

		warnings = append(warnings, brokenRouteWarning(route))
	}

	loaded.Routes = kept

	return warnings
}

func brokenRouteWarning(route loader.Route) discovery.Warning {
	return discovery.Warning{
		Directory: route.Route.Directory,
		Message: fmt.Sprintf(
			"route skipped, its Go code does not load: %s. Fix the import, or run go get for a missing module, then run nxtgo again",
			describeErrors(route.Errors),
		),
	}
}

func describeErrors(errs []error) string {
	messages := make([]string, 0, len(errs))
	for _, err := range errs {
		messages = append(messages, err.Error())
	}

	return strings.Join(messages, "; ")
}
