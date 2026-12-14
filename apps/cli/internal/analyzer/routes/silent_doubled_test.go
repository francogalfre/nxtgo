package routes

import (
	"slices"
	"testing"
)

const writeHelpers = `type A struct{ ID int }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		http.Error(w, "encode", http.StatusInternalServerError)
	}
}

func valid(w http.ResponseWriter, r *http.Request) bool {
	if r.URL.Path == "" {
		writeJSON(w, http.StatusBadRequest, A{})
		return false
	}
	return true
}

`

func TestBodyWrittenTwiceIsUnknown(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		body string
		want []string
	}{
		"second encode": {
			"enc := json.NewEncoder(w)\nenc.Encode(A{1})\nif r.URL.Path == \"/x\" { enc.Encode(A{2}) }",
			[]string{"Unknown:"},
		},
		"missing return": {
			"if r.URL.Path == \"/x\" { http.Error(w, \"no\", http.StatusBadRequest) }\njson.NewEncoder(w).Encode(A{})",
			[]string{"JSON:A", "Unknown:"},
		},
		"loop":   {"for range 3 { json.NewEncoder(w).Encode(A{}) }", []string{"Unknown:"}},
		"helper": {"writeJSON(w, http.StatusOK, A{})\nwriteJSON(w, http.StatusOK, A{})", []string{"Unknown:", "Text:"}},
	}

	sources := map[string]string{}
	for name, test := range cases {
		sources[name] = writeHelpers + "func GET(w http.ResponseWriter, r *http.Request) {\n" + test.body + "\n}"
	}

	analyzed := analyzeHandlers(t, sources)

	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			route := analyzed[name]

			assertWarned(t, route, "more than once")

			if got := responseTypes(route); !slices.Equal(got, test.want) {
				t.Fatalf("got %v, want %v", got, test.want)
			}
		})
	}
}

func TestExclusiveWritesStayTyped(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"early return":  "if r.URL.Path == \"/x\" { json.NewEncoder(w).Encode(A{}); return }\njson.NewEncoder(w).Encode(A{})",
		"if else":       "if r.URL.Path == \"/x\" { json.NewEncoder(w).Encode(A{}) } else { json.NewEncoder(w).Encode(A{1}) }",
		"switch":        "switch r.URL.Path {\ncase \"a\": json.NewEncoder(w).Encode(A{})\ndefault: json.NewEncoder(w).Encode(A{})\n}",
		"encode error":  "if err := json.NewEncoder(w).Encode(A{}); err != nil { http.Error(w, \"x\", 500) }",
		"stored error":  "err := json.NewEncoder(w).Encode(A{})\nif err != nil { http.Error(w, \"x\", 500) }",
		"guard helper":  "if !valid(w, r) { return }\nwriteJSON(w, http.StatusOK, A{})",
		"closure":       "fail := func() { json.NewEncoder(w).Encode(A{}) }\nif r.URL.Path == \"\" { fail(); return }\njson.NewEncoder(w).Encode(A{})",
		"return in for": "for range 3 { json.NewEncoder(w).Encode(A{}); return }",
	}

	sources := map[string]string{}
	for name, body := range cases {
		sources[name] = writeHelpers + "func GET(w http.ResponseWriter, r *http.Request) {\n" + body + "\n}"
	}

	for name, route := range analyzeHandlers(t, sources) {
		t.Run(name, func(t *testing.T) {
			if hasWarning(route, "more than once") {
				t.Fatalf("got %+v", route.Warnings)
			}
		})
	}
}
