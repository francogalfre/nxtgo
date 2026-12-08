package routes

import "github.com/francogalfre/nxtgo/internal/analyze"

var responseCases = map[string][]wantRoute{
	"nonjson": {
		{"api/health", map[string]wantMethod{"GET": {responses: []wantResponse{{kind: analyze.KindText}}}}, nil},
		{"api/invoice", map[string]wantMethod{"GET": {responses: []wantResponse{{kind: analyze.KindBinary}}}}, nil},
		{"api/legacy", map[string]wantMethod{"GET": {responses: []wantResponse{{status: 301, kind: analyze.KindNone}}}}, nil},
	},
	"statuses": {{"api/orders", map[string]wantMethod{"POST": {
		body: "newOrder",
		responses: []wantResponse{
			{status: 201, typeOf: "Order"},
			{status: 400, kind: analyze.KindText},
			{status: 422, typeOf: "[]validationError", nonNil: true},
		},
	}}, nil}},
	"unmarshal": {{"api/contacts", map[string]wantMethod{"POST": {
		body: "Contact", responses: []wantResponse{{typeOf: "contactCreated"}},
	}}, nil}},
	"unresolvable": {{"api/report", map[string]wantMethod{"GET": {
		query: []string{"kind"}, responses: []wantResponse{{typeOf: ""}},
	}}, []string{
		"app/api/report/route.go GET: response type is unknown | the value passed to Encode has static type any; " +
			"return a concrete type from loadReport or annotate the handler",
	}}},
}
