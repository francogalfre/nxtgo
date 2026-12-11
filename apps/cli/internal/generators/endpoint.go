package generators

import "github.com/francogalfre/nxtgo/internal/semantics"

// ResponseMode says how the client reads a successful response that is not plain JSON.
type ResponseMode string

const (
	ModeJSON       ResponseMode = ""
	ModeText       ResponseMode = "text"
	ModeBlob       ResponseMode = "blob"
	ModeNone       ResponseMode = "none"
	ModeTextOrJSON ResponseMode = "text|json"
	ModeBlobOrJSON ResponseMode = "blob|json"
)

// Endpoint is one method of one route.
type Endpoint struct {
	Method string
	// Path is the URL path, with dynamic segments in brackets.
	Path string
	// Params, Query, Body and Form are nil when the endpoint has none.
	Params *semantics.Type
	Query  *semantics.Type
	Body   *semantics.Type
	Form   *semantics.Type
	// Success holds the bodies of the 2xx responses; MayBeEmpty means one 2xx response has no body.
	Success    []semantics.Type
	MayBeEmpty bool
	// Failures is sorted by status and lists every non-2xx status with a body, text included.
	Failures  []Failure
	Mode      ResponseMode
	Multipart bool
}

// BodyKind says how the client reads an error body: a text body stays a string, a JSON body is parsed.
type BodyKind string

const (
	BodyJSON BodyKind = "json"
	BodyText BodyKind = "text"
)

// Failure is the bodies a non-2xx status can answer with.
type Failure struct {
	Status int
	Bodies []semantics.Type
	// Kind is empty when the status answers with both text and JSON, so the client cannot tell them apart.
	Kind BodyKind
}

// Key is how the endpoint is named in Routes, such as "GET /users/[id]".
func (endpoint Endpoint) Key() string {
	return endpoint.Method + " " + endpoint.Path
}

// Input is one thing a request carries; Part is Params, Query, Body or Form.
type Input struct {
	Part string
	Type *semantics.Type
}

// Inputs lists what the request carries, in the order Routes writes it.
func (endpoint *Endpoint) Inputs() []Input {
	all := []Input{
		{Part: "Params", Type: endpoint.Params},
		{Part: "Query", Type: endpoint.Query},
		{Part: "Body", Type: endpoint.Body},
		{Part: "Form", Type: endpoint.Form},
	}

	var present []Input

	for _, input := range all {
		if input.Type != nil {
			present = append(present, input)
		}
	}

	return present
}

// Types points at every type of the endpoint, so a caller can read or rewrite them.
func (endpoint *Endpoint) Types() []*semantics.Type {
	var found []*semantics.Type

	for _, input := range endpoint.Inputs() {
		found = append(found, input.Type)
	}

	for position := range endpoint.Success {
		found = append(found, &endpoint.Success[position])
	}

	for _, failure := range endpoint.Failures {
		for position := range failure.Bodies {
			found = append(found, &failure.Bodies[position])
		}
	}

	return found
}
