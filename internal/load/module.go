package load

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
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
	file, err := os.Open(filepath.Clean(goModPath)) // #nosec G304 -- path is built from a folder the user pointed nxtgo at
	if err != nil {
		return "", fmt.Errorf("open %s: %w", goModPath, err)
	}
	defer func() { _ = file.Close() }() // read-only file, a close error changes nothing
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) >= 2 && fields[0] == "module" {
			return strings.Trim(fields[1], `"`), nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("read %s: %w", goModPath, err)
	}
	return "", fmt.Errorf("%s has no module directive: add a line like \"module example.com/app\"", goModPath)
}
