package packagejson

import (
	"encoding/json"
	"fmt"
)

const regenerateCommand = "nxtgo --yes"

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

	_, ok, err := e.find(top, "scripts")
	if err != nil || ok {
		return err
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

	return fmt.Sprintf("script %q already runs %q, left unchanged; add %q to it to regenerate automatically", name, existing, regenerateCommand), nil
}
