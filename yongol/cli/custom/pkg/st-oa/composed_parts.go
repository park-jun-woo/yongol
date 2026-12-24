//ff:func feature=stoa type=util control=iteration dimension=1
//ff:what composedParts — allOf·oneOf·anyOf 부분 스키마를 이 순서로(풀리지 않은 부분은 nil)
package stoa

import "github.com/getkin/kin-openapi/openapi3"

// composedParts returns the schemas of s's allOf, oneOf and anyOf parts, in
// that order; an unresolved part is nil.
func composedParts(s *openapi3.Schema) []*openapi3.Schema {
	var out []*openapi3.Schema
	for _, ref := range append(append(append(openapi3.SchemaRefs{}, s.AllOf...), s.OneOf...), s.AnyOf...) {
		out = append(out, ref.Value)
	}
	return out
}
