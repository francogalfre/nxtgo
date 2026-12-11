// Package segments turns the folder segments of a route into an output path and its dynamic params.
package segments

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"github.com/francogalfre/nxtgo/internal/discovery"
)

// Map's directory is the absolute folder, named in errors so the user can find it.
func Map(directory, relativeDirectory string) (string, []discovery.Param, error) {
	if relativeDirectory == "." {
		return "", nil, nil
	}

	var kept []string
	var params []discovery.Param

	for _, segment := range strings.Split(filepath.ToSlash(relativeDirectory), "/") {
		if isGroupSegment(segment) {
			continue
		}

		if err := checkCatchAllIsLast(directory, params, segment); err != nil {
			return "", nil, err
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

	if err := checkRepeatedNames(directory, params); err != nil {
		return "", nil, err
	}

	return path.Join(kept...), params, nil
}
