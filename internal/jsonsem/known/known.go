// Package known maps third-party types and types with custom marshalers to their JSON shape.
package known

import (
	"go/types"

	"github.com/francogalfre/nxtgo/internal/jsonsem"
)

var (
	text    = jsonsem.Type{Kind: jsonsem.KindString}
	number  = jsonsem.Type{Kind: jsonsem.KindNumber}
	boolean = jsonsem.Type{Kind: jsonsem.KindBoolean}
	unknown = jsonsem.Type{Kind: jsonsem.KindUnknown}
)

var table = map[string]jsonsem.Type{
	"time.Time":                                 text,
	"time.Duration":                             number,
	"encoding/json.RawMessage":                  unknown,
	"encoding/json/jsontext.Value":              unknown,
	"encoding/json.Number":                      number,
	"github.com/google/uuid.UUID":               text,
	"github.com/jackc/pgx/v5/pgtype.UUID":       text,
	"github.com/shopspring/decimal.Decimal":     text,
	"database/sql.NullString":                   jsonsem.Nullable(text),
	"database/sql.NullInt64":                    jsonsem.Nullable(number),
	"database/sql.NullInt32":                    jsonsem.Nullable(number),
	"database/sql.NullInt16":                    jsonsem.Nullable(number),
	"database/sql.NullByte":                     jsonsem.Nullable(number),
	"database/sql.NullFloat64":                  jsonsem.Nullable(number),
	"database/sql.NullBool":                     jsonsem.Nullable(boolean),
	"database/sql.NullTime":                     jsonsem.Nullable(text),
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

// IsNull reports sql.Null[T], whose argument is the non-null type.
func IsNull(named *types.Named) bool {
	object := named.Obj()

	return object.Pkg() != nil && object.Pkg().Path() == "database/sql" && object.Name() == "Null"
}
