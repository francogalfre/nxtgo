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

// successKinds records which kinds of body the 2xx responses use.
type successKinds map[analyzer.Kind]bool

func (collector *Collector) addResponses(endpoint *generators.Endpoint, method analyzer.Method) {
	kinds := successKinds{}
	failures := map[int][]semantics.Type{}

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
		} else if response.Kind != analyzer.KindBinary {
			// The client reads an error body as JSON or text, never as a Blob.
			failures[status] = appendUnique(failures[status], body)
		}
	}

	endpoint.Failures = sortedFailures(failures)
	endpoint.Mode = responseMode(kinds)
	endpoint.MayBeEmpty = kinds[analyzer.KindNone] && len(endpoint.Success) > 0

	// A HEAD response never reaches the client with a body.
	if endpoint.Method == http.MethodHead {
		endpoint.Success, endpoint.MayBeEmpty, endpoint.Mode = nil, false, generators.ModeNone
	}
}

func (collector *Collector) bodyType(response analyzer.Response) semantics.Type {
	switch response.Kind {
	case analyzer.KindJSON:
		return collector.Converter.Value(response.Value)
	case analyzer.KindBinary:
		return blob
	case analyzer.KindText, analyzer.KindNone:
	}

	return text
}

func sortedFailures(byStatus map[int][]semantics.Type) []generators.Failure {
	var failures []generators.Failure

	for status, bodies := range byStatus {
		failures = append(failures, generators.Failure{Status: status, Bodies: bodies})
	}

	sort.Slice(failures, func(left, right int) bool { return failures[left].Status < failures[right].Status })

	return failures
}

func responseMode(kinds successKinds) generators.ResponseMode {
	json, plain, binary := kinds[analyzer.KindJSON], kinds[analyzer.KindText], kinds[analyzer.KindBinary]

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
