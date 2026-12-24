//ff:func feature=huoa type=util control=sequence
//ff:what hasCredential — 요청이 인증 정보를 직접 싣는지(Authorization·Cookie 헤더 또는 [Cookies] 구역)
package huoa

import (
	"slices"

	"github.com/park-jun-woo/yongol/pkg/hurl"
)

// hasCredential reports whether r carries a credential itself: an
// Authorization or Cookie header or a [Cookies] section. The generated
// server reads the token from the Authorization header (bearer) or the
// access cookie (cookie).
func hasCredential(r hurl.Request) bool {
	return hasHeader(r, "Authorization") || hasHeader(r, "Cookie") || slices.ContainsFunc(r.Sections, func(s hurl.Section) bool { return s.Kind == hurl.SectionCookies })
}
