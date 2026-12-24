//ff:func feature=stoa type=util control=iteration dimension=1
//ff:what overridden — 뒤에 같은 이름·위치의 파라미터가 또 있는가(operation 것이 경로 항목 것을 덮는다)
package stoa

import "github.com/getkin/kin-openapi/openapi3"

// overridden reports whether a later parameter in rest has p's name and
// location.
func overridden(rest openapi3.Parameters, p *openapi3.Parameter) bool {
	for _, ref := range rest {
		if ref.Value != nil && ref.Value.Name == p.Name && ref.Value.In == p.In {
			return true
		}
	}
	return false
}
