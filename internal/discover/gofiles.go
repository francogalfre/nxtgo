package discover

import (
	"fmt"
	"go/build"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// generatedFilePrefix is reserved for code that Next generates next to route.go.
const generatedFilePrefix = "zz_next_route_"

// matchesBuildContext reports whether Go compiles the file name in directory for the current GOOS, GOARCH and tags.
func matchesBuildContext(directory, name string) (bool, error) {
	matches, err := build.Default.MatchFile(directory, name)
	if err != nil {
		return false, fmt.Errorf("check build constraints of %s: %w", filepath.Join(directory, name), err)
	}
	return matches, nil
}

// compiledGoFiles lists the .go files Go would compile in directory.
func compiledGoFiles(directory string) ([]string, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, fmt.Errorf("read route folder %s: %w", directory, err)
	}
	var files []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !isCandidateGoFile(name) {
			continue
		}
		matches, matchErr := matchesBuildContext(directory, name)
		if matchErr != nil {
			return nil, matchErr
		}
		if matches {
			files = append(files, filepath.Join(directory, name))
		}
	}
	sort.Strings(files)
	return files, nil
}

func isCandidateGoFile(name string) bool {
	return strings.HasSuffix(name, ".go") &&
		!strings.HasSuffix(name, "_test.go") &&
		!strings.HasPrefix(name, generatedFilePrefix) &&
		!strings.HasPrefix(name, "_") &&
		!strings.HasPrefix(name, ".")
}
