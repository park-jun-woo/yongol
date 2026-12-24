//ff:func feature=manifest type=test control=sequence
//ff:what ma17CookiePrefix — 접두사 없는 선언된 쿠키 이름이 걸린다
package manifest

import "testing"

func TestMa17CookiePrefix(t *testing.T) {
	expectFindings(t, ma17CookiePrefix(testInput(t, "backend:\n  auth:\n    cookie:\n      access_name: __Host-a\n      refresh_name: __Secure-r\n")))
	expectFindings(t, ma17CookiePrefix(testInput(t, "backend:\n  auth:\n    cookie:\n      access_name: a\n      refresh_name: r\n")), "backend.auth.cookie.access_name", "backend.auth.cookie.refresh_name")
	expectFindings(t, ma17CookiePrefix(testInput(t, "backend:\n  auth:\n    cookie:\n      same_site: Lax\n")))
	expectFindings(t, ma17CookiePrefix(testInput(t, "backend:\n  auth:\n    type: jwt\n")))
	expectFindings(t, ma17CookiePrefix(testInput(t, "kind: Project\n")))
}
