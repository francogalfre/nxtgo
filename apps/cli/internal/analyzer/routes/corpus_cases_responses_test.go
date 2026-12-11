package routes

import "github.com/francogalfre/nxtgo/internal/analyzer"

var responseCases = map[string][]wantRoute{
	"nonjson": {
		{"api/health", map[string]wantMethod{"GET": {responses: []wantResponse{{kind: analyzer.KindText}}}}, nil},
		{"api/invoice", map[string]wantMethod{"GET": {responses: []wantResponse{{kind: analyzer.KindBinary}}}}, nil},
		{"api/legacy", map[string]wantMethod{"GET": {responses: []wantResponse{{status: 301, kind: analyzer.KindNone}}}}, nil},
	},
	"failures": {{"api/notes/[id]", map[string]wantMethod{"GET": {
		responses: []wantResponse{
			{typeOf: "Note"},
			{status: 401, kind: analyzer.KindText},
			{status: 404, kind: analyzer.KindText},
		},
	}}, nil}},
	"statuses": {{"api/orders", map[string]wantMethod{"POST": {
		body: "newOrder",
		responses: []wantResponse{
			{status: 201, typeOf: "Order"},
			{status: 400, kind: analyzer.KindText},
			{status: 422, typeOf: "[]validationError", nonNil: true},
		},
	}}, nil}},
	"deletes": {{"api/notes/[id]", map[string]wantMethod{"DELETE": {}}, nil}},
	"unmarshal": {{"api/contacts", map[string]wantMethod{"POST": {
		body: "Contact", responses: []wantResponse{{typeOf: "contactCreated"}},
	}}, nil}},
	"unresolvable": {{"api/report", map[string]wantMethod{"GET": {
		query: []string{"kind"}, responses: []wantResponse{{typeOf: ""}},
	}}, []string{
		"app/api/report/route.go GET: response type is unknown | the value passed to Encode has static type any; " +
			"return a concrete type from loadReport instead",
	}}},
}
