//ff:func feature=openapi type=util control=iteration dimension=2
//ff:what BearerKeys — operation의 실효 보안이 Authorization: Bearer로 받는 API 키의 접두어들(겹치지 않게, 이름 순)
package openapi

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// BearerKeys returns the prefixes of the API keys op of t takes as bearer
// tokens, sorted; none when it takes no such key.
func BearerKeys(t *openapi3.T, op *openapi3.Operation) []string {
	if t.Components == nil {
		return nil
	}
	sec := t.Security
	if op.Security != nil {
		sec = *op.Security
	}
	var out []string
	for _, req := range sec {
		for name := range req {
			if p := bearerKeyPrefix(t.Components.SecuritySchemes[name]); p != "" {
				out = append(out, p)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}
