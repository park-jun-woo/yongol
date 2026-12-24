//ff:func feature=openapi type=util control=sequence
//ff:what keyHeader — 보안 스킴이 API 키 스킴이면 그 헤더 이름(type apiKey, in header, Authorization 아님), 아니면 빈 문자열
package openapi

import (
	"net/http"

	"github.com/getkin/kin-openapi/openapi3"
)

// keyHeader returns the canonical header name of the scheme s when it takes
// an API key of yongol: type apiKey in a header other than Authorization,
// which carries the token. Any other scheme gives "".
func keyHeader(s *openapi3.SecuritySchemeRef) string {
	if s == nil || s.Value == nil || s.Value.Type != "apiKey" || s.Value.In != "header" {
		return ""
	}
	name := http.CanonicalHeaderKey(s.Value.Name)
	if name == "Authorization" {
		return ""
	}
	return name
}
