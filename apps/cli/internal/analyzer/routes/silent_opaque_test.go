package routes

import (
	"slices"
	"testing"
)

const opaqueHelpers = `type A struct{ ID int }

func level3(w http.ResponseWriter) { json.NewEncoder(w).Encode("x") }
func level2(w http.ResponseWriter) { level3(w) }
func level1(w http.ResponseWriter) { level2(w) }

`

func TestUnreadableWritesMakeTheResponseUnknown(t *testing.T) {
	cases := map[string]string{
		"func variable":  "send := json.NewEncoder\nsend(w).Encode(A{})",
		"deferred":       "defer level1(w)\njson.NewEncoder(w).Encode(A{})",
		"deferred local": "fail := func() { http.Error(w, \"x\", 500) }\ndefer fail()\njson.NewEncoder(w).Encode(A{})",
		"goroutine":      "go level1(w)",
		"write string":   "if r.URL.Path == \"\" { io.WriteString(w, \"a\"); return }\njson.NewEncoder(w).Encode(A{})",
		"copy":           "if r.URL.Path == \"\" { io.Copy(w, r.Body) }\njson.NewEncoder(w).Encode(A{})",
		"deep helper":    "if r.URL.Path == \"\" { level1(w); return }\njson.NewEncoder(w).Encode(A{})",
		"nothing else":   "level1(w)",
	}

	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			route := analyzeHandler(t, opaqueHelpers+"func GET(w http.ResponseWriter, r *http.Request) {\n"+body+"\n}")

			got := responseTypes(route)
			if len(got) == 0 || slices.ContainsFunc(got, func(response string) bool { return response != "Unknown:" }) {
				t.Fatalf("got %v, want only Unknown (%+v)", got, route.Warnings)
			}

			if len(route.Warnings) == 0 {
				t.Fatal("want a warning")
			}
		})
	}
}

func TestUnreadableCallPoisonsItsConstantStatus(t *testing.T) {
	route := analyzeHandler(t, `func GET(w http.ResponseWriter, r *http.Request) {
	send := func(w http.ResponseWriter, status int) {}
	if r.URL.Path == "" {
		send(w, http.StatusConflict)
		return
	}
	json.NewEncoder(w).Encode(1)
}`)

	statuses := []int{}

	for _, response := range route.Methods[0].Responses {
		if response.Kind.String() == "Unknown" {
			statuses = append(statuses, response.Status)
		}
	}

	if !slices.Contains(statuses, 409) {
		t.Fatalf("got %+v", route.Methods[0].Responses)
	}
}

func TestLoggingTheWriterIsHarmless(t *testing.T) {
	route := analyzeHandler(t, `func GET(w http.ResponseWriter, r *http.Request) {
	slog.Info("request", "writer", w, "request", r)
	_ = http.NewResponseController(w)
	json.NewEncoder(w).Encode(1)
}`)

	if got := responseTypes(route); !slices.Equal(got, []string{"JSON:int"}) || len(route.Warnings) != 0 {
		t.Fatalf("got %v %+v", got, route.Warnings)
	}
}

const gapHelpers = `type A struct{ ID int }

func check(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "" {
		json.NewEncoder(w).Encode("bad")
		return
	}
}

func valid(w http.ResponseWriter, r *http.Request) bool {
	if r.URL.Path == "" {
		json.NewEncoder(w).Encode("bad")
		return false
	}
	return true
}

`

func TestReturningWritesReachTheCaller(t *testing.T) {
	cases := map[string]string{
		"void helper":    "check(w, r)\njson.NewEncoder(w).Encode(A{})",
		"ignored result": "valid(w, r)\njson.NewEncoder(w).Encode(A{})",
		"blank result":   "_ = valid(w, r)\njson.NewEncoder(w).Encode(A{})",
		"closure call":   "fail := func() { json.NewEncoder(w).Encode(\"x\") }\nfail()\njson.NewEncoder(w).Encode(A{})",
		"invoked":        "func() { json.NewEncoder(w).Encode(\"x\") }()\njson.NewEncoder(w).Encode(A{})",
		"invoked return": "func() {\nif r.URL.Path == \"\" { json.NewEncoder(w).Encode(\"x\"); return }\n}()\njson.NewEncoder(w).Encode(A{})",
	}

	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			route := analyzeHandler(t, gapHelpers+"func GET(w http.ResponseWriter, r *http.Request) {\n"+body+"\n}")

			assertWarned(t, route, "more than once")

			if got := responseTypes(route); !slices.Equal(got, []string{"Unknown:"}) {
				t.Fatalf("got %v", got)
			}
		})
	}
}

func TestGuardHelpersStayTyped(t *testing.T) {
	cases := map[string]string{
		"guard":         "if !valid(w, r) { return }\njson.NewEncoder(w).Encode(A{})",
		"stored guard":  "ok := valid(w, r)\nif !ok { return }\njson.NewEncoder(w).Encode(A{})",
		"last call":     "check(w, r)",
		"then return":   "if r.URL.Path == \"/\" { check(w, r); return }\njson.NewEncoder(w).Encode(A{})",
		"invoked guard": "if !func() bool { return valid(w, r) }() { return }\njson.NewEncoder(w).Encode(A{})",
	}

	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			route := analyzeHandler(t, gapHelpers+"func GET(w http.ResponseWriter, r *http.Request) {\n"+body+"\n}")

			if len(route.Warnings) != 0 {
				t.Fatalf("got %+v", route.Warnings)
			}
		})
	}
}

func TestNotFoundIsATextError(t *testing.T) {
	route := analyzeHandler(t, `func GET(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "" {
		http.NotFound(w, r)
		return
	}
	json.NewEncoder(w).Encode(1)
}`)

	responses := route.Methods[0].Responses
	if len(route.Warnings) != 0 || len(responses) != 2 || responses[1].Status != 404 || responses[1].Kind.String() != "Text" {
		t.Fatalf("got %+v %+v", responses, route.Warnings)
	}
}

func TestInvisibleJSONHintDoesNotAskForALiteral(t *testing.T) {
	route := analyzeHandler(t, `func GET(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, "{}")
}`)

	if hasWarning(route, "map literal with concrete values") || !hasWarning(route, "Encode") {
		t.Fatalf("got %+v", route.Warnings)
	}
}

func TestReadAllBodyIsAnUnknownBody(t *testing.T) {
	cases := map[string]struct {
		method string
		body   string
		want   bool
	}{
		"post":    {"POST", "_, _ = io.ReadAll(r.Body)", true},
		"limited": {"PUT", "_, _ = io.ReadAll(http.MaxBytesReader(w, r.Body, 1))", true},
		"get":     {"GET", "_, _ = io.ReadAll(r.Body)", false},
		"form":    {"POST", "_, _ = io.ReadAll(r.Body)\n_ = r.FormValue(\"a\")", false},
	}

	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			route := analyzeHandler(t, "func "+test.method+"(w http.ResponseWriter, r *http.Request) {\n"+test.body+"\n}")
			body := route.Methods[0].Body

			if got := body != nil && body.Type == nil; got != test.want {
				t.Fatalf("got %+v", body)
			}

			assertWarned(t, route, "request body is read")
		})
	}
}

func TestSharedHelperWarningNamesTheRoute(t *testing.T) {
	analyzed := analyzeFiles(t, map[string]string{
		"internal/web/web.go": "package web\n\nimport (\n\t\"encoding/json\"\n\t\"net/http\"\n)\n\n" +
			"func JSON(w http.ResponseWriter, v any) { json.NewEncoder(w).Encode(v) }\n\n" +
			"func Load() any { return nil }\n\n" +
			"func Send(w http.ResponseWriter) { JSON(w, Load()) }\n",
		"app/api/item/route.go": "package route\n\nimport (\n\t\"net/http\"\n\n\t\"example.com/silent/internal/web\"\n)\n\n" +
			"func GET(w http.ResponseWriter, r *http.Request) { web.Send(w) }\n",
	})

	if !hasWarning(analyzed, "(route /api/item)") {
		t.Fatalf("got %+v", analyzed.Warnings)
	}
}
