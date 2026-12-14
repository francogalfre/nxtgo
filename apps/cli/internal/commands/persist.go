package commands

import (
	"strings"

	"github.com/francogalfre/nxtgo/internal/configuration"
	"github.com/francogalfre/nxtgo/internal/configuration/packagejson"
	"github.com/francogalfre/nxtgo/internal/configuration/questions"
)

// persistFlags saves the flags of a run with --zod, --no-zod or --all and returns the line to print, empty when nothing changed.
// --in and --out are saved with them, so a later plain run reads and writes the same folders.
func persistFlags(overrides configuration.Overrides, env environment) (string, error) {
	if overrides.Zod == nil && !overrides.All {
		return "", nil
	}

	saved, found, err := packagejson.Read(projectRoot)
	if err != nil {
		return "", err
	}

	base := saved
	if !found {
		base = questions.Detect(projectRoot)
		base.Scripts = false
	}

	updated := configuration.Merge(base, overrides)
	if found && updated == saved {
		return "", nil
	}

	if _, err := packagejson.Write(projectRoot, updated); err != nil {
		return "", err
	}

	return "\n  " + env.theme.Muted("Saved "+flagsLabel(overrides)+" to package.json") + "\n", nil
}

// flagsLabel names the flags the way the user typed them.
func flagsLabel(overrides configuration.Overrides) string {
	var names []string

	if overrides.In != "" {
		names = append(names, "--in "+overrides.In)
	}

	if overrides.Out != "" {
		names = append(names, "--out "+overrides.Out)
	}

	if overrides.Zod != nil && *overrides.Zod {
		names = append(names, "--zod")
	}

	if overrides.Zod != nil && !*overrides.Zod {
		names = append(names, "--no-zod")
	}

	if overrides.All {
		names = append(names, "--all")
	}

	return strings.Join(names, " ")
}
