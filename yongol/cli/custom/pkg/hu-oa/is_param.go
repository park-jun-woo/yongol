//ff:func feature=huoa type=util control=sequence
//ff:what isParam — OpenAPI 경로 segment가 통째로 경로 매개변수("{id}")이면 참
package huoa

import "strings"

// isParam reports whether the route segment s is a whole path parameter,
// "{name}" (a Hurl placeholder "{{name}}" is not one).
func isParam(s string) bool {
	return len(s) > 2 && strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") && !strings.HasPrefix(s, "{{")
}
