//ff:func feature=style type=rule control=iteration dimension=2
//ff:what CSL-006 — @custom-variant dark를 선언했는데 dark: 유틸리티가 하나도 없는가(lint)
package style

import (
	"slices"

	policy "github.com/park-jun-woo/yongol/pkg/style/internal/style"
)

// style18DarkUnused: a declared dark variant is used by some dark:
// utility; otherwise the dark mode switch changes nothing.
func style18DarkUnused(set *Set) []finding {
	s := set.Shared
	if s == nil {
		return nil
	}
	used := false
	for _, c := range s.Components {
		for _, u := range c.Utilities {
			if slices.Contains(u.Variants, "dark") {
				used = true
			}
		}
	}
	if !judge(policy.CheckingCSL006, map[string]any{"declared": s.Dark != nil, "used": used}) {
		return nil
	}
	return []finding{{Pos: s.Dark.Pos, Message: "@custom-variant dark is declared but no utility has dark:", Advice: "add dark: utilities to the components or drop the variant"}}
}
