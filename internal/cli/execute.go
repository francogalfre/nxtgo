package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/francogalfre/nxtgo/internal/config"
	"github.com/francogalfre/nxtgo/internal/config/packagejson"
	"github.com/francogalfre/nxtgo/internal/ui"
	"github.com/francogalfre/nxtgo/internal/ui/clack"
	"github.com/francogalfre/nxtgo/internal/ui/logo"
	"github.com/francogalfre/nxtgo/internal/ui/warnings"
	"github.com/francogalfre/nxtgo/internal/wizard"
	"github.com/francogalfre/nxtgo/internal/wizard/defaults"
)

const projectRoot = "."

type environment struct {
	standardOutput io.Writer
	theme          ui.Theme
	interactive    bool
	version        string
	ask            func(config.Config) (config.Config, error)
}

// execute settles the config (saved, asked, or defaults kept in memory), then generates.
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
	if !env.interactive {
		return suggested, nil
	}

	showLogo(env)

	answers, err := env.ask(suggested)
	if err != nil {
		return config.Config{}, err
	}

	return answers, save(answers, env)
}

func save(settings config.Config, env environment) error {
	notes, err := packagejson.Write(projectRoot, settings)
	if err != nil {
		return err
	}

	fmt.Fprint(env.standardOutput, clack.Outro(env.theme, "Saved to package.json"))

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

func showLogo(env environment) {
	width := ui.Width(env.standardOutput)
	if env.theme.Animated() {
		logo.Animate(env.standardOutput, env.theme, env.version, width)

		return
	}

	fmt.Fprint(env.standardOutput, logo.Render(env.theme, env.version, width))
}
