package routes

import (
	"path/filepath"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/loader"
)

// nameRoute says which route reached a warning that points outside its folder.
func nameRoute(warnings []analyzer.Warning, route *loader.Route) {
	folder, err := filepath.Abs(route.Route.Directory)
	if err != nil {
		return
	}

	for position := range warnings {
		file := warnings[position].Position.Filename
		if file != "" && filepath.Dir(file) != folder {
			warnings[position].Message += " (route /" + route.Route.OutputPath + ")"
		}
	}
}
