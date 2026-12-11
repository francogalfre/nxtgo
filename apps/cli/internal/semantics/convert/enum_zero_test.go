package convert

import (
	"testing"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/semantics"
)

type onlyOmittedStatus struct {
	Status Status `json:"status,omitempty"`
}

type omittedZeroStatus struct {
	Status Status `json:"status,omitzero"`
}

type mixedStatus struct {
	Omitted  Status `json:"omitted,omitempty"`
	Required Status `json:"required"`
}

func TestEnumZeroValueFollowsSerializedFields(t *testing.T) {
	pkg := loadTestPackage(t)

	tests := []struct {
		name  string
		value any
		zero  bool
	}{
		{name: "omitempty only", value: onlyOmittedStatus{}, zero: false},
		{name: "omitzero only", value: omittedZeroStatus{}, zero: false},
		{name: "serialized field", value: withStatus{}, zero: true},
		{name: "omitted and serialized fields", value: mixedStatus{}, zero: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			converter := New()
			converter.Value(analyzer.Value{Type: typeOf(t, pkg, test.value)})

			declaration := converter.Declaration(semantics.Key{Package: pkg.Path(), Name: "Status"})
			if got := hasLiteral(declaration.Alias, ""); got != test.zero {
				t.Errorf("empty string in union = %v, want %v", got, test.zero)
			}
		})
	}
}

func hasLiteral(union semantics.Type, value string) bool {
	for _, member := range union.Items {
		if member.Kind == semantics.KindLiteral && member.Name == value {
			return true
		}
	}

	return false
}
