package writer

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// stalePaths returns the generated files on disk that the given tree no longer produces.
func stalePaths(outputDirectory string, files map[string][]byte) ([]string, error) {
	onDisk, err := generatedPaths(outputDirectory)
	if err != nil {
		return nil, fmt.Errorf("scan %s: %w", outputDirectory, err)
	}

	var stale []string

	for _, path := range onDisk {
		if _, kept := files[path]; !kept {
			stale = append(stale, path)
		}
	}

	sort.Strings(stale)

	return stale, nil
}

// Prune deletes the stale generated files and the folders they leave empty, and returns how many files it removed.
func Prune(outputDirectory string, files map[string][]byte) (int, error) {
	stale, err := stalePaths(outputDirectory, files)
	if err != nil {
		return 0, err
	}

	for position, path := range stale {
		target := filepath.Join(outputDirectory, filepath.FromSlash(path))
		if err := os.Remove(target); err != nil {
			return position, fmt.Errorf("remove stale file %s: %w", target, err)
		}

		removeEmptyParents(outputDirectory, filepath.Dir(target))
	}

	return len(stale), nil
}

// removeEmptyParents stops at the output folder or at the first folder that still holds something.
func removeEmptyParents(outputDirectory, directory string) {
	for directory != filepath.Clean(outputDirectory) {
		if os.Remove(directory) != nil { // fails on a folder that is not empty, which is the stop signal
			return
		}

		directory = filepath.Dir(directory)
	}
}
