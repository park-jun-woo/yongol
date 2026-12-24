//ff:func feature=features type=util control=iteration dimension=1
//ff:what requiredStates — 상태 맵에서 이름이 빈 상태와 다음 상태 목록의 빈 항목을 찾는다
package features

import policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"

// requiredStates reports every state of the states mapping at path whose
// name is empty and every empty item of a next-state list.
func requiredStates(path string, states []State) []finding {
	var out []finding
	for _, s := range states {
		p := join(path, s.Name)
		if featureVerdict(policy.CheckingFTV008, map[string]any{"field": "value", "value": s.Name}) {
			out = append(out, finding{Path: p, Message: path + " has a state with an empty name", Advice: "Name the state or remove it"})
		}
		out = append(out, emptyItems(p, s.Next)...)
	}
	return out
}
