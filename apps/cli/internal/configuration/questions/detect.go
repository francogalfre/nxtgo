package questions

import (
	"os"
	"path/filepath"

	"github.com/francogalfre/nxtgo/internal/configuration"
	"github.com/francogalfre/nxtgo/internal/configuration/packagejson"
)

// Detect looks at the project and returns the suggested answers.
func Detect(projectRoot string) configuration.Config {
	detected := configuration.Defaults()

	detected.In = routesFolder(projectRoot)
	// The usual @/* alias of a src project points into src.
	if detected.In == "src/app" {
		detected.Out = "src/types/go"
	}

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
