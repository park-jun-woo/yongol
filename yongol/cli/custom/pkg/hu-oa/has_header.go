//ff:func feature=huoa type=util control=iteration dimension=1
//ff:what hasHeader — 요청에 이름이 name인 헤더가 있는지(대소문자 무시, 자리표시자 이름은 아님)
package huoa

import (
	"strings"

	"github.com/park-jun-woo/yongol/pkg/hurl"
)

// hasHeader reports whether r has a header named name, compared without
// case. A header name holding a placeholder is not name.
func hasHeader(r hurl.Request, name string) bool {
	for _, h := range r.Headers {
		if text, ok := templateText(h.Key); ok && strings.EqualFold(text, name) {
			return true
		}
	}
	return false
}
