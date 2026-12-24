//ff:func feature=stoa type=util control=sequence
//ff:what known — 찾은 속성 스키마가 풀렸으면 found, 풀리지 않았으면 unknown
package stoa

import "github.com/getkin/kin-openapi/openapi3"

// known is found for a resolved property schema and unknown for an
// unresolved one.
func known(s *openapi3.Schema) verdict {
	if s == nil {
		return unknown
	}
	return found
}
