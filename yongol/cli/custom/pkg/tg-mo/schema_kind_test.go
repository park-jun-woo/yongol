//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what schemaKind — null 뺀 형 하나의 값 꼴, nil·형 없음·형 여럿·null만·format binary는 모름
package tgmo

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestSchemaKind(t *testing.T) {
	cases := []struct {
		name string
		s    *openapi3.Schema
		want valueKind
	}{
		{"nil", nil, valueUnknown},
		{"no type", &openapi3.Schema{}, valueUnknown},
		{"integer", &openapi3.Schema{Type: &openapi3.Types{"integer"}, Format: "int32"}, valueInteger},
		{"number", &openapi3.Schema{Type: &openapi3.Types{"number"}}, valueNumber},
		{"boolean", &openapi3.Schema{Type: &openapi3.Types{"boolean"}}, valueBool},
		{"array", &openapi3.Schema{Type: &openapi3.Types{"array"}}, valueArray},
		{"object", &openapi3.Schema{Type: &openapi3.Types{"object"}}, valueObject},
		{"string", &openapi3.Schema{Type: &openapi3.Types{"string"}}, valueString},
		{"uuid", &openapi3.Schema{Type: &openapi3.Types{"string"}, Format: "uuid"}, valueString},
		{"binary", &openapi3.Schema{Type: &openapi3.Types{"string"}, Format: "binary"}, valueUnknown},
		{"nullable string", &openapi3.Schema{Type: &openapi3.Types{"string", "null"}}, valueString},
		{"null first", &openapi3.Schema{Type: &openapi3.Types{"null", "integer"}}, valueInteger},
		{"null only", &openapi3.Schema{Type: &openapi3.Types{"null"}}, valueUnknown},
		{"several", &openapi3.Schema{Type: &openapi3.Types{"string", "integer"}}, valueUnknown},
		{"empty types", &openapi3.Schema{Type: &openapi3.Types{}}, valueUnknown},
		{"other", &openapi3.Schema{Type: &openapi3.Types{"file"}}, valueUnknown},
	}
	for _, c := range cases {
		if got := schemaKind(c.s); got != c.want {
			t.Errorf("%s: schemaKind = %q, want %q", c.name, got, c.want)
		}
	}
}
