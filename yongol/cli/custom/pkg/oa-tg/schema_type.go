//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what schemaType — 스키마의 null 아닌 형이 하나면 그 형(없거나 여럿이면 "")
package oatg

import "github.com/getkin/kin-openapi/openapi3"

// schemaType returns the one type of s other than null, "" when s is nil
// or has no such type or several.
func schemaType(s *openapi3.Schema) string {
	if s == nil || s.Type == nil {
		return ""
	}
	out := ""
	for _, t := range s.Type.Slice() {
		if t == openapi3.TypeNull {
			continue
		}
		if out != "" {
			return ""
		}
		out = t
	}
	return out
}
