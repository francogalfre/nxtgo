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

// mapSegments turns a folder path relative to app/ into an output path and its params.
func mapSegments(relativeDirectory string) (string, []Param, error) {
	if relativeDirectory == "." {
		return "", nil, nil
	}
	var kept []string
	var params []Param
	for _, segment := range strings.Split(filepath.ToSlash(relativeDirectory), "/") {
		if isGroupSegment(segment) {
			continue
		}
		kept = append(kept, segment)
		param, ok, err := parseParam(segment)
		if err != nil {
			return "", nil, err
		}
		if ok {
			params = append(params, param)
		}
	}
	return path.Join(kept...), params, nil
}

func isGroupSegment(segment string) bool {
	return strings.HasPrefix(segment, "(") && strings.HasSuffix(segment, ")")
}

func parseParam(segment string) (Param, bool, error) {
	if !strings.HasPrefix(segment, "[") {
		return Param{}, false, nil
	}
	kind, name := ParamSingle, ""
	switch {
	case strings.HasPrefix(segment, "[[...") && strings.HasSuffix(segment, "]]"):
		kind, name = ParamOptionalCatchAll, segment[len("[[..."):len(segment)-2]
	case strings.HasPrefix(segment, "[...") && strings.HasSuffix(segment, "]"):
		kind, name = ParamCatchAll, segment[len("[..."):len(segment)-1]
	case strings.HasSuffix(segment, "]"):
		name = segment[1 : len(segment)-1]
	}
	if name == "" {
		return Param{}, false, fmt.Errorf("invalid dynamic segment %q: expected [name], [...name] or [[...name]]", segment)
	}
	return Param{Name: name, Kind: kind}, true, nil
}
