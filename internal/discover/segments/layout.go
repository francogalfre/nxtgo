package segments

import (
	"fmt"

	"github.com/francogalfre/nxtgo/internal/discover"
)

func checkRepeatedNames(directory string, params []discover.Param) error {
	seen := make(map[string]bool, len(params))

	for _, param := range params {
		if seen[param.Name] {
			return fmt.Errorf("param %q is repeated in %s: each dynamic segment needs a unique name", param.Name, directory)
		}

		seen[param.Name] = true
	}

	return nil
}

func checkCatchAllIsLast(directory string, params []discover.Param, segment string) error {
	if len(params) == 0 || params[len(params)-1].Kind == discover.ParamSingle {
		return nil
	}

	return fmt.Errorf(
		"catch-all [...%s] must be the last segment of the route, but %s continues with %q",
		params[len(params)-1].Name, directory, segment,
	)
}
