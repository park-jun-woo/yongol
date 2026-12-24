//ff:func feature=features type=util control=iteration dimension=1
//ff:what messageText — message 필드·타입을 키 순서의 {필드: 타입, …} 글로 쓴다
package features

import "strings"

// messageText writes a message as {field: type, …} in field order.
func messageText(m map[string]string) string {
	parts := make([]string, 0, len(m))
	for _, k := range sortedKeys(m) {
		parts = append(parts, k+": "+m[k])
	}
	return "{" + strings.Join(parts, ", ") + "}"
}
