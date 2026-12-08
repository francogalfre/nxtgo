package files

import (
	"reflect"
	"sort"
	"strconv"

	"github.com/francogalfre/nxtgo/internal/analyze"
	"github.com/francogalfre/nxtgo/internal/gen/ts"
	"github.com/francogalfre/nxtgo/internal/jsonsem"
)

const implicitStatus = 200

type statusType struct {
	status int
	types  []jsonsem.Type
}

func (generator *generator) responseExports(method analyze.Method) []ts.Statement {
	groups := generator.groupByStatus(method)
	name := method.Name + "Response"

	switch len(groups) {
	case 0:
		return nil
	case 1:
		return []ts.Statement{exportOf(name, joined(groups[0].types))}
	}

	var exports []ts.Statement

	var names []jsonsem.Type

	for _, group := range groups {
		perStatus := name + strconv.Itoa(group.status)
		exports = append(exports, exportOf(perStatus, joined(group.types)))
		names = append(names, jsonsem.Type{Kind: jsonsem.KindParam, Name: perStatus})
	}

	return append(exports, ts.Statement{Name: name, Alias: jsonsem.Type{Kind: jsonsem.KindUnion, Items: names}})
}

func (generator *generator) groupByStatus(method analyze.Method) []statusType {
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

func addToGroup(groups []statusType, status int, added jsonsem.Type) []statusType {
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

	return append(groups, statusType{status: status, types: []jsonsem.Type{added}})
}

func (generator *generator) responseType(response analyze.Response) (jsonsem.Type, bool) {
	switch response.Kind {
	case analyze.KindJSON:
		return generator.converter.Value(response.Value), true
	case analyze.KindText:
		return jsonsem.Type{Kind: jsonsem.KindString}, true
	case analyze.KindBinary:
		return jsonsem.Type{Kind: jsonsem.KindBlob}, true
	case analyze.KindNone:
		return jsonsem.Type{}, false
	}

	return jsonsem.Type{}, false
}

func joined(members []jsonsem.Type) jsonsem.Type {
	if len(members) == 1 {
		return members[0]
	}

	return jsonsem.Type{Kind: jsonsem.KindUnion, Items: members}
}
