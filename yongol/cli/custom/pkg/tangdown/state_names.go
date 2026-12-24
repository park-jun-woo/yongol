//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what stateNames — features 상태 목록의 이름 → 다음 상태 집합
package tangdown

import "github.com/park-jun-woo/yongol/pkg/features"

// stateNames maps each state name of a features table to the set of its
// next states (the first of a repeated name wins; features FTP-005 rejects
// the repeat).
func stateNames(states []features.State) map[string]map[string]bool {
	out := make(map[string]map[string]bool, len(states))
	for _, st := range states {
		if _, ok := out[st.Name]; ok {
			continue
		}
		out[st.Name] = map[string]bool{}
		for _, n := range st.Next {
			out[st.Name][n] = true
		}
	}
	return out
}
