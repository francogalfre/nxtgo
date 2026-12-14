package imports

import (
	"errors"
	"strings"

	"golang.org/x/tools/go/packages"
)

// versionMismatchMarker starts the note go/packages appends to every failing package
// when the go command is newer than the Go that built nxtgo.
const versionMismatchMarker = "This application uses version "

var errToolchainNewerThanBuild = errors.New(
	"the go command is newer than the Go that built nxtgo, so some Go source cannot be read: " +
		"update nxtgo or install it with `go install github.com/francogalfre/nxtgo/cmd/nxtgo@latest`",
)

var errGoNotFound = errors.New("the go command was not found on your PATH: install Go 1.24 or later from https://go.dev/dl and run nxtgo again")

// isStandardLibrary reports whether a package ships with Go: a vendor/ path, or no module and no dot in the first path element.
func isStandardLibrary(candidate *packages.Package) bool {
	if candidate.Module != nil {
		return false
	}

	if strings.HasPrefix(candidate.PkgPath, "vendor/") {
		return true
	}

	firstElement, _, _ := strings.Cut(candidate.PkgPath, "/")

	return !strings.Contains(firstElement, ".")
}

func isVersionMismatchNote(message string) bool {
	return strings.HasPrefix(message, versionMismatchMarker)
}

// collapseVersionMismatch drops the repeated version notes and keeps one clear error in their place.
func collapseVersionMismatch(problems []error, sawNote bool) []error {
	if !sawNote {
		return problems
	}

	return append(problems, errToolchainNewerThanBuild)
}
