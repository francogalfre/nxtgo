// Package routes finds every route.go under a Next.js app folder and maps each folder to a discovery.Route.
package routes

import (
	"fmt"
	"os"
	"path/filepath"
)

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
