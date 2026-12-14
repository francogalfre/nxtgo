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

	workspace := insideWorkspace(loaded.ModuleRoot)

	for _, route := range loaded.Routes {
		if len(route.Errors) == 0 {
			kept = append(kept, route)

			continue
		}

		warnings = append(warnings, brokenRouteWarning(route, workspace))
	}

	loaded.Routes = kept

	return warnings
}

// importProblemMarkers are the go command and type checker messages for an import or module that cannot be found.
var importProblemMarkers = []string{
	"no required module provides package",
	"cannot find module",
	"cannot find package",
	"could not import",
	"is not in std",
}

const (
	importHint    = "Fix the import, or run go get for a missing module, then run nxtgo again"
	typeErrorHint = "Fix the error above, then save or run nxtgo again"
)

func brokenRouteWarning(route loader.Route, workspace bool) discovery.Warning {
	description, hint := describeErrors(route.Errors), hintFor(route.Errors)
	if workspace && hint == importHint {
		description, hint = withoutGoGetAdvice(description), workspaceHint
	}

	return discovery.Warning{
		Directory: route.Route.Directory,
		Message: fmt.Sprintf(
			"route skipped, its Go code does not load: %s. %s",
			description,
			hint,
		),
	}
}

func hintFor(errs []error) string {
	for _, err := range errs {
		if isImportProblem(err.Error()) {
			return importHint
		}
	}

	return typeErrorHint
}

func isImportProblem(message string) bool {
	for _, marker := range importProblemMarkers {
		if strings.Contains(message, marker) {
			return true
		}
	}

	return false
}

func describeErrors(errs []error) string {
	messages := make([]string, 0, len(errs))
	for _, err := range errs {
		messages = append(messages, err.Error())
	}

	return strings.Join(messages, "; ")
}
