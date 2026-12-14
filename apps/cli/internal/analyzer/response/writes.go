package response

import (
	"go/ast"
	"slices"

	"github.com/francogalfre/nxtgo/internal/analyzer"
)

// write is one body already sent on the current path.
type write struct {
	status int
	json   bool
	// opaque is a write nxtgo cannot read, so whatever follows it on the path is unknown too.
	opaque bool
}

// noteWrite records a body write; a second one on the same path spoils the status if either is JSON.
func (current *scope) noteWrite(added write, sink ast.Node) {
	current.writes++

	for _, previous := range current.written {
		if previous.opaque {
			current.doubled[added.status] = true

			continue
		}

		if previous.json || added.json {
			current.doubled[previous.status] = true
			current.warnAt(sink, "the response body is written more than once on the same path",
				"return after writing the response, or collect the values and encode them once")
		}
	}

	current.written = union(current.written, []write{added})
}

func union(left []write, right []write) []write {
	merged := slices.Clip(left)

	for _, added := range right {
		if !slices.Contains(merged, added) {
			merged = append(merged, added)
		}
	}

	return merged
}

// replaceDoubled turns every body of a status written twice, or out of sight, into one unknown body.
func (collected *result) replaceDoubled() {
	if collected.deferredWrite {
		collected.doubled[implicitStatus] = true

		for _, response := range collected.responses {
			collected.doubled[effectiveStatus(response)] = true
		}
	}

	collected.responses = slices.DeleteFunc(collected.responses, func(response analyzer.Response) bool {
		return response.Kind != analyzer.KindNone && collected.doubled[effectiveStatus(response)]
	})

	for status := range collected.doubled {
		collected.responses = append(collected.responses, analyzer.Response{Status: status, Kind: analyzer.KindUnknown})
	}
}
