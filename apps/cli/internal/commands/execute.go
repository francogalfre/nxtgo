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

// execute settles the config, generates, then saves the wizard answers or explicit flags to package.json.
func execute(ctx context.Context, overrides configuration.Overrides, env environment) error {
	settings, asked, err := settle(overrides, env)
	if err != nil {
		return err
	}

	// The wizard answers are saved after a successful run; explicit flags are saved only when the wizard did not run.
	flags := overrides
	if asked {
		flags = configuration.Overrides{}
	}

	switch env.mode {
	case modeCheck:
		if err := saveWizardAnswers(settings, asked, env); err != nil {
			return err
		}

		return check(ctx, settings, env)
	case modeWatch:
		if err := saveWizardAnswers(settings, asked, env); err != nil {
			return err
		}

		return watchGenerated(ctx, settings, flags, env)
	case modeGenerate:
	}

	return generateAndSave(ctx, settings, asked, flags, env)
}

// generateAndSave generates the files, then saves the answers and reports what it saved.
func generateAndSave(ctx context.Context, settings configuration.Config, asked bool, flags configuration.Overrides, env environment) error {
	if err := generate(ctx, settings, env); err != nil {
		return err
	}

	var epilogue string
	var err error

	if asked {
		epilogue, err = save(settings, env)
	} else {
		epilogue, err = persistFlags(flags, env)
	}

	if err != nil {
		return err
	}

	_, err = fmt.Fprint(env.standardOutput, epilogue)

	return err
}

// saveWizardAnswers writes the wizard answers for the modes that do not print them.
func saveWizardAnswers(settings configuration.Config, asked bool, env environment) error {
	if !asked {
		return nil
	}

	_, err := save(settings, env)

	return err
}

// settle returns the config and whether the wizard answered; the wizard answers are saved by the caller.
func settle(overrides configuration.Overrides, env environment) (configuration.Config, bool, error) {
	suggested, found, err := load(overrides)
	if err != nil || found || !env.interactive {
		return suggested, false, err
	}

	showHeader(env)

	answers, err := env.ask(suggested)
	if err != nil {
		return configuration.Config{}, false, err
	}

	fmt.Fprintln(env.standardOutput)

	return answers, true, nil
}

// load is the config a run uses: the saved key, or what the project suggests when it is missing, under the flags.
func load(overrides configuration.Overrides) (configuration.Config, bool, error) {
	saved, found, err := packagejson.Read(projectRoot)
	if err != nil {
		return configuration.Config{}, false, err
	}

	if !found {
		saved = questions.Detect(projectRoot)
	}

	return configuration.Merge(saved, overrides), found, nil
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
