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

// compiledGoFiles lists the .go files Go would compile in directory, always including route.go.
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
		matches, matchErr := build.Default.MatchFile(directory, name)
		if matchErr != nil {
			return nil, fmt.Errorf("check build constraints of %s: %w", filepath.Join(directory, name), matchErr)
		}
		// route.go is the route itself, so it stays even when its constraints exclude it.
		if matches || name == routeFileName {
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
