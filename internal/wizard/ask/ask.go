// Package ask shows the first-run questions and returns the answers.
package ask

import (
	"errors"

	"github.com/charmbracelet/huh"

	"github.com/francogalfre/nxtgo/internal/config"
	"github.com/francogalfre/nxtgo/internal/ui/form"
)

// Run asks the five questions, each starting at the value in suggested.
func Run(suggested config.Config) (config.Config, error) {
	answers := suggested

	if err := newForm(&answers).Run(); err != nil {
		return config.Config{}, err
	}

	return answers, nil
}

// Aborted reports whether the user left the wizard with ctrl+c.
func Aborted(err error) bool {
	return errors.Is(err, huh.ErrUserAborted)
}

func newForm(answers *config.Config) *huh.Form {
	return huh.NewForm(huh.NewGroup(
		huh.NewInput().Title("Where are your routes?").Value(&answers.In).Validate(required),
		huh.NewInput().Title("Where should the types go?").Value(&answers.Out).Validate(required),
		huh.NewConfirm().Title("Generate Zod schemas?").Value(&answers.Zod),
		huh.NewSelect[string]().
			Title("Which structs to include?").
			Options(
				huh.NewOption("Those used by the routes", config.ScopeRoutes),
				huh.NewOption("All exported structs in the module", config.ScopeAll),
			).
			Value(&answers.Scope),
		huh.NewConfirm().Title("Regenerate automatically on dev and build?").Value(&answers.Scripts),
	)).WithTheme(form.Theme())
}

func required(value string) error {
	if value == "" {
		return errors.New("this cannot be empty")
	}

	return nil
}
