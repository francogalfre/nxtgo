package commands

import (
	"context"
	"fmt"
	"io"

	"github.com/francogalfre/nxtgo/internal/configuration"
	"github.com/francogalfre/nxtgo/internal/configuration/packagejson"
	"github.com/francogalfre/nxtgo/internal/configuration/questions"
	"github.com/francogalfre/nxtgo/internal/terminal"
	"github.com/francogalfre/nxtgo/internal/terminal/mark"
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
	theme          terminal.Theme
	interactive    bool
	mode           mode
	version        string
	ask            func(configuration.Config) (configuration.Config, error)
}

// execute settles the config (saved, asked, or defaults kept in memory), generates, then reports what it saved.
func execute(ctx context.Context, overrides configuration.Overrides, env environment) error {
	settings, epilogue, err := settle(overrides, env)
	if err != nil {
		return err
	}

	// The wizard has already saved the whole config, so explicit flags are saved only when it did not run.
	flags := overrides
	if epilogue != "" {
		flags = configuration.Overrides{}
	}

	switch env.mode {
	case modeCheck:
		return check(ctx, settings, env)
	case modeWatch:
		return watchGenerated(ctx, settings, flags, env)
	case modeGenerate:
	}

	if err := generate(ctx, settings, env); err != nil {
		return err
	}

	saved, err := persistFlags(flags, env)
	if err != nil {
		return err
	}

	_, err = fmt.Fprint(env.standardOutput, epilogue+saved)

	return err
}

// settle returns the config and the text to print once generation is done.
func settle(overrides configuration.Overrides, env environment) (configuration.Config, string, error) {
	saved, found, err := packagejson.Read(projectRoot)
	if err != nil {
		return configuration.Config{}, "", err
	}

	if found {
		return configuration.Merge(saved, overrides), "", nil
	}

	suggested := configuration.Merge(questions.Detect(projectRoot), overrides)
	if !env.interactive {
		return suggested, "", nil
	}

	showHeader(env)

	answers, err := env.ask(suggested)
	if err != nil {
		return configuration.Config{}, "", err
	}

	fmt.Fprintln(env.standardOutput)

	epilogue, err := save(answers, env)

	return answers, epilogue, err
}

func showHeader(env environment) {
	width := terminal.Width(env.standardOutput)
	if env.theme.Animated() {
		mark.Animate(env.standardOutput, env.theme, env.version, width)
	} else {
		fmt.Fprint(env.standardOutput, mark.Render(env.theme, env.version, width))
	}

	fmt.Fprintln(env.standardOutput)
}
