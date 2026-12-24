//ff:func feature=huoa type=util control=iteration dimension=1
//ff:what walkSchema — jsonpath 단계를 스키마에 따라 걷고 닿지 못한 첫 단계 번호(다 닿거나 판정할 수 없으면 -1)
package huoa

import "github.com/getkin/kin-openapi/openapi3"

// walkSchema walks steps through s and returns the index of the first
// step that reaches nothing, or -1 when every step reaches a schema or
// the walk stops where s cannot judge the rest.
func walkSchema(s *openapi3.Schema, steps []pathStep) int {
	for i, st := range steps {
		next, ok, stop := stepInto(s, st)
		if !ok {
			return i
		}
		if stop {
			return -1
		}
		s = next
	}
	return -1
}
