package routes

import "testing"

const inputType = "type Input struct{ Name string }\n\n"

func TestBodyDecodedInHelperIsFound(t *testing.T) {
	route := analyzeHandler(t, inputType+`func decode(reader *http.Request, target any) error {
	return json.NewDecoder(reader.Body).Decode(target)
}

func POST(w http.ResponseWriter, r *http.Request) {
	var input Input
	decode(r, &input)
}`)

	if got := typeName(route.Methods[0].Body.Type); got != "Input" {
		t.Fatalf("got body %q, want Input", got)
	}
}

func TestBodyPassedAsReaderIsFound(t *testing.T) {
	route := analyzeHandler(t, inputType+`func decode(body io.Reader, target any) error {
	return json.NewDecoder(body).Decode(target)
}

func POST(w http.ResponseWriter, r *http.Request) {
	var input Input
	decode(r.Body, &input)
}`)

	if route.Methods[0].Body == nil || typeName(route.Methods[0].Body.Type) != "Input" {
		t.Fatalf("got body %+v, want Input", route.Methods[0].Body)
	}
}

func TestBodyReadByUnfollowedCodeWarns(t *testing.T) {
	route := analyzeHandler(t, inputType+`func POST(w http.ResponseWriter, r *http.Request) {
	data, _ := io.ReadAll(r.Body)
	_ = data
}`)

	if body := route.Methods[0].Body; body == nil || body.Type != nil {
		t.Fatalf("got body %+v, want an unknown one", body)
	}

	assertWarned(t, route, "request body")
}

func TestBodyDecodedFromDecoderVariableIsFound(t *testing.T) {
	route := analyzeHandler(t, inputType+`func POST(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var input Input
	decoder.Decode(&input)
}`)

	if route.Methods[0].Body == nil || len(route.Warnings) != 0 {
		t.Fatalf("got body %+v warnings %+v, want Input and no warning", route.Methods[0].Body, route.Warnings)
	}
}
