//ff:func feature=openapi type=util control=iteration dimension=2
//ff:what schemaRoots — 문서의 스키마 뿌리(components.schemas, 그다음 경로 차례로 각 operation의 본문 스키마)
package openapi

import (
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// schemaRoots returns the schemas a walk of the document starts from: the
// named schemas of components (by name), then the request and response
// body schemas of every operation (paths in document order, methods
// sorted). Body schemas that are $refs repeat a component schema; walkers
// skip what they have seen.
func schemaRoots(t *openapi3.T) []*openapi3.SchemaRef {
	var out []*openapi3.SchemaRef
	if t.Components != nil {
		for _, name := range slices.Sorted(maps.Keys(t.Components.Schemas)) {
			out = append(out, t.Components.Schemas[name])
		}
	}
	for _, key := range pathKeys(t) {
		ops := t.Paths.Value(key).Operations()
		for _, m := range slices.Sorted(maps.Keys(ops)) {
			out = append(out, operationSchemas(ops[m])...)
		}
	}
	return out
}
