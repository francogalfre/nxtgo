// Package defaults detects the answer each first-run question starts with.
package defaults

import (
	"os"
	"path/filepath"

	"github.com/francogalfre/nxtgo/internal/config"
	"github.com/francogalfre/nxtgo/internal/config/packagejson"
)

// Detect looks at the project and returns the suggested answers.
func Detect(projectRoot string) config.Config {
	detected := config.Defaults()

	detected.In = routesFolder(projectRoot)
	detected.Zod = packagejson.HasDependency(projectRoot, "zod")

	return detected
}

func routesFolder(projectRoot string) string {
	if isDirectory(filepath.Join(projectRoot, "app")) {
		return "app"
	}

	if isDirectory(filepath.Join(projectRoot, "src", "app")) {
		return "src/app"
	}

	return "app"
}

func isDirectory(path string) bool {
	info, err := os.Stat(path)

	return err == nil && info.IsDir()
}
