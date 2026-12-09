// Package packagejson reads and writes the "nxtgo" key of package.json without reformatting the file.
package packagejson

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/francogalfre/nxtgo/internal/config"
)

const fileName = "package.json"

type manifest struct {
	Nxtgo           json.RawMessage   `json:"nxtgo"`
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
}

// Read returns the saved config, or the defaults and false when the key is missing.
func Read(directory string) (config.Config, bool, error) {
	parsed, err := readManifest(directory)
	if err != nil {
		return config.Config{}, false, err
	}

	saved := config.Defaults()
	if len(parsed.Nxtgo) == 0 {
		return saved, false, nil
	}

	if err := json.Unmarshal(parsed.Nxtgo, &saved); err != nil {
		return config.Config{}, false, fmt.Errorf("read the nxtgo key of %s: %w; fix it or delete the key to run the wizard again", fileName, err)
	}

	if saved.Scope != config.ScopeRoutes && saved.Scope != config.ScopeAll {
		return config.Config{}, false, fmt.Errorf("the nxtgo key of %s has scope %q; use %q or %q", fileName, saved.Scope, config.ScopeRoutes, config.ScopeAll)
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

// Write saves the config, and the scripts when asked, and returns notes about scripts it kept.
func Write(directory string, saved config.Config) ([]string, error) {
	path := filepath.Join(directory, fileName)

	document, err := os.ReadFile(path) //nolint:gosec // the path is the project package.json
	if err != nil {
		return nil, missingFileError(directory, err)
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

	if err := os.WriteFile(path, edited.document, 0o644); err != nil { //nolint:gosec // package.json is a world-readable project file
		return nil, fmt.Errorf("write %s: %w", path, err)
	}

	return notes, nil
}

func readManifest(directory string) (manifest, error) {
	document, err := os.ReadFile(filepath.Join(directory, fileName)) //nolint:gosec // the path is the project package.json
	if err != nil {
		return manifest{}, missingFileError(directory, err)
	}

	var parsed manifest
	if err := json.Unmarshal(document, &parsed); err != nil {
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
