//ff:func feature=stoa type=util control=iteration dimension=1
//ff:what requiredNames — 스키마의 필수 최상위 속성 이름(allOf 부분 포함, 중복 없이 순서대로)
package stoa

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// requiredNames returns the required property names of s and of its
// allOf parts, without duplicates, in order. oneOf and anyOf parts are
// alternatives, so their required lists are not all required.
func requiredNames(s *openapi3.Schema) []string {
	out := slices.Clone(s.Required)
	for _, part := range s.AllOf {
		if part.Value != nil {
			out = append(out, requiredNames(part.Value)...)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}
