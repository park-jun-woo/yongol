//ff:func feature=external type=test control=iteration dimension=1
//ff:what schemaKind·usageType 시험 — 타입 하나(null 빼고), properties·items로 짐작, 여럿이면 any
package external

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestSchemaKind(t *testing.T) {
	typed := func(types ...string) *openapi3.SchemaRef {
		t := openapi3.Types(types)
		return &openapi3.SchemaRef{Value: &openapi3.Schema{Type: &t}}
	}
	cases := []struct {
		ref       *openapi3.SchemaRef
		kind, typ string
	}{
		{nil, "any", "any"},
		{typed("integer"), "integer", "int64"},
		{typed("number", "null"), "number", "float64"},
		{typed("string", "integer"), "any", "any"},
		{typed("array"), "array", `"[]any"`},
		{&openapi3.SchemaRef{Value: &openapi3.Schema{Properties: openapi3.Schemas{"a": typed("string")}}}, "object", "map[string]any"},
		{&openapi3.SchemaRef{Value: &openapi3.Schema{Items: typed("string")}}, "array", `"[]any"`},
		{typed("boolean"), "boolean", "bool"},
	}
	for i, c := range cases {
		if k := schemaKind(c.ref); k != c.kind || usageType(k) != c.typ {
			t.Errorf("case %d: kind %q type %q, want %q %q", i, k, usageType(k), c.kind, c.typ)
		}
	}
}
