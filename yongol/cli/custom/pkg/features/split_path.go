//ff:func feature=features type=util control=sequence
//ff:what SplitPath — op의 path "메서드 경로"를 메서드와 경로로 나눈다(공백 하나로 나뉘지 않으면 ok=false)
package features

import "strings"

// SplitPath splits an op path "POST /api/v1/posts" into its method and
// route at the single space between them. ok is false when there is no
// space, more than one, or either side is empty; the parts are not
// validated otherwise (see FTV-004).
func SplitPath(p string) (method, route string, ok bool) {
	method, route, found := strings.Cut(p, " ")
	if !found || method == "" || route == "" || strings.Contains(route, " ") {
		return "", "", false
	}
	return method, route, true
}
