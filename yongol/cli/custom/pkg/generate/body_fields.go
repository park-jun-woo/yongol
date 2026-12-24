//ff:func feature=generate type=util control=iteration dimension=1
//ff:what bodyFields — op 요청 본문(application/json) 맨 위 필드 이름(정렬, allOf 부분 포함)과 본문이 있는지
package generate

import (
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// bodyFields gives the top-level property names of op's JSON request body,
// sorted, those of its allOf parts included, and whether op declares a
// JSON request body at all.
func bodyFields(op *openapi3.Operation) ([]string, bool) {
	if op.RequestBody == nil || op.RequestBody.Value == nil {
		return nil, false
	}
	mt := op.RequestBody.Value.Content.Get("application/json")
	if mt == nil {
		return nil, false
	}
	names := map[string]bool{}
	if mt.Schema != nil && mt.Schema.Value != nil {
		for _, part := range append(openapi3.SchemaRefs{mt.Schema}, mt.Schema.Value.AllOf...) {
			if part.Value == nil {
				continue
			}
			for name := range part.Value.Properties {
				names[name] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(names)), true
}
