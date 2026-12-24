//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what messageKeys — features message 필드 이름을 맥락 키(kebab-case) 집합으로
package tangdown

import "strings"

// messageKeys returns the fields of a features message as context keys:
// snake_case written in kebab-case (workflow_id → workflow-id).
func messageKeys(m map[string]string) map[string]bool {
	out := make(map[string]bool, len(m))
	for k := range m {
		out[strings.ReplaceAll(k, "_", "-")] = true
	}
	return out
}
