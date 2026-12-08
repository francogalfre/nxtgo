// Package discover finds Next.js route.go files and maps each folder to a route.
package discover

import (
	"fmt"
	"os"
	"path/filepath"
)

const routeFileName = "route.go"

// Warning is a problem that does not stop discovery but that the user must see.
type Warning struct {
	// Directory is the absolute path of the folder the warning is about.
	Directory string
	Message   string
}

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
