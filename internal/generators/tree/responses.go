package tree

import (
	"reflect"
	"sort"
	"strconv"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/generators/typescript"
	"github.com/francogalfre/nxtgo/internal/semantics"
)

const implicitStatus = 200

type statusType struct {
	status int
	types  []semantics.Type
}

func (generator *generator) responseExports(method analyzer.Method) []typescript.Statement {
	groups := generator.groupByStatus(method)
	name := method.Name + "Response"

	switch len(groups) {
	case 0:
		return nil
	case 1:
		return []typescript.Statement{exportOf(name, joined(groups[0].types))}
	}

	var exports []typescript.Statement

	var names []semantics.Type

	for _, group := range groups {
		perStatus := name + strconv.Itoa(group.status)
		exports = append(exports, exportOf(perStatus, joined(group.types)))
		names = append(names, semantics.Type{Kind: semantics.KindParam, Name: perStatus})
	}

	return append(exports, typescript.Statement{Name: name, Alias: semantics.Type{Kind: semantics.KindUnion, Items: names}})
}

func (generator *generator) groupByStatus(method analyzer.Method) []statusType {
	var groups []statusType

	for _, response := range method.Responses {
		responseType, typed := generator.responseType(response)
		if !typed {
			continue
		}

		status := response.Status
		if status == 0 {
			status = implicitStatus
		}

		groups = addToGroup(groups, status, responseType)
	}

	sort.Slice(groups, func(left, right int) bool { return groups[left].status < groups[right].status })

	return groups
}

func addToGroup(groups []statusType, status int, added semantics.Type) []statusType {
	for position := range groups {
		if groups[position].status != status {
			continue
		}

		for _, existing := range groups[position].types {
			if reflect.DeepEqual(existing, added) {
				return groups
			}
		}

		groups[position].types = append(groups[position].types, added)

		return groups
	}

	return append(groups, statusType{status: status, types: []semantics.Type{added}})
}

func (generator *generator) responseType(response analyzer.Response) (semantics.Type, bool) {
	switch response.Kind {
	case analyzer.KindJSON:
		return generator.converter.Value(response.Value), true
	case analyzer.KindText:
		return semantics.Type{Kind: semantics.KindString}, true
	case analyzer.KindBinary:
		return semantics.Type{Kind: semantics.KindBlob}, true
	case analyzer.KindNone:
		return semantics.Type{}, false
	}

	return semantics.Type{}, false
}

func joined(members []semantics.Type) semantics.Type {
	if len(members) == 1 {
		return members[0]
	}

	return semantics.Type{Kind: semantics.KindUnion, Items: members}
}
