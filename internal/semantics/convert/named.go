package convert

import (
	"go/constant"
	"go/types"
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

	converter.declare(named.Origin())
	converter.reach(semantics.Key{Package: reference.Package, Name: reference.Name})

	for argument := range named.TypeArgs().Types() {
		reference.Items = append(reference.Items, converter.convert(argument, at))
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

	if union, ok := constantUnion(origin); ok {
		declaration.Alias = union

		return
	}

	declaration.Alias = converter.convert(origin.Underlying(), at)
}

// constantUnion turns a string type with constants into the sorted union of their values.
func constantUnion(named *types.Named) (semantics.Type, bool) {
	basic, ok := named.Underlying().(*types.Basic)
	if !ok || basic.Info()&types.IsString == 0 {
		return semantics.Type{}, false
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
		return semantics.Type{}, false
	}

	// A field the handler never sets holds the zero value, which must be a member too.
	if !seen[""] {
		values = append(values, "")
	}

	sort.Strings(values)

	members := make([]semantics.Type, len(values))
	for position, value := range values {
		members[position] = semantics.Type{Kind: semantics.KindLiteral, Name: value}
	}

	return semantics.Type{Kind: semantics.KindUnion, Items: members}, true
}
