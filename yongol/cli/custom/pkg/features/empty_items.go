//ff:func feature=features type=util control=iteration dimension=1
//ff:what emptyItems — 목록에서 빈 문자열 항목마다 발견을 만든다
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// emptyItems reports every empty item of the list at path.
func emptyItems(path string, items []string) []finding {
	var out []finding
	for i, item := range items {
		if featureVerdict(policy.CheckingFTV008, map[string]any{"field": "value", "value": item}) {
			out = append(out, finding{Path: fmt.Sprintf("%s[%d]", path, i), Message: path + " has an empty item", Advice: "Remove the empty item"})
		}
	}
	return out
}
