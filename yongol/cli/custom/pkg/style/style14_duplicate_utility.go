//ff:func feature=style type=rule control=iteration dimension=2
//ff:what CSL-003 — 한 @apply에 같은 유틸리티를 두 번 썼는가(lint)
package style

import policy "github.com/park-jun-woo/yongol/pkg/style/internal/style"

// style14DuplicateUtility: one @apply lists a utility once.
func style14DuplicateUtility(set *Set) []finding {
	var out []finding
	for _, c := range components(set) {
		seen := map[string]bool{}
		for _, u := range c.Utilities {
			if judge(policy.CheckingCSL003, map[string]any{"seen": seen[u.Text]}) {
				out = append(out, finding{Pos: u.Pos, Message: "utility " + u.Text + " appears twice in ." + c.Name, Advice: "drop the repeat"})
			}
			seen[u.Text] = true
		}
	}
	return out
}
