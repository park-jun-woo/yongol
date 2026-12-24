//ff:func feature=features type=util control=iteration dimension=1
//ff:what duplicateItems — 목록에서 앞에 이미 나온 항목마다 발견을 만든다(빈 항목은 FTV-008 몫)
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// duplicateItems reports every non-empty item of the list at path that
// already appeared earlier in it.
func duplicateItems(path string, items []string) []finding {
	var out []finding
	seen := map[string]bool{}
	for i, item := range items {
		if featureVerdict(policy.CheckingFTV016, map[string]any{"item": item, "seen": seen[item]}) {
			out = append(out, finding{Path: fmt.Sprintf("%s[%d]", path, i), Message: fmt.Sprintf("%s lists %q twice", path, item), Advice: "Remove the repeated item"})
		}
		seen[item] = true
	}
	return out
}
