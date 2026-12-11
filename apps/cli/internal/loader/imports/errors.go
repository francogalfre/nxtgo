package imports

import (
	"fmt"
	"strings"

	"golang.org/x/tools/go/packages"
)

func Problems(importPaths []string, loaded map[string]*packages.Package, moduleRoot string) []error {
	var roots []*packages.Package

	for _, importPath := range importPaths {
		if loadedPackage, found := loaded[importPath]; found {
			roots = append(roots, loadedPackage)
		}
	}

	var problems []error
	sawVersionNote := false

	packages.Visit(roots, func(reached *packages.Package) bool {
		stripped := isOutsideModule(reached, moduleRoot)

		for _, packageError := range reached.Errors {
			if isStandardLibrary(reached) {
				continue
			}

			if isVersionMismatchNote(packageError.Msg) {
				sawVersionNote = true

				continue
			}

			if stripped && isStrippedBodyArtifact(packageError.Msg) {
				continue
			}

			problems = append(problems, describe(reached.PkgPath, packageError))
		}

		return true
	}, nil)

	return collapseVersionMismatch(problems, sawVersionNote && len(problems) > 0)
}

func describe(importPath string, packageError packages.Error) error {
	if packageError.Pos == "" || packageError.Pos == "-" {
		return fmt.Errorf("package %s: %s", importPath, packageError.Msg)
	}

	return fmt.Errorf("package %s: %s: %s", importPath, packageError.Pos, packageError.Msg)
}

func isOutsideModule(candidate *packages.Package, moduleRoot string) bool {
	if len(candidate.CompiledGoFiles) == 0 {
		return false
	}

	for _, file := range candidate.CompiledGoFiles {
		if isInsideDirectory(moduleRoot, file) {
			return false
		}
	}

	return true
}

// isStrippedBodyArtifact matches only the type errors that dropping function bodies causes.
func isStrippedBodyArtifact(message string) bool {
	switch {
	case strings.HasPrefix(message, "declared and not used: "):
		return true
	case strings.HasSuffix(message, " imported and not used"):
		return true
	case strings.Contains(message, " imported as ") && strings.HasSuffix(message, " and not used"):
		return true
	}

	return message == "missing function body" || message == "generic function is missing function body" ||
		message == "func init must have a body" || message == "func main must have a body"
}
