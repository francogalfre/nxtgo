package program

import (
	"errors"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/discovery"
	"github.com/francogalfre/nxtgo/internal/loader"
)

func TestSkipBrokenRoutesKeepsGoodRouteAndWarnsAboutBrokenOne(t *testing.T) {
	loaded := loadCorpusCase(t, "broken")

	warnings := SkipBrokenRoutes(loaded)

	if len(loaded.Routes) != 1 || loaded.Routes[0].Route.OutputPath != "api/good" {
		t.Fatalf("kept routes = %d, want only api/good", len(loaded.Routes))
	}

	if len(warnings) != 1 {
		t.Fatalf("got %d warnings, want 1: %+v", len(warnings), warnings)
	}

	if !strings.Contains(warnings[0].Directory, "broken") {
		t.Errorf("warning directory = %q, want the broken route", warnings[0].Directory)
	}

	if !strings.Contains(warnings[0].Message, "example.com/nothere/missing") {
		t.Errorf("warning message misses the failing import: %s", warnings[0].Message)
	}
}

func TestSkipBrokenRoutesHintsAtImportsOnlyForImportErrors(t *testing.T) {
	tests := map[string]struct {
		err      error
		wantHint string
	}{
		"missing module": {
			err:      errors.New("route.go:3:2: no required module provides package example.com/nothere/missing"),
			wantHint: importHint,
		},
		"type error": {
			err:      errors.New("route.go:13:12: undefined: Missing"),
			wantHint: typeErrorHint,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			loaded := &loader.Program{Routes: []loader.Route{{
				Route:  discovery.Route{Directory: "app/api/todos"},
				Errors: []error{test.err},
			}}}

			warnings := SkipBrokenRoutes(loaded)

			if len(warnings) != 1 || !strings.HasSuffix(warnings[0].Message, test.wantHint) {
				t.Errorf("warning = %+v, want it to end with %q", warnings, test.wantHint)
			}
		})
	}
}
