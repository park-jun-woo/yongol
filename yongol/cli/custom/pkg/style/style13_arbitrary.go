//ff:func feature=style type=rule control=iteration dimension=2
//ff:what CSV-009 — @apply 유틸리티에 임의 값·속성·변형([13px], [#123], (--x), [&>*]:)이 없는가
package style

import (
	policy "github.com/park-jun-woo/yongol/pkg/style/internal/style"
)

// style13Arbitrary: @apply uses theme-driven utilities only. An arbitrary
// value ([13px], [#123]), property ([mask-type:luminance]), variable
// shorthand ((--x)) or variant ([&>*]:, data-[x]:) puts a value outside
// the tokens.
func style13Arbitrary(set *Set) []finding {
	var out []finding
	for _, c := range components(set) {
		for _, u := range c.Utilities {
			if judge(policy.CheckingCSV009, map[string]any{"utility": u.Text}) {
				out = append(out, finding{Pos: u.Pos, Message: "utility " + u.Text + " of ." + c.Name + " uses an arbitrary value", Advice: "declare the value as an @theme token and apply its utility"})
			}
		}
	}
	return out
}
