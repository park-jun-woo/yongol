//ff:func feature=tgmo type=util control=sequence
//ff:what describeKeys — 결과 키 집합을 메시지 꼴로(없으면 값 하나·목록이라 키가 없다고)
package tgmo

import "strings"

// describeKeys words the result keys of a context key for a message.
func describeKeys(keys map[string]bool) string {
	if len(keys) == 0 {
		return "the result is a single value or a list, with no keys"
	}
	return "result keys: " + strings.Join(sortedKeys(keys), ", ")
}
