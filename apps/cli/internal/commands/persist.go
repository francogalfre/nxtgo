package commands

import (
	"github.com/francogalfre/nxtgo/internal/configuration"
	"github.com/francogalfre/nxtgo/internal/configuration/packagejson"
	"github.com/francogalfre/nxtgo/internal/configuration/questions"
)

// persistFlags saves an explicit --zod or --all to the nxtgo key, so later plain runs match this one. Check mode never writes.
func persistFlags(overrides configuration.Overrides, env environment) error {
	if env.mode == modeCheck || (overrides.Zod == nil && !overrides.All) {
		return nil
	}

	saved, found, err := packagejson.Read(projectRoot)
	if err != nil {
		return err
	}

	base := saved
	if !found {
		base = questions.Detect(projectRoot)
		base.Scripts = false
	}

	updated := configuration.Merge(base, configuration.Overrides{Zod: overrides.Zod, All: overrides.All})
	if found && updated == saved {
		return nil
	}

	_, err = packagejson.Write(projectRoot, updated)

	return err
}
