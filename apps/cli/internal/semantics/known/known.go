// Package known maps third-party types and types with custom marshalers to their JSON shape.
package known

import (
	"go/types"

	"github.com/francogalfre/nxtgo/internal/semantics"
)

var (
	text    = semantics.Type{Kind: semantics.KindString}
	number  = semantics.Type{Kind: semantics.KindNumber}
	unknown = semantics.Type{Kind: semantics.KindUnknown}
)

var table = map[string]semantics.Type{
	"time.Time":                                 text,
	"time.Duration":                             number,
	"encoding/json.RawMessage":                  unknown,
	"encoding/json/jsontext.Value":              unknown,
	"encoding/json.Number":                      number,
	"net/netip.Addr":                            text,
	"github.com/google/uuid.UUID":               text,
	"github.com/jackc/pgx/v5/pgtype.UUID":       semantics.Nullable(text),
	"github.com/shopspring/decimal.Decimal":     text,
	"github.com/shopspring/decimal.NullDecimal": semantics.Nullable(text),
	"github.com/google/uuid.NullUUID":           semantics.Nullable(text),
}

// IsBigInt reports math/big.Int, whose MarshalJSON has a pointer receiver.
func IsBigInt(candidate types.Type) bool {
	named, ok := types.Unalias(candidate).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return false
	}

	return named.Obj().Pkg().Path() == "math/big" && named.Obj().Name() == "Int"
}

// Lookup returns the fixed mapping of a known named type.
func Lookup(named *types.Named) (semantics.Type, bool) {
	object := named.Obj()
	if object.Pkg() == nil {
		return semantics.Type{}, false
	}

	found, ok := table[object.Pkg().Path()+"."+object.Name()]

	return found, ok
}
