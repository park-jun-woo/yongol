//ff:func feature=oatg type=test control=sequence
//ff:what schemaLabel — 형과 format
package oatg

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestSchemaLabel(t *testing.T) {
	if got := schemaLabel(&openapi3.Schema{Type: &openapi3.Types{"string"}, Format: "date-time"}); got != "string (format date-time)" {
		t.Error(got)
	}
	if got := schemaLabel(&openapi3.Schema{Type: &openapi3.Types{"integer"}}); got != "integer" {
		t.Error(got)
	}
}
