package routes

import (
	"slices"
	"testing"
)

func TestStatusSetInBranchIsUnknownAfterwards(t *testing.T) {
	route := analyzeHandler(t, `func GET(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/x" {
		w.WriteHeader(http.StatusNotFound)
	}
	json.NewEncoder(w).Encode(map[string]int{"a": 1})
}`)

	assertWarned(t, route, "status")
}

func TestStatusSetInBranchWithReturnDoesNotLeak(t *testing.T) {
	route := analyzeHandler(t, `func GET(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/x" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(map[string]int{"a": 1})
}`)

	if len(route.Warnings) != 0 || route.Methods[0].Responses[0].Status != 0 {
		t.Fatalf("got %+v %+v, want a clean 200", route.Warnings, route.Methods[0].Responses)
	}
}

func TestVariableStatusFollowsItsConstant(t *testing.T) {
	route := analyzeHandler(t, `func GET(w http.ResponseWriter, r *http.Request) {
	status := http.StatusCreated
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]int{"a": 1})
}`)

	if got := route.Methods[0].Responses[0].Status; got != 201 {
		t.Fatalf("got status %d, want 201 (warnings %+v)", got, route.Warnings)
	}
}

func TestNonConstantStatusWarns(t *testing.T) {
	route := analyzeHandler(t, `func GET(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(len(r.URL.Path))
	json.NewEncoder(w).Encode(map[string]int{"a": 1})
}`)

	assertWarned(t, route, "status")
}

func TestNonConstantErrorStatusWarns(t *testing.T) {
	route := analyzeHandler(t, `func GET(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "bad", len(r.URL.Path))
}`)

	assertWarned(t, route, "status")
}

func TestHelperThatSetsStatusMakesLaterStatusUnknown(t *testing.T) {
	route := analyzeHandler(t, `func created(w http.ResponseWriter) { w.WriteHeader(http.StatusCreated) }

func GET(w http.ResponseWriter, r *http.Request) {
	created(w)
	json.NewEncoder(w).Encode(map[string]int{"a": 1})
}`)

	if got := responseTypes(route); !slices.Equal(got, []string{"JSON:map[string]int"}) {
		t.Fatalf("got %v", got)
	}

	assertWarned(t, route, "status")
}

func TestDuplicateResponsesKeepNullability(t *testing.T) {
	route := analyzeHandler(t, `type Item struct{ ID int }

func GET(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/a" {
		json.NewEncoder(w).Encode([]Item{})
		return
	}
	var items []Item
	json.NewEncoder(w).Encode(items)
}`)

	responses := route.Methods[0].Responses
	if len(responses) != 1 || responses[0].Value.NonNil {
		t.Fatalf("got %+v, want one response that may be null", responses)
	}
}
