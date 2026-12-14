package routes

import (
	"slices"
	"testing"
)

const mutationHeader = `type Item struct{ ID int }

type box struct{ m map[string]any }

func add(m map[string]any) { m["a"] = "x" }

func reset(p *[]Item) { *p = nil }

func send(w http.ResponseWriter, v any) { json.NewEncoder(w).Encode(v) }

func sendChanged(w http.ResponseWriter, v map[string]any) {
	v["a"] = "x"
	json.NewEncoder(w).Encode(v)
}

`

func handler(body string) string {
	return mutationHeader + "func GET(w http.ResponseWriter, r *http.Request) {\n" + body + "\n}"
}

func TestMutatedMapResponseIsUnknown(t *testing.T) {
	t.Parallel()

	const literal = "res := map[string]any{\"a\": 1, \"user\": map[string]any{\"id\": 1}}\n"

	cases := map[string]string{
		"written key":      `if r.URL.Path == "/x" { res["a"] = "lots" }`,
		"new key":          `res["extra"] = "x"`,
		"helper":           `add(res)`,
		"alias":            "m2 := res\nm2[\"a\"] = false",
		"struct wrapper":   "b := box{res}\nb.m[\"a\"] = false",
		"closure":          `func() { res["a"] = []string{} }()`,
		"pointer":          "p := &res\n(*p)[\"later\"] = true",
		"nested":           `res["user"].(map[string]any)["id"] = "abc"`,
		"nested variable":  "u := res[\"user\"].(map[string]any)\nu[\"id\"] = \"abc\"",
		"delete":           `delete(res, "a")`,
		"clear":            `clear(res)`,
		"compound":         "res[\"a\"] = 1\nres[\"a\"] = \"b\"",
		"range":            `for _, v := range res { if m, ok := v.(map[string]any); ok { m["id"] = "x" } }`,
		"stored":           "all := []any{res}\nall[0].(map[string]any)[\"a\"] = \"x\"",
		"function value":   "change := add\nchange(res)",
		"address unknown":  `json.Unmarshal([]byte("{}"), &res)`,
		"sent to helper":   "sendChanged(w, res)\nreturn",
		"element of outer": "outer := map[string]any{\"in\": res}\nouter[\"in\"].(map[string]any)[\"a\"] = \"x\"",
	}

	sources := map[string]string{}
	for name, mutation := range cases {
		sources[name] = handler(literal + mutation + "\njson.NewEncoder(w).Encode(res)")
	}

	for name, route := range analyzeHandlers(t, sources) {
		t.Run(name, func(t *testing.T) {
			assertWarned(t, route, "may be changed")

			for _, response := range route.Methods[0].Responses {
				if response.Value.Fields != nil {
					t.Fatalf("got typed fields %+v", response.Value.Fields)
				}
			}
		})
	}
}

func TestMutatedMapFieldAndArgumentAreUnknown(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"field variable": "in := map[string]any{\"a\": 1}\nres := map[string]any{\"in\": in}\nin[\"a\"] = \"x\"\n" +
			"json.NewEncoder(w).Encode(res)",
		"literal argument": `sendChanged(w, map[string]any{"a": 1})`,
		"empty literal":    "res := map[string]any{}\nres[\"a\"] = 1\njson.NewEncoder(w).Encode(res)",
	}

	sources := map[string]string{}
	for name, body := range cases {
		sources[name] = handler(body)
	}

	for name, route := range analyzeHandlers(t, sources) {
		t.Run(name, func(t *testing.T) {
			assertWarned(t, route, "may be changed")
		})
	}
}

func TestReadOnlyMapStaysTyped(t *testing.T) {
	t.Parallel()

	const literal = "res := map[string]any{\"a\": 1, \"user\": map[string]any{\"id\": 1}}\n"

	cases := map[string]string{
		"direct":   `json.NewEncoder(w).Encode(map[string]any{"a": 1})`,
		"variable": literal + `json.NewEncoder(w).Encode(res)`,
		"address":  literal + `json.NewEncoder(w).Encode(&res)`,
		"helper":   literal + `send(w, res)`,
		"marshal":  literal + "data, _ := json.Marshal(res)\nw.Write(data)",
		"reads": literal + "if len(res) > 0 && res[\"a\"] != nil { _, ok := res[\"a\"].(int); _ = ok }\n" +
			"for key := range res { _ = key }\njson.NewEncoder(w).Encode(res)",
		"alias read": literal + "m2 := res\njson.NewEncoder(w).Encode(m2)",
		"wrapped":    literal + `json.NewEncoder(w).Encode(box{res})`,
	}

	sources := map[string]string{}
	for name, body := range cases {
		sources[name] = handler(body)
	}

	for name, route := range analyzeHandlers(t, sources) {
		t.Run(name, func(t *testing.T) {
			if len(route.Warnings) != 0 || len(route.Methods[0].Responses) != 1 {
				t.Fatalf("got %+v %v", route.Warnings, responseTypes(route))
			}

			value := route.Methods[0].Responses[0].Value
			if value.Type == nil || (name != "wrapped" && value.Fields == nil) {
				t.Fatalf("got %+v, want a typed value", value)
			}
		})
	}
}

func TestSliceNilability(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		body   string
		nonNil bool
	}{
		"reset by pointer":    {"items := []Item{}\nreset(&items)\njson.NewEncoder(w).Encode(items)", false},
		"reset through alias": {"items := []Item{}\np := &items\nreset(p)\njson.NewEncoder(w).Encode(items)", false},
		"external pointer":    {"items := []Item{}\njson.Unmarshal(nil, &items)\njson.NewEncoder(w).Encode(items)", false},
		"encoded by pointer":  {"items := []Item{}\njson.NewEncoder(w).Encode(&items)", true},
		"element written":     {"items := []Item{{}}\nitems[0].ID = 2\njson.NewEncoder(w).Encode(items)", true},
		"passed by value":     {"items := []Item{}\nsend(w, items)", true},
	}

	sources := map[string]string{}
	for name, test := range cases {
		sources[name] = handler(test.body)
	}

	analyzed := analyzeHandlers(t, sources)

	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			route := analyzed[name]

			if got := responseTypes(route); !slices.Equal(got, []string{"JSON:[]Item"}) {
				t.Fatalf("got %v", got)
			}

			if got := route.Methods[0].Responses[0].Value.NonNil; got != test.nonNil {
				t.Fatalf("got NonNil %v, want %v", got, test.nonNil)
			}
		})
	}
}
