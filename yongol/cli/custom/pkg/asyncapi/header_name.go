//ff:func feature=asyncapi type=util control=sequence
//ff:what headerName — 이름이 API 키를 실을 HTTP 헤더 이름인지(토큰 문자만, Authorization 아님)
package asyncapi

import (
	"regexp"
	"strings"
)

// headerToken is the form of an HTTP header name (RFC 9110 token).
var headerToken = regexp.MustCompile("^[A-Za-z0-9!#$%&'*+.^_`|~-]+$")

func headerName(name string) bool {
	return headerToken.MatchString(name) && !strings.EqualFold(name, "Authorization")
}
