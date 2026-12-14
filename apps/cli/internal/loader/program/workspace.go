package program

import (
	"os"
	"path/filepath"
	"regexp"
)

const workspaceHint = "go.work is not supported (nxtgo loads with GOWORK=off): require the module in go.mod, " +
	"with a replace for a local one, then run nxtgo again"

var goGetAdvice = regexp.MustCompile(`; to add it:\s+go get [^\s;]+`)

// insideWorkspace says whether a go.work file is in the folder or above it.
func insideWorkspace(directory string) bool {
	if directory == "" {
		return false
	}

	if _, err := os.Stat(filepath.Join(directory, "go.work")); err == nil {
		return true
	}

	parent := filepath.Dir(directory)

	return parent != directory && insideWorkspace(parent)
}

func withoutGoGetAdvice(message string) string {
	return goGetAdvice.ReplaceAllString(message, "")
}
