// Package known maps third-party types and types with custom marshalers to their JSON shape.
package known

import (
	"go/types"

	"github.com/francogalfre/nxtgo/internal/jsonsem"
)

var (
	text    = jsonsem.Type{Kind: jsonsem.KindString}
	number  = jsonsem.Type{Kind: jsonsem.KindNumber}
	unknown = jsonsem.Type{Kind: jsonsem.KindUnknown}
)

var table = map[string]jsonsem.Type{
	"time.Time":                                 text,
	"time.Duration":                             number,
	"encoding/json.RawMessage":                  unknown,
	"encoding/json/jsontext.Value":              unknown,
	"encoding/json.Number":                      number,
	"github.com/google/uuid.UUID":               text,
	"github.com/jackc/pgx/v5/pgtype.UUID":       jsonsem.Nullable(text),
	"github.com/shopspring/decimal.Decimal":     text,
	"github.com/shopspring/decimal.NullDecimal": jsonsem.Nullable(text),
	"github.com/google/uuid.NullUUID":           jsonsem.Nullable(text),
}

// Lookup returns the fixed mapping of a known named type.
func Lookup(named *types.Named) (jsonsem.Type, bool) {
	object := named.Obj()
	if object.Pkg() == nil {
		return jsonsem.Type{}, false
	}

	found, ok := table[object.Pkg().Path()+"."+object.Name()]

	return found, ok
}
