package discover

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"
)

// ParamKind is the shape of a dynamic route segment.
type ParamKind int

const (
	// ParamSingle is [id], which becomes a string.
	ParamSingle ParamKind = iota
	// ParamCatchAll is [...slug], which becomes string[].
	ParamCatchAll
	// ParamOptionalCatchAll is [[...slug]], which becomes string[] | undefined.
	ParamOptionalCatchAll
)

// Param is one dynamic segment of a route folder.
type Param struct {
	Name string
	Kind ParamKind
}

// dynamicForms are the only bracket forms Next.js accepts. The longest prefix comes first.
var dynamicForms = []struct {
	prefix string
	suffix string
	kind   ParamKind
}{
	{"[[...", "]]", ParamOptionalCatchAll},
	{"[...", "]", ParamCatchAll},
	{"[", "]", ParamSingle},
}

// paramNameChars are the characters a dynamic segment name may use.
const paramNameChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-"

// mapSegments turns a folder path relative to app/ into an output path and its params.
// directory is the absolute folder, named in errors so the user can find it.
func mapSegments(directory, relativeDirectory string) (string, []Param, error) {
	if relativeDirectory == "." {
		return "", nil, nil
	}
	var kept []string
	var params []Param
	for _, segment := range strings.Split(filepath.ToSlash(relativeDirectory), "/") {
		if isGroupSegment(segment) {
			continue
		}
		if len(params) > 0 && params[len(params)-1].Kind != ParamSingle {
			return "", nil, fmt.Errorf(
				"catch-all [...%s] must be the last segment of the route, but %s continues with %q",
				params[len(params)-1].Name, directory, segment,
			)
		}
		kept = append(kept, segment)
		if !strings.ContainsAny(segment, "[]") {
			continue
		}
		param, ok := parseParam(segment)
		if !ok {
			return "", nil, fmt.Errorf(
				"invalid dynamic segment %q in %s: use [name], [...name] or [[...name]]",
				segment,
				directory,
			)
		}
		params = append(params, param)
	}
	if err := checkParamLayout(directory, params); err != nil {
		return "", nil, err
	}
	return path.Join(kept...), params, nil
}

// checkParamLayout rejects a param name that appears twice, which Next rejects too.
func checkParamLayout(directory string, params []Param) error {
	seen := make(map[string]bool, len(params))
	for _, param := range params {
		if seen[param.Name] {
			return fmt.Errorf("param %q is repeated in %s: each dynamic segment needs a unique name", param.Name, directory)
		}
		seen[param.Name] = true
	}
	return nil
}

func isGroupSegment(segment string) bool {
	return strings.HasPrefix(segment, "(") && strings.HasSuffix(segment, ")")
}

// parseParam returns the param of a bracket segment; ok is false when it is not a valid form.
func parseParam(segment string) (Param, bool) {
	for _, form := range dynamicForms {
		if strings.HasPrefix(segment, form.prefix) && strings.HasSuffix(segment, form.suffix) {
			name := segment[len(form.prefix) : len(segment)-len(form.suffix)]
			return Param{Name: name, Kind: form.kind}, isParamName(name)
		}
	}
	return Param{}, false
}

func isParamName(name string) bool {
	if name == "" {
		return false
	}
	for _, char := range name {
		if !strings.ContainsRune(paramNameChars, char) {
			return false
		}
	}
	return true
}
