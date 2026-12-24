//ff:func feature=stoa type=util control=iteration dimension=1
//ff:what composedProperty — allOf·oneOf·anyOf 부분 스키마에서 속성을 찾는다(하나라도 있으면 found, 알 수 없는 부분이 있으면 unknown)
package stoa

import "github.com/getkin/kin-openapi/openapi3"

// composedProperty looks name up in the allOf, oneOf and anyOf parts of s.
// It is found when some part has it, else unknown when some part cannot
// tell, else missing.
func composedProperty(s *openapi3.Schema, name string) (*openapi3.Schema, verdict) {
	v := missing
	for _, part := range composedParts(s) {
		p, pv := property(part, name)
		if pv == found {
			return p, found
		}
		v = max(v, pv)
	}
	return nil, v
}
