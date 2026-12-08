// Package module finds the go.mod above a folder and reads its module path.
package module

import (
	"errors"
	"os"
	"path/filepath"
)

// Find returns empty strings and no error when there is no go.mod, which is valid.
func Find(startDirectory string) (root, path string, err error) {
	directory := startDirectory

	for {
		goModPath := filepath.Join(directory, "go.mod")

		modulePath, readErr := readPath(goModPath)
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
