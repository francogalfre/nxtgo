package discover

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// Routes walks appDirectory and returns every route sorted by OutputPath, plus warnings for skipped routes.
func Routes(appDirectory string) ([]Route, []Warning, error) {
	resolvedApp, err := resolveAppDirectory(appDirectory)
	if err != nil {
		return nil, nil, err
	}
	var routes []Route
	var warnings []Warning
	walk := func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return skipIfIgnored(resolvedApp, path, entry)
		}
		if entry.Name() != routeFileName {
			return nil
		}
		route, warning, routeErr := buildRoute(resolvedApp, filepath.Dir(path))
		if warning != nil {
			warnings = append(warnings, *warning)
		} else if routeErr == nil {
			routes = append(routes, route)
		}
		return routeErr
	}
	if err := filepath.WalkDir(resolvedApp, walk); err != nil {
		return nil, nil, fmt.Errorf("walk app folder %s: %w", resolvedApp, err)
	}
	sort.SliceStable(routes, func(left, right int) bool {
		return routes[left].OutputPath < routes[right].OutputPath
	})
	if err := rejectDuplicateOutputPaths(routes); err != nil {
		return nil, nil, err
	}
	return routes, warnings, nil
}

// resolveAppDirectory makes the path absolute and follows symlinks, because WalkDir does not follow a root symlink.
func resolveAppDirectory(appDirectory string) (string, error) {
	absoluteApp, err := filepath.Abs(appDirectory)
	if err != nil {
		return "", fmt.Errorf("resolve app folder %s: %w", appDirectory, err)
	}
	resolvedApp, err := filepath.EvalSymlinks(absoluteApp)
	if err != nil {
		return "", fmt.Errorf("resolve app folder %s: %w", absoluteApp, err)
	}
	return resolvedApp, nil
}

// skipIfIgnored prunes private, hidden and dependency folders; the app root is never pruned.
func skipIfIgnored(appDirectory, path string, entry fs.DirEntry) error {
	if path == appDirectory {
		return nil
	}
	name := entry.Name()
	if strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".") || name == "node_modules" {
		return fs.SkipDir
	}
	return nil
}

// rejectDuplicateOutputPaths fails when two folders, usually through (group) segments, share an output folder.
// routes must be sorted by OutputPath.
func rejectDuplicateOutputPaths(routes []Route) error {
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

// buildRoute maps directory to a route. A route.go excluded by build constraints is not compiled for
// this machine, but Next may build for another target, so it yields a warning instead of vanishing.
func buildRoute(appDirectory, directory string) (Route, *Warning, error) {
	matches, err := matchesBuildContext(directory, routeFileName)
	if err != nil {
		return Route{}, nil, err
	}
	if !matches {
		return Route{}, &Warning{Directory: directory, Message: fmt.Sprintf(
			"route.go is excluded by its build constraints for %s/%s, so this route is skipped; "+
				"remove the constraint or run nxtgo on the target platform",
			runtime.GOOS, runtime.GOARCH,
		)}, nil
	}
	relative, err := filepath.Rel(appDirectory, directory)
	if err != nil {
		return Route{}, nil, fmt.Errorf("relate %s to %s: %w", directory, appDirectory, err)
	}
	outputPath, params, err := mapSegments(directory, relative)
	if err != nil {
		return Route{}, nil, err
	}
	goFiles, err := compiledGoFiles(directory)
	if err != nil {
		return Route{}, nil, err
	}
	return Route{Directory: directory, OutputPath: outputPath, Params: params, GoFiles: goFiles}, nil, nil
}
