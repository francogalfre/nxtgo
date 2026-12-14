package checks

import (
	"reflect"
	"testing"

	"github.com/francogalfre/nxtgo/internal/generators/zod"
	"github.com/francogalfre/nxtgo/internal/semantics"
)

var (
	text    = semantics.Type{Kind: semantics.KindString}
	number  = semantics.Type{Kind: semantics.KindNumber}
	boolean = semantics.Type{Kind: semantics.KindBoolean}
	list    = semantics.Type{Kind: semantics.KindArray, Items: []semantics.Type{text}}
	object  = semantics.Type{Kind: semantics.KindRef, Name: "Address"}
)

func tagged(tag string) semantics.Field {
	return semantics.Field{Validate: tag}
}

func TestParseMapsEachTagPerType(t *testing.T) {
	tests := []struct {
		name        string
		tag         string
		core        semantics.Type
		version     zod.Version
		base        string
		calls       []string
		unsupported []string
	}{
		{"string length", "min=2,max=8", text, zod.Version4, "", []string{".min(2)", ".max(8)"}, nil},
		{"string len", "len=3", text, zod.Version4, "", []string{".length(3)"}, nil},
		{"string gte and lte are lengths", "gte=2,lte=8", text, zod.Version4, "", []string{".min(2)", ".max(8)"}, nil},
		{"number value", "min=0.5,max=10", number, zod.Version4, "", []string{".min(0.5)", ".max(10)"}, nil},
		{"number gte and lte", "gte=1,lte=99", number, zod.Version4, "", []string{".min(1)", ".max(99)"}, nil},
		{"slice items", "min=1,max=5", list, zod.Version4, "", []string{".min(1)", ".max(5)"}, nil},
		{"email in zod 4", "email", text, zod.Version4, "z.email()", nil, nil},
		{"email in zod 3", "email", text, zod.Version3, "", []string{".email()"}, nil},
		{"url in zod 4", "url", text, zod.Version4, "z.url()", nil, nil},
		{"uuid in zod 4", "uuid", text, zod.Version4, "z.uuid()", nil, nil},
		{"uuid in zod 3", "uuid", text, zod.Version3, "", []string{".uuid()"}, nil},
		{"oneof strings", "oneof=a b c", text, zod.Version4, `z.enum(["a", "b", "c"])`, nil, nil},
		{"oneof quoted value", "oneof='in transit' done", text, zod.Version4, `z.enum(["in transit", "done"])`, nil, nil},
		{"oneof numbers", "oneof=1 2", number, zod.Version4, "z.union([z.literal(1), z.literal(2)])", nil, nil},
		{"required string", "required", text, zod.Version4, "", []string{".min(1)"}, nil},
		{"required string with min", "required,min=3", text, zod.Version4, "", []string{".min(3)"}, nil},
		{"required number", "required", number, zod.Version4, "", []string{".refine((value) => value !== 0)"}, nil},
		{"required number with min above zero", "required,gte=1", number, zod.Version4, "", []string{".min(1)"}, nil},
		{"required bool", "required", boolean, zod.Version4, "", []string{".refine((value) => value)"}, nil},
		{"required struct", "required", object, zod.Version4, "", nil, nil},
		{"unsupported tag", "eqfield=Other", text, zod.Version4, "", nil, []string{"eqfield=Other"}},
		{"alternatives", "email|url", text, zod.Version4, "", nil, []string{"email|url"}},
		{"email on a number", "email", number, zod.Version4, "", nil, []string{"email"}},
		{"min on a bool", "min=1", boolean, zod.Version4, "", nil, []string{"min=1"}},
		{"bad parameter", "min=abc", text, zod.Version4, "", nil, []string{"min=abc"}},
		{"after dive nothing applies", "dive,min=1", list, zod.Version4, "", nil, []string{"dive", "min=1"}},
		{"two formats in zod 4", "email,url", text, zod.Version4, "z.email()", nil, []string{"url"}},
		{"dash skips validation", "-", text, zod.Version4, "", nil, nil},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			plan := Parse(tagged(test.tag), test.core, test.version)

			if plan.Base != test.base || !reflect.DeepEqual(plan.Calls, test.calls) || !reflect.DeepEqual(plan.Unsupported, test.unsupported) {
				t.Errorf("got base %q calls %q unsupported %q, want base %q calls %q unsupported %q",
					plan.Base, plan.Calls, plan.Unsupported, test.base, test.calls, test.unsupported)
			}
		})
	}
}

func TestParseRequiredAndOmitempty(t *testing.T) {
	if plan := Parse(tagged("required,min=1"), list, zod.Version4); !plan.Required || plan.Omitempty {
		t.Errorf("required plan = %+v", plan)
	}

	if plan := Parse(tagged("omitempty,email"), text, zod.Version4); plan.Required || !plan.Omitempty {
		t.Errorf("omitempty plan = %+v", plan)
	}

	if plan := Parse(tagged("required,omitempty"), text, zod.Version4); plan.Required || !plan.Omitempty || len(plan.Calls) != 0 {
		t.Errorf("both plan = %+v", plan)
	}
}

func TestParseRejectsNil(t *testing.T) {
	tests := []struct {
		name string
		tag  string
		core semantics.Type
		want bool
	}{
		{"slice min one", "min=1", list, true},
		{"slice len three", "len=3", list, true},
		{"slice min zero", "min=0", list, false},
		{"slice max only", "max=5", list, false},
		{"slice omitempty", "omitempty,min=1", list, false},
		{"pointer string check", "min=0", text, true},
		{"pointer number check", "max=9", number, true},
		{"pointer omitempty", "omitempty,email", text, false},
		{"no tag", "", list, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := Parse(tagged(test.tag), test.core, zod.Version4).RejectsNil; got != test.want {
				t.Errorf("RejectsNil for %q = %v, want %v", test.tag, got, test.want)
			}
		})
	}
}
