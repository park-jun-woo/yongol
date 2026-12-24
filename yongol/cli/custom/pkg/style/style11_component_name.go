//ff:func feature=style type=rule control=iteration dimension=2
//ff:what CSV-007 — 컴포넌트 클래스 이름이 소문자 kebab-case인가
package style

import policy "github.com/park-jun-woo/yongol/pkg/style/internal/style"

// style11ComponentName: component class names are lowercase kebab-case
// (btn-primary), the form STML writes in class="..." without escaping.
func style11ComponentName(set *Set) []finding {
	var out []finding
	for _, s := range sheets(set) {
		for _, c := range s.Components {
			if judge(policy.CheckingCSV007, map[string]any{"name": c.Name}) {
				out = append(out, finding{Pos: c.Pos, Message: "component class ." + c.Name + " is not lowercase kebab-case", Advice: "name it like btn-primary: lowercase letters and digits joined by -"})
			}
		}
	}
	return out
}
