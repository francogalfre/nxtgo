package convert

import (
	"go/constant"
	"go/types"
	"slices"
	"sort"

	"github.com/francogalfre/nxtgo/internal/semantics"
	"github.com/francogalfre/nxtgo/internal/semantics/known"
)

func (converter *Converter) named(named *types.Named, at site) semantics.Type {
	object := named.Obj()
	if object.Pkg() == nil {
		return converter.interfaceType(named, at)
	}

	if fixed, ok := known.Lookup(named); ok {
		return fixed
	}

	if marshaler := known.Marshaler(named); marshaler != "" {
		return converter.marshalerType(object.Name(), marshaler, at)
	}

	if _, isInterface := named.Underlying().(*types.Interface); isInterface {
		return converter.interfaceType(named, at)
	}

	reference := semantics.Type{Kind: semantics.KindRef, Name: converter.declarationName(object), Package: object.Pkg().Path()}
	key := semantics.Key{Package: reference.Package, Name: reference.Name}

	converter.declare(named.Origin())
	converter.noteZeroValue(key, at)
	converter.reach(key)

	for argument := range named.TypeArgs().Types() {
		reference.Items = append(reference.Items, converter.convert(argument, site{owner: at.owner, field: at.field, pos: at.pos}))
	}

	return reference
}

func (converter *Converter) declare(origin *types.Named) {
	object := origin.Obj()
	declaration := &semantics.Declaration{Package: object.Pkg().Path(), PackageName: object.Pkg().Name(), Name: converter.declarationName(object)}

	if _, done := converter.declarations[declaration.Key()]; done {
		return
	}

	converter.declarations[declaration.Key()] = declaration

	outer := converter.log
	inner := converter.logs[declaration.Key()]
	converter.log = &inner

	defer func() {
		converter.logs[declaration.Key()] = inner
		converter.log = outer
	}()

	for parameter := range origin.TypeParams().TypeParams() {
		declaration.Params = append(declaration.Params, parameter.Obj().Name())
	}

	at := site{owner: object.Name()}

	if structure, ok := origin.Underlying().(*types.Struct); ok {
		declaration.IsStruct = true
		declaration.Fields = converter.structFields(structure, object.Name())

		return
	}

	if values, ok := constantValues(origin); ok {
		converter.enumMembers[declaration.Key()] = values

		return
	}

	declaration.Alias = converter.convert(origin.Underlying(), at)
}

// constantValues lists the sorted values of a string type with constants.
func constantValues(named *types.Named) ([]string, bool) {
	basic, ok := named.Underlying().(*types.Basic)
	if !ok || basic.Info()&types.IsString == 0 {
		return nil, false
	}

	scope := named.Obj().Pkg().Scope()
	seen := map[string]bool{}

	var values []string

	for _, name := range scope.Names() {
		constantObject, isConstant := scope.Lookup(name).(*types.Const)
		if !isConstant || !types.Identical(constantObject.Type(), named) {
			continue
		}

		value := constant.StringVal(constantObject.Val())
		if !seen[value] {
			seen[value] = true
			values = append(values, value)
		}
	}

	if len(values) == 0 {
		return nil, false
	}

	sort.Strings(values)

	return values, true
}

// enumUnion is the literal union of an enum; the empty string is a member only when a serialized field can hold the zero value.
func enumUnion(values []string, zeroValue bool) semantics.Type {
	if zeroValue && !slices.Contains(values, "") {
		values = append([]string{""}, values...)
	}

	members := make([]semantics.Type, len(values))
	for position, value := range values {
		members[position] = semantics.Type{Kind: semantics.KindLiteral, Name: value}
	}

	return semantics.Type{Kind: semantics.KindUnion, Items: members}
}

// noteZeroValue records that a serialized use can hold the zero value of an enum. Omitted fields do not count.
func (converter *Converter) noteZeroValue(key semantics.Key, at site) {
	if _, isEnum := converter.enumMembers[key]; isEnum && !at.omitted {
		converter.zeroValues[key] = true
	}
}
