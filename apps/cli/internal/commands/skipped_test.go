package commands

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sharedModel = `package models

type Shared struct {
	ID string ` + "`json:\"id\"`" + `
}

type OnlyBroken struct {
	Name string ` + "`json:\"name\"`" + `
}
`

const goodRoute = `package route

import (
	"encoding/json"
	"net/http"

	"example.com/skipped/models"
)

func POST(w http.ResponseWriter, r *http.Request) {
	var body models.Shared
	json.NewDecoder(r.Body).Decode(&body)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(body)
}
`

const brokenRoute = `package route

import (
	"encoding/json"
	"net/http"

	"example.com/nothere/missing"
	"example.com/skipped/models"
)

type reply struct {
	Shared models.Shared     ` + "`json:\"shared\"`" + `
	Only   models.OnlyBroken ` + "`json:\"only\"`" + `
}

func POST(w http.ResponseWriter, r *http.Request) {
	var body reply
	json.NewDecoder(r.Body).Decode(&body)
	missing.Touch()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(body)
}
`

const workingRoute = `package route

import (
	"encoding/json"
	"net/http"

	"example.com/skipped/models"
)

type reply struct {
	Shared models.Shared     ` + "`json:\"shared\"`" + `
	Only   models.OnlyBroken ` + "`json:\"only\"`" + `
}

func POST(w http.ResponseWriter, r *http.Request) {
	var body reply
	json.NewDecoder(r.Body).Decode(&body)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(body)
}
`

func TestSkippedRouteLeavesTheOutputAndComesBack(t *testing.T) {
	t.Chdir(t.TempDir())

	writeProjectFile(t, "go.mod", "module example.com/skipped\n\ngo 1.24\n")
	writeProjectFile(t, "package.json", "{\"name\":\"skipped\"}\n")
	writeProjectFile(t, "models/models.go", sharedModel)
	writeProjectFile(t, filepath.Join("app", "api", "good", "route.go"), goodRoute)

	broken := filepath.Join("app", "api", "other", "route.go")
	api := filepath.Join("types", "go", "api.ts")
	schemas := filepath.Join("types", "go", "api.zod.ts")

	generate := func(arguments ...string) {
		t.Helper()

		if code := Run(append([]string{"--yes", "--zod"}, arguments...), io.Discard, io.Discard, "1.2.3"); code != exitSuccess {
			t.Fatalf("exit code = %d", code)
		}
	}

	read := func(path string) string {
		t.Helper()

		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}

		return string(content)
	}

	writeProjectFile(t, broken, workingRoute)
	generate()

	for _, file := range []string{api, schemas} {
		for _, want := range []string{"Shared", "OnlyBroken", "POST /api/other"} {
			if file == schemas && strings.HasPrefix(want, "POST") {
				continue
			}

			if !strings.Contains(read(file), want) {
				t.Fatalf("%s misses %s before the route breaks", file, want)
			}
		}
	}

	writeProjectFile(t, broken, brokenRoute)
	generate()

	for _, file := range []string{api, schemas} {
		content := read(file)

		if !strings.Contains(content, "Shared") {
			t.Errorf("%s lost the shared type", file)
		}

		for _, gone := range []string{"OnlyBroken", "POST /api/other"} {
			if strings.Contains(content, gone) {
				t.Errorf("%s still has %s after the route was skipped", file, gone)
			}
		}
	}

	if code := Run([]string{"--check", "--zod"}, io.Discard, io.Discard, "1.2.3"); code != exitFailure {
		t.Errorf("--check exit code = %d, want %d", code, exitFailure)
	}

	writeProjectFile(t, broken, workingRoute)
	generate()

	for _, want := range []string{"OnlyBroken", "POST /api/other"} {
		if !strings.Contains(read(api), want) {
			t.Errorf("%s did not come back after the route was fixed", want)
		}
	}
}
