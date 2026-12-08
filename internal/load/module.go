package load

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// findModule walks up from startDirectory to the closest go.mod.
// A project without go.mod is valid, so it returns empty strings and no error.
func findModule(startDirectory string) (root, path string, err error) {
	directory := startDirectory
	for {
		goModPath := filepath.Join(directory, "go.mod")
		modulePath, readErr := readModulePath(goModPath)
		if readErr == nil {
			return directory, modulePath, nil
		}
		if !errors.Is(readErr, os.ErrNotExist) {
			return "", "", readErr
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			return "", "", nil
		}
		directory = parent
	}
}

// readModulePath reads the module directive; a tiny scanner avoids a second dependency.
func readModulePath(goModPath string) (string, error) {
	content, err := os.ReadFile(filepath.Clean(goModPath)) // #nosec G304 -- path is built from a folder the user pointed nxtgo at
	if err != nil {
		return "", fmt.Errorf("open %s: %w", goModPath, err)
	}
	modulePath, found, err := scanModulePath(strings.TrimPrefix(string(content), "\ufeff"))
	if err != nil {
		return "", fmt.Errorf("%s: %w", goModPath, err)
	}
	if !found {
		return "", fmt.Errorf("%s has no module directive: add a line like \"module example.com/app\"", goModPath)
	}
	return modulePath, nil
}

// scanModulePath accepts both `module path` and the block form `module ( path )`, with quoted or bare paths.
func scanModulePath(content string) (string, bool, error) {
	inBlock := false
	for _, line := range strings.Split(content, "\n") {
		line, _, _ = strings.Cut(line, "//")
		fields := strings.Fields(line)
		switch {
		case inBlock && len(fields) > 0:
			path, err := unquoteModulePath(fields[0])
			return path, err == nil, err
		case len(fields) == 2 && fields[0] == "module" && fields[1] == "(":
			inBlock = true
		case len(fields) >= 2 && fields[0] == "module":
			path, err := unquoteModulePath(fields[1])
			return path, err == nil, err
		}
	}
	return "", false, nil
}

func unquoteModulePath(raw string) (string, error) {
	if raw[0] != '"' && raw[0] != '`' {
		return raw, nil
	}
	path, err := strconv.Unquote(raw)
	if err != nil {
		return "", fmt.Errorf("module path %s is not a valid quoted string: %w", raw, err)
	}
	return path, nil
}
