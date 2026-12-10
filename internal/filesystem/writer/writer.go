// Package writer puts the generated tree on disk and leaves unchanged files alone.
package writer

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Write returns how many files it created or changed; use Prune for stale ones.
func Write(outputDirectory string, files map[string][]byte) (int, error) {
	if err := refuseHandwritten(outputDirectory, files); err != nil {
		return 0, err
	}

	changed := 0

	for _, path := range sortedPaths(files) {
		target := filepath.Join(outputDirectory, filepath.FromSlash(path))

		//nolint:gosec // the path is the output folder the user chose
		if existing, err := os.ReadFile(target); err == nil && bytes.Equal(existing, files[path]) {
			continue
		}

		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil { //nolint:gosec // generated folders are meant to be readable by the whole project
			return changed, fmt.Errorf("create folder for %s: %w", target, err)
		}

		if err := writeAtomically(target, files[path]); err != nil {
			return changed, err
		}

		changed++
	}

	return changed, nil
}

func sortedPaths(files map[string][]byte) []string {
	paths := make([]string, 0, len(files))
	for path := range files {
		paths = append(paths, path)
	}

	sort.Strings(paths)

	return paths
}

// writeAtomically writes a temp file next to the target and renames it, so readers never see half a file.
func writeAtomically(target string, content []byte) error {
	temporary, err := os.CreateTemp(filepath.Dir(target), ".nxtgo-*")
	if err != nil {
		return fmt.Errorf("write %s: %w", target, err)
	}

	defer os.Remove(temporary.Name())

	_, writeErr := temporary.Write(content)
	closeErr := temporary.Close()

	if err := errors.Join(writeErr, closeErr); err != nil {
		return fmt.Errorf("write %s: %w", target, err)
	}

	//nolint:gosec // generated sources are meant to be readable by the whole project
	if err := os.Chmod(temporary.Name(), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", target, err)
	}

	if err := os.Rename(temporary.Name(), target); err != nil {
		return fmt.Errorf("write %s: %w", target, err)
	}

	return nil
}
