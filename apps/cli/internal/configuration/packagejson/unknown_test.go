package packagejson

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/configuration"
)

func TestWritePreservesUnknownFieldsOfTheKey(t *testing.T) {
	directory := writeManifest(t, `{"nxtgo": {"Out": "old", "ouut": "typo", "future": {"a": [1]}}}`)

	if _, err := Write(directory, configuration.Config{In: "app", Out: "new", Scope: configuration.ScopeRoutes}); err != nil {
		t.Fatal(err)
	}

	document, err := os.ReadFile(filepath.Join(directory, "package.json"))
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{`"out": "new"`, `"ouut": "typo"`, `"future": {`} {
		if !strings.Contains(string(document), want) {
			t.Errorf("document misses %s:\n%s", want, document)
		}
	}

	if strings.Contains(string(document), `"Out"`) {
		t.Errorf("a known field in another case was kept:\n%s", document)
	}

	if got := UnknownFields(directory); !slices.Equal(got, []string{"future", "ouut"}) {
		t.Errorf("UnknownFields = %v", got)
	}
}
