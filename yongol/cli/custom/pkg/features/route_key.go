//ff:func feature=features type=util control=sequence
//ff:what routeKey — 같은 경로인지 견줄 열쇠: 메서드와 경로 변수 이름을 지운 경로("GET /posts/{}")
package features

import "regexp"

var rePathVarAny = regexp.MustCompile(`\{[^/{}]*\}`)

// routeKey is the comparison key of a method and route: two ops with the
// same key would be the same HTTP route even when their path variables
// are named differently ("/posts/{id}" and "/posts/{postId}").
func routeKey(method, route string) string {
	return method + " " + rePathVarAny.ReplaceAllString(route, "{}")
}
