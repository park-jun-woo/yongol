//ff:func feature=style type=rule control=iteration dimension=1
//ff:what CSL-005 — 앱 시트가 색 네임스페이스를 초기화했는가(--color-*: initial; 안 하면 기본 팔레트를 쓸 수 있다, lint)
package style

import (
	policy "github.com/park-jun-woo/yongol/pkg/style/internal/style"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// style16ColorReset: the app's sheet resets the color namespace, so
// @apply can use only the declared colors (bg-red-500 of the default
// palette fails the Tailwind build) and the tokens stay the one source of
// color.
func style16ColorReset(set *Set) []finding {
	s := set.Shared
	if s == nil {
		return nil
	}
	resets := map[string]bool{}
	for _, t := range s.Tokens {
		if t.Reset {
			resets[t.Namespace] = true
		}
	}
	if !judge(policy.CheckingCSL005, map[string]any{"color": resets["color"], "global": resets["*"]}) {
		return nil
	}
	return []finding{{Pos: diagnostic.Pos{File: s.File}, Message: "the default Tailwind palette stays usable: --color-* is not reset", Advice: "add --color-*: initial; at the top of @theme and declare every color (white and black too)"}}
}
