package program

import (
	"strings"
	"testing"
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
