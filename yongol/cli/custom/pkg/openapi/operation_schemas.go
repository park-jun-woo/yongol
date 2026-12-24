//ff:func feature=openapi type=util control=iteration dimension=1
//ff:what operationSchemas — operation의 요청 본문·응답 본문 스키마
package openapi

import (
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// operationSchemas returns the request body schemas of op, then the body
// schemas of its responses by status key.
func operationSchemas(op *openapi3.Operation) []*openapi3.SchemaRef {
	var out []*openapi3.SchemaRef
	if op.RequestBody != nil && op.RequestBody.Value != nil {
		out = append(out, contentSchemas(op.RequestBody.Value.Content)...)
	}
	if op.Responses == nil {
		return out
	}
	rs := op.Responses.Map()
	for _, status := range slices.Sorted(maps.Keys(rs)) {
		if r := rs[status]; r != nil && r.Value != nil {
			out = append(out, contentSchemas(r.Value.Content)...)
		}
	}
	return out
}
