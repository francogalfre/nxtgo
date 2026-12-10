package packagejson

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type span struct {
	start int
	end   int
}

type member struct {
	key   string
	value span
}

// editor changes members of a JSON document in place, leaving every other byte as it was.
type editor struct {
	document []byte
	unit     string
	newline  string
}

func (e *editor) topObject() (span, error) {
	start := bytes.IndexByte(e.document, '{')
	end := bytes.LastIndexByte(e.document, '}')

	if start < 0 || end < start {
		return span{}, errors.New("package.json is not a JSON object")
	}

	return span{start: start, end: end + 1}, nil
}

func (e *editor) members(object span) ([]member, error) {
	decoder := json.NewDecoder(bytes.NewReader(e.document[object.start:object.end]))

	if _, err := decoder.Token(); err != nil {
		return nil, fmt.Errorf("read package.json: %w", err)
	}

	var found []member

	for decoder.More() {
		keyToken, err := decoder.Token()
		if err != nil {
			return nil, fmt.Errorf("read package.json: %w", err)
		}

		var raw json.RawMessage
		if err := decoder.Decode(&raw); err != nil {
			return nil, fmt.Errorf("read package.json: %w", err)
		}

		end := object.start + int(decoder.InputOffset())
		key, _ := keyToken.(string)
		found = append(found, member{key: key, value: span{start: end - len(raw), end: end}})
	}

	return found, nil
}

func (e *editor) find(object span, key string) (member, bool, error) {
	found, err := e.members(object)
	if err != nil {
		return member{}, false, err
	}

	for _, candidate := range found {
		if candidate.key == key {
			return candidate, true, nil
		}
	}

	return member{}, false, nil
}

// set replaces the member if it exists, and appends it after the last member otherwise.
func (e *editor) set(object span, depth int, key string, value any) error {
	rendered, err := e.render(value, depth+1)
	if err != nil {
		return err
	}

	existing, ok, err := e.find(object, key)
	if err != nil {
		return err
	}

	if ok {
		e.splice(existing.value, rendered)

		return nil
	}

	return e.insert(object, depth, key, rendered)
}

func (e *editor) insert(object span, depth int, key, rendered string) error {
	found, err := e.members(object)
	if err != nil {
		return err
	}

	line := e.newline + strings.Repeat(e.unit, depth+1) + fmt.Sprintf("%q: ", key) + rendered

	if len(found) == 0 {
		e.splice(span{start: object.start + 1, end: object.end - 1}, line+e.newline+strings.Repeat(e.unit, depth))

		return nil
	}

	last := found[len(found)-1].value.end
	e.splice(span{start: last, end: last}, ","+line)

	return nil
}

func (e *editor) splice(target span, replacement string) {
	updated := make([]byte, 0, len(e.document)+len(replacement))
	updated = append(updated, e.document[:target.start]...)
	updated = append(updated, replacement...)
	updated = append(updated, e.document[target.end:]...)
	e.document = updated
}

func (e *editor) render(value any, depth int) (string, error) {
	encoded, err := json.MarshalIndent(value, strings.Repeat(e.unit, depth), e.unit)
	if err != nil {
		return "", fmt.Errorf("encode package.json value: %w", err)
	}

	return strings.ReplaceAll(string(encoded), "\n", e.newline), nil
}
