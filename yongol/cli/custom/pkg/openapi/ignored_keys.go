//ff:func feature=openapi type=util control=iteration dimension=1
//ff:what ignoredKeys — 보안 요구 하나가 부르는 apiKey 스킴 가운데 생성 서버가 키로 읽지 않는 것(쿼리, Authorization, 헤더 이름이 아닌 것). 쿠키는 세션 쿠키의 표기라 뺀다
package openapi

import (
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// ignoredKeys names the schemes of req, in order, that are of type apiKey
// but that keyHeader does not take. A scheme in: cookie is left out: it
// describes the cookie of the session, not an issued key.
func ignoredKeys(schemes openapi3.SecuritySchemes, req openapi3.SecurityRequirement) []string {
	var out []string
	for _, name := range slices.Sorted(maps.Keys(req)) {
		s := schemes[name]
		if s != nil && s.Value != nil && s.Value.Type == "apiKey" && s.Value.In != "cookie" && keyHeader(s) == "" {
			out = append(out, name)
		}
	}
	return out
}
