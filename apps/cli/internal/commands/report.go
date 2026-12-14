package commands

import (
	"fmt"
	"strings"

	"github.com/francogalfre/nxtgo/internal/configuration/packagejson"
	"github.com/francogalfre/nxtgo/internal/discovery"
	"github.com/francogalfre/nxtgo/internal/generators"
	"github.com/francogalfre/nxtgo/internal/terminal/warnings"
)

// warningBlock is a blank line and the warnings, or nothing when there are none.
func warningBlock(env environment, items []warnings.Item) string {
	if len(items) == 0 {
		return ""
	}

	return "\n" + warnings.Render(env.theme, items)
}

// warnings lists what the settings and the run could not handle.
func (run *pipeline) warnings() []warnings.Item {
	return append(configWarnings(), generationWarnings(run.discovered, run.result)...)
}

func configWarnings() []warnings.Item {
	var items []warnings.Item

	for _, field := range packagejson.UnknownFields(projectRoot) {
		items = append(items, warnings.Item{
			Message: fmt.Sprintf("unknown field %q in the nxtgo key of package.json is ignored", field),
			Hint:    "the known fields are " + strings.Join(packagejson.KnownFields, ", "),
		})
	}

	return items
}

func generationWarnings(discovered []discovery.Warning, result generators.Result) []warnings.Item {
	var items []warnings.Item

	items = append(items, groupedByMessage(discovered)...)

	for _, warning := range result.Warnings {
		items = append(items, warnings.Item{File: warning.File, Method: warning.Method, Message: warning.Message, Hint: warning.Hint})
	}

	return items
}

// groupedByMessage prints a message shared by several folders once, naming every folder.
func groupedByMessage(discovered []discovery.Warning) []warnings.Item {
	var order []string

	folders := map[string][]string{}

	for _, warning := range discovered {
		message := projectRelativeText(warning.Message)
		if _, seen := folders[message]; !seen {
			order = append(order, message)
		}

		folders[message] = append(folders[message], projectRelative(warning.Directory))
	}

	items := make([]warnings.Item, 0, len(order))
	for _, message := range order {
		items = append(items, warnings.Item{File: strings.Join(folders[message], ", "), Message: message})
	}

	return items
}

// newWarnings keeps the items that were not in the previous run, and returns every item as the set for the next run.
func newWarnings(previous map[warnings.Item]bool, items []warnings.Item) ([]warnings.Item, map[warnings.Item]bool) {
	current := make(map[warnings.Item]bool, len(items))

	var fresh []warnings.Item

	for _, item := range items {
		current[item] = true

		if !previous[item] {
			fresh = append(fresh, item)
		}
	}

	return fresh, current
}

func count(number int, noun string) string {
	if number == 1 {
		return fmt.Sprintf("1 %s", noun)
	}

	return fmt.Sprintf("%d %ss", number, noun)
}
