package convert

import (
	"go/constant"
	"go/types"
	"sort"

	"github.com/francogalfre/nxtgo/internal/jsonsem"
	"github.com/francogalfre/nxtgo/internal/jsonsem/known"
)

func (converter *Converter) named(named *types.Named, at site) jsonsem.Type {
	object := named.Obj()
	if object.Pkg() == nil {
		return jsonsem.Type{Kind: jsonsem.KindUnknown}
	}

	if fixed, ok := known.Lookup(named); ok {
		return fixed
	}

	if marshaler := known.Marshaler(named); marshaler != "" {
		converter.warn(jsonsem.Warning{
			Message: describe(at) + " is unknown",
			Hint:    object.Name() + " has a custom " + marshaler + "; add it to the known types or annotate the handler",
		})

		return jsonsem.Type{Kind: jsonsem.KindUnknown}
	}

	reference := jsonsem.Type{Kind: jsonsem.KindRef, Name: converter.declarationName(object), Package: object.Pkg().Path()}

	converter.declare(named.Origin())
	converter.reach(jsonsem.Key{Package: reference.Package, Name: reference.Name})

	for argument := range named.TypeArgs().Types() {
		reference.Items = append(reference.Items, converter.convert(argument, at))
	}

	return reference
}

func (converter *Converter) declare(origin *types.Named) {
	object := origin.Obj()
	declaration := &jsonsem.Declaration{Package: object.Pkg().Path(), PackageName: object.Pkg().Name(), Name: converter.declarationName(object)}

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
func constantUnion(named *types.Named) (jsonsem.Type, bool) {
	basic, ok := named.Underlying().(*types.Basic)
	if !ok || basic.Info()&types.IsString == 0 {
		return jsonsem.Type{}, false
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
		return jsonsem.Type{}, false
	}

	sort.Strings(values)

	members := make([]jsonsem.Type, len(values))
	for position, value := range values {
		members[position] = jsonsem.Type{Kind: jsonsem.KindLiteral, Name: value}
	}

	return jsonsem.Type{Kind: jsonsem.KindUnion, Items: members}, true
}
