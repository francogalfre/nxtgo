package commands

import (
	"fmt"
	"path/filepath"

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

func generationWarnings(discovered []discovery.Warning, result generators.Result) []warnings.Item {
	var items []warnings.Item

	for _, warning := range discovered {
		items = append(items, warnings.Item{File: projectRelative(warning.Directory), Message: warning.Message})
	}

	for _, warning := range result.Warnings {
		items = append(items, warnings.Item{File: warning.File, Method: warning.Method, Message: warning.Message, Hint: warning.Hint})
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

// projectRelative shows a path from the project root, the same way as the warnings of the analyzer.
func projectRelative(path string) string {
	absoluteRoot, rootErr := filepath.Abs(projectRoot)
	if rootErr != nil || !filepath.IsAbs(path) {
		return filepath.ToSlash(path)
	}

	relative, err := filepath.Rel(absoluteRoot, path)
	if err != nil {
		return filepath.ToSlash(path)
	}

	return filepath.ToSlash(relative)
}

func count(number int, noun string) string {
	if number == 1 {
		return fmt.Sprintf("1 %s", noun)
	}

	return fmt.Sprintf("%d %ss", number, noun)
}
