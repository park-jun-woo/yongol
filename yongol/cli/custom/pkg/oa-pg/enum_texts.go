//ff:func feature=oapg type=util control=iteration dimension=1
//ff:what enumTexts — 속성 enum 값을 글자로(null은 뺀다: 3.1에서 NULL 허용 표시)
package oapg

import (
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
)

// enumTexts returns the enum values of s as text (fmt %v, as a CHECK
// value list is text). A null value is left out: in OpenAPI 3.1 it only
// lets the property be null.
func enumTexts(s *openapi3.Schema) []string {
	var out []string
	for _, v := range s.Enum {
		if v != nil {
			out = append(out, fmt.Sprint(v))
		}
	}
	return out
}
