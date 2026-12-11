package names

import (
	"testing"

	"github.com/francogalfre/nxtgo/internal/semantics"
)

func structure(pkg, name string, fields ...semantics.Field) semantics.Declaration {
	return semantics.Declaration{Package: "example.com/" + pkg, PackageName: pkg, Name: name, IsStruct: true, Fields: fields}
}

func field(kind semantics.Kind) semantics.Field {
	return semantics.Field{Name: "id", Type: semantics.Type{Kind: kind}}
}

func reference(pkg, name string) semantics.Field {
	return semantics.Field{Name: "next", Type: semantics.Type{Kind: semantics.KindRef, Package: "example.com/" + pkg, Name: name}}
}

func TestBuild(t *testing.T) {
	tests := []struct {
		name         string
		declarations []semantics.Declaration
		routeNames   map[string]string
		want         map[string]string
	}{
		{
			name:         "identical definitions are merged",
			declarations: []semantics.Declaration{structure("a", "Item", field(semantics.KindString)), structure("b", "item", field(semantics.KindString))},
			want:         map[string]string{"a.Item": "Item", "b.item": "Item"},
		},
		{
			name:         "different definitions are prefixed with the package",
			declarations: []semantics.Declaration{structure("a", "Item", field(semantics.KindString)), structure("b", "Item", field(semantics.KindNumber))},
			want:         map[string]string{"a.Item": "AItem", "b.Item": "BItem"},
		},
		{
			name:         "a route type is prefixed with its path",
			declarations: []semantics.Declaration{structure("a", "Error")},
			routeNames:   map[string]string{"example.com/a": "/users/[id]"},
			want:         map[string]string{"a.Error": "UsersIdError"},
		},
		{
			name:         "a clashing name drops the route segments that repeat its first word",
			declarations: []semantics.Declaration{structure("a", "apiError")},
			routeNames:   map[string]string{"example.com/a": "/api/items"},
			want:         map[string]string{"a.apiError": "ItemsApiError"},
		},
		{
			name:         "identical recursive types are merged",
			declarations: []semantics.Declaration{structure("a", "Node", reference("a", "Node")), structure("b", "Node", reference("b", "Node"))},
			want:         map[string]string{"a.Node": "Node", "b.Node": "Node"},
		},
		{
			name: "types that only differ in what they reference stay apart",
			declarations: []semantics.Declaration{
				structure("a", "List", reference("a", "Item")), structure("a", "Item", field(semantics.KindString)),
				structure("b", "List", reference("b", "Item")), structure("b", "Item", field(semantics.KindNumber)),
			},
			want: map[string]string{"a.List": "AList", "b.List": "BList", "a.Item": "AItem", "b.Item": "BItem"},
		},
		{
			name:         "a prefixed name that is taken gets a number",
			declarations: []semantics.Declaration{structure("a", "Item"), structure("b", "Item", field(semantics.KindString)), structure("c", "AItem")},
			want:         map[string]string{"c.AItem": "AItem", "a.Item": "AItem2", "b.Item": "BItem"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			set := Build(test.declarations, test.routeNames)

			for _, declaration := range test.declarations {
				key := declaration.Key()
				used := set.Canonical(semantics.Type{Kind: semantics.KindRef, Package: key.Package, Name: key.Name})
				got := set.Name(semantics.Key{Package: used.Package, Name: used.Name})

				if want := test.want[declaration.PackageName+"."+declaration.Name]; got != want {
					t.Errorf("%s.%s = %q, want %q", declaration.PackageName, declaration.Name, got, want)
				}
			}
		})
	}
}

func TestPascal(t *testing.T) {
	tests := map[string]string{"/": "Root", "/users/[id]": "UsersId", "/docs/[[...slug]]": "DocsSlug", "/my-api/[user_id]": "MyApiUserId"}

	for path, want := range tests {
		if got := Pascal(path); got != want {
			t.Errorf("Pascal(%q) = %q, want %q", path, got, want)
		}
	}
}
