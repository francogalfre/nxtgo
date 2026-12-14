package commands

import (
	"path/filepath"
	"testing"

	"github.com/francogalfre/nxtgo/internal/discovery"
	"github.com/francogalfre/nxtgo/internal/generators"
	"github.com/francogalfre/nxtgo/internal/terminal/warnings"
)

func TestNewWarningsSkipsWarningsShownBefore(t *testing.T) {
	kept := warnings.Item{File: "app/a/route.go", Method: "GET", Message: "kept"}
	added := warnings.Item{File: "app/b/route.go", Method: "POST", Message: "added"}

	fresh, shown := newWarnings(nil, []warnings.Item{kept})
	if len(fresh) != 1 {
		t.Fatalf("first run fresh = %v, want 1 item", fresh)
	}

	fresh, shown = newWarnings(shown, []warnings.Item{kept, added})
	if len(fresh) != 1 || fresh[0] != added {
		t.Fatalf("second run fresh = %v, want only the added item", fresh)
	}

	fresh, _ = newWarnings(shown, []warnings.Item{kept, added})
	if len(fresh) != 0 {
		t.Errorf("third run fresh = %v, want none", fresh)
	}
}

func TestGenerationWarningsPrintASharedMessageOnce(t *testing.T) {
	discovered := []discovery.Warning{
		{Directory: "app/a", Message: "same failure"},
		{Directory: "app/b", Message: "same failure"},
		{Directory: "app/c", Message: "other failure"},
	}

	items := generationWarnings(discovered, generators.Result{})
	if len(items) != 2 || items[0].File != "app/a, app/b" || items[1].File != "app/c" {
		t.Errorf("items = %+v", items)
	}
}

func TestGenerationWarningsShowProjectRelativePaths(t *testing.T) {
	absoluteRoot, err := filepath.Abs(projectRoot)
	if err != nil {
		t.Fatal(err)
	}

	message := "route skipped: " + filepath.Join(absoluteRoot, "app", "api", "todos", "route.go") + ":13:12: undefined: Missing"
	items := generationWarnings([]discovery.Warning{{Directory: "app/api/todos", Message: message}}, generators.Result{})

	want := "route skipped: " + filepath.FromSlash("app/api/todos/route.go") + ":13:12: undefined: Missing"
	if len(items) != 1 || items[0].Message != want {
		t.Errorf("message = %+v, want %q", items, want)
	}
}
