package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/francogalfre/nxtgo/internal/config"
	"github.com/francogalfre/nxtgo/internal/config/packagejson"
	"github.com/francogalfre/nxtgo/internal/ui"
	"github.com/francogalfre/nxtgo/internal/ui/mark"
	"github.com/francogalfre/nxtgo/internal/wizard/defaults"
)

const projectRoot = "."

type mode int

const (
	modeGenerate mode = iota
	modeCheck
	modeWatch
)

type environment struct {
	standardOutput io.Writer
	theme          ui.Theme
	interactive    bool
	mode           mode
	version        string
	ask            func(config.Config) (config.Config, error)
}

// execute settles the config (saved, asked, or defaults kept in memory), generates, then reports what it saved.
func execute(ctx context.Context, overrides config.Overrides, env environment) error {
	settings, epilogue, err := settle(overrides, env)
	if err != nil {
		return err
	}

	switch env.mode {
	case modeCheck:
		return check(ctx, settings, env)
	case modeWatch:
		return watchGenerated(ctx, settings, env)
	case modeGenerate:
	}

	if err := generate(ctx, settings, env); err != nil {
		return err
	}

	_, err = fmt.Fprint(env.standardOutput, epilogue)

	return err
}

// settle returns the config and the text to print once generation is done.
func settle(overrides config.Overrides, env environment) (config.Config, string, error) {
	saved, found, err := packagejson.Read(projectRoot)
	if err != nil {
		return config.Config{}, "", err
	}

	if found {
		return config.Merge(saved, overrides), "", nil
	}

	suggested := config.Merge(defaults.Detect(projectRoot), overrides)
	if !env.interactive {
		return suggested, "", nil
	}

	showHeader(env)

	answers, err := env.ask(suggested)
	if err != nil {
		return config.Config{}, "", err
	}

	fmt.Fprintln(env.standardOutput)

	epilogue, err := save(answers, env)

	return answers, epilogue, err
}

func showHeader(env environment) {
	width := ui.Width(env.standardOutput)
	if env.theme.Animated() {
		mark.Animate(env.standardOutput, env.theme, env.version, width)
	} else {
		fmt.Fprint(env.standardOutput, mark.Render(env.theme, env.version, width))
	}

	fmt.Fprintln(env.standardOutput)
}
