//ff:func feature=openapi type=util control=iteration dimension=1
//ff:what pathCovers — OpenAPI 경로 키가 정적 경로 p와 같거나 {변수} 자리로 p를 받는가(끝의 / 구분)
package openapi

import (
	"regexp"
	"strings"
)

// rePathTemplate is one {name} template of a path key.
var rePathTemplate = regexp.MustCompile(`\{[^{}]*\}`)

// pathCovers reports whether a request for the static path p falls on the
// path key: the literal text is the same, a trailing "/" included, and each
// {name}, a whole segment or a part of one, stands for one or more
// characters other than "/".
func pathCovers(key, p string) bool {
	parts := rePathTemplate.Split(key, -1)
	for i, part := range parts {
		parts[i] = regexp.QuoteMeta(part)
	}
	return regexp.MustCompile("^" + strings.Join(parts, "[^/]+") + "$").MatchString(p)
}
