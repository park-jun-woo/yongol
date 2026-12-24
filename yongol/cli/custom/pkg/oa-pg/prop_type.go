//ff:func feature=oapg type=util control=iteration dimension=1
//ff:what propType — 속성의 type(목록이면 null이 아닌 첫 type, 없으면 빈 글자)
package oapg

import "github.com/getkin/kin-openapi/openapi3"

// propType is the type of property s: the first type of its type list
// that is not "null"; "" when it declares none.
func propType(s *openapi3.Schema) string {
	for _, t := range s.Type.Slice() {
		if t != openapi3.TypeNull {
			return t
		}
	}
	return ""
}
