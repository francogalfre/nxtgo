package known

import (
	"go/types"
	"reflect"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/semantics"
)

func TestLookupMatchesTheMarshalers(t *testing.T) {
	plain := semantics.Type{Kind: semantics.KindString}
	nullable := semantics.Nullable(plain)

	tests := map[string]semantics.Type{
		"github.com/google/uuid.UUID":               plain,
		"github.com/shopspring/decimal.Decimal":     plain,
		"github.com/jackc/pgx/v5/pgtype.UUID":       nullable,
		"github.com/google/uuid.NullUUID":           nullable,
		"github.com/shopspring/decimal.NullDecimal": nullable,
	}

	for path, want := range tests {
		dot := strings.LastIndex(path, ".")
		pkg := types.NewPackage(path[:dot], "pkg")
		named := types.NewNamed(types.NewTypeName(0, pkg, path[dot+1:], nil), types.NewStruct(nil, nil), nil)

		got, ok := Lookup(named)
		if !ok || !reflect.DeepEqual(got, want) {
			t.Errorf("%s = %+v, want %+v", path, got, want)
		}
	}
}
