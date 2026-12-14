// Package packagejson reads and writes the "nxtgo" key of package.json without reformatting the file.
package packagejson

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/francogalfre/nxtgo/internal/configuration"
)

const fileName = "package.json"

var byteOrderMark = []byte("\xef\xbb\xbf")

type manifest struct {
	Nxtgo           json.RawMessage   `json:"nxtgo"`
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
}

// Read returns the saved config, or the defaults and false when the key is missing.
func Read(directory string) (configuration.Config, bool, error) {
	parsed, err := readManifest(directory)
	if err != nil {
		return configuration.Config{}, false, err
	}

	saved := configuration.Defaults()
	if len(parsed.Nxtgo) == 0 || string(parsed.Nxtgo) == "null" {
		return saved, false, nil
	}

	if err := json.Unmarshal(parsed.Nxtgo, &saved); err != nil {
		return configuration.Config{}, false, fmt.Errorf("read the nxtgo key of %s: %w; fix it or delete the key to run the wizard again", fileName, err)
	}

	defaults := configuration.Defaults()
	saved.In = cmp.Or(saved.In, defaults.In)
	saved.Out = cmp.Or(saved.Out, defaults.Out)
	saved.Scope = cmp.Or(saved.Scope, defaults.Scope)

	if saved.Scope != configuration.ScopeRoutes && saved.Scope != configuration.ScopeAll {
		return configuration.Config{}, false, fmt.Errorf("the nxtgo key of %s has scope %q; use %q or %q", fileName, saved.Scope, configuration.ScopeRoutes, configuration.ScopeAll)
	}

	return saved, true, nil
}

// HasDependency reports whether name is in dependencies or devDependencies.
func HasDependency(directory, name string) bool {
	parsed, err := readManifest(directory)
	if err != nil {
		return false
	}

	_, inDependencies := parsed.Dependencies[name]
	_, inDevDependencies := parsed.DevDependencies[name]

	return inDependencies || inDevDependencies
}

// DependencyVersion returns the range of name from dependencies or devDependencies, empty when it is missing.
func DependencyVersion(directory, name string) string {
	parsed, err := readManifest(directory)
	if err != nil {
		return ""
	}

	if version, found := parsed.Dependencies[name]; found {
		return version
	}

	return parsed.DevDependencies[name]
}

// Write saves the config, and the scripts when asked, and returns notes about scripts it kept.
func Write(directory string, saved configuration.Config) ([]string, error) {
	path := filepath.Join(directory, fileName)

	document, err := os.ReadFile(path) //nolint:gosec // the path is the project package.json
	if err != nil {
		return nil, missingFileError(directory, err)
	}

	if err := validate(document); err != nil {
		return nil, err
	}

	edited := &editor{document: document, unit: detectUnit(document), newline: detectNewline(document)}

	top, err := edited.topObject()
	if err != nil {
		return nil, err
	}

	if err := edited.set(top, 0, "nxtgo", saved); err != nil {
		return nil, err
	}

	var notes []string
	if saved.Scripts {
		if notes, err = edited.setScripts(); err != nil {
			return nil, err
		}
	}

	if err := validate(edited.document); err != nil {
		return nil, fmt.Errorf("refusing to write a broken %s: %w", fileName, err)
	}

	if err := writeAtomically(path, edited.document); err != nil {
		return nil, err
	}

	return notes, nil
}

func readManifest(directory string) (manifest, error) {
	document, err := os.ReadFile(filepath.Join(directory, fileName)) //nolint:gosec // the path is the project package.json
	if err != nil {
		return manifest{}, missingFileError(directory, err)
	}

	var parsed manifest
	if err := json.Unmarshal(bytes.TrimPrefix(document, byteOrderMark), &parsed); err != nil {
		return manifest{}, fmt.Errorf("parse %s in %s: %w", fileName, directory, err)
	}

	return parsed, nil
}

func missingFileError(directory string, err error) error {
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("no %s in %s: run nxtgo from the root of your Next.js project", fileName, directory)
	}

	return fmt.Errorf("read %s in %s: %w", fileName, directory, err)
}

// validate checks the document is a JSON object, so editing never starts from or ends in a broken file.
func validate(document []byte) error {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(bytes.TrimPrefix(document, byteOrderMark), &object); err != nil {
		return fmt.Errorf("%s is not a valid JSON object: %w", fileName, err)
	}

	return nil
}
