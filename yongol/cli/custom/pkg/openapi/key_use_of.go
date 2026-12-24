//ff:func feature=openapi type=util control=iteration dimension=1
//ff:what KeyUseOf — operation의 실효 보안(적었으면 그것, 아니면 문서 전역)에서 API 키를 받는 법을 읽는다
package openapi

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// KeyUseOf reads how op of t takes API keys from its effective security.
// An empty requirement ({}) opens nothing: the generated server asks for a
// credential whenever the list is not empty.
func KeyUseOf(t *openapi3.T, op *openapi3.Operation) KeyUse {
	sec := t.Security
	if op.Security != nil {
		sec = *op.Security
	}
	var schemes openapi3.SecuritySchemes
	if t.Components != nil {
		schemes = t.Components.SecuritySchemes
	}
	var use KeyUse
	for _, req := range sec {
		keys := requiredKeys(schemes, req)
		use.Ignored = append(use.Ignored, ignoredKeys(schemes, req)...)
		use.Token = use.Token || len(keys) == 0 && len(req) > 0
		use.Mixed = use.Mixed || len(keys) > 0 && len(req) > 1
		for _, name := range keys {
			use.Scopes = append(use.Scopes, req[name])
			use.Headers = append(use.Headers, keyHeader(schemes[name]))
		}
	}
	slices.Sort(use.Ignored)
	use.Ignored = slices.Compact(use.Ignored)
	slices.Sort(use.Headers)
	use.Headers = slices.Compact(use.Headers)
	return use
}
