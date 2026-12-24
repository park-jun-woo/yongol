//ff:func feature=features type=util control=iteration dimension=1
//ff:what requiredValues — (키, 값) 쌍 중 값이 빈 것마다 "키 is required" 발견을 만든다
package features

import policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"

// requiredValues reports each key of fields (key, value pairs in order)
// whose value is empty, at path.key; what names the owner in the message.
func requiredValues(path, what string, fields ...[2]string) []finding {
	var out []finding
	for _, kv := range fields {
		if featureVerdict(policy.CheckingFTV008, map[string]any{"field": "value", "value": kv[1]}) {
			out = append(out, finding{Path: path + "." + kv[0], Message: what + " " + kv[0] + " is required", Advice: "Write a non-empty " + kv[0]})
		}
	}
	return out
}
