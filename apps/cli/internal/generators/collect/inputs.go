package collect

import (
	"slices"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/discovery"
	"github.com/francogalfre/nxtgo/internal/generators"
	"github.com/francogalfre/nxtgo/internal/semantics"
)

var (
	text         = semantics.Type{Kind: semantics.KindString}
	blob         = semantics.Type{Kind: semantics.KindBlob}
	unknownBody  = semantics.Type{Kind: semantics.KindUnknown}
	repeatedText = oneOrMany(text)
	repeatedBlob = oneOrMany(blob)
)

func oneOrMany(item semantics.Type) semantics.Type {
	return semantics.Type{Kind: semantics.KindUnion, Items: []semantics.Type{
		item, {Kind: semantics.KindArray, Items: []semantics.Type{item}},
	}}
}

func (collector *Collector) addInputs(endpoint *generators.Endpoint, method analyzer.Method) {
	endpoint.Query = queryType(method.Query, method.RepeatedQuery)

	if method.Body != nil {
		body := collector.Converter.Value(*method.Body)
		endpoint.Body = &body
	}

	if method.Form != nil {
		endpoint.Form = formType(method.Form.Fields)
		endpoint.Multipart = method.Form.Multipart
	}
}

func paramsType(params []discovery.Param) *semantics.Type {
	if len(params) == 0 {
		return nil
	}

	fields := make([]semantics.Field, len(params))

	for position, param := range params {
		fields[position] = semantics.Field{Name: param.Name, Type: text, Optional: param.Kind == discovery.ParamOptionalCatchAll}

		if param.Kind != discovery.ParamSingle {
			fields[position].Type = semantics.Type{Kind: semantics.KindArray, Items: []semantics.Type{text}}
		}
	}

	return &semantics.Type{Kind: semantics.KindObject, Fields: fields}
}

func queryType(keys, repeated []string) *semantics.Type {
	if len(keys) == 0 {
		return nil
	}

	fields := make([]semantics.Field, len(keys))

	for position, key := range keys {
		fields[position] = semantics.Field{Name: key, Optional: true, Type: text}

		if slices.Contains(repeated, key) {
			fields[position].Type = repeatedText
		}
	}

	return &semantics.Type{Kind: semantics.KindObject, Fields: fields}
}

// formType accepts any field when the handler needs a form but names none.
func formType(formFields []analyzer.FormField) *semantics.Type {
	if len(formFields) == 0 {
		anyValue := semantics.Type{Kind: semantics.KindUnion, Items: []semantics.Type{text, blob}}

		return &semantics.Type{Kind: semantics.KindRecord, Items: []semantics.Type{anyValue}}
	}

	fields := make([]semantics.Field, len(formFields))

	for position, field := range formFields {
		fields[position] = semantics.Field{Name: field.Name, Optional: true, Type: text}

		switch {
		case field.File && field.Repeated:
			fields[position].Type = repeatedBlob
		case field.File:
			fields[position].Type = blob
		case field.Repeated:
			fields[position].Type = repeatedText
		}
	}

	return &semantics.Type{Kind: semantics.KindObject, Fields: fields}
}
