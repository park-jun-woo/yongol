//ff:func feature=huoa type=util control=iteration dimension=1
//ff:what closedProps — 스키마와 allOf 부분의 속성을 합친 것, 속성 집합이 닫히지 않았으면(속성 없음·additionalProperties·oneOf·anyOf) 거짓
package huoa

import (
	"maps"

	"github.com/getkin/kin-openapi/openapi3"
)

// closedProps returns the properties of s merged with those of its allOf
// parts, and false when s does not close its property set: nil, no
// properties at all, additionalProperties allowed, oneOf or anyOf (in s or
// an allOf part). Only a closed set can say a name is not there.
func closedProps(s *openapi3.Schema) (map[string]*openapi3.SchemaRef, bool) {
	if s == nil || len(s.OneOf) > 0 || len(s.AnyOf) > 0 || openExtra(s) {
		return nil, false
	}
	out := maps.Clone(s.Properties)
	if out == nil {
		out = map[string]*openapi3.SchemaRef{}
	}
	for _, part := range s.AllOf {
		sub, ok := closedProps(part.Value)
		if !ok {
			return nil, false
		}
		maps.Copy(out, sub)
	}
	return out, len(out) > 0
}
