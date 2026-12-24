//ff:func feature=asyncapi type=util control=sequence
//ff:what unescape — JSON Pointer 토큰의 ~1을 /로, ~0을 ~로
package asyncapi

import "strings"

func unescape(token string) string {
	return strings.ReplaceAll(strings.ReplaceAll(token, "~1", "/"), "~0", "~")
}
