// Package response finds what a handler writes, grouped by status.
package response

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"sort"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/analyzer/flow"
)

// result collects the responses of one handler and drops exact duplicates.
type result struct {
	fileSet   *token.FileSet
	method    string
	responses []analyzer.Response
	warnings  []analyzer.Warning
	seen      map[string]int
	warned    map[string]bool
	// writes counts every body write, and writeResults marks the variables assigned from one.
	writes       int
	writeResults map[types.Object]bool
	doubled      map[int]bool
}

// Find walks the handler in source order, tracking the status and Content-Type set on the current path.
func Find(fileSet *token.FileSet, method string, handler *flow.Frame) ([]analyzer.Response, []analyzer.Warning) {
	collected := &result{
		fileSet: fileSet, method: method, seen: make(map[string]int), warned: make(map[string]bool),
		writeResults: make(map[types.Object]bool), doubled: make(map[int]bool),
	}

	ast.Walk(&scope{result: collected, frame: handler}, handler.Body)

	collected.replaceDoubled()

	sort.SliceStable(collected.responses, func(left int, right int) bool {
		return effectiveStatus(collected.responses[left]) < effectiveStatus(collected.responses[right])
	})

	return collected.responses, collected.warnings
}

func effectiveStatus(response analyzer.Response) int {
	return effective(response.Status)
}

func effective(status int) int {
	if status == 0 {
		return 200
	}

	return status
}

func (collected *result) add(response analyzer.Response) {
	key := fmt.Sprintf("%d|%d|%s|%v", response.Status, response.Kind, typeString(response.Value.Type), response.Value.Fields)
	if position, duplicate := collected.seen[key]; duplicate {
		collected.responses[position].Value.NonNil = collected.responses[position].Value.NonNil && response.Value.NonNil

		return
	}

	collected.seen[key] = len(collected.responses)
	collected.responses = append(collected.responses, response)
}

func typeString(t types.Type) string {
	if t == nil {
		return ""
	}

	return types.TypeString(t, nil)
}
