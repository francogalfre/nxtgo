// Package writer puts the generated tree on disk and leaves unchanged files alone.
package writer

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Write returns how many files it created or changed; stale files are never deleted.
func Write(outputDirectory string, files map[string][]byte) (int, error) {
	paths := make([]string, 0, len(files))
	for path := range files {
		paths = append(paths, path)
	}

	sort.Strings(paths)

	changed := 0

	for _, path := range paths {
		target := filepath.Join(outputDirectory, filepath.FromSlash(path))

		//nolint:gosec // the path is the output folder the user chose
		if existing, err := os.ReadFile(target); err == nil && bytes.Equal(existing, files[path]) {
			continue
		}

		if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
			return changed, fmt.Errorf("create folder for %s: %w", target, err)
		}

		//nolint:gosec // generated sources are meant to be readable by the whole project
		if err := os.WriteFile(target, files[path], 0o644); err != nil {
			return changed, fmt.Errorf("write %s: %w", target, err)
		}

		changed++
	}

	return changed, nil
}
