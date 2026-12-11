package packagejson

import (
	"encoding/json"
	"errors"
	"fmt"
)

// npx fetches nxtgo when the project does not install it, so the scripts work for a user who only ran npx nxtgo.
const regenerateCommand = "npx --yes nxtgo --yes"

// legacyRegenerateCommand is what earlier versions wrote; it fails without a global install, so it is migrated.
const legacyRegenerateCommand = "nxtgo --yes"

var regenerateScripts = []string{"predev", "prebuild"}

// setScripts adds predev and prebuild, and returns a note for each one that already holds another command.
func (e *editor) setScripts() ([]string, error) {
	if err := e.ensureScriptsObject(); err != nil {
		return nil, err
	}

	var notes []string

	for _, name := range regenerateScripts {
		note, err := e.setScript(name)
		if err != nil {
			return nil, err
		}

		if note != "" {
			notes = append(notes, note)
		}
	}

	return notes, nil
}

func (e *editor) ensureScriptsObject() error {
	top, err := e.topObject()
	if err != nil {
		return err
	}

	existing, ok, err := e.find(top, "scripts")
	if err != nil {
		return err
	}

	if ok {
		if e.document[existing.value.start] != '{' {
			return errors.New(`"scripts" in package.json is not an object: fix it, or answer no to the automatic regeneration question`)
		}

		return nil
	}

	return e.set(top, 0, "scripts", map[string]string{})
}

func (e *editor) setScript(name string) (string, error) {
	top, err := e.topObject()
	if err != nil {
		return "", err
	}

	scripts, _, err := e.find(top, "scripts")
	if err != nil {
		return "", err
	}

	object := scripts.value

	current, ok, err := e.find(object, name)
	if err != nil {
		return "", err
	}

	if !ok {
		return "", e.set(object, 1, name, regenerateCommand)
	}

	var existing string
	if err := json.Unmarshal(e.document[current.value.start:current.value.end], &existing); err != nil || existing == regenerateCommand {
		return "", nil
	}

	if existing == legacyRegenerateCommand {
		return fmt.Sprintf("script %q updated from %q to %q", name, existing, regenerateCommand), e.set(object, 1, name, regenerateCommand)
	}

	return fmt.Sprintf("script %q already runs %q, left unchanged; add %q to it to regenerate automatically", name, existing, regenerateCommand), nil
}
