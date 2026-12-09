package cli

import (
	"github.com/francogalfre/nxtgo/internal/config"
	"github.com/francogalfre/nxtgo/internal/config/packagejson"
	"github.com/francogalfre/nxtgo/internal/ui/warnings"
	"github.com/francogalfre/nxtgo/internal/wizard"
)

// save writes the answers to package.json and returns the lines to print after the run.
func save(settings config.Config, env environment) (string, error) {
	notes, err := packagejson.Write(projectRoot, settings)
	if err != nil {
		return "", err
	}

	var items []warnings.Item
	for _, note := range notes {
		items = append(items, warnings.Item{Message: note})
	}

	if settings.Scope == config.ScopeAll {
		items = append(items, warnings.Item{Message: wizard.AllScopeWarning})
	}

	saved := "\n  " + env.theme.Muted(`Saved your answers to package.json (key "nxtgo").`) + "\n"

	return saved + warningBlock(env, items), nil
}
