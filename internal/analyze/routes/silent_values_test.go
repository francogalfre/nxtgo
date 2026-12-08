package routes

import (
	"slices"
	"testing"
)

const valueTypes = "type A struct{ ID int }\n\ntype B struct{ Name string }\n\n"

func TestReassignedVariableIsUnknown(t *testing.T) {
	route := analyzeHandler(t, valueTypes+`func GET(w http.ResponseWriter, r *http.Request) {
	var v any = A{}
	if r.URL.Path == "/b" {
		v = B{}
	}
	json.NewEncoder(w).Encode(v)
}`)

	if got := responseTypes(route); !slices.Equal(got, []string{"JSON:"}) {
		t.Fatalf("got %v, want one unknown JSON response", got)
	}

	assertWarned(t, route, "response type is unknown")
}

func TestUninitializedInterfaceVariableIsUnknown(t *testing.T) {
	route := analyzeHandler(t, valueTypes+`func GET(w http.ResponseWriter, r *http.Request) {
	var v any
	if r.URL.Path == "/a" {
		v = A{}
	}
	json.NewEncoder(w).Encode(v)
}`)

	if got := responseTypes(route); !slices.Equal(got, []string{"JSON:"}) {
		t.Fatalf("got %v, want one unknown JSON response", got)
	}

	assertWarned(t, route, "response type is unknown")
}

func TestAddressTakenInterfaceVariableIsUnknown(t *testing.T) {
	route := analyzeHandler(t, valueTypes+`func GET(w http.ResponseWriter, r *http.Request) {
	var v any = A{}
	json.NewDecoder(r.Body).Decode(&v)
	json.NewEncoder(w).Encode(v)
}`)

	if got := responseTypes(route); !slices.Equal(got, []string{"JSON:"}) {
		t.Fatalf("got %v, want one unknown JSON response", got)
	}
}

func TestReassignedHelperParameterIsUnknown(t *testing.T) {
	route := analyzeHandler(t, valueTypes+`func send(w http.ResponseWriter, v any) {
	v = B{}
	json.NewEncoder(w).Encode(v)
}

func GET(w http.ResponseWriter, r *http.Request) {
	send(w, A{})
}`)

	if got := responseTypes(route); slices.Contains(got, "JSON:A") {
		t.Fatalf("got %v, the reassigned parameter must not resolve to A", got)
	}
}

func TestVariadicHelperParameterIsNotBound(t *testing.T) {
	route := analyzeHandler(t, valueTypes+`func send(w http.ResponseWriter, items ...A) {
	json.NewEncoder(w).Encode(items)
}

func GET(w http.ResponseWriter, r *http.Request) {
	send(w, A{})
}`)

	if got := responseTypes(route); !slices.Equal(got, []string{"JSON:[]A"}) {
		t.Fatalf("got %v, want JSON:[]A", got)
	}
}
