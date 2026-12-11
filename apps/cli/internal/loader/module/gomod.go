package module

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// readPath uses a tiny scanner to avoid a second dependency.
func readPath(goModPath string) (string, error) {
	content, err := os.ReadFile(filepath.Clean(goModPath)) // #nosec G304 -- path is built from a folder the user pointed nxtgo at
	if err != nil {
		return "", fmt.Errorf("open %s: %w", goModPath, err)
	}

	modulePath, found, err := scanPath(strings.TrimPrefix(string(content), "\ufeff"))
	if err != nil {
		return "", fmt.Errorf("%s: %w", goModPath, err)
	}

	if !found {
		return "", fmt.Errorf("%s has no module directive: add a line like \"module example.com/app\"", goModPath)
	}

	return modulePath, nil
}

func scanPath(content string) (string, bool, error) {
	inBlock := false

	for _, line := range strings.Split(content, "\n") {
		line, _, _ = strings.Cut(line, "//")
		fields := strings.Fields(line)

		switch {
		case inBlock && len(fields) > 0:
			path, err := unquote(fields[0])

			return path, err == nil, err
		case len(fields) == 2 && fields[0] == "module" && fields[1] == "(":
			inBlock = true
		case len(fields) >= 2 && fields[0] == "module":
			path, err := unquote(fields[1])

			return path, err == nil, err
		}
	}

	return "", false, nil
}

func unquote(raw string) (string, error) {
	if raw[0] != '"' && raw[0] != '`' {
		return raw, nil
	}

	path, err := strconv.Unquote(raw)
	if err != nil {
		return "", fmt.Errorf("module path %s is not a valid quoted string: %w", raw, err)
	}

	return path, nil
}
