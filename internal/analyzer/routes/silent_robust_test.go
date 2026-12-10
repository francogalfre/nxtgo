package routes

import (
	"context"
	"fmt"
	"testing"

	"github.com/francogalfre/nxtgo/internal/discovery/routes"
	"github.com/francogalfre/nxtgo/internal/loader/program"
)

func TestBrokenRoutesDoNotPanic(t *testing.T) {
	sources := map[string]string{
		"type error":  "func GET(w http.ResponseWriter, r *http.Request) {\n\tjson.NewEncoder(w).Encode(missing)\n\tw.WriteHeader(unknown)\n\t_ = r.URL.Query().Get(nope)\n}\n",
		"parse error": "func GET(w http.ResponseWriter, r *http.Request) {\n",
	}

	for name, source := range sources {
		t.Run(name, func(t *testing.T) {
			appDirectory := writeProject(t, t.TempDir(), map[string]string{
				"go.mod":                "module example.com/broken\n\ngo 1.24\n",
				"app/api/item/route.go": handlerHeader + source,
			})

			found, _, err := routes.Find(appDirectory)
			if err != nil {
				t.Fatal(err)
			}

			loaded, err := program.Load(context.Background(), appDirectory, found)
			if err != nil {
				t.Fatal(err)
			}

			Analyze(loaded)
		})
	}
}

func TestAnalysisIsDeterministic(t *testing.T) {
	const source = `func send(w http.ResponseWriter, v any) { json.NewEncoder(w).Encode(v) }

func GET(w http.ResponseWriter, r *http.Request) {
	_ = r.URL.Query().Get("b")
	_ = r.URL.Query().Get("a")
	if r.URL.Path == "/x" {
		w.WriteHeader(http.StatusAccepted)
	}
	send(w, map[string]any{"z": 1, "a": "x", "m": nil})
	w.Write([]byte("tail"))
}`

	var first string

	for run := range 4 {
		route := analyzeHandler(t, source)
		current := fmt.Sprintf("%v %+v", route.Methods[0].Query, route.Methods[0].Responses)

		for _, warning := range route.Warnings {
			current += warning.Message + warning.Hint + "|"
		}

		if run == 0 {
			first = current

			continue
		}

		if current != first {
			t.Fatalf("run %d differs:\n%s\n%s", run, current, first)
		}
	}
}
