//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what nonNullTypes — OpenAPI 스키마 type 목록에서 null을 뺀 것
package tgmo

import "github.com/getkin/kin-openapi/openapi3"

// nonNullTypes returns the types of t other than null, in order.
func nonNullTypes(t *openapi3.Types) []string {
	var out []string
	for _, x := range t.Slice() {
		if x != openapi3.TypeNull {
			out = append(out, x)
		}
	}
	return out
}
