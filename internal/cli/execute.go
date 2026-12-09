package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/francogalfre/nxtgo/internal/config"
	"github.com/francogalfre/nxtgo/internal/config/packagejson"
	"github.com/francogalfre/nxtgo/internal/ui"
	"github.com/francogalfre/nxtgo/internal/ui/banner"
	"github.com/francogalfre/nxtgo/internal/ui/warnings"
	"github.com/francogalfre/nxtgo/internal/wizard"
	"github.com/francogalfre/nxtgo/internal/wizard/ask"
	"github.com/francogalfre/nxtgo/internal/wizard/defaults"
)

const projectRoot = "."

type environment struct {
	standardOutput io.Writer
	theme          ui.Theme
	interactive    bool
	version        string
}

// execute settles the config (saved, asked or default), then generates.
func execute(ctx context.Context, overrides config.Overrides, env environment) error {
	settings, err := settle(overrides, env)
	if err != nil {
		return err
	}

	return generate(ctx, settings, env)
}

func settle(overrides config.Overrides, env environment) (config.Config, error) {
	saved, found, err := packagejson.Read(projectRoot)
	if err != nil {
		return config.Config{}, err
	}

	if found {
		return config.Merge(saved, overrides), nil
	}

	suggested := config.Merge(defaults.Detect(projectRoot), overrides)

	if env.interactive {
		fmt.Fprintln(env.standardOutput, banner.Render(env.theme, env.version))

		if suggested, err = ask.Run(suggested); err != nil {
			return config.Config{}, err
		}
	}

	return suggested, save(suggested, env)
}

func save(settings config.Config, env environment) error {
	notes, err := packagejson.Write(projectRoot, settings)
	if err != nil {
		return err
	}

	var items []warnings.Item
	for _, note := range notes {
		items = append(items, warnings.Item{File: "package.json", Message: note})
	}

	if settings.Scope == config.ScopeAll {
		items = append(items, warnings.Item{File: "package.json", Message: wizard.AllScopeWarning})
	}

	_, err = fmt.Fprint(env.standardOutput, warnings.Render(env.theme, items))

	return err
}
