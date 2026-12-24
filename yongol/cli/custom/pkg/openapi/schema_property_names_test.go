//ff:func feature=openapi type=test control=sequence
//ff:what schemaPropertyNames — 자기 properties와 allOf 구성원의 properties를 합친다(oneOf는 아님)
package openapi

import (
	"maps"
	"slices"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestSchemaPropertyNames(t *testing.T) {
	str := openapi3.NewStringSchema().NewRef()
	base := &openapi3.Schema{Properties: openapi3.Schemas{"id": str}}
	alt := &openapi3.Schema{Properties: openapi3.Schemas{"alt": str}}
	s := &openapi3.Schema{
		Properties: openapi3.Schemas{"name": str},
		AllOf:      openapi3.SchemaRefs{base.NewRef(), nil},
		OneOf:      openapi3.SchemaRefs{alt.NewRef()},
	}
	names := map[string]bool{}
	schemaPropertyNames(s, names, 0)
	if got := slices.Sorted(maps.Keys(names)); !slices.Equal(got, []string{"id", "name"}) {
		t.Errorf("got %v", got)
	}
	schemaPropertyNames(nil, names, 0)
}
