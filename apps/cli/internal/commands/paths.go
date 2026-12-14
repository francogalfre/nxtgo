package commands

import (
	"cmp"
	"path/filepath"
	"slices"
	"strings"
)

// projectRelative shows a path from the project root, the same way as the warnings of the analyzer.
func projectRelative(path string) string {
	if !filepath.IsAbs(path) {
		return filepath.ToSlash(path)
	}

	relative, err := filepath.Rel(resolved(projectRoot), resolved(path))
	if err != nil {
		return filepath.ToSlash(path)
	}

	return filepath.ToSlash(relative)
}

// projectRelativeText shortens the absolute project root inside a message, so file paths read from the project root.
func projectRelativeText(text string) string {
	absoluteRoot, err := filepath.Abs(projectRoot)
	if err != nil {
		return text
	}

	// The longer spelling goes first, because one can be the end of the other, such as /private/var and /var.
	roots := []string{absoluteRoot, resolved(projectRoot)}
	slices.SortFunc(roots, func(first, second string) int { return cmp.Compare(len(second), len(first)) })

	for _, root := range roots {
		text = strings.ReplaceAll(text, root+string(filepath.Separator), "")
	}

	return text
}

// resolved is the absolute path with symlinks followed, because a shell can open the project through one.
func resolved(path string) string {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return path
	}

	target, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return absolute
	}

	return target
}
