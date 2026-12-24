//ff:func feature=manifest type=rule control=sequence
//ff:what ma17CookiePrefix — 선언된 쿠키 이름에 보안 접두사가 없으면 발견
package manifest

// ma17CookiePrefix checks access_name and refresh_name for the cookie
// prefix. Whether cookies are sent at all is the graph's concern (X-NO-COOKIE).
func ma17CookiePrefix(in *input) []Finding {
	a := maAuth(in)
	if a == nil || a.Cookie == nil {
		return nil
	}
	out := maCookiePrefixFinding("backend.auth.cookie.access_name", a.Cookie.AccessName)
	return append(out, maCookiePrefixFinding("backend.auth.cookie.refresh_name", a.Cookie.RefreshName)...)
}
