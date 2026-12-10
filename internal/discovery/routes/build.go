package routes

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/francogalfre/nxtgo/internal/discovery"
	"github.com/francogalfre/nxtgo/internal/discovery/gofiles"
	"github.com/francogalfre/nxtgo/internal/discovery/segments"
)

// buildRoute turns a build-constrained route.go into a warning, because Next may build for another target.
func buildRoute(appDirectory, directory string) (discovery.Route, *discovery.Warning, error) {
	matches, err := gofiles.MatchesBuildContext(directory, routeFileName)
	if err != nil {
		return discovery.Route{}, nil, err
	}

	if !matches {
		return discovery.Route{}, excludedRouteWarning(directory), nil
	}

	relative, err := filepath.Rel(appDirectory, directory)
	if err != nil {
		return discovery.Route{}, nil, fmt.Errorf("relate %s to %s: %w", directory, appDirectory, err)
	}

	outputPath, params, err := segments.Map(directory, relative)
	if err != nil {
		return discovery.Route{}, nil, err
	}

	goFiles, err := gofiles.Compiled(directory)
	if err != nil {
		return discovery.Route{}, nil, err
	}

	return discovery.Route{Directory: directory, OutputPath: outputPath, Params: params, GoFiles: goFiles}, nil, nil
}

func excludedRouteWarning(directory string) *discovery.Warning {
	return &discovery.Warning{Directory: directory, Message: fmt.Sprintf(
		"route.go is excluded by its build constraints for %s/%s, so this route is skipped; "+
			"remove the constraint or run nxtgo on the target platform",
		runtime.GOOS, runtime.GOARCH,
	)}
}

// rejectDuplicateOutputPaths needs routes sorted by OutputPath.
func rejectDuplicateOutputPaths(routes []discovery.Route) error {
	for index := 1; index < len(routes); index++ {
		previous, current := routes[index-1], routes[index]
		if previous.OutputPath == current.OutputPath {
			return fmt.Errorf(
				"routes %s and %s both map to %q and would overwrite each other's output; rename one folder",
				previous.Directory,
				current.Directory,
				current.OutputPath,
			)
		}
	}

	return nil
}

// rejectSharedFolder keeps route output out of shared/, where the types of shared packages are written.
func rejectSharedFolder(routes []discovery.Route) error {
	for _, route := range routes {
		if route.OutputPath == "shared" || strings.HasPrefix(route.OutputPath, "shared/") {
			return fmt.Errorf(
				"route %s would write to %q, inside the shared/ folder that holds shared types; rename the folder",
				route.Directory,
				route.OutputPath,
			)
		}
	}

	return nil
}
