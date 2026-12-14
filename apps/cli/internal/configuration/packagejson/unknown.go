package packagejson

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/francogalfre/nxtgo/internal/configuration"
)

// KnownFields are the fields nxtgo reads from its key.
var KnownFields = []string{"in", "out", "zod", "scope", "scripts"}

// UnknownFields lists the fields of the nxtgo key that nxtgo ignores, sorted; an unreadable file has none.
func UnknownFields(directory string) []string {
	parsed, err := readManifest(directory)
	if err != nil {
		return nil
	}

	var fields map[string]json.RawMessage
	if json.Unmarshal(parsed.Nxtgo, &fields) != nil {
		return nil
	}

	var unknown []string

	for field := range fields {
		if !isKnownField(field) {
			unknown = append(unknown, field)
		}
	}

	slices.Sort(unknown)

	return unknown
}

// isKnownField ignores case, as encoding/json does when it reads the key.
func isKnownField(field string) bool {
	return slices.ContainsFunc(KnownFields, func(known string) bool { return strings.EqualFold(known, field) })
}

// setKey writes the saved config into the nxtgo key.
func (e *editor) setKey(top span, saved configuration.Config) error {
	value, err := e.keyValue(top, saved)
	if err != nil {
		return err
	}

	return e.set(top, 0, "nxtgo", value)
}

// keyValue is the saved config followed by the unknown fields the key already has.
func (e *editor) keyValue(top span, saved configuration.Config) (json.RawMessage, error) {
	value, err := json.Marshal(saved)
	if err != nil {
		return nil, fmt.Errorf("encode the nxtgo key: %w", err)
	}

	existing, found, err := e.find(top, "nxtgo")
	if err != nil || !found || e.document[existing.value.start] != '{' {
		return value, err
	}

	fields, err := e.members(existing.value)
	if err != nil {
		return nil, err
	}

	for _, field := range fields {
		if isKnownField(field.key) {
			continue
		}

		name, err := json.Marshal(field.key)
		if err != nil {
			return nil, fmt.Errorf("encode the nxtgo key: %w", err)
		}

		raw := e.document[field.value.start:field.value.end]
		value = fmt.Appendf(value[:len(value)-1], ",%s:%s}", name, raw)
	}

	return value, nil
}
