package program

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/francogalfre/nxtgo/internal/discovery/routes"
	"github.com/francogalfre/nxtgo/internal/loader"
)

const syntheticRouteCount = 30

const syntheticModelsSource = `package models

import "time"

type Item struct {
	ID        int       ` + "`json:\"id\"`" + `
	Name      string    ` + "`json:\"name\"`" + `
	CreatedAt time.Time ` + "`json:\"createdAt\"`" + `
}
`

const syntheticRouteSource = `package route

import (
	"encoding/json"
	"net/http"

	"example.com/synthetic/internal/models"
)

func GET(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode([]models.Item{})
}

func POST(w http.ResponseWriter, r *http.Request) {
	var input models.Item
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	json.NewEncoder(w).Encode(input)
}
`

// syntheticFolders cycles plain, [id], [...slug] and (group) folders so every route has a distinct path.
func syntheticFolders(count int) []string {
	patterns := []string{"api/plain%[1]d", "api/item%[1]d/[id]", "docs%[1]d/[...slug]", "(group%[1]d)/api/grouped%[1]d"}

	folders := make([]string, 0, count)
	for index := range count {
		pattern := patterns[index%len(patterns)]
		folders = append(folders, fmt.Sprintf(pattern, index))
	}

	return folders
}

// writeSyntheticProject creates a module with an internal/models package and syntheticRouteCount routes.
func writeSyntheticProject(tb testing.TB, root string) string {
	tb.Helper()
	writeTemporary(tb, filepath.Join(root, "go.mod"), "module example.com/synthetic\n\ngo 1.24\n")
	writeTemporary(tb, filepath.Join(root, "internal", "models", "models.go"), syntheticModelsSource)

	for _, folder := range syntheticFolders(syntheticRouteCount) {
		writeTemporary(tb, filepath.Join(root, "app", filepath.FromSlash(folder), "route.go"), syntheticRouteSource)
	}

	return filepath.Join(root, "app")
}

func discoverAndLoad(tb testing.TB, appDirectory string) *loader.Program {
	tb.Helper()

	discovered, warnings, err := routes.Find(appDirectory)
	if err != nil {
		tb.Fatal(err)
	}

	if len(warnings) != 0 {
		tb.Fatalf("unexpected discover warnings: %+v", warnings)
	}

	program, err := Load(context.Background(), appDirectory, discovered)
	if err != nil {
		tb.Fatalf("Load: %v", err)
	}

	if len(program.Routes) != syntheticRouteCount {
		tb.Fatalf("got %d routes, want %d", len(program.Routes), syntheticRouteCount)
	}

	return program
}

func BenchmarkLoad30Routes(b *testing.B) {
	appDirectory := writeSyntheticProject(b, b.TempDir())
	b.ResetTimer()

	for range b.N {
		discoverAndLoad(b, appDirectory)
	}
}

func TestLoad30RoutesUnderOneSecond(t *testing.T) {
	const failureLimit = 3 * time.Second

	appDirectory := writeSyntheticProject(t, t.TempDir())
	started := time.Now()
	program := discoverAndLoad(t, appDirectory)
	cold := time.Since(started)

	for _, route := range program.Routes {
		if len(route.Errors) > 0 {
			t.Fatalf("route %s: %v", route.Route.OutputPath, route.Errors)
		}
	}

	started = time.Now()

	discoverAndLoad(t, appDirectory)

	warm := time.Since(started)
	t.Logf("cold: %s, warm: %s (target 1s, failure limit %s)", cold, warm, failureLimit)

	if !raceEnabled && warm > failureLimit {
		t.Errorf("warm load took %s, limit %s", warm, failureLimit)
	}
}
