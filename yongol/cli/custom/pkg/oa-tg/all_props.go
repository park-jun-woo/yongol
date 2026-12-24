//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what allProps — 스키마와 allOf 부분(깊이 무관)의 속성을 합친 것(속성 집합이 열려 있어도 선언된 것만)
package oatg

import (
	"maps"

	"github.com/getkin/kin-openapi/openapi3"
)

// allProps returns the properties s declares merged with those of its
// allOf parts, at any depth, whether or not the set is closed
// (closedProps). Empty for a nil schema.
func allProps(s *openapi3.Schema) map[string]*openapi3.SchemaRef {
	out := map[string]*openapi3.SchemaRef{}
	if s == nil {
		return out
	}
	maps.Copy(out, s.Properties)
	for _, part := range s.AllOf {
		if part != nil {
			maps.Copy(out, allProps(part.Value))
		}
	}
	return out
}
