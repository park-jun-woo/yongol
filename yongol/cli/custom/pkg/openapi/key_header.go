//ff:func feature=openapi type=util control=sequence
//ff:what keyHeader — 보안 스킴이 API 키 스킴이면 그 헤더 이름(type apiKey, in header, 헤더 이름으로 쓸 수 있고 Authorization 아님. bearerFormat이 키의 접두어인 http bearer면 Authorization), 아니면 빈 문자열
package openapi

import (
	"net/http"
	"regexp"

	"github.com/getkin/kin-openapi/openapi3"
)

// headerName is the form of an HTTP field name (RFC 9110 token).
var headerName = regexp.MustCompile("^[!#$%&'*+.^_`|~0-9A-Za-z-]+$")

// keyHeader returns the canonical header name of the scheme s when it takes
// an API key of yongol: type apiKey in a header other than Authorization,
// which carries the token, or type http bearer with the prefix of the keys
// as bearerFormat (bearerKeyPrefix). Any other scheme, or a name no header
// can have, gives "".
func keyHeader(s *openapi3.SecuritySchemeRef) string {
	if bearerKeyPrefix(s) != "" {
		return "Authorization"
	}
	if s == nil || s.Value == nil || s.Value.Type != "apiKey" || s.Value.In != "header" {
		return ""
	}
	name := http.CanonicalHeaderKey(s.Value.Name)
	if name == "Authorization" || !headerName.MatchString(name) {
		return ""
	}
	return name
}
