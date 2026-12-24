//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what requiredNames — 스키마와 allOf 부분의 required 이름 전부(순서대로, 한 번씩)
package oatg

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// requiredNames returns the names s and its allOf parts list in required,
// in order, each once. Nil for a nil schema.
func requiredNames(s *openapi3.Schema) []string {
	if s == nil {
		return nil
	}
	out := slices.Clone(s.Required)
	for _, part := range s.AllOf {
		out = append(out, requiredNames(part.Value)...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}
