// Package discover finds Next.js route.go files and maps each folder to a route.
package discover

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const routeFileName = "route.go"

// Route is one folder under app/ that holds a route.go.
type Route struct {
	// Directory is the absolute path of the folder that holds route.go.
	Directory string
	// OutputPath is the slash-separated output folder relative to the output root, with (group) segments dropped.
	OutputPath string
	// Params lists the dynamic segments in folder order.
	Params []Param
	// GoFiles are the absolute paths of the .go files Go would compile in this folder, sorted.
	GoFiles []string
}

// AppDirectory returns the app folder of a Next.js project: <root>/app, else <root>/src/app.
func AppDirectory(projectRoot string) (string, error) {
	candidates := []string{
		filepath.Join(projectRoot, "app"),
		filepath.Join(projectRoot, "src", "app"),
	}
	for _, candidate := range candidates {
		info, err := os.Stat(candidate)
		if err == nil && info.IsDir() {
			return candidate, nil
		}
	}
	return "", fmt.Errorf(
		"no app folder found in %s: expected app/ or src/app/; run nxtgo from the root of a Next.js project",
		projectRoot,
	)
}

// Routes walks appDirectory and returns every route sorted by OutputPath.
func Routes(appDirectory string) ([]Route, error) {
	absoluteApp, err := filepath.Abs(appDirectory)
	if err != nil {
		return nil, fmt.Errorf("resolve app folder %s: %w", appDirectory, err)
	}
	var routes []Route
	walk := func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return skipIfIgnored(absoluteApp, path, entry)
		}
		if entry.Name() != routeFileName {
			return nil
		}
		route, isRoute, routeErr := buildRoute(absoluteApp, filepath.Dir(path))
		if routeErr != nil {
			return routeErr
		}
		if isRoute {
			routes = append(routes, route)
		}
		return nil
	}
	if err := filepath.WalkDir(absoluteApp, walk); err != nil {
		return nil, fmt.Errorf("walk app folder %s: %w", absoluteApp, err)
	}
	sort.SliceStable(routes, func(left, right int) bool {
		return routes[left].OutputPath < routes[right].OutputPath
	})
	return routes, nil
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

// buildRoute reports whether directory holds a route. A route.go that its build constraints exclude
// is not compiled by Go or Next, so its folder is not a route and is skipped.
func buildRoute(appDirectory, directory string) (Route, bool, error) {
	matches, err := matchesBuildContext(directory, routeFileName)
	if err != nil || !matches {
		return Route{}, false, err
	}
	relative, err := filepath.Rel(appDirectory, directory)
	if err != nil {
		return Route{}, false, fmt.Errorf("relate %s to %s: %w", directory, appDirectory, err)
	}
	outputPath, params, err := mapSegments(directory, relative)
	if err != nil {
		return Route{}, false, err
	}
	goFiles, err := compiledGoFiles(directory)
	if err != nil {
		return Route{}, false, err
	}
	return Route{Directory: directory, OutputPath: outputPath, Params: params, GoFiles: goFiles}, true, nil
}
