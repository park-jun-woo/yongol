//ff:func feature=stoa type=util control=sequence
//ff:what property — 스키마의 맨 위 속성 하나(조합 부분 포함). 자유 객체·nil·풀리지 않은 $ref는 알 수 없음, 그 밖은 없음
package stoa

import "github.com/getkin/kin-openapi/openapi3"

// property finds the top-level property name of s, also in its allOf,
// oneOf and anyOf parts. It does not descend into array items: a result
// or argument name is a field of the object itself. The verdict is
// unknown when s is nil, a free-form object or the property is an
// unresolved $ref.
func property(s *openapi3.Schema, name string) (*openapi3.Schema, verdict) {
	if s == nil {
		return nil, unknown
	}
	if p := s.Properties[name]; p != nil {
		return p.Value, known(p.Value)
	}
	if p, v := composedProperty(s, name); v != missing {
		return p, v
	}
	if freeForm(s) {
		return nil, unknown
	}
	return nil, missing
}
