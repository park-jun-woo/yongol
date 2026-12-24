//ff:func feature=openapi type=util control=sequence
//ff:what bearerKeyPrefix — Authorization: Bearer로 API 키를 받는 스킴이면 bearerFormat에 적은 키의 접두어, 아니면 빈 문자열(JWT를 포함한 그 밖의 bearerFormat은 토큰이다)
package openapi

import (
	"regexp"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// keyFormat is a bearerFormat that names the prefix of a key; it is the
// form of manifest backend.auth.api_key.prefix. A JWT starts with none.
var keyFormat = regexp.MustCompile(`^[a-z][a-z0-9]*_$`)

func bearerKeyPrefix(s *openapi3.SecuritySchemeRef) string {
	if s == nil || s.Value == nil || s.Value.Type != "http" || !strings.EqualFold(s.Value.Scheme, "bearer") || !keyFormat.MatchString(s.Value.BearerFormat) {
		return ""
	}
	return s.Value.BearerFormat
}
