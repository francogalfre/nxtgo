package routes

import (
	"slices"
	"testing"
)

func TestGenericHelperSubstitutesNamedGenerics(t *testing.T) {
	route := analyzeHandler(t, valueTypes+`type Page[T any] struct{ Items []T }

func send[T any](w http.ResponseWriter, items []T) {
	page := Page[T]{Items: items}
	json.NewEncoder(w).Encode(page)
}

func GET(w http.ResponseWriter, r *http.Request) {
	send(w, []A{})
}`)

	if got := responseTypes(route); !slices.Equal(got, []string{"JSON:Page[example.com/silent/app/api/item.A]"}) &&
		!slices.Equal(got, []string{"JSON:Page[A]"}) {
		t.Fatalf("got %v, want Page[A]", got)
	}
}

func TestUnboundTypeParameterIsUnknown(t *testing.T) {
	route := analyzeHandler(t, valueTypes+`type Page[T any] struct{ Items []T }

func (p Page[T]) send(w http.ResponseWriter) {
	json.NewEncoder(w).Encode(p.Items)
}

func GET(w http.ResponseWriter, r *http.Request) {
	Page[A]{}.send(w)
}`)

	if got := responseTypes(route); !slices.Equal(got, []string{"JSON:"}) {
		t.Fatalf("got %v, want one unknown JSON response", got)
	}

	assertWarned(t, route, "response type is unknown")
}
