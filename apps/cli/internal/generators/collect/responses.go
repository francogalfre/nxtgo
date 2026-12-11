package collect

import (
	"net/http"
	"reflect"
	"sort"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/generators"
	"github.com/francogalfre/nxtgo/internal/semantics"
)

const implicitStatus = 200

// successKinds records which kinds of body the responses of one status use.
type successKinds map[analyzer.Kind]bool

func (collector *Collector) addResponses(endpoint *generators.Endpoint, method analyzer.Method) {
	kinds := successKinds{}
	failures := map[int][]semantics.Type{}
	failureKinds := map[int]successKinds{}

	for _, response := range method.Responses {
		status := response.Status
		if status == 0 {
			status = implicitStatus
		}

		success := status >= 200 && status < 300
		if success {
			kinds[response.Kind] = true
		}

		if response.Kind == analyzer.KindNone {
			continue
		}

		body := collector.bodyType(response)
		if success {
			endpoint.Success = appendUnique(endpoint.Success, body)

			continue
		}

		// The client reads an error body as JSON or text, never as a Blob.
		if response.Kind != analyzer.KindBinary {
			addFailure(failures, failureKinds, status, body, response.Kind)
		}
	}

	endpoint.Failures = sortedFailures(failures, failureKinds)
	endpoint.Mode = responseMode(kinds)
	endpoint.MayBeEmpty = kinds[analyzer.KindNone] && len(endpoint.Success) > 0

	// A HEAD response never reaches the client with a body.
	if endpoint.Method == http.MethodHead {
		endpoint.Success, endpoint.MayBeEmpty, endpoint.Mode = nil, false, generators.ModeNone
	}
}

func addFailure(failures map[int][]semantics.Type, kindsByStatus map[int]successKinds, status int, body semantics.Type, kind analyzer.Kind) {
	failures[status] = appendUnique(failures[status], body)

	if kindsByStatus[status] == nil {
		kindsByStatus[status] = successKinds{}
	}

	kindsByStatus[status][kind] = true
}

func (collector *Collector) bodyType(response analyzer.Response) semantics.Type {
	switch response.Kind {
	case analyzer.KindJSON:
		return collector.Converter.Value(response.Value)
	case analyzer.KindBinary:
		return blob
	case analyzer.KindUnknown:
		return unknownBody
	case analyzer.KindText, analyzer.KindNone:
	}

	return text
}

// sortedFailures lists the error statuses by number, with the body kind their responses share.
func sortedFailures(byStatus map[int][]semantics.Type, kindsByStatus map[int]successKinds) []generators.Failure {
	var failures []generators.Failure

	for status, bodies := range byStatus {
		failures = append(failures, generators.Failure{Status: status, Bodies: bodies, Kind: bodyKindOf(kindsByStatus[status])})
	}

	sort.Slice(failures, func(left, right int) bool { return failures[left].Status < failures[right].Status })

	return failures
}

// bodyKindOf is empty when the responses of a status mix text and JSON.
func bodyKindOf(kinds successKinds) generators.BodyKind {
	switch {
	case len(kinds) != 1:
		return ""
	case kinds[analyzer.KindText]:
		return generators.BodyText
	case kinds[analyzer.KindJSON]:
		return generators.BodyJSON
	}

	return ""
}

func responseMode(kinds successKinds) generators.ResponseMode {
	// An unknown body is read as JSON when it parses, else as text.
	json := kinds[analyzer.KindJSON] || kinds[analyzer.KindUnknown]
	plain := kinds[analyzer.KindText] || kinds[analyzer.KindUnknown]
	binary := kinds[analyzer.KindBinary]

	switch {
	case json && binary:
		return generators.ModeBlobOrJSON
	case json && plain:
		return generators.ModeTextOrJSON
	case json:
		return generators.ModeJSON
	case binary:
		return generators.ModeBlob
	case plain:
		return generators.ModeText
	}

	return generators.ModeNone
}

func appendUnique(types []semantics.Type, added semantics.Type) []semantics.Type {
	for _, existing := range types {
		if reflect.DeepEqual(existing, added) {
			return types
		}
	}

	return append(types, added)
}
