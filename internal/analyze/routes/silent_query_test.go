package routes

import (
	"slices"
	"testing"
)

func TestQueryForms(t *testing.T) {
	tests := map[string]struct {
		source string
		keys   []string
		warns  bool
	}{
		"index": {`_ = r.URL.Query()["page"]`, []string{"page"}, false},
		"has":   {`_ = r.URL.Query().Has("page")`, []string{"page"}, false},
		"form":  {`_ = r.Form.Get("page")`, []string{"page"}, false},
		"variable": {`values := r.URL.Query()
	_ = values.Get("a")
	_ = values.Get("b")`, []string{"a", "b"}, false},
		"dynamic key": {`_ = r.URL.Query().Get(r.URL.Path)`, nil, true},
		"passed on":   {`_ = len(r.URL.Query())`, nil, true},
		"raw query":   {`_ = r.URL.RawQuery`, nil, true},
		"variable range": {`values := r.URL.Query()
	for key := range values {
		_ = key
	}`, nil, true},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			route := analyzeHandler(t, "func GET(w http.ResponseWriter, r *http.Request) {\n\t"+test.source+"\n}")

			if got := route.Methods[0].Query; !slices.Equal(got, test.keys) {
				t.Errorf("got keys %v, want %v", got, test.keys)
			}

			if test.warns {
				assertWarned(t, route, "query")
			} else if len(route.Warnings) != 0 {
				t.Errorf("got warnings %+v, want none", route.Warnings)
			}
		})
	}
}

func TestQueryReadInHelperIsFound(t *testing.T) {
	route := analyzeHandler(t, `func page(values map[string][]string) []string { return values["page"] }

func GET(w http.ResponseWriter, r *http.Request) {
	_ = page(r.URL.Query())
}`)

	if got := route.Methods[0].Query; !slices.Equal(got, []string{"page"}) {
		t.Fatalf("got %v, want [page]", got)
	}
}
