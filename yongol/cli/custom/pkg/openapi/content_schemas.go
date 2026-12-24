//ff:func feature=openapi type=util control=iteration dimension=1
//ff:what contentSchemas — 미디어 타입 묶음의 스키마를 미디어 타입 이름 차례로
package openapi

import (
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// contentSchemas returns the schema of each media type of c, ordered by
// media type name; media types without a schema are left out.
func contentSchemas(c openapi3.Content) []*openapi3.SchemaRef {
	var out []*openapi3.SchemaRef
	for _, name := range slices.Sorted(maps.Keys(c)) {
		if mt := c[name]; mt != nil && mt.Schema != nil {
			out = append(out, mt.Schema)
		}
	}
	return out
}
