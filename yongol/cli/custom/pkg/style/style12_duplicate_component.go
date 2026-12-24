//ff:func feature=style type=rule control=iteration dimension=2
//ff:what CSV-008 — 같은 컴포넌트 클래스를 두 번 선언했는가
package style

import (
	"strconv"

	policy "github.com/park-jun-woo/yongol/pkg/style/internal/style"
)

// style12DuplicateComponent: a component class is declared once. Two rules
// for one class would merge their utilities silently.
func style12DuplicateComponent(set *Set) []finding {
	var out []finding
	for _, s := range sheets(set) {
		first := map[string]int{}
		for _, c := range s.Components {
			if line, ok := first[c.Name]; judge(policy.CheckingCSV008, map[string]any{"declared": ok}) {
				out = append(out, finding{Pos: c.Pos, Message: "component class ." + c.Name + " is already declared on line " + strconv.Itoa(line), Advice: "keep one rule per component class"})
				continue
			}
			first[c.Name] = c.Pos.Line
		}
	}
	return out
}
