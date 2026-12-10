package routes

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"

	"github.com/francogalfre/nxtgo/internal/discovery"
)

const routeFileName = "route.go"

func Find(appDirectory string) ([]discovery.Route, []discovery.Warning, error) {
	resolvedApp, err := resolveAppDirectory(appDirectory)
	if err != nil {
		return nil, nil, err
	}

	routes, warnings, err := walkRoutes(resolvedApp)
	if err != nil {
		return nil, nil, err
	}

	sort.SliceStable(routes, func(left, right int) bool {
		return routes[left].OutputPath < routes[right].OutputPath
	})

	if err := rejectDuplicateOutputPaths(routes); err != nil {
		return nil, nil, err
	}

	if err := rejectSharedFolder(routes); err != nil {
		return nil, nil, err
	}

	return routes, warnings, nil
}

func walkRoutes(resolvedApp string) ([]discovery.Route, []discovery.Warning, error) {
	var routes []discovery.Route
	var warnings []discovery.Warning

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

	return routes, warnings, nil
}

// resolveAppDirectory follows symlinks, because WalkDir does not follow a root symlink.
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
