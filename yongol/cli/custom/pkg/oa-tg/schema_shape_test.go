//ff:func feature=oatg type=test control=sequence
//ff:what schemaShape — 문자열은 format과 함께, binary는 모름, 그 밖은 형만
package oatg

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestSchemaShape(t *testing.T) {
	str := &openapi3.Types{"string"}
	if got := schemaShape(&openapi3.Schema{Type: str, Format: "date"}); got != (shape{Type: "string", Format: "date"}) {
		t.Errorf("date: %+v", got)
	}
	if got := schemaShape(&openapi3.Schema{Type: str, Format: "binary"}); got != (shape{}) {
		t.Errorf("binary: %+v", got)
	}
	if got := schemaShape(&openapi3.Schema{Type: &openapi3.Types{"integer"}, Format: "int64"}); got != (shape{Type: "integer"}) {
		t.Errorf("integer: %+v", got)
	}
}
