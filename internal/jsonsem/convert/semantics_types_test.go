package convert

import (
	"database/sql"
	"encoding/json"
	"time"
)

type scalars struct {
	S   string
	B   bool
	I   int
	I32 int32
	U8  uint8
	F   float64
}

type bigNumbers struct {
	Signed    int64
	Unsigned  uint64
	Quoted    int64   `json:",string"`
	QuotedU   uint64  `json:"qu,string"`
	Float     float64 `json:",string"`
	Flag      bool    `json:",string"`
	Text      string  `json:",string"`
	PtrQuoted *int64  `json:",string"`
}

type sliceFields struct {
	Nil    []string
	Empty  []string
	Items  []int
	Ptrs   []*int
	Nested [][]string
}

type arrays struct {
	Fixed   [3]int
	Bytes   [2]byte
	Structs [2]scalars
}

type byteSlices struct {
	Data []byte
	Nil  []byte
}

type pointers struct {
	Nil     *string
	Set     *string
	OmitNil *string `json:",omitempty"`
	OmitSet *string `json:",omitempty"`
	Deep    **int
	Struct  *scalars
}

type omissions struct {
	S          string         `json:",omitempty"`
	I          int            `json:",omitempty"`
	B          bool           `json:",omitempty"`
	Slice      []int          `json:",omitempty"`
	Map        map[string]int `json:",omitempty"`
	Ptr        *int           `json:",omitempty"`
	Struct     scalars        `json:",omitempty"`
	When       time.Time      `json:",omitempty"`
	Zero       time.Time      `json:",omitzero"`
	ZeroStruct scalars        `json:",omitzero"`
	Any        any            `json:",omitempty"`
	Array      [2]int         `json:",omitempty"`
	NilZero    *int           `json:",omitzero"`
}

type hidden struct {
	Shown   string
	Skipped string `json:"-"`
	private string
}

type maps struct {
	Nil    map[string]int
	Set    map[string]int
	Ints   map[int]string
	Nested map[string][]string
	Any    map[string]any
}

type clock struct {
	At   time.Time
	Took time.Duration
	Ptr  *time.Time
}

type dynamic struct {
	Raw     json.RawMessage
	OmitRaw json.RawMessage `json:",omitempty"`
	Any     any
	AnyNil  any
}

type base struct {
	ID   int
	Name string
}

type flattened struct {
	base
	Extra string
}

type renamedEmbed struct {
	base  `json:"b"`
	Extra string
}

type shallowWins struct {
	base
	Name int `json:"Name"`
}

type taggedA struct {
	Name string `json:"Name"`
}

type taggedB struct{ Name int }

type taggedWins struct {
	taggedA
	taggedB
}

type plainA struct{ Name string }

type plainB struct{ Name int }

type ambiguous struct {
	plainA
	plainB
	Keep bool
}

type pointerEmbed struct {
	*base
	Z int
}

type Status string

const (
	StatusPaid    Status = "paid"
	StatusPending Status = "pending"
	StatusShipped Status = "shipped"
)

type plainText string

type withStatus struct {
	Status Status
	Plain  plainText
	Many   []Status
}

type Page[T any] struct {
	Items []T
	Total int
	Next  *string
}

type pages struct {
	Strings Page[string]
	Nested  Page[Page[int]]
	Pointer Page[*scalars]
}

type nulls struct {
	String  sql.NullString
	Int     sql.NullInt64
	Bool    sql.NullBool
	Time    sql.NullTime
	Generic sql.Null[string]
}

type money struct{ Cents int64 }

func (value money) MarshalJSON() ([]byte, error) { return []byte(`"5 USD"`), nil }

type label string

func (value *label) MarshalText() ([]byte, error) { return []byte("tag"), nil }

type marshalers struct {
	Price  money
	Tag    label
	Prices []money
}

type treeNode struct {
	Value    int
	Children []*treeNode `json:",omitempty"`
	Parent   *treeNode
}

type misc struct {
	Anon struct {
		A int
		B []string
	}
	Tree *treeNode
	Maps map[string][]*scalars
}

type names []string

type lookup map[string]int
