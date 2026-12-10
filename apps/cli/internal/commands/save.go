package commands

import (
	"github.com/francogalfre/nxtgo/internal/configuration"
	"github.com/francogalfre/nxtgo/internal/configuration/packagejson"
	"github.com/francogalfre/nxtgo/internal/configuration/questions"
	"github.com/francogalfre/nxtgo/internal/terminal/warnings"
)

// save writes the answers to package.json and returns the lines to print after the run.
func save(settings configuration.Config, env environment) (string, error) {
	notes, err := packagejson.Write(projectRoot, settings)
	if err != nil {
		return "", err
	}

	var items []warnings.Item
	for _, note := range notes {
		items = append(items, warnings.Item{Message: note})
	}

	if settings.Scope == configuration.ScopeAll {
		items = append(items, warnings.Item{Message: questions.AllScopeWarning})
	}

	saved := "\n  " + env.theme.Muted("Saved to package.json") + "\n"

	return saved + warningBlock(env, items), nil
}
