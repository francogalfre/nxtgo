package commands

import (
	"fmt"

	"github.com/francogalfre/nxtgo/internal/discovery"
	"github.com/francogalfre/nxtgo/internal/generators"
	"github.com/francogalfre/nxtgo/internal/terminal"
	"github.com/francogalfre/nxtgo/internal/terminal/warnings"
)

// warningBlock is a blank line and the warnings, or nothing when there are none.
func warningBlock(env environment, items []warnings.Item) string {
	if len(items) == 0 {
		return ""
	}

	return "\n" + warnings.Render(env.theme, items, terminal.Width(env.standardOutput))
}

func generationWarnings(discovered []discovery.Warning, result generators.Result) []warnings.Item {
	var items []warnings.Item

	for _, warning := range discovered {
		items = append(items, warnings.Item{File: warning.Directory, Message: warning.Message})
	}

	for _, warning := range result.Warnings {
		items = append(items, warnings.Item{File: warning.File, Method: warning.Method, Message: warning.Message, Hint: warning.Hint})
	}

	return items
}

func count(number int, noun string) string {
	if number == 1 {
		return fmt.Sprintf("1 %s", noun)
	}

	return fmt.Sprintf("%d %ss", number, noun)
}
