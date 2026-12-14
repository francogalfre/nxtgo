package program

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/discovery"
	"github.com/francogalfre/nxtgo/internal/loader"
)

func TestSkipBrokenRoutesSaysGoWorkIsNotSupported(t *testing.T) {
	workspace := t.TempDir()
	if err := os.WriteFile(filepath.Join(workspace, "go.work"), []byte("go 1.24\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	loaded := &loader.Program{ModuleRoot: filepath.Join(workspace, "web"), Routes: []loader.Route{{
		Route:  discovery.Route{Directory: "app/api/todos"},
		Errors: []error{errors.New("no required module provides package example.com/shared; to add it:\n\tgo get example.com/shared")},
	}}}

	message := SkipBrokenRoutes(loaded)[0].Message

	if !strings.Contains(message, "go.work is not supported") || strings.Contains(message, "to add it") {
		t.Errorf("message = %q", message)
	}
}
