package routes

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/francogalfre/nxtgo/internal/discovery/routes"
	"github.com/francogalfre/nxtgo/internal/loader/program"
)

const syntheticRouteCount = 30

const syntheticModelsSource = "package models\n\ntype Item struct {\n\tID   int    `json:\"id\"`\n\tName string `json:\"name\"`\n}\n"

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

const mismatchSource = `package route

import "net/http"

func GET(w http.ResponseWriter, r *http.Request) {
	_ = r.PathValue("slug")
}
`

func writeProject(t *testing.T, root string, files map[string]string) string {
	t.Helper()

	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	return filepath.Join(root, "app")
}

func runPipeline(t *testing.T, appDirectory string) int {
	t.Helper()

	found, _, err := routes.Find(appDirectory)
	if err != nil {
		t.Fatal(err)
	}

	loaded, err := program.Load(context.Background(), appDirectory, found)
	if err != nil {
		t.Fatal(err)
	}

	return len(Analyze(loaded))
}

func TestPathValueWithoutFolderParamWarns(t *testing.T) {
	appDirectory := writeProject(t, t.TempDir(), map[string]string{
		"go.mod":                  "module example.com/mismatch\n\ngo 1.24\n",
		"app/api/things/route.go": mismatchSource,
	})

	found, _, err := routes.Find(appDirectory)
	if err != nil {
		t.Fatal(err)
	}

	loaded, err := program.Load(context.Background(), appDirectory, found)
	if err != nil {
		t.Fatal(err)
	}

	warnings := Analyze(loaded)[0].Warnings
	if len(warnings) != 1 || warnings[0].Method != http.MethodGet {
		t.Fatalf("got %+v, want one GET warning", warnings)
	}
}

func TestPipeline30Routes(t *testing.T) {
	files := map[string]string{
		"go.mod":                    "module example.com/synthetic\n\ngo 1.24\n",
		"internal/models/models.go": syntheticModelsSource,
	}

	for index := range syntheticRouteCount {
		files[fmt.Sprintf("app/api/plain%d/route.go", index)] = syntheticRouteSource
	}

	appDirectory := writeProject(t, t.TempDir(), files)

	started := time.Now()
	count := runPipeline(t, appDirectory)
	cold := time.Since(started)

	started = time.Now()

	runPipeline(t, appDirectory)
	t.Logf("%d routes, cold: %s, warm: %s", count, cold, time.Since(started))

	if count != syntheticRouteCount {
		t.Fatalf("got %d routes, want %d", count, syntheticRouteCount)
	}
}
